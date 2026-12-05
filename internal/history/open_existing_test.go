package history

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"testing"
)

type startupPoolDriver struct{}

func (startupPoolDriver) Open(
	string,
) (driver.Conn, error) {
	return nil, errors.New(
		"use startupPoolConnector",
	)
}

type startupPoolConnector struct {
	mu          sync.Mutex
	connections []*startupPoolConn
	pingErr     error
}

func (c *startupPoolConnector) Connect(
	ctx context.Context,
) (driver.Conn, error) {
	connection := &startupPoolConn{
		connectCtx: ctx,
		pingErr:    c.pingErr,
	}

	c.mu.Lock()
	c.connections = append(
		c.connections,
		connection,
	)
	c.mu.Unlock()

	return connection, nil
}

func (c *startupPoolConnector) Driver() driver.Driver {
	return startupPoolDriver{}
}

func (c *startupPoolConnector) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.connections)
}

func (c *startupPoolConnector) first() *startupPoolConn {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.connections) == 0 {
		return nil
	}

	return c.connections[0]
}

type startupPoolConn struct {
	mu         sync.Mutex
	connectCtx context.Context
	pingErr    error
	closed     bool
}

func (c *startupPoolConn) Prepare(
	string,
) (driver.Stmt, error) {
	return nil, errors.New(
		"prepare not implemented",
	)
}

func (c *startupPoolConn) Begin() (driver.Tx, error) {
	return nil, errors.New(
		"transaction not implemented",
	)
}

func (c *startupPoolConn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()

	return nil
}

func (c *startupPoolConn) Ping(
	ctx context.Context,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return driver.ErrBadConn
	}

	if c.pingErr != nil {
		return c.pingErr
	}

	if err := c.connectCtx.Err(); err != nil {
		return err
	}

	return ctx.Err()
}

func (c *startupPoolConn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.closed
}

func TestFinishTursoOpenDiscardsStartupConnection(
	t *testing.T,
) {
	connector := &startupPoolConnector{}

	db := sql.OpenDB(connector)

	store, err := finishTursoOpen(
		db,
		true,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer store.Close()

	if connector.count() != 1 {
		t.Fatalf(
			"startup connections = %d, want 1",
			connector.count(),
		)
	}

	startupConnection := connector.first()

	if startupConnection == nil ||
		!startupConnection.isClosed() {
		t.Fatal(
			"startup connection was retained in pool",
		)
	}

	stats := db.Stats()

	if stats.Idle != 0 {
		t.Fatalf(
			"startup idle connections = %d, want 0",
			stats.Idle,
		)
	}

	if stats.MaxOpenConnections != 4 {
		t.Fatalf(
			"max open connections = %d, want 4",
			stats.MaxOpenConnections,
		)
	}

	if err := db.PingContext(
		context.Background(),
	); err != nil {
		t.Fatalf(
			"runtime ping after startup cancellation failed: %v",
			err,
		)
	}

	if connector.count() != 2 {
		t.Fatalf(
			"connections after runtime ping = %d, want 2",
			connector.count(),
		)
	}

	if got := db.Stats().Idle; got != 1 {
		t.Fatalf(
			"runtime idle connections = %d, want 1",
			got,
		)
	}
}

func TestFinishTursoOpenClosesFailedStartupConnection(
	t *testing.T,
) {
	connector := &startupPoolConnector{
		pingErr: errors.New("startup ping failed"),
	}

	db := sql.OpenDB(connector)

	store, err := finishTursoOpen(
		db,
		true,
	)

	if err == nil {
		if store != nil {
			_ = store.Close()
		}

		t.Fatal("expected startup ping failure")
	}

	if store != nil {
		t.Fatal(
			"failed startup returned a usable store",
		)
	}

	first := connector.first()

	if first == nil || !first.isClosed() {
		t.Fatal(
			"failed startup connection was not closed",
		)
	}
}
