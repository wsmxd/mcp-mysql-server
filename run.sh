#!/bin/bash
# Linux/Mac shell script to run MCP MySQL Server

# Set your MySQL DSN here
# Format: user:password@tcp(host:port)/database
export MYSQL_DSN="root:password@tcp(localhost:3306)/testdb"

# Run the server in HTTP mode on port 8080
./mcp-mysql-server -mode http -port 8080

# Alternative: Run in STDIO mode
# ./mcp-mysql-server -mode stdio
