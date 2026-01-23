# Session History Implementation Notes

## Overview

Added session history and subagents support to the Claude Agent SDK for Go. This allows users to retrieve and display all sessions and their associated metadata.

## Changes Made

### 1. New Types (types.go)

Added two new public types:

```go
// SubagentEntry represents a subagent in a session
type SubagentEntry struct {
    AgentID  string
    FullPath string
}

// SessionEntry represents a session in the sessions index
type SessionEntry struct {
    SessionID    string
    FullPath     string
    FirstPrompt  string
    Summary      string
    MessageCount int
    Created      string
    Modified     string
    Subagents    []SubagentEntry
}
```

### 2. Internal Protocol Methods (internal/protocol/query.go)

Added internal types and methods to handle session history:

#### Internal Types
- `internalSessionEntry`: Mirrors the structure in sessions-index.json
- `internalSessionsIndex`: Represents the complete sessions-index.json file
- `internalSubagentEntry`: Represents a subagent entry

#### Key Methods

**`GetTranscriptPath() string`**
- Returns the transcript path for the current session
- Computes path as: `~/.claude/projects/{encoded_cwd}/{session_id}.jsonl`
- Uses `cwd` and `session_id` from the CLI's system init message

**`GetSessionsIndexPath() string`**
- Returns the path to sessions-index.json
- Computes path as: `~/.claude/projects/{encoded_cwd}/sessions-index.json`

**`LoadSessionsIndex() ([]internalSessionEntry, error)`**
- Reads and parses the sessions-index.json file
- Returns all session entries

**`ListAllSessions() ([]any, error)`**
- Loads sessions from sessions-index.json
- For each session, discovers and lists subagents
- Returns sessions with subagents as map[string]any for public API

**`listSessionSubagents(sessionID string) ([]internalSubagentEntry, error)`**
- Lists all subagents for a given session
- Scans `{sessionId}/subagents/` directory
- Extracts agent ID from filename (e.g., "agent-a8869b3.jsonl" → "a8869b3")

**`computeTranscriptPath(cwd, sessionID string) string`**
- Helper function to compute transcript path
- Encodes cwd by replacing "/" with "-"
- Returns: `~/.claude/projects/{encoded_cwd}/{session_id}.jsonl`

### 3. Public Client Methods (client.go)

Added public methods to ClaudeSDKClient:

**`TranscriptPath() string`**
- Returns the transcript path for the current session
- Returns empty string if not connected

**`GetSessionsIndex() ([]map[string]any, error)`**
- Returns all sessions with their metadata and subagents
- Returns error if not connected

## Data Flow

### Session Path Computation

```
User specifies cwd (or uses current directory)
    ↓
cwd passed to transport as working directory
    ↓
CLI runs in that directory
    ↓
CLI returns cwd in system init message
    ↓
SDK stores cwd in initResult
    ↓
SDK computes transcript path:
  ~/.claude/projects/{cwd.replace('/', '-')}/{session_id}.jsonl
```

### Session Discovery

```
User calls GetSessionsIndex()
    ↓
SDK reads sessions-index.json from:
  ~/.claude/projects/{encoded_cwd}/sessions-index.json
    ↓
For each session entry:
  - Extract metadata (summary, firstPrompt, etc.)
  - Scan {sessionId}/subagents/ directory
  - List all agent-*.jsonl files
  - Extract agent IDs from filenames
    ↓
Return combined session + subagents data
```

## Path Encoding Rules

The `cwd` is encoded by replacing "/" with "-":

Examples:
- `/Users/yhy/Documents/Github/claude-agent-sdk-go` → `-Users-yhy-Documents-Github-claude-agent-sdk-go`
- `/home/user/project` → `-home-user-project`

This encoding is used consistently across:
- sessions-index.json location
- Individual session JSONL files
- Subagents directories

## Subagents Structure

Subagents are stored in a directory structure:

```
~/.claude/projects/{encoded_cwd}/{session_id}/subagents/
├── agent-a8869b3.jsonl
├── agent-a58614d.jsonl
└── agent-a01add7.jsonl
```

Each subagent file:
- Contains JSONL format transcript
- Has `isSidechain: true` in entries
- Has `agentId` field identifying the agent
- Belongs to the parent session

## Error Handling

- Returns empty string for paths if not connected
- Returns error if sessions-index.json cannot be read
- Returns empty subagents list if subagents directory doesn't exist
- Gracefully handles missing files

## Thread Safety

All methods use the existing `mu sync.RWMutex` in Query struct:
- Read operations use `RLock()`
- Write operations use `Lock()`
- Consistent with existing code patterns

## Testing Considerations

To test this functionality:

1. Create a session with Claude Code CLI
2. Optionally create subagents (using Task tool)
3. Call `GetSessionsIndex()` to retrieve all sessions
4. Verify session metadata matches expected values
5. Verify subagents are correctly discovered
6. Read transcript files and verify JSONL format

## Future Enhancements

Possible future additions:
- Parse JSONL transcript files into structured messages
- Filter sessions by date range or summary keywords
- Export sessions to different formats (CSV, JSON, etc.)
- Merge multiple sessions
- Search across all session transcripts
