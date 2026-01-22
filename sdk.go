// Package claude provides a Go SDK for interacting with Claude Code CLI.
//
// This package offers two main ways to interact with Claude:
//
// 1. Simple one-shot queries using the Query function:
//
//	msgs, errs := claude.Query(ctx, "What is 2+2?",
//	    claude.WithMaxTurns(5),
//	)
//	for msg := range msgs {
//	    switch m := msg.(type) {
//	    case *claude.AssistantMessage:
//	        for _, block := range m.Content {
//	            if text, ok := block.(*claude.TextBlock); ok {
//	                fmt.Println(text.Text)
//	            }
//	        }
//	    case *claude.ResultMessage:
//	        fmt.Printf("Done! Cost: $%.4f\n", *m.TotalCostUSD)
//	    }
//	}
//
// 2. Interactive sessions using ClaudeSDKClient:
//
//	client := claude.NewClaudeSDKClient(
//	    claude.WithSystemPrompt("You are a helpful assistant"),
//	)
//	if err := client.Connect(ctx); err != nil {
//	    log.Fatal(err)
//	}
//	defer client.Disconnect()
//
//	client.Query(ctx, "Hello!")
//	for msg := range client.ReceiveMessages() {
//	    // Handle messages...
//	}
//
// # Configuration
//
// Both Query and ClaudeSDKClient accept functional options for configuration:
//
//   - WithModel: Set the Claude model to use
//   - WithMaxTurns: Limit the number of conversation turns
//   - WithSystemPrompt: Set a custom system prompt
//   - WithAllowedTools: Specify which tools Claude can use
//   - WithPermissionMode: Set the permission mode
//   - WithMCPServers: Configure MCP servers
//   - WithHooks: Add hook callbacks for tool use events
//   - WithCanUseTool: Add a permission callback for tool use
//
// # Message Types
//
// The SDK provides typed message structures:
//
//   - UserMessage: Messages from the user
//   - AssistantMessage: Responses from Claude
//   - SystemMessage: System-level messages
//   - ResultMessage: Final result with cost and usage info
//   - StreamEvent: Streaming events for partial updates
//
// # MCP Support
//
// The SDK supports Model Context Protocol (MCP) servers:
//
//	server := claude.NewMCPServer("calculator")
//	server.AddTool(claude.NewTool(
//	    "add",
//	    "Add two numbers",
//	    map[string]any{
//	        "type": "object",
//	        "properties": map[string]any{
//	            "a": map[string]any{"type": "number"},
//	            "b": map[string]any{"type": "number"},
//	        },
//	    },
//	    func(ctx context.Context, args map[string]any) (*claude.ToolResult, error) {
//	        a := args["a"].(float64)
//	        b := args["b"].(float64)
//	        return claude.NewToolResult(a + b), nil
//	    },
//	))
//
//	msgs, errs := claude.Query(ctx, "What is 2+2?",
//	    claude.WithMCPServers(map[string]claude.MCPServerConfig{
//	        "calculator": claude.MCPSDKServerConfig{Instance: server},
//	    }),
//	)
//
// # Hooks
//
// Hooks allow you to intercept and modify tool use:
//
//	hooks := &claude.Hooks{
//	    PreToolUse: []claude.PreToolUseHookMatcher{{
//	        Matcher: "Bash",
//	        Handler: func(input claude.PreToolUseInput, toolUseID string) (*claude.HookOutput, error) {
//	            fmt.Printf("About to run: %s\n", input.ToolInput["command"])
//	            return claude.AllowHook(), nil
//	        },
//	    }},
//	}
//
//	msgs, errs := claude.Query(ctx, "List files",
//	    claude.WithHooks(hooks),
//	)
//
// # Permissions
//
// Custom permission handling for tool use:
//
//	canUseTool := func(ctx context.Context, toolName string, input map[string]any, permCtx claude.ToolPermissionContext) (claude.PermissionResult, error) {
//	    if toolName == "Bash" {
//	        return claude.PermissionResultDeny{
//	            Message: "Bash commands are not allowed",
//	        }, nil
//	    }
//	    return claude.PermissionResultAllow{}, nil
//	}
//
//	msgs, errs := claude.Query(ctx, "Run a command",
//	    claude.WithCanUseTool(canUseTool),
//	)
package claude

// Version is the SDK version.
const Version = "1.0.0"
