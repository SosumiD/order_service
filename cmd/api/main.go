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

	"example.com/order-service/internal/handler"
	"example.com/order-service/internal/repository/postgres"
	"example.com/order-service/internal/service"
	"example.com/order-service/internal/transition"
	"example.com/order-service/migrations"
	statuspb "example.com/order-service/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := start(logger); err != nil {
		logger.Error("service stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func start(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	auth, err := handler.NewAuth(os.Getenv("JWT_SECRET"), os.Getenv("WRITER_PASSWORD"), os.Getenv("READER_PASSWORD"))
	if err != nil {
		return err
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	db, err := postgres.Open(startup, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = migrations.Apply(startup, db, "up"); err != nil {
		return err
	}
	logger.Info("database migrations applied")
	conn, err := grpc.NewClient(envOrDefault("GRPC_ADDR", "localhost:50051"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	result, err := healthpb.NewHealthClient(conn).Check(startup, &healthpb.HealthCheckRequest{}, grpc.WaitForReady(true))
	if err != nil {
		return err
	}
	if result.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return errors.New("gRPC service not ready")
	}
	cancel()
	svc := service.NewOrderService(postgres.New(db)).WithChecker(transition.Checker(statuspb.NewStatusServiceClient(conn)))
	server := &http.Server{Addr: envOrDefault("HTTP_ADDR", ":8080"), Handler: handler.NewRouterWithAuth(svc, logger, auth), ReadHeaderTimeout: 5 * time.Second}
	err = run(ctx, server, logger)
	return err
}

func run(ctx context.Context, server *http.Server, logger *slog.Logger) error {
	done := make(chan error, 1)
	go func() {
		logger.Info("starting HTTP server", slog.String("address", server.Addr))
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	logger.Info("HTTP server stopped gracefully")
	return nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
