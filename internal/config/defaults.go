package config

import "github.com/spf13/viper"
import "time"

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Database defaults
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.password", "")
	v.SetDefault("database.database", "")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.max_conns", 10)
	v.SetDefault("database.min_conns", 1)
	v.SetDefault("database.max_conn_idle", int64(300))  // 5 minutes in seconds
	v.SetDefault("database.max_conn_lifetime", int64(3600)) // 1 hour in seconds
	v.SetDefault("database.connect_timeout", int64(10)) // 10 seconds

	// Security defaults - SAFE BY DEFAULT
	v.SetDefault("security.readonly", true)
	v.SetDefault("security.max_rows", 1000)
	v.SetDefault("security.query_timeout", 30) // 30 seconds
	v.SetDefault("security.allowed_schemas", []string{})
	v.SetDefault("security.denied_schemas", []string{"pg_catalog", "information_schema"})

	// Logging defaults
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")
	v.SetDefault("logging.output", "stdout")

	// Server defaults
	v.SetDefault("server.name", "PostgreSQL MCP Server")
	v.SetDefault("server.version", "1.0.0")
	v.SetDefault("server.description", "MCP server for PostgreSQL database access")
}

// DefaultConfig returns a config with all default values
func DefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Host:            "localhost",
			Port:            5432,
			User:            "postgres",
			Password:        "",
			Database:        "",
			SSLMode:         "disable",
			MaxConns:        10,
			MinConns:        1,
			MaxConnIdle:     5 * time.Minute,
			MaxConnLifetime: 1 * time.Hour,
			ConnectTimeout:  10 * time.Second,
		},
		Security: SecurityConfig{
			ReadOnly:        true,
			MaxRows:         1000,
			QueryTimeout:    30,
			AllowedSchemas:  []string{},
			DeniedSchemas:   []string{"pg_catalog", "information_schema"},
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
		Server: ServerConfig{
			Name:        "PostgreSQL MCP Server",
			Version:     "1.0.0",
			Description: "MCP server for PostgreSQL database access",
		},
	}
}
