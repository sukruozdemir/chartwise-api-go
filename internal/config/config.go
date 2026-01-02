package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App       AppConfig
	Log       LogConfig
	CORS      CORSConfig
	Server    ServerConfig
	RateLimit RateLimitConfig
	Cache     CacheConfig
	OHLCV     OHLCVConfig
}

type AppConfig struct {
	Name    string
	Env     string
	Port    string
	Version string
}

type LogConfig struct {
	Level  string
	Format string // json or console
}

type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

type ServerConfig struct {
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	MaxHeaderBytes    int
	EnableCompression bool
}

type RateLimitConfig struct {
	RequestsPerSecond int
	Burst             int
	Enabled           bool
}

type CacheConfig struct {
	Enabled      bool
	TTL          time.Duration
	MaxSize      int
	MaxInstances int
}

type OHLCVConfig struct {
	DefaultLimit    int
	RateLimitBuffer float64
	MaxWorkers      int
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	// Set defaults
	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		// It's okay if config file doesn't exist, we'll use env vars
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	config := &Config{
		App: AppConfig{
			Name:    viper.GetString("APP_NAME"),
			Env:     viper.GetString("APP_ENV"),
			Port:    viper.GetString("APP_PORT"),
			Version: viper.GetString("APP_VERSION"),
		},
		Log: LogConfig{
			Level:  viper.GetString("LOG_LEVEL"),
			Format: viper.GetString("LOG_FORMAT"),
		},
		CORS: CORSConfig{
			AllowedOrigins:   parseStringSlice(viper.GetString("CORS_ALLOWED_ORIGINS")),
			AllowedMethods:   parseStringSlice(viper.GetString("CORS_ALLOWED_METHODS")),
			AllowedHeaders:   parseStringSlice(viper.GetString("CORS_ALLOWED_HEADERS")),
			AllowCredentials: viper.GetBool("CORS_ALLOW_CREDENTIALS"),
			MaxAge:           viper.GetInt("CORS_MAX_AGE"),
		},
		Server: ServerConfig{
			ReadTimeout:       viper.GetDuration("SERVER_READ_TIMEOUT"),
			WriteTimeout:      viper.GetDuration("SERVER_WRITE_TIMEOUT"),
			IdleTimeout:       viper.GetDuration("SERVER_IDLE_TIMEOUT"),
			ShutdownTimeout:   viper.GetDuration("SERVER_SHUTDOWN_TIMEOUT"),
			MaxHeaderBytes:    viper.GetInt("SERVER_MAX_HEADER_BYTES"),
			EnableCompression: viper.GetBool("SERVER_ENABLE_COMPRESSION"),
		},
		RateLimit: RateLimitConfig{
			RequestsPerSecond: viper.GetInt("RATE_LIMIT_RPS"),
			Burst:             viper.GetInt("RATE_LIMIT_BURST"),
			Enabled:           viper.GetBool("RATE_LIMIT_ENABLED"),
		},
		Cache: CacheConfig{
			Enabled:      viper.GetBool("CACHE_ENABLED"),
			TTL:          viper.GetDuration("CACHE_TTL"),
			MaxSize:      viper.GetInt("CACHE_MAX_SIZE"),
			MaxInstances: viper.GetInt("CACHE_MAX_INSTANCES"),
		},
		OHLCV: OHLCVConfig{
			DefaultLimit:    viper.GetInt("OHLCV_DEFAULT_LIMIT"),
			RateLimitBuffer: viper.GetFloat64("OHLCV_RATE_LIMIT_BUFFER"),
			MaxWorkers:      viper.GetInt("OHLCV_MAX_WORKERS"),
		},
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

func setDefaults() {
	// App defaults
	viper.SetDefault("APP_NAME", "chartwise-api")
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_PORT", "8080")
	viper.SetDefault("APP_VERSION", "1.0.0")

	// Log defaults
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")

	// CORS defaults
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "*")
	viper.SetDefault("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
	viper.SetDefault("CORS_ALLOWED_HEADERS", "Content-Type,Authorization,X-Requested-With")
	viper.SetDefault("CORS_ALLOW_CREDENTIALS", "true")
	viper.SetDefault("CORS_MAX_AGE", "3600")

	// Server defaults
	viper.SetDefault("SERVER_READ_TIMEOUT", "15s")
	viper.SetDefault("SERVER_WRITE_TIMEOUT", "15s")
	viper.SetDefault("SERVER_IDLE_TIMEOUT", "60s")
	viper.SetDefault("SERVER_SHUTDOWN_TIMEOUT", "10s")
	viper.SetDefault("SERVER_MAX_HEADER_BYTES", "1048576") // 1MB
	viper.SetDefault("SERVER_ENABLE_COMPRESSION", "true")

	// Rate limit defaults
	viper.SetDefault("RATE_LIMIT_RPS", "100")
	viper.SetDefault("RATE_LIMIT_BURST", "200")
	viper.SetDefault("RATE_LIMIT_ENABLED", "true")

	// Cache defaults
	viper.SetDefault("CACHE_ENABLED", "true")
	viper.SetDefault("CACHE_TTL", "15m")
	viper.SetDefault("CACHE_MAX_SIZE", "100")
	viper.SetDefault("CACHE_MAX_INSTANCES", "10")

	// OHLCV defaults
	viper.SetDefault("OHLCV_DEFAULT_LIMIT", "1000")
	viper.SetDefault("OHLCV_RATE_LIMIT_BUFFER", "0.5") // Reduced from 1.1 to 0.5 (500ms to 50ms sleep)
	viper.SetDefault("OHLCV_MAX_WORKERS", "5")
}

func (c *Config) Validate() error {
	if c.App.Name == "" {
		return errors.New("APP_NAME is required")
	}
	if c.App.Port == "" {
		return errors.New("APP_PORT is required")
	}
	if c.Server.ReadTimeout <= 0 {
		return errors.New("SERVER_READ_TIMEOUT must be positive")
	}
	if c.Server.WriteTimeout <= 0 {
		return errors.New("SERVER_WRITE_TIMEOUT must be positive")
	}
	return nil
}

func (c *Config) IsProd() bool {
	return c.App.Env == "production"
}

func (c *Config) IsDev() bool {
	return c.App.Env == "development"
}

func parseStringSlice(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
