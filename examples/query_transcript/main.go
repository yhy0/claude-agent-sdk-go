// Example: query_transcript - Get transcript path during a one-shot query using hooks
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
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

	// Use a mutex to safely capture transcript path from hook
	var mu sync.Mutex
	var transcriptPath string

	// Create hooks to capture transcript path during query
	hooks := &claude.Hooks{
		UserPromptSubmit: []claude.UserPromptSubmitHookMatcher{
			{
				Matcher: "*",
				Handler: func(input claude.UserPromptSubmitInput) (*claude.HookOutput, error) {
					// Capture the transcript path when user prompt is submitted
					mu.Lock()
					transcriptPath = input.TranscriptPath
					mu.Unlock()

					fmt.Printf("📝 Transcript Path: %s\n", input.TranscriptPath)
					fmt.Printf("📍 Session ID: %s\n", input.SessionID)
					fmt.Printf("📂 Working Directory: %s\n\n", input.Cwd)

					return &claude.HookOutput{Continue: true}, nil
				},
			},
		},
	}

	// Simple query
	prompt := "What is the capital of France? Answer in one sentence."

	fmt.Printf("Sending query: %s\n\n", prompt)

	// Execute query with hooks to capture transcript path
	msgs, errs := claude.Query(ctx, prompt,
		claude.WithMaxTurns(1),
		claude.WithPermissionMode(claude.PermissionModeDefault),
		claude.WithHooks(hooks),
	)

	// Process messages
	for msg := range msgs {
		switch m := msg.(type) {
		case *claude.AssistantMessage:
			for _, block := range m.Content {
				if text, ok := block.(*claude.TextBlock); ok {
					fmt.Printf("Claude: %s\n", text.Text)
				}
			}

		case *claude.ResultMessage:
			fmt.Println()
			if m.TotalCostUSD != nil {
				fmt.Printf("Cost: $%.6f\n", *m.TotalCostUSD)
			}
			fmt.Printf("Session ID: %s\n", m.SessionID)

			// Print the captured transcript path
			mu.Lock()
			if transcriptPath != "" {
				fmt.Printf("\n✅ Transcript saved to: %s\n", transcriptPath)
			}
			mu.Unlock()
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
