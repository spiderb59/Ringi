package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/store"
)

func openPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(string(cfg.DatabaseURL))
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MaxConnLifetime = cfg.DBPool.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.DBPool.MaxConnIdleTime
	poolCfg.ConnConfig.Tracer = store.NewQueryTracer(store.QueryTracerConfig{
		Logger: slog.Default(),
	})

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	return pool, nil
}
