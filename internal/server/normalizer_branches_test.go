package server

import (
	"testing"
)

func TestNormalizer_AllEventBranches(t *testing.T) {
	// 1. parsePullRequestEvent: action="closed", merged=false (PRClosed)
	closedPayload := `{"action":"closed","number":1,"pull_request":{"merged":false,"head":{"ref":"main","sha":"sha"}},"repository":{"full_name":"o/r"},"installation":{"id":1}}`
	evt, err := parsePullRequestEvent([]byte(closedPayload))
	if err != nil || evt.EventType != EventTypePRClosed {
		t.Errorf("parsePullRequestEvent closed expected EventTypePRClosed, got %v", evt)
	}

	// 2. parsePullRequestReviewEvent: state="changes_requested"
	crPayload := `{"action":"submitted","review":{"state":"changes_requested"},"pull_request":{"number":1,"head":{"ref":"main"}},"repository":{"full_name":"o/r"},"installation":{"id":1}}`
	evt, err = parsePullRequestReviewEvent([]byte(crPayload))
	if err != nil || evt.ReviewState != "CHANGES_REQUESTED" {
		t.Errorf("parsePullRequestReviewEvent expected CHANGES_REQUESTED, got %v", evt)
	}

	// 3. parsePullRequestReviewEvent: state="commented" (pending)
	commPayload := `{"action":"submitted","review":{"state":"commented"},"pull_request":{"number":1,"head":{"ref":"main"}},"repository":{"full_name":"o/r"},"installation":{"id":1}}`
	evt, err = parsePullRequestReviewEvent([]byte(commPayload))
	if err != nil || evt.ReviewState != "PENDING" {
		t.Errorf("parsePullRequestReviewEvent expected PENDING, got %v", evt)
	}

	// 4. parseCheckRunEvent: conclusion="failure"
	failCheckPayload := `{"action":"completed","check_run":{"status":"completed","conclusion":"failure","name":"ci"},"repository":{"full_name":"o/r"},"installation":{"id":1}}`
	evt, err = parseCheckRunEvent([]byte(failCheckPayload))
	if err != nil || evt.CIState != "FAILURE" {
		t.Errorf("parseCheckRunEvent expected FAILURE, got %v", evt)
	}

	// 5. parseCheckRunEvent: conclusion="in_progress" (pending)
	pendCheckPayload := `{"action":"in_progress","check_run":{"status":"in_progress","conclusion":"","name":"ci"},"repository":{"full_name":"o/r"},"installation":{"id":1}}`
	evt, err = parseCheckRunEvent([]byte(pendCheckPayload))
	if err != nil || evt.CIState != "PENDING" {
		t.Errorf("parseCheckRunEvent expected PENDING, got %v", evt)
	}

	// 6. parseWorkflowRunEvent: conclusion="failure"
	failWfPayload := `{"action":"completed","workflow_run":{"status":"completed","conclusion":"failure","head_branch":"main"},"repository":{"full_name":"o/r"},"installation":{"id":1}}`
	evt, err = parseWorkflowRunEvent([]byte(failWfPayload))
	if err != nil || evt.CIState != "FAILURE" {
		t.Errorf("parseWorkflowRunEvent expected FAILURE, got %v", evt)
	}
}
