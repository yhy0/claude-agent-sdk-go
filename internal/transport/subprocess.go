package transport

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const (
	defaultMaxBufferSize     = 1024 * 1024 // 1MB
	minimumClaudeCodeVersion = "2.0.0"
)

// SubprocessConfig holds configuration for the subprocess transport.
type SubprocessConfig struct {
	// Prompt for string mode
	Prompt string

	// IsStreaming indicates streaming mode
	IsStreaming bool

	// Tool configuration
	Tools           []string
	AllowedTools    []string
	DisallowedTools []string

	// Session control
	SystemPrompt         string
	PermissionMode       string
	ContinueConversation bool
	Resume               string
	MaxTurns             *int
	MaxBudgetUSD         *float64

	// MCP servers (serialized for CLI)
	MCPServersJSON string

	// Environment
	Cwd     string
	CLIPath string
	Env     map[string]string

	// Callbacks
	Stderr func(string)
	Logger *slog.Logger

	// Advanced
	Model                    string
	FallbackModel            string
	Betas                    []string
	IncludePartialMessages   bool
	ForkSession              bool
	AgentsJSON               string
	SettingSources           []string
	SettingsJSON             string
	SandboxJSON              string
	MaxThinkingTokens        *int
	OutputFormatJSON         string
	PermissionPromptToolName string
	User                     string
	AddDirs                  []string
	PluginsJSON              string
	EnableFileCheckpointing  bool
	ExtraArgs                map[string]string
	MaxBufferSize            int
}

// SubprocessCLITransport implements Transport using Claude Code CLI subprocess.
type SubprocessCLITransport struct {
	config *SubprocessConfig

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr io.ReadCloser

	msgChan chan map[string]any
	errChan chan error

	ready  bool
	closed bool
	mu     sync.RWMutex
	wg     sync.WaitGroup

	logger *slog.Logger
}

// NewSubprocessCLITransport creates a new subprocess transport.
func NewSubprocessCLITransport(config *SubprocessConfig) *SubprocessCLITransport {
	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &SubprocessCLITransport{
		config:  config,
		msgChan: make(chan map[string]any, 100),
		errChan: make(chan error, 1),
		logger:  logger,
	}
}

