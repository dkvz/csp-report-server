// Package config loads the server configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	// DefaultLogFile is used when LOG_FILE is unset or empty.
	DefaultLogFile = "./csp.log"
	// DefaultPort is used when PORT is unset or empty.
	DefaultPort = "6000"
)

// Config holds the runtime configuration of the report server.
type Config struct {
	LogFile string
	Port    string
}

// Load reads the configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		LogFile: envOrDefault("LOG_FILE", DefaultLogFile),
		Port:    envOrDefault("PORT", DefaultPort),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string {
	return ":" + c.Port
}

// Validate checks that the configured port and log file are usable.
func (c Config) Validate() error {
	if c.LogFile == "" {
		return fmt.Errorf("LOG_FILE must not be empty")
	}
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 70 || port > 65535 {
		return fmt.Errorf("PORT must be a number between 71 and 65535, got %q", c.Port)
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
