// Example: quickstart - Simple one-shot query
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

	// Simple query
	prompt := "What is the capital of France? Answer in one sentence."

	fmt.Printf("Sending query: %s\n\n", prompt)

	// Execute query with options
	msgs, errs := claude.Query(ctx, prompt,
		claude.WithMaxTurns(1),
		claude.WithPermissionMode(claude.PermissionModeDefault),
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
