package security

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Sanitizer provides input sanitization functions
type Sanitizer struct{}

// NewSanitizer creates a new input sanitizer
func NewSanitizer() *Sanitizer {
	return &Sanitizer{}
}

// SanitizeString sanitizes a string input by removing potentially dangerous characters
func (s *Sanitizer) SanitizeString(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Limit length
	if len(input) > 10000 {
		input = input[:10000]
	}

	return input
}

// SanitizeIdentifier sanitizes a SQL identifier (table name, column name, etc.)
func (s *Sanitizer) SanitizeIdentifier(input string) (string, error) {
	input = strings.TrimSpace(input)

	// Remove quotes and re-validate
	input = strings.Trim(input, `"'` + "`")

	// Check for valid identifier format
	if !isValidSQLIdentifier(input) {
		return "", fmt.Errorf("invalid SQL identifier: %s", input)
	}

	// Double quotes for PostgreSQL identifiers
	return fmt.Sprintf(`"%s"`, strings.ReplaceAll(input, `"`, `""`)), nil
}

// SanitizeTableName sanitizes a table name with optional schema
func (s *Sanitizer) SanitizeTableName(input string) (string, error) {
	input = strings.TrimSpace(input)

	// Split schema and table
	parts := strings.Split(input, ".")
	if len(parts) > 2 {
		return "", fmt.Errorf("invalid table name format: %s", input)
	}

	if len(parts) == 1 {
		// Just table name
		sanitized, err := s.SanitizeIdentifier(parts[0])
		if err != nil {
			return "", err
		}
		return sanitized, nil
	}

	// Schema.table format
	schema, err := s.SanitizeIdentifier(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid schema name: %w", err)
	}

	table, err := s.SanitizeIdentifier(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid table name: %w", err)
	}

	return fmt.Sprintf("%s.%s", schema, table), nil
}

// SanitizeSQLQuery removes potential SQL injection from a query string
// Note: This is a last resort; always use parameterized queries when possible
func (s *Sanitizer) SanitizeSQLQuery(query string) (string, error) {
	// Check for multiple statements
	if strings.Contains(query, ";") {
		// Split and check if there are multiple statements
		parts := strings.Split(query, ";")
		hasMultiple := false
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" && !strings.HasPrefix(strings.ToUpper(trimmed), "SELECT") &&
				!strings.HasPrefix(strings.ToUpper(trimmed), "WITH") &&
				!strings.HasPrefix(strings.ToUpper(trimmed), "SHOW") {
				hasMultiple = true
				break
			}
		}
		if hasMultiple {
			return "", fmt.Errorf("multiple SQL statements detected")
		}
	}

	// Check for comment injection
	if strings.Contains(query, "--") && strings.Contains(query, ";") {
		return "", fmt.Errorf("potential SQL injection via comments detected")
	}

	// Remove trailing semicolons
	query = strings.TrimRight(query, ";")

	return query, nil
}

// SanitizeLogMessage sanitizes log messages to prevent log injection
func (s *Sanitizer) SanitizeLogMessage(input string) string {
	// Remove line breaks that could break log format
	input = strings.ReplaceAll(input, "\n", " ")
	input = strings.ReplaceAll(input, "\r", " ")

	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Limit length
	if len(input) > 1000 {
		input = input[:1000]
	}

	return input
}

// EscapeLikePattern escapes special characters in a LIKE pattern
func (s *Sanitizer) EscapeLikePattern(pattern string) string {
	// Escape special LIKE characters: %, _, \
	escaped := strings.ReplaceAll(pattern, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `%`, `\%`)
	escaped = strings.ReplaceAll(escaped, `_`, `\_`)
	return escaped
}

// ValidateAndSanitizeJSONKey validates and sanitizes a JSON key
func (s *Sanitizer) ValidateAndSanitizeJSONKey(key string) (string, error) {
	key = strings.TrimSpace(key)

	if key == "" {
		return "", fmt.Errorf("JSON key cannot be empty")
	}

	// Check for valid JSON key format
	if !isValidJSONKey(key) {
		return "", fmt.Errorf("invalid JSON key: %s", key)
	}

	return key, nil
}

// StripControlCharacters removes control characters from a string
func (s *Sanitizer) StripControlCharacters(input string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, input)
}

// TruncateString safely truncates a string to a maximum length
func (s *Sanitizer) TruncateString(input string, maxLen int) string {
	if len(input) <= maxLen {
		return input
	}

	// Try to truncate at a word boundary
	if maxLen > 3 {
		lastSpace := strings.LastIndex(input[:maxLen-3], " ")
		if lastSpace > maxLen/2 {
			return input[:lastSpace] + "..."
		}
	}

	return input[:maxLen-3] + "..."
}

