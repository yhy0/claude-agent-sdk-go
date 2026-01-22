package claude

import (
	"errors"
	"fmt"
)

// Sentinel errors for use with errors.Is
var (
	ErrCLINotFound  = errors.New("claude code CLI not found")
	ErrConnection   = errors.New("connection error")
	ErrProcess      = errors.New("process error")
	ErrJSONDecode   = errors.New("JSON decode error")
	ErrMessageParse = errors.New("message parse error")
	ErrNotConnected = errors.New("not connected")
	ErrTimeout      = errors.New("timeout")
)

// CLINotFoundError is returned when the Claude Code CLI cannot be found.
type CLINotFoundError struct {
	CLIPath string
	Err     error
}

func (e *CLINotFoundError) Error() string {
	if e.CLIPath != "" {
		return fmt.Sprintf("claude code not found at: %s", e.CLIPath)
	}
	return "claude code not found. Install with: npm install -g @anthropic-ai/claude-code"
}

func (e *CLINotFoundError) Unwrap() error {
	return ErrCLINotFound
}

// ConnectionError is returned when there's a connection issue.
type ConnectionError struct {
	Message string
	Err     error
}

func (e *ConnectionError) Error() string {
	return e.Message
}

func (e *ConnectionError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrConnection
}

// ProcessError is returned when the CLI process fails.
type ProcessError struct {
	Message  string
	ExitCode int
	Stderr   string
	Err      error
}

func (e *ProcessError) Error() string {
	msg := e.Message
	if e.ExitCode != 0 {
		msg = fmt.Sprintf("%s (exit code: %d)", msg, e.ExitCode)
	}
	if e.Stderr != "" {
		msg = fmt.Sprintf("%s\nError output: %s", msg, e.Stderr)
	}
	return msg
}

func (e *ProcessError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrProcess
}

// JSONDecodeError is returned when JSON decoding fails.
type JSONDecodeError struct {
	Line string
	Err  error
}

func (e *JSONDecodeError) Error() string {
	preview := e.Line
	if len(preview) > 100 {
		preview = preview[:100] + "..."
	}
	return fmt.Sprintf("failed to decode JSON: %s", preview)
}

func (e *JSONDecodeError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrJSONDecode
}

// MessageParseError is returned when message parsing fails.
type MessageParseError struct {
	Message string
	Data    map[string]any
	Err     error
}

func (e *MessageParseError) Error() string {
	return e.Message
}

func (e *MessageParseError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrMessageParse
}

// NewCLINotFoundError creates a new CLINotFoundError.
func NewCLINotFoundError(cliPath string) *CLINotFoundError {
	return &CLINotFoundError{CLIPath: cliPath}
}

// NewConnectionError creates a new ConnectionError.
func NewConnectionError(message string, err error) *ConnectionError {
	return &ConnectionError{Message: message, Err: err}
}

// NewProcessError creates a new ProcessError.
func NewProcessError(message string, exitCode int, stderr string) *ProcessError {
	return &ProcessError{Message: message, ExitCode: exitCode, Stderr: stderr}
}

// NewJSONDecodeError creates a new JSONDecodeError.
func NewJSONDecodeError(line string, err error) *JSONDecodeError {
	return &JSONDecodeError{Line: line, Err: err}
}

// NewMessageParseError creates a new MessageParseError.
func NewMessageParseError(message string, data map[string]any) *MessageParseError {
	return &MessageParseError{Message: message, Data: data}
}
