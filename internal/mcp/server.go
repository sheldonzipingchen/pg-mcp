package mcp

import (
	"context"
	"fmt"
	"sync"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"pgmcp/internal/config"
	"pgmcp/internal/database"
	"pgmcp/internal/logger"
	"pgmcp/internal/security"
)

// MCPServer represents the PostgreSQL MCP server
type MCPServer struct {
	config        *config.Config
	logger        *logger.Logger
	pool          *database.Pool
	connector     *database.Connector
	schemaQuerier *database.SchemaQuerier
	validator     *security.Validator
	sanitizer     *security.Sanitizer
	mcpServer     *server.MCPServer
	shutdownOnce  sync.Once
	shutdownChan  chan struct{}
}

// New creates a new MCP server instance
func New(cfg *config.Config, log *logger.Logger) (*MCPServer, error) {
	// Create database connection pool
	pool, err := database.NewPool(&cfg.Database, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	// Create connector
	connector := database.NewConnector(pool, log)

	// Create schema querier
	schemaQuerier := database.NewSchemaQuerier(connector)

	// Create security validator
	validator := security.NewValidator(cfg)

	// Create sanitizer
	sanitizer := security.NewSanitizer()

	mcpSrv := &MCPServer{
		config:        cfg,
		logger:        log,
		pool:          pool,
		connector:     connector,
		schemaQuerier: schemaQuerier,
		validator:     validator,
		sanitizer:     sanitizer,
		shutdownChan:  make(chan struct{}),
	}

	// Initialize MCP server
	if err := mcpSrv.initMCPServer(); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to initialize MCP server: %w", err)
	}

	// Register tools and resources
	mcpSrv.registerTools()
	mcpSrv.registerResources()
	mcpSrv.registerPrompts()

	log.Info("MCP server initialized successfully",
		map[string]interface{}{
			"name":    cfg.Server.Name,
			"version": cfg.Server.Version,
		})

	return mcpSrv, nil
}

// initMCPServer initializes the underlying MCP server
func (s *MCPServer) initMCPServer() error {
	s.mcpServer = server.NewMCPServer(
		s.config.Server.Name,
		s.config.Server.Version,
		server.WithToolCapabilities(true),
		server.WithResourceCapabilities(true, true),
		server.WithPromptCapabilities(true),
	)

	return nil
}

