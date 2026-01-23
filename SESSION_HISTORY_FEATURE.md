# Session History Feature

## Summary

Added comprehensive session history and subagents support to the Claude Agent SDK for Go. Users can now easily retrieve and display all sessions with their metadata and associated subagents.

## What's New

### Public API

Two new public methods added to `ClaudeSDKClient`:

#### 1. `TranscriptPath() string`
Returns the path to the current session's JSONL transcript file.

```go
client := claude.NewClaudeSDKClient()
client.Connect(ctx)

path := client.TranscriptPath()
// Returns: ~/.claude/projects/{encoded_cwd}/{session_id}.jsonl
```

#### 2. `GetSessionsIndex() ([]map[string]any, error)`
Returns all sessions with their metadata and subagents.

```go
sessions, err := client.GetSessionsIndex()
if err != nil {
    log.Fatal(err)
}

for _, session := range sessions {
    fmt.Printf("Session: %s\n", session["sessionId"])
    fmt.Printf("Summary: %s\n", session["summary"])
    fmt.Printf("Subagents: %v\n", session["subagents"])
}
```

### Session Entry Structure

Each session contains:

```go
{
    "sessionId":    string,           // Unique session ID
    "fullPath":     string,           // Path to transcript file
    "firstPrompt":  string,           // First user prompt
    "summary":      string,           // AI-generated summary
    "messageCount": int,              // Number of messages
    "created":      string,           // ISO 8601 timestamp
    "modified":     string,           // ISO 8601 timestamp
    "subagents": [
        {
            "agentId":  string,       // Agent ID
            "fullPath": string        // Path to agent transcript
        }
    ]
}
```

## Implementation Details

### Files Modified

1. **types.go**
   - Added `SubagentEntry` struct
   - Added `SessionEntry` struct

2. **internal/protocol/query.go**
   - Added internal types for session handling
   - Added `GetTranscriptPath()` method
   - Added `GetSessionsIndexPath()` method
   - Added `LoadSessionsIndex()` method
   - Added `ListAllSessions()` method
   - Added `listSessionSubagents()` helper method
   - Added `computeTranscriptPath()` helper function
   - Added necessary imports (os, filepath, strings)

3. **client.go**
   - Added `TranscriptPath()` public method
   - Added `GetSessionsIndex()` public method

### Files Created

1. **examples/session_history/main.go**
   - Complete example demonstrating session history retrieval
   - Shows how to list all sessions
   - Shows how to access subagents
   - Shows how to read transcript files

2. **examples/session_history/README.md**
   - Comprehensive documentation for the example
   - Usage instructions
   - Output examples

3. **IMPLEMENTATION_NOTES.md**
   - Detailed implementation notes
   - Data flow diagrams
   - Error handling information
   - Future enhancement suggestions

## How It Works

### Session Storage

Sessions are stored in `~/.claude/projects/{encoded_cwd}/`:

- `sessions-index.json` - Index of all sessions with metadata
- `{session_id}.jsonl` - Individual session transcript
- `{session_id}/subagents/agent-*.jsonl` - Subagent transcripts

### Path Computation

The SDK computes paths using:
1. `cwd` from CLI's system init message
2. Encode cwd by replacing "/" with "-"
3. Combine with session ID to form full path

Example:
```
cwd: /Users/yhy/Documents/Github/claude-agent-sdk-go
session_id: a0551b7b-19df-443b-b744-baff14dd30db

Encoded cwd: -Users-yhy-Documents-Github-claude-agent-sdk-go
Transcript path: ~/.claude/projects/-Users-yhy-Documents-Github-claude-agent-sdk-go/a0551b7b-19df-443b-b744-baff14dd30db.jsonl
```

### Subagent Discovery

For each session, the SDK:
1. Checks if `{session_id}/subagents/` directory exists
2. Scans for `agent-*.jsonl` files
3. Extracts agent ID from filename
4. Returns list of subagents with their paths

## Usage Example

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/yhy0/claude-agent-sdk-go"
)

func main() {
    ctx := context.Background()
    client := claude.NewClaudeSDKClient()

    if err := client.Connect(ctx); err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect()

    // Get current session transcript path
    transcriptPath := client.TranscriptPath()
    fmt.Printf("Current session: %s\n", transcriptPath)

    // Get all sessions
    sessions, err := client.GetSessionsIndex()
    if err != nil {
        log.Fatal(err)
    }

    // Display sessions
    for _, session := range sessions {
        fmt.Printf("\nSession: %s\n", session["sessionId"])
        fmt.Printf("Summary: %s\n", session["summary"])
        fmt.Printf("Messages: %d\n", session["messageCount"])

        // Display subagents
        subagents := session["subagents"].([]interface{})
        if len(subagents) > 0 {
            fmt.Printf("Subagents:\n")
            for _, sa := range subagents {
                agent := sa.(map[string]interface{})
                fmt.Printf("  - %s\n", agent["agentId"])
            }
        }
    }
}
```

## Key Features

✅ **Automatic Path Computation** - No manual path construction needed
✅ **Subagent Discovery** - Automatically finds and lists subagents
✅ **Metadata Access** - Get session summaries, timestamps, message counts
✅ **Thread-Safe** - Uses existing mutex patterns
✅ **Error Handling** - Graceful handling of missing files
✅ **No Breaking Changes** - Fully backward compatible

## Testing

All existing tests pass:
```bash
go test ./... -v
```

Run the example:
```bash
go run examples/session_history/main.go
```

## Backward Compatibility

✅ No breaking changes
✅ All existing APIs remain unchanged
✅ New methods are additions only
✅ Existing tests all pass

## Future Enhancements

Possible additions:
- Parse JSONL transcripts into structured messages
- Filter sessions by date/keywords
- Export sessions to different formats
- Search across transcripts
- Session merging/comparison
