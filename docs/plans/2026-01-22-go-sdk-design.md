# Claude Agent SDK for Go - Design Document

## Overview

This document describes the design for a Go implementation of the Claude Agent SDK, ported from the official Python SDK (`claude-agent-sdk-python`).

**Module**: `github.com/yhy0/claude-agent-sdk-go`
**Go Version**: 1.21+
**Date**: 2026-01-22

## Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Concurrency Model | Channel-based | Go-idiomatic, natural fit for streaming messages |
| MCP Support | Full (external + in-process) | Feature parity with Python SDK |
| Hook System | Function callbacks | Simple, direct, Go-idiomatic |
| Error Handling | Custom types + errors.Is/As | Go 1.13+ standard pattern |
| Configuration | Functional Options | Flexible, extensible, zero-value safe |
| Logging | slog integration | Go 1.21 standard library |

## Project Structure

```
github.com/yhy0/claude-agent-sdk-go/
├── go.mod                      # Go 1.21+
├── go.sum
├── sdk.go                      # Main entry, public API exports
├── options.go                  # Functional Options
├── client.go                   # ClaudeSDKClient implementation
├── query.go                    # Query() function
├── types.go                    # Message types, content blocks
├── errors.go                   # Error types
├── hooks.go                    # Hook system
├── permissions.go              # Permission callback system
├── mcp.go                      # MCP server support
├── internal/
│   ├── transport/
│   │   ├── transport.go        # Transport interface
│   │   └── subprocess.go       # SubprocessCLITransport
│   ├── protocol/
│   │   ├── query.go            # Control protocol handler
│   │   └── parser.go           # Message parser
│   └── jsonrpc/
│       └── jsonrpc.go          # MCP JSONRPC handling
└── examples/
    ├── quickstart/
    ├── streaming/
    ├── hooks/
    ├── permissions/
    └── mcp/
```

## Core Types

### Message Types

```go
// Message interface for polymorphism
type Message interface {
    messageType() string
}

// UserMessage - user input
type UserMessage struct {
    Content         []ContentBlock
    UUID            string
    ParentToolUseID string
}

// AssistantMessage - Claude's response
type AssistantMessage struct {
    Content         []ContentBlock
    Model           string
    ParentToolUseID string
    Error           AssistantMessageError
}

// SystemMessage - system events
type SystemMessage struct {
    Subtype string
    Data    map[string]any
}

// ResultMessage - completion with cost/usage
type ResultMessage struct {
    Subtype          string
    DurationMS       int
    DurationAPIMS    int
    IsError          bool
    NumTurns         int
    SessionID        string
    TotalCostUSD     *float64
    Usage            map[string]any
    Result           string
    StructuredOutput any
}

// StreamEvent - partial message updates
type StreamEvent struct {
    UUID            string
    SessionID       string
    Event           map[string]any
    ParentToolUseID string
}
```

### Content Blocks

```go
type ContentBlock interface {
    blockType() string
}

type TextBlock struct {
    Text string
}

type ThinkingBlock struct {
    Thinking  string
    Signature string
}

type ToolUseBlock struct {
    ID    string
    Name  string
    Input map[string]any
}

type ToolResultBlock struct {
    ToolUseID string
    Content   any
    IsError   bool
}
```

## Public API

### Query Function

```go
// Query executes a one-shot query, returns message channel
func Query(ctx context.Context, prompt string, opts ...Option) (<-chan Message, <-chan error)

// QueryStream for streaming input mode
func QueryStream(ctx context.Context, input <-chan map[string]any, opts ...Option) (<-chan Message, <-chan error)
```

### ClaudeSDKClient

```go
type ClaudeSDKClient struct { ... }

// Constructor
func NewClaudeSDKClient(opts ...Option) *ClaudeSDKClient

// Connection
func (c *ClaudeSDKClient) Connect(ctx context.Context) error
func (c *ClaudeSDKClient) ConnectWithPrompt(ctx context.Context, prompt string) error
func (c *ClaudeSDKClient) ConnectWithStream(ctx context.Context, input <-chan map[string]any) error
func (c *ClaudeSDKClient) Disconnect() error

// Messaging
func (c *ClaudeSDKClient) Query(ctx context.Context, prompt string, sessionID ...string) error
func (c *ClaudeSDKClient) ReceiveMessages() <-chan Message
func (c *ClaudeSDKClient) ReceiveResponse(ctx context.Context) (<-chan Message, <-chan error)

// Control
func (c *ClaudeSDKClient) Interrupt(ctx context.Context) error
func (c *ClaudeSDKClient) SetPermissionMode(ctx context.Context, mode PermissionMode) error
func (c *ClaudeSDKClient) SetModel(ctx context.Context, model string) error
func (c *ClaudeSDKClient) RewindFiles(ctx context.Context, userMessageID string) error
func (c *ClaudeSDKClient) GetServerInfo() map[string]any
```

## Functional Options

