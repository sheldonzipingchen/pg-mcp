package security

import (
	"fmt"
	"regexp"
	"strings"

	"pgmcp/internal/config"
)

// Validator validates SQL queries and enforces security policies
type Validator struct {
	config *config.Config
}

// NewValidator creates a new security validator
func NewValidator(cfg *config.Config) *Validator {
	return &Validator{
		config: cfg,
	}
}

// ValidationResult represents the result of query validation
type ValidationResult struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message,omitempty"`
}

// ValidateQuery checks if a query is safe to execute
func (v *Validator) ValidateQuery(query string) ValidationResult {
	// Trim whitespace
	query = strings.TrimSpace(query)
	if query == "" {
		return ValidationResult{
			Valid:   false,
			Message: "Query cannot be empty",
		}
	}

	// Check for read-only mode
	if v.config.Security.ReadOnly {
		if !v.isReadOnlyQuery(query) {
			return ValidationResult{
				Valid:   false,
				Message: "Write operations are not allowed in read-only mode. Set PGMCP_SECURITY_READONLY=false to enable write operations",
			}
		}
	}

	// Check for SQL injection patterns
	if sqlInjection, pattern := v.containsSQLInjection(query); sqlInjection {
		return ValidationResult{
			Valid:   false,
			Message: fmt.Sprintf("Potential SQL injection detected: %s", pattern),
		}
	}

	// Check for dangerous operations in read-only mode
	if v.config.Security.ReadOnly {
		if dangerous, op := v.containsDangerousOperation(query); dangerous {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("Dangerous operation not allowed in read-only mode: %s", op),
			}
		}
	}

	// Validate query length
	if len(query) > 100000 {
		return ValidationResult{
			Valid:   false,
			Message: "Query exceeds maximum length of 100000 characters",
		}
	}

	return ValidationResult{Valid: true}
}

// ValidateSchemaAccess checks if a schema is accessible
func (v *Validator) ValidateSchemaAccess(schema string) ValidationResult {
	if schema == "" {
		return ValidationResult{Valid: true}
	}

	if !v.config.IsSchemaAllowed(schema) {
		return ValidationResult{
			Valid:   false,
			Message: fmt.Sprintf("Access to schema '%s' is not allowed", schema),
		}
	}

	return ValidationResult{Valid: true}
}

// ValidateTableName checks if a table name is valid
func (v *Validator) ValidateTableName(tableName string) ValidationResult {
	if tableName == "" {
		return ValidationResult{
			Valid:   false,
			Message: "Table name cannot be empty",
		}
	}

	// Check for SQL injection in table name
	if strings.ContainsAny(tableName, ";'\"\\") {
		return ValidationResult{
			Valid:   false,
			Message: "Invalid characters in table name",
		}
	}

	// Check for valid identifier format
	if !isValidIdentifier(tableName) {
		return ValidationResult{
			Valid:   false,
			Message: "Invalid table name format",
		}
	}

	return ValidationResult{Valid: true}
}

// ValidateMaxRows checks if the requested row count is within limits
func (v *Validator) ValidateMaxRows(requestedRows int) ValidationResult {
	if requestedRows < 0 {
		return ValidationResult{
			Valid:   false,
			Message: "Max rows cannot be negative",
		}
	}

	if requestedRows > 10000 {
		return ValidationResult{
			Valid:   false,
			Message: "Max rows cannot exceed 10000",
		}
	}

	return ValidationResult{Valid: true}
}

// GetEffectiveMaxRows returns the effective max rows based on config
func (v *Validator) GetEffectiveMaxRows(requestedRows int) int {
	if requestedRows <= 0 {
		return v.config.Security.MaxRows
	}

	if requestedRows > v.config.Security.MaxRows {
		return v.config.Security.MaxRows
	}

	return requestedRows
}

