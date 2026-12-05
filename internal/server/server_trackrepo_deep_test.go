package server

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

type mockAppAccessVCS struct {
	mockPolicyVCS
}

func (m *mockAppAccessVCS) HasAppAccessToRepo(ctx context.Context, repoFullName string) (bool, int64) {
	return true, 999
}

func TestServer_HandleTrackRepo_AutoDetectGitLab_And_UserVCSToken(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	// 1. UserVCSToken lookup hit and GitLab auto-detection
	mock.ExpectQuery("SELECT access_token FROM user_vcs_tokens WHERE vcs_provider = \\$1 AND username = \\$2").
		WithArgs("gitlab", "gitlab-org").
		WillReturnRows(sqlmock.NewRows([]string{"access_token"}).AddRow("glpat_user_token_999"))

	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(uuid.New(), time.Now()))

	trackJSON := `{"full_name": "gitlab-org/meta-project", "allow_code_pull": true}`
	req := httptest.NewRequest("POST", "/api/v1/repos/track", bytes.NewReader([]byte(trackJSON)))
	w := httptest.NewRecorder()

	srv.handleTrackRepo(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("handleTrackRepo auto-detect gitlab expected 201 Created, got %d (body: %s)", w.Code, w.Body.String())
	}

	// 2. handleTrackRepo invalid name format -> 400
	reqBad := httptest.NewRequest("POST", "/api/v1/repos/track", bytes.NewReader([]byte(`{"repo": "invalidrepo"}`)))
	wBad := httptest.NewRecorder()
	srv.handleTrackRepo(wBad, reqBad)
	if wBad.Code != http.StatusBadRequest {
		t.Errorf("handleTrackRepo invalid name expected 400, got %d", wBad.Code)
	}
}
