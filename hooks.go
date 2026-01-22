package claude

import "time"

// HookEvent represents the type of hook event.
type HookEvent string

const (
	HookEventPreToolUse       HookEvent = "PreToolUse"
	HookEventPostToolUse      HookEvent = "PostToolUse"
	HookEventUserPromptSubmit HookEvent = "UserPromptSubmit"
	HookEventStop             HookEvent = "Stop"
	HookEventSubagentStop     HookEvent = "SubagentStop"
	HookEventPreCompact       HookEvent = "PreCompact"
	HookEventSessionStart     HookEvent = "SessionStart"
)

// BaseHookInput contains common fields for all hook inputs.
type BaseHookInput struct {
	SessionID      string
	TranscriptPath string
	Cwd            string
	PermissionMode string
}

// PreToolUseInput is the input for PreToolUse hooks.
type PreToolUseInput struct {
	BaseHookInput
	ToolName  string
	ToolInput map[string]any
}

// PostToolUseInput is the input for PostToolUse hooks.
type PostToolUseInput struct {
	BaseHookInput
	ToolName     string
	ToolInput    map[string]any
	ToolResponse any
}

// UserPromptSubmitInput is the input for UserPromptSubmit hooks.
type UserPromptSubmitInput struct {
	BaseHookInput
	Prompt string
}

// StopInput is the input for Stop hooks.
type StopInput struct {
	BaseHookInput
	StopHookActive bool
}

// SubagentStopInput is the input for SubagentStop hooks.
type SubagentStopInput struct {
	BaseHookInput
	StopHookActive bool
}

// PreCompactInput is the input for PreCompact hooks.
type PreCompactInput struct {
	BaseHookInput
	Trigger            string // "manual" or "auto"
	CustomInstructions string
}

// SessionStartInput is the input for SessionStart hooks.
type SessionStartInput struct {
	BaseHookInput
}

// HookOutput represents the output from a hook callback.
type HookOutput struct {
	Continue       bool
	Decision       string // "block"
	Reason         string
	StopReason     string
	SuppressOutput bool
	HookSpecific   *HookSpecificOutput
}

// HookSpecificOutput contains event-specific output fields.
type HookSpecificOutput struct {
	// PreToolUse specific
	PermissionDecision       string // "allow", "deny", "ask"
	PermissionDecisionReason string
	UpdatedInput             map[string]any

	// PostToolUse / UserPromptSubmit specific
	AdditionalContext string
}

// AllowHook creates a hook output that allows continuation.
func AllowHook() *HookOutput {
	return &HookOutput{Continue: true}
}

// BlockHook creates a hook output that blocks execution.
func BlockHook(reason string) *HookOutput {
	return &HookOutput{
		Continue: false,
		Decision: "block",
		Reason:   reason,
	}
}

// AllowToolWithInput creates a hook output that allows with modified input.
func AllowToolWithInput(updatedInput map[string]any) *HookOutput {
	return &HookOutput{
		Continue: true,
		HookSpecific: &HookSpecificOutput{
			PermissionDecision: "allow",
			UpdatedInput:       updatedInput,
		},
	}
}

// DenyTool creates a hook output that denies tool execution.
func DenyTool(reason string) *HookOutput {
	return &HookOutput{
		Continue: true,
		HookSpecific: &HookSpecificOutput{
			PermissionDecision:       "deny",
			PermissionDecisionReason: reason,
		},
	}
}

// WithAdditionalContext creates a hook output with additional context.
func WithAdditionalContext(context string) *HookOutput {
	return &HookOutput{
		Continue: true,
		HookSpecific: &HookSpecificOutput{
			AdditionalContext: context,
		},
	}
}

// Hook handler function types
type (
	PreToolUseHandler       func(input PreToolUseInput, toolUseID string) (*HookOutput, error)
	PostToolUseHandler      func(input PostToolUseInput, toolUseID string) (*HookOutput, error)
	UserPromptSubmitHandler func(input UserPromptSubmitInput) (*HookOutput, error)
	StopHandler             func(input StopInput) (*HookOutput, error)
	SubagentStopHandler     func(input SubagentStopInput) (*HookOutput, error)
	PreCompactHandler       func(input PreCompactInput) (*HookOutput, error)
	SessionStartHandler     func(input SessionStartInput) (*HookOutput, error)
)

// PreToolUseHookMatcher matches and handles PreToolUse events.
type PreToolUseHookMatcher struct {
	Matcher string
	Handler PreToolUseHandler
	Timeout time.Duration
}

// PostToolUseHookMatcher matches and handles PostToolUse events.
type PostToolUseHookMatcher struct {
	Matcher string
	Handler PostToolUseHandler
	Timeout time.Duration
}

// UserPromptSubmitHookMatcher matches and handles UserPromptSubmit events.
type UserPromptSubmitHookMatcher struct {
	Matcher string
	Handler UserPromptSubmitHandler
	Timeout time.Duration
}

// StopHookMatcher matches and handles Stop events.
type StopHookMatcher struct {
	Matcher string
	Handler StopHandler
	Timeout time.Duration
}

// SubagentStopHookMatcher matches and handles SubagentStop events.
type SubagentStopHookMatcher struct {
	Matcher string
	Handler SubagentStopHandler
	Timeout time.Duration
}

// PreCompactHookMatcher matches and handles PreCompact events.
type PreCompactHookMatcher struct {
	Matcher string
	Handler PreCompactHandler
	Timeout time.Duration
}

// SessionStartHookMatcher matches and handles SessionStart events.
type SessionStartHookMatcher struct {
	Matcher string
	Handler SessionStartHandler
	Timeout time.Duration
}

// Hooks contains all hook configurations.
type Hooks struct {
	PreToolUse       []PreToolUseHookMatcher
	PostToolUse      []PostToolUseHookMatcher
	UserPromptSubmit []UserPromptSubmitHookMatcher
	Stop             []StopHookMatcher
	SubagentStop     []SubagentStopHookMatcher
	PreCompact       []PreCompactHookMatcher
	SessionStart     []SessionStartHookMatcher
}

// ToMap converts HookOutput to a map for JSON serialization.
func (h *HookOutput) ToMap() map[string]any {
	result := make(map[string]any)

	result["continue"] = h.Continue

	if h.Decision != "" {
		result["decision"] = h.Decision
	}
	if h.Reason != "" {
		result["reason"] = h.Reason
	}
	if h.StopReason != "" {
		result["stopReason"] = h.StopReason
	}
	if h.SuppressOutput {
		result["suppressOutput"] = h.SuppressOutput
	}

	if h.HookSpecific != nil {
		hookSpecific := make(map[string]any)

		if h.HookSpecific.PermissionDecision != "" {
			hookSpecific["permissionDecision"] = h.HookSpecific.PermissionDecision
		}
		if h.HookSpecific.PermissionDecisionReason != "" {
			hookSpecific["permissionDecisionReason"] = h.HookSpecific.PermissionDecisionReason
		}
		if h.HookSpecific.UpdatedInput != nil {
			hookSpecific["updatedInput"] = h.HookSpecific.UpdatedInput
		}
		if h.HookSpecific.AdditionalContext != "" {
			hookSpecific["additionalContext"] = h.HookSpecific.AdditionalContext
		}

		if len(hookSpecific) > 0 {
			result["hookSpecificOutput"] = hookSpecific
		}
	}

	return result
}
