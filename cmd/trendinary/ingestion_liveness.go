package main

import (
	"context"
	"database/sql"
	"log/slog"
	"runtime"
	"runtime/debug"
	"time"
)

const (
	scannerWatchdogTimeout = 120 * time.Second
	maxGoroutineDumpBytes  = 128 << 10
)

func runSourceTelemetry(
	ctx context.Context,
	interval time.Duration,
	refresh func(),
) {
	if refresh == nil || interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			refresh()
		}
	}
}

// watchScanner reports a stalled scan once. It intentionally does not restart
// the scan: starting overlapping scanners would undermine the memory budget
// and could introduce concurrent chart writes.
func watchScanner(
	ctx context.Context,
	finished <-chan struct{},
	timeout time.Duration,
	onStall func(),
) {
	if timeout <= 0 || onStall == nil {
		return
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return

	case <-finished:
		return

	case <-timer.C:
		// Avoid reporting a stall if completion or shutdown raced with
		// the watchdog timer.
		select {
		case <-finished:
			return
		case <-ctx.Done():
			return
		default:
		}

		onStall()
	}
}

func logScannerMemory(phase string) {
	var memory runtime.MemStats

	runtime.ReadMemStats(&memory)

	slog.Info(
		"scanner memory",
		"phase", phase,
		"heap_bytes", memory.HeapAlloc,
		"heap_alloc_bytes", memory.HeapAlloc,
		"heap_sys_bytes", memory.HeapSys,
		"heap_idle_bytes", memory.HeapIdle,
		"heap_inuse_bytes", memory.HeapInuse,
		"heap_released_bytes", memory.HeapReleased,
		"heap_objects", memory.HeapObjects,
		"stack_inuse_bytes", memory.StackInuse,
		"stack_sys_bytes", memory.StackSys,
		"total_alloc_bytes", memory.TotalAlloc,
		"sys_bytes", memory.Sys,
		"go_runtime_bytes", memory.Sys-memory.HeapReleased,
		"next_gc_bytes", memory.NextGC,
		"gc_cycles", memory.NumGC,
		"forced_gc_cycles", memory.NumForcedGC,
		"gc_cpu_fraction", memory.GCCPUFraction,
		"gc_pause_total_ns", memory.PauseTotalNs,
		"goroutines", runtime.NumGoroutine(),
		"gomaxprocs", runtime.GOMAXPROCS(0),
		"memory_limit_bytes", debug.SetMemoryLimit(-1),
	)
}

func logScannerStall(
	scanID uint64,
	started time.Time,
	db *sql.DB,
) {
	slog.Error(
		"scanner watchdog: scan exceeded liveness threshold",
		"scan_id", scanID,
		"elapsed", time.Since(started),
		"threshold", scannerWatchdogTimeout,
	)

	logScannerMemory("watchdog")

	if db != nil {
		stats := db.Stats()

		slog.Error(
			"scanner watchdog: database pool",
			"scan_id", scanID,
			"max_open_connections", stats.MaxOpenConnections,
			"open_connections", stats.OpenConnections,
			"in_use", stats.InUse,
			"idle", stats.Idle,
			"wait_count", stats.WaitCount,
			"wait_duration", stats.WaitDuration,
			"max_idle_closed", stats.MaxIdleClosed,
			"max_idle_time_closed", stats.MaxIdleTimeClosed,
			"max_lifetime_closed", stats.MaxLifetimeClosed,
		)
	}

	// Bound diagnostic allocation. Do not repeatedly grow the buffer
	// trying to capture every goroutine on a memory-constrained VM.
	buf := make([]byte, maxGoroutineDumpBytes)

	n := runtime.Stack(buf, true)

	slog.Error(
		"scanner watchdog: goroutine dump",
		"scan_id", scanID,
		"dump_bytes", n,
		"possibly_truncated", n == len(buf),
		"stack", string(buf[:n]),
	)
}
