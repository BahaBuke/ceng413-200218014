package pgstore

import (
	"context"
	"os"
	"testing"

	"traceboard/internal/store"
	"traceboard/internal/store/storetest"
)

func TestConformance(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	storetest.Run(t, func(t *testing.T) store.Store {
		s, err := Open(ctx, url, 3)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		t.Cleanup(s.Close)
		if got := s.pool.Config().MaxConns; got != 3 {
			t.Fatalf("pool size: %d", got)
		}
		if _, err := s.pool.Exec(ctx, `TRUNCATE projects, epics, sprints, requirements, test_cases,
			test_case_requirements, test_steps, test_runs, run_steps RESTART IDENTITY CASCADE`); err != nil {
			t.Fatalf("truncate: %v", err)
		}
		return s
	})
}

func TestOpenErrors(t *testing.T) {
	if _, err := Open(context.Background(), "not a url ::", 5); err == nil {
		t.Fatalf("bad url should fail")
	}
}
