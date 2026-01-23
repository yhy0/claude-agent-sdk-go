// Package claude provides a Go SDK for interacting with Claude Code.
package claude

// Message is the interface for all message types returned by Claude.
type Message interface {
	messageType() string
}

// ContentBlock is the interface for content blocks within messages.
type ContentBlock interface {
	blockType() string
}

// AssistantMessageError represents error types in assistant messages.
type AssistantMessageError string

const (
	AssistantMessageErrorAuthenticationFailed AssistantMessageError = "authentication_failed"
	AssistantMessageErrorBillingError         AssistantMessageError = "billing_error"
	AssistantMessageErrorRateLimit            AssistantMessageError = "rate_limit"
	AssistantMessageErrorInvalidRequest       AssistantMessageError = "invalid_request"
	AssistantMessageErrorServerError          AssistantMessageError = "server_error"
	AssistantMessageErrorUnknown              AssistantMessageError = "unknown"
)

// UserMessage represents a user message.
type UserMessage struct {
	Content         []ContentBlock
	UUID            string
	ParentToolUseID string
}

func (m *UserMessage) messageType() string { return "user" }

// AssistantMessage represents Claude's response.
type AssistantMessage struct {
	Content         []ContentBlock
	Model           string
	ParentToolUseID string
	Error           AssistantMessageError
}

func (m *AssistantMessage) messageType() string { return "assistant" }

// SystemMessage represents a system message with metadata.
type SystemMessage struct {
	Subtype string
	Data    map[string]any
}

func (m *SystemMessage) messageType() string { return "system" }

// ResultMessage represents a result message with cost and usage information.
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

func (m *ResultMessage) messageType() string { return "result" }

// StreamEvent represents a stream event for partial message updates.
type StreamEvent struct {
	UUID            string
	SessionID       string
	Event           map[string]any
	ParentToolUseID string
}

func (m *StreamEvent) messageType() string { return "stream_event" }

// TextBlock represents a text content block.
type TextBlock struct {
	Text string
}

func (b *TextBlock) blockType() string { return "text" }

// ThinkingBlock represents a thinking content block.
type ThinkingBlock struct {
	Thinking  string
	Signature string
}

func (b *ThinkingBlock) blockType() string { return "thinking" }

// ToolUseBlock represents a tool use content block.
type ToolUseBlock struct {
	ID    string
	Name  string
	Input map[string]any
}

func (b *ToolUseBlock) blockType() string { return "tool_use" }

// ToolResultBlock represents a tool result content block.
type ToolResultBlock struct {
	ToolUseID string
	Content   any  // string or []map[string]any
	IsError   bool
}

func (b *ToolResultBlock) blockType() string { return "tool_result" }

// AgentDefinition represents an agent definition configuration.
type AgentDefinition struct {
	Description string
	Prompt      string
	Tools       []string
	Model       string // "sonnet", "opus", "haiku", "inherit"
}

// SettingSource represents the source of settings.
type SettingSource string

const (
	SettingSourceUser    SettingSource = "user"
	SettingSourceProject SettingSource = "project"
	SettingSourceLocal   SettingSource = "local"
)

// SdkBeta represents SDK beta features.
type SdkBeta string

const (
	SdkBetaContext1M SdkBeta = "context-1m-2025-08-07"
)

// PluginConfig represents SDK plugin configuration.
type PluginConfig struct {
	Type string // "local"
	Path string
}

// SandboxNetworkConfig represents network configuration for sandbox.
type SandboxNetworkConfig struct {
	AllowUnixSockets    []string
	AllowAllUnixSockets bool
	AllowLocalBinding   bool
	HTTPProxyPort       int
	SOCKSProxyPort      int
}

// SandboxIgnoreViolations represents violations to ignore in sandbox.
type SandboxIgnoreViolations struct {
	File    []string
	Network []string
}

// SandboxSettings represents sandbox settings configuration.
type SandboxSettings struct {
	Enabled                   bool
	AutoAllowBashIfSandboxed  bool
	ExcludedCommands          []string
	AllowUnsandboxedCommands  bool
	Network                   *SandboxNetworkConfig
	IgnoreViolations          *SandboxIgnoreViolations
	EnableWeakerNestedSandbox bool
}

// SystemPromptPreset represents a system prompt preset configuration.
type SystemPromptPreset struct {
	Type   string // "preset"
	Preset string // "claude_code"
	Append string
}

// ToolsPreset represents a tools preset configuration.
type ToolsPreset struct {
	Type   string // "preset"
	Preset string // "claude_code"
}

// UserInput represents a user input message for streaming.
type UserInput struct {
	Type            string         `json:"type"`
	Message         UserInputMsg   `json:"message"`
	ParentToolUseID string         `json:"parent_tool_use_id,omitempty"`
	SessionID       string         `json:"session_id,omitempty"`
}

// UserInputMsg represents the message content in UserInput.
type UserInputMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// NewUserInput creates a new UserInput message.
func NewUserInput(content string, sessionID string) UserInput {
	return UserInput{
		Type: "user",
		Message: UserInputMsg{
			Role:    "user",
			Content: content,
		},
		SessionID: sessionID,
	}
}

// SubagentEntry represents a subagent in a session.
type SubagentEntry struct {
	AgentID  string
	FullPath string
}

// SessionEntry represents a session in the sessions index.
type SessionEntry struct {
	SessionID    string
	FullPath     string
	FirstPrompt  string
	Summary      string
	MessageCount int
	Created      string
	Modified     string
	Subagents    []SubagentEntry
}