// isReadOnlyQuery checks if a query is read-only
func (v *Validator) isReadOnlyQuery(query string) bool {
	upperQuery := strings.ToUpper(strings.TrimSpace(query))

	// Check for CTE (WITH clause) - these are generally read-only if they end with SELECT
	if strings.HasPrefix(upperQuery, "WITH") {
		// Find the main statement after the CTE
		parenLevel := 0
		for i := 0; i < len(upperQuery); i++ {
			if upperQuery[i] == '(' {
				parenLevel++
			} else if upperQuery[i] == ')' {
				parenLevel--
			} else if parenLevel == 0 && upperQuery[i] == ' ' && i > 0 {
				// Found the end of the CTE name
				rest := strings.TrimSpace(upperQuery[i:])
				if strings.HasPrefix(rest, "SELECT") || strings.HasPrefix(rest, "SHOW") {
					return true
				}
				break
			}
		}
	}

	// Explicit read-only operations
	readOnlyPrefixes := []string{
		"SELECT",
		"SHOW",
		"EXPLAIN",
		"ANALYZE", // ANALYZE without parameters is read-only
	}

	for _, prefix := range readOnlyPrefixes {
		if strings.HasPrefix(upperQuery, prefix) {
			return true
		}
	}

	return false
}

// containsSQLInjection checks for common SQL injection patterns
func (v *Validator) containsSQLInjection(query string) (bool, string) {
	// Common SQL injection patterns
	injectionPatterns := []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{
			name:    "Comment injection",
			pattern: regexp.MustCompile(`--.*;`),
		},
		{
			name:    "Union injection",
			pattern: regexp.MustCompile(`(?i)\bUNION\s+(ALL\s+)?SELECT\b`),
		},
		{
			name:    "Multiple statements",
			pattern: regexp.MustCompile(`;\s*(SELECT|INSERT|UPDATE|DELETE|DROP|ALTER|CREATE|TRUNCATE)\b`),
		},
		{
			name:    "Hex encoding",
			pattern: regexp.MustCompile(`0x[0-9a-fA-F]+`),
		},
		{
			name:    "Stored procedure injection",
			pattern: regexp.MustCompile(`;\s*EXEC(?:UTE)?\s*@?\w+\s*\(?\s*?`),
		},
	}

	for _, ip := range injectionPatterns {
		if ip.pattern.MatchString(query) {
			return true, ip.name
		}
	}

	return false, ""
}

// containsDangerousOperation checks for operations that are dangerous in read-only mode
func (v *Validator) containsDangerousOperation(query string) (bool, string) {
	upperQuery := strings.ToUpper(strings.TrimSpace(query))

	dangerousOps := []struct {
		operation string
		prefixes  []string
	}{
		{
			operation: "Data modification",
			prefixes:  []string{"INSERT", "UPDATE", "DELETE", "TRUNCATE", "COPY"},
		},
		{
			operation: "Schema modification",
			prefixes:  []string{"CREATE", "ALTER", "DROP", "RENAME"},
		},
		{
			operation: "Transaction control",
			prefixes:  []string{"BEGIN", "COMMIT", "ROLLBACK", "SAVEPOINT"},
		},
		{
			operation: "Privilege operations",
			prefixes:  []string{"GRANT", "REVOKE"},
		},
		{
			operation: "Database operations",
			prefixes:  []string{"CREATE DATABASE", "DROP DATABASE", "ALTER DATABASE"},
		},
		{
			operation: "Index operations",
			prefixes:  []string{"CREATE INDEX", "DROP INDEX", "REINDEX"},
		},
		{
			operation: "Table operations",
			prefixes:  []string{"CREATE TABLE", "DROP TABLE", "ALTER TABLE"},
		},
	}

	for _, op := range dangerousOps {
		for _, prefix := range op.prefixes {
			if strings.HasPrefix(upperQuery, prefix) {
				return true, op.operation
			}
		}
	}

	return false, ""
}

