package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/projectos/api/internal/auth"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/database"
	"github.com/projectos/api/internal/email"
	"github.com/projectos/api/internal/handlers"
	"github.com/projectos/api/internal/middleware"
	"github.com/projectos/api/internal/observability"
	"github.com/projectos/api/internal/org"
	"github.com/projectos/api/internal/phase4"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/repositories"
	"github.com/projectos/api/internal/services"
	"github.com/projectos/api/internal/workers"
)

func main() {
	cfg, err := configuration.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	logger := observability.NewLogger(cfg.LogLevel, "projectos-api", cfg.AppEnv)
	metrics := observability.NewMetrics()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DatabasePoolMax, cfg.DatabasePoolMin)
	for attempt := 1; err != nil && attempt <= 15 && ctx.Err() == nil; attempt++ {
		logger.Warn("database not ready at startup; retrying", slog.Int("attempt", attempt), slog.String("error", err.Error()))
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

	redisCache := cache.New(cfg.RedisURL, logger, metrics)
	defer func() { _ = redisCache.Close() }()

	hub := realtime.NewHub(logger, metrics)
	bus := realtime.NewEventBus(cfg.RedisURL, logger, hub.Broadcast)
	defer func() { _ = bus.Close() }()
	go bus.Subscribe(ctx, hub.Broadcast)

	var mailer email.Sender = email.NewLocalCaptureSender(pool)
	if cfg.SMTPHost != "" {
		mailer = email.NewSMTPSender(pool, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	}
	authSvc := auth.NewService(pool, cfg, redisCache, hub, mailer, logger)
	orgSvc := org.NewService(pool, cfg, redisCache, hub, mailer, logger)
	phase4Svc := phase4.NewService(pool, logger)

	repo := repositories.NewPostgresRepo(pool)
	svc := services.New(repo, redisCache, cfg)
	h := handlers.New(svc, pool, redisCache, hub, cfg, logger)
	h.SetEventBus(bus)

	// Start in-process outbox dispatcher publishing to the shared Redis Pub/Sub channel.
	// Standalone cmd/worker uses the EXACT SAME RedisEventBus so whichever process claims
	// an outbox event, every subscribed API instance receives it and broadcasts to authorized sockets.
	outbox := workers.NewOutboxWorkerWithPublisher(pool, "api", logger, metrics, bus.Publish)
	h.SetNotifier(outbox.Notify)
	orgSvc.SetNotifier(outbox.Notify)
	phase4Svc.SetNotifier(outbox.Notify)
	go outbox.Run(ctx)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recover(logger))
	r.Use(middleware.SecureHeaders)
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.StructuredLogger(logger, metrics))
	r.Use(middleware.BodyLimit(cfg.MaxRequestBodyBytes))
	r.Use(chimw.Timeout(cfg.RequestTimeout))

	// Separated rate limiting: strict per-IP on auth endpoints (60/min),
	// independent per-session/user quota on business APIs (1200/min, NAT/office-safe),
	// plus a high per-IP safety ceiling (5000/min).
	r.Use(middleware.DualRateLimit(60, 1200, 5000, time.Minute))

	// Public operational endpoints
	r.Get("/health/live", h.HealthLive)
	r.Get("/health/ready", h.HealthReady)
	r.Get("/metrics", metrics.Handler())

	// Public Phase 3 Auth routes (registration, login, email verify, password reset, OAuth)
	r.Route("/api/v1", func(api chi.Router) {
		api.Group(func(pub chi.Router) {
			authSvc.RegisterRoutes(pub, chi.NewRouter())
		})

		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Authenticate(cfg, pool))

			// Register authenticated auth + org/RBAC/employee/audit routes
			authSvc.RegisterRoutes(chi.NewRouter(), protected)
			orgSvc.RegisterRoutes(protected)
			orgSvc.RegisterExtraRoutes(protected)
			orgSvc.RegisterRCRoutes(protected)
			phase4Svc.RegisterRoutes(protected)
			phase4Svc.RegisterExtraRoutes(protected)

			protected.Get("/me", h.Me)
			protected.Get("/organizations", h.ListOrganizations)
			protected.Get("/organizations/{organizationId}", h.GetOrganization)
			protected.Get("/organizations/{organizationId}/members", h.ListOrganizationMembers)

			protected.Get("/metadata/work-types", h.ListWorkTypes)
			protected.Get("/metadata/statuses", h.ListStatuses)

			protected.Get("/projects", h.ListProjects)
			protected.Post("/projects", h.CreateProject)
			protected.Get("/projects/{id}", h.GetProject)
			protected.Patch("/projects/{id}", h.UpdateProject)
			protected.Post("/projects/{id}/archive", h.ArchiveProject)
			protected.Post("/projects/{id}/restore", h.RestoreProject)
			protected.Get("/admin/outbox/status", h.OutboxStatus)

			protected.Get("/work-items", h.ListWorkItems)
			protected.Post("/work-items", h.CreateWorkItem)
			protected.Get("/work-items/{id}", h.GetWorkItem)
			protected.Patch("/work-items/{id}", h.UpdateWorkItem)
			protected.Get("/work-items/{id}/history", h.GetWorkItemHistory)
			protected.Get("/work-items/{id}/transitions", h.GetAvailableTransitions)
			protected.Post("/work-items/{id}/transitions", h.TransitionWorkItem)

			protected.Get("/work-items/{id}/comments", h.ListComments)
			protected.Post("/work-items/{id}/comments", h.CreateComment)

			protected.Get("/boards", h.ListBoards)
			protected.Get("/boards/{id}", h.GetBoard)
			protected.Get("/boards/{id}/items", h.GetBoardItems)
			protected.Patch("/boards/{id}/item-position", h.MoveBoardItem)

			protected.Get("/dashboard/summary", h.DashboardSummary)
			protected.Get("/dashboard/activity", h.DashboardActivity)
			protected.Get("/dashboard/project-progress", h.DashboardProjectProgress)

			protected.Get("/search", h.Search)

			protected.Get("/notifications", h.ListNotifications)
			protected.Patch("/notifications/{id}/read", h.MarkNotificationRead)

			protected.Get("/preferences", h.GetPreferences)
			protected.Patch("/preferences", h.UpdatePreferences)

			protected.Get("/realtime", h.RealtimeWS)
		})
	})

	addr := fmt.Sprintf(":%d", cfg.APIPort)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("projectos-api listening", slog.String("addr", addr), slog.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down projectos-api gracefully")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown error", slog.String("error", err.Error()))
	}
}
