// Example: hooks - Using hooks to intercept tool use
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
		cancel()
	}()

	// Define hooks
	hooks := &claude.Hooks{
		PreToolUse: []claude.PreToolUseHookMatcher{
			{
				Matcher: "Bash",
				Handler: func(input claude.PreToolUseInput, toolUseID string) (*claude.HookOutput, error) {
					command := ""
					if cmd, ok := input.ToolInput["command"].(string); ok {
						command = cmd
					}
					fmt.Printf("[Hook] About to run Bash command: %s\n", command)
					// Allow the tool to run
					return claude.AllowHook(), nil
				},
			},
			{
				Matcher: "Read",
				Handler: func(input claude.PreToolUseInput, toolUseID string) (*claude.HookOutput, error) {
					filePath := ""
					if fp, ok := input.ToolInput["file_path"].(string); ok {
						filePath = fp
					}
					fmt.Printf("[Hook] About to read file: %s\n", filePath)
					return claude.AllowHook(), nil
				},
			},
		},
		PostToolUse: []claude.PostToolUseHookMatcher{
			{
				Matcher: "*", // Match all tools
				Handler: func(input claude.PostToolUseInput, toolUseID string) (*claude.HookOutput, error) {
					fmt.Printf("[Hook] Tool %s completed\n", input.ToolName)
					return claude.AllowHook(), nil
				},
			},
		},
	}

	// Query with hooks
	prompt := "List the files in the current directory using ls command"

	fmt.Printf("Query: %s\n\n", prompt)

	msgs, errs := claude.Query(ctx, prompt,
		claude.WithHooks(hooks),
		claude.WithMaxTurns(3),
		claude.WithAllowedTools("Bash", "Read"),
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
					fmt.Printf("[Tool Use] %s\n", b.Name)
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
