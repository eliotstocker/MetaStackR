package server

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestLambdaHandler_Proxy(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	handler := NewLambdaHandler(mux)
	if handler == nil {
		t.Fatalf("NewLambdaHandler returned nil")
	}

	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: "GET",
				Path:   "/healthz",
			},
		},
		RawPath: "/healthz",
	}

	resp, err := handler.Proxy(context.Background(), req)
	if err != nil {
		t.Fatalf("Proxy failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK || resp.Body != "OK" {
		t.Errorf("Proxy expected 200 OK, got %d %s", resp.StatusCode, resp.Body)
	}
}

func TestServer_VCS_Resolver_And_Tokens(t *testing.T) {
	srv, _, _, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()

	// getOrRefreshUserGitLabToken with no token
	tok, err := srv.getOrRefreshUserGitLabToken(ctx, "user1")
	if err == nil && tok != "" {
		t.Errorf("Expected empty token when user not in DB")
	}

	// VCS helper
	if vcs := srv.VCS(); vcs == nil {
		t.Errorf("Expected non-nil VCS provider")
	}
}
