// =============================================================================
// Package: config
// File: config.go
// =============================================================================
//
// PURPOSE:
// This package handles all application configuration. It loads settings from
// environment variables and provides a centralized Config struct that other
// parts of the application can use.
//
// WHY IS THIS IMPORTANT?
// - Centralized configuration makes it easy to manage settings
// - Environment variables allow different configs for dev/staging/production
// - Validation ensures the app won't start with missing critical settings
//
// EXPRESS.JS EQUIVALENT:
// In Express, you might use dotenv and access process.env directly:
//
//   require('dotenv').config();
//   const port = process.env.PORT || 3000;
//   const dbUrl = process.env.DATABASE_URL;
//
// In Go, we create a structured Config object for type safety and validation.
//
// =============================================================================

package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// =============================================================================
// CONFIG STRUCT
// =============================================================================
// This struct holds ALL configuration for the application.
// Think of it as a typed version of process.env in Node.js.
//
// Benefits over process.env:
// - Type safety (port is int, not string)
// - IDE autocomplete
// - Compile-time checks
// - Default values
// =============================================================================

type Config struct {
	App       AppConfig       // Application settings
	Database  DatabaseConfig  // PostgreSQL settings
	Redis     RedisConfig     // Redis settings
	JWT       JWTConfig       // Authentication settings
	CORS      CORSConfig      // Cross-Origin settings
	RateLimit RateLimitConfig // Rate limiting settings
	Log       LogConfig       // Logging settings
}

// AppConfig contains general application settings
// Express.js equivalent: These would be scattered across your app
type AppConfig struct {
	Name  string // Application name (used in logs, responses)
	Env   string // Environment: development, staging, production
	Port  int    // Port to listen on (Express: app.listen(port))
	Debug bool   // Enable debug mode
}

// DatabaseConfig contains PostgreSQL connection settings
// Express.js equivalent: Pool configuration in pg or Sequelize
type DatabaseConfig struct {
	Host            string        // Database host
	Port            int           // Database port
	User            string        // Database user
	Password        string        // Database password
	Name            string        // Database name
	SSLMode         string        // SSL mode (disable, require, verify-full)
	MaxOpenConns    int           // Maximum open connections (pool size)
	MaxIdleConns    int           // Maximum idle connections
	ConnMaxLifetime time.Duration // Maximum connection lifetime
}

// DSN returns the PostgreSQL connection string
// Express.js equivalent: The connection string you'd pass to pg.Pool
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// RedisConfig contains Redis connection settings
// Express.js equivalent: ioredis or redis client options
type RedisConfig struct {
	Host     string // Redis host
	Port     int    // Redis port
	Password string // Redis password (empty if none)
	DB       int    // Redis database number (0-15)
	TLS      bool   // Enable TLS/SSL (required for Upstash, etc.)
}

// Addr returns the Redis address in host:port format
func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// JWTConfig contains JWT authentication settings
// Express.js equivalent: Options you'd pass to jsonwebtoken
type JWTConfig struct {
	Secret             string        // Secret key for signing tokens
	AccessTokenExpiry  time.Duration // How long access tokens are valid
	RefreshTokenExpiry time.Duration // How long refresh tokens are valid
}

// CORSConfig contains Cross-Origin Resource Sharing settings
// Express.js equivalent: cors() middleware options
type CORSConfig struct {
	AllowedOrigins []string // List of allowed origins
}

// RateLimitConfig contains rate limiting settings
// Express.js equivalent: express-rate-limit options
type RateLimitConfig struct {
	Requests int           // Maximum requests per window
	Window   time.Duration // Time window for rate limiting
}

// LogConfig contains logging settings
type LogConfig struct {
	Level  string // Minimum log level: debug, info, warn, error
	Format string // Output format: json, console
}

// =============================================================================
// LOAD CONFIGURATION
// =============================================================================
// Load reads configuration from environment variables and returns a Config struct.
//
// EXPRESS.JS EQUIVALENT:
//   require('dotenv').config();
//   // Then access via process.env.VARIABLE_NAME
//
// Go approach:
// - Uses Viper library (industry standard for Go config)
// - Automatically reads from .env file
// - Provides defaults for missing values
// - Returns a structured Config object
// =============================================================================