// Connect starts the subprocess.
func (t *SubprocessCLITransport) Connect(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.ready {
		return nil
	}

	// Find CLI path
	cliPath, err := t.findCLI()
	if err != nil {
		return err
	}

	// Build command
	args := t.buildCommand(cliPath)

	t.cmd = exec.CommandContext(ctx, args[0], args[1:]...)

	// Set working directory
	if t.config.Cwd != "" {
		t.cmd.Dir = t.config.Cwd
	}

	// Set environment
	t.cmd.Env = os.Environ()
	for k, v := range t.config.Env {
		t.cmd.Env = append(t.cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}
	t.cmd.Env = append(t.cmd.Env, "CLAUDE_CODE_ENTRYPOINT=sdk-go")

	if t.config.EnableFileCheckpointing {
		t.cmd.Env = append(t.cmd.Env, "CLAUDE_CODE_ENABLE_SDK_FILE_CHECKPOINTING=true")
	}

	// Setup pipes
	var stdinErr, stdoutErr, stderrErr error
	t.stdin, stdinErr = t.cmd.StdinPipe()
	t.stdout, stdoutErr = t.cmd.StdoutPipe()
	t.stderr, stderrErr = t.cmd.StderrPipe()

	if stdinErr != nil || stdoutErr != nil || stderrErr != nil {
		return fmt.Errorf("failed to create pipes: stdin=%v, stdout=%v, stderr=%v", stdinErr, stdoutErr, stderrErr)
	}

	// Start process
	if err := t.cmd.Start(); err != nil {
		return &cliNotFoundError{path: cliPath, err: err}
	}

	t.ready = true

	// Start reading goroutines
	t.wg.Add(2)
	go t.readMessages()
	go t.readStderr()

	// For non-streaming mode, close stdin immediately
	if !t.config.IsStreaming {
		t.stdin.Close()
	}

	return nil
}

func (t *SubprocessCLITransport) findCLI() (string, error) {
	// Check config path first
	if t.config.CLIPath != "" {
		if _, err := os.Stat(t.config.CLIPath); err == nil {
			return t.config.CLIPath, nil
		}
		return "", &cliNotFoundError{path: t.config.CLIPath}
	}

	// Try to find in PATH
	if path, err := exec.LookPath("claude"); err == nil {
		return path, nil
	}

	// Check common locations
	home, _ := os.UserHomeDir()
	locations := []string{
		filepath.Join(home, ".npm-global/bin/claude"),
		"/usr/local/bin/claude",
		filepath.Join(home, ".local/bin/claude"),
		filepath.Join(home, "node_modules/.bin/claude"),
		filepath.Join(home, ".yarn/bin/claude"),
		filepath.Join(home, ".claude/local/claude"),
	}

	for _, loc := range locations {
		if _, err := os.Stat(loc); err == nil {
			return loc, nil
		}
	}

	return "", &cliNotFoundError{}
}

func (t *SubprocessCLITransport) buildCommand(cliPath string) []string {
	args := []string{cliPath, "--output-format", "stream-json", "--verbose"}

	// System prompt
	if t.config.SystemPrompt == "" {
		args = append(args, "--system-prompt", "")
	} else {
		args = append(args, "--system-prompt", t.config.SystemPrompt)
	}

	// Tools
	if len(t.config.Tools) > 0 {
		args = append(args, "--tools", strings.Join(t.config.Tools, ","))
	}

	if len(t.config.AllowedTools) > 0 {
		args = append(args, "--allowedTools", strings.Join(t.config.AllowedTools, ","))
	}

	if len(t.config.DisallowedTools) > 0 {
		args = append(args, "--disallowedTools", strings.Join(t.config.DisallowedTools, ","))
	}

	// Session control
	if t.config.MaxTurns != nil {
		args = append(args, "--max-turns", strconv.Itoa(*t.config.MaxTurns))
	}

	if t.config.MaxBudgetUSD != nil {
		args = append(args, "--max-budget-usd", fmt.Sprintf("%f", *t.config.MaxBudgetUSD))
	}

	if t.config.PermissionMode != "" {
		args = append(args, "--permission-mode", t.config.PermissionMode)
	}

	if t.config.ContinueConversation {
		args = append(args, "--continue")
	}

	if t.config.Resume != "" {
		args = append(args, "--resume", t.config.Resume)
	}

	// Model
	if t.config.Model != "" {
		args = append(args, "--model", t.config.Model)
	}

	if t.config.FallbackModel != "" {
		args = append(args, "--fallback-model", t.config.FallbackModel)
	}

	// Betas
	if len(t.config.Betas) > 0 {
		args = append(args, "--betas", strings.Join(t.config.Betas, ","))
	}

	// MCP servers
	if t.config.MCPServersJSON != "" {
		args = append(args, "--mcp-config", t.config.MCPServersJSON)
	}

	// Settings
	if t.config.SettingsJSON != "" {
		args = append(args, "--settings", t.config.SettingsJSON)
	}

	// Agents
	if t.config.AgentsJSON != "" {
		args = append(args, "--agents", t.config.AgentsJSON)
	}

	// Setting sources
	if len(t.config.SettingSources) > 0 {
		args = append(args, "--setting-sources", strings.Join(t.config.SettingSources, ","))
	} else {
		args = append(args, "--setting-sources", "")
	}

	// Additional directories
	for _, dir := range t.config.AddDirs {
		args = append(args, "--add-dir", dir)
	}

	// Plugins
	if t.config.PluginsJSON != "" {
		// Parse and add plugin dirs
		var plugins []map[string]string
		if err := json.Unmarshal([]byte(t.config.PluginsJSON), &plugins); err == nil {
			for _, p := range plugins {
				if p["type"] == "local" {
					args = append(args, "--plugin-dir", p["path"])
				}
			}
		}
	}

	// Permission prompt tool
	if t.config.PermissionPromptToolName != "" {
		args = append(args, "--permission-prompt-tool", t.config.PermissionPromptToolName)
	}

	// Partial messages
	if t.config.IncludePartialMessages {
		args = append(args, "--include-partial-messages")
	}

	// Fork session
	if t.config.ForkSession {
		args = append(args, "--fork-session")
	}

	// Max thinking tokens
	if t.config.MaxThinkingTokens != nil {
		args = append(args, "--max-thinking-tokens", strconv.Itoa(*t.config.MaxThinkingTokens))
	}

	// Output format (JSON schema)
	if t.config.OutputFormatJSON != "" {
		var outputFormat map[string]any
		if err := json.Unmarshal([]byte(t.config.OutputFormatJSON), &outputFormat); err == nil {
			if outputFormat["type"] == "json_schema" {
				if schema, ok := outputFormat["schema"]; ok {
					schemaJSON, _ := json.Marshal(schema)
					args = append(args, "--json-schema", string(schemaJSON))
				}
			}
		}
	}

	// Extra args
	for flag, value := range t.config.ExtraArgs {
		if value == "" {
			args = append(args, fmt.Sprintf("--%s", flag))
		} else {
			args = append(args, fmt.Sprintf("--%s", flag), value)
		}
	}

	// Input mode
	if t.config.IsStreaming {
		args = append(args, "--input-format", "stream-json")
	} else {
		args = append(args, "--print", "--", t.config.Prompt)
	}

	return args
}

func (t *SubprocessCLITransport) readMessages() {
	defer t.wg.Done()
	defer close(t.msgChan)

	scanner := bufio.NewScanner(t.stdout)
	bufSize := defaultMaxBufferSize
	if t.config.MaxBufferSize > 0 {
		bufSize = t.config.MaxBufferSize
	}
	buf := make([]byte, bufSize)
	scanner.Buffer(buf, bufSize)

	var jsonBuffer strings.Builder

	for scanner.Scan() {
		t.mu.RLock()
		closed := t.closed
		t.mu.RUnlock()
		if closed {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		jsonBuffer.WriteString(line)

		var msg map[string]any
		if err := json.Unmarshal([]byte(jsonBuffer.String()), &msg); err != nil {
			// Incomplete JSON, continue accumulating
			continue
		}

		jsonBuffer.Reset()

		select {
		case t.msgChan <- msg:
		default:
			t.logger.Warn("message channel full, dropping message")
		}
	}

	if err := scanner.Err(); err != nil {
		select {
		case t.errChan <- err:
		default:
		}
	}

	// Wait for process to finish
	if t.cmd != nil {
		if err := t.cmd.Wait(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				select {
				case t.errChan <- &processError{
					message:  "process exited with error",
					exitCode: exitErr.ExitCode(),
				}:
				default:
				}
			}
		}
	}
}

func (t *SubprocessCLITransport) readStderr() {
	defer t.wg.Done()

	scanner := bufio.NewScanner(t.stderr)
	for scanner.Scan() {
		line := scanner.Text()
		if t.config.Stderr != nil {
			t.config.Stderr(line)
		}
		t.logger.Debug("CLI stderr", "line", line)
	}
}

// Write sends data to the subprocess stdin.
func (t *SubprocessCLITransport) Write(data string) error {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.ready || t.closed {
		return fmt.Errorf("transport not ready")
	}

	if t.stdin == nil {
		return fmt.Errorf("stdin not available")
	}

	_, err := t.stdin.Write([]byte(data))
	return err
}

// ReadMessages returns the message channel.
func (t *SubprocessCLITransport) ReadMessages() <-chan map[string]any {
	return t.msgChan
}

// Errors returns the error channel.
func (t *SubprocessCLITransport) Errors() <-chan error {
	return t.errChan
}

// EndInput closes stdin.
func (t *SubprocessCLITransport) EndInput() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.stdin != nil {
		err := t.stdin.Close()
		t.stdin = nil
		return err
	}
	return nil
}

// Close closes the transport.
func (t *SubprocessCLITransport) Close() error {
	t.mu.Lock()
	t.closed = true
	t.ready = false
	t.mu.Unlock()

	if t.stdin != nil {
		t.stdin.Close()
	}

	if t.cmd != nil && t.cmd.Process != nil {
		// Try graceful termination first
		if runtime.GOOS == "windows" {
			t.cmd.Process.Kill()
		} else {
			t.cmd.Process.Signal(os.Interrupt)
		}
	}

	t.wg.Wait()
	return nil
}

// IsReady returns whether the transport is ready.
func (t *SubprocessCLITransport) IsReady() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.ready && !t.closed
}

// Error types
type cliNotFoundError struct {
	path string
	err  error
}

func (e *cliNotFoundError) Error() string {
	if e.path != "" {
		return fmt.Sprintf("claude code not found at: %s", e.path)
	}
	return "claude code not found. Install with: npm install -g @anthropic-ai/claude-code"
}

type processError struct {
	message  string
	exitCode int
}

func (e *processError) Error() string {
	return fmt.Sprintf("%s (exit code: %d)", e.message, e.exitCode)
}
