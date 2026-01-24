package claude

import (
	"context"
	"encoding/json"
	"time"

	"github.com/yhy0/claude-agent-sdk-go/internal/protocol"
	"github.com/yhy0/claude-agent-sdk-go/internal/transport"
)

// Query executes a one-shot query and returns channels for messages and errors.
// This is the simplest way to interact with Claude for fire-and-forget queries.
func Query(ctx context.Context, prompt string, opts ...Option) (<-chan Message, <-chan error) {
	msgChan := make(chan Message, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(msgChan)
		defer close(errChan)

		options := applyOptions(opts...)

		// Build transport config
		config := buildTransportConfig(options, prompt, false)

		// Create transport
		t := transport.NewSubprocessCLITransport(config)

		// Connect
		if err := t.Connect(ctx); err != nil {
			errChan <- err
			return
		}
		defer t.Close()

		// Create query handler
		q := protocol.NewQuery(protocol.QueryConfig{
			Transport:     t,
			IsStreaming:   false,
			CanUseTool:    convertCanUseTool(options.canUseTool),
			Hooks:         convertHooks(options.hooks),
			SDKMCPServers: extractSDKMCPServersInternal(options),
			Logger:        options.logger,
		})

		// Start reading
		if err := q.Start(ctx); err != nil {
			errChan <- err
			return
		}
		defer q.Close()

		// Receive messages and convert to public types
		for msg := range q.ReceiveMessages() {
			converted := convertProtocolMessage(msg)
			if converted == nil {
				continue
			}
			select {
			case msgChan <- converted:
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			}
		}

		// Check for transport errors
		select {
		case err := <-t.Errors():
			if err != nil {
				errChan <- err
			}
		default:
		}
	}()

	return msgChan, errChan
}

// QueryStream executes a streaming query with input from a channel.
func QueryStream(ctx context.Context, input <-chan map[string]any, opts ...Option) (<-chan Message, <-chan error) {
	msgChan := make(chan Message, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(msgChan)
		defer close(errChan)

		options := applyOptions(opts...)

		// Validate streaming mode requirements
		if options.canUseTool != nil && options.permissionPromptToolName == "" {
			options.permissionPromptToolName = "stdio"
		}

		// Build transport config
		config := buildTransportConfig(options, "", true)

		// Create transport
		t := transport.NewSubprocessCLITransport(config)

		// Connect
		if err := t.Connect(ctx); err != nil {
			errChan <- err
			return
		}
		defer t.Close()

		// Create query handler
		q := protocol.NewQuery(protocol.QueryConfig{
			Transport:     t,
			IsStreaming:   true,
			CanUseTool:    convertCanUseTool(options.canUseTool),
			Hooks:         convertHooks(options.hooks),
			SDKMCPServers: extractSDKMCPServersInternal(options),
			Logger:        options.logger,
		})

		// Start reading
		if err := q.Start(ctx); err != nil {
			errChan <- err
			return
		}
		defer q.Close()

		// Initialize control protocol
		if _, err := q.Initialize(ctx, 60*time.Second); err != nil {
			errChan <- err
			return
		}

		// Stream input in background
		go func() {
			for msg := range input {
				data, err := json.Marshal(msg)
				if err != nil {
					continue
				}
				if err := t.Write(string(data) + "\n"); err != nil {
					return
				}
			}
			t.EndInput()
		}()

		// Receive messages and convert to public types
		for msg := range q.ReceiveMessages() {
			converted := convertProtocolMessage(msg)
			if converted == nil {
				continue
			}
			select {
			case msgChan <- converted:
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			}
		}

		// Check for transport errors
		select {
		case err := <-t.Errors():
			if err != nil {
				errChan <- err
			}
		default:
		}
	}()

	return msgChan, errChan
}