func Load() (*Config, error) {
	// -------------------------------------------------------------------------
	// STEP 1: Tell Viper where to look for config
	// -------------------------------------------------------------------------
	// Viper can read from: environment variables, .env files, JSON, YAML, etc.

	// Set the config file name (without extension)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	// Look for .env in the current directory and parent directories
	viper.AddConfigPath(".")
	viper.AddConfigPath("..")
	viper.AddConfigPath("../..")

	// -------------------------------------------------------------------------
	// STEP 2: Enable automatic environment variable binding
	// -------------------------------------------------------------------------
	// This allows environment variables to override .env file values
	// Useful for Docker/Kubernetes where you set env vars directly
	viper.AutomaticEnv()

	// -------------------------------------------------------------------------
	// STEP 3: Set default values
	// -------------------------------------------------------------------------
	// These are used if no environment variable is set
	// Express.js equivalent: const port = process.env.PORT || 3000;

	setDefaults()

	// -------------------------------------------------------------------------
	// STEP 4: Read the configuration file
	// -------------------------------------------------------------------------
	// Don't fail if .env file doesn't exist (we have defaults and env vars)
	if err := viper.ReadInConfig(); err != nil {
		// It's okay if .env doesn't exist in production (use env vars instead)
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	// -------------------------------------------------------------------------
	// STEP 5: Build and return the Config struct
	// -------------------------------------------------------------------------
	config := &Config{
		App: AppConfig{
			Name:  viper.GetString("APP_NAME"),
			Env:   viper.GetString("APP_ENV"),
			Port:  viper.GetInt("APP_PORT"),
			Debug: viper.GetBool("APP_DEBUG"),
		},
		Database: DatabaseConfig{
			Host:            viper.GetString("DB_HOST"),
			Port:            viper.GetInt("DB_PORT"),
			User:            viper.GetString("DB_USER"),
			Password:        viper.GetString("DB_PASSWORD"),
			Name:            viper.GetString("DB_NAME"),
			SSLMode:         viper.GetString("DB_SSLMODE"),
			MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),
			MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),
			ConnMaxLifetime: viper.GetDuration("DB_CONN_MAX_LIFETIME"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetInt("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
			TLS:      viper.GetBool("REDIS_TLS"),
		},
		JWT: JWTConfig{
			Secret:             viper.GetString("JWT_SECRET"),
			AccessTokenExpiry:  viper.GetDuration("JWT_ACCESS_TOKEN_EXPIRY"),
			RefreshTokenExpiry: viper.GetDuration("JWT_REFRESH_TOKEN_EXPIRY"),
		},
		CORS: CORSConfig{
			AllowedOrigins: viper.GetStringSlice("CORS_ALLOWED_ORIGINS"),
		},
		RateLimit: RateLimitConfig{
			Requests: viper.GetInt("RATE_LIMIT_REQUESTS"),
			Window:   viper.GetDuration("RATE_LIMIT_WINDOW"),
		},
		Log: LogConfig{
			Level:  viper.GetString("LOG_LEVEL"),
			Format: viper.GetString("LOG_FORMAT"),
		},
	}

	// -------------------------------------------------------------------------
	// STEP 6: Validate critical settings
	// -------------------------------------------------------------------------
	if err := config.validate(); err != nil {
		return nil, err
	}

	return config, nil
}

// setDefaults sets default values for all configuration options
func setDefaults() {
	// Application defaults
	viper.SetDefault("APP_NAME", "devopsee-api")
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_PORT", 8080)
	viper.SetDefault("APP_DEBUG", true)

	// Database defaults
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5433) // Using 5433 to avoid conflict with local PostgreSQL
	viper.SetDefault("DB_USER", "devopsee")
	viper.SetDefault("DB_PASSWORD", "devopsee_secret")
	viper.SetDefault("DB_NAME", "devopsee_db")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_MAX_OPEN_CONNS", 25)
	viper.SetDefault("DB_MAX_IDLE_CONNS", 5)
	viper.SetDefault("DB_CONN_MAX_LIFETIME", "5m")

	// Redis defaults
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", 6379)
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("REDIS_TLS", false)

	// JWT defaults
	viper.SetDefault("JWT_SECRET", "change-me-in-production")
	viper.SetDefault("JWT_ACCESS_TOKEN_EXPIRY", "15m")
	viper.SetDefault("JWT_REFRESH_TOKEN_EXPIRY", "168h") // 7 days

	// CORS defaults
	viper.SetDefault("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"})

	// Rate limit defaults
	viper.SetDefault("RATE_LIMIT_REQUESTS", 100)
	viper.SetDefault("RATE_LIMIT_WINDOW", "1m")

	// Logging defaults
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("LOG_FORMAT", "console")
}

// validate checks that critical configuration values are set
func (c *Config) validate() error {
	// In production, ensure JWT secret is changed from default
	if c.App.Env == "production" {
		if c.JWT.Secret == "change-me-in-production" {
			return fmt.Errorf("JWT_SECRET must be set in production")
		}
	}

	// Ensure port is valid
	if c.App.Port < 1 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535")
	}

	return nil
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}
