# Flow MCP Server

A transactional, multi-tenant MCP server for Flow orchestration with granular ACLs and real-time SSE streaming.

## Features

- **MCP Server**: Exposes 15 tools for searching and analyzing pipeline data via MCP protocol
- **Database Direct Access**: Search and query pipeline runs, events, users, groups, and more
- **Transactional Integrity**: All database writes are atomic with proper transaction boundaries
- **Asynchronous Pattern**: Submit runs and poll for status - no blocking HTTP requests
- **Extensible Architecture**: Factory pattern allows switching between MSSQL, PostgreSQL, or in-memory mock
- **Comprehensive Audit Trail**: Every API call and execution event is logged for compliance
- **Tool Configuration**: Three approaches for controlling tool access (environment variables, config files, runtime API)

## Architecture

```
flow-mcp/
├── cmd/
│   └── mcp-server/
│       └── main.go              # MCP server with tool configuration
├── pkg/
│   ├── repository/
│   │   ├── types.go             # Domain models & data contracts
│   │   ├── errors.go            # Error types & classification
│   │   ├── sqlserver_repository.go # SQL Server implementation
│   │   └── mock.go              # Mock repository for testing
│   ├── service/
│   │   └── flow_service.go      # Business logic orchestration
│   └── config/
│       └── tool_config.go       # Tool configuration management
```

## Configuration

The server is configured via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `FLOW_DB_TYPE` | Database driver to use (`sqlserver`) | Required |
| `FLOW_DB_CONN_STRING` | Database connection string | Required |
| `FLOW_DB_SCHEMA` | Database schema to use | `dbo` |
| `FLOW_MCP_CONFIG_PATH` | Path to tool configuration file | `./flow-mcp-config.json` |
| `FLOW_MCP_CONFIG_PORT` | Configuration API port | `:8081` |

### Tool Configuration

The MCP server supports three approaches for configuring which tools are available:

#### 1. Environment Variables

```bash
# Enable only specific tools
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events"

# Only allow read-only tools (search and get, no mutation)
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events,flow_search_users,flow_search_groups"
```

#### 2. Configuration File

Create a JSON configuration file (default: `flow-mcp-config.json`):

```json
{
  "tools": [
    "flow_search_runs",
    "flow_get_run",
    "flow_search_events",
    "flow_search_users",
    "flow_search_groups"
  ]
}
```

#### 3. Runtime API

The server exposes an HTTP API for runtime configuration management:

```bash
# Get current configuration
curl http://localhost:8081/config/tools

# Enable a tool
curl -X POST http://localhost:8081/config/tools \
  -H "Content-Type: application/json" \
  -d '{"tool": "flow_search_users", "active": true}'

# Disable a tool
curl -X POST http://localhost:8081/config/tools \
  -H "Content-Type: application/json" \
  -d '{"tool": "flow_search_users", "active": false}'
```

See [TOOL_CONFIGURATION_GUIDE.md](TOOL_CONFIGURATION_GUIDE.md) for detailed documentation.

## Available Tools

The MCP server exposes 15 tools for searching and analyzing pipeline data:

### Run Management
- `flow_search_runs` - Search pipeline runs with filters
- `flow_get_run` - Get detailed run information

### Event & Audit
- `flow_search_events` - Search execution events
- `flow_search_audit` - Search audit events

### User & Group Management
- `flow_search_users` - Search users
- `flow_search_groups` - Search groups
- `flow_search_user_groups` - Search user groups

### Pipeline & Content
- `flow_search_pipeline_groups` - Search pipeline groups
- `flow_get_pipeline_content` - Get pipeline content
- `flow_get_options_content` - Get options content
- `flow_get_config_content` - Get config content

### Security & Access
- `flow_search_permissions` - Search ACL rules
- `flow_search_locks` - Search pipeline locks
- `flow_search_tokens` - Search token state
- `flow_search_templates` - Search templates

## Database Schema

The server expects the following tables (created via migration scripts):

