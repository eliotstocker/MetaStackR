package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRunDaemon_ExecutionAndGracefulShutdown(t *testing.T) {
	os.Setenv("PORT", "0") // Random free port
	defer os.Unsetenv("PORT")

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := runDaemon(ctx)
	if err != nil {
		t.Errorf("runDaemon expected clean shutdown, got %v", err)
	}
}
