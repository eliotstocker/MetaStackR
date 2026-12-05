package server

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func createSig(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestServer_GitHubWebhooks_AllEventTypes(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// 1. Pull Request Review Event
	reviewPayload := []byte(`{
		"action": "submitted",
		"review": {"state": "approved"},
		"pull_request": {"number": 12, "head": {"ref": "feat-a"}},
		"repository": {"full_name": "owner/repo"}
	}`)
	reqReview := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(reviewPayload))
	reqReview.Header.Set("X-Hub-Signature-256", createSig("test_webhook_secret", reviewPayload))
	reqReview.Header.Set("X-GitHub-Event", "pull_request_review")
	wReview := httptest.NewRecorder()
	mux.ServeHTTP(wReview, reqReview)
	if wReview.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for pull_request_review webhook, got %d", wReview.Code)
	}

	// 2. Check Run Event
	checkRunPayload := []byte(`{
		"action": "completed",
		"check_run": {
			"name": "ci/build",
			"status": "completed",
			"conclusion": "success",
			"head_sha": "sha123",
			"check_suite": {"head_branch": "feat-a"}
		},
		"repository": {"full_name": "owner/repo"}
	}`)
	reqCheckRun := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(checkRunPayload))
	reqCheckRun.Header.Set("X-Hub-Signature-256", createSig("test_webhook_secret", checkRunPayload))
	reqCheckRun.Header.Set("X-GitHub-Event", "check_run")
	wCheckRun := httptest.NewRecorder()
	mux.ServeHTTP(wCheckRun, reqCheckRun)
	if wCheckRun.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for check_run webhook, got %d", wCheckRun.Code)
	}

	// 3. Workflow Run Event
	workflowPayload := []byte(`{
		"action": "completed",
		"workflow_run": {
			"name": "CI Pipeline",
			"status": "completed",
			"conclusion": "success",
			"head_sha": "sha123",
			"head_branch": "feat-a"
		},
		"repository": {"full_name": "owner/repo"}
	}`)
	reqWorkflow := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(workflowPayload))
	reqWorkflow.Header.Set("X-Hub-Signature-256", createSig("test_webhook_secret", workflowPayload))
	reqWorkflow.Header.Set("X-GitHub-Event", "workflow_run")
	wWorkflow := httptest.NewRecorder()
	mux.ServeHTTP(wWorkflow, reqWorkflow)
	if wWorkflow.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for workflow_run webhook, got %d", wWorkflow.Code)
	}
}

func TestServer_GitLabWebhooks_AllEvents(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// Pipeline Hook Event
	pipelinePayload := []byte(`{
		"object_kind": "merge_request",
		"object_attributes": {
			"id": 55,
			"iid": 55,
			"action": "open",
			"source_branch": "feat-b",
			"state": "opened"
		},
		"project": {"path_with_namespace": "owner/gitlab-repo"}
	}`)
	reqPipe := httptest.NewRequest(http.MethodPost, "/webhooks/gitlab", bytes.NewReader(pipelinePayload))
	reqPipe.Header.Set("X-Gitlab-Token", "test_webhook_secret")
	reqPipe.Header.Set("X-Gitlab-Event", "Merge Request Hook")
	wPipe := httptest.NewRecorder()
	mux.ServeHTTP(wPipe, reqPipe)
	if wPipe.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for GitLab pipeline webhook, got %d", wPipe.Code)
	}
}
