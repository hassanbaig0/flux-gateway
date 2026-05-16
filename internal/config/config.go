package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Default configuration values
const (
	defaultHTTPAddr    = ":8080"
	defaultServiceName = "flux-gateway"
	defaultLogLevel    = "info"
)

var (
	defaultHTTPReadTimeout  = 10 * time.Second
	defaultHTTPWriteTimeout = 10 * time.Second
)

// Config holds all configuration for the gateway service loaded from environment variables.
type Config struct {
	// Database configuration
	DBURL       string
	DBUser      string
	DBPassword  string
	DatabaseURL string

	// NATS/Event bus configuration
	NatsURL string

	// HTTP server configuration
	HTTPAddr         string
	HTTPReadTimeout  time.Duration
	HTTPWriteTimeout time.Duration

	// Service configuration
	ServiceName string
	InstanceID  string
	LogLevel    string
}

// Load reads configuration from environment variables.
// It validates required fields and sets sensible defaults for optional ones.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to load .env: %w", err)
	}

	databaseURL, err := buildDatabaseURL(
		os.Getenv("DB_URL"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
	)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		// Required fields
		DBURL:       os.Getenv("DB_URL"),
		DBUser:      os.Getenv("DB_USER"),
		DBPassword:  os.Getenv("DB_PASSWORD"),
		DatabaseURL: databaseURL,
		NatsURL:     os.Getenv("NATS_URL"),

		// Optional fields with defaults
		HTTPAddr:    getEnvOrDefault("HTTP_ADDR", ":8080"),
		ServiceName: getEnvOrDefault("SERVICE_NAME", "flux-gateway"),
		InstanceID:  getEnvOrDefault("INSTANCE_ID", getHostname()),
		LogLevel:    getEnvOrDefault("LOG_LEVEL", "info"),
	}

	// Parse timeout configurations
	readTimeoutMs := getEnvOrDefaultInt("HTTP_READ_TIMEOUT_MS", 10000)
	cfg.HTTPReadTimeout = time.Duration(readTimeoutMs) * time.Millisecond

	writeTimeoutMs := getEnvOrDefaultInt("HTTP_WRITE_TIMEOUT_MS", 10000)
	cfg.HTTPWriteTimeout = time.Duration(writeTimeoutMs) * time.Millisecond

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks that all required configuration fields are set.
func (c *Config) Validate() error {
	if c.DBURL == "" {
		return fmt.Errorf("DB_URL is required")
	}
	if c.DBUser == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.DBPassword == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	if c.DatabaseURL == "" {
		return fmt.Errorf("database URL cannot be constructed from DB_URL, DB_USER, and DB_PASSWORD")
	}
	if c.NatsURL == "" {
		return fmt.Errorf("NATS_URL is required")
	}
	if c.HTTPAddr == "" {
		return fmt.Errorf("HTTP_ADDR cannot be empty")
	}
	return nil
}

// getEnvOrDefault returns the environment variable value if set, otherwise returns the default.
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvOrDefaultInt returns the environment variable as an int if set, otherwise returns the default.
func getEnvOrDefaultInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// getHostname returns the hostname or a fallback value.
func getHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown-host"
	}
	return hostname
}

func buildDatabaseURL(baseURL, user, password string) (string, error) {
	if baseURL == "" || user == "" || password == "" {
		return "", nil
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("invalid DB_URL: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("DB_URL must include scheme and host")
	}

	parsed.User = url.UserPassword(user, password)
	return parsed.String(), nil
}
