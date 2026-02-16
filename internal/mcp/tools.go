package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"pgmcp/internal/database"
)

// handleReadQuery handles the read_query tool
func (s *MCPServer) handleReadQuery(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Type assert arguments to map
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	// Extract parameters
	sql, ok := args["sql"].(string)
	if !ok {
		return mcp.NewToolResultError("sql parameter is required and must be a string"), nil
	}

	var params []interface{}
	if p, ok := args["params"].([]interface{}); ok {
		params = p
	}

	maxRows := int64(1000)
	if mr, ok := args["max_rows"].(float64); ok {
		maxRows = int64(mr)
	}

	// Validate query
	validation := s.validator.ValidateQuery(sql)
	if !validation.Valid {
		return mcp.NewToolResultError(validation.Message), nil
	}

	// Validate max rows
	rowValidation := s.validator.ValidateMaxRows(int(maxRows))
	if !rowValidation.Valid {
		return mcp.NewToolResultError(rowValidation.Message), nil
	}

	// Validate parameters
	paramValidation := s.validator.ValidateParams(params)
	if !paramValidation.Valid {
		return mcp.NewToolResultError(paramValidation.Message), nil
	}

	// Execute query
	result, err := s.connector.ExecuteReadQuery(ctx, sql, params, s.validator.GetEffectiveMaxRows(int(maxRows)))
	if err != nil {
		s.logger.Error("read_query failed",
			map[string]interface{}{
				"query": s.sanitizer.FormatQueryForLogging(sql, 100),
				"error": err.Error(),
			})
		return mcp.NewToolResultError(fmt.Sprintf("Query execution failed: %s", err.Error())), nil
	}

	// Convert result to JSON
	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize result: %s", err.Error())), nil
	}

	s.logger.Debug("read_query succeeded",
		map[string]interface{}{
			"rows_returned": len(result.Rows),
			"duration_ms":   result.Duration,
		})

	return mcp.NewToolResultText(string(resultJSON)), nil
}

// handleExecuteQuery handles the execute_query tool
func (s *MCPServer) handleExecuteQuery(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Type assert arguments to map
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	// Extract parameters
	sql, ok := args["sql"].(string)
	if !ok {
		return mcp.NewToolResultError("sql parameter is required and must be a string"), nil
	}

	var params []interface{}
	if p, ok := args["params"].([]interface{}); ok {
		params = p
	}

	// Validate query
	validation := s.validator.ValidateQuery(sql)
	if !validation.Valid {
		return mcp.NewToolResultError(validation.Message), nil
	}

	// Validate parameters
	paramValidation := s.validator.ValidateParams(params)
	if !paramValidation.Valid {
		return mcp.NewToolResultError(paramValidation.Message), nil
	}

	// Execute query
	opts := database.QueryOptions{
		Params:  params,
		MaxRows: s.validator.GetEffectiveMaxRows(s.config.Security.MaxRows),
	}
	result, err := s.connector.ExecuteQuery(ctx, sql, opts)
	if err != nil {
		s.logger.Error("execute_query failed",
			map[string]interface{}{
				"query": s.sanitizer.FormatQueryForLogging(sql, 100),
				"error": err.Error(),
			})
		return mcp.NewToolResultError(fmt.Sprintf("Query execution failed: %s", err.Error())), nil
	}

	// Convert result to JSON
	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize result: %s", err.Error())), nil
	}

	s.logger.Info("execute_query succeeded",
		map[string]interface{}{
			"rows_affected": result.RowsAffected,
			"duration_ms":   result.Duration,
		})

	return mcp.NewToolResultText(string(resultJSON)), nil
}

// handleListTables handles the list_tables tool
func (s *MCPServer) handleListTables(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, _ := request.Params.Arguments.(map[string]interface{})

	schema := ""
	if schemaVal, ok := args["schema"].(string); ok {
		schema = schemaVal
		// Validate schema access
		validation := s.validator.ValidateSchemaAccess(schema)
		if !validation.Valid {
			return mcp.NewToolResultError(validation.Message), nil
		}
	}

	// List tables
	tables, err := s.schemaQuerier.ListTables(ctx, schema)
	if err != nil {
		s.logger.Error("list_tables failed",
			map[string]interface{}{
				"schema": schema,
				"error":  err.Error(),
			})
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list tables: %s", err.Error())), nil
	}

	// Convert result to JSON
	resultJSON, err := json.MarshalIndent(tables, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize result: %s", err.Error())), nil
	}

	s.logger.Debug("list_tables succeeded",
		map[string]interface{}{
			"count":  len(tables),
			"schema": schema,
		})

	return mcp.NewToolResultText(string(resultJSON)), nil
}

