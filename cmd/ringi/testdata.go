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

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
)

func runGenerateTestDataCLI(cfg config.Config, args []string) error {
	if !cfg.TestdataEnabled {
		return errors.New("TESTDATA_ENABLED must be 'on' to run app:generate-test-data")
	}

	fs := flag.NewFlagSet("app:generate-test-data", flag.ContinueOnError)
	allFlag := fs.Bool("all", false, "generate every registered pattern")
	countFlag := fs.Int("count", 1, "instances per pattern")
	seedFlag := fs.Int64("seed", time.Now().UnixNano(), "deterministic PRNG seed")
	cleanFlag := fs.Bool("clean", false, "clean existing generated batches first")
	asyncFlag := fs.Bool("async", false, "return immediately after enqueueing without waiting")

	// Allow positional pattern either before or after flags (e.g. `P1 --count=2` or `--all --clean`).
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

	pattern := ""
	switch {
	case *allFlag:
		pattern = "all"
	case len(positional) == 1:
		pattern = strings.TrimSpace(positional[0])
	default:
		return errors.New("usage: ringi app:generate-test-data {<pattern>|--all} [--count=N] [--seed=S] [--clean] [--async]")
	}

	enqueueCtx, cancelEnqueue := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelEnqueue()

	pool, err := openPool(enqueueCtx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool, cfg.Version)
	orgStore := store.NewOrgStore(st)
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)
	reg := buildTestdataRegistry(cfg, orgStore, orgSvc)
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
		enc, _ := json.Marshal(out)
		_, _ = fmt.Fprintln(os.Stdout, string(enc))
		return nil
	}

	// Per ADR-017 / QA Q3: CLI waits for completion by default; interrupting stops watching without cancelling the background job.
	watchCtx, stopWatch := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopWatch()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-watchCtx.Done():
			_, _ = fmt.Fprintf(os.Stdout, "stopped watching; background job %s continues running\n", out.JobID)
			return nil
		case <-ticker.C:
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
				summary, _ := json.Marshal(map[string]any{
					"job_id":   job.ID,
					"batch_id": out.BatchID,
					"status":   job.Status,
					"progress": job.Progress,
				})
				_, _ = fmt.Fprintln(os.Stdout, string(summary))
				return nil
			case "failed":
				msg := "unknown job failure"
				if job.Error != nil {
					msg = *job.Error
				}
				return fmt.Errorf("testdata job %s failed: %s", job.ID, msg)
			}
		}
	}
}
