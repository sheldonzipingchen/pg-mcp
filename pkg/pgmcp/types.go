package pgmcp

// Common types used across the pgmcp package

// QueryResult represents the result of a database query
type QueryResult struct {
	Columns      []string                 `json:"columns"`
	Rows         []map[string]interface{} `json:"rows"`
	RowsAffected int64                    `json:"rows_affected"`
	Duration     int64                    `json:"duration_ms"`
	Message      string                   `json:"message,omitempty"`
}

// TableInfo represents information about a database table
type TableInfo struct {
	SchemaName    string       `json:"schema_name"`
	TableName     string       `json:"table_name"`
	RowCount      int64        `json:"row_count,omitempty"`
	TableSize     string       `json:"table_size,omitempty"`
	Columns       []ColumnInfo `json:"columns,omitempty"`
	Constraints   []Constraint `json:"constraints,omitempty"`
	Indexes       []Index      `json:"indexes,omitempty"`
	PrimaryKeys   []string     `json:"primary_keys,omitempty"`
	ForeignKeys   []ForeignKey `json:"foreign_keys,omitempty"`
}

// ColumnInfo represents information about a table column
type ColumnInfo struct {
	Name               string  `json:"name"`
	DataType           string  `json:"data_type"`
	IsNullable         bool    `json:"is_nullable"`
	ColumnDefault      *string `json:"column_default,omitempty"`
	CharacterMaxLength *int    `json:"character_maximum_length,omitempty"`
	NumericPrecision   *int    `json:"numeric_precision,omitempty"`
	NumericScale       *int    `json:"numeric_scale,omitempty"`
	OrdinalPosition    int     `json:"ordinal_position"`
}

// Constraint represents a table constraint
type Constraint struct {
	ConstraintName string `json:"constraint_name"`
	ConstraintType string `json:"constraint_type"`
}

// Index represents a table index
type Index struct {
	IndexName string   `json:"index_name"`
	IndexType string   `json:"index_type"`
	IsUnique  bool     `json:"is_unique"`
	IsPrimary bool     `json:"is_primary"`
	Columns   []string `json:"columns"`
}

// ForeignKey represents a foreign key relationship
type ForeignKey struct {
	ConstraintName      string `json:"constraint_name"`
	Columns             string `json:"columns"`
	ForeignTableSchema  string `json:"foreign_table_schema"`
	ForeignTableName    string `json:"foreign_table_name"`
	ForeignColumns      string `json:"foreign_columns"`
	OnUpdate            string `json:"on_update"`
	OnDelete            string `json:"on_delete"`
}

// ServerInfo represents server information
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Status  string `json:"status"`
}

// ConnectionInfo represents database connection information
type ConnectionInfo struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Database     string `json:"database"`
	User         string `json:"user"`
	SSLMode      string `json:"sslmode"`
	MaxConns     int    `json:"max_conns"`
	MinConns     int    `json:"min_conns"`
	CurrentConns int32  `json:"current_conns"`
	IdleConns    int32  `json:"idle_conns"`
}

// SecurityStatus represents the security configuration status
type SecurityStatus struct {
	ReadOnly       bool     `json:"readonly"`
	MaxRows        int      `json:"max_rows"`
	QueryTimeout   int      `json:"query_timeout"`
	AllowedSchemas []string `json:"allowed_schemas,omitempty"`
	DeniedSchemas  []string `json:"denied_schemas,omitempty"`
	SafetyScore    int      `json:"safety_score"`
}

// HealthStatus represents the health status of a component
type HealthStatus struct {
	Healthy      bool      `json:"healthy"`
	LastChecked  string    `json:"last_checked"`
	ErrorMessage string    `json:"error_message,omitempty"`
}

// ListResult represents the result of a list operation
type ListResult struct {
	Items []interface{} `json:"items"`
	Count int           `json:"count"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

// ToolRequest represents a tool execution request
type ToolRequest struct {
	ToolName string                 `json:"tool_name"`
	Args     map[string]interface{} `json:"arguments"`
}

// ToolResponse represents a tool execution response
type ToolResponse struct {
	Success bool        `json:"success"`
	Result  interface{} `json:"result,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo represents detailed error information
type ErrorInfo struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Query   string `json:"query,omitempty"`
}

// ResourceRequest represents a resource read request
type ResourceRequest struct {
	URI string `json:"uri"`
}

// ResourceResponse represents a resource read response
type ResourceResponse struct {
	URI      string      `json:"uri"`
	Content  interface{} `json:"content"`
	MimeType string      `json:"mime_type"`
}

// PromptRequest represents a prompt generation request
type PromptRequest struct {
	PromptName string                 `json:"prompt_name"`
	Args       map[string]interface{} `json:"arguments"`
}

// PromptResponse represents a prompt generation response
type PromptResponse struct {
	Messages []Message `json:"messages"`
}

// Message represents a message in a prompt
type Message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}
