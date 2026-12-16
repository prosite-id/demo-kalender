// Package config reads the service settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds the settings the process needs when it starts.
type Config struct {
	// HTTPPort is the TCP port the REST API listens on.
	HTTPPort int
}

// NewConfig reads PORT (default 8080) and rejects a value that is not a valid TCP port.
func NewConfig() (*Config, error) {
	port := 8080
	if raw := os.Getenv("PORT"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p < 1 || p > 65535 {
			return nil, fmt.Errorf("config - NewConfig: PORT must be a number from 1 to 65535, got %q", raw)
		}
		port = p
	}
	return &Config{HTTPPort: port}, nil
}
