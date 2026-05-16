package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hassanbaig0/flux-common/logger"
	"github.com/hassanbaig0/flux-common/store"
	"github.com/hassanbaig0/flux-gateway/internal/config"
	"github.com/sirupsen/logrus"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Load configuration from environment variables.
	// This validates that all required config is present before proceeding.
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	lg := logger.New(cfg.InstanceID, os.Stdout)
	defer lg.Close()
	setLogLevel(lg, cfg.LogLevel)

	// Initialize shared store and run common migrations. The gateway is the
	// canonical startup location for shared schema so that other services can
	// assume the state store exists when they start.
	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		lg.Error(ctx, "failed to initialize store: %v", err)
		return
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		lg.Error(ctx, "failed to apply common migrations: %v", err)
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      mux,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
	}

	go func() {
		lg.InfoNoCtx("gateway starting addr=%s service=%s instance=%s", srv.Addr, cfg.ServiceName, cfg.InstanceID)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Error(ctx, "gateway failed: %v", err)
			cancel()
		}
	}()

	<-ctx.Done()
	lg.Info(context.Background(), "gateway shutting down")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		lg.Error(context.Background(), "gateway shutdown failed: %v", err)
	}
}

func setLogLevel(lg *logger.Logger, level string) {
	switch level {
	case "debug":
		lg.SetLevel(logrus.DebugLevel)
	case "warn":
		lg.SetLevel(logrus.WarnLevel)
	case "error":
		lg.SetLevel(logrus.ErrorLevel)
	default:
		lg.SetLevel(logrus.InfoLevel)
	}
}
