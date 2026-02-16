package main

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"pgmcp/internal/config"
	"pgmcp/internal/logger"
	"pgmcp/internal/mcp"
)

const (
	// Version information
	Version   = "1.0.0"
	BuildDate = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Create context
	ctx := context.Background()

	// Load configuration
	cfg, err := config.LoadFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.New(&cfg.Logging)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting PostgreSQL MCP Server",
		map[string]interface{}{
			"version":    Version,
			"build_date": BuildDate,
			"git_commit": GitCommit,
			"go_version": runtime.Version(),
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
		})

	// Log security configuration
	log.Info("Security configuration",
		map[string]interface{}{
			"readonly":           cfg.Security.ReadOnly,
			"max_rows":           cfg.Security.MaxRows,
			"query_timeout":      cfg.Security.QueryTimeout,
			"allowed_schemas":    cfg.Security.AllowedSchemas,
			"denied_schemas":     cfg.Security.DeniedSchemas,
		})

	// Create MCP server
	mcpServer, err := mcp.New(cfg, log)
	if err != nil {
		log.Fatal("Failed to create MCP server",
			map[string]interface{}{
				"error": err.Error(),
			})
		return
	}
	defer mcpServer.Shutdown()

	// Start server (blocking)
	if err := mcpServer.Start(ctx); err != nil {
		log.Fatal("Server error",
			map[string]interface{}{
				"error": err.Error(),
			})
		os.Exit(1)
	}

	log.Info("MCP server stopped gracefully", nil)
}
