package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSetupDaemon_Full(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	t.Setenv("PORT", "9876")
	t.Setenv("WEBHOOK_SECRET", "test_secret")
	t.Setenv("GH_TOKEN", "test_gh_token")
	t.Setenv("APP_ID", "12345")
	t.Setenv("PRIVATE_KEY", "invalid_pem_key")

	httpServer, srv, engine := setupDaemon(ctx)
	if httpServer == nil || srv == nil || engine == nil {
		t.Fatalf("setupDaemon returned nil components")
	}

	if httpServer.Addr != ":9876" {
		t.Errorf("Expected addr :9876, got %s", httpServer.Addr)
	}

	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	httpServer.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for /healthz, got %d", w.Code)
	}
}
