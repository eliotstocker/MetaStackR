package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestServer_WebhooksComplete(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	srv.webhookSecret = "test_webhook_secret"

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// 1. handleGitHubWebhook - Missing signature
	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("X-GitHub-Event", "pull_request")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for missing GitHub signature, got %d", w.Code)
	}

	// 2. handleGitHubWebhook - Invalid signature
	req = httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("X-GitHub-Event", "pull_request")
	req.Header.Set("X-Hub-Signature-256", "sha256=invalid")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for invalid GitHub signature, got %d", w.Code)
	}

	// 3. handleGitHubWebhook - Event ignored (issue_comment)
	payload := []byte(`{"action": "created"}`)
	sig := calcSig(srv.webhookSecret, payload)
	req = httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "issue_comment")
	req.Header.Set("X-Hub-Signature-256", sig)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for ignored event, got %d", w.Code)
	}

	// 4. handleGitLabWebhook - Missing or invalid token
	req = httptest.NewRequest(http.MethodPost, "/webhooks/gitlab", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("X-Gitlab-Event", "Merge Request Hook")
	req.Header.Set("X-Gitlab-Token", "wrong_secret")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for wrong GitLab token, got %d", w.Code)
	}

	// 5. handleGitLabWebhook - Valid merge request hook
	glPayload := []byte(`{
		"object_kind": "merge_request",
		"event_type": "merge_request",
		"project": {"path_with_namespace": "owner/repo"},
		"object_attributes": {
			"iid": 1,
			"source_branch": "feat-gl",
			"target_branch": "main",
			"action": "open",
			"state": "opened",
			"work_in_progress": false
		}
	}`)

	now := time.Now()
	metaRepoID := uuid.New()

	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "0", true, true, false, true, false, "gitlab", 12345, "tok", nil, "merge", now))

	req = httptest.NewRequest(http.MethodPost, "/webhooks/gitlab", bytes.NewReader(glPayload))
	req.Header.Set("X-Gitlab-Event", "Merge Request Hook")
	req.Header.Set("X-Gitlab-Token", "test_webhook_secret")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 for valid GitLab webhook, got %d", w.Code)
	}
}
