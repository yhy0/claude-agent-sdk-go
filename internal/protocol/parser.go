// Package protocol handles the control protocol for Claude Code SDK.
package protocol

import (
	"fmt"
)

// Message is the interface for all message types.
type Message interface {
	MessageType() string
}

// ContentBlock is the interface for content blocks.
type ContentBlock interface {
	BlockType() string
}

// AssistantMessageError represents error types in assistant messages.
type AssistantMessageError string

// UserMessage represents a user message.
type UserMessage struct {
	Content         []ContentBlock
	UUID            string
	ParentToolUseID string
}

func (m *UserMessage) MessageType() string { return "user" }

// AssistantMessage represents Claude's response.
type AssistantMessage struct {
	Content         []ContentBlock
	Model           string
	ParentToolUseID string
	Error           AssistantMessageError
}

func (m *AssistantMessage) MessageType() string { return "assistant" }

// SystemMessage represents a system message.
type SystemMessage struct {
	Subtype string
	Data    map[string]any
}

func (m *SystemMessage) MessageType() string { return "system" }

// ResultMessage represents a result message.
type ResultMessage struct {
	Subtype          string
	DurationMS       int
	DurationAPIMS    int
	IsError          bool
	NumTurns         int
	SessionID        string
	TotalCostUSD     *float64
	Usage            map[string]any
	Result           string
	StructuredOutput any
}

func (m *ResultMessage) MessageType() string { return "result" }

// StreamEvent represents a stream event.
type StreamEvent struct {
	UUID            string
	SessionID       string
	Event           map[string]any
	ParentToolUseID string
}

func (m *StreamEvent) MessageType() string { return "stream_event" }

// TextBlock represents a text content block.
type TextBlock struct {
	Text string
}

func (b *TextBlock) BlockType() string { return "text" }

// ThinkingBlock represents a thinking content block.
type ThinkingBlock struct {
	Thinking  string
	Signature string
}

func (b *ThinkingBlock) BlockType() string { return "thinking" }

// ToolUseBlock represents a tool use content block.
type ToolUseBlock struct {
	ID    string
	Name  string
	Input map[string]any
}

func (b *ToolUseBlock) BlockType() string { return "tool_use" }

// ToolResultBlock represents a tool result content block.
type ToolResultBlock struct {
	ToolUseID string
	Content   any
	IsError   bool
}

func (b *ToolResultBlock) BlockType() string { return "tool_result" }

// MessageParseError represents a message parsing error.
type MessageParseError struct {
	Msg  string
	Data map[string]any
}

func (e *MessageParseError) Error() string { return e.Msg }

// ParseMessage parses a raw message map into a typed Message.
func ParseMessage(data map[string]any) (Message, error) {
	if data == nil {
		return nil, &MessageParseError{Msg: "nil message data"}
	}

	msgType, ok := data["type"].(string)
	if !ok || msgType == "" {
		return nil, &MessageParseError{Msg: "message missing 'type' field", Data: data}
	}

	switch msgType {
	case "user":
		return parseUserMessage(data)
	case "assistant":
		return parseAssistantMessage(data)
	case "system":
		return parseSystemMessage(data)
	case "result":
		return parseResultMessage(data)
	case "stream_event":
		return parseStreamEvent(data)
	default:
		return nil, &MessageParseError{Msg: fmt.Sprintf("unknown message type: %s", msgType), Data: data}
	}
}

func parseUserMessage(data map[string]any) (*UserMessage, error) {
	msg := &UserMessage{
		UUID:            getString(data, "uuid"),
		ParentToolUseID: getString(data, "parent_tool_use_id"),
	}

	message, ok := data["message"].(map[string]any)
	if !ok {
		return nil, &MessageParseError{Msg: "missing message field in user message", Data: data}
	}

	content := message["content"]
	switch c := content.(type) {
	case string:
		msg.Content = []ContentBlock{&TextBlock{Text: c}}
	case []any:
		blocks, err := parseContentBlocks(c)
		if err != nil {
			return nil, err
		}
		msg.Content = blocks
	default:
		return nil, &MessageParseError{Msg: "invalid content type in user message", Data: data}
	}

	return msg, nil
}

func parseAssistantMessage(data map[string]any) (*AssistantMessage, error) {
	msg := &AssistantMessage{
		ParentToolUseID: getString(data, "parent_tool_use_id"),
	}

	message, ok := data["message"].(map[string]any)
	if !ok {
		return nil, &MessageParseError{Msg: "missing message field in assistant message", Data: data}
	}

	msg.Model = getString(message, "model")

	if errStr := getString(message, "error"); errStr != "" {
		msg.Error = AssistantMessageError(errStr)
	}

	contentArr, ok := message["content"].([]any)
	if !ok {
		return nil, &MessageParseError{Msg: "missing content in assistant message", Data: data}
	}

	blocks, err := parseContentBlocks(contentArr)
	if err != nil {
		return nil, err
	}
	msg.Content = blocks

	return msg, nil
}

func parseSystemMessage(data map[string]any) (*SystemMessage, error) {
	subtype, ok := data["subtype"].(string)
	if !ok {
		return nil, &MessageParseError{Msg: "missing subtype in system message", Data: data}
	}

	return &SystemMessage{
		Subtype: subtype,
		Data:    data,
	}, nil
}

func parseResultMessage(data map[string]any) (*ResultMessage, error) {
	msg := &ResultMessage{
		Subtype:       getString(data, "subtype"),
		DurationMS:    getInt(data, "duration_ms"),
		DurationAPIMS: getInt(data, "duration_api_ms"),
		IsError:       getBool(data, "is_error"),
		NumTurns:      getInt(data, "num_turns"),
		SessionID:     getString(data, "session_id"),
		Result:        getString(data, "result"),
	}

	if cost, ok := data["total_cost_usd"].(float64); ok {
		msg.TotalCostUSD = &cost
	}

	if usage, ok := data["usage"].(map[string]any); ok {
		msg.Usage = usage
	}

	msg.StructuredOutput = data["structured_output"]

	return msg, nil
}

func parseStreamEvent(data map[string]any) (*StreamEvent, error) {
	event, ok := data["event"].(map[string]any)
	if !ok {
		return nil, &MessageParseError{Msg: "missing event in stream_event", Data: data}
	}

	return &StreamEvent{
		UUID:            getString(data, "uuid"),
		SessionID:       getString(data, "session_id"),
		Event:           event,
		ParentToolUseID: getString(data, "parent_tool_use_id"),
	}, nil
}

func parseContentBlocks(blocks []any) ([]ContentBlock, error) {
	result := make([]ContentBlock, 0, len(blocks))

	for _, b := range blocks {
		block, ok := b.(map[string]any)
		if !ok {
			continue
		}

		blockType, _ := block["type"].(string)

		switch blockType {
		case "text":
			result = append(result, &TextBlock{
				Text: getString(block, "text"),
			})

		case "thinking":
			result = append(result, &ThinkingBlock{
				Thinking:  getString(block, "thinking"),
				Signature: getString(block, "signature"),
			})

		case "tool_use":
			input, _ := block["input"].(map[string]any)
			result = append(result, &ToolUseBlock{
				ID:    getString(block, "id"),
				Name:  getString(block, "name"),
				Input: input,
			})

		case "tool_result":
			result = append(result, &ToolResultBlock{
				ToolUseID: getString(block, "tool_use_id"),
				Content:   block["content"],
				IsError:   getBool(block, "is_error"),
			})
		}
	}

	return result, nil
}

// Helper functions
func getString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt(m map[string]any, key string) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

func getBool(m map[string]any, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}
