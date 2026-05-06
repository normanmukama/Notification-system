package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/SMSONE/notification-system/internal/handler"
	"github.com/SMSONE/notification-system/internal/server/middleware"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Server represents the HTTP server
type Server struct {
	router         *chi.Mux
	httpServer     *http.Server
	logger         zerolog.Logger
	webhookHandler *handler.WebhookHandler
	eventHandler   *handler.EventHandler
	healthHandler  *handler.HealthHandler
}

// NewServer creates a new HTTP server
func NewServer(
	webhookHandler *handler.WebhookHandler,
	eventHandler *handler.EventHandler,
	healthHandler *handler.HealthHandler,
	logger zerolog.Logger,
	port int,
) *Server {
	s := &Server{
		router:         chi.NewRouter(),
		webhookHandler: webhookHandler,
		eventHandler:   eventHandler,
		healthHandler:  healthHandler,
		logger:         logger,
	}

	// Setup middleware
	s.setupMiddleware()

	// Setup routes
	s.setupRoutes()

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      s.router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

// setupMiddleware configures middleware
func (s *Server) setupMiddleware() {
	s.router.Use(chimiddleware.RealIP)
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.Logger(s.logger))
	s.router.Use(middleware.Metrics)
	s.router.Use(middleware.Recovery(s.logger))
	s.router.Use(chimiddleware.Compress(5))
}

// setupRoutes configures routes
func (s *Server) setupRoutes() {
	// Swagger documentation
	s.router.Get("/swagger/*", httpSwagger.WrapHandler)

	// Health checks (no auth)
	s.router.Get("/health/live", s.healthHandler.Liveness)
	s.router.Get("/health/ready", s.healthHandler.Readiness)

	// Metrics (no auth)
	s.router.Handle("/metrics", promhttp.Handler())

	// API routes
	s.router.Route("/api/v1", func(r chi.Router) {
		// Webhooks
		r.Route("/webhooks", func(r chi.Router) {
			r.Post("/", s.webhookHandler.Create)
			r.Get("/", s.webhookHandler.List)
			r.Get("/{id}", s.webhookHandler.Get)
			r.Put("/{id}", s.webhookHandler.Update)
			r.Delete("/{id}", s.webhookHandler.Delete)
			r.Post("/{id}/test", s.webhookHandler.Test)
		})

		// Events
		r.Route("/events", func(r chi.Router) {
			r.Post("/", s.eventHandler.Publish)
			r.Get("/{id}/deliveries", s.eventHandler.GetDeliveries)
		})
	})
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.Info().
		Str("addr", s.httpServer.Addr).
		Msg("Starting HTTP server")

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// Stop gracefully stops the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info().Msg("Stopping HTTP server")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	s.logger.Info().Msg("HTTP server stopped")
	return nil
}
