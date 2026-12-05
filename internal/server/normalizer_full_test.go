package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestNormalizer_FullCoverage(t *testing.T) {
	secret := "secret123"
	payload := []byte(`{"test": "data"}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	validSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	// 1. VerifySignature
	if !VerifySignature(secret, payload, validSig) {
		t.Errorf("VerifySignature failed for valid sig")
	}

	if VerifySignature(secret, payload, "sha256=invalid") {
		t.Errorf("VerifySignature expected false for invalid sig")
	}

	// 2. ParseGitHubWebhook - PR events
	prOpenedPayload := []byte(`{
		"action": "opened",
		"number": 1,
		"pull_request": {
			"number": 1,
			"head": {"ref": "feat-a", "sha": "sha1"},
			"base": {"ref": "main"},
			"state": "open",
			"draft": false,
			"merged": false
		},
		"repository": {"full_name": "owner/repo"}
	}`)

	evtOpen, err := ParseGitHubWebhook("pull_request", prOpenedPayload)
	if err != nil || evtOpen.EventType != EventTypePROpened {
		t.Errorf("ParseGitHubWebhook pull_request opened failed: %v", err)
	}

	prClosedPayload := []byte(`{
		"action": "closed",
		"number": 1,
		"pull_request": {
			"number": 1,
			"head": {"ref": "feat-a", "sha": "sha1"},
			"base": {"ref": "main"},
			"state": "closed",
			"draft": false,
			"merged": true
		},
		"repository": {"full_name": "owner/repo"}
	}`)

	evtClosed, err := ParseGitHubWebhook("pull_request", prClosedPayload)
	if err != nil || evtClosed.EventType != EventTypePRMerged {
		t.Errorf("ParseGitHubWebhook pull_request merged failed: %v", err)
	}

	// 3. ParseGitHubWebhook - Review events
	reviewPayload := []byte(`{
		"action": "submitted",
		"review": {"state": "approved"},
		"pull_request": {
			"number": 2,
			"head": {"ref": "feat-b", "sha": "sha2"}
		},
		"repository": {"full_name": "owner/repo"}
	}`)

	evtReview, err := ParseGitHubWebhook("pull_request_review", reviewPayload)
	if err != nil || evtReview.EventType != EventTypeReview {
		t.Errorf("ParseGitHubWebhook pull_request_review failed: %v", err)
	}

	// 4. ParseGitHubWebhook - Check Run events
	checkRunPayload := []byte(`{
		"action": "completed",
		"check_run": {
			"name": "ci/test",
			"status": "completed",
			"conclusion": "success",
			"head_sha": "sha3",
			"check_suite": {"head_branch": "feat-c"}
		},
		"repository": {"full_name": "owner/repo"}
	}`)

	evtCheck, err := ParseGitHubWebhook("check_run", checkRunPayload)
	if err != nil || evtCheck.EventType != EventTypeCheckStatus {
		t.Errorf("ParseGitHubWebhook check_run failed: %v", err)
	}

	// 5. ParseGitHubWebhook - Workflow Run events
	workflowRunPayload := []byte(`{
		"action": "completed",
		"workflow_run": {
			"name": "CI",
			"status": "completed",
			"conclusion": "success",
			"head_sha": "sha4",
			"head_branch": "feat-d"
		},
		"repository": {"full_name": "owner/repo"}
	}`)

	evtWorkflow, err := ParseGitHubWebhook("workflow_run", workflowRunPayload)
	if err != nil || evtWorkflow.EventType != EventTypeCheckStatus {
		t.Errorf("ParseGitHubWebhook workflow_run failed: %v", err)
	}
}
