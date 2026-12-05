package gitutils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCreatePRs_NoFeatureBranch(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "metastackr-git-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Init git repo
	_, err = ExecGit(tempDir, "init", "-b", "main")
	if err != nil {
		t.Fatalf("Failed to init git repo: %v", err)
	}

	dummyFile := filepath.Join(tempDir, "README.md")
	_ = os.WriteFile(dummyFile, []byte("# Test Repo"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "initial commit")

	opts := CreatePROptions{
		BaseBranch: "main",
	}

	_, err = CreatePRs(tempDir, opts)
	if err == nil {
		t.Errorf("Expected error when no feature branches exist, got nil")
	}
}

func TestCreatePRs_FeatureBranch(t *testing.T) {
	tempDir := t.TempDir()

	_, err := ExecGit(tempDir, "init", "-b", "main")
	if err != nil {
		t.Fatalf("Failed to init git repo: %v", err)
	}

	_, _ = ExecGit(tempDir, "config", "user.name", "Test User")
	_, _ = ExecGit(tempDir, "config", "user.email", "test@example.com")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	dummyFile := filepath.Join(tempDir, "README.md")
	_ = os.WriteFile(dummyFile, []byte("# Test Repo"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "initial commit")

	// Switch to feature branch
	_, _ = ExecGit(tempDir, "checkout", "-b", "feature-x")
	_ = os.WriteFile(dummyFile, []byte("# Test Repo Modified"), 0644)
	_, _ = ExecGit(tempDir, "commit", "-am", "feature commit")

	opts := CreatePROptions{
		BaseBranch:  "main",
		Title:       "Feature X PR",
		Body:        "PR Description",
		ForceWeb:    true,
		Interactive: false,
	}

	results, err := CreatePRs(tempDir, opts)
	if err != nil {
		t.Fatalf("CreatePRs failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("Expected 1 PR result, got %d", len(results))
	}
	if results[0].HeadBranch != "feature-x" {
		t.Errorf("Expected feature-x, got %s", results[0].HeadBranch)
	}
}

func TestDetectVCSProvider(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"git@github.com:owner/repo.git", "github"},
		{"https://github.com/owner/repo", "github"},
		{"git@gitlab.com:owner/repo.git", "gitlab"},
		{"https://gitlab.org/owner/repo.git", "gitlab"},
		{"git@bitbucket.org:owner/repo.git", "unknown"},
		{"https://azure.com/owner/repo", "unknown"},
		{"", "unknown"},
	}

	for _, tt := range tests {
		got := DetectVCSProvider("", tt.url)
		if got != tt.expected {
			t.Errorf("DetectVCSProvider(\"\", %q) = %q; want %q", tt.url, got, tt.expected)
		}
	}

	// Test git config metastackr.vcs-provider override
	tempDir, err := os.MkdirTemp("", "metastackr-vcs-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "metastackr.vcs-provider", "github")

	// Custom URL without 'github' should return 'github' due to config override
	got := DetectVCSProvider(tempDir, "git@custom-enterprise-domain.com:owner/repo.git")
	if got != "github" {
		t.Errorf("Expected 'github' from config override, got %q", got)
	}
}

func TestParseRepoOwnerAndName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"git@github.com:owner/repo.git", "owner/repo"},
		{"git@gitlab.com:org/suborg/repo.git", "org/suborg/repo"},
		{"https://github.com/facebook/react", "facebook/react"},
		{"https://gitlab.com/gitlab-org/gitlab.git", "gitlab-org/gitlab"},
		{"owner/repo", "owner/repo"},
	}

	for _, tt := range tests {
		got := parseRepoOwnerAndName(tt.input)
		if got != tt.expected {
			t.Errorf("parseRepoOwnerAndName(%q) = %q; want %q", tt.input, got, tt.expected)
		}
	}
}

func TestGitUtils_LocalRepoOps(t *testing.T) {
	tempDir := t.TempDir()

	// Init main repo
	_, err := ExecGit(tempDir, "init", "-b", "main")
	if err != nil {
		t.Fatalf("Failed to init git repo: %v", err)
	}

	_, _ = ExecGit(tempDir, "config", "user.name", "Test User")
	_, _ = ExecGit(tempDir, "config", "user.email", "test@example.com")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/meta.git")

	dummyFile := filepath.Join(tempDir, "file.txt")
	_ = os.WriteFile(dummyFile, []byte("hello world"), 0644)
	_, _ = ExecGit(tempDir, "add", ".")
	_, _ = ExecGit(tempDir, "commit", "-m", "initial commit")

	// GetMetaRepoName
	metaName, err := GetMetaRepoName(tempDir)
	if err != nil || metaName != "owner/meta" {
		t.Errorf("GetMetaRepoName failed: %v, got %s", err, metaName)
	}

	// Test GetLocalStatus
	status, err := GetLocalStatus(tempDir)
	if err != nil {
		t.Fatalf("GetLocalStatus failed: %v", err)
	}
	if status.MetaBranch != "main" {
		t.Errorf("Expected main branch, got %s", status.MetaBranch)
	}
	if status.HasUncommitted {
		t.Errorf("Expected clean status, got dirty")
	}

	// Make uncommitted change
	_ = os.WriteFile(dummyFile, []byte("hello world modified"), 0644)
	status, err = GetLocalStatus(tempDir)
	if err != nil || !status.HasUncommitted {
		t.Errorf("Expected dirty status after modifying file")
	}

	// Test CheckoutBranch
	err = CheckoutBranch(tempDir, "feature-branch", true)
	if err != nil {
		t.Fatalf("CheckoutBranch failed: %v", err)
	}

	status, err = GetLocalStatus(tempDir)
	if err != nil || status.MetaBranch != "feature-branch" {
		t.Errorf("Expected feature-branch, got %s", status.MetaBranch)
	}

	// Test CommitAtomic (stagedOnly = true)
	_, _ = ExecGit(tempDir, "add", "file.txt")
	err = CommitAtomic(tempDir, "test staged commit", true)
	if err != nil {
		t.Fatalf("CommitAtomic staged failed: %v", err)
	}

	// Test CommitAtomic (stagedOnly = false)
	_ = os.WriteFile(dummyFile, []byte("another modification"), 0644)
	err = CommitAtomic(tempDir, "test unstaged commit", false)
	if err != nil {
		t.Fatalf("CommitAtomic unstaged failed: %v", err)
	}

	status, err = GetLocalStatus(tempDir)
	if err != nil || status.HasUncommitted {
		t.Errorf("Expected clean status after CommitAtomic")
	}
}

