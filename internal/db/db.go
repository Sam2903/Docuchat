package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

// ErrNotConfigured is returned when the app runs without a database.
var ErrNotConfigured = errors.New("database not configured")

// Connect creates a connection pool. It does not dial until the first query.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("DATABASE_URL is empty")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	// Teach pgx the pgvector "vector" type on every new connection.
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		return pgxvec.RegisterTypes(ctx, conn)
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}

// DBTX is the subset of pgx that repositories need. The pool, a transaction
// and Store all satisfy it, so repository code runs the same way in each.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Compile-time checks that each type really implements DBTX.
var (
	_ DBTX = (*pgxpool.Pool)(nil)
	_ DBTX = pgx.Tx(nil)
	_ DBTX = (*Store)(nil)
)

// Store owns the pool. With a nil pool it is still safe to call: every method
// returns ErrNotConfigured instead of panicking.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) configured() bool {
	return s != nil && s.pool != nil
}

// Exec runs a statement that returns no rows (insert, update, delete).
func (s *Store) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if !s.configured() {
		return pgconn.CommandTag{}, ErrNotConfigured
	}
	return s.pool.Exec(ctx, sql, args...)
}

// Query runs a statement that returns many rows. The caller must close the rows.
func (s *Store) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if !s.configured() {
		return nil, ErrNotConfigured
	}
	return s.pool.Query(ctx, sql, args...)
}

// QueryRow runs a statement that returns one row. Errors surface on Scan.
func (s *Store) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if !s.configured() {
		return errRow{err: ErrNotConfigured}
	}
	return s.pool.QueryRow(ctx, sql, args...)
}

// errRow lets QueryRow report an error through Scan, as pgx itself does.
type errRow struct{ err error }

func (r errRow) Scan(...any) error { return r.err }

func (s *Store) Ping(ctx context.Context) error {
	if !s.configured() {
		return ErrNotConfigured
	}
	return s.pool.Ping(ctx)
}

func (s *Store) Close() {
	if s.configured() {
		s.pool.Close()
	}
}

func (s *Store) BeginTxn(ctx context.Context) (pgx.Tx, error) {
	return s.pool.Begin(ctx)
}
