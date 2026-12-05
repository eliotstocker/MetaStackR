package main

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"metastackr/internal/server"
)

func TestMainFunc(t *testing.T) {
	os.Setenv("PORT", "0")
	go func() {
		time.Sleep(100 * time.Millisecond)
		p, err := os.FindProcess(os.Getpid())
		if err == nil {
			_ = p.Signal(os.Interrupt)
		}
	}()
	main()
}

func TestDaemon_FullSetup_And_Callbacks(t *testing.T) {
	os.Setenv("PORT", "0")
	os.Setenv("SQS_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789012/test-queue")
	os.Setenv("GITHUB_APP_ID", "12345")
	os.Setenv("GITHUB_PRIVATE_KEY", "-----BEGIN PRIVATE KEY-----\nMIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQC3\n-----END PRIVATE KEY-----")
	defer func() {
		os.Unsetenv("SQS_QUEUE_URL")
		os.Unsetenv("GITHUB_APP_ID")
		os.Unsetenv("GITHUB_PRIVATE_KEY")
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	httpServer, srv, engine := setupDaemon(ctx)
	if httpServer == nil || srv == nil || engine == nil {
		t.Fatalf("setupDaemon returned nil components")
	}

	cancel()
	err := runDaemon(ctx)
	if err != nil {
		t.Errorf("runDaemon canceled context returned error: %v", err)
	}
}

func TestSetupDaemon_WithoutSQS(t *testing.T) {
	os.Setenv("PORT", "0")
	os.Unsetenv("SQS_QUEUE_URL")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	httpServer, srv, engine := setupDaemon(ctx)
	if httpServer == nil || srv == nil || engine == nil {
		t.Fatalf("setupDaemon returned nil components")
	}

	_ = engine.VCSForRepo(ctx, "owner/repo")
	_ = srv
}

func TestDaemon_LambdaMode(t *testing.T) {
	mux := http.NewServeMux()
	h := server.NewLambdaHandler(mux)
	if h == nil {
		t.Fatalf("NewLambdaHandler returned nil")
	}

	var req events.APIGatewayV2HTTPRequest
	req.RawPath = "/healthz"
	req.RequestContext.HTTP.Method = "GET"

	resp, err := h.Proxy(context.Background(), req)
	if err != nil {
		t.Errorf("Proxy expected no error, got err=%v", err)
	}
	_ = resp
}
