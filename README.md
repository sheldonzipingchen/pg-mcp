# PostgreSQL MCP Server

A production-ready [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server that enables AI assistants (like Claude) to securely interact with PostgreSQL databases.

## Features

- **Secure Database Access**: Configurable read-only mode (default: enabled)
- **Schema Inspection**: Browse tables, columns, constraints, indexes, and relationships
- **Query Execution**: Run SELECT queries with parameterized statements
- **Resource-Based Discovery**: Expose database schema as MCP resources
- **Security Controls**: Schema access control, query timeouts, row limits
- **Connection Pooling**: Efficient connection management with health checks

## Security

This server is designed with security as the top priority:

- **Read-Only by Default**: Only SELECT queries are allowed unless explicitly enabled
- **SQL Injection Protection**: Parameterized queries and input sanitization
- **Schema Access Control**: Whitelist/blacklist schemas for fine-grained access
- **Query Timeouts**: Prevent long-running queries from blocking
- **Row Limits**: Maximum row limits to prevent large result sets
- **Connection Security**: SSL/TLS support for database connections

## Installation

### From Source

```bash
git clone https://github.com/yourusername/pg-mcp.git
cd pg-mcp
make build
```

The binary will be created at `bin/pgmcp`.

### Using Go

```bash
go install github.com/yourusername/pg-mcp/cmd/pgmcp@latest
```

## Configuration

Configuration is loaded from environment variables (recommended) or a YAML config file.

### Environment Variables

```bash
# Required
PGMCP_DB_HOST=localhost
PGMCP_DB_PORT=5432
PGMCP_DB_USER=postgres
PGMCP_DB_PASSWORD=secret
PGMCP_DB_NAME=mydb

# Optional (defaults shown)
PGMCP_DB_SSLMODE=disable
PGMCP_SECURITY_READONLY=true    # Set to false to enable write operations
PGMCP_SECURITY_MAX_ROWS=1000    # Maximum rows per query (max: 10000)
PGMCP_SECURITY_QUERY_TIMEOUT=30 # Query timeout in seconds
PGMCP_LOG_LEVEL=info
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

security:
  readonly: true
  max_rows: 1000
  query_timeout: 30
  allowed_schemas: ["public"]
  denied_schemas: ["pg_catalog", "information_schema"]

logging:
  level: info
  format: json
  output: stdout
```

See [configs/config.yaml.example](configs/config.yaml.example) for all options.

## Claude Desktop Setup

To use this MCP server with Claude Desktop, add it to your Claude Desktop configuration:

### macOS

Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "postgres": {
      "command": "/path/to/pg-mcp/bin/pgmcp",
      "env": {
        "PGMCP_DB_HOST": "localhost",
        "PGMCP_DB_PORT": "5432",
        "PGMCP_DB_USER": "readonly_user",
        "PGMCP_DB_PASSWORD": "your_password",
        "PGMCP_DB_NAME": "mydb",
        "PGMCP_SECURITY_READONLY": "true"
      }
    }
  }
}
```

### Windows

Edit `%APPDATA%\Claude\claude_desktop_config.json` with the same format.

## Available Tools

### `read_query`
Execute a read-only SELECT query.

```json
{
  "sql": "SELECT * FROM users WHERE active = $1",
  "params": [true],
  "max_rows": 100
}
```

### `execute_query`
Execute any SQL query (write operations require `SECURITY_READONLY=false`).

```json
{
  "sql": "SELECT count(*) FROM orders WHERE created_at > $1",
  "params": ["2024-01-01"]
}
```

### `list_tables`
List all tables in the database or a specific schema.

```json
{
  "schema": "public"
}
```

### `describe_table`
Get detailed schema information about a specific table.

```json
{
  "table_name": "users",
  "schema": "public"
}
```

### `get_table_info`
Get comprehensive information including sample data.

```json
{
  "table_name": "users",
  "schema": "public"
}
```

### `list_schemas`
List all accessible schemas.

## Available Resources

- `database://schema` - Complete schema information
- `database://tables` - List of all tables with metadata
- `database://connection` - Connection status and configuration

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

1. **Use Read-Only Users**: Create a dedicated database user with SELECT-only permissions
2. **Enable Read-Only Mode**: Keep `PGMCP_SECURITY_READONLY=true` unless write access is needed
3. **Limit Schema Access**: Use `PGMCP_SECURITY_ALLOWED_SCHEMAS` to restrict access
4. **Set Row Limits**: Configure `PGMCP_SECURITY_MAX_ROWS` to prevent large result sets
5. **Use SSL**: Set `PGMCP_DB_SSLMODE=require` for encrypted connections

### Creating a Read-Only User

```sql
CREATE USER readonly_user WITH PASSWORD 'secure_password';
GRANT CONNECT ON DATABASE mydb TO readonly_user;
GRANT USAGE ON SCHEMA public TO readonly_user;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO readonly_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO readonly_user;
```

## License

MIT License - see LICENSE file for details.

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## Support

For issues and questions, please use the [GitHub Issues](https://github.com/yourusername/pg-mcp/issues).