// handleDescribeTable handles the describe_table tool
func (s *MCPServer) handleDescribeTable(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	tableName, ok := args["table_name"].(string)
	if !ok {
		return mcp.NewToolResultError("table_name parameter is required and must be a string"), nil
	}

	schema := "public"
	if schemaVal, ok := args["schema"].(string); ok {
		schema = schemaVal
	}

	// Validate schema access
	validation := s.validator.ValidateSchemaAccess(schema)
	if !validation.Valid {
		return mcp.NewToolResultError(validation.Message), nil
	}

	// Validate table name
	tableValidation := s.validator.ValidateTableName(tableName)
	if !tableValidation.Valid {
		return mcp.NewToolResultError(tableValidation.Message), nil
	}

	// Describe table
	tableInfo, err := s.schemaQuerier.DescribeTable(ctx, schema, tableName)
	if err != nil {
		s.logger.Error("describe_table failed",
			map[string]interface{}{
				"table":  tableName,
				"schema": schema,
				"error":  err.Error(),
			})
		return mcp.NewToolResultError(fmt.Sprintf("Failed to describe table: %s", err.Error())), nil
	}

	// Convert result to JSON
	resultJSON, err := json.MarshalIndent(tableInfo, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize result: %s", err.Error())), nil
	}

	s.logger.Debug("describe_table succeeded",
		map[string]interface{}{
			"table":  tableName,
			"schema": schema,
		})

	return mcp.NewToolResultText(string(resultJSON)), nil
}

// handleGetTableInfo handles the get_table_info tool
func (s *MCPServer) handleGetTableInfo(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	tableName, ok := args["table_name"].(string)
	if !ok {
		return mcp.NewToolResultError("table_name parameter is required and must be a string"), nil
	}

	schema := "public"
	if schemaVal, ok := args["schema"].(string); ok {
		schema = schemaVal
	}

	// Validate schema access
	validation := s.validator.ValidateSchemaAccess(schema)
	if !validation.Valid {
		return mcp.NewToolResultError(validation.Message), nil
	}

	// Validate table name
	tableValidation := s.validator.ValidateTableName(tableName)
	if !tableValidation.Valid {
		return mcp.NewToolResultError(tableValidation.Message), nil
	}

	// Describe table
	tableInfo, err := s.schemaQuerier.DescribeTable(ctx, schema, tableName)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get table info: %s", err.Error())), nil
	}

	// Get sample data (first 5 rows)
	sampleQuery := fmt.Sprintf("SELECT * FROM %s.%s LIMIT 5", schema, tableName)
	sampleResult, err := s.connector.ExecuteReadQuery(ctx, sampleQuery, nil, 5)
	if err != nil {
		s.logger.Warn("Failed to get sample data", map[string]interface{}{"error": err.Error()})
		// Continue without sample data
		sampleResult = nil
	}

	// Combine results
	result := map[string]interface{}{
		"schema":      tableInfo,
		"sample_data": sampleResult,
	}

	// Convert result to JSON
	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize result: %s", err.Error())), nil
	}

	return mcp.NewToolResultText(string(resultJSON)), nil
}

// handleListSchemas handles the list_schemas tool
func (s *MCPServer) handleListSchemas(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	schemas, err := s.schemaQuerier.ListSchemas(ctx)
	if err != nil {
		s.logger.Error("list_schemas failed",
			map[string]interface{}{
				"error": err.Error(),
			})
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list schemas: %s", err.Error())), nil
	}

	// Filter schemas based on security config
	filteredSchemas := make([]string, 0, len(schemas))
	for _, schema := range schemas {
		if s.config.IsSchemaAllowed(schema) {
			filteredSchemas = append(filteredSchemas, schema)
		}
	}

	// Convert result to JSON
	resultJSON, err := json.MarshalIndent(map[string]interface{}{
		"schemas": filteredSchemas,
		"count":   len(filteredSchemas),
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to serialize result: %s", err.Error())), nil
	}

	s.logger.Debug("list_schemas succeeded",
		map[string]interface{}{
			"count": len(filteredSchemas),
		})

	return mcp.NewToolResultText(string(resultJSON)), nil
}
