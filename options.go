package claude

import (
	"log/slog"
)

// PermissionMode represents the permission mode for tool execution.
type PermissionMode string

const (
	PermissionModeDefault           PermissionMode = "default"
	PermissionModeAcceptEdits       PermissionMode = "acceptEdits"
	PermissionModePlan              PermissionMode = "plan"
	PermissionModeBypassPermissions PermissionMode = "bypassPermissions"
)

// Options holds all configuration options for the SDK.
type Options struct {
	// Tool configuration
	tools           []string
	allowedTools    []string
	disallowedTools []string

	// Session control
	systemPrompt         string
	systemPromptPreset   *SystemPromptPreset
	permissionMode       PermissionMode
	continueConversation bool
	resume               string
	maxTurns             *int
	maxBudgetUSD         *float64

	// MCP and plugins
	mcpServers map[string]MCPServerConfig
	plugins    []PluginConfig

	// Hooks and permission callback
	hooks      *Hooks
	canUseTool CanUseToolFunc

	// Environment configuration
	cwd     string
	cliPath string
	env     map[string]string

	// Logging and debugging
	logger *slog.Logger
	stderr func(string)

	// Advanced options
	model                     string
	fallbackModel             string
	betas                     []SdkBeta
	outputFormat              map[string]any
	enableFileCheckpointing   bool
	includePartialMessages    bool
	forkSession               bool
	agents                    map[string]AgentDefinition
	settingSources            []SettingSource
	sandbox                   *SandboxSettings
	maxThinkingTokens         *int
	permissionPromptToolName  string
	user                      string
	addDirs                   []string
	settings                  string
	extraArgs                 map[string]string
	maxBufferSize             int
}

// Option is a functional option for configuring the SDK.
type Option func(*Options)

