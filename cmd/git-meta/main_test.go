package main

import (
	"os"
	"testing"
)

func TestMainCmd_AllSubcommands(t *testing.T) {
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	subcommands := [][]string{
		{"git-meta", "--version"},
		{"git-meta", "status", "--help"},
		{"git-meta", "init", "--help"},
		{"git-meta", "checkout", "--help"},
		{"git-meta", "commit", "--help"},
		{"git-meta", "push", "--help"},
		{"git-meta", "sync", "--help"},
		{"git-meta", "rebase", "--help"},
		{"git-meta", "retry-merge", "--help"},
		{"git-meta", "create-pr", "--help"},
		{"git-meta", "config", "--list"},
	}

	for _, args := range subcommands {
		os.Args = args
		_ = runMain()
	}

	// Test error branch
	os.Args = []string{"git-meta", "--invalid-flag-12345"}
	err := runMain()
	if err == nil {
		t.Errorf("runMain with invalid flag expected error, got nil")
	}

	// Test main entrypoint execution
	os.Args = []string{"git-meta", "--version"}
	main()
}
