package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/qxblvde/Pricera/internal/adapters/auth"
	"github.com/qxblvde/Pricera/internal/adapters/kafka"
	"github.com/qxblvde/Pricera/internal/adapters/outbox"
	"github.com/qxblvde/Pricera/internal/adapters/postgres"
	"github.com/qxblvde/Pricera/internal/adapters/redis"
	"github.com/qxblvde/Pricera/internal/application"
	"github.com/qxblvde/Pricera/internal/config"
	"github.com/qxblvde/Pricera/internal/observability"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if cfg.Environment == "production" && cfg.OIDCJWKSURL == "" {
		logger.Error("OIDC_JWKS_URL is required in production")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTelemetry, err := observability.SetupTracing(ctx, cfg.OTLPEndpoint)
	if err != nil {
		logger.Error("tracing setup failed", "error", err)
		os.Exit(1)
	}
	defer shutdownTelemetry()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db); err != nil {
		logger.Error("database migration failed", "error", err)
		os.Exit(1)
	}

	cache := redis.New(cfg.RedisURL)
	repo := postgres.New(db)
	pricing := application.New(repo, cache, observability.Pricing{})
	authenticator := auth.New(cfg)
	servers := newServers(cfg.HTTPAddr, pricing, authenticator)

	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		logger.Error("grpc listen", "error", err)
		return
	}

	publisher := kafka.NewPublisher(cfg.KafkaBrokers)
	defer publisher.Close()
	dispatch := application.Dispatcher{Queue: repo, Publisher: publisher}
	consumer := kafka.NewConsumer(cfg.KafkaBrokers, application.Projector{Store: repo}, logger)
	var workers sync.WaitGroup
	workers.Go(func() { outbox.Run(ctx, dispatch, logger) })
	workers.Go(func() { consumer.Run(ctx) })

	servers.serve(ctx, stop, logger, listener)
	workers.Wait()
}
