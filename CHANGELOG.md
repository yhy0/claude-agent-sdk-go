# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

#### Session History Support
- **`TranscriptPath()` method**: Get the transcript path for the current session
  - Returns: `~/.claude/projects/{encoded_cwd}/{session_id}.jsonl`
  - Automatically computed from working directory and session ID

- **`GetSessionsIndex()` method**: Retrieve all sessions with metadata and subagents
  - Returns list of sessions with:
    - Session ID, full path, first prompt, summary
    - Message count, creation/modification timestamps
    - Associated subagents with their paths

- **Automatic subagent discovery**: Scans `{sessionId}/subagents/` directories
  - Extracts agent IDs from filenames
  - Returns subagent paths for transcript access

- **New types**:
  - `SubagentEntry`: Represents a subagent with ID and path
  - `SessionEntry`: Represents a session with metadata and subagents

#### Documentation
- Added comprehensive session history documentation to README.md
- Added comprehensive session history documentation to README_CN.md
- Added session history example in `examples/session_history/`
- Added implementation notes in IMPLEMENTATION_NOTES.md
- Added feature documentation in SESSION_HISTORY_FEATURE.md

### Technical Details

- **Path computation**: Automatic encoding of working directory (`/` → `-`)
- **Thread-safe**: Uses existing mutex patterns for concurrent access
- **Error handling**: Graceful handling of missing files and directories
- **No breaking changes**: Fully backward compatible with existing API

## [1.0.0] - 2026-01-22


### Initial Release

This is the first release of the Claude Agent SDK for Go, a complete port of the official Python Claude Agent SDK.

### Features

#### Core API
- **Query function**: One-shot queries with `Query(ctx, prompt, opts...)` returning message and error channels
- **QueryStream function**: Streaming queries with input channel support
- **ClaudeSDKClient**: Interactive client for bidirectional conversations
  - `Connect()` / `ConnectWithPrompt()` / `ConnectWithStream()`
  - `Query()` / `QueryStream()`
  - `ReceiveMessages()` / `ReceiveResponse()`
  - `Interrupt()` / `SetPermissionMode()` / `SetModel()` / `RewindFiles()`
  - `GetServerInfo()` / `Disconnect()`

#### Message Types
- `UserMessage` - User messages with content blocks
- `AssistantMessage` - Claude's responses with model info and error handling
- `SystemMessage` - System-level messages with subtype
- `ResultMessage` - Final result with cost, usage, and session info
- `StreamEvent` - Streaming events for partial updates

#### Content Blocks
- `TextBlock` - Text content
- `ThinkingBlock` - Extended thinking with signature
- `ToolUseBlock` - Tool invocation with ID, name, and input
- `ToolResultBlock` - Tool execution results

#### Configuration Options (30+)
- Model configuration: `WithModel()`, `WithFallbackModel()`
- Session control: `WithMaxTurns()`, `WithMaxBudgetUSD()`, `WithContinueConversation()`, `WithResume()`
- Tool configuration: `WithTools()`, `WithAllowedTools()`, `WithDisallowedTools()`
- System prompt: `WithSystemPrompt()`, `WithSystemPromptPreset()`
- Permission mode: `WithPermissionMode()`
- Environment: `WithWorkingDir()`, `WithCLIPath()`, `WithEnv()`
- MCP servers: `WithMCPServers()`
- Hooks: `WithHooks()`
- Permission callback: `WithCanUseTool()`
- Advanced: `WithBetas()`, `WithMaxThinkingTokens()`, `WithPartialMessages()`, `WithForkSession()`, `WithAgents()`, `WithSettingSources()`, `WithSandbox()`, `WithPlugins()`, `WithOutputFormat()`, `WithFileCheckpointing()`, `WithMaxBufferSize()`, `WithExtraArgs()`

#### MCP Server Support
- `MCPStdioServerConfig` - Subprocess-based MCP servers
- `MCPSSEServerConfig` - Server-Sent Events based servers
- `MCPHTTPServerConfig` - HTTP-based servers
- `MCPSDKServerConfig` - In-process SDK MCP servers
- `NewMCPServer()` - Create in-process MCP servers
- `NewTool()` / `NewTypedTool[T]()` - Define custom tools
- `TextResult()` / `ErrorResult()` / `ImageResult()` - Tool result helpers

#### Hook System
- Hook events: `PreToolUse`, `PostToolUse`, `UserPromptSubmit`, `Stop`, `SubagentStop`, `PreCompact`, `SessionStart`
- Typed hook inputs for each event
- Hook output helpers: `AllowHook()`, `BlockHook()`, `DenyTool()`, `AllowToolWithInput()`, `WithAdditionalContext()`
- Timeout support for hooks

#### Permission System
- `CanUseToolFunc` - Permission callback function type
- `ToolPermissionContext` - Context with permission suggestions
- `PermissionResultAllow` - Allow with optional input/permission updates
- `PermissionResultDeny` - Deny with message and optional interrupt
- `PermissionUpdate` - Permission modification helpers

#### Error Handling
- Sentinel errors: `ErrCLINotFound`, `ErrConnection`, `ErrProcess`, `ErrJSONDecode`, `ErrMessageParse`, `ErrNotConnected`, `ErrTimeout`
- Detailed error types with `errors.Is()` and `errors.As()` support
- `CLINotFoundError`, `ConnectionError`, `ProcessError`, `JSONDecodeError`, `MessageParseError`

### Examples

- `examples/quickstart/` - Simple one-shot query
- `examples/streaming/` - Interactive client with user input
- `examples/hooks/` - Hook usage for tool interception
- `examples/permissions/` - Custom permission handling
- `examples/mcp_calculator/` - In-process SDK MCP server with calculator tools
- `examples/mcp/` - External MCP server integration (context7)

### Documentation

- `README.md` - English documentation
- `README_CN.md` - Chinese documentation
- `CLAUDE.md` - Development workflow and codebase structure
- Package documentation in `sdk.go`

### Technical Details

- **Go version**: 1.21+
- **Concurrency model**: Channel-based with goroutines
- **Configuration pattern**: Functional options
- **Error handling**: Custom types with `errors.Is()`/`errors.As()` support
- **Logging**: `log/slog` integration
- **Transport**: Subprocess-based CLI communication

### Compatibility

This SDK is designed to be API-compatible with the Python Claude Agent SDK where Go language idioms allow:

| Python | Go |
|--------|-----|
| `async for msg in query()` | `for msg := range msgs` |
| `async with ClaudeSDKClient()` | `client.Connect()` / `defer client.Disconnect()` |
| `@tool` decorator | `NewTool()` function |
| `ClaudeAgentOptions` | Functional options pattern |
| `Literal` types | String constants |

### Known Differences from Python SDK

- Go uses channels instead of async iterators
- Go uses functional options instead of dataclass
- Go uses explicit `Connect()`/`Disconnect()` instead of context managers
- Go uses `NewTool()` instead of `@tool` decorator (language limitation)
- Type safety relies on string constants rather than `Literal` types

---

## Notes

This is an unofficial Go port of the [official Python Claude Agent SDK](https://github.com/anthropics/claude-agent-sdk-python) by Anthropic.
