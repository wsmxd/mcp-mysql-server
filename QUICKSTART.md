# 快速入门指南

## MCP MySQL Server - 快速上手

这是一个基于 Model Context Protocol (MCP) 的 MySQL 数据库操作服务器，支持 Streamable HTTP 和 STDIO 两种传输模式。

## 特性

✅ **完整的 MCP 协议支持** - 实现了标准的 MCP 协议  
✅ **Streamable HTTP** - 基于 SSE (Server-Sent Events) 的流式传输  
✅ **STDIO 模式** - 支持传统的标准输入输出通信  
✅ **MySQL 完整操作** - 查询、执行、表管理等功能  

## 可用工具

1. **query** - 执行 SELECT 查询并返回格式化结果
2. **execute** - 执行 INSERT、UPDATE、DELETE 等修改操作
3. **list_tables** - 列出数据库中的所有表
4. **describe_table** - 获取指定表的详细结构信息

## 使用方法

### 1. HTTP 模式（推荐）

```bash
# 启动服务器
mcp-mysql-server.exe -mode http -port 8080 -dsn "user:password@tcp(localhost:3306)/database"

# 或使用批处理脚本（修改 run.bat 中的 DSN）
run.bat
```

服务器将在以下端点可用：
- MCP 端点: `http://localhost:8080/mcp`
- 健康检查: `http://localhost:8080/health`

### 2. STDIO 模式

```bash
# 启动服务器
mcp-mysql-server.exe -mode stdio -dsn "user:password@tcp(localhost:3306)/database"
```

### 3. 使用环境变量

```bash
# 设置环境变量
set MYSQL_DSN=root:password@tcp(localhost:3306)/mydb

# 启动服务器
mcp-mysql-server.exe -mode http
```

## DSN 格式说明

```
用户名:密码@tcp(主机:端口)/数据库名?参数=值
```

示例：
```
root:mypassword@tcp(localhost:3306)/mydb
admin:secret@tcp(192.168.1.100:3306)/production?charset=utf8mb4
user:pass@tcp(mysql.example.com:3306)/testdb?parseTime=true
```

## 测试服务器

### 使用 curl 测试

```bash
# 1. 健康检查
curl http://localhost:8080/health

# 2. 列出可用工具
curl -X POST http://localhost:8080/mcp -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\"}"

# 3. 执行查询
curl -X POST http://localhost:8080/mcp -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/call\",\"params\":{\"name\":\"query\",\"arguments\":{\"sql\":\"SELECT DATABASE(), VERSION()\"}}}"
```

### 使用测试脚本

Windows:
```bash
test.bat
```

Linux/Mac:
```bash
chmod +x test.sh
./test.sh
```

## MCP 请求示例

### 初始化连接

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {
    "protocolVersion": "2024-11-05",
    "capabilities": {},
    "clientInfo": {
      "name": "my-client",
      "version": "1.0.0"
    }
  }
}
```

### 执行查询

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "query",
    "arguments": {
      "sql": "SELECT * FROM users LIMIT 10"
    }
  }
}
```

### 执行插入

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "execute",
    "arguments": {
      "sql": "INSERT INTO users (name, email) VALUES ('张三', 'zhangsan@example.com')"
    }
  }
}
```

### 列出表

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "list_tables",
    "arguments": {}
  }
}
```

### 查看表结构

```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "describe_table",
    "arguments": {
      "table": "users"
    }
  }
}
```

## 在 MCP 客户端中配置

编辑你的 MCP 客户端配置文件（如 Claude Desktop 的配置），添加：

```json
{
  "mcpServers": {
    "mysql": {
      "command": "D:\\path\\to\\mcp-mysql-server.exe",
      "args": [
        "-mode",
        "stdio",
        "-dsn",
        "root:password@tcp(localhost:3306)/mydb"
      ]
    }
  }
}
```

## 安全注意事项

⚠️ **重要**: 此服务器直接执行 SQL 查询，请采取适当的安全措施：

- 不要将服务器直接暴露到互联网
- 使用强数据库凭据
- 考虑在受限网络环境中运行
- 根据需要实施身份验证/授权
- 尽可能使用只读数据库用户
- 在生产环境中验证和清理输入

## 项目结构

```
.
├── main.go          # 应用程序入口
├── mcp_types.go     # MCP 协议类型定义
├── mcp_server.go    # MCP 服务器逻辑和工具处理
├── db.go            # MySQL 数据库操作
├── server.go        # HTTP 和 STDIO 服务器实现
├── go.mod           # Go 模块依赖
├── README.md        # 完整文档（英文）
├── QUICKSTART.md    # 本文件（中文快速入门）
├── run.bat          # Windows 启动脚本
├── run.sh           # Linux/Mac 启动脚本
├── test.bat         # Windows 测试脚本
└── test.sh          # Linux/Mac 测试脚本
```

## 故障排除

### 无法连接数据库

- 检查 MySQL 服务是否运行
- 验证 DSN 格式是否正确
- 确认用户名和密码正确
- 检查防火墙设置

### 端口已被占用

```bash
# 使用不同端口
mcp-mysql-server.exe -mode http -port 3000 -dsn "..."
```

### 权限错误

确保数据库用户有足够的权限执行所需操作。

## 更多信息

查看 [README.md](README.md) 获取完整的英文文档。

## 许可证

MIT License
