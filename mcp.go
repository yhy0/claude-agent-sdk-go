package claude

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

// MCPServerConfig is the interface for MCP server configurations.
type MCPServerConfig interface {
	mcpServerType() string
}

// MCPStdioServerConfig represents a stdio-based MCP server.
type MCPStdioServerConfig struct {
	Command string
	Args    []string
	Env     map[string]string
}

func (c MCPStdioServerConfig) mcpServerType() string { return "stdio" }

// ToMap converts the config to a map for JSON serialization.
func (c MCPStdioServerConfig) ToMap() map[string]any {
	result := map[string]any{
		"type":    "stdio",
		"command": c.Command,
	}
	if len(c.Args) > 0 {
		result["args"] = c.Args
	}
	if len(c.Env) > 0 {
		result["env"] = c.Env
	}
	return result
}

// MCPSSEServerConfig represents an SSE-based MCP server.
type MCPSSEServerConfig struct {
	URL     string
	Headers map[string]string
}

func (c MCPSSEServerConfig) mcpServerType() string { return "sse" }

// ToMap converts the config to a map for JSON serialization.
func (c MCPSSEServerConfig) ToMap() map[string]any {
	result := map[string]any{
		"type": "sse",
		"url":  c.URL,
	}
	if len(c.Headers) > 0 {
		result["headers"] = c.Headers
	}
	return result
}

// MCPHTTPServerConfig represents an HTTP-based MCP server.
type MCPHTTPServerConfig struct {
	URL     string
	Headers map[string]string
}

func (c MCPHTTPServerConfig) mcpServerType() string { return "http" }

// ToMap converts the config to a map for JSON serialization.
func (c MCPHTTPServerConfig) ToMap() map[string]any {
	result := map[string]any{
		"type": "http",
		"url":  c.URL,
	}
	if len(c.Headers) > 0 {
		result["headers"] = c.Headers
	}
	return result
}

// MCPSDKServerConfig represents an in-process SDK MCP server.
type MCPSDKServerConfig struct {
	Name     string
	Instance *MCPServer
}

func (c MCPSDKServerConfig) mcpServerType() string { return "sdk" }

// ToMap converts the config to a map for JSON serialization (without instance).
func (c MCPSDKServerConfig) ToMap() map[string]any {
	return map[string]any{
		"type": "sdk",
		"name": c.Name,
	}
}

// ToolContent represents content in a tool result.
type ToolContent struct {
	Type     string // "text" or "image"
	Text     string
	Data     string // base64 for image
	MimeType string
}

// ToolResult represents the result of a tool execution.
type ToolResult struct {
	Content []ToolContent
	IsError bool
}

// TextResult creates a text tool result.
func TextResult(text string) *ToolResult {
	return &ToolResult{
		Content: []ToolContent{{Type: "text", Text: text}},
	}
}

// ErrorResult creates an error tool result.
func ErrorResult(text string) *ToolResult {
	return &ToolResult{
		Content: []ToolContent{{Type: "text", Text: text}},
		IsError: true,
	}
}

// ImageResult creates an image tool result.
func ImageResult(data, mimeType string) *ToolResult {
	return &ToolResult{
		Content: []ToolContent{{Type: "image", Data: data, MimeType: mimeType}},
	}
}

// Tool represents an MCP tool definition.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     func(args map[string]any) (*ToolResult, error)
}

// NewTool creates a new tool with a map-based handler.
func NewTool(name, description string, schema map[string]any, handler func(map[string]any) (*ToolResult, error)) *Tool {
	return &Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
		Handler:     handler,
	}
}

// NewTypedTool creates a new tool with a typed handler using generics.
func NewTypedTool[T any](name, description string, handler func(T) (*ToolResult, error)) *Tool {
	schema := generateSchema[T]()
	return &Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
		Handler: func(args map[string]any) (*ToolResult, error) {
			var input T
			if err := mapToStruct(args, &input); err != nil {
				return nil, fmt.Errorf("failed to parse tool input: %w", err)
			}
			return handler(input)
		},
	}
}

// MCPServer represents an in-process MCP server.
type MCPServer struct {
	name    string
	version string
	tools   map[string]*Tool
	mu      sync.RWMutex
}

// MCPServerOption is a functional option for MCPServer.
type MCPServerOption func(*MCPServer)

