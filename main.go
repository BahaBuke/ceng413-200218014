package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"traceboard/internal/store"
	"traceboard/internal/store/memstore"
	"traceboard/internal/store/pgstore"
	"traceboard/internal/web"
)

const (
	shutdownGrace  = 20 * time.Second
	defaultPoolMax = 5
	limitPoolMax   = 100
)

type config struct {
	port        string
	databaseURL string
	poolMax     int32
}

func loadConfig(getenv func(string) string) config {
	c := config{
		port:        strings.TrimSpace(getenv("PORT")),
		databaseURL: strings.TrimSpace(getenv("DATABASE_URL")),
	}
	if c.port == "" {
		c.port = "8080"
	}
	c.poolMax = defaultPoolMax
	if raw := strings.TrimSpace(getenv("DB_POOL_MAX")); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 32); err == nil && n >= 1 && n <= limitPoolMax {
			c.poolMax = int32(n)
		} else {
			log.Printf("DB_POOL_MAX must be a number from 1 to %d; using %d", limitPoolMax, defaultPoolMax)
		}
	}
	return c
}

func openStore(ctx context.Context, c config) (store.Store, func(), bool, error) {
	if c.databaseURL == "" {
		log.Printf("DATABASE_URL is not set: running in demo mode with an in-memory store")
		return memstore.New(), func() {}, true, nil
	}
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		s, err := pgstore.Open(ctx, c.databaseURL, c.poolMax)
		if err == nil {
			return s, s.Close, false, nil
		}
		lastErr = err
		log.Printf("database not ready (attempt %d/10): %v", attempt, err)
		select {
		case <-ctx.Done():
			return nil, nil, false, ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
	return nil, nil, false, lastErr
}

func run(ctx context.Context, c config) error {
	st, closeStore, demo, err := openStore(ctx, c)
	if err != nil {
		return err
	}
	defer closeStore()

	handler, err := web.New(st, web.Options{DemoMode: demo})
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              ":" + c.port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on :%s (demo=%t)", c.port, demo)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	log.Printf("shutdown: signal received, draining for up to %s", shutdownGrace)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	log.Printf("shutdown: done")
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	applyMemoryLimit()
	if err := run(ctx, loadConfig(os.Getenv)); err != nil {
		log.Fatalf("traceboard: %v", err)
	}
}
