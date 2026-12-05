package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestServer_GitLabOAuth_Handlers(t *testing.T) {
	srv := NewServer(nil, nil, "secret", nil)

	// 1. handleGitLabOAuthLogin without GITLAB_CLIENT_ID -> 500
	os.Unsetenv("GITLAB_CLIENT_ID")
	req := httptest.NewRequest("GET", "/oauth/gitlab/login", nil)
	w := httptest.NewRecorder()
	srv.handleGitLabOAuthLogin(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("handleGitLabOAuthLogin missing client_id expected 500, got %d", w.Code)
	}

	// 2. handleGitLabOAuthLogin with GITLAB_CLIENT_ID -> 302 Redirect
	os.Setenv("GITLAB_CLIENT_ID", "test_client_id")
	req = httptest.NewRequest("GET", "/oauth/gitlab/login", nil)
	w = httptest.NewRecorder()
	srv.handleGitLabOAuthLogin(w, req)
	if w.Code != http.StatusFound {
		t.Errorf("handleGitLabOAuthLogin with client_id expected 302, got %d", w.Code)
	}

	// 3. handleGitLabOAuthCallback with error param -> 400
	req = httptest.NewRequest("GET", "/oauth/gitlab/callback?error=access_denied&error_description=user_canceled", nil)
	w = httptest.NewRecorder()
	srv.handleGitLabOAuthCallback(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleGitLabOAuthCallback with error param expected 400, got %d", w.Code)
	}

	// 4. handleGitLabOAuthCallback without code -> 400
	req = httptest.NewRequest("GET", "/oauth/gitlab/callback", nil)
	w = httptest.NewRecorder()
	srv.handleGitLabOAuthCallback(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("handleGitLabOAuthCallback missing code expected 400, got %d", w.Code)
	}

	// 5. handleGitLabOAuthCallback without credentials -> 500
	os.Unsetenv("GITLAB_CLIENT_SECRET")
	req = httptest.NewRequest("GET", "/oauth/gitlab/callback?code=test_code", nil)
	w = httptest.NewRecorder()
	srv.handleGitLabOAuthCallback(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("handleGitLabOAuthCallback missing credentials expected 500, got %d", w.Code)
	}
}
