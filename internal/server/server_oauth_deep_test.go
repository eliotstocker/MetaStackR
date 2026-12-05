package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"metastackr/internal/db"
)

type mockRoundTripper struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.fn(req)
}

func TestServer_GitLabOAuthCallback_SuccessFlow(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	os.Setenv("GITLAB_CLIENT_ID", "test_client_id")
	os.Setenv("GITLAB_CLIENT_SECRET", "test_client_secret")
	defer func() {
		os.Unsetenv("GITLAB_CLIENT_ID")
		os.Unsetenv("GITLAB_CLIENT_SECRET")
	}()

	origTransport := http.DefaultClient.Transport
	defer func() { http.DefaultClient.Transport = origTransport }()

	// Mock token exchange response and user profile response
	http.DefaultClient.Transport = &mockRoundTripper{
		fn: func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			if req.URL.Path == "/oauth/token" {
				rec.WriteHeader(http.StatusOK)
				_, _ = rec.Write([]byte(`{"access_token":"gl_access_999","refresh_token":"gl_refresh_999","token_type":"bearer"}`))
			} else if req.URL.Path == "/api/v4/user" {
				rec.WriteHeader(http.StatusOK)
				_, _ = rec.Write([]byte(`{"id":123,"username":"gitlab_user","name":"GitLab User"}`))
			} else {
				rec.WriteHeader(http.StatusNotFound)
			}
			resp := rec.Result()
			return resp, nil
		},
	}

	mock.ExpectExec("INSERT INTO user_vcs_tokens").
		WithArgs("gitlab", "gitlab_user", "gl_access_999", "gl_refresh_999", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := httptest.NewRequest("GET", "/oauth/gitlab/callback?code=valid_auth_code", nil)
	w := httptest.NewRecorder()
	srv.handleGitLabOAuthCallback(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("handleGitLabOAuthCallback success flow expected 200, got %d", w.Code)
	}
}

func TestServer_GetOrRefreshUserGitLabToken_RefreshFlow(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)
	srv := NewServer(repo, nil, "secret", nil)

	os.Setenv("GITLAB_CLIENT_ID", "test_client_id")
	os.Setenv("GITLAB_CLIENT_SECRET", "test_client_secret")
	defer func() {
		os.Unsetenv("GITLAB_CLIENT_ID")
		os.Unsetenv("GITLAB_CLIENT_SECRET")
	}()

	origTransport := http.DefaultClient.Transport
	defer func() { http.DefaultClient.Transport = origTransport }()

	http.DefaultClient.Transport = &mockRoundTripper{
		fn: func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			if req.URL.Path == "/oauth/token" {
				rec.WriteHeader(http.StatusOK)
				_, _ = rec.Write([]byte(`{"access_token":"new_refreshed_access","refresh_token":"new_refreshed_refresh"}`))
			} else {
				rec.WriteHeader(http.StatusNotFound)
			}
			return rec.Result(), nil
		},
	}

	oldTime := time.Now().Add(-2 * time.Hour)

	mock.ExpectQuery("SELECT access_token, COALESCE\\(refresh_token, ''\\), updated_at FROM user_vcs_tokens").
		WithArgs("gitlab_user").
		WillReturnRows(sqlmock.NewRows([]string{"access_token", "refresh_token", "updated_at"}).
			AddRow("old_access", "old_refresh", oldTime))

	mock.ExpectExec("INSERT INTO user_vcs_tokens").
		WithArgs("gitlab", "gitlab_user", "new_refreshed_access", "new_refreshed_refresh", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	tok, err := srv.getOrRefreshUserGitLabToken(httptest.NewRequest("GET", "/", nil).Context(), "gitlab_user")
	if err != nil || tok != "new_refreshed_access" {
		t.Errorf("getOrRefreshUserGitLabToken refreshed expected 'new_refreshed_access', got tok=%s, err=%v", tok, err)
	}
}