```go
type Option func(*Options)

// Common options
func WithModel(model string) Option
func WithMaxTurns(n int) Option
func WithAllowedTools(tools ...string) Option
func WithDisallowedTools(tools ...string) Option
func WithPermissionMode(mode PermissionMode) Option
func WithSystemPrompt(prompt string) Option
func WithMCPServers(servers map[string]MCPServerConfig) Option
func WithHooks(hooks *Hooks) Option
func WithCanUseTool(fn CanUseToolFunc) Option
func WithLogger(logger *slog.Logger) Option
func WithWorkingDir(dir string) Option
func WithCLIPath(path string) Option
func WithEnv(env map[string]string) Option
func WithMaxBudgetUSD(budget float64) Option
func WithContinueConversation(resume bool) Option
func WithResume(sessionID string) Option

// Permission modes
type PermissionMode string
const (
    PermissionModeDefault           PermissionMode = "default"
    PermissionModeAcceptEdits       PermissionMode = "acceptEdits"
    PermissionModePlan              PermissionMode = "plan"
    PermissionModeBypassPermissions PermissionMode = "bypassPermissions"
)
```

## Error Types

```go
// Sentinel errors for errors.Is
var (
    ErrCLINotFound  = errors.New("claude code CLI not found")
    ErrConnection   = errors.New("connection error")
    ErrProcess      = errors.New("process error")
    ErrJSONDecode   = errors.New("JSON decode error")
    ErrMessageParse = errors.New("message parse error")
    ErrNotConnected = errors.New("not connected")
    ErrTimeout      = errors.New("timeout")
)

// Detailed error types for errors.As
type CLINotFoundError struct { CLIPath string; Err error }
type ConnectionError struct { Message string; Err error }
type ProcessError struct { Message string; ExitCode int; Stderr string; Err error }
type JSONDecodeError struct { Line string; Err error }
type MessageParseError struct { Message string; Data map[string]any; Err error }
```

## Hook System

```go
// Hook events
type HookEvent string
const (
    HookEventPreToolUse       HookEvent = "PreToolUse"
    HookEventPostToolUse      HookEvent = "PostToolUse"
    HookEventUserPromptSubmit HookEvent = "UserPromptSubmit"
    HookEventStop             HookEvent = "Stop"
    HookEventSubagentStop     HookEvent = "SubagentStop"
    HookEventPreCompact       HookEvent = "PreCompact"
)

// Hook input types
type PreToolUseInput struct {
    BaseHookInput
    ToolName  string
    ToolInput map[string]any
}

type PostToolUseInput struct {
    BaseHookInput
    ToolName     string
    ToolInput    map[string]any
    ToolResponse any
}

// Hook output
type HookOutput struct {
    Continue       bool
    Decision       string
    Reason         string
    StopReason     string
    SuppressOutput bool
    HookSpecific   *HookSpecificOutput
}

// Convenience constructors
func AllowHook() *HookOutput
func BlockHook(reason string) *HookOutput
func AllowToolWithInput(updatedInput map[string]any) *HookOutput

// Hook configuration
type Hooks struct {
    PreToolUse       []HookMatcher[PreToolUseHandler]
    PostToolUse      []HookMatcher[PostToolUseHandler]
    UserPromptSubmit []HookMatcher[UserPromptSubmitHandler]
    Stop             []HookMatcher[StopHandler]
    SubagentStop     []HookMatcher[SubagentStopHandler]
    PreCompact       []HookMatcher[PreCompactHandler]
}
```

## Permission System

```go
// Permission result types
type PermissionResult interface {
    permissionBehavior() string
}

type PermissionResultAllow struct {
    UpdatedInput       map[string]any
    UpdatedPermissions []PermissionUpdate
}

type PermissionResultDeny struct {
    Message   string
    Interrupt bool
}

// Convenience constructors
func Allow() PermissionResultAllow
func AllowWithInput(input map[string]any) PermissionResultAllow
func Deny(message string) PermissionResultDeny
func DenyAndInterrupt(message string) PermissionResultDeny

// Callback type
type CanUseToolFunc func(
    ctx context.Context,
    toolName string,
    input map[string]any,
    permCtx ToolPermissionContext,
) (PermissionResult, error)
```

## MCP Server Support

```go
// MCP server config types
type MCPServerConfig interface {
    mcpServerType() string
}

type MCPStdioServerConfig struct {
    Command string
    Args    []string
    Env     map[string]string
}

type MCPSSEServerConfig struct {
    URL     string
    Headers map[string]string
}

type MCPHTTPServerConfig struct {
    URL     string
    Headers map[string]string
}

type MCPSDKServerConfig struct {
    Name     string
    Instance *MCPServer
}

// Tool definition
type Tool struct {
    Name        string
    Description string
    InputSchema map[string]any
    Handler     func(args map[string]any) (*ToolResult, error)
}

func NewTool(name, description string, schema map[string]any, handler func(map[string]any) (*ToolResult, error)) *Tool
func NewTypedTool[T any](name, description string, handler func(T) (*ToolResult, error)) *Tool

// MCP Server
type MCPServer struct { ... }
func NewMCPServer(name string, opts ...MCPServerOption) *MCPServer
func WithVersion(version string) MCPServerOption
func WithTools(tools ...*Tool) MCPServerOption
func (s *MCPServer) ToConfig() MCPSDKServerConfig

// Tool result
type ToolResult struct {
    Content []ToolContent
    IsError bool
}

func TextResult(text string) *ToolResult
func ErrorResult(text string) *ToolResult
```

