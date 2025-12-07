@echo off
REM Windows batch script to run MCP MySQL Server

REM Set your MySQL DSN here
REM Format: user:password@tcp(host:port)/database
set MYSQL_DSN=root:password@tcp(localhost:3306)/testdb

REM Run the server in HTTP mode on port 8080
mcp-mysql-server.exe -mode http -port 8080 -dsn "%MYSQL_DSN%"

REM Alternative: Run in STDIO mode
REM mcp-mysql-server.exe -mode stdio -dsn "%MYSQL_DSN%"
