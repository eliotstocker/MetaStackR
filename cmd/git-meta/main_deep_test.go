package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func captureStdoutMain(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

func TestGitMeta_Main_Help_And_Version(t *testing.T) {
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	os.Args = []string{"git-meta", "--help"}
	outHelp := captureStdoutMain(func() {
		_ = runMain()
	})
	if outHelp == "" {
		t.Errorf("Expected help output")
	}

	os.Args = []string{"git-meta", "version"}
	outVer := captureStdoutMain(func() {
		_ = runMain()
	})
	if outVer == "" {
		t.Errorf("Expected version output")
	}

	os.Args = []string{"git-meta", "invalid-subcommand-xyz"}
	err := runMain()
	if err == nil {
		t.Errorf("Expected error for invalid subcommand")
	}
}
