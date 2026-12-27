package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/store"
)

func runAdminRecoverCLI(cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("admin:recover", flag.ContinueOnError)
	emailFlag := fs.String("email", "", "email address of the existing user account to recover")
	if err := fs.Parse(args); err != nil {
		return err
	}
	email := strings.TrimSpace(*emailFlag)
	confirm := os.Getenv("RECOVER_ADMIN_CONFIRM")
	if err := validateAdminRecoverArgs(email, confirm); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool, cfg.Version)
	orgStore := store.NewOrgStore(st)

	res, err := recoverAdmin(ctx, email, confirm, orgStore)
	if err != nil {
		return err
	}
	enc, _ := json.Marshal(res)
	_, _ = fmt.Fprintln(os.Stdout, string(enc))
	return nil
}

func validateAdminRecoverArgs(email, confirm string) error {
	if strings.TrimSpace(email) == "" {
		return errors.New("usage: ringi admin:recover --email <address> (requires RECOVER_ADMIN_CONFIRM=yes)")
	}
	if confirm != "yes" {
		return errors.New("RECOVER_ADMIN_CONFIRM=yes is required to execute admin:recover")
	}
	return nil
}

func recoverAdmin(ctx context.Context, email, confirm string, orgStore *store.OrgStore) (store.RecoverAdminResult, error) {
	if err := validateAdminRecoverArgs(email, confirm); err != nil {
		return store.RecoverAdminResult{}, err
	}
	return orgStore.RecoverAdmin(ctx, strings.TrimSpace(email))
}
