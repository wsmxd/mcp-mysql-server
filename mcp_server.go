package main

import "fmt"

type MCPServer struct {
	db    *MySQLDatabase
	tools []Tool
}

func NewMCPServer(db *MySQLDatabase) *MCPServer {
	server := &MCPServer{
		db: db,
	}
	server.initTools()
	return server
}

func (s *MCPServer) initTools() {
	s.tools = []Tool{
		{
			Name:        "query",
			Description: "Execute a SELECT query and return results",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"sql": {
						Type:        "string",
						Description: "The SQL SELECT query to execute",
					},
				},
				Required: []string{"sql"},
			},
		},
		{
			Name:        "execute",
			Description: "Execute an INSERT, UPDATE, or DELETE query",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"sql": {
						Type:        "string",
						Description: "The SQL query to execute (INSERT, UPDATE, DELETE, etc.)",
					},
				},
				Required: []string{"sql"},
			},
		},
		{
			Name:        "list_tables",
			Description: "List all tables in the database",
			InputSchema: InputSchema{
				Type:       "object",
				Properties: map[string]Property{},
				Required:   []string{},
			},
		},
		{
			Name:        "describe_table",
			Description: "Get the schema/structure of a specific table",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"table": {
						Type:        "string",
						Description: "The name of the table to describe",
					},
				},
				Required: []string{"table"},
			},
		},
	}
}

func (s *MCPServer) ListTools() ListToolsResult {
	return ListToolsResult{
		Tools: s.tools,
	}
}

func (s *MCPServer) CallTool(params ToolCallParams) ToolCallResult {
	var result string
	var err error

	switch params.Name {
	case "query":
		sql, ok := params.Arguments["sql"].(string)
		if !ok {
			return s.errorResult("sql parameter must be a string")
		}
		result, err = s.db.Query(sql)

	case "execute":
		sql, ok := params.Arguments["sql"].(string)
		if !ok {
			return s.errorResult("sql parameter must be a string")
		}
		result, err = s.db.Execute(sql)

	case "list_tables":
		result, err = s.db.ListTables()

	case "describe_table":
		table, ok := params.Arguments["table"].(string)
		if !ok {
			return s.errorResult("table parameter must be a string")
		}
		result, err = s.db.DescribeTable(table)

	default:
		return s.errorResult(fmt.Sprintf("unknown tool: %s", params.Name))
	}

	if err != nil {
		return s.errorResult(err.Error())
	}

	return ToolCallResult{
		Content: []ContentItem{
			{
				Type: "text",
				Text: result,
			},
		},
		IsError: false,
	}
}

func (s *MCPServer) errorResult(message string) ToolCallResult {
	return ToolCallResult{
		Content: []ContentItem{
			{
				Type: "text",
				Text: fmt.Sprintf("Error: %s", message),
			},
		},
		IsError: true,
	}
}

func (s *MCPServer) Initialize(params InitializeParams) InitializeResult {
	return InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities: ServerCapabilities{
			Tools: map[string]any{
				"query":          s.tools[0], // 传递工具1
				"execute":        s.tools[1], // 传递工具2
				"list_tables":    s.tools[2], // 传递工具3
				"describe_table": s.tools[3], // 传递工具4
			},
		},
		ServerInfo: ServerInfo{
			Name:    "mysql-mcp-server",
			Version: "1.0.0",
		},
	}
}
