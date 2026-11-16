// This executable is built ONLY by the browser test harness. Production images
// copy cmd/ and internal/, not tests/; no fixture endpoint or adapter can be
// enabled by changing the production notipay environment.
package main

import (
	"atlas-notipay/internal/admin"
	"atlas-notipay/internal/merchant"
	"atlas-notipay/internal/operations"
	"atlas-notipay/internal/payment"
	"atlas-notipay/internal/provider/synthetic"
	"atlas-notipay/internal/webhook"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		panic("invalid fixture database configuration")
	}
	config.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic("fixture database unavailable")
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		panic("fixture database unavailable")
	}
	credentials, err := merchant.New(pool, os.Getenv("SECRETS_ENCRYPTION_KEY"))
	if err != nil {
		panic("fixture encryption configuration invalid")
	}
	concurrency := 2 // Preserve existing browser-harness timing by default.
	if value := os.Getenv("FIXTURE_CONCURRENCY"); value != "" {
		var err error
		concurrency, err = strconv.Atoi(value)
		if err != nil || concurrency < 1 || concurrency > 16 {
			panic("invalid fixture concurrency")
		}
	}
	worker := payment.NewWorker(payment.New(pool, "", nil), credentials, synthetic.HTTP{Endpoint: os.Getenv("SYNTHETIC_PROVIDER_URL")}, payment.WorkerConfig{Concurrency: concurrency})
	// Test-only instrumentation. Production images never contain this binary.
	if addr := os.Getenv("FIXTURE_METRICS_ADDR"); addr != "" {
		mux := http.NewServeMux()
		mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), time.Second)
			defer cancel()
			if pool.Ping(ctx) != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		})
		mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
			s := pool.Stat()
			var memory runtime.MemStats
			runtime.ReadMemStats(&memory)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"pool_acquired": s.AcquiredConns(), "pool_total": s.TotalConns(), "pool_max": s.MaxConns(),
				"pool_empty_acquires": s.EmptyAcquireCount(), "pool_acquire_duration_ns": s.AcquireDuration().Nanoseconds(),
				"heap_alloc_bytes": memory.HeapAlloc, "goroutines": runtime.NumGoroutine(),
			})
		})
		server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				panic("fixture instrumentation unavailable")
			}
		}()
		defer server.Close()
	}
	fmt.Println("ready")
	retentionDone := make(chan struct{})
	go func() { defer close(retentionDone); operations.NewRetentionWorker(pool, nil).Run(ctx) }()
	batchDone := make(chan struct{})
	go func() { defer close(batchDone); admin.NewBatchWorker(pool).Run(ctx) }()
	deliveryDone := make(chan struct{})
	go func() {
		defer close(deliveryDone)
		webhook.NewWorker(pool, credentials, nil, webhook.Config{Concurrency: concurrency, Transport: http.DefaultTransport}).Run(ctx)
	}()
	worker.Run(ctx)
	<-deliveryDone
	<-batchDone
	<-retentionDone
}
