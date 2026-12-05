package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"metastackr/internal/db"
)

func generateTestKey() ([]byte, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	keyBytes := x509.MarshalPKCS1PrivateKey(key)
	pemBlock := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: keyBytes,
	}
	return pem.EncodeToMemory(pemBlock), nil
}

func TestGitHubClient_GetInstallationToken_And_ForRepo(t *testing.T) {
	now := time.Now()
	repoID := uuid.New()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		if strings.Contains(r.URL.Path, "/access_tokens") {
			_, _ = w.Write([]byte(`{"token": "inst_tok_999", "expires_at": "2030-01-01T00:00:00Z"}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	key, err := generateTestKey()
	if err != nil {
		t.Fatalf("Failed to generate test RSA key: %v", err)
	}

	client, err := NewGitHubClientWithApp("app-123", string(key), "fallback_gh_tok")
	if err != nil || client == nil {
		t.Fatalf("NewGitHubClientWithApp failed: %v", err)
	}
	client.baseURL = ts.URL

	dbConn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer dbConn.Close()

	repo := db.NewRepository(&db.DB{DB: dbConn})
	client.SetRepository(repo)

	ctx := context.Background()

	// 1. GetInstallationToken - Cache hit
	mock.ExpectQuery("SELECT token FROM app_installation_tokens").
		WithArgs(int64(999)).
		WillReturnRows(sqlmock.NewRows([]string{"token"}).AddRow("cached_tok"))

	tokCache, err := client.GetInstallationToken(ctx, 999)
	if err != nil || tokCache != "cached_tok" {
		t.Errorf("GetInstallationToken cache expected cached_tok, got %s (err: %v)", tokCache, err)
	}

	// 2. GetInstallationToken - Cache miss, fetches via API and saves to DB
	mock.ExpectQuery("SELECT token FROM app_installation_tokens").
		WithArgs(int64(888)).
		WillReturnError(db.ErrNotFound)

	mock.ExpectExec("INSERT INTO app_installation_tokens").
		WithArgs(int64(888), "inst_tok_999", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	tokFresh, err := client.GetInstallationToken(ctx, 888)
	if err != nil || tokFresh != "inst_tok_999" {
		t.Errorf("GetInstallationToken fresh expected inst_tok_999, got %s (err: %v)", tokFresh, err)
	}

	// 3. GetInstallationTokenForRepo - Lookup by repoFullName
	mock.ExpectQuery("SELECT (.+) FROM tracked_meta_repos WHERE repo_full_name = \\$1").
		WithArgs("owner/repo").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "repo_owner", "repo_name", "repo_full_name", "installation_id",
			"is_enabled", "allow_code_pull", "require_root_approval", "auto_merge_enabled",
			"submodule_changes_only", "vcs_provider", "gitlab_project_id", "vcs_token",
			"required_checks", "default_merge_method", "created_at",
		}).AddRow(repoID, "owner", "repo", "owner/repo", "888", true, true, false, true, false, "github", 0, "", nil, "merge", now))

	mock.ExpectQuery("SELECT token FROM app_installation_tokens").
		WithArgs(int64(888)).
		WillReturnRows(sqlmock.NewRows([]string{"token"}).AddRow("inst_tok_999"))

	tokRepo, err := client.GetInstallationTokenForRepo(ctx, "owner/repo", 888)
	if err != nil || tokRepo != "inst_tok_999" {
		t.Errorf("GetInstallationTokenForRepo expected inst_tok_999, got %s (err: %v)", tokRepo, err)
	}
}