// CleanErrorMessages removes sensitive information from error messages
func (s *Sanitizer) CleanErrorMessage(msg string) string {
	// Remove potential sensitive patterns
	sensitivePatterns := []*regexp.Regexp{
		regexp.MustCompile(`password['"]?\s*[:=]\s*['"]?[^'"\s]+`),
		regexp.MustCompile(`secret['"]?\s*[:=]\s*['"]?[^'"\s]+`),
		regexp.MustCompile(`token['"]?\s*[:=]\s*['"]?[^'"\s]+`),
		regexp.MustCompile(`key['"]?\s*[:=]\s*['"]?[^'"\s]+`),
		regexp.MustCompile(`at\s+[^@]+@[^:]+:[0-9]+`), // File paths
	}

	for _, pattern := range sensitivePatterns {
		msg = pattern.ReplaceAllString(msg, "[REDACTED]")
	}

	return msg
}

// isValidSQLIdentifier checks if a string is a valid SQL identifier
func isValidSQLIdentifier(name string) bool {
	if name == "" {
		return false
	}

	// Check if it's a quoted identifier
	if strings.HasPrefix(name, `"`) && strings.HasSuffix(name, `"`) {
		// Remove quotes and validate the inner content
		inner := name[1 : len(name)-1]
		// Check for escaped quotes
		if strings.Contains(inner, `""`) {
			// Validate that quotes are properly escaped
			parts := strings.Split(inner, `""`)
			for i, part := range parts {
				if i < len(parts)-1 && strings.HasSuffix(part, `\`) {
					return false
				}
			}
		}
		return len(inner) > 0
	}

	// Unquoted identifier rules
	// Must start with letter or underscore
	// Can contain letters, digits, and underscores
	first := true
	for _, r := range name {
		if first {
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
			first = false
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return false
			}
		}
	}

	return true
}

// isValidJSONKey checks if a string is a valid JSON key
func isValidJSONKey(key string) bool {
	if key == "" {
		return false
	}

	// JSON keys must be valid strings
	// Check for control characters
	for _, r := range key {
		if unicode.IsControl(r) && r != '\t' {
			return false
		}
	}

	// Check for reasonable length
	if len(key) > 1000 {
		return false
	}

	return true
}

// SanitizeList sanitizes a list of string values
func (s *Sanitizer) SanitizeList(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		sanitized := s.SanitizeString(item)
		if sanitized != "" {
			result = append(result, sanitized)
		}
	}
	return result
}

// ValidateAndLimitParams validates and limits parameters
func (s *Sanitizer) ValidateAndLimitParams(params []interface{}, maxParams int) ([]interface{}, error) {
	if len(params) > maxParams {
		return nil, fmt.Errorf("too many parameters: %d (max: %d)", len(params), maxParams)
	}

	result := make([]interface{}, len(params))
	for i, param := range params {
		switch v := param.(type) {
		case string:
			result[i] = s.SanitizeString(v)
		case []string:
			result[i] = s.SanitizeList(v)
		default:
			result[i] = param
		}
	}

	return result, nil
}

// FormatQueryForLogging formats a query for logging, limiting its length
func (s *Sanitizer) FormatQueryForLogging(query string, maxLen int) string {
	query = strings.TrimSpace(query)
	if len(query) > maxLen {
		return query[:maxLen] + "..."
	}
	return query
}

// MaskConnectionString masks sensitive parts of a connection string
func (s *Sanitizer) MaskConnectionString(connStr string) string {
	// Mask password
	masked := regexp.MustCompile(`password=[^'"\s]+`).ReplaceAllString(connStr, "password=***")
	masked = regexp.MustCompile(`password='[^']+`).ReplaceAllString(masked, "password='***")

	return masked
}

// DetectEncodingIssues detects potential encoding issues in a string
func (s *Sanitizer) DetectEncodingIssues(input string) []string {
	issues := []string{}

	// Check for null bytes
	if strings.Contains(input, "\x00") {
		issues = append(issues, "null bytes detected")
	}

	// Check for invalid UTF-8
	for i, r := range input {
		if r == unicode.ReplacementChar {
			issues = append(issues, fmt.Sprintf("invalid UTF-8 sequence at position %d", i))
		}
	}

	return issues
}

// NormalizeWhitespace normalizes whitespace in a string
func (s *Sanitizer) NormalizeWhitespace(input string) string {
	// Replace multiple spaces with single space
	multipleSpaces := regexp.MustCompile(`\s+`)
	normalized := multipleSpaces.ReplaceAllString(input, " ")

	// Trim leading and trailing whitespace
	return strings.TrimSpace(normalized)
}
