package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/yhy0/claude-agent-sdk-go/internal/protocol"
	"github.com/yhy0/claude-agent-sdk-go/internal/transport"
)

// ClaudeSDKClient provides bidirectional, interactive conversations with Claude Code.
type ClaudeSDKClient struct {
	options *Options

	transport *transport.SubprocessCLITransport
	query     *protocol.Query

	logger *slog.Logger

	mu        sync.RWMutex
	connected bool
}

// NewClaudeSDKClient creates a new Claude SDK client.
func NewClaudeSDKClient(opts ...Option) *ClaudeSDKClient {
	options := applyOptions(opts...)

	logger := options.logger
	if logger == nil {
		logger = slog.Default()
	}

	return &ClaudeSDKClient{
		options: options,
		logger:  logger,
	}
}

// Connect establishes a connection to Claude Code.
func (c *ClaudeSDKClient) Connect(ctx context.Context) error {
	return c.ConnectWithStream(ctx, nil)
}

// ConnectWithPrompt connects with an initial prompt.
func (c *ClaudeSDKClient) ConnectWithPrompt(ctx context.Context, prompt string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected {
		return nil
	}

	options := c.options.clone()

	// Validate permission settings
	if options.canUseTool != nil {
		if options.permissionPromptToolName != "" {
			return fmt.Errorf("can_use_tool callback cannot be used with permission_prompt_tool_name")
		}
		options.permissionPromptToolName = "stdio"
	}

	// Build transport config
	config := buildTransportConfig(options, prompt, false)

	// Create transport
	c.transport = transport.NewSubprocessCLITransport(config)

	// Connect
	if err := c.transport.Connect(ctx); err != nil {
		return err
	}

	// Create query handler
	c.query = protocol.NewQuery(protocol.QueryConfig{
		Transport:     c.transport,
		IsStreaming:   false,
		CanUseTool:    convertCanUseTool(options.canUseTool),
		Hooks:         convertHooks(options.hooks),
		SDKMCPServers: extractSDKMCPServersInternal(options),
		Logger:        c.logger,
	})

	// Start reading
	if err := c.query.Start(ctx); err != nil {
		c.transport.Close()
		return err
	}

	c.connected = true
	return nil
}

// ConnectWithStream connects with a streaming input channel.
func (c *ClaudeSDKClient) ConnectWithStream(ctx context.Context, input <-chan map[string]any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected {
		return nil
	}

	options := c.options.clone()

	// Validate permission settings
	if options.canUseTool != nil {
		if options.permissionPromptToolName != "" {
			return fmt.Errorf("can_use_tool callback cannot be used with permission_prompt_tool_name")
		}
		options.permissionPromptToolName = "stdio"
	}

	// Build transport config
	config := buildTransportConfig(options, "", true)

	// Create transport
	c.transport = transport.NewSubprocessCLITransport(config)

	// Connect
	if err := c.transport.Connect(ctx); err != nil {
		return err
	}

	// Create query handler
	c.query = protocol.NewQuery(protocol.QueryConfig{
		Transport:     c.transport,
		IsStreaming:   true,
		CanUseTool:    convertCanUseTool(options.canUseTool),
		Hooks:         convertHooks(options.hooks),
		SDKMCPServers: extractSDKMCPServersInternal(options),
		Logger:        c.logger,
	})

	// Start reading
	if err := c.query.Start(ctx); err != nil {
		c.transport.Close()
		return err
	}

	// Initialize control protocol
	if _, err := c.query.Initialize(ctx, 60*time.Second); err != nil {
		c.query.Close()
		return err
	}

	// Stream input if provided
	if input != nil {
		go func() {
			for msg := range input {
				data, err := json.Marshal(msg)
				if err != nil {
					continue
				}
				c.transport.Write(string(data) + "\n")
			}
		}()
	}

	c.connected = true
	return nil
}

