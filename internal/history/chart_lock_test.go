package history

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chrisbirster/trendinary/internal/model"
	"modernc.org/sqlite"
)

type chartLockProbe struct {
	beforeInsert                       func(int) error
	commitErr                          error
	reads, inserts, commits, rollbacks int
}

type chartLockConnector struct {
	path  string
	probe *chartLockProbe
}

func (c chartLockConnector) Driver() driver.Driver { return &sqlite.Driver{} }
func (c chartLockConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.Driver().Open(c.path)
	if err != nil {
		return nil, err
	}
	return &chartLockConn{Conn: conn, p: c.probe}, nil
}

type chartLockConn struct {
	driver.Conn
	p *chartLockProbe
}

func (c *chartLockConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &chartLockTx{Tx: tx, p: c.p}, nil
}
func (c *chartLockConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.p.reads++
	return c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
}
func (c *chartLockConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if strings.Contains(query, "INSERT INTO trend_chart_entries") {
		c.p.inserts++
		if c.p.beforeInsert != nil {
			if err := c.p.beforeInsert(c.p.inserts); err != nil {
				return nil, err
			}
		}
	}
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

type chartLockTx struct {
	driver.Tx
	p *chartLockProbe
}

func (tx *chartLockTx) Commit() error {
	tx.p.commits++
	if tx.p.commitErr != nil {
		_ = tx.Tx.Rollback()
		return tx.p.commitErr
	}
	return tx.Tx.Commit()
}
func (tx *chartLockTx) Rollback() error { tx.p.rollbacks++; return tx.Tx.Rollback() }

func TestApplyChartWriteContention(t *testing.T) {
	ctx := context.Background()
	scan := time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC)
	first := []model.Trend{{ID: "alpha", Slug: "alpha", Rank: 1, Score: 90}, {ID: "beta", Slug: "beta", Rank: 2, Score: 80}}
	next := []model.Trend{{ID: "beta", Slug: "beta", Rank: 1, Score: 95}, {ID: "alpha", Slug: "alpha", Rank: 2, Score: 85}}
	setup := func(t *testing.T) (*Store, *Store, *chartLockProbe) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "chart.sqlite")
		writer, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = writer.Close() })
		if _, err := writer.ApplyChart(ctx, first, scan); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.DB().ExecContext(ctx, `CREATE TABLE competing_writes (id INTEGER PRIMARY KEY)`); err != nil {
			t.Fatal(err)
		}
		probe := &chartLockProbe{}
		db := sql.OpenDB(chartLockConnector{path: path, probe: probe})
		t.Cleanup(func() { _ = db.Close() })
		return &Store{db: db}, writer, probe
	}
	var clean []model.Trend
	const remoteBusy = "failed to execute SQL:\nSQLite error: database is locked"
	for _, tc := range []struct {
		name                                          string
		conflicts                                     int
		original                                      bool
		failure                                       string
		commit                                        bool
		wantReads, wantInserts, wantCommits, wantRows int
	}{
		{"baseline", 0, false, "", false, 4, 1, 1, 2},
		{"deployed shape cannot upgrade snapshot", 1, true, "database is locked", false, 4, 1, 0, 0},
		{"transient contention recovers", 1, false, "", false, 8, 2, 1, 2},
		{"observed libSQL error shape retries", -1, false, "", false, 8, 2, 1, 2},
		{"transport error is not retried", 0, false, "connection reset", false, 4, 1, 0, 0},
		{"persistent contention stops", 2, false, "database is locked", false, 8, 2, 0, 0},
		{"quota error is not retried", 0, false, "BLOCKED", false, 4, 1, 0, 0},
		{"commit ambiguity is not retried", 0, false, "database is locked", true, 4, 1, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, writer, probe := setup(t)
			if tc.commit {
				probe.commitErr = errors.New(tc.failure)
			}
			probe.beforeInsert = func(i int) error {
				if tc.failure == "BLOCKED" || tc.failure == "connection reset" {
					return errors.New(tc.failure)
				}
				if tc.conflicts == -1 && i == 1 {
					return errors.New(remoteBusy)
				}
				if i <= tc.conflicts {
					_, err := writer.DB().ExecContext(ctx, `INSERT INTO competing_writes DEFAULT VALUES`)
					return err
				}
				return nil
			}
			apply := store.ApplyChart
			if tc.original {
				apply = store.applyChartOnce
			}
			got, err := apply(ctx, next, scan.Add(time.Minute))
			if tc.failure != "" {
				if err == nil || !strings.Contains(err.Error(), tc.failure) || got != nil {
					t.Fatalf("unexpected error/output: %v / %v", err, got)
				}
				if tc.original {
					var busy *chartWriteBusy
					if !errors.As(err, &busy) {
						t.Fatal("expected actual SQLite busy at the chart upsert")
					}
					t.Log(err)
				}
			} else if err != nil {
				t.Fatal(err)
			} else if tc.name == "baseline" {
				clean = got
			} else if !reflect.DeepEqual(got, clean) {
				t.Fatalf("chart changed: %v != %v", got, clean)
			}
			if probe.rollbacks != probe.inserts-probe.commits {
				t.Fatalf("rollback count = %d", probe.rollbacks)
			}
			if probe.reads != tc.wantReads || probe.inserts != tc.wantInserts || probe.commits != tc.wantCommits {
				t.Fatalf("reads/inserts/commits = %d/%d/%d", probe.reads, probe.inserts, probe.commits)
			}
			var rows int
			if err := writer.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM trend_chart_entries WHERE scan_at=?`, scan.Add(time.Minute).Format(time.RFC3339Nano)).Scan(&rows); err != nil || rows != tc.wantRows {
				t.Fatalf("stored rows=%d error=%v", rows, err)
			}
		})
	}
}
