package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
)

func TestEnvOrDefault(t *testing.T) {
	for _, value := range []string{"", ":9090"} {
		t.Setenv("HTTP_ADDR", value)
		want := value
		if want == "" {
			want = ":8080"
		}
		if got := envOrDefault("HTTP_ADDR", ":8080"); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

func TestRun(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	t.Run("cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := run(ctx, &http.Server{Addr: "127.0.0.1:0"}, logger); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("bind failure", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		if err := run(context.Background(), &http.Server{Addr: listener.Addr().String()}, logger); err == nil {
			t.Fatal("expected bind failure")
		}
	})
}
