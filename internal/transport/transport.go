// Package transport provides the transport layer for communicating with Claude Code CLI.
package transport

import "context"

// Transport is the interface for communication with Claude Code.
type Transport interface {
	// Connect establishes the connection.
	Connect(ctx context.Context) error

	// Write sends data to the transport.
	Write(data string) error

	// ReadMessages returns a channel for receiving messages.
	ReadMessages() <-chan map[string]any

	// Errors returns a channel for receiving errors.
	Errors() <-chan error

	// EndInput closes the input stream.
	EndInput() error

	// Close closes the transport.
	Close() error

	// IsReady returns whether the transport is ready.
	IsReady() bool
}
