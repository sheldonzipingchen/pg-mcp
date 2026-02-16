package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"pgmcp/internal/logger"
)

// QueryResult represents the result of a query execution
type QueryResult struct {
	Columns    []string                 `json:"columns"`
	Rows       []map[string]interface{} `json:"rows"`
	RowsAffected int64                  `json:"rows_affected"`
	Duration   int64                    `json:"duration_ms"`
	Message    string                   `json:"message,omitempty"`
}

// QueryOptions contains options for executing queries
type QueryOptions struct {
	Timeout   time.Duration
	MaxRows   int
	Params    []interface{}
}

// Connector provides high-level database operations
type Connector struct {
	pool   *Pool
	logger *logger.Logger
}

// NewConnector creates a new database connector
func NewConnector(pool *Pool, log *logger.Logger) *Connector {
	return &Connector{
		pool:   pool,
		logger: log,
	}
}

// ExecuteQuery executes a query and returns the results
func (c *Connector) ExecuteQuery(ctx context.Context, query string, opts QueryOptions) (*QueryResult, error) {
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	start := time.Now()
	pool := c.pool.GetPool()

	result := &QueryResult{}

	// Check if this is a SELECT query
	isSelect := isSelectQuery(query)

	if isSelect {
		// For SELECT queries, return the rows
		rows, err := pool.Query(ctx, query, opts.Params...)
		if err != nil {
			c.logger.Error("Query execution failed",
				map[string]interface{}{
					"query": query,
					"error": err.Error(),
				})
			return nil, fmt.Errorf("query execution failed: %w", err)
		}
		defer rows.Close()

		// Get column names
		fields := rows.FieldDescriptions()
		result.Columns = make([]string, len(fields))
		for i, field := range fields {
			result.Columns[i] = string(field.Name)
		}

		// Read rows with limit
		rowCount := 0
		for rows.Next() {
			if opts.MaxRows > 0 && rowCount >= opts.MaxRows {
				result.Message = fmt.Sprintf("Result truncated at %d rows (max_rows limit)", opts.MaxRows)
				break
			}

			vals, err := rows.Values()
			if err != nil {
				return nil, fmt.Errorf("error reading row values: %w", err)
			}

			row := make(map[string]interface{})
			for i, col := range result.Columns {
				row[col] = convertValue(vals[i])
			}
			result.Rows = append(result.Rows, row)
			rowCount++
		}

		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating rows: %w", err)
		}

		c.logger.Debug("Query executed successfully",
			map[string]interface{}{
				"query":       query,
				"rows_returned": rowCount,
			})
	} else {
		// For non-SELECT queries (INSERT, UPDATE, DELETE, etc.)
		cmdTag, err := pool.Exec(ctx, query, opts.Params...)
		if err != nil {
			c.logger.Error("Query execution failed",
				map[string]interface{}{
					"query": query,
					"error": err.Error(),
				})
			return nil, fmt.Errorf("query execution failed: %w", err)
		}

		result.RowsAffected = cmdTag.RowsAffected()
		result.Message = fmt.Sprintf("Query affected %d row(s)", cmdTag.RowsAffected())

		c.logger.Info("Write query executed successfully",
			map[string]interface{}{
				"query":         query,
				"rows_affected": result.RowsAffected,
			})
	}

	result.Duration = time.Since(start).Milliseconds()
	return result, nil
}

// ExecuteReadQuery executes a read-only SELECT query
func (c *Connector) ExecuteReadQuery(ctx context.Context, query string, params []interface{}, maxRows int) (*QueryResult, error) {
	// Verify it's a SELECT query
	if !isSelectQuery(query) {
		return nil, fmt.Errorf("only SELECT queries are allowed in read mode")
	}

	return c.ExecuteQuery(ctx, query, QueryOptions{
		Params:  params,
		MaxRows: maxRows,
	})
}

// ExecuteInTransaction executes a function within a transaction
func (c *Connector) ExecuteInTransaction(ctx context.Context, fn func(tx pgx.Tx) error) error {
	pool := c.pool.GetPool()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// GetVersion returns the PostgreSQL server version
func (c *Connector) GetVersion(ctx context.Context) (string, error) {
	var version string
	pool := c.pool.GetPool()
	err := pool.QueryRow(ctx, "SELECT version()").Scan(&version)
	if err != nil {
		return "", fmt.Errorf("failed to get server version: %w", err)
	}
	return version, nil
}

// GetConnectionInfo returns information about the current connection
func (c *Connector) GetConnectionInfo(ctx context.Context) (map[string]interface{}, error) {
	pool := c.pool.GetPool()

	// Get current database
	var currentDatabase string
	err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&currentDatabase)
	if err != nil {
		return nil, fmt.Errorf("failed to get current database: %w", err)
	}

	// Get current user
	var currentUser string
	err = pool.QueryRow(ctx, "SELECT current_user").Scan(&currentUser)
	if err != nil {
		return nil, fmt.Errorf("failed to get current user: %w", err)
	}

	// Get current schema
	var currentSchema string
	err = pool.QueryRow(ctx, "SELECT current_schema()").Scan(&currentSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to get current schema: %w", err)
	}

	// Get server version
	var serverVersion string
	err = pool.QueryRow(ctx, "SELECT version()").Scan(&serverVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get server version: %w", err)
	}

	return map[string]interface{}{
		"database":      currentDatabase,
		"user":          currentUser,
		"schema":        currentSchema,
		"server_version": serverVersion,
	}, nil
}

// isSelectQuery checks if a query is a SELECT query
func isSelectQuery(query string) bool {
	// Simple check - in production you might want more sophisticated parsing
	trimmed := trimWhitespace(query)
	return startsWithIgnoreCase(trimmed, "SELECT") ||
	       startsWithIgnoreCase(trimmed, "WITH") || // CTEs are read-only
	       startsWithIgnoreCase(trimmed, "SHOW") ||
	       startsWithIgnoreCase(trimmed, "EXPLAIN")
}

// convertValue converts a database value to a JSON-serializable type
func convertValue(v interface{}) interface{} {
	if v == nil {
		return nil
	}

	// Handle byte arrays (often returned as []byte for text columns)
	if bytes, ok := v.([]byte); ok {
		return string(bytes)
	}

	return v
}

// Simple helper functions
func trimWhitespace(s string) string {
	start := 0
	for start < len(s) && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	end := len(s)
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

func startsWithIgnoreCase(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		c1 := s[i]
		c2 := prefix[i]
		if c1 >= 'A' && c1 <= 'Z' {
			c1 += 32
		}
		if c2 >= 'A' && c2 <= 'Z' {
			c2 += 32
		}
		if c1 != c2 {
			return false
		}
	}
	return true
}
