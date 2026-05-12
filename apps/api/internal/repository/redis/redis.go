// =============================================================================
// Package: redis
// File: redis.go
// =============================================================================
//
// PURPOSE:
// This package manages the Redis connection. Redis is used for:
// 1. Session storage
// 2. Cache (API responses, user data)
// 3. Rate limiting storage
// 4. Pub/Sub for real-time features
//
// WHY IS THIS IMPORTANT?
// - Redis is extremely fast (in-memory)
// - Reduces database load for frequently accessed data
// - Enables distributed rate limiting across multiple API instances
// - Powers real-time features like notifications
//
// EXPRESS.JS EQUIVALENT:
//   const Redis = require('ioredis');
//   const redis = new Redis({
//     host: process.env.REDIS_HOST,
//     port: process.env.REDIS_PORT,
//   });
//
// =============================================================================

package redis

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// REDIS CLIENT STRUCT
// =============================================================================
// Client wraps the Redis client and provides helper methods.
// =============================================================================

type Client struct {
	client *redis.Client
}

// =============================================================================
// CONSTRUCTOR
// =============================================================================
// New creates a new Redis client connection.
//
// EXPRESS.JS EQUIVALENT:
//   const redis = new Redis({ host, port, password });
//   redis.on('connect', () => console.log('Connected to Redis'));
// =============================================================================

func New(cfg *config.Config) (*Client, error) {
	// Build Redis options
	opts := &redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,

		// Connection pool settings
		PoolSize:     10, // Maximum number of socket connections
		MinIdleConns: 5,  // Minimum idle connections
		MaxIdleConns: 10, // Maximum idle connections

		// Timeouts
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	// Enable TLS if configured (required for Upstash, Redis Cloud, etc.)
	if cfg.Redis.TLS {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
		logger.Debug("Redis TLS enabled")
	}

	// Create Redis client
	rdb := redis.NewClient(opts)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Connected to Redis",
		zap.String("host", cfg.Redis.Host),
		zap.Int("port", cfg.Redis.Port),
		zap.Int("db", cfg.Redis.DB),
		zap.Bool("tls", cfg.Redis.TLS),
	)

	return &Client{client: rdb}, nil
}

// =============================================================================
// CONNECTION METHODS
// =============================================================================

// Close closes the Redis connection
func (c *Client) Close() error {
	if c.client != nil {
		logger.Info("Closing Redis connection")
		return c.client.Close()
	}
	return nil
}

// Ping checks if Redis is reachable
func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Health returns health status of Redis
func (c *Client) Health(ctx context.Context) map[string]interface{} {
	health := map[string]interface{}{
		"status": "up",
	}

	// Get pool stats
	stats := c.client.PoolStats()
	health["pool_hits"] = stats.Hits
	health["pool_misses"] = stats.Misses
	health["pool_timeouts"] = stats.Timeouts
	health["pool_total_conns"] = stats.TotalConns
	health["pool_idle_conns"] = stats.IdleConns
	health["pool_stale_conns"] = stats.StaleConns

	// Test actual connectivity
	if err := c.Ping(ctx); err != nil {
		health["status"] = "down"
		health["error"] = err.Error()
	}

	return health
}

// Client returns the underlying Redis client for direct access
func (c *Client) Client() *redis.Client {
	return c.client
}

// =============================================================================
// CACHE HELPERS
// =============================================================================
// These methods make it easy to cache and retrieve data.
//
// EXPRESS.JS EQUIVALENT:
//   await redis.set('key', JSON.stringify(value), 'EX', 3600);
//   const value = JSON.parse(await redis.get('key'));
// =============================================================================

// Set stores a value with optional expiration
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

// Get retrieves a value
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

// Delete removes a key
func (c *Client) Delete(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// Exists checks if a key exists
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, key).Result()
	return n > 0, err
}

// =============================================================================
// SESSION HELPERS
// =============================================================================
// Convenience methods for session management.
// =============================================================================

// Session key prefix for organization
const sessionPrefix = "session:"

// SetSession stores a session with automatic prefix
func (c *Client) SetSession(ctx context.Context, sessionID string, data interface{}, expiration time.Duration) error {
	key := sessionPrefix + sessionID
	return c.Set(ctx, key, data, expiration)
}

// GetSession retrieves a session
func (c *Client) GetSession(ctx context.Context, sessionID string) (string, error) {
	key := sessionPrefix + sessionID
	return c.Get(ctx, key)
}

// DeleteSession removes a session
func (c *Client) DeleteSession(ctx context.Context, sessionID string) error {
	key := sessionPrefix + sessionID
	return c.Delete(ctx, key)
}

// RefreshSession extends a session's expiration
func (c *Client) RefreshSession(ctx context.Context, sessionID string, expiration time.Duration) error {
	key := sessionPrefix + sessionID
	return c.client.Expire(ctx, key, expiration).Err()
}

// =============================================================================
// RATE LIMITING HELPERS
// =============================================================================
// Methods for implementing rate limiting with Redis.
//
// EXPRESS.JS EQUIVALENT:
//   const count = await redis.incr(`ratelimit:${ip}`);
//   if (count === 1) {
//     await redis.expire(`ratelimit:${ip}`, 60);
//   }
// =============================================================================

const rateLimitPrefix = "ratelimit:"

// IncrementRateLimit increments a counter and sets expiration on first increment
// Returns the current count
func (c *Client) IncrementRateLimit(ctx context.Context, identifier string, window time.Duration) (int64, error) {
	key := rateLimitPrefix + identifier

	// Use INCR to increment
	count, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	// Set expiration only on first increment
	if count == 1 {
		if err := c.client.Expire(ctx, key, window).Err(); err != nil {
			return count, err
		}
	}

	return count, nil
}

// GetRateLimitCount gets the current count for an identifier
func (c *Client) GetRateLimitCount(ctx context.Context, identifier string) (int64, error) {
	key := rateLimitPrefix + identifier
	count, err := c.client.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

// =============================================================================
// CACHE KEY PATTERNS
// =============================================================================
// Use these patterns for consistent cache key naming:
//
// Sessions:     session:{session_id}
// Users:        user:{user_id}
// Workspaces:   workspace:{workspace_id}
// Rate Limits:  ratelimit:{ip_address}
// Tokens:       token:refresh:{user_id}
// Blacklist:    blacklist:{token_jti}
//
// Example:
//   key := fmt.Sprintf("user:%s", userID)
//   c.Set(ctx, key, userData, 1*time.Hour)
// =============================================================================
