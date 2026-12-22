package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"docuchat/internal/config"
	"docuchat/internal/db"
	"docuchat/internal/llm"
	"docuchat/internal/server"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The pool connects lazily, so the server starts even if Postgres is down.
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Warn("database not configured; /ready will report failure", "err", err)
	}
	store := db.NewStore(pool) // pool may be nil
	defer store.Close()

	stub_provider := llm.NewStubProvider()

	srv := &http.Server{
		Addr:              "0.0.0.0:" + cfg.Port,
		Handler:           server.New(cfg, store, stub_provider),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
