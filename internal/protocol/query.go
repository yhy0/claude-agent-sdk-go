package protocol

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yhy0/claude-agent-sdk-go/internal/transport"
)

// PermissionMode represents the permission mode.
type PermissionMode string

// HookEvent represents hook event types.
type HookEvent string

const (
	HookEventPreToolUse       HookEvent = "PreToolUse"
	HookEventPostToolUse      HookEvent = "PostToolUse"
	HookEventUserPromptSubmit HookEvent = "UserPromptSubmit"
	HookEventStop             HookEvent = "Stop"
	HookEventSubagentStop     HookEvent = "SubagentStop"
	HookEventPreCompact       HookEvent = "PreCompact"
	HookEventSessionStart     HookEvent = "SessionStart"
)

// PermissionResult is the interface for permission results.
type PermissionResult interface {
	PermissionBehavior() string
}

// PermissionResultAllow represents an allow decision.
type PermissionResultAllow struct {
	UpdatedInput       map[string]any
	UpdatedPermissions []map[string]any
}

func (r PermissionResultAllow) PermissionBehavior() string { return "allow" }

// PermissionResultDeny represents a deny decision.
type PermissionResultDeny struct {
	Message   string
	Interrupt bool
}

func (r PermissionResultDeny) PermissionBehavior() string { return "deny" }

// ToolPermissionContext provides context for permission callbacks.
type ToolPermissionContext struct {
	Suggestions []map[string]any
}

// CanUseToolFunc is the callback type for tool permission checks.
type CanUseToolFunc func(
	ctx context.Context,
	toolName string,
	input map[string]any,
	permCtx ToolPermissionContext,
) (PermissionResult, error)

// BaseHookInput contains common fields for hook inputs.
type BaseHookInput struct {
	SessionID      string
	TranscriptPath string
	Cwd            string
	PermissionMode string
}

// HookOutput represents the output from a hook callback.
type HookOutput struct {
	Continue       bool
	Decision       string
	Reason         string
	StopReason     string
	SuppressOutput bool
	HookSpecific   map[string]any
}

// ToMap converts HookOutput to a map.
func (h *HookOutput) ToMap() map[string]any {
	result := map[string]any{"continue": h.Continue}
	if h.Decision != "" {
		result["decision"] = h.Decision
	}
	if h.Reason != "" {
		result["reason"] = h.Reason
	}
	if h.StopReason != "" {
		result["stopReason"] = h.StopReason
	}
	if h.SuppressOutput {
		result["suppressOutput"] = h.SuppressOutput
	}
	if h.HookSpecific != nil {
		result["hookSpecificOutput"] = h.HookSpecific
	}
	return result
}

// HookHandler is a generic hook handler function.
type HookHandler func(input map[string]any, toolUseID string) (*HookOutput, error)

// HookMatcher matches and handles hook events.
type HookMatcher struct {
	Matcher string
	Handler HookHandler
	Timeout time.Duration
}

// Hooks contains all hook configurations.
type Hooks struct {
	PreToolUse       []HookMatcher
	PostToolUse      []HookMatcher
	UserPromptSubmit []HookMatcher
	Stop             []HookMatcher
	SubagentStop     []HookMatcher
	PreCompact       []HookMatcher
	SessionStart     []HookMatcher
}

// MCPServerHandler handles MCP messages.
type MCPServerHandler interface {
	HandleMessage(message map[string]any) map[string]any
}

// Query handles the bidirectional control protocol.
type Query struct {
	transport     transport.Transport
	isStreaming   bool
	canUseTool    CanUseToolFunc
	hooks         *Hooks
	sdkMCPServers map[string]MCPServerHandler

	// Control protocol state
	pendingResponses map[string]chan controlResult
	hookCallbacks    map[string]hookCallbackInfo
	nextCallbackID   int
	requestCounter   int

	// Message stream
	msgChan    chan map[string]any
	parsedChan chan Message
	errChan    chan error

	// State
	initialized bool
	closed      bool
	initResult  map[string]any

	// Synchronization
	mu     sync.RWMutex
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc

	logger *slog.Logger
}

type controlResult struct {
	Response map[string]any
	Err      error
}

type hookCallbackInfo struct {
	event   HookEvent
	handler HookHandler
}

