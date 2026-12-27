package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/mail"
)

func runSendSampleMailCLI(cfg config.Config, args []string) error {
	if cfg.AppEnv != "development" && cfg.AppEnv != "qa" {
		return fmt.Errorf("dev:send-sample-mail is forbidden in %s", cfg.AppEnv)
	}

	fs := flag.NewFlagSet("dev:send-sample-mail", flag.ContinueOnError)
	to := fs.String("to", "", "Recipient email address")
	loc := fs.String("locale", string(locale.Default), "Template locale (ja or en)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*to) == "" {
		return errors.New("--to is required")
	}

	renderer, err := buildMailRenderer(cfg)
	if err != nil {
		return fmt.Errorf("init mail renderer: %w", err)
	}

	validFor := 5 * time.Minute
	now := time.Now().UTC()
	name := locale.Pick(locale.Locale(*loc), "山田 太郎", "Taro Yamada")
	msg, err := renderer.RenderLoginOTP(*loc, mail.LoginOTPData{
		DisplayName: name,
		Code:        "482910",
		ValidFor:    validFor,
		ExpiresAt:   now.Add(validFor),
	})
	if err != nil {
		return fmt.Errorf("render sample mail: %w", err)
	}
	msg.To = strings.TrimSpace(*to)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sender := mail.NewSMTPSender(cfg.Mail.SMTPAddr, cfg.Mail.From, cfg.Mail.FromName)
	if err := sender.Send(ctx, msg); err != nil {
		return fmt.Errorf("send sample mail: %w", err)
	}
	return nil
}
