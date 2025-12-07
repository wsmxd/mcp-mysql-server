package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type HTTPServer struct {
	mcpServer *MCPServer
	port      string
}

func NewHTTPServer(mcpServer *MCPServer, port string) *HTTPServer {
	return &HTTPServer{
		mcpServer: mcpServer,
		port:      port,
	}
}

func (h *HTTPServer) Start() error {
	http.HandleFunc("/mcp", h.handleMCP)
	http.HandleFunc("/health", h.handleHealth)

	addr := fmt.Sprintf(":%s", h.port)
	log.Printf("Starting MCP MySQL Server on http://localhost%s", addr)
	log.Printf("MCP endpoint: http://localhost%s/mcp", addr)
	log.Printf("Health check: http://localhost%s/health", addr)

	return http.ListenAndServe(addr, nil)
}

func (h *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"server": "mysql-mcp-server",
	})
}

func (h *HTTPServer) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Set headers for SSE/streaming
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.sendError(w, -32700, "Parse error", nil)
		return
	}
	defer r.Body.Close()

	// Parse JSON-RPC request
	var req JSONRPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		h.sendError(w, -32700, "Parse error", nil)
		return
	}

	// Handle request based on method
	var result any
	var rpcErr *RPCError

	switch req.Method {
	case "initialize":
		var params InitializeParams
		if req.Params != nil {
			paramsBytes, _ := json.Marshal(req.Params)
			json.Unmarshal(paramsBytes, &params)
		}
		result = h.mcpServer.Initialize(params)

	case "tools/list":
		result = h.mcpServer.ListTools()

	case "tools/call":
		var params ToolCallParams
		if req.Params != nil {
			paramsBytes, _ := json.Marshal(req.Params)
			if err := json.Unmarshal(paramsBytes, &params); err != nil {
				rpcErr = &RPCError{
					Code:    -32602,
					Message: "Invalid params",
					Data:    err.Error(),
				}
			} else {
				result = h.mcpServer.CallTool(params)
			}
		} else {
			rpcErr = &RPCError{
				Code:    -32602,
				Message: "Invalid params",
			}
		}

	default:
		rpcErr = &RPCError{
			Code:    -32601,
			Message: fmt.Sprintf("Method not found: %s", req.Method),
		}
	}

	// Send response
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
		Error:   rpcErr,
	}

	h.sendResponse(w, resp)
}

func (h *HTTPServer) sendResponse(w http.ResponseWriter, resp JSONRPCResponse) {
	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}

	// Send as SSE event
	fmt.Fprintf(w, "data: %s\n\n", string(data))

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func (h *HTTPServer) sendError(w http.ResponseWriter, code int, message string, data any) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	h.sendResponse(w, resp)
}

// STDIO Server for traditional MCP
type STDIOServer struct {
	mcpServer *MCPServer
}

func NewSTDIOServer(mcpServer *MCPServer) *STDIOServer {
	return &STDIOServer{
		mcpServer: mcpServer,
	}
}

func (s *STDIOServer) Start() error {
	log.Println("Starting MCP MySQL Server in STDIO mode")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var req JSONRPCRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			s.sendError(-32700, "Parse error", err.Error())
			continue
		}

		s.handleRequest(req)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading stdin: %w", err)
	}

	return nil
}

func (s *STDIOServer) handleRequest(req JSONRPCRequest) {
	var result any
	var rpcErr *RPCError

	switch req.Method {
	case "initialize":
		var params InitializeParams
		if req.Params != nil {
			paramsBytes, _ := json.Marshal(req.Params)
			json.Unmarshal(paramsBytes, &params)
		}
		result = s.mcpServer.Initialize(params)

	case "tools/list":
		result = s.mcpServer.ListTools()

	case "tools/call":
		var params ToolCallParams
		if req.Params != nil {
			paramsBytes, _ := json.Marshal(req.Params)
			if err := json.Unmarshal(paramsBytes, &params); err != nil {
				rpcErr = &RPCError{
					Code:    -32602,
					Message: "Invalid params",
					Data:    err.Error(),
				}
			} else {
				result = s.mcpServer.CallTool(params)
			}
		} else {
			rpcErr = &RPCError{
				Code:    -32602,
				Message: "Invalid params",
			}
		}

	default:
		rpcErr = &RPCError{
			Code:    -32601,
			Message: fmt.Sprintf("Method not found: %s", req.Method),
		}
	}

	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
		Error:   rpcErr,
	}

	s.sendResponse(resp)
}

func (s *STDIOServer) sendResponse(resp JSONRPCResponse) {
	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}

	fmt.Println(string(data))
}

func (s *STDIOServer) sendError(code int, message string, data any) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	s.sendResponse(resp)
}
