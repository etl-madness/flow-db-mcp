package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/your-org/flow-mcp/pkg/config"
	"github.com/your-org/flow-mcp/pkg/repository"
	"github.com/your-org/flow-mcp/pkg/service"
)

func main() {
	// --- 1. Load Environment Variables ---
	dbType := os.Getenv("FLOW_DB_TYPE")
	connString := os.Getenv("FLOW_DB_CONN_STRING")
	dbSchema := os.Getenv("FLOW_DB_SCHEMA")

	if dbType == "" {
		log.Fatal("FATAL: FLOW_DB_TYPE environment variable is not set.")
	}
	if connString == "" {
		log.Fatal("FATAL: FLOW_DB_CONN_STRING environment variable is not set.")
	}
	if dbSchema == "" {
		dbSchema = "dbo" // default schema
	}

	// --- 2. Repository Factory ---
	repo, err := initializeRepository(dbType, connString, dbSchema)
	if err != nil {
		log.Fatalf("FATAL: Failed to initialize DB repository: %v", err)
	}

	// Graceful shutdown implementation
	defer func() {
		if closer, ok := repo.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				log.Printf("Warning: failed to close DB connection: %v", err)
			}
		}
	}()

	// --- 3. Service Layer Initialization ---
	flowService := service.NewFlowService(repo)

	// --- 4. Tool Configuration ---
	configPath := os.Getenv("FLOW_MCP_CONFIG_PATH")
	if configPath == "" {
		configPath = "./flow-mcp-config.json"
	}

	toolConfig, err := config.InitToolConfig(configPath, "FLOW_MCP")
	if err != nil {
		log.Fatalf("FATAL: Failed to initialize tool configuration: %v", err)
	}

	// --- 5. MCP Server Setup ---
	mcpServer := server.NewMCPServer("flow-mcp", "1.0.0")

	// Register tools
	registerTools(mcpServer, flowService, toolConfig)

	// --- 6. Runtime Configuration API ---
	router := http.NewServeMux()

	// Status endpoint
	router.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		status := map[string]any{
			"database": map[string]any{
				"type": dbType,
			},
			"tools": toolConfig.GetToolStatus(),
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(status)
	})

	// Configuration endpoint for runtime tool management
	router.HandleFunc("/config/tools", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if r.Method == http.MethodGet {
			// Get current configuration
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{
				"tools": toolConfig.GetToolStatus(),
			})
			return
		}

		// Update configuration
		var req struct {
			Tool   string `json:"tool"`
			Active bool   `json:"active"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.Tool == "" {
			http.Error(w, "Tool name is required", http.StatusBadRequest)
			return
		}

		toolConfig.SetToolEnabled(req.Tool, req.Active)
		log.Printf("Tool %s set to %v", req.Tool, req.Active)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"success":   true,
			"tool":      req.Tool,
			"active":    req.Active,
			"message":   fmt.Sprintf("Tool %s is now %v", req.Tool, req.Active),
		})
	})

	// List available tools
	router.HandleFunc("/config/tools/list", func(w http.ResponseWriter, r *http.Request) {
		tools := []string{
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
			"flow_search_user_groups",
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"tools": tools,
		})
	})

	go func() {
		port := os.Getenv("FLOW_MCP_CONFIG_PORT")
		if port == "" {
			port = ":8081"
		}
		log.Printf("Configuration API listening on %s", port)
		if err := http.ListenAndServe(port, router); err != nil {
			log.Fatalf("Configuration API failed: %v", err)
		}
	}()

	// Start MCP server
	log.Printf("Starting MCP server...")
	mcpServer.Close()
}

// initializeRepository implements the factory pattern based on environment configuration.
func initializeRepository(dbType, connString, dbSchema string) (repository.Repository, error) {
	switch dbType {
	case "sqlserver":
		return repository.NewSQLServerRepo(connString, dbSchema)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}

// registerTools registers all MCP tools with the server
func registerTools(s *server.MCPServer, flowService service.FlowService, toolConfig *config.ToolConfig) {
	// Get tool configuration
	toolStatus := toolConfig.GetToolStatus()

	// Helper function to check if a tool is enabled
	isToolEnabled := func(name string) bool {
		// If map is empty, all tools are enabled (default behavior)
		if len(toolStatus) == 0 {
			return true
		}
		return toolStatus[name]
	}

	// Search runs tool
	if isToolEnabled("flow_search_runs") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_runs",
			Description: "Search pipeline runs with filters. Returns run history matching the specified criteria.",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.RunFilter{
				Status:   req.GetString("status", ""),
				UserName: req.GetString("user_name", ""),
				DBServer: req.GetString("db_server", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			runs, err := flowService.SearchRuns(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching runs: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(runs)},
				},
			}, nil
		})
	}

	// Get run by ID tool
	if isToolEnabled("flow_get_run") {
		s.AddTool(mcp.Tool{
			Name:        "flow_get_run",
			Description: "Get detailed information by run ID",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			runID := req.GetString("run_id", "")
			if runID == "" {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: "Error: missing required parameter run_id"},
					},
					IsError: true,
				}, nil
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			run, err := flowService.GetRun(ctx, runID)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error retrieving run: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(run)},
				},
			}, nil
		})
	}

	// Search events tool
	if isToolEnabled("flow_search_events") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_events",
			Description: "Search pipeline events by run, node, status, or type",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.EventFilter{
				RunID:     req.GetString("run_id", ""),
				NodeID:    req.GetString("node_id", ""),
				NodeKind:  req.GetString("node_kind", ""),
				Status:    req.GetString("status", ""),
				EventType: req.GetString("event_type", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			events, err := flowService.SearchEvents(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching events: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(events)},
				},
			}, nil
		})
	}

	// Search audit events tool
	if isToolEnabled("flow_search_audit") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_audit",
			Description: "Search API audit events (who did what when)",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.AuditFilter{
				UserName:  req.GetString("user_name", ""),
				EventType: req.GetString("event_type", ""),
				Resource:  req.GetString("resource", ""),
				Since:     req.GetString("since", ""),
				Until:     req.GetString("until", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			events, err := flowService.SearchAuditEvents(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching audit events: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(events)},
				},
			}, nil
		})
	}

	// Search users tool
	if isToolEnabled("flow_search_users") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_users",
			Description: "Search API users",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.UserFilter{
				Permission: req.GetString("permission", ""),
				GroupName:  req.GetString("group_name", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			users, err := flowService.SearchUsers(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching users: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(users)},
				},
			}, nil
		})
	}

	// Search groups tool
	if isToolEnabled("flow_search_groups") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_groups",
			Description: "Search API groups",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.GroupFilter{
				NamePrefix: req.GetString("name_prefix", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			groups, err := flowService.SearchGroups(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching groups: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(groups)},
				},
			}, nil
		})
	}

	// Search pipeline groups tool
	if isToolEnabled("flow_search_pipeline_groups") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_pipeline_groups",
			Description: "Search pipeline groups",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.PipelineGroupFilter{
				NamePrefix: req.GetString("name_prefix", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			groups, err := flowService.SearchPipelineGroups(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching pipeline groups: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(groups)},
				},
			}, nil
		})
	}

	// Search ACL rules tool
	if isToolEnabled("flow_search_permissions") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_permissions",
			Description: "Search ACL rules",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.ACLFilter{
				PrincipalType: req.GetString("principal_type", ""),
				PrincipalName: req.GetString("principal_name", ""),
				ResourceType:  req.GetString("resource_type", ""),
				ResourceName:  req.GetString("resource_name", ""),
				Action:        req.GetString("action", ""),
				Effect:        req.GetString("effect", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			rules, err := flowService.SearchACLs(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching ACLs: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(rules)},
				},
			}, nil
		})
	}

	// Search locks tool
	if isToolEnabled("flow_search_locks") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_locks",
			Description: "Search pipeline locks",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.LockFilter{
				ResourceID: req.GetString("resource_id", ""),
				OwnerID:    req.GetString("owner_id", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			locks, err := flowService.SearchLocks(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching locks: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(locks)},
				},
			}, nil
		})
	}

	// Search templates tool
	if isToolEnabled("flow_search_templates") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_templates",
			Description: "Search templates",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.TemplateFilter{
				NamePrefix: req.GetString("name_prefix", ""),
				CreatedBy:  req.GetString("created_by", ""),
			}

			if activeStr := req.GetString("active", ""); activeStr != "" {
				active := activeStr == "true" || activeStr == "1"
				filter.Active = &active
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			templates, err := flowService.SearchTemplates(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching templates: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(templates)},
				},
			}, nil
		})
	}

	// Search token state tool
	if isToolEnabled("flow_search_tokens") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_tokens",
			Description: "Search token state",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.TokenFilter{
				ExpiresAfter: req.GetString("expires_after", ""),
			}

			if validStr := req.GetString("valid", ""); validStr != "" {
				valid := validStr == "true" || validStr == "1"
				filter.Valid = &valid
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			states, err := flowService.SearchTokenState(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching token state: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(states)},
				},
			}, nil
		})
	}

	// Search pipeline content tool
	if isToolEnabled("flow_get_pipeline_content") {
		s.AddTool(mcp.Tool{
			Name:        "flow_get_pipeline_content",
			Description: "Search pipeline content info with filters",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.PipelineContentFilter{
				NamePrefix: req.GetString("name_prefix", ""),
			}

			if activeStr := req.GetString("active", ""); activeStr != "" {
				active := activeStr == "true" || activeStr == "1"
				filter.Active = &active
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			contents, err := flowService.SearchPipelineContent(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching pipeline content: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(contents)},
				},
			}, nil
		})
	}

	// Search options content tool
	if isToolEnabled("flow_get_options_content") {
		s.AddTool(mcp.Tool{
			Name:        "flow_get_options_content",
			Description: "Search options content info with filters",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.OptionsContentFilter{
				NamePrefix: req.GetString("name_prefix", ""),
			}

			if activeStr := req.GetString("active", ""); activeStr != "" {
				active := activeStr == "true" || activeStr == "1"
				filter.Active = &active
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			contents, err := flowService.SearchOptionsContent(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching options content: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(contents)},
				},
			}, nil
		})
	}

	// Search config content tool
	if isToolEnabled("flow_get_config_content") {
		s.AddTool(mcp.Tool{
			Name:        "flow_get_config_content",
			Description: "Search config content info with filters",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.ConfigContentFilter{
				NamePrefix: req.GetString("name_prefix", ""),
			}

			if activeStr := req.GetString("active", ""); activeStr != "" {
				active := activeStr == "true" || activeStr == "1"
				filter.Active = &active
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			contents, err := flowService.SearchConfigContent(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching config content: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(contents)},
				},
			}, nil
		})
	}

	// Search user groups tool
	if isToolEnabled("flow_search_user_groups") {
		s.AddTool(mcp.Tool{
			Name:        "flow_search_user_groups",
			Description: "Search user groups",
		}, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			filter := repository.UserGroupFilter{
				GroupName: req.GetString("group_name", ""),
				UserName:  req.GetString("user_name", ""),
			}

			if limit := req.GetInt("limit", 100); limit > 0 {
				filter.Limit = limit
			} else {
				filter.Limit = 100 // default limit
			}

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			groups, err := flowService.SearchUserGroups(ctx, filter)
			if err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						mcp.TextContent{Type: "text", Text: fmt.Sprintf("Error searching user groups: %v", err)},
					},
					IsError: true,
				}, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					mcp.TextContent{Type: "text", Text: toJSON(groups)},
				},
			}, nil
		})
	}
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}