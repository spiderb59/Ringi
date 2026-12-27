// Package store owns PostgreSQL transactions, sqlc query execution, and pgx error translation.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
	"github.com/spiderb59/ringi/migrations"
)

var (
	// ErrNotFound indicates a requested database record does not exist.
	ErrNotFound = auth.ErrNotFound
	// ErrConflict indicates a unique constraint or concurrent state violation.
	ErrConflict = org.ErrConflict
	// ErrInvalidReference indicates a foreign-key constraint violation.
	ErrInvalidReference = org.ErrInvalidReference
)

// Store wraps a single pgxpool.Pool and sqlc Queries with domain error translation.
type Store struct {
	pool    *pgxpool.Pool
	q       *dbgen.Queries
	version string
}

// New constructs a Store backed by pgxpool.Pool.
func New(pool *pgxpool.Pool, version string) *Store {
	return &Store{
		pool:    pool,
		q:       dbgen.New(pool),
		version: version,
	}
}

// MigrateUp applies embedded goose migrations against the PostgreSQL pool.
func MigrateUp(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()

	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return fmt.Errorf("init goose provider: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// WithTx executes fn inside a database transaction with sqlc Queries bound to tx.
func (s *Store) WithTx(ctx context.Context, fn func(q *dbgen.Queries) error) error {
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		return fn(s.q.WithTx(tx))
	})
	return translateError(err)
}

// Ping verifies database connectivity within the caller's context deadline.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// metaQueryTimeout bounds the system_meta lookup performed by GET /api/v1/meta.
const metaQueryTimeout = 2 * time.Second

// GetMeta reads the walking-skeleton product_name row from system_meta.
func (s *Store) GetMeta(ctx context.Context) (config.MetaInfo, error) {
	qctx, cancel := context.WithTimeout(ctx, metaQueryTimeout)
	defer cancel()

	productName, err := s.q.GetSystemMetaValue(qctx, "product_name")
	if err != nil {
		return config.MetaInfo{}, fmt.Errorf("get system_meta product_name: %w", translateError(err))
	}
	return config.MetaInfo{
		ProductName:   productName,
		Version:       s.version,
		DefaultLocale: string(locale.Default),
	}, nil
}

func translateError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "23503":
			return ErrInvalidReference
		}
	}
	return err
}
