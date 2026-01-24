package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/yhy0/claude-agent-sdk-go"
)

func main() {
	ctx := context.Background()

	// Create a client
	client := claude.NewClaudeSDKClient()

	// Connect to Claude Code
	if err := client.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Disconnect()

	// NOTE: In streaming mode, Claude Code CLI does not emit the `system/init` message
	// until the first user request is sent. Send a small test prompt so we get a
	// real session_id and transcript path.
	queryCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if err := client.Query(queryCtx, "This is a test prompt for the session_history example. Reply with 'ok'."); err != nil {
		log.Fatalf("Failed to send test prompt: %v", err)
	}

	// Drain messages until we get a ResultMessage.
	msgs, errs := client.ReceiveResponse(queryCtx)
	for range msgs {
		// No-op; we just need to advance the stream.
	}
	for err := range errs {
		if err != nil {
			log.Fatalf("Failed to receive test prompt response: %v", err)
		}
	}

	// Wait for initialization to ensure session info is available
	// The system init message is captured asynchronously, so we need to wait
	if err := waitForInitialization(client, ctx, 5*time.Second); err != nil {
		log.Fatalf("Failed to initialize: %v", err)
	}

	// Get the current session's transcript path
	transcriptPath := client.TranscriptPath()
	fmt.Printf("Current session transcript path: %s\n\n", transcriptPath)

	// Get all sessions with their metadata and subagents
	sessions, err := client.GetSessionsIndex()
	if err != nil {
		log.Fatalf("Failed to get sessions index: %v", err)
	}

	fmt.Printf("Found %d sessions:\n\n", len(sessions))

	for i, session := range sessions {
		sessionID := session["sessionId"].(string)
		summary := session["summary"].(string)
		firstPrompt := session["firstPrompt"].(string)
		messageCount := session["messageCount"].(float64)
		created := session["created"].(string)
		modified := session["modified"].(string)
		subagents := session["subagents"].([]interface{})

		fmt.Printf("[%d] Session: %s\n", i+1, sessionID)
		fmt.Printf("    Summary: %s\n", summary)
		fmt.Printf("    First Prompt: %s\n", firstPrompt)
		fmt.Printf("    Message Count: %d\n", int(messageCount))
		fmt.Printf("    Created: %s\n", created)
		fmt.Printf("    Modified: %s\n", modified)

		if len(subagents) > 0 {
			fmt.Printf("    Subagents (%d):\n", len(subagents))
			for _, sa := range subagents {
				subagent := sa.(map[string]interface{})
				agentID := subagent["agentId"].(string)
				fullPath := subagent["fullPath"].(string)
				fmt.Printf("      - Agent ID: %s\n", agentID)
				fmt.Printf("        Path: %s\n", fullPath)
			}
		}
		fmt.Println()
	}

	// Example: Read the current session's transcript
	if transcriptPath != "" {
		fmt.Println("Reading current session transcript...")
		data, err := os.ReadFile(transcriptPath)
		if err != nil {
			fmt.Printf("Note: Could not read transcript file: %v\n", err)
		} else {
			// Count lines in JSONL file
			lines := strings.Count(string(data), "\n")

			// Try to parse first line as example
			scanner := bufio.NewScanner(strings.NewReader(string(data)))
			var firstEntry map[string]interface{}
			if scanner.Scan() {
				if err := json.Unmarshal(scanner.Bytes(), &firstEntry); err == nil {
					fmt.Printf("Transcript file has %d lines\n", lines)
					fmt.Printf("First entry type: %v\n", firstEntry["type"])
				}
			}
		}
	}
}

// waitForInitialization waits for the client to be initialized with session info.
// This is necessary because the system init message is captured asynchronously.
func waitForInitialization(client *claude.ClaudeSDKClient, ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		// Check if we have server info (which means initialization is complete)
		if info := client.GetServerInfo(); info != nil {
			if cwd, ok := info["cwd"].(string); ok && cwd != "" {
				if sessionID, ok := info["session_id"].(string); ok && sessionID != "" {
					return nil
				}
			}
		}

		select {
		case <-ticker.C:
			if time.Now().After(deadline) {
				return fmt.Errorf("initialization timeout: session info not available")
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