// isValidIdentifier checks if a string is a valid SQL identifier
func isValidIdentifier(name string) bool {
	if name == "" {
		return false
	}

	// Check each character
	for i, r := range name {
		// First character must be letter or underscore
		if i == 0 && !isLetter(r) && r != '_' {
			return false
		}

		// Subsequent characters can be letters, digits, or underscores
		if !isLetter(r) && !isDigit(r) && r != '_' {
			return false
		}
	}

	return true
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// SanitizeIdentifier sanitizes an identifier for safe use in SQL queries
func (v *Validator) SanitizeIdentifier(name string) (string, error) {
	if !isValidIdentifier(name) {
		return "", fmt.Errorf("invalid identifier: %s", name)
	}

	// Quote with double quotes to handle case sensitivity and special characters
	return fmt.Sprintf(`"%s"`, strings.ReplaceAll(name, `"`, `""`)), nil
}

// ValidateParams checks if query parameters are safe
func (v *Validator) ValidateParams(params []interface{}) ValidationResult {
	if len(params) > 1000 {
		return ValidationResult{
			Valid:   false,
			Message: "Too many parameters (max: 1000)",
		}
	}

	for i, param := range params {
		// Check parameter type
		switch param.(type) {
		case int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64,
			bool,
			string, []byte, nil:
			// Allowed types
		default:
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("Invalid parameter type at index %d", i),
			}
		}

		// Check string parameters
		if str, ok := param.(string); ok {
			if len(str) > 10000 {
				return ValidationResult{
					Valid:   false,
					Message: fmt.Sprintf("String parameter at index %d exceeds maximum length", i),
				}
			}
		}
	}

	return ValidationResult{Valid: true}
}

// EstimateQueryCost provides a rough estimate of query cost
// Returns true if the query is expected to be expensive
func (v *Validator) EstimateQueryCost(query string) (expensive bool, reason string) {
	upperQuery := strings.ToUpper(query)

	// Check for expensive patterns
	expensivePatterns := []struct {
		pattern string
		reason  string
	}{
		{`SELECT.*FROM.*WHERE.*LIKE.*%`, "Pattern matching with leading wildcard"},
		{`SELECT.*FROM.*,.*FROM`, "Multiple table scans without join"},
		{`SELECT.*WHERE.*OR.*OR`, "Multiple OR conditions (may be slow)"},
		{`SELECT.*WHERE.*NOT IN`, "NOT IN subquery can be slow"},
		{`GROUP BY.*HAVING`, "GROUP BY with HAVING can be expensive"},
	}

	for _, ep := range expensivePatterns {
		matched, _ := regexp.MatchString(ep.pattern, upperQuery)
		if matched {
			return true, ep.reason
		}
	}

	return false, ""
}

// IsWriteQuery determines if a query modifies data
func (v *Validator) IsWriteQuery(query string) bool {
	return !v.isReadOnlyQuery(query)
}

// GetQueryType returns the type of query
func (v *Validator) GetQueryType(query string) string {
	upperQuery := strings.ToUpper(strings.TrimSpace(query))

	types := []string{
		"SELECT", "INSERT", "UPDATE", "DELETE", "CREATE", "ALTER", "DROP",
		"TRUNCATE", "GRANT", "REVOKE", "BEGIN", "COMMIT", "ROLLBACK",
		"SHOW", "EXPLAIN", "ANALYZE",
	}

	for _, t := range types {
		if strings.HasPrefix(upperQuery, t) {
			return t
		}
	}

	return "UNKNOWN"
}

// GetReadinessStatus returns the security readiness status
func (v *Validator) GetReadinessStatus() map[string]interface{} {
	status := map[string]interface{}{
		"readonly":         v.config.Security.ReadOnly,
		"max_rows":         v.config.Security.MaxRows,
		"query_timeout":    v.config.Security.QueryTimeout,
		"allowed_schemas":  v.config.Security.AllowedSchemas,
		"denied_schemas":   v.config.Security.DeniedSchemas,
	}

	// Add safety score
	safetyScore := 100
	if !v.config.Security.ReadOnly {
		safetyScore -= 30
	}
	if v.config.Security.MaxRows > 1000 {
		safetyScore -= 10
	}
	if len(v.config.Security.AllowedSchemas) > 0 {
		safetyScore += 10
	}
	status["safety_score"] = safetyScore

	return status
}
