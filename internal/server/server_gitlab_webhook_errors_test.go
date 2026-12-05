package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer_GitLabWebhook_ErrorBranches(t *testing.T) {
	srv := NewServer(nil, nil, "global_secret", nil)

	// 1. Invalid secret token -> 401
	req1 := httptest.NewRequest("POST", "/webhooks/gitlab", bytes.NewReader([]byte(`{}`)))
	req1.Header.Set("X-Gitlab-Token", "wrong_token")
	w1 := httptest.NewRecorder()
	srv.handleGitLabWebhook(w1, req1)
	if w1.Code != http.StatusUnauthorized {
		t.Errorf("handleGitLabWebhook invalid secret expected 401, got %d", w1.Code)
	}

	// 2. Unparseable/unsupported event -> 200
	req2 := httptest.NewRequest("POST", "/webhooks/gitlab", bytes.NewReader([]byte(`{"object_kind": "unsupported"}`)))
	req2.Header.Set("X-Gitlab-Token", "global_secret")
	req2.Header.Set("X-Gitlab-Event", "Unsupported Hook")
	w2 := httptest.NewRecorder()
	srv.handleGitLabWebhook(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("handleGitLabWebhook unparseable event expected 200, got %d", w2.Code)
	}
}
