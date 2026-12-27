package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/store"
)

func runMigrate(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := store.MigrateUp(ctx, pool); err != nil {
		return err
	}
	st := store.New(pool, cfg.Version)
	return store.NewOrgStore(st).SeedRBAC(ctx)
}
