// Example: mcp - Using external MCP server (context7)
//
// This example demonstrates how to use an external MCP server with the SDK.
// It connects to the context7 MCP server which provides documentation lookup.
//
// Prerequisites:
//   - The context7 MCP server will be started automatically via npx
//
// MCP Server Types Supported:
//   - MCPStdioServerConfig: Subprocess-based server (used in this example)
//   - MCPSSEServerConfig: Server-Sent Events based server
//   - MCPHTTPServerConfig: HTTP-based server
//   - MCPSDKServerConfig: In-process SDK server (see mcp_calculator example)
//
// NOTE: External MCP servers (stdio/sse/http) can use Query() (non-streaming mode)
// because the CLI communicates directly with the subprocess to discover tools.
// In contrast, SDK MCP servers (MCPSDKServerConfig) require ClaudeSDKClient
// (streaming mode) because tool discovery happens through the control protocol.
package main

import (
	"context"
	"fmt"
	"log"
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

	// Configure external MCP server (context7 for documentation lookup)
	// context7 provides up-to-date documentation for libraries
	mcpServers := map[string]claude.MCPServerConfig{
		"context7": claude.MCPStdioServerConfig{
			Command: "npx",
			Args:    []string{"-y", "@upstash/context7-mcp"},
		},
	}

	// Query using the context7 MCP server
	// The server provides tools like:
	// - resolve-library-id: Find library IDs for documentation
	// - query-docs: Query documentation for a library
	prompt := `Use the context7 MCP server to look up the Go standard library documentation.
First, resolve the library ID for "golang standard library", then query the docs about "how to use context.Context for cancellation".
Summarize what you find.`

	fmt.Println("Query:", prompt)
	fmt.Println()

	msgs, errs := claude.Query(ctx, prompt,
		claude.WithMCPServers(mcpServers),
		claude.WithMaxTurns(10),
		claude.WithAllowedTools(
			"mcp__context7__resolve-library-id",
			"mcp__context7__query-docs",
		),
	)

	// Process messages
	for msg := range msgs {
		switch m := msg.(type) {
		case *claude.AssistantMessage:
			for _, block := range m.Content {
				switch b := block.(type) {
				case *claude.TextBlock:
					fmt.Printf("Claude: %s\n", b.Text)
				case *claude.ToolUseBlock:
					fmt.Printf("\n[Tool Use] %s\n", b.Name)
					if b.Input != nil {
						if query, ok := b.Input["query"].(string); ok {
							fmt.Printf("  Query: %s\n", query)
						}
						if libName, ok := b.Input["libraryName"].(string); ok {
							fmt.Printf("  Library: %s\n", libName)
						}
						if libID, ok := b.Input["libraryId"].(string); ok {
							fmt.Printf("  Library ID: %s\n", libID)
						}
					}
					fmt.Println()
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

	// Check for errors
	select {
	case err := <-errs:
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
	default:
	}
}
