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
)

func main() {
	// logger instance
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)) // nil means use the default config for handler

	// router
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("health check", "remote", r.RemoteAddr) //the logger instance logs into the terminal stdout
		w.Header().Set("Content-Type", "application/json")  // writes response header
		w.Write([]byte(`"status":"ok"` + "\n"))             // writes response body
	})

	srv := http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("wallet service listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil { // srv.Shutdown is responsible for shutting down gracefull it does all the steps.
		logger.Error("Shutdown failed", "err", err)
	}

	logger.Info("Server stopped")
}
