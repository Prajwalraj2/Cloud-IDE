// =============================================================================
// Package: postgres
// File: postgres.go
// =============================================================================
//
// PURPOSE:
// This package manages the PostgreSQL database connection. It provides:
// 1. Connection pool management
// 2. Health checks for the database
// 3. Graceful connection closing
//
// WHY IS THIS IMPORTANT?
// - Connection pooling improves performance (reusing connections)
// - Proper connection limits prevent database overload
// - Health checks enable Kubernetes to know if the service is ready
//
// EXPRESS.JS EQUIVALENT:
//   const { Pool } = require('pg');
//   const pool = new Pool({
//     host: process.env.DB_HOST,
//     port: process.env.DB_PORT,
//     // ... other options
//   });
//
//   module.exports = pool;
//
// =============================================================================

package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/devopsee/api/internal/config"
	"github.com/devopsee/api/pkg/logger"
)

// =============================================================================
// DATABASE STRUCT
// =============================================================================
// DB wraps the PostgreSQL connection pool and provides helper methods.
// =============================================================================

type DB struct {
	Pool *pgxpool.Pool
}

// =============================================================================
// CONSTRUCTOR
// =============================================================================
// New creates a new PostgreSQL connection pool.
//
// EXPRESS.JS EQUIVALENT:
//   const pool = new Pool(config);
//   pool.on('connect', () => console.log('Connected to PostgreSQL'));
// =============================================================================

func New(cfg *config.Config) (*DB, error) {
	// Build the connection string (DSN)
	// Format: postgres://user:password@host:port/database?sslmode=disable
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	// -------------------------------------------------------------------------
	// Configure the connection pool
	// -------------------------------------------------------------------------
	// pgxpool provides connection pooling out of the box
	//
	// Express.js equivalent:
	//   const pool = new Pool({
	//     max: 25,             // maxOpenConns
	//     idleTimeoutMillis: 30000
	//   });

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Set pool limits
	poolConfig.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.Database.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.Database.ConnMaxLifetime

	// Connection timeout
	poolConfig.ConnConfig.ConnectTimeout = 10 * time.Second

	// -------------------------------------------------------------------------
	// Create the connection pool
	// -------------------------------------------------------------------------
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// -------------------------------------------------------------------------
	// Verify the connection
	// -------------------------------------------------------------------------
	// Ping the database to ensure we can connect

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("Connected to PostgreSQL",
		zap.String("host", cfg.Database.Host),
		zap.Int("port", cfg.Database.Port),
		zap.String("database", cfg.Database.Name),
		zap.Int("max_conns", cfg.Database.MaxOpenConns),
	)

	return &DB{Pool: pool}, nil
}

// =============================================================================
// DATABASE METHODS
// =============================================================================

// Close closes the connection pool
// Should be called during graceful shutdown
//
// EXPRESS.JS EQUIVALENT:
//
//	pool.end();
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
		logger.Info("PostgreSQL connection pool closed")
	}
}

// Ping checks if the database is reachable
// Used for health checks
//
// EXPRESS.JS EQUIVALENT:
//
//	await pool.query('SELECT 1');
func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

// Health returns health status of the database
// Includes pool statistics for monitoring
func (db *DB) Health(ctx context.Context) map[string]interface{} {
	stats := db.Pool.Stat()

	health := map[string]interface{}{
		"status":               "up",
		"total_connections":    stats.TotalConns(),
		"idle_connections":     stats.IdleConns(),
		"acquired_conns":       stats.AcquiredConns(),
		"max_conns":            stats.MaxConns(),
		"constructing_conns":   stats.ConstructingConns(),
		"new_conns_count":      stats.NewConnsCount(),
		"max_lifetime_destroy": stats.MaxLifetimeDestroyCount(),
	}

	// Test actual connectivity
	if err := db.Ping(ctx); err != nil {
		health["status"] = "down"
		health["error"] = err.Error()
	}

	return health
}

// =============================================================================
// TRANSACTION HELPERS
// =============================================================================
// These helpers make it easy to work with database transactions.
//
// EXPRESS.JS EQUIVALENT:
//   const client = await pool.connect();
//   try {
//     await client.query('BEGIN');
//     // ... do work
//     await client.query('COMMIT');
//   } catch (e) {
//     await client.query('ROLLBACK');
//     throw e;
//   } finally {
//     client.release();
//   }
// =============================================================================

// WithTx executes a function within a transaction
// Automatically commits on success or rolls back on error
func (db *DB) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Execute the function
	if err := fn(tx); err != nil {
		// Rollback on error
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			logger.Error("Failed to rollback transaction",
				zap.Error(rbErr),
				zap.Error(err),
			)
		}
		return err
	}

	// Commit on success
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