- `dbo.flow_api_users` - API user credentials and permissions
- `dbo.flow_api_groups` - API user group memberships
- `dbo.flow_api_user_groups` - User-group mappings
- `dbo.flow_pipeline_groups` - Logical pipeline groupings
- `dbo.flow_pipeline_group_members` - Pipeline-to-group mappings
- `dbo.flow_pipeline_acl` - Granular ACL rules
- `dbo.flow_api_events` - Audit log for all API calls
- `dbo.pipeline_runs` - High-level run summaries
- `dbo.pipeline_events` - Step-by-step execution events
- `dbo.flow_locks` - Distributed lease locks
- `dbo.flow_template_content` - Reusable templates
- `dbo.flow_api_token_state` - JWT revocation state

See `SCHEMA.md` for complete DDL scripts.

## Building

```bash
# Install dependencies
go mod tidy

# Build MCP server
go build -o flow-mcp-server ./cmd/mcp-server

# Run MCP server
./flow-mcp-server
```

## Usage with VS Code

### Quick Start

1. **Open the project in VS Code:**
   ```bash
   code C:\Users\U00001\source\repos\etl-madness\flow-mcp
   ```

2. **Set up your environment:**
   - Create a `.env` file in the project root:
   ```bash
   FLOW_DB_TYPE=sqlserver
   FLOW_DB_CONN_STRING=sqlserver://T15P/PROTO?integrated security=SSPI&encrypt=true&TrustServerCertificate=true&Application Name=flow-mcp
   FLOW_MCP_CONFIG_PORT=:8081
   ```

3. **Load environment and run:**
   ```bash
   . .env
   go run ./cmd/mcp-server
   ```

### VS Code Tasks

Create `.vscode/tasks.json`:

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "Run MCP Server",
      "type": "shell",
      "command": "go run ./cmd/mcp-server",
      "group": {
        "kind": "build",
        "isDefault": true
      },
      "presentation": {
        "reveal": "always",
        "panel": "new"
      },
      "problemMatcher": []
    },
    {
      "label": "Run Tests",
      "type": "shell",
      "command": "go test ./...",
      "group": "test",
      "presentation": {
        "reveal": "always",
        "panel": "shared"
      },
      "problemMatcher": []
    },
    {
      "label": "Build Binary",
      "type": "shell",
      "command": "go build -o flow-mcp-server.exe ./cmd/mcp-server",
      "group": "build",
      "problemMatcher": []
    },
    {
      "label": "Install Dependencies",
      "type": "shell",
      "command": "go mod tidy",
      "group": "build",
      "problemMatcher": []
    },
    {
      "label": "Clean Build",
      "type": "shell",
      "command": "go clean -cache",
      "group": "build",
      "problemMatcher": []
    }
  ]
}
```

### VS Code Launch Configuration

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Run MCP Server",
      "type": "go",
      "request": "launch",
      "mode": "auto",
      "program": "${workspaceFolder}/cmd/mcp-server",
      "envFile": "${workspaceFolder}/.env",
      "cwd": "${workspaceFolder}"
    },
    {
      "name": "Run Tests",
      "type": "go",
      "request": "launch",
      "mode": "test",
      "program": "${workspaceFolder}",
      "envFile": "${workspaceFolder}/.env"
    },
    {
      "name": "Debug MCP Server",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/mcp-server",
      "envFile": "${workspaceFolder}/.env",
      "cwd": "${workspaceFolder}"
    }
  ]
}
```

### VS Code Extensions (Recommended)

Install these extensions for better Go development:

- **Go** (rovoct.getting-started-with-go) - Official Go extension
- **Go Test Explorer** (qetza.hello-go) - Run tests from the sidebar
- **Go Doc** (mgmcca@github.com/mgmcca/go-doc) - Inline documentation

### Running with VS Code Tasks

1. **Open Command Palette**: `Ctrl+Shift+P` (Windows/Linux) or `Ctrl+Shift+P` (Mac)
2. **Type "Tasks: Run Task"**
3. **Select one of the tasks:**
   - "Run MCP Server" - Start the server
   - "Run Tests" - Run all tests
   - "Build Binary" - Build the executable
   - "Install Dependencies" - Run `go mod tidy`
   - "Clean Build" - Clean the build cache

