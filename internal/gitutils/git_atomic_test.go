package gitutils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGitUtils_CommitAtomic_StagedAndUnstaged(t *testing.T) {
	parentDir := t.TempDir()
	subDir := t.TempDir()
	remoteParent := t.TempDir()
	remoteSub := t.TempDir()

	_, _ = ExecGit(remoteSub, "init", "--bare", "-b", "main")
	_, _ = ExecGit(remoteParent, "init", "--bare", "-b", "main")

	_, _ = ExecGit(subDir, "init", "-b", "main")
	_, _ = ExecGit(subDir, "config", "user.name", "Test")
	_, _ = ExecGit(subDir, "config", "user.email", "test@test.com")
	_, _ = ExecGit(subDir, "config", "receive.denyCurrentBranch", "ignore")
	_, _ = ExecGit(subDir, "remote", "add", "origin", remoteSub)
	_ = os.WriteFile(filepath.Join(subDir, "subfile.txt"), []byte("sub data"), 0644)
	_, _ = ExecGit(subDir, "add", ".")
	_, _ = ExecGit(subDir, "commit", "-m", "sub init")
	_, _ = ExecGit(subDir, "push", "-u", "origin", "main")

	_, _ = ExecGit(parentDir, "init", "-b", "main")
	_, _ = ExecGit(parentDir, "config", "user.name", "Test")
	_, _ = ExecGit(parentDir, "config", "user.email", "test@test.com")
	_, _ = ExecGit(parentDir, "remote", "add", "origin", remoteParent)
	_ = os.WriteFile(filepath.Join(parentDir, "file.txt"), []byte("data"), 0644)
	_, _ = ExecGit(parentDir, "add", ".")
	_, _ = ExecGit(parentDir, "commit", "-m", "parent init")
	_, _ = ExecGit(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", subDir, "sub1")
	_, _ = ExecGit(parentDir, "commit", "-m", "add sub1")
	_, _ = ExecGit(parentDir, "push", "-u", "origin", "main")

	subInParent := filepath.Join(parentDir, "sub1")
	_, _ = ExecGit(subInParent, "config", "receive.denyCurrentBranch", "ignore")
	_, _ = ExecGit(subInParent, "remote", "set-url", "origin", remoteSub)

	// 1. CommitAtomic with staged changes
	_ = os.WriteFile(filepath.Join(subInParent, "subfile.txt"), []byte("sub mod staged"), 0644)
	_, _ = ExecGit(subInParent, "add", ".")

	err := CommitAtomic(parentDir, "staged commit msg", true)
	if err != nil {
		t.Errorf("CommitAtomic staged failed: %v", err)
	}

	// 2. CommitAtomic with unstaged changes (all modified)
	_ = os.WriteFile(filepath.Join(subInParent, "subfile.txt"), []byte("sub mod unstaged"), 0644)
	_ = os.WriteFile(filepath.Join(parentDir, "file.txt"), []byte("parent mod unstaged"), 0644)

	err = CommitAtomic(parentDir, "all commit msg", false)
	if err != nil {
		t.Errorf("CommitAtomic unstaged failed: %v", err)
	}

	// 3. PushBottomUp
	err = PushBottomUp(parentDir)
	if err != nil {
		t.Errorf("PushBottomUp failed: %v", err)
	}
}
