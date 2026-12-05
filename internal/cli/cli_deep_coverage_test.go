package cli

import (
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"metastackr/internal/db"
	"metastackr/internal/gitutils"
)

func TestCLI_DeepCoverage_Commands(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	_ = os.Chdir(tempDir)
	defer func() { _ = os.Chdir(origCwd) }()

	execGitInDir(tempDir, "init", "-b", "main")
	_ = os.WriteFile("AGENTS.md", []byte("# Rules"), 0644)

	// 1. init command when already initialized
	cmd := newInitCmd()
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 2. setup-webhook with missing target URL
	cmd = newSetupWebhookCmd()
	cmd.SetArgs([]string{})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 3. config command - set unknown key
	cmd = newConfigCmd()
	cmd.SetArgs([]string{"unknown.key", "val"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 4. config command - list keys
	cmd = newConfigCmd()
	cmd.SetArgs([]string{"--list"})
	_ = captureStdoutError(func() {
		_ = cmd.Execute()
	})

	// 5. renderMergedTable with all statuses
	status := &gitutils.MetaLocalStatus{
		MetaBranch: "main",
		Submodules: []gitutils.SubmoduleStatus{
			{Path: "sub1", Branch: "feat-a", UnpushedCommits: 2, HasUncommitted: true},
			{Path: "sub2", Branch: "main", UnpushedCommits: 0, HasUncommitted: false},
		},
	}

	metaPRID := uuid.New()
	now := time.Now()

	remotePRs := &RemotePRInfo{
		MetaPR: &db.MetaPR{
			ID:          metaPRID,
			PRNumber:    10,
			BranchName:  "main",
			Status:      "MERGING",
			MergeMethod: "squash",
			CreatedAt:   now,
			UpdatedAt:   now,
			ChildPRs: []db.ChildPR{
				{SubmodulePath: "sub1", PRNumber: 101, Status: "MERGED"},
				{SubmodulePath: "sub2", PRNumber: 102, Status: "FAILED"},
			},
		},
		Reachable: true,
	}

	out := captureStdoutError(func() {
		renderMergedTable(status, remotePRs)
	})
	if out == "" {
		t.Errorf("Expected output from renderMergedTable")
	}
}
