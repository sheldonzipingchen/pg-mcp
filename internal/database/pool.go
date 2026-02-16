package database

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"pgmcp/internal/config"
	"pgmcp/internal/logger"
)

// Pool manages a PostgreSQL connection pool
type Pool struct {
	pool   *pgxpool.Pool
	config *config.DatabaseConfig
	logger *logger.Logger
	mu     sync.RWMutex
	health HealthStatus
}

// HealthStatus represents the health status of the connection pool
type HealthStatus struct {
	Healthy       bool      `json:"healthy"`
	LastChecked   time.Time `json:"last_checked"`
	TotalConns    int32     `json:"total_conns"`
	IdleConns     int32     `json:"idle_conns"`
	AcquireDuration int64   `json:"acquire_duration_ms"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}

// NewPool creates a new database connection pool
func NewPool(cfg *config.DatabaseConfig, log *logger.Logger) (*Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	connString := buildConnString(cfg)
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse connection string: %w", err)
	}

	// Configure pool settings
	poolConfig.MaxConns = int32(cfg.MaxConns)
	poolConfig.MinConns = int32(cfg.MinConns)
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdle
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	p := &Pool{
		pool:   pool,
		config: cfg,
		logger: log,
		health: HealthStatus{
			Healthy:     true,
			LastChecked: time.Now(),
		},
	}

	log.Info("Database connection pool established",
		map[string]interface{}{
			"host":     cfg.Host,
			"port":     cfg.Port,
			"database": cfg.Database,
			"user":     cfg.User,
			"max_conns": cfg.MaxConns,
			"min_conns": cfg.MinConns,
		})

	// Start health check routine
	go p.healthCheckRoutine()

	return p, nil
}

// buildConnString constructs a PostgreSQL connection string
func buildConnString(cfg *config.DatabaseConfig) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode,
	)
}

// GetPool returns the underlying pgxpool.Pool
func (p *Pool) GetPool() *pgxpool.Pool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.pool
}

// Ping verifies the database connection is working
func (p *Pool) Ping(ctx context.Context) error {
	pool := p.GetPool()
	if pool == nil {
		return fmt.Errorf("connection pool is nil")
	}
	return pool.Ping(ctx)
}

// Close closes the connection pool
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.pool != nil {
		p.pool.Close()
		p.pool = nil
		p.logger.Info("Database connection pool closed", nil)
	}
}

// Stats returns pool statistics
func (p *Pool) Stats() *pgxpool.Stat {
	pool := p.GetPool()
	if pool == nil {
		return nil
	}
	return pool.Stat()
}

// Health returns the current health status
func (p *Pool) Health() HealthStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.health
}

// healthCheckRoutine periodically checks the health of the connection pool
func (p *Pool) healthCheckRoutine() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		p.performHealthCheck()
	}
}

// performHealthCheck performs a single health check
func (p *Pool) performHealthCheck() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	err := p.Ping(ctx)
	duration := time.Since(start)

	p.mu.Lock()
	defer p.mu.Unlock()

	stats := p.Stats()
	p.health.LastChecked = time.Now()
	p.health.TotalConns = stats.TotalConns()
	p.health.IdleConns = stats.IdleConns()
	p.health.AcquireDuration = duration.Milliseconds()

	if err != nil {
		p.health.Healthy = false
		p.health.ErrorMessage = err.Error()
		p.logger.Error("Database health check failed",
			map[string]interface{}{
				"error": err.Error(),
				"duration_ms": duration.Milliseconds(),
			})
	} else {
		p.health.Healthy = true
		p.health.ErrorMessage = ""
		p.logger.Debug("Database health check passed",
			map[string]interface{}{
				"duration_ms": duration.Milliseconds(),
				"total_conns": stats.TotalConns(),
				"idle_conns": stats.IdleConns(),
			})
	}
}

// GetConnection returns a connection from the pool for use with pgx
// This allows for direct connection usage when needed
func (p *Pool) GetConnection(ctx context.Context) (interface{}, error) {
	pool := p.GetPool()
	if pool == nil {
		return nil, fmt.Errorf("connection pool is not initialized")
	}
	return pool.Acquire(ctx)
}
