# Claude Agent SDK for Go

Go SDK for Claude Agent. This is a Go port of the official [Python Claude Agent SDK](https://github.com/anthropics/claude-agent-sdk-python).

## Installation

```bash
go get github.com/yhy0/claude-agent-sdk-go
```

**Prerequisites:**

- Go 1.21+
- Claude Code CLI installed: `npm install -g @anthropic-ai/claude-code`

**Authentication:**

Set your Anthropic API key as an environment variable:

```bash
export ANTHROPIC_API_KEY="your-api-key-here"
```

Or login via Claude CLI:

```bash
claude /login
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"

    claude "github.com/yhy0/claude-agent-sdk-go"
)

func main() {
    ctx := context.Background()

    msgs, errs := claude.Query(ctx, "What is 2 + 2?")

    for msg := range msgs {
        fmt.Println(msg)
    }

    if err := <-errs; err != nil {
        fmt.Printf("Error: %v\n", err)
    }
}
```

## Basic Usage: Query()

`Query()` is a function for querying Claude Code. It returns channels for messages and errors.

```go
import claude "github.com/yhy0/claude-agent-sdk-go"

// Simple query
msgs, errs := claude.Query(ctx, "Hello Claude")

for msg := range msgs {
    switch m := msg.(type) {
    case *claude.AssistantMessage:
        for _, block := range m.Content {
            if text, ok := block.(*claude.TextBlock); ok {
                fmt.Println(text.Text)
            }
        }
    case *claude.ResultMessage:
        if m.TotalCostUSD != nil {
            fmt.Printf("Cost: $%.6f\n", *m.TotalCostUSD)
        }
    }
}

// With options
msgs, errs := claude.Query(ctx, "Tell me a joke",
    claude.WithSystemPrompt("You are a helpful assistant"),
    claude.WithMaxTurns(1),
)
```

### Using Tools

```go
msgs, errs := claude.Query(ctx, "Create a hello.go file",
    claude.WithAllowedTools("Read", "Write", "Bash"),
    claude.WithPermissionMode(claude.PermissionModeAcceptEdits),
)
```

### Working Directory

```go
msgs, errs := claude.Query(ctx, "List files",
    claude.WithWorkingDir("/path/to/project"),
)
```

## ClaudeSDKClient

`ClaudeSDKClient` supports bidirectional, interactive conversations with Claude Code.

Unlike `Query()`, `ClaudeSDKClient` additionally enables **custom tools** and **hooks**, both of which can be defined as Go functions.

```go
client := claude.NewClaudeSDKClient(
    claude.WithSystemPrompt("You are a helpful assistant"),
    claude.WithMaxTurns(10),
)

if err := client.Connect(ctx); err != nil {
    log.Fatal(err)
}
defer client.Disconnect()

// Send queries
client.Query(ctx, "Hello!")

// Receive messages
for msg := range client.ReceiveMessages() {
    switch m := msg.(type) {
    case *claude.AssistantMessage:
        // Handle response
    case *claude.ResultMessage:
        // Query complete
    }
}
```

### Custom Tools (as In-Process SDK MCP Servers)

A **custom tool** is a Go function that you can offer to Claude, for Claude to invoke as needed.

Custom tools are implemented as in-process MCP servers that run directly within your Go application.

**IMPORTANT:** SDK MCP servers require `ClaudeSDKClient` (streaming mode) because tool discovery happens through the bidirectional control protocol. The CLI sends `tools/list` requests via the control protocol, and the SDK responds with the available tools.

```go
// Define tools
addTool := claude.NewTool(
    "add",
    "Add two numbers together",
    map[string]any{
        "type": "object",
        "properties": map[string]any{
            "a": map[string]any{"type": "number"},
            "b": map[string]any{"type": "number"},
        },
        "required": []string{"a", "b"},
    },
    func(args map[string]any) (*claude.ToolResult, error) {
        a := args["a"].(float64)
        b := args["b"].(float64)
        return claude.TextResult(fmt.Sprintf("%v", a+b)), nil
    },
)

// Create an SDK MCP server
server := claude.NewMCPServer("calculator",
    claude.WithMCPTools(addTool),
)

// Use with ClaudeSDKClient (streaming mode required for SDK MCP servers)
client := claude.NewClaudeSDKClient(
    claude.WithMCPServers(map[string]claude.MCPServerConfig{
        "calculator": server.ToConfig(),
    }),
    // Allow the calculator tools (format: mcp__<server-name>__<tool-name>)
    claude.WithAllowedTools("mcp__calculator__add"),
)

client.Connect(ctx)
defer client.Disconnect()

client.Query(ctx, "What is 2 + 3?")
for msg := range client.ReceiveMessages() {
    // Handle messages
}
```

#### Benefits Over External MCP Servers

- **No subprocess management** - Runs in the same process as your application
- **Better performance** - No IPC overhead for tool calls
- **Simpler deployment** - Single binary instead of multiple processes
- **Easier debugging** - All code runs in the same process
- **Type safety** - Direct Go function calls

#### Mixed Server Support

You can use both SDK and external MCP servers together. Note that external MCP servers (stdio/sse/http) can use `Query()` because the CLI communicates directly with the subprocess to discover tools, while SDK MCP servers require `ClaudeSDKClient`:

```go
// External MCP servers can use Query() (non-streaming mode)
msgs, errs := claude.Query(ctx, "Hello",
    claude.WithMCPServers(map[string]claude.MCPServerConfig{
        "external": claude.MCPStdioServerConfig{
            Command: "npx",
            Args:    []string{"-y", "@upstash/context7-mcp"},
        },
    }),
    claude.WithAllowedTools("mcp__external__query-docs"),
)

// SDK MCP servers require ClaudeSDKClient (streaming mode)
client := claude.NewClaudeSDKClient(
    claude.WithMCPServers(map[string]claude.MCPServerConfig{
        "internal": server.ToConfig(),  // In-process SDK server
        "external": claude.MCPStdioServerConfig{  // External subprocess
            Command: "external-server",
        },
    }),
    claude.WithAllowedTools(
        "mcp__internal__add",
        "mcp__external__some-tool",
    ),
)
```

### Hooks

A **hook** is a Go function that the Claude Code application invokes at specific points of the Claude agent loop. Hooks can provide deterministic processing and automated feedback for Claude.

```go
hooks := &claude.Hooks{
    PreToolUse: []claude.PreToolUseHookMatcher{
        {
            Matcher: "Bash",
            Handler: func(input claude.PreToolUseInput, toolUseID string) (*claude.HookOutput, error) {
                command := input.ToolInput["command"].(string)

                // Block dangerous commands
                if strings.Contains(command, "rm -rf") {
                    return claude.DenyTool("Dangerous command blocked"), nil
                }

                return claude.AllowHook(), nil
            },
        },
    },
    PostToolUse: []claude.PostToolUseHookMatcher{
        {
            Matcher: "*",  // Match all tools
            Handler: func(input claude.PostToolUseInput, toolUseID string) (*claude.HookOutput, error) {
                fmt.Printf("Tool %s completed\n", input.ToolName)
                return claude.AllowHook(), nil
            },
        },
    },
}

msgs, errs := claude.Query(ctx, "Run ls command",
    claude.WithHooks(hooks),
    claude.WithAllowedTools("Bash"),
)
```

### Permission Callbacks

Custom permission handling for tool use:

```go
canUseTool := func(ctx context.Context, toolName string, input map[string]any, permCtx claude.ToolPermissionContext) (claude.PermissionResult, error) {
    if toolName == "Bash" {
        cmd := input["command"].(string)
        if strings.HasPrefix(cmd, "sudo") {
            return claude.PermissionResultDeny{
                Message: "sudo commands are not allowed",
            }, nil
        }
    }
    return claude.PermissionResultAllow{}, nil
}

msgs, errs := claude.Query(ctx, "Run a command",
    claude.WithCanUseTool(canUseTool),
)
```

### Session History

Access session transcripts and metadata:

```go
client := claude.NewClaudeSDKClient()
client.Connect(ctx)

// Get current session's transcript path
transcriptPath := client.TranscriptPath()
// Returns: ~/.claude/projects/{encoded_cwd}/{session_id}.jsonl

// Get all sessions with metadata and subagents
sessions, err := client.GetSessionsIndex()
if err != nil {
    log.Fatal(err)
}

for _, session := range sessions {
    fmt.Printf("Session: %s\n", session["sessionId"])
    fmt.Printf("Summary: %s\n", session["summary"])
    fmt.Printf("Messages: %d\n", session["messageCount"])

    // Access subagents
    subagents := session["subagents"].([]interface{})
    for _, sa := range subagents {
        agent := sa.(map[string]interface{})
        fmt.Printf("  Subagent: %s\n", agent["agentId"])
    }
}
```

#### Session Storage

Sessions are stored in `~/.claude/projects/{encoded_cwd}/`:

- **sessions-index.json** - Index of all sessions with metadata
- **{session_id}.jsonl** - Individual session transcript (JSONL format)
- **{session_id}/subagents/agent-*.jsonl** - Subagent transcripts

The `encoded_cwd` is computed by replacing "/" with "-" in the working directory path.

#### Session Entry Structure

Each session contains:

```go
{
    "sessionId":    string,           // Unique session identifier
    "fullPath":     string,           // Path to transcript file
    "firstPrompt":  string,           // First user prompt in session
    "summary":      string,           // AI-generated session summary
    "messageCount": int,              // Number of messages
    "created":      string,           // ISO 8601 creation timestamp
    "modified":     string,           // ISO 8601 modification timestamp
    "subagents": [
        {
            "agentId":  string,       // Subagent identifier
            "fullPath": string        // Path to subagent transcript
        }
    ]
}
```

#### Working Directory and Session Paths

The session path is automatically computed based on the working directory:

- **If you specify a working directory** with `WithWorkingDir(dir)`:
  - CLI runs in that directory
  - Sessions are stored in `~/.claude/projects/{encoded_dir}/`

- **If you don't specify a working directory**:
  - CLI runs in the current directory
  - Sessions are stored in `~/.claude/projects/{encoded_current_dir}/`

Example:

```go
// Sessions stored in ~/.claude/projects/-Users-yhy-Documents-project/
client := claude.NewClaudeSDKClient(
    claude.WithWorkingDir("/Users/yhy/Documents/project"),
)
client.Connect(ctx)

path := client.TranscriptPath()
// Returns: ~/.claude/projects/-Users-yhy-Documents-project/{session_id}.jsonl
```

## Types


See the source files for complete type definitions:

- `ClaudeSDKClient` - Interactive client for conversations
- `AssistantMessage`, `UserMessage`, `SystemMessage`, `ResultMessage` - Message types
- `TextBlock`, `ThinkingBlock`, `ToolUseBlock`, `ToolResultBlock` - Content blocks

## Error Handling

```go
import (
    "errors"
    claude "github.com/yhy0/claude-agent-sdk-go"
)

msgs, errs := claude.Query(ctx, "Hello")

for msg := range msgs {
    // Process messages
}

if err := <-errs; err != nil {
    if errors.Is(err, claude.ErrCLINotFound) {
        fmt.Println("Please install Claude Code CLI")
    } else if errors.Is(err, claude.ErrConnection) {
        fmt.Println("Connection failed")
    } else if errors.Is(err, claude.ErrProcess) {
        fmt.Println("Process error")
    } else {
        fmt.Printf("Error: %v\n", err)
    }
}
```

Available error types:
- `ErrCLINotFound` - Claude Code CLI not installed
- `ErrConnection` - Connection issues
- `ErrProcess` - Process failed
- `ErrJSONDecode` - JSON parsing issues
- `ErrMessageParse` - Message parsing failed
- `ErrNotConnected` - Client not connected
- `ErrTimeout` - Operation timed out

## Configuration Options

| Option | Description |
|--------|-------------|
| `WithModel(model)` | Set the Claude model to use |
| `WithMaxTurns(n)` | Limit conversation turns |
| `WithMaxBudgetUSD(budget)` | Set maximum cost budget |
| `WithSystemPrompt(prompt)` | Set custom system prompt |
| `WithAllowedTools(tools...)` | Specify allowed tools |
| `WithDisallowedTools(tools...)` | Specify disallowed tools |
| `WithPermissionMode(mode)` | Set permission mode |
| `WithWorkingDir(dir)` | Set working directory |
| `WithCLIPath(path)` | Custom CLI path |
| `WithEnv(env)` | Environment variables |
| `WithMCPServers(servers)` | Configure MCP servers |
| `WithHooks(hooks)` | Add hook callbacks |
| `WithCanUseTool(fn)` | Permission callback |
| `WithLogger(logger)` | Custom slog logger |
| `WithContinueConversation(bool)` | Continue previous session |
| `WithResume(sessionID)` | Resume specific session |

## Examples

See the [examples](examples/) directory for complete working examples:

- [quickstart](examples/quickstart/) - Simple one-shot query
- [streaming](examples/streaming/) - Interactive client
- [hooks](examples/hooks/) - Using hooks to intercept tool use
- [permissions](examples/permissions/) - Custom permission handling
- [mcp_calculator](examples/mcp_calculator/) - MCP server with custom tools

## Project Structure

```
claude-agent-sdk-go/
├── sdk.go              # Package documentation
├── types.go            # Message and content block types
├── options.go          # Functional options (30+ options)
├── query.go            # Query function
├── client.go           # ClaudeSDKClient
├── errors.go           # Error types
├── hooks.go            # Hook system
├── mcp.go              # MCP server support
├── permissions.go      # Permission system
├── internal/
│   ├── protocol/       # Control protocol handling
│   └── transport/      # CLI subprocess transport
└── examples/           # Example applications
```

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

This is an unofficial Go port of the [official Python Claude Agent SDK](https://github.com/anthropics/claude-agent-sdk-python) by Anthropic.