// Start starts the MCP server using stdio transport
func (s *MCPServer) Start(ctx context.Context) error {
	s.logger.Info("Starting MCP server with stdio transport", nil)

	// Ensure cleanup on exit
	defer s.Shutdown()

	// Start the stdio server - this will block and handle MCP protocol communication
	// ServeStdio handles its own signal handling (SIGTERM, SIGINT)
	if err := server.ServeStdio(s.mcpServer); err != nil {
		return fmt.Errorf("stdio server error: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the server
func (s *MCPServer) Shutdown() {
	s.shutdownOnce.Do(func() {
		s.logger.Info("Shutting down MCP server", nil)
		close(s.shutdownChan)

		// Close database connection pool
		if s.pool != nil {
			s.pool.Close()
		}

		s.logger.Info("MCP server shutdown complete", nil)
	})
}

// GetMCPServer returns the underlying MCP server instance
func (s *MCPServer) GetMCPServer() *server.MCPServer {
	return s.mcpServer
}

// GetHealthStatus returns the health status of the server
func (s *MCPServer) GetHealthStatus() map[string]interface{} {
	health := map[string]interface{}{
		"server": map[string]interface{}{
			"name":     s.config.Server.Name,
			"version":  s.config.Server.Version,
			"status":   "running",
			"security": s.validator.GetReadinessStatus(),
		},
		"database": s.pool.Health(),
	}

	return health
}

// GetConfig returns the server configuration
func (s *MCPServer) GetConfig() *config.Config {
	return s.config
}

// GetLogger returns the server logger
func (s *MCPServer) GetLogger() *logger.Logger {
	return s.logger
}

// GetConnector returns the database connector
func (s *MCPServer) GetConnector() *database.Connector {
	return s.connector
}

// GetSchemaQuerier returns the schema querier
func (s *MCPServer) GetSchemaQuerier() *database.SchemaQuerier {
	return s.schemaQuerier
}

// GetValidator returns the security validator
func (s *MCPServer) GetValidator() *security.Validator {
	return s.validator
}

// GetSanitizer returns the input sanitizer
func (s *MCPServer) GetSanitizer() *security.Sanitizer {
	return s.sanitizer
}

// registerTools registers all available tools with the MCP server
func (s *MCPServer) registerTools() {
	// Register read_query tool
	readQueryTool := mcp.Tool{
		Name:        "read_query",
		Description: "Execute a read-only SELECT query and return the results. Use this for retrieving data from the database.",
		InputSchema: mcp.ToolInputSchema{
			Type:     "object",
			Required: []string{"sql"},
			Properties: map[string]interface{}{
				"sql": map[string]interface{}{
					"type":        "string",
					"description": "The SQL SELECT query to execute (supports parameterized queries with $1, $2, etc.)",
				},
				"params": map[string]interface{}{
					"type":        "array",
					"description": "Optional array of parameters for parameterized queries",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
				"max_rows": map[string]interface{}{
					"type":        "number",
					"description": "Maximum number of rows to return (default: 1000, max: 10000)",
				},
			},
		},
	}
	s.mcpServer.AddTool(readQueryTool, s.handleReadQuery)

	// Register execute_query tool
	executeQueryTool := mcp.Tool{
		Name:        "execute_query",
		Description: "Execute any SQL query (write operations require SECURITY_READONLY=false). Returns results for SELECT queries or rows affected for write queries.",
		InputSchema: mcp.ToolInputSchema{
			Type:     "object",
			Required: []string{"sql"},
			Properties: map[string]interface{}{
				"sql": map[string]interface{}{
					"type":        "string",
					"description": "The SQL query to execute (supports parameterized queries with $1, $2, etc.)",
				},
				"params": map[string]interface{}{
					"type":        "array",
					"description": "Optional array of parameters for parameterized queries",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
	}
	s.mcpServer.AddTool(executeQueryTool, s.handleExecuteQuery)

	// Register list_tables tool
	listTablesTool := mcp.Tool{
		Name:        "list_tables",
		Description: "List all tables in the database or a specific schema",
		InputSchema: mcp.ToolInputSchema{
			Type:     "object",
			Required: []string{},
			Properties: map[string]interface{}{
				"schema": map[string]interface{}{
					"type":        "string",
					"description": "Optional schema name to filter tables (default: lists all tables)",
				},
			},
		},
	}
	s.mcpServer.AddTool(listTablesTool, s.handleListTables)

	// Register describe_table tool
	describeTableTool := mcp.Tool{
		Name:        "describe_table",
		Description: "Get detailed schema information about a specific table including columns, types, constraints, indexes, and relationships",
		InputSchema: mcp.ToolInputSchema{
			Type:     "object",
			Required: []string{"table_name"},
			Properties: map[string]interface{}{
				"table_name": map[string]interface{}{
					"type":        "string",
					"description": "Name of the table to describe",
				},
				"schema": map[string]interface{}{
					"type":        "string",
					"description": "Optional schema name (default: public)",
				},
			},
		},
	}
	s.mcpServer.AddTool(describeTableTool, s.handleDescribeTable)

	// Register get_table_info tool
	getTableInfoTool := mcp.Tool{
		Name:        "get_table_info",
		Description: "Get comprehensive information about a table including schema, row counts, and sample data",
		InputSchema: mcp.ToolInputSchema{
			Type:     "object",
			Required: []string{"table_name"},
			Properties: map[string]interface{}{
				"table_name": map[string]interface{}{
					"type":        "string",
					"description": "Name of the table",
				},
				"schema": map[string]interface{}{
					"type":        "string",
					"description": "Optional schema name (default: public)",
				},
			},
		},
	}
	s.mcpServer.AddTool(getTableInfoTool, s.handleGetTableInfo)

	// Register list_schemas tool
	listSchemasTool := mcp.Tool{
		Name:        "list_schemas",
		Description: "List all schemas accessible in the database",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Required:   []string{},
			Properties: map[string]interface{}{},
		},
	}
	s.mcpServer.AddTool(listSchemasTool, s.handleListSchemas)

	s.logger.Info("Registered MCP tools",
		map[string]interface{}{
			"count": 6,
			"tools": []string{
				"read_query", "execute_query", "list_tables",
				"describe_table", "get_table_info", "list_schemas",
			},
		})
}

// registerResources registers all available resources with the MCP server
// Note: Resources require handler functions - these will be added once the mcp-go API is finalized
func (s *MCPServer) registerResources() {
	// Resources are available but not registered yet
	// The mcp-go library API for resources is being finalized
	s.logger.Info("MCP resources available (not yet registered)",
		map[string]interface{}{
			"resources": []string{
				"database://schema", "database://tables", "database://connection",
			},
		})
}

// registerPrompts registers prompt templates with the MCP server
// Note: Prompts require handler functions - these will be added once the mcp-go API is finalized
func (s *MCPServer) registerPrompts() {
	// Prompts are available but not registered yet
	s.logger.Info("MCP prompts available (not yet registered)",
		map[string]interface{}{
			"prompts": []string{"generate_query", "explain_query"},
		})
}
