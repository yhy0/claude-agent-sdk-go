package claude

import (
	"log/slog"
	"os"
	"testing"
)

func TestWithModel(t *testing.T) {
	opts := applyOptions(WithModel("claude-3-opus"))

	if opts.model != "claude-3-opus" {
		t.Errorf("model = %s, want claude-3-opus", opts.model)
	}
}

func TestWithMaxTurns(t *testing.T) {
	opts := applyOptions(WithMaxTurns(10))

	if opts.maxTurns == nil || *opts.maxTurns != 10 {
		t.Errorf("maxTurns = %v, want 10", opts.maxTurns)
	}
}

func TestWithMaxBudgetUSD(t *testing.T) {
	opts := applyOptions(WithMaxBudgetUSD(5.0))

	if opts.maxBudgetUSD == nil || *opts.maxBudgetUSD != 5.0 {
		t.Errorf("maxBudgetUSD = %v, want 5.0", opts.maxBudgetUSD)
	}
}

func TestWithSystemPrompt(t *testing.T) {
	opts := applyOptions(WithSystemPrompt("Be helpful"))

	if opts.systemPrompt != "Be helpful" {
		t.Errorf("systemPrompt = %s, want Be helpful", opts.systemPrompt)
	}
}

func TestWithPermissionMode(t *testing.T) {
	opts := applyOptions(WithPermissionMode(PermissionModeBypassPermissions))

	if opts.permissionMode != PermissionModeBypassPermissions {
		t.Errorf("permissionMode = %s, want %s", opts.permissionMode, PermissionModeBypassPermissions)
	}
}

func TestWithAllowedTools(t *testing.T) {
	opts := applyOptions(WithAllowedTools("Read", "Write", "Bash"))

	if len(opts.allowedTools) != 3 {
		t.Errorf("allowedTools length = %d, want 3", len(opts.allowedTools))
	}

	expected := []string{"Read", "Write", "Bash"}
	for i, tool := range expected {
		if opts.allowedTools[i] != tool {
			t.Errorf("allowedTools[%d] = %s, want %s", i, opts.allowedTools[i], tool)
		}
	}
}

func TestWithDisallowedTools(t *testing.T) {
	opts := applyOptions(WithDisallowedTools("Bash"))

	if len(opts.disallowedTools) != 1 {
		t.Errorf("disallowedTools length = %d, want 1", len(opts.disallowedTools))
	}

	if opts.disallowedTools[0] != "Bash" {
		t.Errorf("disallowedTools[0] = %s, want Bash", opts.disallowedTools[0])
	}
}

func TestWithWorkingDir(t *testing.T) {
	opts := applyOptions(WithWorkingDir("/tmp"))

	if opts.cwd != "/tmp" {
		t.Errorf("cwd = %s, want /tmp", opts.cwd)
	}
}

func TestWithCLIPath(t *testing.T) {
	opts := applyOptions(WithCLIPath("/usr/local/bin/claude"))

	if opts.cliPath != "/usr/local/bin/claude" {
		t.Errorf("cliPath = %s, want /usr/local/bin/claude", opts.cliPath)
	}
}

func TestWithEnv(t *testing.T) {
	env := map[string]string{
		"FOO": "bar",
		"BAZ": "qux",
	}
	opts := applyOptions(WithEnv(env))

	if len(opts.env) != 2 {
		t.Errorf("env length = %d, want 2", len(opts.env))
	}

	if opts.env["FOO"] != "bar" {
		t.Errorf("env[FOO] = %s, want bar", opts.env["FOO"])
	}
}

func TestWithContinueConversation(t *testing.T) {
	opts := applyOptions(WithContinueConversation(true))

	if !opts.continueConversation {
		t.Error("continueConversation = false, want true")
	}
}

func TestWithResume(t *testing.T) {
	opts := applyOptions(WithResume("session-123"))

	if opts.resume != "session-123" {
		t.Errorf("resume = %s, want session-123", opts.resume)
	}
}

func TestWithLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	opts := applyOptions(WithLogger(logger))

	if opts.logger != logger {
		t.Error("logger not set correctly")
	}
}

func TestWithFallbackModel(t *testing.T) {
	opts := applyOptions(WithFallbackModel("claude-3-sonnet"))

	if opts.fallbackModel != "claude-3-sonnet" {
		t.Errorf("fallbackModel = %s, want claude-3-sonnet", opts.fallbackModel)
	}
}

func TestWithBetas(t *testing.T) {
	opts := applyOptions(WithBetas(SdkBetaContext1M))

	if len(opts.betas) != 1 {
		t.Errorf("betas length = %d, want 1", len(opts.betas))
	}
}

func TestWithPartialMessages(t *testing.T) {
	opts := applyOptions(WithPartialMessages(true))

	if !opts.includePartialMessages {
		t.Error("includePartialMessages = false, want true")
	}
}

func TestWithMaxThinkingTokens(t *testing.T) {
	opts := applyOptions(WithMaxThinkingTokens(1000))

	if opts.maxThinkingTokens == nil || *opts.maxThinkingTokens != 1000 {
		t.Errorf("maxThinkingTokens = %v, want 1000", opts.maxThinkingTokens)
	}
}

func TestWithAddDirs(t *testing.T) {
	opts := applyOptions(WithAddDirs("/home/user/project", "/tmp/data"))

	if len(opts.addDirs) != 2 {
		t.Errorf("addDirs length = %d, want 2", len(opts.addDirs))
	}
}

func TestMultipleOptions(t *testing.T) {
	opts := applyOptions(
		WithModel("claude-3-opus"),
		WithMaxTurns(5),
		WithSystemPrompt("Be concise"),
		WithAllowedTools("Read"),
	)

	if opts.model != "claude-3-opus" {
		t.Errorf("model = %s, want claude-3-opus", opts.model)
	}

	if opts.maxTurns == nil || *opts.maxTurns != 5 {
		t.Errorf("maxTurns = %v, want 5", opts.maxTurns)
	}

	if opts.systemPrompt != "Be concise" {
		t.Errorf("systemPrompt = %s, want Be concise", opts.systemPrompt)
	}

	if len(opts.allowedTools) != 1 || opts.allowedTools[0] != "Read" {
		t.Errorf("allowedTools = %v, want [Read]", opts.allowedTools)
	}
}

func TestOptionsClone(t *testing.T) {
	original := applyOptions(
		WithModel("claude-3-opus"),
		WithMaxTurns(5),
	)

	cloned := original.clone()

	// Modify original
	original.model = "modified"

	// Cloned should be unchanged
	if cloned.model != "claude-3-opus" {
		t.Errorf("cloned model = %s, want claude-3-opus", cloned.model)
	}
}
