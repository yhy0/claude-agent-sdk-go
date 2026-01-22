package claude

import "context"

// ToolPermissionContext provides context for tool permission callbacks.
type ToolPermissionContext struct {
	Suggestions []PermissionUpdate
}

// PermissionResult is the interface for permission callback results.
type PermissionResult interface {
	permissionBehavior() string
}

// PermissionResultAllow represents an allow decision.
type PermissionResultAllow struct {
	UpdatedInput       map[string]any
	UpdatedPermissions []PermissionUpdate
}

func (r PermissionResultAllow) permissionBehavior() string { return "allow" }

// PermissionResultDeny represents a deny decision.
type PermissionResultDeny struct {
	Message   string
	Interrupt bool
}

func (r PermissionResultDeny) permissionBehavior() string { return "deny" }

// Allow creates an allow result.
func Allow() PermissionResultAllow {
	return PermissionResultAllow{}
}

// AllowWithInput creates an allow result with modified input.
func AllowWithInput(input map[string]any) PermissionResultAllow {
	return PermissionResultAllow{UpdatedInput: input}
}

// AllowWithPermissions creates an allow result with permission updates.
func AllowWithPermissions(input map[string]any, permissions []PermissionUpdate) PermissionResultAllow {
	return PermissionResultAllow{
		UpdatedInput:       input,
		UpdatedPermissions: permissions,
	}
}

// Deny creates a deny result.
func Deny(message string) PermissionResultDeny {
	return PermissionResultDeny{Message: message}
}

// DenyAndInterrupt creates a deny result that also interrupts execution.
func DenyAndInterrupt(message string) PermissionResultDeny {
	return PermissionResultDeny{Message: message, Interrupt: true}
}

// CanUseToolFunc is the callback type for tool permission checks.
type CanUseToolFunc func(
	ctx context.Context,
	toolName string,
	input map[string]any,
	permCtx ToolPermissionContext,
) (PermissionResult, error)

// PermissionUpdateDestination represents where to apply permission updates.
type PermissionUpdateDestination string

const (
	DestinationUserSettings    PermissionUpdateDestination = "userSettings"
	DestinationProjectSettings PermissionUpdateDestination = "projectSettings"
	DestinationLocalSettings   PermissionUpdateDestination = "localSettings"
	DestinationSession         PermissionUpdateDestination = "session"
)

// PermissionBehavior represents the behavior for a permission rule.
type PermissionBehavior string

const (
	BehaviorAllow PermissionBehavior = "allow"
	BehaviorDeny  PermissionBehavior = "deny"
	BehaviorAsk   PermissionBehavior = "ask"
)

// PermissionRuleValue represents a permission rule.
type PermissionRuleValue struct {
	ToolName    string
	RuleContent string
}

// PermissionUpdate represents a permission update.
type PermissionUpdate struct {
	Type        string // "addRules", "replaceRules", "removeRules", "setMode", "addDirectories", "removeDirectories"
	Rules       []PermissionRuleValue
	Behavior    PermissionBehavior
	Mode        PermissionMode
	Directories []string
	Destination PermissionUpdateDestination
}

// ToMap converts PermissionUpdate to a map for JSON serialization.
func (p *PermissionUpdate) ToMap() map[string]any {
	result := map[string]any{
		"type": p.Type,
	}

	if p.Destination != "" {
		result["destination"] = string(p.Destination)
	}

	switch p.Type {
	case "addRules", "replaceRules", "removeRules":
		if len(p.Rules) > 0 {
			rules := make([]map[string]any, len(p.Rules))
			for i, rule := range p.Rules {
				rules[i] = map[string]any{
					"toolName":    rule.ToolName,
					"ruleContent": rule.RuleContent,
				}
			}
			result["rules"] = rules
		}
		if p.Behavior != "" {
			result["behavior"] = string(p.Behavior)
		}

	case "setMode":
		if p.Mode != "" {
			result["mode"] = string(p.Mode)
		}

	case "addDirectories", "removeDirectories":
		if len(p.Directories) > 0 {
			result["directories"] = p.Directories
		}
	}

	return result
}
