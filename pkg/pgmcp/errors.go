package pgmcp

import (
	"fmt"
)

// Error types for the pgmcp package

// ConfigError represents a configuration error
type ConfigError struct {
	Field   string
	Message string
	Err     error
}

func (e *ConfigError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("config error for field '%s': %s: %v", e.Field, e.Message, e.Err)
	}
	return fmt.Sprintf("config error for field '%s': %s", e.Field, e.Message)
}

func (e *ConfigError) Unwrap() error {
	return e.Err
}

// NewConfigError creates a new ConfigError
func NewConfigError(field, message string, err error) *ConfigError {
	return &ConfigError{
		Field:   field,
		Message: message,
		Err:     err,
	}
}

// DatabaseError represents a database-related error
type DatabaseError struct {
	Operation string
	Message   string
	Err       error
}

func (e *DatabaseError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("database error during '%s': %s: %v", e.Operation, e.Message, e.Err)
	}
	return fmt.Sprintf("database error during '%s': %s", e.Operation, e.Message)
}

func (e *DatabaseError) Unwrap() error {
	return e.Err
}

// NewDatabaseError creates a new DatabaseError
func NewDatabaseError(operation, message string, err error) *DatabaseError {
	return &DatabaseError{
		Operation: operation,
		Message:   message,
		Err:       err,
	}
}

// SecurityError represents a security-related error
type SecurityError struct {
	Violation string
	Message   string
	Err       error
}

func (e *SecurityError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("security violation '%s': %s: %v", e.Violation, e.Message, e.Err)
	}
	return fmt.Sprintf("security violation '%s': %s", e.Violation, e.Message)
}

func (e *SecurityError) Unwrap() error {
	return e.Err
}

// NewSecurityError creates a new SecurityError
func NewSecurityError(violation, message string, err error) *SecurityError {
	return &SecurityError{
		Violation: violation,
		Message:   message,
		Err:       err,
	}
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
	Value   interface{}
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s (value: %v)", e.Field, e.Message, e.Value)
}

// NewValidationError creates a new ValidationError
func NewValidationError(field, message string, value interface{}) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	}
}

// QueryError represents a query execution error
type QueryError struct {
	Query   string
	Message string
	Err     error
}

func (e *QueryError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("query error: %s: %v", e.Message, e.Err)
	}
	return fmt.Sprintf("query error: %s", e.Message)
}

func (e *QueryError) Unwrap() error {
	return e.Err
}

// NewQueryError creates a new QueryError
func NewQueryError(query, message string, err error) *QueryError {
	return &QueryError{
		Query:   query,
		Message: message,
		Err:     err,
	}
}

// ConnectionError represents a connection-related error
type ConnectionError struct {
	Host    string
	Port    int
	Message string
	Err     error
}

func (e *ConnectionError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("connection error to %s:%d: %s: %v", e.Host, e.Port, e.Message, e.Err)
	}
	return fmt.Sprintf("connection error to %s:%d: %s", e.Host, e.Port, e.Message)
}

func (e *ConnectionError) Unwrap() error {
	return e.Err
}

// NewConnectionError creates a new ConnectionError
func NewConnectionError(host string, port int, message string, err error) *ConnectionError {
	return &ConnectionError{
		Host:    host,
		Port:    port,
		Message: message,
		Err:     err,
	}
}

// ResourceError represents a resource-related error
type ResourceError struct {
	URI     string
	Message string
	Err     error
}

func (e *ResourceError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("resource error for '%s': %s: %v", e.URI, e.Message, e.Err)
	}
	return fmt.Sprintf("resource error for '%s': %s", e.URI, e.Message)
}

func (e *ResourceError) Unwrap() error {
	return e.Err
}

// NewResourceError creates a new ResourceError
func NewResourceError(uri, message string, err error) *ResourceError {
	return &ResourceError{
		URI:     uri,
		Message: message,
		Err:     err,
	}
}

// ToolError represents a tool execution error
type ToolError struct {
	Tool    string
	Message string
	Err     error
}

func (e *ToolError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("tool error '%s': %s: %v", e.Tool, e.Message, e.Err)
	}
	return fmt.Sprintf("tool error '%s': %s", e.Tool, e.Message)
}

func (e *ToolError) Unwrap() error {
	return e.Err
}

// NewToolError creates a new ToolError
func NewToolError(tool, message string, err error) *ToolError {
	return &ToolError{
		Tool:    tool,
		Message: message,
		Err:     err,
	}
}

// TimeoutError represents a timeout error
type TimeoutError struct {
	Operation string
	Timeout   int
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("timeout error: operation '%s' exceeded timeout of %d seconds", e.Operation, e.Timeout)
}

// NewTimeoutError creates a new TimeoutError
func NewTimeoutError(operation string, timeout int) *TimeoutError {
	return &TimeoutError{
		Operation: operation,
		Timeout:   timeout,
	}
}

// IsReadOnlyError returns true if the error is due to read-only mode
func IsReadOnlyError(err error) bool {
	if secErr, ok := err.(*SecurityError); ok {
		return secErr.Violation == "write_operation_in_readonly_mode"
	}
	return false
}

// IsConnectionError returns true if the error is a connection error
func IsConnectionError(err error) bool {
	_, ok := err.(*ConnectionError)
	return ok
}

// IsValidationError returns true if the error is a validation error
func IsValidationError(err error) bool {
	_, ok := err.(*ValidationError)
	return ok
}

// IsConfigError returns true if the error is a configuration error
func IsConfigError(err error) bool {
	_, ok := err.(*ConfigError)
	return ok
}

// IsSecurityError returns true if the error is a security error
func IsSecurityError(err error) bool {
	_, ok := err.(*SecurityError)
	return ok
}
