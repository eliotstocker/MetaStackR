package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer_Settings_ErrorBranches(t *testing.T) {
	srv := NewServer(nil, nil, "secret", nil)

	// 1. handleGetRepoSettings missing repo query param -> 400
	req1 := httptest.NewRequest("GET", "/api/v1/repos/settings", nil)
	w1 := httptest.NewRecorder()
	srv.handleGetRepoSettings(w1, req1)
	if w1.Code != http.StatusBadRequest {
		t.Errorf("handleGetRepoSettings missing repo expected 400, got %d", w1.Code)
	}

	// 2. handleGetRepoSettings db repo nil -> 500
	req2 := httptest.NewRequest("GET", "/api/v1/repos/settings?repo=owner/repo", nil)
	w2 := httptest.NewRecorder()
	srv.handleGetRepoSettings(w2, req2)
	if w2.Code != http.StatusInternalServerError {
		t.Errorf("handleGetRepoSettings db repo nil expected 500, got %d", w2.Code)
	}

	// 3. handleUpdateRepoSettings invalid body -> 400
	req3 := httptest.NewRequest("PUT", "/api/v1/repos/settings", bytes.NewReader([]byte(`{invalid-json`)))
	w3 := httptest.NewRecorder()
	srv.handleUpdateRepoSettings(w3, req3)
	if w3.Code != http.StatusBadRequest {
		t.Errorf("handleUpdateRepoSettings invalid JSON expected 400, got %d", w3.Code)
	}

	// 4. handleUpdateRepoSettings missing repo field -> 400
	req4 := httptest.NewRequest("PUT", "/api/v1/repos/settings", bytes.NewReader([]byte(`{"auto_merge_enabled": true}`)))
	w4 := httptest.NewRecorder()
	srv.handleUpdateRepoSettings(w4, req4)
	if w4.Code != http.StatusBadRequest {
		t.Errorf("handleUpdateRepoSettings missing repo field expected 400, got %d", w4.Code)
	}

	// 5. handleUpdateRepoSettings db repo nil -> 500
	req5 := httptest.NewRequest("PUT", "/api/v1/repos/settings", bytes.NewReader([]byte(`{"repo": "owner/repo"}`)))
	w5 := httptest.NewRecorder()
	srv.handleUpdateRepoSettings(w5, req5)
	if w5.Code != http.StatusInternalServerError {
		t.Errorf("handleUpdateRepoSettings db repo nil expected 500, got %d", w5.Code)
	}
}
