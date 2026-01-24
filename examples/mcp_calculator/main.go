// Example: mcp_calculator - Using in-process SDK MCP server with custom tools
//
// This example demonstrates how to create an in-process MCP server with custom
// tools that Claude can discover and use automatically.
//
// IMPORTANT: SDK MCP servers (MCPSDKServerConfig) require streaming mode because
// tool discovery happens through the bidirectional control protocol. The CLI sends
// "tools/list" requests via the control protocol, and the SDK responds with the
// available tools. This is different from external MCP servers (stdio/sse/http)
// where the CLI communicates directly with the subprocess.
//
// Use ClaudeSDKClient (streaming) for SDK MCP servers, not Query (non-streaming).
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"syscall"

	claude "github.com/yhy0/claude-agent-sdk-go"
)

func main() {
	// Create a context that cancels on interrupt
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nInterrupted, shutting down...")
		cancel()
	}()

	// Define calculator tools
	addTool := claude.NewTool(
		"add",
		"Add two numbers together",
		map[string]any{
			"type": "object",
			"properties": map[string]any{
				"a": map[string]any{
					"type":        "number",
					"description": "First number",
				},
				"b": map[string]any{
					"type":        "number",
					"description": "Second number",
				},
			},
			"required": []string{"a", "b"},
		},
		func(args map[string]any) (*claude.ToolResult, error) {
			a := args["a"].(float64)
			b := args["b"].(float64)
			result := a + b
			fmt.Printf("[Calculator] %v + %v = %v\n", a, b, result)
			return claude.TextResult(fmt.Sprintf("%v", result)), nil
		},
	)

	subtractTool := claude.NewTool(
		"subtract",
		"Subtract second number from first",
		map[string]any{
			"type": "object",
			"properties": map[string]any{
				"a": map[string]any{
					"type":        "number",
					"description": "First number",
				},
				"b": map[string]any{
					"type":        "number",
					"description": "Second number to subtract",
				},
			},
			"required": []string{"a", "b"},
		},
		func(args map[string]any) (*claude.ToolResult, error) {
			a := args["a"].(float64)
			b := args["b"].(float64)
			result := a - b
			fmt.Printf("[Calculator] %v - %v = %v\n", a, b, result)
			return claude.TextResult(fmt.Sprintf("%v", result)), nil
		},
	)

	multiplyTool := claude.NewTool(
		"multiply",
		"Multiply two numbers",
		map[string]any{
			"type": "object",
			"properties": map[string]any{
				"a": map[string]any{
					"type":        "number",
					"description": "First number",
				},
				"b": map[string]any{
					"type":        "number",
					"description": "Second number",
				},
			},
			"required": []string{"a", "b"},
		},
		func(args map[string]any) (*claude.ToolResult, error) {
			a := args["a"].(float64)
			b := args["b"].(float64)
			result := a * b
			fmt.Printf("[Calculator] %v * %v = %v\n", a, b, result)
			return claude.TextResult(fmt.Sprintf("%v", result)), nil
		},
	)

	divideTool := claude.NewTool(
		"divide",
		"Divide first number by second",
		map[string]any{
			"type": "object",
			"properties": map[string]any{
				"a": map[string]any{
					"type":        "number",
					"description": "Dividend",
				},
				"b": map[string]any{
					"type":        "number",
					"description": "Divisor",
				},
			},
			"required": []string{"a", "b"},
		},
		func(args map[string]any) (*claude.ToolResult, error) {
			a := args["a"].(float64)
			b := args["b"].(float64)
			if b == 0 {
				return claude.ErrorResult("division by zero"), nil
			}
			result := a / b
			fmt.Printf("[Calculator] %v / %v = %v\n", a, b, result)
			return claude.TextResult(fmt.Sprintf("%v", result)), nil
		},
	)

	sqrtTool := claude.NewTool(
		"sqrt",
		"Calculate square root of a number",
		map[string]any{
			"type": "object",
			"properties": map[string]any{
				"n": map[string]any{
					"type":        "number",
					"description": "Number to calculate square root of",
				},
			},
			"required": []string{"n"},
		},
		func(args map[string]any) (*claude.ToolResult, error) {
			n := args["n"].(float64)
			if n < 0 {
				return claude.ErrorResult("cannot calculate square root of negative number"), nil
			}
			result := math.Sqrt(n)
			fmt.Printf("[Calculator] sqrt(%v) = %v\n", n, result)
			return claude.TextResult(fmt.Sprintf("%v", result)), nil
		},
	)

	// Create MCP server with all tools
	server := claude.NewMCPServer("calculator",
		claude.WithMCPTools(addTool, subtractTool, multiplyTool, divideTool, sqrtTool),
	)

	// Create client with MCP server
	// SDK MCP servers require streaming mode (ClaudeSDKClient) for tool discovery
	client := claude.NewClaudeSDKClient(
		claude.WithMCPServers(map[string]claude.MCPServerConfig{
			"calculator": server.ToConfig(),
		}),
		claude.WithMaxTurns(10),
		// Allow the calculator tools (format: mcp__<server-name>__<tool-name>)
		claude.WithAllowedTools(
			"mcp__calculator__add",
			"mcp__calculator__subtract",
			"mcp__calculator__multiply",
			"mcp__calculator__divide",
			"mcp__calculator__sqrt",
		),
	)

	// Connect to Claude
	if err := client.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// Send query
	prompt := "Calculate (15 + 7) * 3, then find the square root of the result. You MUST use the calculator tools."
	fmt.Printf("Query: %s\n\n", prompt)

	if err := client.Query(ctx, prompt); err != nil {
		log.Fatalf("Failed to send query: %v", err)
	}

	// Process messages
	for msg := range client.ReceiveMessages() {
		switch m := msg.(type) {
		case *claude.AssistantMessage:
			for _, block := range m.Content {
				switch b := block.(type) {
				case *claude.TextBlock:
					fmt.Printf("Claude: %s\n", b.Text)
				case *claude.ToolUseBlock:
					fmt.Printf("\n[Tool Use] %s(%v)\n", b.Name, b.Input)
				}
			}

		case *claude.UserMessage:
			// Tool results come back as user messages
			for _, block := range m.Content {
				if tr, ok := block.(*claude.ToolResultBlock); ok {
					if tr.IsError {
						fmt.Printf("[Tool Error] %v\n", tr.Content)
					}
				}
			}

		case *claude.ResultMessage:
			fmt.Println()
			fmt.Println("---")
			if m.TotalCostUSD != nil {
				fmt.Printf("Cost: $%.6f\n", *m.TotalCostUSD)
			}
			fmt.Printf("Session ID: %s\n", m.SessionID)
			fmt.Printf("Turns: %d\n", m.NumTurns)
		}
	}
}