// QueryConfig holds configuration for Query.
type QueryConfig struct {
	Transport     transport.Transport
	IsStreaming   bool
	CanUseTool    CanUseToolFunc
	Hooks         *Hooks
	SDKMCPServers map[string]MCPServerHandler
	Logger        *slog.Logger
}

// NewQuery creates a new Query.
func NewQuery(config QueryConfig) *Query {
	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Query{
		transport:        config.Transport,
		isStreaming:      config.IsStreaming,
		canUseTool:       config.CanUseTool,
		hooks:            config.Hooks,
		sdkMCPServers:    config.SDKMCPServers,
		pendingResponses: make(map[string]chan controlResult),
		hookCallbacks:    make(map[string]hookCallbackInfo),
		msgChan:          make(chan map[string]any, 100),
		parsedChan:       make(chan Message, 100),
		errChan:          make(chan error, 1),
		logger:           logger,
	}
}

// Start begins reading messages from transport.
func (q *Query) Start(ctx context.Context) error {
	q.ctx, q.cancel = context.WithCancel(ctx)
	q.wg.Add(1)
	go q.readMessages()
	return nil
}

// Initialize performs the control protocol initialization.
func (q *Query) Initialize(ctx context.Context, timeout time.Duration) (map[string]any, error) {
	if !q.isStreaming {
		return nil, nil
	}

	// Build hooks configuration
	hooksConfig := q.buildHooksConfig()

	request := map[string]any{
		"subtype": "initialize",
	}
	if len(hooksConfig) > 0 {
		request["hooks"] = hooksConfig
	}

	resp, err := q.sendControlRequest(ctx, request, timeout)
	if err != nil {
		return nil, err
	}

	q.mu.Lock()
	q.initialized = true
	q.initResult = resp
	q.mu.Unlock()

	return resp, nil
}

func (q *Query) buildHooksConfig() map[string]any {
	if q.hooks == nil {
		return nil
	}

	config := make(map[string]any)

	addMatchers := func(event HookEvent, matchers []HookMatcher) {
		if len(matchers) == 0 {
			return
		}
		result := make([]map[string]any, 0, len(matchers))
		for _, m := range matchers {
			callbackID := q.registerHookCallback(event, m.Handler)
			matcher := map[string]any{
				"matcher":         m.Matcher,
				"hookCallbackIds": []string{callbackID},
			}
			if m.Timeout > 0 {
				matcher["timeout"] = m.Timeout.Seconds()
			}
			result = append(result, matcher)
		}
		config[string(event)] = result
	}

	addMatchers(HookEventPreToolUse, q.hooks.PreToolUse)
	addMatchers(HookEventPostToolUse, q.hooks.PostToolUse)
	addMatchers(HookEventUserPromptSubmit, q.hooks.UserPromptSubmit)
	addMatchers(HookEventStop, q.hooks.Stop)
	addMatchers(HookEventSubagentStop, q.hooks.SubagentStop)
	addMatchers(HookEventPreCompact, q.hooks.PreCompact)
	addMatchers(HookEventSessionStart, q.hooks.SessionStart)

	return config
}

func (q *Query) registerHookCallback(event HookEvent, handler HookHandler) string {
	q.mu.Lock()
	defer q.mu.Unlock()

	callbackID := fmt.Sprintf("hook_%d", q.nextCallbackID)
	q.nextCallbackID++
	q.hookCallbacks[callbackID] = hookCallbackInfo{
		event:   event,
		handler: handler,
	}
	return callbackID
}

func (q *Query) readMessages() {
	defer q.wg.Done()
	defer close(q.msgChan)
	defer close(q.parsedChan)

	for msg := range q.transport.ReadMessages() {
		q.mu.RLock()
		closed := q.closed
		q.mu.RUnlock()
		if closed {
			break
		}

		msgType, _ := msg["type"].(string)

		switch msgType {
		case "control_response":
			q.handleControlResponse(msg)

		case "control_request":
			go q.handleControlRequest(msg)

		case "control_cancel_request":
			// TODO: Implement cancellation

		default:
			// Capture system init message to set initResult
			if msgType == "system" {
				if subtype, ok := msg["subtype"].(string); ok && subtype == "init" {
					q.mu.Lock()
					// initResult can come from streaming Initialize() response or the
					// asynchronous system init message. Prefer the system init message
					// when initResult is missing core session fields.
					if q.initResult == nil {
						q.initResult = msg
					} else {
						cwd, _ := q.initResult["cwd"].(string)
						sessionID, _ := q.initResult["session_id"].(string)
						if cwd == "" || sessionID == "" {
							q.initResult = msg
						}
					}
					q.mu.Unlock()
				}
			}

			// Parse and send to message channel
			parsed, err := ParseMessage(msg)
			if err != nil {
				q.logger.Warn("failed to parse message", "error", err)
				continue
			}

			select {
			case q.parsedChan <- parsed:
			case <-q.ctx.Done():
				return
			}
		}
	}
}

