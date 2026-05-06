package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/SMSONE/notification-system/docs"
	"github.com/SMSONE/notification-system/internal/config"
	"github.com/SMSONE/notification-system/internal/dispatcher"
	"github.com/SMSONE/notification-system/internal/handler"
	"github.com/SMSONE/notification-system/internal/server"
	"github.com/SMSONE/notification-system/internal/service"
	"github.com/SMSONE/notification-system/internal/storage/postgres"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

//	@title						Event Notification System API
//	@version					1.0
//	@description				A production-ready webhook delivery system for event notifications
//	@termsOfService				http://swagger.io/terms/
//	@contact.name				API Support
//	@contact.email				support@notification-system.com
//	@license.name				MIT
//	@license.url				https://opensource.org/licenses/MIT
//	@host						localhost:8080
//	@BasePath					/api/v1
//	@schemes					http https
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				JWT Authorization header using the Bearer scheme. Example: "Bearer {token}"

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Setup logger
	logger := setupLogger(cfg.Log)
	logger.Info().Msg("Starting Notification System")

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize database
	dbClient, err := postgres.NewClient(ctx, cfg.Database, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer dbClient.Close()

	// Initialize stores
	webhookStore := postgres.NewWebhookStore(dbClient.Pool())
	eventStore := postgres.NewEventStore(dbClient.Pool())
	deliveryStore := postgres.NewDeliveryStore(dbClient.Pool())

	// Initialize validator
	validate := validator.New()

	// Initialize dispatcher
	disp := dispatcher.NewDispatcher(
		deliveryStore,
		webhookStore,
		eventStore,
		logger,
		cfg.Dispatcher.NumWorkers,
		cfg.Dispatcher.QueueSize,
	)
	disp.Start(ctx)
	defer disp.Stop()

	// Initialize services
	webhookService := service.NewWebhookService(webhookStore, disp, validate, logger)
	eventService := service.NewEventService(eventStore, webhookStore, deliveryStore, disp, validate, logger)

	// Initialize handlers
	webhookHandler := handler.NewWebhookHandler(webhookService, logger)
	eventHandler := handler.NewEventHandler(eventService, logger)
	healthHandler := handler.NewHealthHandler(
		func(ctx context.Context) error { return dbClient.Ping(ctx) },
		nil, // Redis ping (optional)
		logger,
	)

	// Initialize HTTP server
	srv := server.NewServer(
		webhookHandler,
		eventHandler,
		healthHandler,
		logger,
		cfg.Server.Port,
	)

	// Start server in goroutine
	go func() {
		if err := srv.Start(); err != nil {
			logger.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Stop(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("Server shutdown failed")
	}

	logger.Info().Msg("Server exited")
}

func setupLogger(cfg config.LogConfig) zerolog.Logger {
	// Set log level
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Set format
	if cfg.Format == "console" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	}

	return log.Logger
}
