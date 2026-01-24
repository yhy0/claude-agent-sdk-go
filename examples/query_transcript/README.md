# Query Transcript Example

This example demonstrates how to capture the transcript path during a one-shot query using hooks.

## Features

- **One-Shot Query**: Simple `Query()` call without needing to manage client lifecycle
- **Capture Transcript Path**: Get the JSONL transcript path via `UserPromptSubmit` hook
- **Session Information**: Access session ID and working directory during query execution

## How It Works

Unlike the `session_history` example which requires `Connect()` and waiting for initialization, this example uses hooks to capture the transcript path directly during the query execution.

### Key Concept

The `UserPromptSubmit` hook is called when the user prompt is submitted, and at that point the `TranscriptPath` is already available in the hook input:

```go
hooks := &claude.Hooks{
    UserPromptSubmit: []claude.HookMatcher{
        {
            Matcher: "*",
            Handler: func(input claude.UserPromptSubmitInput, toolUseID string) (*claude.HookOutput, error) {
                // TranscriptPath is available here!
                transcriptPath := input.TranscriptPath
                sessionID := input.SessionID
                cwd := input.Cwd

                return &claude.HookOutput{Continue: true}, nil
            },
        },
    },
}

msgs, errs := claude.Query(ctx, prompt,
    claude.WithHooks(hooks),
)
```

## Usage

Run the example:

```bash
go run examples/query_transcript/main.go
```

## Output Example

```
Sending query: What is the capital of France? Answer in one sentence.

📝 Transcript Path: /Users/yhy/.claude/projects/-Users-yhy-Documents-Github-claude-agent-sdk-go/a0551b7b-19df-443b-b744-baff14dd30db.jsonl
📍 Session ID: a0551b7b-19df-443b-b744-baff14dd30db
📂 Working Directory: /Users/yhy/Documents/Github/claude-agent-sdk-go

Claude: The capital of France is Paris.

Cost: $0.046581
Session ID: a0551b7b-19df-443b-b744-baff14dd30db

✅ Transcript saved to: /Users/yhy/.claude/projects/-Users-yhy-Documents-Github-claude-agent-sdk-go/a0551b7b-19df-443b-b744-baff14dd30db.jsonl
```

## Advantages Over session_history Example

1. **Simpler**: No need to manage client connection lifecycle
2. **Faster**: No waiting for initialization
3. **Direct**: Transcript path is available immediately when needed
4. **Flexible**: Can be used with any `Query()` call

## Use Cases

1. **Logging**: Automatically log the transcript path for each query
2. **Archiving**: Save transcript paths for later analysis
3. **Debugging**: Track which transcript file corresponds to which query
4. **Integration**: Pass transcript path to other systems for processing
