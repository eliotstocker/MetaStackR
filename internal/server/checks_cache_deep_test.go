package server

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"metastackr/internal/db"
)

func TestGitHubClient_GetInstallationToken_FullFlow_And_GetBranchHeadSHA(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New failed: %v", err)
	}
	defer sqlDB.Close()

	d := &db.DB{DB: sqlDB}
	repo := db.NewRepository(d)

	// Mock server for GitHub API
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/app/installations/999/access_tokens" {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"token":"new_inst_token_888","expires_at":"2030-01-01T00:00:00Z"}`))
		} else if r.URL.Path == "/repos/owner/repo/git/ref/heads/main" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"object":{"sha":"head_sha_999"}}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	pk, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Failed to generate RSA key: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(pk)})

	c, err := NewGitHubClientWithApp("app-123", string(pemBytes), "fallback_token")
	if err != nil {
		t.Fatalf("NewGitHubClientWithApp failed: %v", err)
	}
	c.baseURL = ts.URL
	c.SetRepository(repo)

	// 1. GetInstallationToken full flow: DB cache miss -> HTTP request -> Save to DB
	mock.ExpectQuery("SELECT token, expires_at FROM github_installation_tokens WHERE installation_id = \\$1").
		WithArgs(int64(999)).
		WillReturnRows(sqlmock.NewRows([]string{}))

	mock.ExpectExec("INSERT INTO github_installation_tokens").
		WillReturnResult(sqlmock.NewResult(1, 1))

	tok, err := c.GetInstallationToken(context.Background(), 999)
	if err != nil || tok != "new_inst_token_888" {
		t.Errorf("GetInstallationToken full flow expected 'new_inst_token_888', got tok=%s, err=%v", tok, err)
	}

	// 2. GetBranchHeadSHA success path
	sha, err := c.GetBranchHeadSHA(context.Background(), "owner/repo", "main", 0)
	if err != nil || sha != "head_sha_999" {
		t.Errorf("GetBranchHeadSHA expected 'head_sha_999', got sha=%s, err=%v", sha, err)
	}
}
