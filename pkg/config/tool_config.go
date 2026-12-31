package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ToolConfig manages tool registration configuration
type ToolConfig struct {
	mu           sync.RWMutex
	enabledMap   map[string]bool
	configPath   string
	envPrefix    string
}

// Global configuration instance
var globalToolConfig *ToolConfig

// InitToolConfig initializes the global tool configuration
func InitToolConfig(configPath, envPrefix string) (*ToolConfig, error) {
	tc := &ToolConfig{
		enabledMap: make(map[string]bool),
		configPath: configPath,
		envPrefix:  envPrefix,
	}

	// Load configuration from file if it exists
	if configPath != "" {
		if err := tc.loadFile(); err != nil {
			return nil, fmt.Errorf("failed to load config: %w", err)
		}
	}

	// Load from environment
	tc.loadFromEnv()

	globalToolConfig = tc
	return tc, nil
}

// loadFile loads configuration from JSON file
func (tc *ToolConfig) loadFile() error {
	data, err := os.ReadFile(tc.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File doesn't exist, use defaults
		}
		return err
	}

	var config struct {
		Tools []string `json:"tools"`
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}

	tc.mu.Lock()
	defer tc.mu.Unlock()

	// If tools list is empty, enable all (default behavior)
	if len(config.Tools) == 0 {
		tc.enabledMap = make(map[string]bool)
		return nil
	}

	// Build enabled map from config
	for _, name := range config.Tools {
		tc.enabledMap[name] = true
	}

	return nil
}

// loadFromEnv loads configuration from environment variables
func (tc *ToolConfig) loadFromEnv() {
	// Look for FLOW_MCP_TOOLS or specific tool enable variables
	toolsEnv := os.Getenv(tc.envPrefix + "_MCP_TOOLS")
	if toolsEnv == "" {
		return
	}

	// Split by comma and enable tools
	tools := strings.Split(toolsEnv, ",")
	tc.mu.Lock()
	defer tc.mu.Unlock()
	for _, tool := range tools {
		tool = strings.TrimSpace(tool)
		if tool != "" {
			tc.enabledMap[tool] = true
		}
	}
}

// IsToolEnabled checks if a tool is enabled based on configuration
func (tc *ToolConfig) IsToolEnabled(name string) bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	// If map is empty, all tools are enabled (default behavior)
	if len(tc.enabledMap) == 0 {
		return true
	}

	return tc.enabledMap[name]
}

// SetToolEnabled enables or disables a tool (for runtime configuration)
func (tc *ToolConfig) SetToolEnabled(name string, enabled bool) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	if len(tc.enabledMap) == 0 {
		tc.enabledMap = make(map[string]bool)
	}

	tc.enabledMap[name] = enabled
}

// GetAllTools returns all tool names that are configured
func (tc *ToolConfig) GetAllTools() []string {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	tools := make([]string, 0, len(tc.enabledMap))
	for name := range tc.enabledMap {
		tools = append(tools, name)
	}
	return tools
}

// SaveToFile saves the current configuration to file
func (tc *ToolConfig) SaveToFile() error {
	tc.mu.RLock()
	tools := make([]string, 0, len(tc.enabledMap))
	for name, enabled := range tc.enabledMap {
		if enabled {
			tools = append(tools, name)
		}
	}
	tc.mu.RUnlock()

	config := struct {
		Tools []string `json:"tools"`
	}{
		Tools: tools,
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(tc.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(tc.configPath, data, 0644)
}

// GetToolStatus returns the current configuration status
func (tc *ToolConfig) GetToolStatus() map[string]bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()

	status := make(map[string]bool)
	for name, enabled := range tc.enabledMap {
		status[name] = enabled
	}
	return status
}