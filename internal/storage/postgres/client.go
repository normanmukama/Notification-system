package postgres

import (
	"context"
	"fmt"

	"github.com/SMSONE/notification-system/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

// Client wraps the PostgreSQL connection pool
type Client struct {
	pool   *pgxpool.Pool
	logger zerolog.Logger
}

// NewClient creates a new PostgreSQL client with connection pool
func NewClient(ctx context.Context, cfg config.DatabaseConfig, logger zerolog.Logger) (*Client, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Set pool configuration
	poolConfig.MaxConns = int32(cfg.MaxConns)
	poolConfig.MinConns = int32(cfg.MinConns)
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info().Msg("Database connection established")

	return &Client{
		pool:   pool,
		logger: logger,
	}, nil
}

// Close closes the database connection pool
func (c *Client) Close() {
	c.pool.Close()
	c.logger.Info().Msg("Database connection closed")
}

// Pool returns the underlying connection pool
func (c *Client) Pool() *pgxpool.Pool {
	return c.pool
}

// Ping checks if the database is reachable
func (c *Client) Ping(ctx context.Context) error {
	return c.pool.Ping(ctx)
}
