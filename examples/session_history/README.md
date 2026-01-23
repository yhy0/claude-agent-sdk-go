# Session History Example

This example demonstrates how to retrieve and display session history using the Claude Agent SDK for Go.

## Features

- **Get Current Session Transcript Path**: Retrieve the path to the current session's JSONL transcript file
- **List All Sessions**: Get all sessions with their metadata (summary, first prompt, message count, timestamps)
- **View Subagents**: See all subagents associated with each session
- **Read Transcript Files**: Access the raw JSONL transcript data for analysis

## How It Works

### Session Storage Structure

Sessions are stored in `~/.claude/projects/{encoded_cwd}/`:

```
~/.claude/projects/-Users-yhy-Documents-Github-claude-agent-sdk-go/
├── sessions-index.json                          # Index of all sessions
├── 98f2aa7b-91fa-421f-be4c-38c8ef77aad0.jsonl  # Session transcript
├── a0551b7b-19df-443b-b744-baff14dd30db.jsonl  # Another session
└── 98f2aa7b-91fa-421f-be4c-38c8ef77aad0/       # Session with subagents
    └── subagents/
        └── agent-a8869b3.jsonl                  # Subagent transcript
```

### Key Methods

#### `TranscriptPath() string`
Returns the path to the current session's JSONL transcript file.

```go
client := claude.NewClaudeSDKClient()
client.Connect(ctx)

transcriptPath := client.TranscriptPath()
// Returns: ~/.claude/projects/{encoded_cwd}/{session_id}.jsonl
```

#### `GetSessionsIndex() ([]map[string]any, error)`
Returns all sessions with their metadata and subagents.

```go
sessions, err := client.GetSessionsIndex()
for _, session := range sessions {
    sessionID := session["sessionId"].(string)
    summary := session["summary"].(string)
    subagents := session["subagents"].([]interface{})

    fmt.Printf("Session: %s\n", sessionID)
    fmt.Printf("Summary: %s\n", summary)
    fmt.Printf("Subagents: %d\n", len(subagents))
}
```

### Session Entry Structure

Each session entry contains:

```go
{
    "sessionId":    string,           // Unique session identifier
    "fullPath":     string,           // Full path to transcript file
    "firstPrompt":  string,           // First user prompt in session
    "summary":      string,           // AI-generated session summary
    "messageCount": int,              // Number of messages in session
    "created":      string,           // ISO 8601 creation timestamp
    "modified":     string,           // ISO 8601 modification timestamp
    "subagents": [
        {
            "agentId":  string,       // Subagent identifier
            "fullPath": string        // Path to subagent transcript
        }
    ]
}
```

### Transcript File Format

Transcript files are in JSONL format (JSON Lines), where each line is a separate JSON object:

```jsonl
{"type":"user","message":{"role":"user","content":"Hello"},"sessionId":"...","uuid":"..."}
{"type":"assistant","message":{"role":"assistant","content":"Hi!"},"sessionId":"...","uuid":"..."}
{"type":"result","sessionId":"...","numTurns":1}
```

## Usage

Run the example:

```bash
go run examples/session_history/main.go
```

## Output Example

```
Current session transcript path: /Users/yhy/.claude/projects/-Users-yhy-Documents-Github-claude-agent-sdk-go/a0551b7b-19df-443b-b744-baff14dd30db.jsonl

Found 15 sessions:

[1] Session: 98f2aa7b-91fa-421f-be4c-38c8ef77aad0
    Summary: Go Context Cancellation Documentation Lookup Summary
    First Prompt: Search the Go SDK codebase...
    Message Count: 15
    Created: 2026-01-23T07:36:21.672Z
    Modified: 2026-01-23T07:46:15.560Z
    Subagents (1):
      - Agent ID: a8869b3
        Path: /Users/yhy/.claude/projects/-Users-yhy-Documents-Github-claude-agent-sdk-go/98f2aa7b-91fa-421f-be4c-38c8ef77aad0/subagents/agent-a8869b3.jsonl

[2] Session: a0551b7b-19df-443b-b744-baff14dd30db
    Summary: Claude SDK Go Project Introduction and Assistance Offer
    First Prompt: Reply with just: hi
    Message Count: 2
    Created: 2026-01-23T07:47:32.469Z
    Modified: 2026-01-23T07:47:36.374Z
```

## Use Cases

1. **Session Management UI**: Display all sessions in a web interface
2. **Session Analysis**: Analyze conversation patterns across sessions
3. **Audit Trail**: Track all interactions for compliance
4. **Session Export**: Export sessions to other formats
5. **Conversation Search**: Search through session transcripts