// Query sends a query message.
func (c *ClaudeSDKClient) Query(ctx context.Context, prompt string, sessionID ...string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return ErrNotConnected
	}

	sid := "default"
	if len(sessionID) > 0 {
		sid = sessionID[0]
	}

	message := map[string]any{
		"type": "user",
		"message": map[string]any{
			"role":    "user",
			"content": prompt,
		},
		"parent_tool_use_id": nil,
		"session_id":         sid,
	}

	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return c.transport.Write(string(data) + "\n")
}

// QueryStream sends a stream of messages.
func (c *ClaudeSDKClient) QueryStream(ctx context.Context, messages <-chan map[string]any) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return ErrNotConnected
	}

	go func() {
		for msg := range messages {
			data, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			c.transport.Write(string(data) + "\n")
		}
	}()

	return nil
}

// ReceiveMessages returns a channel for receiving all messages.
func (c *ClaudeSDKClient) ReceiveMessages() <-chan Message {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.query == nil {
		ch := make(chan Message)
		close(ch)
		return ch
	}

	// Create a wrapper channel that converts protocol.Message to public Message
	outChan := make(chan Message, 100)
	go func() {
		defer close(outChan)
		for msg := range c.query.ReceiveMessages() {
			converted := convertProtocolMessage(msg)
			if converted != nil {
				outChan <- converted
			}
		}
	}()

	return outChan
}

// ReceiveResponse receives messages until a ResultMessage is received.
func (c *ClaudeSDKClient) ReceiveResponse(ctx context.Context) (<-chan Message, <-chan error) {
	msgChan := make(chan Message, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(msgChan)
		defer close(errChan)

		for msg := range c.ReceiveMessages() {
			select {
			case msgChan <- msg:
				if _, ok := msg.(*ResultMessage); ok {
					return
				}
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			}
		}
	}()

	return msgChan, errChan
}

// Interrupt sends an interrupt signal.
func (c *ClaudeSDKClient) Interrupt(ctx context.Context) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected || c.query == nil {
		return ErrNotConnected
	}

	return c.query.Interrupt(ctx)
}

// SetPermissionMode changes the permission mode.
func (c *ClaudeSDKClient) SetPermissionMode(ctx context.Context, mode PermissionMode) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected || c.query == nil {
		return ErrNotConnected
	}

	return c.query.SetPermissionMode(ctx, protocol.PermissionMode(mode))
}

// SetModel changes the model.
func (c *ClaudeSDKClient) SetModel(ctx context.Context, model string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected || c.query == nil {
		return ErrNotConnected
	}

	return c.query.SetModel(ctx, model)
}

// RewindFiles rewinds files to a specific user message.
func (c *ClaudeSDKClient) RewindFiles(ctx context.Context, userMessageID string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected || c.query == nil {
		return ErrNotConnected
	}

	return c.query.RewindFiles(ctx, userMessageID)
}

// GetServerInfo returns the server initialization info.
func (c *ClaudeSDKClient) GetServerInfo() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.query == nil {
		return nil
	}

	return c.query.GetInitResult()
}

// Disconnect closes the connection.
func (c *ClaudeSDKClient) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return nil
	}

	c.connected = false

	if c.query != nil {
		c.query.Close()
		c.query = nil
	}

	c.transport = nil
	return nil
}

// IsConnected returns whether the client is connected.
func (c *ClaudeSDKClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

// TranscriptPath returns the transcript path for the current session.
func (c *ClaudeSDKClient) TranscriptPath() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.query == nil {
		return ""
	}

	return c.query.GetTranscriptPath()
}

// GetSessionsIndex returns all sessions with their metadata and subagents.
func (c *ClaudeSDKClient) GetSessionsIndex() ([]map[string]any, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.query == nil {
		return nil, ErrNotConnected
	}

	entries, err := c.query.ListAllSessions()
	if err != nil {
		return nil, err
	}

	result := make([]map[string]any, len(entries))
	for i, entry := range entries {
		result[i] = entry.(map[string]any)
	}

	return result, nil
}

