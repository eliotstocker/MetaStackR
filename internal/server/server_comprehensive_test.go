package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func TestServer_ComprehensiveEndpoints(t *testing.T) {
	srv, _, mock, cleanup := newTestServer(t)
	defer cleanup()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	now := time.Now()
	metaRepoID := uuid.New()
	metaPRID := uuid.New()

	// 1. handleTrackRepo - Success
	mock.ExpectQuery("INSERT INTO tracked_meta_repos").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(metaRepoID, now))

	trackBody := map[string]interface{}{"full_name": "owner/repo", "vcs_provider": "github"}
	trackJSON, _ := json.Marshal(trackBody)
	reqTrack := httptest.NewRequest(http.MethodPost, "/api/v1/repos/track", bytes.NewReader(trackJSON))
	wTrack := httptest.NewRecorder()
	mux.ServeHTTP(wTrack, reqTrack)
	if wTrack.Code != http.StatusCreated && wTrack.Code != http.StatusOK {
		t.Errorf("handleTrackRepo expected 201 Created or 200 OK, got %d: %s", wTrack.Code, wTrack.Body.String())
	}

	// 2. handleTrackRepo - Missing repo_full_name error
	reqTrackErr := httptest.NewRequest(http.MethodPost, "/api/v1/repos/track", bytes.NewReader([]byte("{}")))
	wTrackErr := httptest.NewRecorder()
	mux.ServeHTTP(wTrackErr, reqTrackErr)
	if wTrackErr.Code != http.StatusBadRequest {
		t.Errorf("handleTrackRepo expected 400 Bad Request for missing repo_full_name, got %d", wTrackErr.Code)
	}

	// 3. handleGetRepoSettings - Success
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(metaRepoID, "owner", "repo", "owner/repo", "123", true, true, false, true, true, "github", 0, "", nil, "merge", now))

	reqSettings := httptest.NewRequest(http.MethodGet, "/api/v1/repos/settings?repo=owner/repo", nil)
	wSettings := httptest.NewRecorder()
	mux.ServeHTTP(wSettings, reqSettings)
	if wSettings.Code != http.StatusOK {
		t.Errorf("handleGetRepoSettings expected 200 OK, got %d", wSettings.Code)
	}

	// 4. handleGetRepoSettings - Missing repo param
	reqSettingsErr := httptest.NewRequest(http.MethodGet, "/api/v1/repos/settings", nil)
	wSettingsErr := httptest.NewRecorder()
	mux.ServeHTTP(wSettingsErr, reqSettingsErr)
	if wSettingsErr.Code != http.StatusBadRequest {
		t.Errorf("handleGetRepoSettings expected 400 Bad Request, got %d", wSettingsErr.Code)
	}

	// 5. handlePRStatusQuery - Missing branch
	reqStatusNoBranch := httptest.NewRequest(http.MethodGet, "/api/v1/prs/status?repo=owner/repo", nil)
	wStatusNoBranch := httptest.NewRecorder()
	mux.ServeHTTP(wStatusNoBranch, reqStatusNoBranch)
	if wStatusNoBranch.Code != http.StatusOK {
		t.Errorf("handlePRStatusQuery expected 200 OK for missing branch, got %d", wStatusNoBranch.Code)
	}

	// 7. evaluateMetaPRReadiness test
	metaPR := &db.MetaPR{
		ID:               metaPRID,
		PRNumber:         10,
		MetaRepoFullName: "owner/repo",
		BranchName:       "feat-readiness",
		Status:           "OPEN",
	}
	srv.evaluateMetaPRReadiness(context.Background(), metaPR)
}
