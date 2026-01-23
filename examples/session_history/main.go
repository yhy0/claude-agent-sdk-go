package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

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

