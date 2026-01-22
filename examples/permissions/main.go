// Example: permissions - Custom permission handling for tool use
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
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
		cancel()
	}()

	// Define a custom permission callback
	canUseTool := func(ctx context.Context, toolName string, input map[string]any, permCtx claude.ToolPermissionContext) (claude.PermissionResult, error) {
		fmt.Printf("[Permission Check] Tool: %s\n", toolName)

		// Block dangerous commands
		if toolName == "Bash" {
			if cmd, ok := input["command"].(string); ok {
				// Block rm commands
				if strings.Contains(cmd, "rm ") || strings.Contains(cmd, "rm\t") {
					fmt.Println("[Permission] DENIED: rm commands are not allowed")
					return claude.PermissionResultDeny{
						Message: "rm commands are not allowed for safety",
					}, nil
				}

				// Block sudo commands
				if strings.HasPrefix(cmd, "sudo ") {
					fmt.Println("[Permission] DENIED: sudo commands are not allowed")
					return claude.PermissionResultDeny{
						Message: "sudo commands are not allowed",
					}, nil
				}
			}
		}

		// Block writing to sensitive paths
		if toolName == "Write" || toolName == "Edit" {
			if path, ok := input["file_path"].(string); ok {
				if strings.HasPrefix(path, "/etc/") || strings.HasPrefix(path, "/usr/") {
					fmt.Printf("[Permission] DENIED: Cannot write to system path: %s\n", path)
					return claude.PermissionResultDeny{
						Message: fmt.Sprintf("Cannot write to system path: %s", path),
					}, nil
				}
			}
		}

		fmt.Println("[Permission] ALLOWED")
		return claude.PermissionResultAllow{}, nil
	}

	// Query with custom permissions
	prompt := "Try to run 'ls -la' and then 'rm -rf /tmp/test'"

	fmt.Printf("Query: %s\n\n", prompt)

	msgs, errs := claude.Query(ctx, prompt,
		claude.WithCanUseTool(canUseTool),
		claude.WithMaxTurns(5),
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
					fmt.Printf("[Tool Use] %s: %v\n", b.Name, b.Input)
				}
			}

		case *claude.ResultMessage:
			fmt.Println()
			if m.TotalCostUSD != nil {
				fmt.Printf("Cost: $%.6f\n", *m.TotalCostUSD)
			}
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
