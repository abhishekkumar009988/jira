package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/database"
	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/observability"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/workers"
)

func main() {
	cfg, err := configuration.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}
	logger := observability.NewLogger(cfg.LogLevel, "projectos-worker", cfg.AppEnv)
	metrics := observability.NewMetrics()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DatabasePoolMax, cfg.DatabasePoolMin)
	for attempt := 1; err != nil && attempt <= 15 && ctx.Err() == nil; attempt++ {
		logger.Warn("database not ready at worker startup; retrying", slog.Int("attempt", attempt), slog.String("error", err.Error()))
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
		}
		pool, err = database.Connect(ctx, cfg.DatabaseURL, cfg.DatabasePoolMax, cfg.DatabasePoolMin)
	}
	if err != nil {
		logger.Error("failed to connect to PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// Publish claimed outbox events to the shared Redis Pub/Sub channel so every subscribed
	// API instance delivers them to its authorized WebSocket clients.
	bus := realtime.NewEventBus(cfg.RedisURL, logger, nil)
	defer func() { _ = bus.Close() }()

	w := workers.NewOutboxWorkerWithPublisher(pool, "worker", logger, metrics, func(pubCtx context.Context, ev events.DomainEvent) error {
		if err := bus.Publish(pubCtx, ev); err != nil {
			return err
		}
		logger.Info("outbox_event_dispatched",
			slog.String("eventId", ev.ID),
			slog.String("type", ev.Type),
			slog.String("orgId", ev.OrganizationID),
			slog.String("entityType", ev.EntityType),
			slog.String("entityId", ev.EntityID),
			slog.String("busStatus", bus.Status()),
		)
		return nil
	})
	w.Run(ctx)
}