func (q *Query) handleControlResponse(msg map[string]any) {
	response, _ := msg["response"].(map[string]any)
	requestID, _ := response["request_id"].(string)

	q.mu.RLock()
	respChan, ok := q.pendingResponses[requestID]
	q.mu.RUnlock()

	if !ok {
		return
	}

	subtype, _ := response["subtype"].(string)
	if subtype == "error" {
		errMsg, _ := response["error"].(string)
		respChan <- controlResult{Err: fmt.Errorf("%s", errMsg)}
	} else {
		respChan <- controlResult{Response: response}
	}
}

func (q *Query) handleControlRequest(msg map[string]any) {
	requestID, _ := msg["request_id"].(string)
	request, _ := msg["request"].(map[string]any)
	subtype, _ := request["subtype"].(string)

	var response map[string]any
	var err error

	switch subtype {
	case "can_use_tool":
		response, err = q.handleCanUseTool(request)

	case "hook_callback":
		response, err = q.handleHookCallback(request)

	case "mcp_message":
		response, err = q.handleMCPMessage(request)

	default:
		err = fmt.Errorf("unsupported control request subtype: %s", subtype)
	}

	q.sendControlResponse(requestID, response, err)
}

func (q *Query) handleCanUseTool(request map[string]any) (map[string]any, error) {
	if q.canUseTool == nil {
		return nil, fmt.Errorf("canUseTool callback not provided")
	}

	toolName, _ := request["tool_name"].(string)
	input, _ := request["input"].(map[string]any)
	suggestions, _ := request["permission_suggestions"].([]any)

	permCtx := ToolPermissionContext{
		Suggestions: parsePermissionSuggestions(suggestions),
	}

	result, err := q.canUseTool(q.ctx, toolName, input, permCtx)
	if err != nil {
		return nil, err
	}

	switch r := result.(type) {
	case PermissionResultAllow:
		resp := map[string]any{
			"behavior": "allow",
		}
		if r.UpdatedInput != nil {
			resp["updatedInput"] = r.UpdatedInput
		} else {
			resp["updatedInput"] = input
		}
		if len(r.UpdatedPermissions) > 0 {
			resp["updatedPermissions"] = r.UpdatedPermissions
		}
		return resp, nil

	case PermissionResultDeny:
		resp := map[string]any{
			"behavior": "deny",
			"message":  r.Message,
		}
		if r.Interrupt {
			resp["interrupt"] = true
		}
		return resp, nil

	default:
		return nil, fmt.Errorf("invalid permission result type: %T", result)
	}
}

func (q *Query) handleHookCallback(request map[string]any) (map[string]any, error) {
	callbackID, _ := request["callback_id"].(string)
	inputData, _ := request["input"].(map[string]any)
	toolUseID, _ := request["tool_use_id"].(string)

	q.mu.RLock()
	info, ok := q.hookCallbacks[callbackID]
	q.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("no hook callback found for ID: %s", callbackID)
	}

	output, err := info.handler(inputData, toolUseID)
	if err != nil {
		return nil, err
	}

	if output == nil {
		output = &HookOutput{Continue: true}
	}

	return output.ToMap(), nil
}

func (q *Query) handleMCPMessage(request map[string]any) (map[string]any, error) {
	serverName, _ := request["server_name"].(string)
	message, _ := request["message"].(map[string]any)

	if serverName == "" || message == nil {
		return nil, fmt.Errorf("missing server_name or message for MCP request")
	}

	server, ok := q.sdkMCPServers[serverName]
	if !ok {
		return map[string]any{
			"mcp_response": map[string]any{
				"jsonrpc": "2.0",
				"id":      message["id"],
				"error": map[string]any{
					"code":    -32601,
					"message": fmt.Sprintf("server '%s' not found", serverName),
				},
			},
		}, nil
	}

	mcpResponse := server.HandleMessage(message)
	return map[string]any{"mcp_response": mcpResponse}, nil
}

