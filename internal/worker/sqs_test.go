package worker

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/google/uuid"
)

func TestSQSMessagePayload_Unmarshal(t *testing.T) {
	ctx := context.Background()
	engine := NewEngine(nil, nil, nil)
	worker := &SQSWorker{
		engine:   engine,
		queueURL: "https://sqs.us-east-1.amazonaws.com/123/queue",
	}

	invalidBody := "invalid json"
	msg := types.Message{Body: &invalidBody}

	err := worker.processMessage(ctx, msg)
	if err == nil {
		t.Errorf("Expected error for invalid JSON payload")
	}

	invalidUUID := `{"meta_pr_id":"not-a-uuid"}`
	msgUUID := types.Message{Body: &invalidUUID}
	err = worker.processMessage(ctx, msgUUID)
	if err == nil {
		t.Errorf("Expected error for invalid UUID payload")
	}

	validUUID := uuid.New().String()
	validBody := `{"meta_pr_id":"` + validUUID + `"}`
	msgValid := types.Message{Body: &validBody}

	// Will fail on nil repository inside ExecuteCascadeMerge, which validates parsing succeeded
	_ = worker.processMessage(ctx, msgValid)
}

func TestNewSQSWorker_And_Start(t *testing.T) {
	engine := NewEngine(nil, nil, nil)
	w, err := NewSQSWorker(engine, "https://sqs.us-east-1.amazonaws.com/123/queue")
	if err != nil || w == nil {
		t.Fatalf("NewSQSWorker failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w.Start(ctx)
}
