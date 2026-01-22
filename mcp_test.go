package claude

import (
	"testing"
)

func TestNewMCPServer(t *testing.T) {
	server := NewMCPServer("test-server")

	if server.Name() != "test-server" {
		t.Errorf("Name() = %s, want test-server", server.Name())
	}

	if server.Version() != "1.0.0" {
		t.Errorf("Version() = %s, want 1.0.0", server.Version())
	}
}

func TestNewMCPServerWithVersion(t *testing.T) {
	server := NewMCPServer("test-server", WithVersion("2.0.0"))

	if server.Version() != "2.0.0" {
		t.Errorf("Version() = %s, want 2.0.0", server.Version())
	}
}

func TestNewMCPServerWithTools(t *testing.T) {
	tool := NewTool(
		"add",
		"Add two numbers",
		map[string]any{"type": "object"},
		func(args map[string]any) (*ToolResult, error) {
			return TextResult("result"), nil
		},
	)

	server := NewMCPServer("calculator", WithMCPTools(tool))

	tools := server.ListTools()
	if len(tools) != 1 {
		t.Errorf("ListTools() length = %d, want 1", len(tools))
	}

	if tools[0].Name != "add" {
		t.Errorf("tool name = %s, want add", tools[0].Name)
	}
}

func TestMCPServerCallTool(t *testing.T) {
	tool := NewTool(
		"add",
		"Add two numbers",
		map[string]any{"type": "object"},
		func(args map[string]any) (*ToolResult, error) {
			a := args["a"].(float64)
			b := args["b"].(float64)
			return TextResult(string(rune(int(a + b)))), nil
		},
	)

	server := NewMCPServer("calculator", WithMCPTools(tool))

	result, err := server.CallTool("add", map[string]any{"a": 2.0, "b": 3.0})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}

	if result == nil {
		t.Fatal("CallTool() result is nil")
	}
}

func TestMCPServerCallToolNotFound(t *testing.T) {
	server := NewMCPServer("calculator")

	_, err := server.CallTool("nonexistent", map[string]any{})
	if err == nil {
		t.Error("CallTool() expected error for nonexistent tool")
	}
}

func TestMCPServerHandleInitialize(t *testing.T) {
	server := NewMCPServer("test-server")

	response := server.HandleMessage(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{},
	})

	if response["jsonrpc"] != "2.0" {
		t.Errorf("jsonrpc = %v, want 2.0", response["jsonrpc"])
	}

	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatal("result is not a map")
	}

	serverInfo, ok := result["serverInfo"].(map[string]any)
	if !ok {
		t.Fatal("serverInfo is not a map")
	}

	if serverInfo["name"] != "test-server" {
		t.Errorf("serverInfo.name = %v, want test-server", serverInfo["name"])
	}
}

func TestMCPServerHandleToolsList(t *testing.T) {
	tool := NewTool(
		"add",
		"Add two numbers",
		map[string]any{"type": "object"},
		func(args map[string]any) (*ToolResult, error) {
			return TextResult("result"), nil
		},
	)

	server := NewMCPServer("calculator", WithMCPTools(tool))

	response := server.HandleMessage(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
		"params":  map[string]any{},
	})

	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatal("result is not a map")
	}

	tools, ok := result["tools"].([]map[string]any)
	if !ok {
		t.Fatal("tools is not a slice")
	}

	if len(tools) != 1 {
		t.Errorf("tools length = %d, want 1", len(tools))
	}

	if tools[0]["name"] != "add" {
		t.Errorf("tool name = %v, want add", tools[0]["name"])
	}
}