func (q *Query) sendControlRequest(ctx context.Context, request map[string]any, timeout time.Duration) (map[string]any, error) {
	if !q.isStreaming {
		return nil, fmt.Errorf("control requests require streaming mode")
	}

	// Generate request ID
	q.mu.Lock()
	q.requestCounter++
	requestID := fmt.Sprintf("req_%d_%s", q.requestCounter, randomHex(4))
	respChan := make(chan controlResult, 1)
	q.pendingResponses[requestID] = respChan
	q.mu.Unlock()

	defer func() {
		q.mu.Lock()
		delete(q.pendingResponses, requestID)
		q.mu.Unlock()
	}()

	// Build and send request
	controlReq := map[string]any{
		"type":       "control_request",
		"request_id": requestID,
		"request":    request,
	}

	data, err := json.Marshal(controlReq)
	if err != nil {
		return nil, err
	}

	if err := q.transport.Write(string(data) + "\n"); err != nil {
		return nil, err
	}

	// Wait for response
	select {
	case result := <-respChan:
		if result.Err != nil {
			return nil, result.Err
		}
		resp, _ := result.Response["response"].(map[string]any)
		return resp, nil

	case <-time.After(timeout):
		return nil, fmt.Errorf("control request timeout: %s", request["subtype"])

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (q *Query) sendControlResponse(requestID string, response map[string]any, err error) {
	var controlResp map[string]any

	if err != nil {
		controlResp = map[string]any{
			"type": "control_response",
			"response": map[string]any{
				"subtype":    "error",
				"request_id": requestID,
				"error":      err.Error(),
			},
		}
	} else {
		controlResp = map[string]any{
			"type": "control_response",
			"response": map[string]any{
				"subtype":    "success",
				"request_id": requestID,
				"response":   response,
			},
		}
	}

	data, _ := json.Marshal(controlResp)
	q.transport.Write(string(data) + "\n")
}

// Interrupt sends an interrupt control request.
func (q *Query) Interrupt(ctx context.Context) error {
	_, err := q.sendControlRequest(ctx, map[string]any{"subtype": "interrupt"}, 60*time.Second)
	return err
}

// SetPermissionMode changes the permission mode.
func (q *Query) SetPermissionMode(ctx context.Context, mode PermissionMode) error {
	_, err := q.sendControlRequest(ctx, map[string]any{
		"subtype": "set_permission_mode",
		"mode":    string(mode),
	}, 60*time.Second)
	return err
}

// SetModel changes the model.
func (q *Query) SetModel(ctx context.Context, model string) error {
	_, err := q.sendControlRequest(ctx, map[string]any{
		"subtype": "set_model",
		"model":   model,
	}, 60*time.Second)
	return err
}

// RewindFiles rewinds files to a specific user message.
func (q *Query) RewindFiles(ctx context.Context, userMessageID string) error {
	_, err := q.sendControlRequest(ctx, map[string]any{
		"subtype":         "rewind_files",
		"user_message_id": userMessageID,
	}, 60*time.Second)
	return err
}

// ReceiveMessages returns the parsed message channel.
func (q *Query) ReceiveMessages() <-chan Message {
	return q.parsedChan
}

// Errors returns the error channel.
func (q *Query) Errors() <-chan error {
	return q.errChan
}

// GetInitResult returns the initialization result.
func (q *Query) GetInitResult() map[string]any {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.initResult
}

// Close closes the query.
func (q *Query) Close() error {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()

	if q.cancel != nil {
		q.cancel()
	}

	q.wg.Wait()
	return q.transport.Close()
}

// Helper functions
func randomHex(n int) string {
	bytes := make([]byte, n)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func parsePermissionSuggestions(suggestions []any) []map[string]any {
	if suggestions == nil {
		return nil
	}

	result := make([]map[string]any, 0, len(suggestions))
	for _, s := range suggestions {
		if m, ok := s.(map[string]any); ok {
			result = append(result, m)
		}
	}
	return result
}

// Session history related types and methods

type internalSessionEntry struct {
	SessionID    string `json:"sessionId"`
	FullPath     string `json:"fullPath"`
	FirstPrompt  string `json:"firstPrompt"`
	Summary      string `json:"summary"`
	MessageCount int    `json:"messageCount"`
	Created      string `json:"created"`
	Modified     string `json:"modified"`
	GitBranch    string `json:"gitBranch"`
	ProjectPath  string `json:"projectPath"`
	IsSidechain  bool   `json:"isSidechain"`
}

type internalSessionsIndex struct {
	Version      int                    `json:"version"`
	Entries      []internalSessionEntry `json:"entries"`
	OriginalPath string                 `json:"originalPath"`
}

type internalSubagentEntry struct {
	AgentID  string
	FullPath string
}

// GetTranscriptPath returns the transcript path for the current session
func (q *Query) GetTranscriptPath() string {
	q.mu.RLock()
	defer q.mu.RUnlock()

	if q.initResult == nil {
		return ""
	}

	if transcriptPath, ok := q.initResult["transcript_path"].(string); ok && transcriptPath != "" {
		return transcriptPath
	}

	cwd, _ := q.initResult["cwd"].(string)
	sessionID, _ := q.initResult["session_id"].(string)

	if cwd == "" || sessionID == "" {
		return ""
	}

	return computeTranscriptPath(cwd, sessionID)
}

// GetSessionsIndexPath returns the path to sessions-index.json
func (q *Query) GetSessionsIndexPath() string {
	q.mu.RLock()
	defer q.mu.RUnlock()

	if q.initResult == nil {
		return ""
	}

	cwd, _ := q.initResult["cwd"].(string)
	if cwd == "" {
		return ""
	}

	encodedCwd := strings.ReplaceAll(cwd, "/", "-")
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".claude", "projects", encodedCwd, "sessions-index.json")
}

// LoadSessionsIndex loads the sessions-index.json file
func (q *Query) LoadSessionsIndex() ([]internalSessionEntry, error) {
	indexPath := q.GetSessionsIndexPath()
	if indexPath == "" {
		return nil, fmt.Errorf("sessions index path not available")
	}

	data, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, err
	}

	var index internalSessionsIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, err
	}

	return index.Entries, nil
}

