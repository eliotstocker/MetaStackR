package main

import (
	"context"
	"os"
	"testing"
)

func TestSetupDaemon_SQSWorker(t *testing.T) {
	os.Setenv("SQS_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789012/test-queue")
	os.Setenv("APP_ID", "app-123")
	os.Setenv("PRIVATE_KEY", "invalid_pem")
	defer os.Unsetenv("SQS_QUEUE_URL")
	defer os.Unsetenv("APP_ID")
	defer os.Unsetenv("PRIVATE_KEY")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	httpServer, srv, engine := setupDaemon(ctx)
	if httpServer == nil || srv == nil || engine == nil {
		t.Fatalf("setupDaemon returned nil pointers")
	}
}