// NewMCPServer creates a new MCP server.
func NewMCPServer(name string, opts ...MCPServerOption) *MCPServer {
	s := &MCPServer{
		name:    name,
		version: "1.0.0",
		tools:   make(map[string]*Tool),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// WithVersion sets the server version.
func WithVersion(version string) MCPServerOption {
	return func(s *MCPServer) {
		s.version = version
	}
}

// WithMCPTools adds tools to the server.
func WithMCPTools(tools ...*Tool) MCPServerOption {
	return func(s *MCPServer) {
		for _, t := range tools {
			s.tools[t.Name] = t
		}
	}
}

// ToConfig converts the server to a configuration.
func (s *MCPServer) ToConfig() MCPSDKServerConfig {
	return MCPSDKServerConfig{
		Name:     s.name,
		Instance: s,
	}
}

// Name returns the server name.
func (s *MCPServer) Name() string {
	return s.name
}

// Version returns the server version.
func (s *MCPServer) Version() string {
	return s.version
}

// ListTools returns all registered tools.
func (s *MCPServer) ListTools() []*Tool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tools := make([]*Tool, 0, len(s.tools))
	for _, t := range s.tools {
		tools = append(tools, t)
	}
	return tools
}

// CallTool executes a tool by name.
func (s *MCPServer) CallTool(name string, args map[string]any) (*ToolResult, error) {
	s.mu.RLock()
	tool, ok := s.tools[name]
	s.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("tool '%s' not found", name)
	}

	return tool.Handler(args)
}

// HandleMessage handles an MCP JSONRPC message.
func (s *MCPServer) HandleMessage(message map[string]any) map[string]any {
	method, _ := message["method"].(string)
	id := message["id"]
	params, _ := message["params"].(map[string]any)

	switch method {
	case "initialize":
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"result": map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    s.name,
					"version": s.version,
				},
			},
		}

	case "tools/list":
		tools := make([]map[string]any, 0, len(s.tools))
		s.mu.RLock()
		for _, tool := range s.tools {
			tools = append(tools, map[string]any{
				"name":        tool.Name,
				"description": tool.Description,
				"inputSchema": tool.InputSchema,
			})
		}
		s.mu.RUnlock()

		return map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"result": map[string]any{
				"tools": tools,
			},
		}

	case "tools/call":
		toolName, _ := params["name"].(string)
		args, _ := params["arguments"].(map[string]any)

		result, err := s.CallTool(toolName, args)
		if err != nil {
			return map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"error": map[string]any{
					"code":    -32603,
					"message": err.Error(),
				},
			}
		}

		content := make([]map[string]any, len(result.Content))
		for i, c := range result.Content {
			item := map[string]any{"type": c.Type}
			if c.Type == "text" {
				item["text"] = c.Text
			} else if c.Type == "image" {
				item["data"] = c.Data
				item["mimeType"] = c.MimeType
			}
			content[i] = item
		}

		resultData := map[string]any{"content": content}
		if result.IsError {
			resultData["is_error"] = true
		}

		return map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"result":  resultData,
		}

	case "notifications/initialized":
		return map[string]any{
			"jsonrpc": "2.0",
			"result":  map[string]any{},
		}

	default:
		return map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"error": map[string]any{
				"code":    -32601,
				"message": fmt.Sprintf("method '%s' not found", method),
			},
		}
	}
}

// generateSchema generates a JSON schema from a Go type.
func generateSchema[T any]() map[string]any {
	var zero T
	t := reflect.TypeOf(zero)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}
	}

	properties := make(map[string]any)
	required := make([]string, 0)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Get JSON tag name
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		// Parse JSON tag (handle "name,omitempty")
		name := jsonTag
		isOptional := false
		for i, part := range splitTag(jsonTag) {
			if i == 0 {
				name = part
			} else if part == "omitempty" {
				isOptional = true
			}
		}

		if name == "" {
			name = field.Name
		}

		// Determine JSON schema type
		propSchema := typeToSchema(field.Type)
		properties[name] = propSchema

		if !isOptional {
			required = append(required, name)
		}
	}

	schema := map[string]any{
		"type":       "object",
		"properties": properties,
	}

	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

func typeToSchema(t reflect.Type) map[string]any {
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return map[string]any{"type": "integer"}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Slice, reflect.Array:
		return map[string]any{
			"type":  "array",
			"items": typeToSchema(t.Elem()),
		}
	case reflect.Map:
		return map[string]any{"type": "object"}
	case reflect.Ptr:
		return typeToSchema(t.Elem())
	default:
		return map[string]any{"type": "string"}
	}
}

func splitTag(tag string) []string {
	var parts []string
	current := ""
	for _, c := range tag {
		if c == ',' {
			parts = append(parts, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

// mapToStruct converts a map to a struct using JSON marshaling.
func mapToStruct(m map[string]any, v any) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
