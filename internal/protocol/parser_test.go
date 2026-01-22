package protocol

import (
	"testing"
)

func TestParseUserMessage(t *testing.T) {
	data := map[string]any{
		"type": "user",
		"uuid": "test-uuid",
		"message": map[string]any{
			"content": "Hello, Claude!",
		},
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	userMsg, ok := msg.(*UserMessage)
	if !ok {
		t.Fatalf("expected *UserMessage, got %T", msg)
	}

	if userMsg.UUID != "test-uuid" {
		t.Errorf("UUID = %s, want test-uuid", userMsg.UUID)
	}

	if len(userMsg.Content) != 1 {
		t.Fatalf("Content length = %d, want 1", len(userMsg.Content))
	}

	textBlock, ok := userMsg.Content[0].(*TextBlock)
	if !ok {
		t.Fatalf("expected *TextBlock, got %T", userMsg.Content[0])
	}

	if textBlock.Text != "Hello, Claude!" {
		t.Errorf("Text = %s, want Hello, Claude!", textBlock.Text)
	}
}

func TestParseAssistantMessage(t *testing.T) {
	data := map[string]any{
		"type": "assistant",
		"message": map[string]any{
			"model": "claude-3-opus",
			"content": []any{
				map[string]any{
					"type": "text",
					"text": "Hello!",
				},
				map[string]any{
					"type": "tool_use",
					"id":   "tool-1",
					"name": "Bash",
					"input": map[string]any{
						"command": "ls",
					},
				},
			},
		},
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	assistantMsg, ok := msg.(*AssistantMessage)
	if !ok {
		t.Fatalf("expected *AssistantMessage, got %T", msg)
	}

	if assistantMsg.Model != "claude-3-opus" {
		t.Errorf("Model = %s, want claude-3-opus", assistantMsg.Model)
	}

	if len(assistantMsg.Content) != 2 {
		t.Fatalf("Content length = %d, want 2", len(assistantMsg.Content))
	}

	textBlock, ok := assistantMsg.Content[0].(*TextBlock)
	if !ok {
		t.Fatalf("expected *TextBlock, got %T", assistantMsg.Content[0])
	}

	if textBlock.Text != "Hello!" {
		t.Errorf("Text = %s, want Hello!", textBlock.Text)
	}

	toolUseBlock, ok := assistantMsg.Content[1].(*ToolUseBlock)
	if !ok {
		t.Fatalf("expected *ToolUseBlock, got %T", assistantMsg.Content[1])
	}

	if toolUseBlock.Name != "Bash" {
		t.Errorf("Name = %s, want Bash", toolUseBlock.Name)
	}
}

func TestParseSystemMessage(t *testing.T) {
	data := map[string]any{
		"type":    "system",
		"subtype": "init",
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	systemMsg, ok := msg.(*SystemMessage)
	if !ok {
		t.Fatalf("expected *SystemMessage, got %T", msg)
	}

	if systemMsg.Subtype != "init" {
		t.Errorf("Subtype = %s, want init", systemMsg.Subtype)
	}
}

func TestParseResultMessage(t *testing.T) {
	data := map[string]any{
		"type":            "result",
		"subtype":         "success",
		"duration_ms":     1000.0,
		"duration_api_ms": 500.0,
		"is_error":        false,
		"num_turns":       3.0,
		"session_id":      "session-123",
		"total_cost_usd":  0.001,
		"result":          "Done",
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	resultMsg, ok := msg.(*ResultMessage)
	if !ok {
		t.Fatalf("expected *ResultMessage, got %T", msg)
	}

	if resultMsg.Subtype != "success" {
		t.Errorf("Subtype = %s, want success", resultMsg.Subtype)
	}

	if resultMsg.DurationMS != 1000 {
		t.Errorf("DurationMS = %d, want 1000", resultMsg.DurationMS)
	}

	if resultMsg.SessionID != "session-123" {
		t.Errorf("SessionID = %s, want session-123", resultMsg.SessionID)
	}

	if resultMsg.TotalCostUSD == nil || *resultMsg.TotalCostUSD != 0.001 {
		t.Errorf("TotalCostUSD = %v, want 0.001", resultMsg.TotalCostUSD)
	}
}

func TestParseStreamEvent(t *testing.T) {
	data := map[string]any{
		"type":       "stream_event",
		"uuid":       "event-uuid",
		"session_id": "session-123",
		"event": map[string]any{
			"type": "content_block_delta",
		},
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	streamEvent, ok := msg.(*StreamEvent)
	if !ok {
		t.Fatalf("expected *StreamEvent, got %T", msg)
	}

	if streamEvent.UUID != "event-uuid" {
		t.Errorf("UUID = %s, want event-uuid", streamEvent.UUID)
	}

	if streamEvent.SessionID != "session-123" {
		t.Errorf("SessionID = %s, want session-123", streamEvent.SessionID)
	}
}

func TestParseMessageNilData(t *testing.T) {
	_, err := ParseMessage(nil)
	if err == nil {
		t.Error("expected error for nil data")
	}
}

func TestParseMessageMissingType(t *testing.T) {
	data := map[string]any{
		"uuid": "test",
	}

	_, err := ParseMessage(data)
	if err == nil {
		t.Error("expected error for missing type")
	}
}

func TestParseMessageUnknownType(t *testing.T) {
	data := map[string]any{
		"type": "unknown",
	}

	_, err := ParseMessage(data)
	if err == nil {
		t.Error("expected error for unknown type")
	}
}

func TestParseContentBlocksWithThinking(t *testing.T) {
	data := map[string]any{
		"type": "assistant",
		"message": map[string]any{
			"content": []any{
				map[string]any{
					"type":      "thinking",
					"thinking":  "Let me think...",
					"signature": "sig123",
				},
			},
		},
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	assistantMsg := msg.(*AssistantMessage)
	thinkingBlock, ok := assistantMsg.Content[0].(*ThinkingBlock)
	if !ok {
		t.Fatalf("expected *ThinkingBlock, got %T", assistantMsg.Content[0])
	}

	if thinkingBlock.Thinking != "Let me think..." {
		t.Errorf("Thinking = %s, want Let me think...", thinkingBlock.Thinking)
	}

	if thinkingBlock.Signature != "sig123" {
		t.Errorf("Signature = %s, want sig123", thinkingBlock.Signature)
	}
}

func TestParseContentBlocksWithToolResult(t *testing.T) {
	data := map[string]any{
		"type": "user",
		"message": map[string]any{
			"content": []any{
				map[string]any{
					"type":        "tool_result",
					"tool_use_id": "tool-1",
					"content":     "File contents",
					"is_error":    false,
				},
			},
		},
	}

	msg, err := ParseMessage(data)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}

	userMsg := msg.(*UserMessage)
	toolResultBlock, ok := userMsg.Content[0].(*ToolResultBlock)
	if !ok {
		t.Fatalf("expected *ToolResultBlock, got %T", userMsg.Content[0])
	}

	if toolResultBlock.ToolUseID != "tool-1" {
		t.Errorf("ToolUseID = %s, want tool-1", toolResultBlock.ToolUseID)
	}

	if toolResultBlock.Content != "File contents" {
		t.Errorf("Content = %v, want File contents", toolResultBlock.Content)
	}
}
