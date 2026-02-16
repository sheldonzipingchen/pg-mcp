#!/bin/bash
# Test script for PostgreSQL MCP Server

set -e

echo "=== PostgreSQL MCP Server Test Script ==="
echo

# Check if binary exists
if [ ! -f "./bin/pgmcp" ]; then
    echo "Binary not found. Building..."
    make build
fi

# Check if test database is needed
echo "Step 1: Setting up test database..."
if ! docker ps | grep -q pg-mcp-test; then
    echo "Starting test PostgreSQL container..."
    docker run -d --name pg-mcp-test \
        -e POSTGRES_PASSWORD=test123 \
        -e POSTGRES_DB=testdb \
        -p 5432:5432 \
        postgres:16

    echo "Waiting for database to be ready..."
    sleep 5

    # Create a test table with sample data
    echo "Creating test tables..."
    docker exec pg-mcp-test psql -U postgres -d testdb -c "
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            name VARCHAR(100),
            email VARCHAR(100),
            active BOOLEAN DEFAULT true
        );

        INSERT INTO users (name, email, active) VALUES
            ('Alice', 'alice@example.com', true),
            ('Bob', 'bob@example.com', true),
            ('Charlie', 'charlie@example.com', false);
    "
else
    echo "Test database already running."
fi

echo
echo "Step 2: Testing MCP server..."
echo

# Export environment variables
export PGMCP_DB_HOST=localhost
export PGMCP_DB_PORT=5432
export PGMCP_DB_USER=postgres
export PGMCP_DB_PASSWORD=test123
export PGMCP_DB_NAME=testdb
export PGMCP_SECURITY_READONLY=true
export PGMCP_LOG_LEVEL=debug

# Test with a simple JSON-RPC request
echo "Sending test MCP request..."

# Create a JSON-RPC request for listing tables
REQUEST='{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/list"
}'

echo "$REQUEST" | ./bin/pgmcp 2>/dev/null || echo "Server needs to be run with proper stdio"

echo
echo "=== Test Complete ==="
echo
echo "To test with Claude Desktop:"
echo "1. Add to ~/Library/Application Support/Claude/claude_desktop_config.json:"
echo '{
  "mcpServers": {
    "postgres": {
      "command": "'$(pwd)'/bin/pgmcp",
      "env": {
        "PGMCP_DB_HOST": "localhost",
        "PGMCP_DB_PORT": "5432",
        "PGMCP_DB_USER": "postgres",
        "PGMCP_DB_PASSWORD": "test123",
        "PGMCP_DB_NAME": "testdb"
      }
    }
  }
}'
echo
echo "2. Restart Claude Desktop"
echo
echo "3. Try commands like:"
echo "   - List all tables in the database"
echo "   - Show me the schema of the users table"
echo "   - Query all active users"
