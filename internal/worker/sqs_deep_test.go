package worker

import (
	"context"
	"testing"
)

func TestSQSWorker_Poll_CanceledContext(t *testing.T) {
	w, err := NewSQSWorker(nil, "https://sqs.us-east-1.amazonaws.com/123456789012/test-queue")
	if err != nil {
		t.Fatalf("NewSQSWorker failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Should trigger receive message error branch and return
	w.poll(ctx)
}
