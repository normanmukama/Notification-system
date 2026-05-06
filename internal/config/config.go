package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Redis      RedisConfig
	Queue      QueueConfig
	Auth       AuthConfig
	Dispatcher DispatcherConfig
	Log        LogConfig
}

// ServerConfig contains HTTP server configuration
type ServerConfig struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// DatabaseConfig contains PostgreSQL configuration
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxConns        int
	MinConns        int
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// RedisConfig contains Redis configuration
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	Enabled  bool
}

// QueueConfig contains RabbitMQ configuration
type QueueConfig struct {
	URL     string
	Enabled bool
}

// AuthConfig contains authentication configuration
type AuthConfig struct {
	Mode      string // "jwt", "gateway", or "dev"
	JWKSUrl   string
	Issuer    string
	DevUserID string
	DevRoles  []string
}

// DispatcherConfig contains event dispatcher configuration
type DispatcherConfig struct {
	NumWorkers        int
	QueueSize         int
	DefaultTimeout    time.Duration
	MaxRetries        int
	InitialDelay      time.Duration
	BackoffMultiplier float64
}

// LogConfig contains logging configuration
type LogConfig struct {
	Level  string
	Format string // "json" or "console"
}

// LoadConfig loads configuration from environment and .env file
func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Set defaults
	setDefaults()

	// Read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
	}

	var config Config

	// Server
	config.Server = ServerConfig{
		Port:            viper.GetInt("SERVER_PORT"),
		ReadTimeout:     viper.GetDuration("SERVER_READ_TIMEOUT"),
		WriteTimeout:    viper.GetDuration("SERVER_WRITE_TIMEOUT"),
		ShutdownTimeout: viper.GetDuration("SERVER_SHUTDOWN_TIMEOUT"),
	}

	// Database
	config.Database = DatabaseConfig{
		Host:            viper.GetString("DB_HOST"),
		Port:            viper.GetInt("DB_PORT"),
		User:            viper.GetString("DB_USER"),
		Password:        viper.GetString("DB_PASSWORD"),
		Database:        viper.GetString("DB_NAME"),
		SSLMode:         viper.GetString("DB_SSLMODE"),
		MaxConns:        viper.GetInt("DB_MAX_CONNS"),
		MinConns:        viper.GetInt("DB_MIN_CONNS"),
		MaxConnLifetime: viper.GetDuration("DB_MAX_CONN_LIFETIME"),
		MaxConnIdleTime: viper.GetDuration("DB_MAX_CONN_IDLE_TIME"),
	}

	// Redis
	config.Redis = RedisConfig{
		Host:     viper.GetString("REDIS_HOST"),
		Port:     viper.GetInt("REDIS_PORT"),
		Password: viper.GetString("REDIS_PASSWORD"),
		DB:       viper.GetInt("REDIS_DB"),
		Enabled:  viper.GetBool("REDIS_ENABLED"),
	}

	// Queue
	config.Queue = QueueConfig{
		URL:     viper.GetString("RABBITMQ_URL"),
		Enabled: viper.GetBool("RABBITMQ_ENABLED"),
	}

	// Auth
	config.Auth = AuthConfig{
		Mode:      viper.GetString("AUTH_MODE"),
		JWKSUrl:   viper.GetString("AUTH_JWKS_URL"),
		Issuer:    viper.GetString("AUTH_ISSUER"),
		DevUserID: viper.GetString("AUTH_DEV_USER_ID"),
		DevRoles:  viper.GetStringSlice("AUTH_DEV_ROLES"),
	}

	// Dispatcher
	config.Dispatcher = DispatcherConfig{
		NumWorkers:        viper.GetInt("DISPATCHER_NUM_WORKERS"),
		QueueSize:         viper.GetInt("DISPATCHER_QUEUE_SIZE"),
		DefaultTimeout:    viper.GetDuration("DISPATCHER_DEFAULT_TIMEOUT"),
		MaxRetries:        viper.GetInt("DISPATCHER_MAX_RETRIES"),
		InitialDelay:      viper.GetDuration("DISPATCHER_INITIAL_DELAY"),
		BackoffMultiplier: viper.GetFloat64("DISPATCHER_BACKOFF_MULTIPLIER"),
	}

	// Log
	config.Log = LogConfig{
		Level:  viper.GetString("LOG_LEVEL"),
		Format: viper.GetString("LOG_FORMAT"),
	}

	return &config, nil
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("SERVER_PORT", 8080)
	viper.SetDefault("SERVER_READ_TIMEOUT", "30s")
	viper.SetDefault("SERVER_WRITE_TIMEOUT", "30s")
	viper.SetDefault("SERVER_SHUTDOWN_TIMEOUT", "30s")

	// Database defaults
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("DB_USER", "notification")
	viper.SetDefault("DB_PASSWORD", "notification")
	viper.SetDefault("DB_NAME", "notification_system")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_MAX_CONNS", 20)
	viper.SetDefault("DB_MIN_CONNS", 5)
	viper.SetDefault("DB_MAX_CONN_LIFETIME", "1h")
	viper.SetDefault("DB_MAX_CONN_IDLE_TIME", "10m")

	// Redis defaults
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", 6379)
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("REDIS_ENABLED", false)

	// Queue defaults
	viper.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	viper.SetDefault("RABBITMQ_ENABLED", false)

	// Auth defaults
	viper.SetDefault("AUTH_MODE", "dev")
	viper.SetDefault("AUTH_DEV_USER_ID", "dev-user")
	viper.SetDefault("AUTH_DEV_ROLES", []string{"admin"})

	// Dispatcher defaults
	viper.SetDefault("DISPATCHER_NUM_WORKERS", 100)
	viper.SetDefault("DISPATCHER_QUEUE_SIZE", 10000)
	viper.SetDefault("DISPATCHER_DEFAULT_TIMEOUT", "30s")
	viper.SetDefault("DISPATCHER_MAX_RETRIES", 5)
	viper.SetDefault("DISPATCHER_INITIAL_DELAY", "60s")
	viper.SetDefault("DISPATCHER_BACKOFF_MULTIPLIER", 2.0)

	// Log defaults
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")
}

// DSN returns the PostgreSQL connection string
func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode,
	)
}

// RedisAddr returns the Redis address
func (c *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
