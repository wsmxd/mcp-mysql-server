@echo off
REM Test script for Windows (HTTP mode)

set BASE_URL=http://localhost:8080

echo === Testing MCP MySQL Server ===
echo.

REM Test 1: Health Check
echo 1. Health Check
curl -s "%BASE_URL%/health"
echo.
echo.

REM Test 2: Initialize
echo 2. Initialize Connection
curl -s -X POST "%BASE_URL%/mcp" -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2024-11-05\",\"capabilities\":{},\"clientInfo\":{\"name\":\"test-client\",\"version\":\"1.0.0\"}}}"
echo.
echo.

REM Test 3: List Tools
echo 3. List Available Tools
curl -s -X POST "%BASE_URL%/mcp" -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}"
echo.
echo.

REM Test 4: List Tables
echo 4. List Tables
curl -s -X POST "%BASE_URL%/mcp" -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{\"name\":\"list_tables\",\"arguments\":{}}}"
echo.
echo.

REM Test 5: Query Example
echo 5. Execute Query
curl -s -X POST "%BASE_URL%/mcp" -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":4,\"method\":\"tools/call\",\"params\":{\"name\":\"query\",\"arguments\":{\"sql\":\"SELECT DATABASE(), VERSION()\"}}}"
echo.

pause
