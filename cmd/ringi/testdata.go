package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
)

func runGenerateTestDataCLI(cfg config.Config, args []string) error {
	// Fail-closed production block checked BEFORE flag usage or opening any database connection.
	if _, err := testgen.ValidatePresetExecution(cfg.AppEnv, cfg.TestdataEnabled, ""); err != nil {
		return err
	}

	fs := flag.NewFlagSet("app:generate-test-data", flag.ContinueOnError)
	presetFlag := fs.String("preset", "", "named preset over unified journey engine (supported: demo)")
	allFlag := fs.Bool("all", false, "generate every registered pattern")
	countFlag := fs.Int("count", 1, "instances per pattern")
	seedFlag := fs.Int64("seed", time.Now().UnixNano(), "deterministic PRNG seed")
	cleanFlag := fs.Bool("clean", false, "clean existing generated batches first")
	asyncFlag := fs.Bool("async", false, "return immediately after enqueueing without waiting")

	// Allow positional pattern either before or after flags (e.g. `P1 --count=2`, `--preset=demo`, or `--all --clean`).
	var positional []string
	var flagArgs []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
		} else {
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flagArgs); err != nil {
		return err
	}
	positional = append(positional, fs.Args()...)

	presetPattern, err := testgen.ValidatePresetExecution(cfg.AppEnv, cfg.TestdataEnabled, *presetFlag)
	if err != nil {
		return err
	}

	selectedModes := 0
	if presetPattern != "" {
		selectedModes++
	}
	if *allFlag {
		selectedModes++
	}
	if len(positional) > 0 {
		selectedModes++
	}
	if selectedModes != 1 || len(positional) > 1 {
		return errors.New("usage: ringi app:generate-test-data {<pattern>|--preset=demo|--all} [--count=N] [--seed=S] [--clean] [--async]")
	}

	pattern := presetPattern
	switch {
	case *allFlag:
		pattern = "all"
	case len(positional) == 1:
		pattern = strings.TrimSpace(positional[0])
	}

	enqueueCtx, cancelEnqueue := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelEnqueue()

	pool, err := openPool(enqueueCtx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool, cfg.Version)
	orgStore := store.NewOrgStore(st)
	if err := orgStore.SeedRBAC(enqueueCtx); err != nil {
		return fmt.Errorf("seed rbac: %w", err)
	}
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)
	catalogStore := store.NewCatalogStore(pool)
	catalogSvc, err := catalog.NewService(catalogStore, uuid.NewString)
	if err != nil {
		return fmt.Errorf("init catalog service: %w", err)
	}
	workflowStore := store.NewWorkflowStore(pool, catalogStore)
	notifyStore := store.NewNotifyStore(pool)

	reg := buildTestdataRegistry(cfg, orgStore, orgSvc, catalogSvc, workflowStore, notifyStore)
	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	out, err := coord.EnqueueGenerate(enqueueCtx, testgen.GenerateTestdataInput{
		Pattern: pattern,
		Count:   *countFlag,
		Seed:    *seedFlag,
		Clean:   *cleanFlag,
	})
	if err != nil {
		return err
	}

	if *asyncFlag {
		enc, mErr := json.Marshal(out)
		if mErr != nil {
			return fmt.Errorf("marshal enqueue output: %w", mErr)
		}
		_, _ = fmt.Fprintln(os.Stdout, string(enc))
		return nil
	}

	// Per ADR-017 / ADR-020: CLI waits for completion by default. When no background worker is running
	// (e.g. `make demo-seed` against a dev container booted with TESTDATA_ENABLED=off), ProcessNext claims
	// queued jobs safely via FOR UPDATE SKIP LOCKED through the exact same coordinator and engine.
	watchCtx, stopWatch := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopWatch()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		if _, pErr := coord.ProcessNext(watchCtx); pErr != nil && watchCtx.Err() == nil {
			return pErr
		}

		qctx, cancel := context.WithTimeout(watchCtx, 3*time.Second)
		job, err := coord.GetJob(qctx, out.JobID)
		cancel()
		if err != nil {
			if watchCtx.Err() != nil {
				_, _ = fmt.Fprintf(os.Stdout, "stopped watching; background job %s continues running\n", out.JobID)
				return nil
			}
			return err
		}
		switch job.Status {
		case "completed":
			summary, mErr := json.Marshal(map[string]any{
				"job_id":   job.ID,
				"batch_id": out.BatchID,
				"status":   job.Status,
				"progress": job.Progress,
			})
			if mErr != nil {
				return fmt.Errorf("marshal job summary: %w", mErr)
			}
			_, _ = fmt.Fprintln(os.Stdout, string(summary))
			return nil
		case "failed":
			msg := "unknown job failure"
			if job.Error != nil {
				msg = *job.Error
			}
			return fmt.Errorf("testdata job %s failed: %s", job.ID, msg)
		}

		select {
		case <-watchCtx.Done():
			_, _ = fmt.Fprintf(os.Stdout, "stopped watching; background job %s continues running\n", out.JobID)
			return nil
		case <-ticker.C:
		}
	}
}