// applyOptions applies all options and returns the configured Options.
func applyOptions(opts ...Option) *Options {
	o := &Options{
		env:       make(map[string]string),
		extraArgs: make(map[string]string),
	}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// WithModel sets the model to use.
func WithModel(model string) Option {
	return func(o *Options) {
		o.model = model
	}
}

// WithFallbackModel sets the fallback model.
func WithFallbackModel(model string) Option {
	return func(o *Options) {
		o.fallbackModel = model
	}
}

// WithMaxTurns sets the maximum number of turns.
func WithMaxTurns(n int) Option {
	return func(o *Options) {
		o.maxTurns = &n
	}
}

// WithMaxBudgetUSD sets the maximum budget in USD.
func WithMaxBudgetUSD(budget float64) Option {
	return func(o *Options) {
		o.maxBudgetUSD = &budget
	}
}

// WithTools sets the base tools to use.
func WithTools(tools ...string) Option {
	return func(o *Options) {
		o.tools = tools
	}
}

// WithAllowedTools sets the allowed tools.
func WithAllowedTools(tools ...string) Option {
	return func(o *Options) {
		o.allowedTools = tools
	}
}

// WithDisallowedTools sets the disallowed tools.
func WithDisallowedTools(tools ...string) Option {
	return func(o *Options) {
		o.disallowedTools = tools
	}
}

// WithPermissionMode sets the permission mode.
func WithPermissionMode(mode PermissionMode) Option {
	return func(o *Options) {
		o.permissionMode = mode
	}
}

// WithSystemPrompt sets the system prompt.
func WithSystemPrompt(prompt string) Option {
	return func(o *Options) {
		o.systemPrompt = prompt
	}
}

// WithSystemPromptPreset sets the system prompt preset.
func WithSystemPromptPreset(preset *SystemPromptPreset) Option {
	return func(o *Options) {
		o.systemPromptPreset = preset
	}
}

// WithMCPServers sets the MCP server configurations.
func WithMCPServers(servers map[string]MCPServerConfig) Option {
	return func(o *Options) {
		o.mcpServers = servers
	}
}

// WithPlugins sets the plugin configurations.
func WithPlugins(plugins ...PluginConfig) Option {
	return func(o *Options) {
		o.plugins = plugins
	}
}

// WithHooks sets the hook configurations.
func WithHooks(hooks *Hooks) Option {
	return func(o *Options) {
		o.hooks = hooks
	}
}

// WithCanUseTool sets the tool permission callback.
func WithCanUseTool(fn CanUseToolFunc) Option {
	return func(o *Options) {
		o.canUseTool = fn
	}
}

// WithLogger sets the logger.
func WithLogger(logger *slog.Logger) Option {
	return func(o *Options) {
		o.logger = logger
	}
}

// WithStderr sets the stderr callback.
func WithStderr(fn func(string)) Option {
	return func(o *Options) {
		o.stderr = fn
	}
}

// WithWorkingDir sets the working directory.
func WithWorkingDir(dir string) Option {
	return func(o *Options) {
		o.cwd = dir
	}
}

// WithCLIPath sets the path to the Claude CLI.
func WithCLIPath(path string) Option {
	return func(o *Options) {
		o.cliPath = path
	}
}

// WithEnv sets environment variables.
func WithEnv(env map[string]string) Option {
	return func(o *Options) {
		for k, v := range env {
			o.env[k] = v
		}
	}
}

// WithContinueConversation enables continuing a previous conversation.
func WithContinueConversation(resume bool) Option {
	return func(o *Options) {
		o.continueConversation = resume
	}
}

// WithResume sets the session ID to resume.
func WithResume(sessionID string) Option {
	return func(o *Options) {
		o.resume = sessionID
	}
}

// WithBetas enables beta features.
func WithBetas(betas ...SdkBeta) Option {
	return func(o *Options) {
		o.betas = betas
	}
}

// WithOutputFormat sets the output format for structured outputs.
func WithOutputFormat(format map[string]any) Option {
	return func(o *Options) {
		o.outputFormat = format
	}
}

// WithFileCheckpointing enables file checkpointing.
func WithFileCheckpointing(enabled bool) Option {
	return func(o *Options) {
		o.enableFileCheckpointing = enabled
	}
}

// WithPartialMessages enables partial message streaming.
func WithPartialMessages(enabled bool) Option {
	return func(o *Options) {
		o.includePartialMessages = enabled
	}
}

// WithForkSession enables forking the session.
func WithForkSession(enabled bool) Option {
	return func(o *Options) {
		o.forkSession = enabled
	}
}

// WithAgents sets the agent definitions.
func WithAgents(agents map[string]AgentDefinition) Option {
	return func(o *Options) {
		o.agents = agents
	}
}

// WithSettingSources sets the setting sources.
func WithSettingSources(sources ...SettingSource) Option {
	return func(o *Options) {
		o.settingSources = sources
	}
}

// WithSandbox sets the sandbox settings.
func WithSandbox(sandbox *SandboxSettings) Option {
	return func(o *Options) {
		o.sandbox = sandbox
	}
}

// WithMaxThinkingTokens sets the maximum thinking tokens.
func WithMaxThinkingTokens(tokens int) Option {
	return func(o *Options) {
		o.maxThinkingTokens = &tokens
	}
}

// WithPermissionPromptToolName sets the permission prompt tool name.
func WithPermissionPromptToolName(name string) Option {
	return func(o *Options) {
		o.permissionPromptToolName = name
	}
}

// WithUser sets the user identifier.
func WithUser(user string) Option {
	return func(o *Options) {
		o.user = user
	}
}

// WithAddDirs adds additional directories.
func WithAddDirs(dirs ...string) Option {
	return func(o *Options) {
		o.addDirs = dirs
	}
}

// WithSettings sets the settings path or JSON.
func WithSettings(settings string) Option {
	return func(o *Options) {
		o.settings = settings
	}
}

// WithExtraArgs sets extra CLI arguments.
func WithExtraArgs(args map[string]string) Option {
	return func(o *Options) {
		for k, v := range args {
			o.extraArgs[k] = v
		}
	}
}

// WithMaxBufferSize sets the maximum buffer size for CLI stdout.
func WithMaxBufferSize(size int) Option {
	return func(o *Options) {
		o.maxBufferSize = size
	}
}

// clone creates a copy of the options.
func (o *Options) clone() *Options {
	if o == nil {
		return &Options{
			env:       make(map[string]string),
			extraArgs: make(map[string]string),
		}
	}

	clone := *o

	// Deep copy maps
	if o.env != nil {
		clone.env = make(map[string]string, len(o.env))
		for k, v := range o.env {
			clone.env[k] = v
		}
	}

	if o.extraArgs != nil {
		clone.extraArgs = make(map[string]string, len(o.extraArgs))
		for k, v := range o.extraArgs {
			clone.extraArgs[k] = v
		}
	}

	// Deep copy slices
	if o.tools != nil {
		clone.tools = make([]string, len(o.tools))
		copy(clone.tools, o.tools)
	}

	if o.allowedTools != nil {
		clone.allowedTools = make([]string, len(o.allowedTools))
		copy(clone.allowedTools, o.allowedTools)
	}

	if o.disallowedTools != nil {
		clone.disallowedTools = make([]string, len(o.disallowedTools))
		copy(clone.disallowedTools, o.disallowedTools)
	}

	return &clone
}
