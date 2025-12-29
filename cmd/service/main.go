package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"github.com/alexandragenk/mephi_stream-analyzer/internal/analytics"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/api"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/config"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/metrics"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/model"
	"github.com/alexandragenk/mephi_stream-analyzer/internal/storage"
)

func main() {
	// ---- config ----
	cfg := config.Load()

	// ---- root context (controls whole service lifecycle) ----
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---- redis ----
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("redis unavailable: %v", err)
	}

	store := storage.NewRedisStore(redisClient)

	// ---- analytics pipeline ----
	events := make(chan model.Ingest, cfg.BufSize)
	var dropped uint64

	worker := &analytics.Worker{
		In:      events,
		Store:   store,
		Dropped: &dropped,
	}
	go worker.Run(ctx)

	metrics.Register()

	// ---- http ----
	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.Health)
	mux.Handle("/ingest", &api.IngestHandler{
		Store:   store,
		Events:  events,
		Dropped: &dropped,
	})
	mux.Handle("/analyze", &api.AnalyzeHandler{
		Store: store,
	})
	mux.Handle("/metrics", promhttp.Handler())

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: mux,
	}

	// ---- start server ----
	go func() {
		log.Printf("service started on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// ---- graceful shutdown ----
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	sig := <-stop
	log.Printf("received signal: %v, shutting down...", sig)

	// stop background workers
	cancel()

	// shutdown HTTP server with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	} else {
		log.Printf("server stopped gracefully")
	}
}