func buildTransportConfig(options *Options, prompt string, isStreaming bool) *transport.SubprocessConfig {
	config := &transport.SubprocessConfig{
		Prompt:      prompt,
		IsStreaming: isStreaming,

		Tools:           options.tools,
		AllowedTools:    options.allowedTools,
		DisallowedTools: options.disallowedTools,

		SystemPrompt:         options.systemPrompt,
		PermissionMode:       string(options.permissionMode),
		ContinueConversation: options.continueConversation,
		Resume:               options.resume,
		MaxTurns:             options.maxTurns,
		MaxBudgetUSD:         options.maxBudgetUSD,

		Cwd:     options.cwd,
		CLIPath: options.cliPath,
		Env:     options.env,
		Stderr:  options.stderr,
		Logger:  options.logger,

		Model:                    options.model,
		FallbackModel:            options.fallbackModel,
		IncludePartialMessages:   options.includePartialMessages,
		ForkSession:              options.forkSession,
		MaxThinkingTokens:        options.maxThinkingTokens,
		PermissionPromptToolName: options.permissionPromptToolName,
		User:                     options.user,
		AddDirs:                  options.addDirs,
		EnableFileCheckpointing:  options.enableFileCheckpointing,
		ExtraArgs:                options.extraArgs,
		MaxBufferSize:            options.maxBufferSize,
	}

	// Convert betas
	if len(options.betas) > 0 {
		config.Betas = make([]string, len(options.betas))
		for i, b := range options.betas {
			config.Betas[i] = string(b)
		}
	}

	// Convert setting sources
	if len(options.settingSources) > 0 {
		config.SettingSources = make([]string, len(options.settingSources))
		for i, s := range options.settingSources {
			config.SettingSources[i] = string(s)
		}
	}

	// Serialize MCP servers
	if len(options.mcpServers) > 0 {
		servers := make(map[string]any)
		for name, cfg := range options.mcpServers {
			switch c := cfg.(type) {
			case MCPStdioServerConfig:
				servers[name] = c.ToMap()
			case MCPSSEServerConfig:
				servers[name] = c.ToMap()
			case MCPHTTPServerConfig:
				servers[name] = c.ToMap()
			case MCPSDKServerConfig:
				servers[name] = c.ToMap()
			}
		}
		if data, err := json.Marshal(map[string]any{"mcpServers": servers}); err == nil {
			config.MCPServersJSON = string(data)
		}
	}

	// Serialize agents
	if len(options.agents) > 0 {
		agents := make(map[string]any)
		for name, agent := range options.agents {
			a := map[string]any{
				"description": agent.Description,
				"prompt":      agent.Prompt,
			}
			if len(agent.Tools) > 0 {
				a["tools"] = agent.Tools
			}
			if agent.Model != "" {
				a["model"] = agent.Model
			}
			agents[name] = a
		}
		if data, err := json.Marshal(agents); err == nil {
			config.AgentsJSON = string(data)
		}
	}

	// Serialize output format
	if options.outputFormat != nil {
		if data, err := json.Marshal(options.outputFormat); err == nil {
			config.OutputFormatJSON = string(data)
		}
	}

	// Serialize sandbox
	if options.sandbox != nil {
		if data, err := json.Marshal(options.sandbox); err == nil {
			config.SandboxJSON = string(data)
		}
	}

	// Serialize plugins
	if len(options.plugins) > 0 {
		plugins := make([]map[string]string, len(options.plugins))
		for i, p := range options.plugins {
			plugins[i] = map[string]string{
				"type": p.Type,
				"path": p.Path,
			}
		}
		if data, err := json.Marshal(plugins); err == nil {
			config.PluginsJSON = string(data)
		}
	}

	// Handle settings
	if options.settings != "" {
		config.SettingsJSON = options.settings
	}

	return config
}

// convertCanUseTool converts the public CanUseToolFunc to the internal type.
func convertCanUseTool(fn CanUseToolFunc) protocol.CanUseToolFunc {
	if fn == nil {
		return nil
	}
	return func(ctx context.Context, toolName string, input map[string]any, permCtx protocol.ToolPermissionContext) (protocol.PermissionResult, error) {
		// Convert internal context to public context
		pubCtx := ToolPermissionContext{
			Suggestions: make([]PermissionUpdate, len(permCtx.Suggestions)),
		}
		for i, s := range permCtx.Suggestions {
			pubCtx.Suggestions[i] = PermissionUpdate{
				Type: s["type"].(string),
			}
		}

		result, err := fn(ctx, toolName, input, pubCtx)
		if err != nil {
			return nil, err
		}

		// Convert public result to internal result
		switch r := result.(type) {
		case PermissionResultAllow:
			var perms []map[string]any
			if len(r.UpdatedPermissions) > 0 {
				perms = make([]map[string]any, len(r.UpdatedPermissions))
				for i, p := range r.UpdatedPermissions {
					perms[i] = p.ToMap()
				}
			}
			return protocol.PermissionResultAllow{
				UpdatedInput:       r.UpdatedInput,
				UpdatedPermissions: perms,
			}, nil
		case PermissionResultDeny:
			return protocol.PermissionResultDeny{
				Message:   r.Message,
				Interrupt: r.Interrupt,
			}, nil
		default:
			return protocol.PermissionResultAllow{}, nil
		}
	}
}

