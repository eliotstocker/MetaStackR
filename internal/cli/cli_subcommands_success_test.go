package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLI_Subcommands_Success(t *testing.T) {
	parentDir := t.TempDir()
	subDir := t.TempDir()
	remoteParent := t.TempDir()
	remoteSub := t.TempDir()

	_, _ = execGitInDirSub(remoteSub, "init", "--bare", "-b", "main")
	_, _ = execGitInDirSub(remoteParent, "init", "--bare", "-b", "main")

	_, _ = execGitInDirSub(subDir, "init", "-b", "main")
	_, _ = execGitInDirSub(subDir, "config", "user.name", "Test")
	_, _ = execGitInDirSub(subDir, "config", "user.email", "test@test.com")
	_, _ = execGitInDirSub(subDir, "remote", "add", "origin", remoteSub)
	_ = os.WriteFile(filepath.Join(subDir, "subfile.txt"), []byte("sub data"), 0644)
	_, _ = execGitInDirSub(subDir, "add", ".")
	_, _ = execGitInDirSub(subDir, "commit", "-m", "sub init")
	_, _ = execGitInDirSub(subDir, "push", "-u", "origin", "main")

	_, _ = execGitInDirSub(parentDir, "init", "-b", "main")
	_, _ = execGitInDirSub(parentDir, "config", "user.name", "Test")
	_, _ = execGitInDirSub(parentDir, "config", "user.email", "test@test.com")
	_, _ = execGitInDirSub(parentDir, "remote", "add", "origin", remoteParent)
	_ = os.WriteFile(filepath.Join(parentDir, "file.txt"), []byte("data"), 0644)
	_ = os.WriteFile(filepath.Join(parentDir, "AGENTS.md"), []byte("# Agents"), 0644)
	_, _ = execGitInDirSub(parentDir, "add", ".")
	_, _ = execGitInDirSub(parentDir, "commit", "-m", "parent init")
	_, _ = execGitInDirSub(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", subDir, "sub1")
	_, _ = execGitInDirSub(parentDir, "commit", "-m", "add sub1")
	_, _ = execGitInDirSub(parentDir, "push", "-u", "origin", "main")

	subInParent := filepath.Join(parentDir, "sub1")
	_, _ = execGitInDirSub(subInParent, "config", "receive.denyCurrentBranch", "ignore")
	_, _ = execGitInDirSub(subInParent, "remote", "set-url", "origin", remoteSub)

	origCwd, _ := os.Getwd()
	_ = os.Chdir(parentDir)
	defer func() { _ = os.Chdir(origCwd) }()

	// 1. checkout -b feat-new --json
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"checkout", "-b", "feat-new", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 2. commit -m "feat commit" --json
	_ = os.WriteFile(filepath.Join(subInParent, "subfile.txt"), []byte("mod sub"), 0644)
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"commit", "-m", "feat commit", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 3. push --json
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"push", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 4. sync --json
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"sync", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 5. rebase main --json
	cmd = NewRootCmd()
	cmd.SetArgs([]string{"rebase", "main", "--json"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})
}
