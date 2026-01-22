# Workflow

```bash
# Build the project
go build ./...

# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific test file
go test -v ./types_test.go ./types.go

# Run tests with coverage
go test -cover ./...

# Format code
go fmt ./...

# Lint (requires golangci-lint)
golangci-lint run

# Run examples
go run examples/quickstart/main.go
go run examples/mcp_calculator/main.go
go run examples/mcp/main.go
```

# Codebase Structure

- Root package (`claude`) - Main public API
  - `sdk.go` - Package documentation and version
  - `query.go` - One-shot Query() function
  - `client.go` - ClaudeSDKClient for interactive sessions
  - `types.go` - Message and content block types
  - `options.go` - Functional options (30+ configuration options)
  - `errors.go` - Error types and sentinel errors
  - `hooks.go` - Hook system (PreToolUse, PostToolUse, etc.)
  - `mcp.go` - MCP server support (Stdio, SSE, HTTP, SDK)
  - `permissions.go` - Permission callback system

- `internal/` - Internal implementation (not exported)
  - `protocol/` - Control protocol handling
    - `parser.go` - Message parsing
    - `query.go` - Bidirectional control protocol
  - `transport/` - CLI subprocess management
    - `transport.go` - Transport interface
    - `subprocess.go` - SubprocessCLITransport implementation

- `examples/` - Example applications
  - `quickstart/` - Simple one-shot query
  - `streaming/` - Interactive client
  - `hooks/` - Hook usage
  - `permissions/` - Custom permission handling
  - `mcp_calculator/` - In-process SDK MCP server
  - `mcp/` - External MCP server (context7)

# Key Types

```go
// One-shot query
msgs, errs := claude.Query(ctx, "prompt", opts...)

// Interactive client
client := claude.NewClaudeSDKClient(opts...)
client.Connect(ctx)
client.Query(ctx, "prompt")
for msg := range client.ReceiveMessages() { ... }
client.Disconnect()

// Message types
*claude.UserMessage
*claude.AssistantMessage
*claude.SystemMessage
*claude.ResultMessage
*claude.StreamEvent

// Content blocks
*claude.TextBlock
*claude.ThinkingBlock
*claude.ToolUseBlock
*claude.ToolResultBlock
```

# Environment Variables

- `ANTHROPIC_API_KEY` - Required for API authentication
- `CLAUDE_CODE_ENTRYPOINT` - Set automatically to "sdk-go"

# Dependencies

- Go 1.21+
- Claude Code CLI (`npm install -g @anthropic-ai/claude-code`)
