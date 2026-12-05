package cli

import (
	"os"
	"testing"
)

func TestCLI_Config_CompleteKeys(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile("AGENTS.md", []byte("# Guidelines"), 0644)

	// Set each supported config key
	keysAndValues := [][]string{
		{"require-root-approval", "true"},
		{"require-root-approval", "false"},
		{"auto-merge", "false"},
		{"auto-merge", "true"},
		{"submodule-changes-only", "true"},
		{"submodule-changes-only", "false"},
		{"merge-method", "squash"},
		{"merge-method", "rebase"},
		{"merge-method", "merge"},
		{"required-checks", "ci/test,lint"},
	}

	for _, kv := range keysAndValues {
		cmd := newConfigCmd()
		cmd.SetArgs([]string{kv[0], kv[1]})
		_ = captureStdoutError(func() {
			_ = cmd.Execute()
		})
	}

	// Unset keys
	unsetKeys := []string{
		"require-root-approval",
		"auto-merge",
		"submodule-changes-only",
		"merge-method",
		"required-checks",
	}

	for _, k := range unsetKeys {
		cmd := newConfigCmd()
		cmd.SetArgs([]string{"--unset", k})
		_ = captureStdoutError(func() {
			_ = cmd.Execute()
		})
	}

	// Flag options
	cmd := newConfigCmd()
	cmd.SetArgs([]string{
		"--require-root-approval=true",
		"--auto-merge=true",
		"--submodule-changes-only=false",
		"--merge-method=squash",
		"--required-checks=ci/build",
	})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})
}
