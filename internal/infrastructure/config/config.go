// Package config loads the service configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config is the root service configuration.
type Config struct {
	HTTP HTTPConfig `mapstructure:"http"`
	Log  LogConfig  `mapstructure:"log"`
}

// HTTPConfig configures the HTTP server.
type HTTPConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// LogConfig configures logging.
type LogConfig struct {
	Level string `mapstructure:"level"`
}

// Load reads the configuration from the BASE_GO_PROJECT_* environment
// variables. Every key registers a default so AutomaticEnv can resolve it,
// then the result is validated.
func Load() (Config, error) {
	v := viper.New()
	v.SetEnvPrefix("BASE_GO_PROJECT")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.SetDefault("http.host", "0.0.0.0")
	v.SetDefault("http.port", 8080)
	v.SetDefault("log.level", "info")

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: unmarshal: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate enforces the configuration invariants and returns every violation.
func (c Config) Validate() error {
	var errs []error
	if c.HTTP.Host == "" {
		errs = append(errs, errors.New("config: http.host must not be empty"))
	}
	if c.HTTP.Port <= 0 || c.HTTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("config: http.port %d must be in [1, 65535]", c.HTTP.Port))
	}
	switch strings.ToLower(c.Log.Level) {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("config: log.level %q must be one of debug, info, warn, error", c.Log.Level))
	}
	return errors.Join(errs...)
}
