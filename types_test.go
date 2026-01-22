package claude

import (
	"testing"
)

func TestMessageTypes(t *testing.T) {
	tests := []struct {
		name     string
		msg      Message
		expected string
	}{
		{"UserMessage", &UserMessage{}, "user"},
		{"AssistantMessage", &AssistantMessage{}, "assistant"},
		{"SystemMessage", &SystemMessage{}, "system"},
		{"ResultMessage", &ResultMessage{}, "result"},
		{"StreamEvent", &StreamEvent{}, "stream_event"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.msg.messageType(); got != tt.expected {
				t.Errorf("messageType() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestContentBlockTypes(t *testing.T) {
	tests := []struct {
		name     string
		block    ContentBlock
		expected string
	}{
		{"TextBlock", &TextBlock{}, "text"},
		{"ThinkingBlock", &ThinkingBlock{}, "thinking"},
		{"ToolUseBlock", &ToolUseBlock{}, "tool_use"},
		{"ToolResultBlock", &ToolResultBlock{}, "tool_result"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.block.blockType(); got != tt.expected {
				t.Errorf("blockType() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestUserMessage(t *testing.T) {
	msg := &UserMessage{
		Content: []ContentBlock{
			&TextBlock{Text: "Hello"},
		},
		UUID:            "test-uuid",
		ParentToolUseID: "parent-id",
	}

	if len(msg.Content) != 1 {
		t.Errorf("Content length = %d, want 1", len(msg.Content))
	}

	if msg.UUID != "test-uuid" {
		t.Errorf("UUID = %s, want test-uuid", msg.UUID)
	}

	if msg.ParentToolUseID != "parent-id" {
		t.Errorf("ParentToolUseID = %s, want parent-id", msg.ParentToolUseID)
	}
}

func TestAssistantMessage(t *testing.T) {
	msg := &AssistantMessage{
		Content: []ContentBlock{
			&TextBlock{Text: "Response"},
			&ToolUseBlock{
				ID:    "tool-1",
				Name:  "Bash",
				Input: map[string]any{"command": "ls"},
			},
		},
		Model: "claude-3-opus",
		Error: AssistantMessageErrorRateLimit,
	}

	if len(msg.Content) != 2 {
		t.Errorf("Content length = %d, want 2", len(msg.Content))
	}

	if msg.Model != "claude-3-opus" {
		t.Errorf("Model = %s, want claude-3-opus", msg.Model)
	}

	if msg.Error != AssistantMessageErrorRateLimit {
		t.Errorf("Error = %s, want rate_limit", msg.Error)
	}
}

func TestResultMessage(t *testing.T) {
	cost := 0.001
	msg := &ResultMessage{
		Subtype:       "success",
		DurationMS:    1000,
		DurationAPIMS: 500,
		IsError:       false,
		NumTurns:      3,
		SessionID:     "session-123",
		TotalCostUSD:  &cost,
		Result:        "Done",
	}

	if msg.Subtype != "success" {
		t.Errorf("Subtype = %s, want success", msg.Subtype)
	}

	if msg.DurationMS != 1000 {
		t.Errorf("DurationMS = %d, want 1000", msg.DurationMS)
	}

	if msg.TotalCostUSD == nil || *msg.TotalCostUSD != 0.001 {
		t.Errorf("TotalCostUSD = %v, want 0.001", msg.TotalCostUSD)
	}
}

func TestTextBlock(t *testing.T) {
	block := &TextBlock{Text: "Hello, World!"}

	if block.Text != "Hello, World!" {
		t.Errorf("Text = %s, want Hello, World!", block.Text)
	}
}

func TestThinkingBlock(t *testing.T) {
	block := &ThinkingBlock{
		Thinking:  "Let me think...",
		Signature: "sig123",
	}

	if block.Thinking != "Let me think..." {
		t.Errorf("Thinking = %s, want Let me think...", block.Thinking)
	}

	if block.Signature != "sig123" {
		t.Errorf("Signature = %s, want sig123", block.Signature)
	}
}

func TestToolUseBlock(t *testing.T) {
	block := &ToolUseBlock{
		ID:   "tool-123",
		Name: "Read",
		Input: map[string]any{
			"file_path": "/tmp/test.txt",
		},
	}

	if block.ID != "tool-123" {
		t.Errorf("ID = %s, want tool-123", block.ID)
	}

	if block.Name != "Read" {
		t.Errorf("Name = %s, want Read", block.Name)
	}

	if block.Input["file_path"] != "/tmp/test.txt" {
		t.Errorf("Input[file_path] = %v, want /tmp/test.txt", block.Input["file_path"])
	}
}

func TestToolResultBlock(t *testing.T) {
	block := &ToolResultBlock{
		ToolUseID: "tool-123",
		Content:   "File contents here",
		IsError:   false,
	}

	if block.ToolUseID != "tool-123" {
		t.Errorf("ToolUseID = %s, want tool-123", block.ToolUseID)
	}

	if block.Content != "File contents here" {
		t.Errorf("Content = %v, want File contents here", block.Content)
	}

	if block.IsError {
		t.Error("IsError = true, want false")
	}
}
