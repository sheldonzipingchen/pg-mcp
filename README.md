# PostgreSQL MCP Server

> A production-ready [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server that enables AI assistants (like Claude) to securely interact with PostgreSQL databases.

## Overview

This server provides a secure, efficient bridge between AI assistants and PostgreSQL databases. It uses stdio transport for communication and implements comprehensive security controls to protect your data while enabling powerful database interactions.

## Features

### Core Capabilities
- **Secure Database Access** – Configurable read-only mode (enabled by default)
- **Schema Inspection** – Browse tables, columns, constraints, indexes, and relationships
- **Query Execution** – Run SELECT queries with parameterized statements
- **Connection Pooling** – Efficient connection management with health checks
- **Security Controls** – Schema access control, query timeouts, row limits

### MCP Tools
| Tool | Description |
|------|-------------|
| `read_query` | Execute read-only SELECT queries |
| `execute_query` | Execute any SQL query (writes require disabling read-only mode) |
| `list_tables` | List all tables in the database or a specific schema |
| `describe_table` | Get detailed schema information about a table |
| `get_table_info` | Get comprehensive info including schema and sample data |
| `list_schemas` | List all accessible schemas |

## Installation

### Prerequisites
- Go 1.21 or later
- PostgreSQL database access
- (macOS only) Xcode Command Line Tools for code signing

### From Source

```bash
git clone https://github.com/sheldonzipingchen/pg-mcp.git
cd pg-mcp
make build
```

The binary will be created at `bin/pgmcp`.

### Install to System Path

```bash
make build
cp bin/pgmcp /usr/local/bin/pgmcp  # or your preferred path
```

### Using Go Install

```bash
go install github.com/sheldonzipingchen/pg-mcp/cmd/pgmcp@latest
```

**macOS Users**: After building, the binary is automatically signed. If you manually build without make, sign it with:
```bash
codesign --force --deep -s - /path/to/pgmcp
```

## Configuration

Configuration is loaded from environment variables (recommended) or a YAML config file.

### Environment Variables

```bash
# Database Connection (Required)
PGMCP_DB_HOST=localhost
PGMCP_DB_PORT=5432
PGMCP_DB_USER=postgres
PGMCP_DB_PASSWORD=your_password
PGMCP_DB_NAME=mydb

# Connection Options (Optional)
PGMCP_DB_SSLMODE=disable              # Options: disable, require, verify-ca, verify-full
PGMCP_DB_MAX_CONNS=10                 # Connection pool size
PGMCP_DB_MIN_CONNS=1
PGMCP_DB_CONNECT_TIMEOUT=10           # Connection timeout in seconds

# Security Settings (Optional)
PGMCP_SECURITY_READONLY=true          # Allow only SELECT queries
PGMCP_SECURITY_MAX_ROWS=1000          # Max rows per query (max: 10000)
PGMCP_SECURITY_QUERY_TIMEOUT=30       # Query timeout in seconds
PGMCP_SECURITY_ALLOWED_SCHEMAS=public,analytics
PGMCP_SECURITY_DENIED_SCHEMAS=pg_catalog,information_schema

# Logging (Optional)
PGMCP_LOG_LEVEL=info                  # debug, info, warn, error, fatal
PGMCP_LOG_FORMAT=json                 # json or text
PGMCP_LOG_OUTPUT=stderr               # stderr or file path
```

### Configuration File

Create a `config.yaml` file:

```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: ""
  database: mydb
  sslmode: disable
  max_conns: 10
  min_conns: 1
  connect_timeout: 10

security:
  readonly: true
  max_rows: 1000
  query_timeout: 30
  allowed_schemas: ["public"]
  denied_schemas: ["pg_catalog", "information_schema"]

logging:
  level: info
  format: json
  output: stderr
```

See [configs/config.yaml.example](configs/config.yaml.example) for all options.

## Claude Desktop Setup

### macOS

Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "postgres": {
      "command": "/usr/local/bin/pgmcp",
      "env": {
        "PGMCP_DB_HOST": "localhost",
        "PGMCP_DB_PORT": "5432",
        "PGMCP_DB_USER": "readonly_user",
        "PGMCP_DB_PASSWORD": "your_secure_password",
        "PGMCP_DB_NAME": "mydb",
        "PGMCP_SECURITY_READONLY": "true",
        "PGMCP_LOG_LEVEL": "info"
      }
    }
  }
}
```

### Windows

Edit `%APPDATA%\Claude\claude_desktop_config.json` with the same format.

**Note**: On Windows, use backslashes for paths or forward slashes with proper escaping.

## Usage Examples

### Query Data

```json
{
  "sql": "SELECT * FROM users WHERE active = $1 LIMIT 10",
  "params": [true]
}
```

### List Tables

```json
{
  "schema": "public"
}
```

### Describe Table

```json
{
  "table_name": "users",
  "schema": "public"
}
```

### Get Table Info with Sample Data

```json
{
  "table_name": "orders",
  "schema": "public"
}
```

## Development

### Build

```bash
make build
```

### Run Tests

```bash
make test
```

### Run with Coverage

```bash
make test-coverage
```

### Format Code

```bash
make fmt
```

### Lint

```bash
make lint
```

### Build for Multiple Platforms

```bash
make build-all
```

## Project Structure

```
pg-mcp/
├── cmd/pgmcp/          # Application entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── database/       # Database connection and schema queries
│   ├── mcp/            # MCP server implementation
│   ├── security/       # Query validation and sanitization
│   └── logger/         # Structured logging
├── pkg/pgmcp/          # Shared types and errors
├── configs/            # Configuration examples
├── Makefile
└── README.md
```

## Security Best Practices

### 1. Use Read-Only Database Users

Create a dedicated user with minimal permissions:

```sql
CREATE USER mcp_readonly WITH PASSWORD 'secure_password';
GRANT CONNECT ON DATABASE mydb TO mcp_readonly;
GRANT USAGE ON SCHEMA public TO mcp_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO mcp_readonly;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO mcp_readonly;
```

### 2. Enable Read-Only Mode

Keep `PGMCP_SECURITY_READONLY=true` unless write access is absolutely necessary.

### 3. Limit Schema Access

Use `PGMCP_SECURITY_ALLOWED_SCHEMAS` to restrict access to specific schemas only.

```bash
PGMCP_SECURITY_ALLOWED_SCHEMAS=public,analytics
```

### 4. Set Row Limits

Configure `PGMCP_SECURITY_MAX_ROWS` to prevent large result sets.

```bash
PGMCP_SECURITY_MAX_ROWS=1000
```

### 5. Use SSL Connections

For remote databases, always use SSL:

```bash
PGMCP_DB_SSLMODE=require
```

## Troubleshooting

### macOS: "Killed: 9" Error

If the process is killed immediately on macOS, the binary needs to be signed:

```bash
codesign --force --deep -s - /path/to/pgmcp
```

The Makefile automatically signs binaries during build.

### Connection Failures

1. Verify database credentials and host
2. Check firewall rules
3. Ensure the database allows remote connections
4. Review PostgreSQL `pg_hba.conf` settings

### Permission Errors

1. Verify the database user has necessary privileges
2. Check schema access permissions
3. Review `ALLOWED_SCHEMAS` configuration

### Enable Debug Logging

```bash
PGMCP_LOG_LEVEL=debug
```

Logs are written to stderr by default and won't interfere with MCP protocol communication.

## License

MIT License - see LICENSE file for details.

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## Support

For issues and questions, please use the [GitHub Issues](https://github.com/sheldonzipingchen/pg-mcp/issues).

---

**Built with** [mcp-go](https://github.com/mark3labs/mcp-go) • **Powered by** [pgx](https://github.com/jackc/pgx)