// ListAllSessions returns all sessions with their subagents
func (q *Query) ListAllSessions() ([]any, error) {
	entries, err := q.LoadSessionsIndex()
	if err != nil {
		return nil, err
	}

	result := make([]any, len(entries))
	for i, entry := range entries {
		subagents, _ := q.listSessionSubagents(entry.SessionID)

		// Convert to public types
		subagentList := make([]any, len(subagents))
		for j, sa := range subagents {
			subagentList[j] = map[string]any{
				"agentId":  sa.AgentID,
				"fullPath": sa.FullPath,
			}
		}

		result[i] = map[string]any{
			"sessionId":    entry.SessionID,
			"fullPath":     entry.FullPath,
			"firstPrompt":  entry.FirstPrompt,
			"summary":      entry.Summary,
			"messageCount": entry.MessageCount,
			"created":      entry.Created,
			"modified":     entry.Modified,
			"subagents":    subagentList,
		}
	}

	return result, nil
}

// listSessionSubagents lists all subagents for a given session
func (q *Query) listSessionSubagents(sessionID string) ([]internalSubagentEntry, error) {
	q.mu.RLock()
	cwd, _ := q.initResult["cwd"].(string)
	q.mu.RUnlock()

	if cwd == "" {
		return nil, fmt.Errorf("cwd not available")
	}

	encodedCwd := strings.ReplaceAll(cwd, "/", "-")
	homeDir, _ := os.UserHomeDir()
	subagentsDir := filepath.Join(homeDir, ".claude", "projects", encodedCwd, sessionID, "subagents")

	entries, err := os.ReadDir(subagentsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []internalSubagentEntry{}, nil
		}
		return nil, err
	}

	var subagents []internalSubagentEntry
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".jsonl") {
			agentID := strings.TrimSuffix(entry.Name(), ".jsonl")
			agentID = strings.TrimPrefix(agentID, "agent-")

			fullPath := filepath.Join(subagentsDir, entry.Name())
			subagents = append(subagents, internalSubagentEntry{
				AgentID:  agentID,
				FullPath: fullPath,
			})
		}
	}

	return subagents, nil
}

// Helper function to compute transcript path
// Note: Claude CLI encodes paths by replacing both "/" and "." with "-"
func computeTranscriptPath(cwd, sessionID string) string {
	encodedCwd := strings.ReplaceAll(cwd, "/", "-")
	encodedCwd = strings.ReplaceAll(encodedCwd, ".", "-")
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".claude", "projects", encodedCwd, sessionID+".jsonl")
}
