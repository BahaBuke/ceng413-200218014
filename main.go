// Command okan-showcase serves an unofficial student showcase site for the
// Okan University Computer Engineering Department (CENG413 course project).
//
// All configuration comes from environment variables (see config.go and
// docs/ARCHITECTURE.md). The process is stateless: nothing is written to disk.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// shutdownGrace is how long in-flight requests may run after SIGTERM.
const shutdownGrace = 20 * time.Second

func main() {
	cfg := loadConfig(os.Getenv)

	handler, err := newServer(cfg)
	if err != nil {
		log.Fatalf("startup: %v", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      45 * time.Second, // chat calls may take up to 30s
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on :%s (ai=%t mail=%t sso=%t)",
			cfg.Port, cfg.AI.Enabled(), cfg.Mail.Enabled(), cfg.Auth.Enabled())
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	case <-ctx.Done():
		log.Printf("shutdown: signal received, draining for up to %s", shutdownGrace)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
		log.Printf("shutdown: done")
	}
}