// convertHooks converts the public Hooks to the internal type.
func convertHooks(hooks *Hooks) *protocol.Hooks {
	if hooks == nil {
		return nil
	}

	result := &protocol.Hooks{}

	// Convert PreToolUse
	if len(hooks.PreToolUse) > 0 {
		result.PreToolUse = make([]protocol.HookMatcher, len(hooks.PreToolUse))
		for i, m := range hooks.PreToolUse {
			handler := m.Handler
			result.PreToolUse[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, toolUseID string) (*protocol.HookOutput, error) {
					pubInput := PreToolUseInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
						ToolName:  getStringFromMap(input, "tool_name"),
						ToolInput: getMapFromMap(input, "tool_input"),
					}
					out, err := handler(pubInput, toolUseID)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	// Convert PostToolUse
	if len(hooks.PostToolUse) > 0 {
		result.PostToolUse = make([]protocol.HookMatcher, len(hooks.PostToolUse))
		for i, m := range hooks.PostToolUse {
			handler := m.Handler
			result.PostToolUse[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, toolUseID string) (*protocol.HookOutput, error) {
					pubInput := PostToolUseInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
						ToolName:     getStringFromMap(input, "tool_name"),
						ToolInput:    getMapFromMap(input, "tool_input"),
						ToolResponse: input["tool_response"],
					}
					out, err := handler(pubInput, toolUseID)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	// Convert UserPromptSubmit
	if len(hooks.UserPromptSubmit) > 0 {
		result.UserPromptSubmit = make([]protocol.HookMatcher, len(hooks.UserPromptSubmit))
		for i, m := range hooks.UserPromptSubmit {
			handler := m.Handler
			result.UserPromptSubmit[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, _ string) (*protocol.HookOutput, error) {
					pubInput := UserPromptSubmitInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
						Prompt: getStringFromMap(input, "prompt"),
					}
					out, err := handler(pubInput)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	// Convert Stop
	if len(hooks.Stop) > 0 {
		result.Stop = make([]protocol.HookMatcher, len(hooks.Stop))
		for i, m := range hooks.Stop {
			handler := m.Handler
			result.Stop[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, _ string) (*protocol.HookOutput, error) {
					pubInput := StopInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
						StopHookActive: getBoolFromMap(input, "stop_hook_active"),
					}
					out, err := handler(pubInput)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	// Convert SubagentStop
	if len(hooks.SubagentStop) > 0 {
		result.SubagentStop = make([]protocol.HookMatcher, len(hooks.SubagentStop))
		for i, m := range hooks.SubagentStop {
			handler := m.Handler
			result.SubagentStop[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, _ string) (*protocol.HookOutput, error) {
					pubInput := SubagentStopInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
						StopHookActive: getBoolFromMap(input, "stop_hook_active"),
					}
					out, err := handler(pubInput)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	// Convert PreCompact
	if len(hooks.PreCompact) > 0 {
		result.PreCompact = make([]protocol.HookMatcher, len(hooks.PreCompact))
		for i, m := range hooks.PreCompact {
			handler := m.Handler
			result.PreCompact[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, _ string) (*protocol.HookOutput, error) {
					pubInput := PreCompactInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
						Trigger:            getStringFromMap(input, "trigger"),
						CustomInstructions: getStringFromMap(input, "custom_instructions"),
					}
					out, err := handler(pubInput)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	// Convert SessionStart
	if len(hooks.SessionStart) > 0 {
		result.SessionStart = make([]protocol.HookMatcher, len(hooks.SessionStart))
		for i, m := range hooks.SessionStart {
			handler := m.Handler
			result.SessionStart[i] = protocol.HookMatcher{
				Matcher: m.Matcher,
				Timeout: m.Timeout,
				Handler: func(input map[string]any, _ string) (*protocol.HookOutput, error) {
					pubInput := SessionStartInput{
						BaseHookInput: BaseHookInput{
							SessionID:      getStringFromMap(input, "session_id"),
							TranscriptPath: getStringFromMap(input, "transcript_path"),
							Cwd:            getStringFromMap(input, "cwd"),
							PermissionMode: getStringFromMap(input, "permission_mode"),
						},
					}
					out, err := handler(pubInput)
					if err != nil {
						return nil, err
					}
					return convertHookOutput(out), nil
				},
			}
		}
	}

	return result
}

func convertHookOutput(out *HookOutput) *protocol.HookOutput {
	if out == nil {
		return &protocol.HookOutput{Continue: true}
	}

	result := &protocol.HookOutput{
		Continue:       out.Continue,
		Decision:       out.Decision,
		Reason:         out.Reason,
		StopReason:     out.StopReason,
		SuppressOutput: out.SuppressOutput,
	}

	if out.HookSpecific != nil {
		result.HookSpecific = make(map[string]any)
		if out.HookSpecific.PermissionDecision != "" {
			result.HookSpecific["permissionDecision"] = out.HookSpecific.PermissionDecision
		}
		if out.HookSpecific.PermissionDecisionReason != "" {
			result.HookSpecific["permissionDecisionReason"] = out.HookSpecific.PermissionDecisionReason
		}
		if out.HookSpecific.UpdatedInput != nil {
			result.HookSpecific["updatedInput"] = out.HookSpecific.UpdatedInput
		}
		if out.HookSpecific.AdditionalContext != "" {
			result.HookSpecific["additionalContext"] = out.HookSpecific.AdditionalContext
		}
	}

	return result
}

func extractSDKMCPServersInternal(options *Options) map[string]protocol.MCPServerHandler {
	if options.mcpServers == nil {
		return nil
	}

	servers := make(map[string]protocol.MCPServerHandler)
	for name, cfg := range options.mcpServers {
		if sdkCfg, ok := cfg.(MCPSDKServerConfig); ok {
			servers[name] = sdkCfg.Instance
		}
	}

	if len(servers) == 0 {
		return nil
	}
	return servers
}

func getStringFromMap(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getMapFromMap(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}

func getBoolFromMap(m map[string]any, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

// convertProtocolMessage converts an internal protocol.Message to a public Message.
func convertProtocolMessage(msg protocol.Message) Message {
	switch m := msg.(type) {
	case *protocol.UserMessage:
		return &UserMessage{
			Content:         convertProtocolContentBlocks(m.Content),
			UUID:            m.UUID,
			ParentToolUseID: m.ParentToolUseID,
		}
	case *protocol.AssistantMessage:
		return &AssistantMessage{
			Content:         convertProtocolContentBlocks(m.Content),
			Model:           m.Model,
			ParentToolUseID: m.ParentToolUseID,
			Error:           AssistantMessageError(m.Error),
		}
	case *protocol.SystemMessage:
		return &SystemMessage{
			Subtype: m.Subtype,
			Data:    m.Data,
		}
	case *protocol.ResultMessage:
		return &ResultMessage{
			Subtype:          m.Subtype,
			DurationMS:       m.DurationMS,
			DurationAPIMS:    m.DurationAPIMS,
			IsError:          m.IsError,
			NumTurns:         m.NumTurns,
			SessionID:        m.SessionID,
			TotalCostUSD:     m.TotalCostUSD,
			Usage:            m.Usage,
			Result:           m.Result,
			StructuredOutput: m.StructuredOutput,
		}
	case *protocol.StreamEvent:
		return &StreamEvent{
			UUID:            m.UUID,
			SessionID:       m.SessionID,
			Event:           m.Event,
			ParentToolUseID: m.ParentToolUseID,
		}
	default:
		return nil
	}
}

// convertProtocolContentBlocks converts internal content blocks to public ones.
func convertProtocolContentBlocks(blocks []protocol.ContentBlock) []ContentBlock {
	if blocks == nil {
		return nil
	}

	result := make([]ContentBlock, 0, len(blocks))
	for _, b := range blocks {
		switch block := b.(type) {
		case *protocol.TextBlock:
			result = append(result, &TextBlock{Text: block.Text})
		case *protocol.ThinkingBlock:
			result = append(result, &ThinkingBlock{
				Thinking:  block.Thinking,
				Signature: block.Signature,
			})
		case *protocol.ToolUseBlock:
			result = append(result, &ToolUseBlock{
				ID:    block.ID,
				Name:  block.Name,
				Input: block.Input,
			})
		case *protocol.ToolResultBlock:
			result = append(result, &ToolResultBlock{
				ToolUseID: block.ToolUseID,
				Content:   block.Content,
				IsError:   block.IsError,
			})
		}
	}
	return result
}
