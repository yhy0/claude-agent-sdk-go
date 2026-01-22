// Example: streaming - Interactive streaming client
package main

import (
	"bufio"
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
		fmt.Println("\nInterrupted, shutting down...")
		cancel()
	}()

	// Create client with options
	client := claude.NewClaudeSDKClient(
		claude.WithSystemPrompt("You are a helpful assistant. Be concise in your responses."),
		claude.WithMaxTurns(10),
	)

	// Connect
	if err := client.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	fmt.Println("Connected to Claude. Type 'quit' to exit.")
	fmt.Println("---")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\nYou: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if strings.ToLower(input) == "quit" {
			break
		}

		// Send query
		if err := client.Query(ctx, input); err != nil {
			log.Printf("Query error: %v", err)
			continue
		}

		// Receive response
		fmt.Print("Claude: ")
		msgs, errs := client.ReceiveResponse(ctx)

		for msg := range msgs {
			switch m := msg.(type) {
			case *claude.AssistantMessage:
				for _, block := range m.Content {
					if text, ok := block.(*claude.TextBlock); ok {
						fmt.Print(text.Text)
					}
				}

			case *claude.ResultMessage:
				fmt.Println()
				if m.TotalCostUSD != nil {
					fmt.Printf("[Cost: $%.6f]\n", *m.TotalCostUSD)
				}
			}
		}

		// Check for errors
		select {
		case err := <-errs:
			if err != nil {
				log.Printf("Error: %v", err)
			}
		default:
		}
	}

	fmt.Println("Goodbye!")
}