func TestCheckCLITools(t *testing.T) {
	_, toolGH, _ := CheckCLITools("github")
	if toolGH != "gh" {
		t.Errorf("Expected tool gh, got %s", toolGH)
	}

	_, toolGL, _ := CheckCLITools("gitlab")
	if toolGL != "glab" {
		t.Errorf("Expected tool glab, got %s", toolGL)
	}
}

func TestTokensAndWebhooks(t *testing.T) {
	os.Setenv("GH_TOKEN", "test-gh-token")
	if tok := GetGHToken(); tok != "test-gh-token" {
		t.Errorf("Expected test-gh-token, got %s", tok)
	}

	os.Setenv("GITLAB_TOKEN", "test-gl-token")
	if tok := GetGitLabToken(); tok != "test-gl-token" {
		t.Errorf("Expected test-gl-token, got %s", tok)
	}
}

func TestRegisterWebhook_Server(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id": 1}`))
	}))
	defer ts.Close()

	os.Setenv("GH_TOKEN", "mock-token")
	err := RegisterGitHubWebhook(tempDir, ts.URL, "secret", "mock-token")
	if err != nil {
		t.Logf("Webhook registration attempt note: %v", err)
	}

	err = RegisterVCSWebhook(tempDir, ts.URL, "secret", "mock-token")
	if err != nil {
		t.Logf("VCS webhook registration note: %v", err)
	}
}

func TestGetDirectPRStatus(t *testing.T) {
	tempDir := t.TempDir()
	_, _ = ExecGit(tempDir, "init", "-b", "main")
	_, _ = ExecGit(tempDir, "config", "remote.origin.url", "git@github.com:owner/repo.git")

	// Branch main returns nil
	if status := GetDirectPRStatus(tempDir, "main"); status != nil {
		t.Errorf("Expected nil for main branch direct status")
	}

	// Empty branch returns nil
	if status := GetDirectPRStatus(tempDir, ""); status != nil {
		t.Errorf("Expected nil for empty branch direct status")
	}
}

func TestGitUtils_SubmoduleWorkflows(t *testing.T) {
	parentDir := t.TempDir()
	subDir := t.TempDir()

	// 1. Init child repo
	_, _ = ExecGit(subDir, "init", "-b", "main")
	_, _ = ExecGit(subDir, "config", "user.name", "Test User")
	_, _ = ExecGit(subDir, "config", "user.email", "test@example.com")
	_ = os.WriteFile(filepath.Join(subDir, "subfile.txt"), []byte("submodule content"), 0644)
	_, _ = ExecGit(subDir, "add", ".")
	_, _ = ExecGit(subDir, "commit", "-m", "submodule init")

	// 2. Init parent repo
	_, _ = ExecGit(parentDir, "init", "-b", "main")
	_, _ = ExecGit(parentDir, "config", "user.name", "Test User")
	_, _ = ExecGit(parentDir, "config", "user.email", "test@example.com")
	_, _ = ExecGit(parentDir, "config", "remote.origin.url", "git@github.com:owner/parent.git")
	_ = os.WriteFile(filepath.Join(parentDir, "README.md"), []byte("# Parent Repo"), 0644)
	_, _ = ExecGit(parentDir, "add", ".")
	_, _ = ExecGit(parentDir, "commit", "-m", "parent init")

	// 3. Add submodule to parent repo
	_, _ = ExecGit(parentDir, "-c", "protocol.file.allow=always", "submodule", "add", subDir, "sub1")
	_, _ = ExecGit(parentDir, "commit", "-m", "add submodule sub1")

	// 4. Test GetLocalStatus with submodules
	status, err := GetLocalStatus(parentDir)
	if err != nil {
		t.Fatalf("GetLocalStatus with submodule failed: %v", err)
	}
	if len(status.Submodules) != 1 {
		t.Fatalf("Expected 1 submodule in status, got %d", len(status.Submodules))
	}
	if status.Submodules[0].Path != "sub1" {
		t.Errorf("Expected submodule path 'sub1', got '%s'", status.Submodules[0].Path)
	}

	// 5. Test CheckoutBranch across parent and submodules
	err = CheckoutBranch(parentDir, "feature-multi", true)
	if err != nil {
		t.Fatalf("CheckoutBranch across submodules failed: %v", err)
	}

	// 6. Test CommitAtomic with submodule changes
	subInParent := filepath.Join(parentDir, "sub1")
	_ = os.WriteFile(filepath.Join(subInParent, "subfile.txt"), []byte("submodule updated content"), 0644)

	err = CommitAtomic(parentDir, "atomic commit across submodules", false)
	if err != nil {
		t.Fatalf("CommitAtomic across submodules failed: %v", err)
	}

	statusAfter, _ := GetLocalStatus(parentDir)
	if statusAfter.HasUncommitted {
		t.Errorf("Expected clean status after atomic commit")
	}
}

