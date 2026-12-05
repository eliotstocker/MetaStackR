package gitutils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestGitUtils_RegisterGitLabWebhook(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@gitlab.com:owner/repo.git")

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id": 1}`))
	}))
	defer ts.Close()

	os.Setenv("GITLAB_TOKEN", "glpat-test-token")
	err := RegisterGitLabWebhook(tempDir, ts.URL, "secret", "glpat-test-token")
	if err != nil {
		t.Logf("GitLab webhook registration note: %v", err)
	}
}

func TestGitUtils_SyncAndRebase_Full(t *testing.T) {
	parentDir := t.TempDir()
	subDir := t.TempDir()
	remoteParent := t.TempDir()
	remoteSub := t.TempDir()

	_, _ = ExecGit(remoteSub, "init", "--bare", "-b", "main")
	_, _ = ExecGit(remoteParent, "init", "--bare", "-b", "main")

	_, _ = ExecGit(subDir, "init", "-b", "main")
	_, _ = ExecGit(subDir, "config", "user.name", "Test")
	_, _ = ExecGit(subDir, "config", "user.email", "test@test.com")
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

	// Test SyncUpstream
	err := SyncUpstream(parentDir)
	if err != nil {
		t.Errorf("SyncUpstream failed: %v", err)
	}

	// Test RebaseUpstream
	err = RebaseUpstream(parentDir, "main")
	if err != nil {
		t.Errorf("RebaseUpstream failed: %v", err)
	}

	// Test CreatePRs with submodule
	_, _ = ExecGit(parentDir, "checkout", "-b", "feat-pr")
	subInParent := filepath.Join(parentDir, "sub1")
	_, _ = ExecGit(subInParent, "checkout", "-b", "feat-pr")
	_ = os.WriteFile(filepath.Join(subInParent, "subfile.txt"), []byte("sub mod"), 0644)
	_, _ = ExecGit(subInParent, "commit", "-am", "sub mod commit")

	opts := CreatePROptions{
		BaseBranch:  "main",
		Title:       "Feature PR",
		Body:        "PR Description",
		ForceWeb:    true,
		Interactive: false,
	}
	results, err := CreatePRs(parentDir, opts)
	if err != nil {
		t.Fatalf("CreatePRs with submodule failed: %v", err)
	}
	if len(results) < 1 {
		t.Errorf("Expected PR results, got %d", len(results))
	}
}

func TestGitUtils_CreatePRs_GitLabAndUnknown(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "user.name", "Test")
	_, _ = ExecGit(tempDir, "config", "user.email", "test@test.com")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@gitlab.com:owner/gl-repo.git")
	_ = os.WriteFile(filepath.Join(tempDir, "file.txt"), []byte("data"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "init")
	_, _ = ExecGit(tempDir, "checkout", "-b", "feat-gl")

	os.Setenv("GITLAB_TOKEN", "glpat-test-token")
	opts := CreatePROptions{
		BaseBranch:  "main",
		Title:       "GitLab MR",
		Body:        "MR Description",
		ForceWeb:    false,
		Interactive: false,
	}
	results, err := CreatePRs(tempDir, opts)
	if err != nil {
		t.Fatalf("CreatePRs for GitLab failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	// Unknown VCS provider
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@custom-vcs.com:owner/repo.git")
	resultsUnknown, err := CreatePRs(tempDir, opts)
	if err != nil || len(resultsUnknown) != 1 {
		t.Fatalf("CreatePRs for unknown VCS failed: %v", err)
	}
	if resultsUnknown[0].Error == "" {
		t.Errorf("Expected error for unknown VCS provider")
	}
}

func TestGitUtils_GetDirectPRStatus(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// 1. Base branch main should return nil
	status := GetDirectPRStatus(tempDir, "main")
	if status != nil {
		t.Errorf("Expected nil status for main branch")
	}

	// 2. Non-existent branch without valid remote API
	statusFeature := GetDirectPRStatus(tempDir, "feature-x")
	if statusFeature != nil {
		t.Logf("GetDirectPRStatus result: %v", statusFeature)
	}
}

func TestGitUtils_WebhookAndTokenHelpers(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// GetGitLabToken
	os.Setenv("GITLAB_TOKEN", "glpat-env-test")
	if tok := GetGitLabToken(); tok != "glpat-env-test" {
		t.Errorf("GetGitLabToken expected glpat-env-test, got %s", tok)
	}

	// hasNoUpstream
	if !hasNoUpstream(tempDir) {
		t.Errorf("hasNoUpstream expected true for new repo without upstream branch")
	}

	// RegisterVCSWebhook for GitHub
	os.Setenv("GH_TOKEN", "")
	err := RegisterVCSWebhook(tempDir, "http://localhost/target", "secret", "")
	if err == nil {
		t.Errorf("RegisterVCSWebhook expected error when GH_TOKEN is missing")
	}

	// CreatePRs in base main branch (no feature branch) -> returns error
	_, err = CreatePRs(tempDir, CreatePROptions{BaseBranch: "main"})
	if err == nil {
		t.Errorf("CreatePRs expected error when no feature branches exist")
	}

	// CreatePRs with ForceWeb: true on feature branch
	_, _ = ExecGit(tempDir, "checkout", "-b", "feat-web")
	_ = os.WriteFile(tempDir+"/web.txt", []byte("web"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "feat web commit")

	res, err := CreatePRs(tempDir, CreatePROptions{
		Title:      "Web PR Title",
		Body:       "Web PR Body",
		BaseBranch: "main",
		ForceWeb:   true,
	})
	if err != nil || len(res) == 0 {
		t.Errorf("CreatePRs ForceWeb expected web result, got err: %v", err)
	}
}

func TestGitUtils_OpenInBrowser(t *testing.T) {
	_ = OpenInBrowser("http://localhost:9999")
}
