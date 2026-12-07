package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	c := loadConfig(func(string) string { return "" })
	if c.port != "8080" || c.databaseURL != "" || c.poolMax != defaultPoolMax {
		t.Fatalf("defaults: %+v", c)
	}
	env := map[string]string{"PORT": " 9000 ", "DATABASE_URL": "postgres://db/app", "DB_POOL_MAX": " 12 "}
	c = loadConfig(func(k string) string { return env[k] })
	if c.port != "9000" || c.databaseURL != "postgres://db/app" || c.poolMax != 12 {
		t.Fatalf("from env: %+v", c)
	}
	for _, bad := range []string{"0", "-3", "101", "lots", "2147483648"} {
		c = loadConfig(func(k string) string {
			if k == "DB_POOL_MAX" {
				return bad
			}
			return ""
		})
		if c.poolMax != defaultPoolMax {
			t.Fatalf("DB_POOL_MAX=%q should fall back to %d, got %d", bad, defaultPoolMax, c.poolMax)
		}
	}
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func TestRunServesAndShutsDown(t *testing.T) {
	port := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx, config{port: port}) }()

	var resp *http.Response
	var err error
	for i := 0; i < 50; i++ {
		resp, err = http.Get("http://127.0.0.1:" + port + "/readyz")
		if err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("server did not start: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("readyz: %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run returned %v", err)
		}
	case <-time.After(shutdownGrace + time.Second):
		t.Fatalf("server did not shut down")
	}
}

func TestRunFailsOnBadPort(t *testing.T) {
	if err := run(context.Background(), config{port: "not-a-port"}); err == nil {
		t.Fatalf("an invalid port must fail")
	}
}

func TestOpenStoreStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, _, err := openStore(ctx, config{databaseURL: "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}
