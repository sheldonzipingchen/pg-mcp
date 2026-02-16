package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the PostgreSQL MCP server
type Config struct {
	Database DatabaseConfig `mapstructure:"database"`
	Security SecurityConfig `mapstructure:"security"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	Server   ServerConfig   `mapstructure:"server"`
}

// DatabaseConfig holds PostgreSQL connection configuration
type DatabaseConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	SSLMode      string `mapstructure:"sslmode"`
	MaxConns     int    `mapstructure:"max_conns"`
	MinConns     int    `mapstructure:"min_conns"`
	MaxConnIdle  time.Duration `mapstructure:"max_conn_idle"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	ConnectTimeout time.Duration `mapstructure:"connect_timeout"`
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	ReadOnly      bool     `mapstructure:"readonly"`
	MaxRows       int      `mapstructure:"max_rows"`
	QueryTimeout  int      `mapstructure:"query_timeout"`
	AllowedSchemas []string `mapstructure:"allowed_schemas"`
	DeniedSchemas  []string `mapstructure:"denied_schemas"`
	AllowedQueries []string `mapstructure:"allowed_queries"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// ServerConfig holds MCP server configuration
type ServerConfig struct {
	Name        string `mapstructure:"name"`
	Version     string `mapstructure:"version"`
	Description string `mapstructure:"description"`
}

// Load reads configuration from environment variables, config file, and defaults
// Priority: Environment Variables > Config File > Defaults
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	setDefaults(v)

	// Configure viper
	v.SetEnvPrefix("PGMCP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Look for config file in current directory and home directory
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("$HOME/.pgmcp")
	v.AddConfigPath("/etc/pgmcp")

	// Try to read config file (ignore if not found)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Validate database configuration
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Port <= 0 || c.Database.Port > 65535 {
		return fmt.Errorf("database port must be between 1 and 65535")
	}
	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}

	// Validate security configuration
	if c.Security.MaxRows < 0 {
		return fmt.Errorf("max_rows cannot be negative")
	}
	if c.Security.MaxRows > 10000 {
		return fmt.Errorf("max_rows cannot exceed 10000")
	}
	if c.Security.QueryTimeout <= 0 {
		return fmt.Errorf("query_timeout must be positive")
	}

	// Validate logging configuration
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true, "fatal": true,
	}
	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}

	return nil
}

// GetDSN builds the PostgreSQL connection string
func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Database,
		c.Database.SSLMode,
	)
}

// IsSchemaAllowed checks if a schema is allowed based on whitelist/blacklist
func (c *Config) IsSchemaAllowed(schema string) bool {
	// If no explicit schema configuration, allow all schemas except pg_catalog and information_schema by default
	if len(c.Security.AllowedSchemas) == 0 && len(c.Security.DeniedSchemas) == 0 {
		defaultDenied := map[string]bool{
			"pg_catalog": false,
			"information_schema": false,
		}
		return !defaultDenied[schema]
	}

	// Check whitelist first (if specified)
	if len(c.Security.AllowedSchemas) > 0 {
		for _, allowed := range c.Security.AllowedSchemas {
			if allowed == schema {
				return true
			}
		}
		return false
	}

	// Check blacklist (if no whitelist)
	if len(c.Security.DeniedSchemas) > 0 {
		for _, denied := range c.Security.DeniedSchemas {
			if denied == schema {
				return false
			}
		}
	}

	return true
}

// LoadFromEnv is a helper to load config from environment variables
// This is useful when running as an MCP server via Claude Desktop
func LoadFromEnv() (*Config, error) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:     getEnv("PGMCP_DB_HOST", "localhost"),
			Port:     getEnvInt("PGMCP_DB_PORT", 5432),
			User:     getEnv("PGMCP_DB_USER", "postgres"),
			Password: getEnv("PGMCP_DB_PASSWORD", ""),
			Database: getEnv("PGMCP_DB_NAME", ""),
			SSLMode:  getEnv("PGMCP_DB_SSLMODE", "disable"),
			MaxConns: getEnvInt("PGMCP_DB_MAX_CONNS", 10),
			MinConns: getEnvInt("PGMCP_DB_MIN_CONNS", 1),
			MaxConnIdle: time.Duration(getEnvInt("PGMCP_DB_MAX_CONN_IDLE", 300)) * time.Second,
			MaxConnLifetime: time.Duration(getEnvInt("PGMCP_DB_MAX_CONN_LIFETIME", 3600)) * time.Second,
			ConnectTimeout: time.Duration(getEnvInt("PGMCP_DB_CONNECT_TIMEOUT", 10)) * time.Second,
		},
		Security: SecurityConfig{
			ReadOnly:      getEnvBool("PGMCP_SECURITY_READONLY", true),
			MaxRows:       getEnvInt("PGMCP_SECURITY_MAX_ROWS", 1000),
			QueryTimeout:  getEnvInt("PGMCP_SECURITY_QUERY_TIMEOUT", 30),
			AllowedSchemas: splitEnv(getEnv("PGMCP_SECURITY_ALLOWED_SCHEMAS", "")),
			DeniedSchemas:  splitEnv(getEnv("PGMCP_SECURITY_DENIED_SCHEMAS", "pg_catalog,information_schema")),
		},
		Logging: LoggingConfig{
			Level:  getEnv("PGMCP_LOG_LEVEL", "info"),
			Format: getEnv("PGMCP_LOG_FORMAT", "json"),
			Output: getEnv("PGMCP_LOG_OUTPUT", "stdout"),
		},
		Server: ServerConfig{
			Name:        getEnv("PGMCP_SERVER_NAME", "PostgreSQL MCP Server"),
			Version:     getEnv("PGMCP_SERVER_VERSION", "1.0.0"),
			Description: getEnv("PGMCP_SERVER_DESC", "MCP server for PostgreSQL database access"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Helper functions for environment variable parsing
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return strings.ToLower(value) == "true" || value == "1"
	}
	return defaultValue
}

func splitEnv(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