## Internal Components

### Transport Interface

```go
// internal/transport/transport.go
type Transport interface {
    Connect(ctx context.Context) error
    Write(data string) error
    ReadMessages() <-chan map[string]any
    Errors() <-chan error
    EndInput() error
    Close() error
    IsReady() bool
}
```

### SubprocessCLITransport

```go
// internal/transport/subprocess.go
type SubprocessCLITransport struct { ... }

func NewSubprocessCLITransport(opts *Options) *SubprocessCLITransport
func (t *SubprocessCLITransport) Connect(ctx context.Context) error
func (t *SubprocessCLITransport) Write(data string) error
func (t *SubprocessCLITransport) ReadMessages() <-chan map[string]any
func (t *SubprocessCLITransport) Close() error
```

### Control Protocol Handler

```go
// internal/protocol/query.go
type Query struct { ... }

func NewQuery(...) *Query
func (q *Query) Start(ctx context.Context) error
func (q *Query) Initialize(ctx context.Context, timeout time.Duration) (map[string]any, error)
func (q *Query) ReceiveMessages() <-chan map[string]any
func (q *Query) Interrupt(ctx context.Context) error
func (q *Query) SetPermissionMode(ctx context.Context, mode PermissionMode) error
func (q *Query) SetModel(ctx context.Context, model string) error
func (q *Query) RewindFiles(ctx context.Context, userMessageID string) error
func (q *Query) Close() error
```

### Message Parser

```go
// internal/protocol/parser.go
func ParseMessage(data map[string]any) (Message, error)
```

## Usage Examples

### Basic Query

```go
msgs, errs := sdk.Query(ctx, "What is 2 + 2?")
for msg := range msgs {
    if am, ok := msg.(*sdk.AssistantMessage); ok {
        for _, block := range am.Content {
            if tb, ok := block.(*sdk.TextBlock); ok {
                fmt.Println(tb.Text)
            }
        }
    }
}
if err := <-errs; err != nil {
    log.Fatal(err)
}
```

### Interactive Session

```go
client := sdk.NewClaudeSDKClient(
    sdk.WithSystemPrompt("You are a helpful assistant."),
    sdk.WithMaxTurns(10),
)
defer client.Disconnect()

client.Connect(ctx)
client.Query(ctx, "Hello!")

msgs, errs := client.ReceiveResponse(ctx)
for msg := range msgs {
    // handle messages
}
```

### With Permission Callback

```go
canUseTool := func(ctx context.Context, toolName string, input map[string]any, permCtx sdk.ToolPermissionContext) (sdk.PermissionResult, error) {
    if toolName == "Bash" {
        cmd := input["command"].(string)
        if strings.Contains(cmd, "rm -rf") {
            return sdk.Deny("Dangerous command"), nil
        }
    }
    return sdk.Allow(), nil
}

client := sdk.NewClaudeSDKClient(sdk.WithCanUseTool(canUseTool))
```

### With MCP Server

```go
type AddArgs struct {
    A float64 `json:"a"`
    B float64 `json:"b"`
}

addTool := sdk.NewTypedTool("add", "Add numbers", func(args AddArgs) (*sdk.ToolResult, error) {
    return sdk.TextResult(fmt.Sprintf("Result: %f", args.A + args.B)), nil
})

calcServer := sdk.NewMCPServer("calculator", sdk.WithTools(addTool))

msgs, errs := sdk.Query(ctx, "Calculate 15 + 27",
    sdk.WithMCPServers(map[string]sdk.MCPServerConfig{
        "calc": calcServer.ToConfig(),
    }),
    sdk.WithAllowedTools("mcp__calculator__add"),
)
```

## Python SDK Mapping

| Go Component | Python Component |
|--------------|------------------|
| `sdk.go`, `query.go`, `client.go` | `__init__.py`, `query.py`, `client.py` |
| `types.go` | `types.py` |
| `options.go` | `types.py` (ClaudeAgentOptions) |
| `errors.go` | `_errors.py` |
| `hooks.go` | `types.py` (Hook section) |
| `permissions.go` | `types.py` (Permission section) |
| `mcp.go` | `__init__.py` (MCP section) |
| `internal/transport/` | `_internal/transport/` |
| `internal/protocol/` | `_internal/query.py`, `_internal/message_parser.py` |

## Implementation Notes

1. **Context Usage**: All blocking operations accept `context.Context` for cancellation
2. **Channel Semantics**: Message channels are closed when stream ends; error channels have buffer size 1
3. **Goroutine Safety**: Client methods are safe for concurrent use
4. **Resource Cleanup**: Always call `Disconnect()` or use defer pattern
5. **JSON Handling**: Uses `map[string]any` for dynamic JSON, typed structs where possible
6. **Generics**: Used for typed tools (`NewTypedTool[T]`) and hook matchers (`HookMatcher[T]`)