func TestMCPServerHandleToolsCall(t *testing.T) {
	tool := NewTool(
		"greet",
		"Greet someone",
		map[string]any{"type": "object"},
		func(args map[string]any) (*ToolResult, error) {
			name := args["name"].(string)
			return TextResult("Hello, " + name), nil
		},
	)

	server := NewMCPServer("greeter", WithMCPTools(tool))

	response := server.HandleMessage(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "greet",
			"arguments": map[string]any{"name": "World"},
		},
	})

	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatal("result is not a map")
	}

	content, ok := result["content"].([]map[string]any)
	if !ok {
		t.Fatal("content is not a slice")
	}

	if len(content) != 1 {
		t.Errorf("content length = %d, want 1", len(content))
	}

	if content[0]["text"] != "Hello, World" {
		t.Errorf("content text = %v, want Hello, World", content[0]["text"])
	}
}

func TestMCPServerHandleUnknownMethod(t *testing.T) {
	server := NewMCPServer("test-server")

	response := server.HandleMessage(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "unknown/method",
		"params":  map[string]any{},
	})

	if response["error"] == nil {
		t.Error("expected error for unknown method")
	}
}

func TestTextResult(t *testing.T) {
	result := TextResult("Hello")

	if len(result.Content) != 1 {
		t.Errorf("Content length = %d, want 1", len(result.Content))
	}

	if result.Content[0].Type != "text" {
		t.Errorf("Content[0].Type = %s, want text", result.Content[0].Type)
	}

	if result.Content[0].Text != "Hello" {
		t.Errorf("Content[0].Text = %s, want Hello", result.Content[0].Text)
	}

	if result.IsError {
		t.Error("IsError = true, want false")
	}
}

func TestErrorResult(t *testing.T) {
	result := ErrorResult("Something went wrong")

	if len(result.Content) != 1 {
		t.Errorf("Content length = %d, want 1", len(result.Content))
	}

	if result.Content[0].Text != "Something went wrong" {
		t.Errorf("Content[0].Text = %s, want Something went wrong", result.Content[0].Text)
	}

	if !result.IsError {
		t.Error("IsError = false, want true")
	}
}

func TestImageResult(t *testing.T) {
	result := ImageResult("base64data", "image/png")

	if len(result.Content) != 1 {
		t.Errorf("Content length = %d, want 1", len(result.Content))
	}

	if result.Content[0].Type != "image" {
		t.Errorf("Content[0].Type = %s, want image", result.Content[0].Type)
	}

	if result.Content[0].Data != "base64data" {
		t.Errorf("Content[0].Data = %s, want base64data", result.Content[0].Data)
	}

	if result.Content[0].MimeType != "image/png" {
		t.Errorf("Content[0].MimeType = %s, want image/png", result.Content[0].MimeType)
	}
}

func TestMCPServerToConfig(t *testing.T) {
	server := NewMCPServer("test-server")
	config := server.ToConfig()

	if config.Name != "test-server" {
		t.Errorf("config.Name = %s, want test-server", config.Name)
	}

	if config.Instance != server {
		t.Error("config.Instance != server")
	}
}

func TestMCPStdioServerConfigToMap(t *testing.T) {
	config := MCPStdioServerConfig{
		Command: "node",
		Args:    []string{"server.js"},
		Env:     map[string]string{"NODE_ENV": "production"},
	}

	m := config.ToMap()

	if m["type"] != "stdio" {
		t.Errorf("type = %v, want stdio", m["type"])
	}

	if m["command"] != "node" {
		t.Errorf("command = %v, want node", m["command"])
	}
}

func TestMCPSSEServerConfigToMap(t *testing.T) {
	config := MCPSSEServerConfig{
		URL:     "http://localhost:8080",
		Headers: map[string]string{"Authorization": "Bearer token"},
	}

	m := config.ToMap()

	if m["type"] != "sse" {
		t.Errorf("type = %v, want sse", m["type"])
	}

	if m["url"] != "http://localhost:8080" {
		t.Errorf("url = %v, want http://localhost:8080", m["url"])
	}
}

func TestMCPHTTPServerConfigToMap(t *testing.T) {
	config := MCPHTTPServerConfig{
		URL: "http://localhost:8080",
	}

	m := config.ToMap()

	if m["type"] != "http" {
		t.Errorf("type = %v, want http", m["type"])
	}
}
