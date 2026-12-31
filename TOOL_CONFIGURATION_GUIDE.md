# Flow MCP Server - Tool Configuration Guide

## Overview

The Flow MCP server supports three different approaches for configuring which tools are available to MCP clients:

1. **Environment Variables** - Static configuration at startup
2. **Configuration File** - Persistent JSON configuration
3. **Runtime API** - Dynamic configuration via HTTP endpoints

## 1. Environment Variable Configuration

### Basic Usage

Set the `FLOW_MCP_TOOLS` environment variable to a comma-separated list of tool names:

```bash
# Enable only specific tools
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events"

# Disable specific tools by excluding them
export FLOW_MCP_TOOLS="flow_search_users,flow_search_groups,flow_search_pipeline_groups"
```

### Configuration Options

| Variable | Description | Default |
|----------|-------------|---------|
| `FLOW_MCP_CONFIG_PATH` | Path to configuration file | `./flow-mcp-config.json` |
| `FLOW_MCP_TOOLS` | Comma-separated list of enabled tools | All tools enabled |
| `FLOW_MCP_CONFIG_PORT` | Port for configuration API | `:8081` |

### Examples

```bash
# Only allow run-related tools
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events"

# Only allow user management tools
export FLOW_MCP_TOOLS="flow_search_users,flow_search_groups,flow_search_permissions"

# Only allow read-only tools (search and get, no mutation)
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events,flow_search_users,flow_search_groups"
```

## 2. Configuration File

### File Format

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

### Configuration File Location

The server looks for configuration files in this order:

1. Path specified by `FLOW_MCP_CONFIG_PATH` environment variable
2. `./flow-mcp-config.json` (current directory)
3. `~/.flow-mcp/config.json` (user config directory)

### Example Configuration Files

#### Minimal Configuration (only search tools)

```json
{
  "tools": [
    "flow_search_runs",
    "flow_search_events",
    "flow_search_users"
  ]
}
```

#### Full Read-Only Configuration

```json
{
  "tools": [
    "flow_search_runs",
    "flow_get_run",
    "flow_search_events",
    "flow_search_audit",
    "flow_search_users",
    "flow_search_groups",
    "flow_search_pipeline_groups",
    "flow_search_permissions",
    "flow_search_locks",
    "flow_search_tokens",
    "flow_search_templates",
    "flow_get_pipeline_content",
    "flow_get_options_content",
    "flow_get_config_content",
    "flow_search_user_groups"
  ]
}
```

#### Configuration with Tool Aliases

```json
{
  "tools": [
    "flow_search_runs",
    "flow_get_run",
    "flow_search_events",
    "flow_search_users",
    "flow_search_groups",
    "flow_search_pipeline_groups"
  ],
  "aliases": {
    "find_runs": "flow_search_runs",
    "get_run": "flow_get_run",
    "list_users": "flow_search_users"
  }
}
```

## 3. Runtime API

The server exposes an HTTP API for runtime configuration management.

### API Endpoints

#### Get Current Configuration

```http
GET /config/tools
```

**Response:**
```json
{
  "tools": {
    "flow_search_runs": true,
    "flow_get_run": true,
    "flow_search_events": true,
    "flow_search_users": false,
    "flow_search_groups": false
  }
}
```

#### Enable/Disable a Tool

```http
POST /config/tools
Content-Type: application/json

{
  "tool": "flow_search_users",
  "active": true
}
```

**Response:**
```json
{
  "success": true,
  "tool": "flow_search_users",
  "active": true,
  "message": "Tool flow_search_users is now active"
}
```

#### List All Available Tools

```http
GET /config/tools/list
```

**Response:**
```json
{
  "tools": [
    "flow_search_runs",
    "flow_get_run",
    "flow_search_events",
    "flow_search_audit",
    "flow_search_users",
    "flow_search_groups",
    "flow_search_pipeline_groups",
    "flow_search_permissions",
    "flow_search_locks",
    "flow_search_templates",
    "flow_search_tokens",
    "flow_get_pipeline_content",
    "flow_get_options_content",
    "flow_get_config_content",
    "flow_search_user_groups"
  ]
}
```

#### Get Server Status

```http
GET /status
```

**Response:**
```json
{
  "database": {
    "type": "sqlserver",
    "connection": "T15P/PROTO"
  },
  "tools": {
    "flow_search_runs": true,
    "flow_get_run": true,
    "flow_search_events": true,
    "flow_search_users": true,
    "flow_search_groups": true
  }
}
```

### Using the API

#### Enable a Tool

```bash
curl -X POST http://localhost:8081/config/tools \
  -H "Content-Type: application/json" \
  -d '{"tool": "flow_search_users", "active": true}'
```

#### Disable a Tool

```bash
curl -X POST http://localhost:8081/config/tools \
  -H "Content-Type: application/json" \
  -d '{"tool": "flow_search_users", "active": false}'
```

#### Get Current Configuration

```bash
curl http://localhost:8081/config/tools
```

## Available Tools

The following tools are available when enabled:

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

## Default Behavior

- **If no configuration is provided**: All tools are enabled (default)
- **If configuration specifies tools**: Only those tools are enabled
- **If a tool is not in the enabled list**: It is disabled

## Security Considerations

1. **Configuration File Permissions**: Ensure configuration files are readable
2. **API Access**: Protect the configuration API endpoint
3. **Tool Isolation**: Each tool is independent and can be enabled/disabled separately
4. **Audit Logging**: All tool calls are logged in the audit events table

## Examples

### Example 1: Development Environment

```bash
# Enable all tools for development
export FLOW_MCP_TOOLS=""

# Or explicitly enable all
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events,flow_search_users,flow_search_groups,flow_search_pipeline_groups,flow_search_permissions,flow_search_locks,flow_search_templates,flow_search_tokens,flow_search_audit,flow_search_user_groups,flow_get_pipeline_content,flow_get_options_content,flow_get_config_content"
```

### Example 2: Production Security

```bash
# Only allow read-only tools
export FLOW_MCP_TOOLS="flow_search_runs,flow_get_run,flow_search_events,flow_search_users,flow_search_groups,flow_search_pipeline_groups,flow_search_permissions,flow_search_locks,flow_search_templates"
```

### Example 3: Customer Demo

```bash
# Only allow search tools
export FLOW_MCP_TOOLS="flow_search_runs,flow_search_events,flow_search_users,flow_search_groups,flow_search_pipeline_groups,flow_search_templates"
```

### Example 4: Restrict to User Management

```bash
# Only user management tools
export FLOW_MCP_TOOLS="flow_search_users,flow_search_groups,flow_search_user_groups"
```

## Troubleshooting

### Tool Not Appearing

1. Check if the tool is enabled in the configuration
2. Check the server logs for registration errors
3. Verify the configuration file syntax

### API Not Responding

1. Check if the configuration API is enabled
2. Verify the port is not in use
3. Check the server logs for errors

### Configuration Not Loading

1. Check the file path
2. Verify JSON syntax
3. Check file permissions

## Best Practices

1. **Use environment variables for production** - More secure than files
2. **Use configuration files for development** - Easier to edit
3. **Use API for dynamic changes** - No restart required
4. **Document tool usage** - Help users understand available tools
5. **Regularly audit tool access** - Review which tools are enabled

## See Also

- [MCP Server Implementation](../MCP_IMPLEMENTATION.md)
- [Repository Layer](../pkg/repository/)
- [Service Layer](../pkg/service/)
- [API Server](../cmd/server/)