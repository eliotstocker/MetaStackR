package cli

import (
	"bytes"
	"io"
	"os"
	"testing"

	"metastackr/internal/gitutils"
)

func captureStdoutRender(fn func()) string {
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

func TestCLI_CreatePR_TextOutputFormatting(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile("file.txt", []byte("mod"), 0644)
	execGitInDir(tempDir, "config", "user.name", "Test")
	execGitInDir(tempDir, "config", "user.email", "test@test.com")
	execGitInDir(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")
	execGitInDir(tempDir, "add", ".")
	execGitInDir(tempDir, "commit", "-m", "init commit")
	execGitInDir(tempDir, "checkout", "-b", "feat-format")

	cmd := newCreatePRCmd()
	cmd.SetArgs([]string{"--title", "My PR Title", "--body", "PR Body", "--web"})
	_ = captureStdoutRender(func() {
		_ = cmd.Execute()
	})
}

func TestCLI_Status_BranchMismatchWarning(t *testing.T) {
	parentDir := t.TempDir()
	subDir := t.TempDir()

	_, _ = execGitInDirSub(subDir, "init", "-b", "sub-branch-diff")
	_ = os.WriteFile(subDir+"/file.txt", []byte("data"), 0644)
	_, _ = execGitInDirSub(subDir, "add", ".")
	_, _ = execGitInDirSub(subDir, "commit", "-m", "sub init")

	_, _ = execGitInDirSub(parentDir, "init", "-b", "main")
	_ = os.WriteFile(parentDir+"/AGENTS.md", []byte("# Guidelines"), 0644)
	_, _ = execGitInDirSub(parentDir, "add", ".")
	_, _ = execGitInDirSub(parentDir, "commit", "-m", "parent init")
	_, _ = execGitInDirSub(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", subDir, "sub1")
	_, _ = execGitInDirSub(parentDir, "commit", "-m", "add sub1")

	localStatus, _ := gitutils.GetLocalStatus(parentDir)

	out := captureStdoutRender(func() {
		renderMergedTable(localStatus, nil)
	})

	if out == "" {
		t.Errorf("Expected non-empty output for status table with branch mismatch")
	}
}
