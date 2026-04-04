package config

import (
	"fmt"
	"time"
)

type ObservabilityConfig struct { // parent struct
	ServiceName  string             `koanf:"service_name" validate:"required"`  // name of our app
	Environment  string             `koanf:"environment" validate:"required"`   // Local/Production
	Logging      LoggingConfig      `koanf:"logging" validate:"required"`       // Logging format
	NewRelic     NewRelicConfig     `koanf:"new_relic" validate:"required"`     // all the service providers we are using for our observability needs
	HealthChecks HealthChecksConfig `koanf:"health_checks" validate:"required"` // Healthcheck format
}

type LoggingConfig struct {
	Level              string        `koanf:"level" validate:"required"`  // debug/production level
	Format             string        `koanf:"format" validate:"required"` // console/json
	SlowQueryThreshold time.Duration `koanf:"slow_query_threshold"`       // if for a particular database operation it takes more time then threshold
}

type NewRelicConfig struct {
	LicenseKey                string `koanf:"license_key" validate:"required"`
	AppLogForwardingEnabled   bool   `koanf:"app_log_forwarding_enabled"`
	DistributedTracingEnabled bool   `koanf:"distributed_tracing_enabled"`
	DebugLogging              bool   `koanf:"debug_logging"`
}

type HealthChecksConfig struct { // to check that all the things are running normal or not
	Enabled  bool          `koanf:"enabled"`
	Interval time.Duration `koanf:"interval" validate:"min=1s"`
	Timeout  time.Duration `koanf:"timeout" validate:"min=1s"`
	Checks   []string      `koanf:"checks"`
}

// If observability related data is not provided in our .env file then we set some default values
func DefaultObservabilityConfig() *ObservabilityConfig {
	return &ObservabilityConfig{
		ServiceName: "boilerplate",
		Environment: "development",
		Logging: LoggingConfig{
			Level:              "info",
			Format:             "json",
			SlowQueryThreshold: 100 * time.Millisecond,
		},
		NewRelic: NewRelicConfig{
			LicenseKey:                "",
			AppLogForwardingEnabled:   true,
			DistributedTracingEnabled: true,
			DebugLogging:              false, // Disabled by default to avoid mixed log formats
		},
		HealthChecks: HealthChecksConfig{
			Enabled:  true,
			Interval: 30 * time.Second,
			Timeout:  5 * time.Second,
			Checks:   []string{"database", "redis"},
		},
	}
}

// Function for validating our configs
func (c *ObservabilityConfig) Validate() error {
	if c.ServiceName == "" {
		return fmt.Errorf("service_name is required")
	}

	// Validate log level
	validLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}
	if !validLevels[c.Logging.Level] {
		return fmt.Errorf("invalid logging level: %s (must be one of: debug, info, warn, error)", c.Logging.Level)
	}

	// Validate slow query threshold
	if c.Logging.SlowQueryThreshold < 0 {
		return fmt.Errorf("logging slow_query_threshold must be non-negative")
	}

	return nil
}

// Function for getting the log level
func (c *ObservabilityConfig) GetLogLevel() string {
	switch c.Environment {
	case "production":
		if c.Logging.Level == "" {
			return "info"
		}
	case "development":
		if c.Logging.Level == "" {
			return "debug"
		}
	}
	return c.Logging.Level
}

// To check whether this environment is produnction or not
func (c *ObservabilityConfig) IsProduction() bool {
	return c.Environment == "production"
}
