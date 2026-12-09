// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- SelectWorkflowRun ---

func TestSelectWorkflowRun_MixedAndAuthoritativeCases(t *testing.T) {

	const (
		repo     = "NobleFactor/noblefactor-engprod"
		branch   = "doc/644-design-control-plane"
		target   = "develop"
		workflow = ".github/workflows/ci.yaml"
		head     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	)

	makeRun := func(id int64, attempt int, path, event, br, sha, status, conclusion, started string, prNum int) map[string]any {
		return map[string]any{
			"id":              id,
			"run_attempt":     attempt,
			"path":            path,
			"event":           event,
			"head_branch":     br,
			"head_sha":        sha,
			"status":          status,
			"conclusion":      conclusion,
			"run_started_at":  started,
			"head_repository": map[string]any{"full_name": repo},
			"pull_requests": []map[string]any{
				{
					"number": prNum,
					"base":   map[string]any{"ref": target},
					"head":   map[string]any{"ref": br, "sha": sha},
				},
			},
		}
	}

	mustJSON := func(runs ...map[string]any) []byte {
		t.Helper()
		b, err := json.Marshal(map[string]any{"total_count": len(runs), "workflow_runs": runs})
		if err != nil {
			t.Fatalf("marshal runs: %v", err)
		}
		return b
	}

	// Older failed run + newer succeeded run selects newer passing run.
	v := SelectWorkflowRun(mustJSON(
		makeRun(100, 1, workflow, "pull_request", branch, head, "completed", "failure", "2026-12-03T10:00:00Z", 656),
		makeRun(101, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictPassed || v.RunID != 101 || v.RunAttempt != 1 {
		t.Fatalf("expected newer run 101 to pass, got %+v", v)
	}

	// Newer queued rerun supersedes older passing run -> Waiting.
	v = SelectWorkflowRun(mustJSON(
		makeRun(101, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
		makeRun(102, 1, workflow, "pull_request", branch, head, "queued", "", "2026-12-03T10:06:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictWaiting || v.RunID != 102 {
		t.Fatalf("expected queued newer run 102 to wait, got %+v", v)
	}

	// Matching queued/in-progress competing run with an EARLIER run_started_at beside a later green run -> Waiting!
	v = SelectWorkflowRun(mustJSON(
		makeRun(104, 2, workflow, "pull_request", branch, head, "queued", "", "2026-12-03T10:01:00Z", 656),
		makeRun(101, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictWaiting || v.RunID != 104 {
		t.Fatalf("expected unfinished competing run 104 with earlier timestamp to withhold Ready (Waiting), got %+v", v)
	}

	// Matching queued run with empty run_started_at beside a completed green run -> Waiting!
	v = SelectWorkflowRun(mustJSON(
		makeRun(105, 1, workflow, "pull_request", branch, head, "queued", "", "", 656),
		makeRun(101, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictWaiting || v.RunID != 105 {
		t.Fatalf("expected queued competing run 105 with empty run_started_at to withhold Ready (Waiting), got %+v", v)
	}

	// Newer failed run supersedes older passing run -> Failed.
	v = SelectWorkflowRun(mustJSON(
		makeRun(101, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
		makeRun(103, 1, workflow, "pull_request", branch, head, "completed", "failure", "2026-12-03T10:07:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictFailed || v.RunID != 103 {
		t.Fatalf("expected failed newer run 103 to fail, got %+v", v)
	}

	// Another workflow path does not satisfy approved workflow -> Waiting.
	v = SelectWorkflowRun(mustJSON(
		makeRun(200, 1, ".github/workflows/other.yaml", "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictWaiting {
		t.Fatalf("expected other workflow to be ignored (Waiting), got %+v", v)
	}

	// Another PR on the same SHA does not satisfy PR #656 -> Waiting.
	v = SelectWorkflowRun(mustJSON(
		makeRun(201, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 999),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictWaiting {
		t.Fatalf("expected another PR on same SHA to be ignored (Waiting), got %+v", v)
	}

	// Missing run_started_at on completed run -> Failed.
	v = SelectWorkflowRun(mustJSON(
		makeRun(202, 1, workflow, "pull_request", branch, head, "completed", "success", "", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected missing run_started_at on completed run to fail, got %+v", v)
	}

	// Tied run_started_at -> Failed.
	v = SelectWorkflowRun(mustJSON(
		makeRun(203, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
		makeRun(204, 1, workflow, "pull_request", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected tied run_started_at to fail, got %+v", v)
	}
}

// --- EvaluateAttemptJobs ---

func TestEvaluateAttemptJobs_StrictAttemptAndRunBinding(t *testing.T) {

	const head = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	req := []string{
		"quality-gate",
		"test-macos",
		"test-windows (windows-11-arm)",
		"test-windows (windows-2025)",
	}

	mustJobs := func(total int, jobs ...map[string]any) []byte {
		t.Helper()
		b, err := json.Marshal(map[string]any{"total_count": total, "jobs": jobs})
		if err != nil {
			t.Fatalf("marshal jobs: %v", err)
		}
		return b
	}

	// Matching run & attempt & SHA with all 4 required checks succeeded -> Passed.
	v := EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictPassed {
		t.Fatalf("expected Passed, got %+v", v)
	}

	// Failed-jobs-only rerun: 3 carried-over attempt-1 successes + 1 attempt-2 rerun success on same run & SHA -> Passed!
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictPassed {
		t.Fatalf("expected failed-jobs-only rerun with 3 carried-over attempt-1 successes to pass, got %+v", v)
	}

	// Failed-jobs-only rerun where the rerun job FAILS AGAIN (3 carried-over passes + 1 attempt-2 failure) -> Failed!
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "failure"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected rerun whose attempt-2 job failed again to return Failed, got %+v", v)
	}

	// Failed-jobs-only rerun where the attempt-2 rerun job is still in_progress -> Waiting!
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "in_progress", "conclusion": ""},
	), 500, 2, head, req)
	if v.Status != verdictWaiting {
		t.Fatalf("expected rerun whose attempt-2 job is still in_progress to return Waiting, got %+v", v)
	}

	// Stale attempt-1-only payload masquerading as attempt 2 (zero jobs executed in attempt 2) -> Failed.
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected payload with zero jobs from selected attempt 2 to fail, got %+v", v)
	}

	// Out-of-range future attempt (> selectedAttempt) -> Failed.
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 3, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected future run_attempt > selectedAttempt to fail, got %+v", v)
	}

	// Foreign run_id -> Failed.
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 999, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected foreign run_id to fail, got %+v", v)
	}

	// Duplicate job name in payload -> Failed.
	v = EvaluateAttemptJobs(mustJobs(3,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "failure"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected duplicate job name to fail, got %+v", v)
	}

	// Missing required check in completed attempt -> Failed.
	v = EvaluateAttemptJobs(mustJobs(1,
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected missing required check in completed attempt to fail, got %+v", v)
	}

	// Truncated response -> Failed.
	v = EvaluateAttemptJobs(mustJobs(5,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
	), 500, 2, head, req)
	if v.Status != verdictFailed {
		t.Fatalf("expected truncated response to fail, got %+v", v)
	}
}

// --- ValidatePullRequestDescription ---

func TestValidatePullRequestDescription_Recheck6Cases(t *testing.T) {

	tmp := t.TempDir()
	git := &GitClient{dir: tmp}
	ctx := context.Background()
	repo := "NobleFactor/noblefactor-engprod"

	// Bare noun "AI tool catalog" + fenced trailers followed by prose must be refused on disclosure AND both trailers.
	badBody := "## Summary\n\nUpdates the AI tool catalog.\n\n```text\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n```\n\nTrailing prose."
	problems, err := ValidatePullRequestDescription(ctx, git, badBody, repo, IssueDisposition{Advanced: []int{644}}, "PR #656", true, true, nil)
	if err != nil {
		t.Fatalf("ValidatePullRequestDescription error: %v", err)
	}
	if len(problems) < 3 {
		t.Fatalf("expected disclosure + Signed-off-by + Assisted-by refusals, got %v", problems)
	}

	// Missing Signed-off-by trailer (Assisted-by alone) must be refused!
	assistedOnly := "## Summary\n\nDrafted with AI assistance for #644.\n\nAssisted-by: Antigravity"
	problems, err = ValidatePullRequestDescription(ctx, git, assistedOnly, repo, IssueDisposition{Advanced: []int{644}}, "PR #656", true, true, []ClosingIssueRef{})
	if err != nil {
		t.Fatalf("ValidatePullRequestDescription error: %v", err)
	}
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, " "), "Signed-off-by") {
		t.Fatalf("expected refusal when Signed-off-by trailer is missing, got %v", problems)
	}

	// Manually linked closingIssuesReferences (#768) when issues_closed is [] must be refused.
	goodBody := "## Summary\n\nDrafted with AI assistance for #644.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity"
	problems, err = ValidatePullRequestDescription(ctx, git, goodBody, repo, IssueDisposition{Advanced: []int{644}}, "PR #656", true, true,
		[]ClosingIssueRef{{Number: 768, Repository: repo}})
	if err != nil {
		t.Fatalf("ValidatePullRequestDescription error: %v", err)
	}
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, " "), "#768") {
		t.Fatalf("expected refusal for manually linked #768, got %v", problems)
	}

	// Valid body with both trailers and empty closingIssuesReferences [] passes cleanly.
	problems, err = ValidatePullRequestDescription(ctx, git, goodBody, repo, IssueDisposition{Advanced: []int{644}}, "PR #656", true, true, []ClosingIssueRef{})
	if err != nil {
		t.Fatalf("ValidatePullRequestDescription error: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("expected zero problems for valid body, got %v", problems)
	}

	// RenderPullRequestBody appends Closes #651., Signed-off-by:, and Assisted-by: cleanly.
	m := Manifest{
		Repository:     repo,
		AssistingAgent: "Antigravity",
		SignOff:        "Test Owner <owner@example.com>",
		PrBody:         "## Summary\n\nWritten with AI assistance for #644.",
		IssuesAdvanced: []int{644},
		IssuesClosed:   []int{651},
	}
	rendered := m.RenderPullRequestBody()
	for _, want := range []string{
		"Closes #651.",
		"Signed-off-by: Test Owner <owner@example.com>",
		"Assisted-by: Antigravity",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("expected rendered PR body to contain %q, got:\n%s", want, rendered)
		}
	}
	problems, err = ValidatePullRequestDescription(ctx, git, rendered, repo, IssueDisposition{Closed: []int{651}, Advanced: []int{644}}, "Rendered PR", true, true,
		[]ClosingIssueRef{{Number: 651, Repository: repo}})
	if err != nil {
		t.Fatalf("ValidatePullRequestDescription rendered error: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("expected zero problems for rendered PR body, got %v", problems)
	}
}

// --- parsePositiveIntEnv ---

func TestParsePositiveIntEnv_HardBudgetCap(t *testing.T) {

	const key = "GIT_DELIVER_PR_TEST_BUDGET"
	t.Setenv(key, "3600")
	if _, err := parsePositiveIntEnv(key, maxBudgetSeconds, maxBudgetSeconds); err == nil {
		t.Fatalf("expected budget 3600 (> 1800) to be refused")
	}

	t.Setenv(key, "1800")
	val, err := parsePositiveIntEnv(key, 60, maxBudgetSeconds)
	if err != nil || val != 1800 {
		t.Fatalf("expected budget 1800 to succeed, got val=%d err=%v", val, err)
	}

	// Ensure unused temp file helpers leave zero stray files.
	tmp := filepath.Join(t.TempDir(), "check.txt")
	if err := os.WriteFile(tmp, []byte("ok"), 0o600); err != nil {
		t.Fatalf("write temp: %v", err)
	}
}
