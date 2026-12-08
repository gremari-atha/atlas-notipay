package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"os/signal"
	"syscall"
	"time"

	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/httpapi"
	"atlas-notipay/internal/identity"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/operations"
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider/dispatch"
	"atlas-notipay/internal/provider/gopay"
	"atlas-notipay/internal/provider/shopeepay"
	"atlas-notipay/internal/webhook"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		// Connection errors may contain DSNs/passwords. Never log raw errors.
		slog.Error("notipay stopped", "reason", err.Error())
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return errors.New("usage: notipay api|worker|migrate|healthcheck|admin-totp-init|admin-totp-reset")
	}
	mode := os.Args[1]
	if mode == "healthcheck" {
		return healthcheck()
	}
	adminCLI := mode == "admin-totp-init" || mode == "admin-totp-reset"
	if mode != "api" && mode != "worker" && mode != "migrate" && !adminCLI {
		return errors.New("unknown process mode")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	support := os.Getenv("SUPPORT_EMAIL")
	if support != "" {
		parsed, err := mail.ParseAddress(support)
		if err != nil || parsed.Address != support {
			return errors.New("SUPPORT_EMAIL must be a plain email address")
		}
	}
	if os.Getenv("DATABASE_URL") == "" {
		return errors.New("DATABASE_URL is required")
	}
	config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return errors.New("invalid database configuration")
	}
	config.MaxConns = 10
	if mode == "worker" {
		config.MaxConns = 4
	}
	config.ConnConfig.ConnectTimeout = 3 * time.Second
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return errors.New("database pool could not start")
	}
	defer pool.Close()
	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if mode != "worker" {
		if err := operations.Migrate(startup, pool); err != nil {
			return errors.New("database migration failed; check database availability and schema")
		}
	}
	if mode == "migrate" {
		return nil
	}
	if adminCLI {
		return admin.RunCLI(startup, pool, os.Getenv("SECRETS_ENCRYPTION_KEY"), mode, os.Stdout, time.Now)
	}
	var accounts *identity.Service
	var administrator *admin.Service
	merchants, err := merchant.New(pool, os.Getenv("SECRETS_ENCRYPTION_KEY"))
	if err != nil {
		return err
	}
	if mode == "api" {
		origin := os.Getenv("APP_ORIGIN")
		if origin == "" {
			origin = "http://localhost:8080"
		}
		administrator, err = admin.New(pool, admin.Config{Token: os.Getenv("ADMIN_TOKEN"), EncryptionKey: os.Getenv("SECRETS_ENCRYPTION_KEY"), Origin: origin})
		if err != nil {
			return err
		}
		google, googleErr := identity.NewGoogle(startup, os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"), os.Getenv("GOOGLE_ISSUER_URL"))
		if googleErr != nil {
			return googleErr
		}
		accounts, err = identity.New(pool, identity.Config{Origin: origin, Google: google, Sender: identity.Resend{APIKey: os.Getenv("RESEND_API_KEY"), From: os.Getenv("RESEND_FROM"), Endpoint: os.Getenv("RESEND_API_URL")}})
		if err != nil {
			return err
		}
	}
	server := &http.Server{
		Addr: addr, Handler: httpapi.Handler(pool, mode, support, accounts, merchants, administrator),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 75 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("notipay started", "mode", mode)
	// Only real HTTP provider adapters are linked into production; synthetic
	// transports and destination overrides belong to explicit test instances.
	workerDone := make(chan struct{})
	if mode == "worker" {
		go func() {
			defer close(workerDone)
			retentionDone := make(chan struct{})
			go func() { defer close(retentionDone); operations.NewRetentionWorker(pool, nil).Run(ctx) }()
			authCleanupDone := make(chan struct{})
			go func() {
				defer close(authCleanupDone)
				ticker := time.NewTicker(time.Minute)
				defer ticker.Stop()
				for {
					work, cancel := context.WithTimeout(ctx, 8*time.Second)
					_ = merchants.PurgeExpiredProviderAuth(work)
					cancel()
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
					}
				}
			}()
			batchDone := make(chan struct{})
			go func() { defer close(batchDone); admin.NewBatchWorker(pool).Run(ctx) }()
			deliveryDone := make(chan struct{})
			go func() {
				defer close(deliveryDone)
				webhook.NewWorker(pool, merchants, nil, webhook.Config{Concurrency: 4}).Run(ctx)
			}()
			payment.NewWorker(payment.New(pool, "", nil), merchants, dispatch.Adapters{"shopeepay": shopeepay.HTTP{}, "gopay": gopay.HTTP{}}, payment.WorkerConfig{Concurrency: 4}).Run(ctx)
			<-deliveryDone
			<-batchDone
			<-retentionDone
			<-authCleanupDone
		}()
	} else {
		close(workerDone)
	}
	defer func() { stop(); <-workerDone }()
	select {
	case err := <-failed:
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("HTTP listener failed")
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return errors.New("HTTP shutdown timed out")
		}
	}
	return nil
}

func healthcheck() error {
	url := os.Getenv("HEALTHCHECK_URL")
	if url == "" {
		return errors.New("HEALTHCHECK_URL is required")
	}
	client := &http.Client{Timeout: 3 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return errors.New("health endpoint unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("health status %d", res.StatusCode)
	}
	return nil
}