### Debugging with VS Code

1. **Set breakpoints**: Click in the gutter next to line numbers
2. **Start debugging**: Press `F5` or go to **Run → Start Debugging**
3. **Select "Run MCP Server"** from the dropdown
4. **The server will start** with the debugger attached
5. **Use the debug console** to inspect variables and step through code

### VS Code Settings

Create `.vscode/settings.json` for consistent formatting:

```json
{
  "go.formatTool": "gofmt",
  "go.lintTool": "golint",
  "go.testTimeout": "30s",
  "go.coverageOptions": "showCoveredLines",
  "files.eol": "\n",
  "editor.formatOnSave": true,
  "[go]": {
    "editor.defaultFormatter": "golang.go"
  }
}
```

### Troubleshooting VS Code

**Server won't start:**
- Check that the `.env` file exists and has correct values
- Verify the database connection string is correct
- Check the VS Code output panel for error messages

**Debugger not working:**
- Ensure you have the Go extension installed
- Check that the program path is correct
- Verify the working directory is set correctly

**Tests not running:**
- Install the Go Test Explorer extension
- Check that tests are in `*_test.go` files
- Verify test syntax is correct

## Usage with Claude Code

### MCP Server Configuration

Add to your Claude Code settings (`.claude/settings.json` or global settings):

```json
{
  "mcpServers": {
    "flow-mcp": {
      "command": "go",
      "args": ["run", "/absolute/path/to/flow-mcp", "./cmd/mcp-server"],
      "env": {
        "FLOW_DB_TYPE": "sqlserver",
        "FLOW_DB_CONN_STRING": "sqlserver://T15P/PROTO?integrated security=SSPI&encrypt=true&TrustServerCertificate=true",
        "FLOW_DB_SCHEMA": "etl"
      }
    }
  }
}
```

### Using the MCP Server

Once configured, Claude Code can interact with your Flow pipeline server through MCP tools:

```bash
# Search for pipeline runs
curl -X POST http://localhost:8081/config/tools \
  -H "Content-Type: application/json" \
  -d '{"tool": "flow_search_runs", "active": true}'

# Get execution trace
curl http://localhost:8081/config/tools
```

### Claude Code Integration Patterns

1. **Pipeline Development**: Use Claude Code to generate and test pipeline XML
2. **Debugging**: Query execution traces to diagnose failures
3. **Performance Analysis**: Retrieve timing data from run summaries
4. **Schema Management**: Use Claude Code to generate migration scripts

## Testing the API

### Using curl

```bash
# Start a run
RUN_ID=$(curl -s -X POST http://localhost:8081/api/v1/execute \
  -H "Content-Type: application/json" \
  -d '{"pipeline_name":"test"}' | jq -r '.run_id')

# Wait for completion
sleep 5

# Get trace
curl http://localhost:8081/api/v1/trace/$RUN_ID | jq
```

### Using Python

```python
import requests
import json

# Start a run
response = requests.post(
    "http://localhost:8081/api/v1/execute",
    json={"pipeline_name": "daily_sync"}
)
run_id = response.json()["run_id"]

# Get trace
trace = requests.get(f"http://localhost:8081/api/v1/trace/{run_id}")
print(json.dumps(trace.json(), indent=2))
```

## Docker

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /flow-mcp-server ./cmd/mcp-server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /flow-mcp-server .
CMD ["./flow-mcp-server"]
```

## Security Notes

- **Passwords**: Never store plaintext passwords. Use bcrypt hashing.
- **Encryption**: Sensitive data in XML can be encrypted using AES-256-GCM.
- **Access Control**: All operations require proper ACL permissions.
- **Tool Configuration**: Use tool configuration to restrict available tools in production.

## Error Handling

The service implements exponential backoff retry logic for transient errors:

- **Transient Errors**: Network timeouts, connection pool exhaustion (retry up to 3 times)
- **Fatal Errors**: Authentication failures, permission denied (immediate failure)

## License

[Your chosen license]