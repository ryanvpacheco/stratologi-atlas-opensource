// Package config handles application configuration loaded from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration values.
type Config struct {
	// DatabaseURL is the full PostgreSQL connection string.
	// Expected format: postgresql://user:password@host:port/dbname?sslmode=require
	DatabaseURL string

	// ServerPort is the TCP port the HTTP server will listen on.
	ServerPort string

	// MaxDBConnections is the maximum number of connections in the pool.
	MaxDBConnections int32

	// MinDBConnections is the minimum number of idle connections in the pool.
	MinDBConnections int32

	// GinMode controls Gin's log verbosity: "debug", "release", or "test".
	GinMode string
}

// Load reads configuration from environment variables and returns a Config.
// Returns an error if any required variable is missing or invalid.
func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	maxConns := int32(10)
	if v := os.Getenv("DB_MAX_CONNECTIONS"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("DB_MAX_CONNECTIONS must be an integer: %w", err)
		}
		maxConns = int32(n)
	}

	minConns := int32(2)
	if v := os.Getenv("DB_MIN_CONNECTIONS"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("DB_MIN_CONNECTIONS must be an integer: %w", err)
		}
		minConns = int32(n)
	}

	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = "release"
	}

	return &Config{
		DatabaseURL:      dbURL,
		ServerPort:       port,
		MaxDBConnections: maxConns,
		MinDBConnections: minConns,
		GinMode:          ginMode,
	}, nil
}
