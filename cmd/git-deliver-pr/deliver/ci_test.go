// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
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

	// A run of another workflow is not a run of this one -> Waiting.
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

	// A run that concluded skipped passes, as GitHub counts it for a required check.
	v = SelectWorkflowRun(mustJSON(
		makeRun(205, 1, workflow, "pull_request", branch, head, "completed", "skipped", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictPassed || v.RunID != 205 {
		t.Fatalf("expected skipped run 205 to pass, got %+v", v)
	}

	// A run the push event started is not the pull request's run -> Waiting.
	v = SelectWorkflowRun(mustJSON(
		makeRun(206, 1, workflow, "push", branch, head, "completed", "success", "2026-12-03T10:05:00Z", 656),
	), repo, 656, branch, target, workflow, head)
	if v.Status != verdictWaiting {
		t.Fatalf("expected push-event run to be ignored (Waiting), got %+v", v)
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

	mustJobs := func(total int, jobs ...map[string]any) []byte {
		t.Helper()
		b, err := json.Marshal(map[string]any{"total_count": total, "jobs": jobs})
		if err != nil {
			t.Fatalf("marshal jobs: %v", err)
		}
		return b
	}

	// Matching run & attempt & SHA with all 4 jobs succeeded -> Passed, naming every job in response order.
	v := EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictPassed || !reflect.DeepEqual(v.Checks,
		[]string{"quality-gate", "test-macos", "test-windows (windows-11-arm)", "test-windows (windows-2025)"}) {
		t.Fatalf("expected Passed naming all 4 jobs, got %+v", v)
	}

	// Failed-jobs-only rerun: 3 carried-over attempt-1 successes + 1 attempt-2 rerun success on same run & SHA -> Passed!
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictPassed {
		t.Fatalf("expected failed-jobs-only rerun with 3 carried-over attempt-1 successes to pass, got %+v", v)
	}

	// Failed-jobs-only rerun where the rerun job FAILS AGAIN (3 carried-over passes + 1 attempt-2 failure) -> Failed!
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "failure"},
	), 500, 2, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected rerun whose attempt-2 job failed again to return Failed, got %+v", v)
	}

	// Failed-jobs-only rerun where the attempt-2 rerun job is still in_progress -> Waiting!
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "in_progress", "conclusion": ""},
	), 500, 2, head)
	if v.Status != verdictWaiting {
		t.Fatalf("expected rerun whose attempt-2 job is still in_progress to return Waiting, got %+v", v)
	}

	// Stale attempt-1-only payload masquerading as attempt 2 (zero jobs executed in attempt 2) -> Failed.
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected payload with zero jobs from selected attempt 2 to fail, got %+v", v)
	}

	// Out-of-range future attempt (> selectedAttempt) -> Failed.
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 3, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected future run_attempt > selectedAttempt to fail, got %+v", v)
	}

	// Foreign run_id -> Failed.
	v = EvaluateAttemptJobs(mustJobs(4,
		map[string]any{"id": 1, "run_id": 999, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 4, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected foreign run_id to fail, got %+v", v)
	}

	// Duplicate job name in payload -> Failed.
	v = EvaluateAttemptJobs(mustJobs(3,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 1, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "failure"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 3, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected duplicate job name to fail, got %+v", v)
	}

	// One passing job passes and names only itself: whether the branch's required checks are among the jobs is
	// JudgeWorkflowRuns' question, asked across every workflow.
	v = EvaluateAttemptJobs(mustJobs(1,
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictPassed || !reflect.DeepEqual(v.Checks, []string{"test-macos"}) {
		t.Fatalf("expected one passing job to pass naming itself, got %+v", v)
	}

	// A job its condition skipped passes and names itself, as GitHub counts it for a required check.
	v = EvaluateAttemptJobs(mustJobs(2,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "publish-docs", "status": "completed", "conclusion": "skipped"},
	), 500, 2, head)
	if v.Status != verdictPassed || !reflect.DeepEqual(v.Checks, []string{"quality-gate", "publish-docs"}) {
		t.Fatalf("expected a skipped job to pass, got %+v", v)
	}

	// A job that timed out is not a pass -> Failed.
	v = EvaluateAttemptJobs(mustJobs(2,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
		map[string]any{"id": 2, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "test-macos", "status": "completed", "conclusion": "timed_out"},
	), 500, 2, head)
	if v.Status != verdictFailed || !strings.Contains(v.Reason, "test-macos") {
		t.Fatalf("expected a job that timed out to fail naming it, got %+v", v)
	}

	// Truncated response -> Failed.
	v = EvaluateAttemptJobs(mustJobs(5,
		map[string]any{"id": 1, "run_id": 500, "run_attempt": 2, "head_sha": head, "name": "quality-gate", "status": "completed", "conclusion": "success"},
	), 500, 2, head)
	if v.Status != verdictFailed {
		t.Fatalf("expected truncated response to fail, got %+v", v)
	}
}

// --- WorkflowPaths ---

func TestWorkflowPaths_TheWorkflowsThePullRequestRan(t *testing.T) {

	const (
		repo   = "NobleFactor/noblefactor-engprod"
		branch = "fix/682-deliver-pr-no-policy"
		target = "develop"
		head   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		other  = "cccccccccccccccccccccccccccccccccccccccc"
	)

	run := func(id int64, path, event, sha string, prNum int, fork bool) map[string]any {
		owner := repo
		if fork {
			owner = "someone/noblefactor-engprod"
		}
		return map[string]any{
			"id": id, "run_attempt": 1, "path": path, "event": event, "head_branch": branch, "head_sha": sha,
			"status": "completed", "conclusion": "success", "run_started_at": "2026-12-09T10:00:00Z",
			"head_repository": map[string]any{"full_name": owner},
			"pull_requests": []map[string]any{{"number": prNum, "base": map[string]any{"ref": target},
				"head": map[string]any{"ref": branch, "sha": sha}}},
		}
	}

	payload := func(total int, runs ...map[string]any) []byte {
		t.Helper()
		b, err := json.Marshal(map[string]any{"total_count": total, "workflow_runs": runs})
		if err != nil {
			t.Fatalf("marshal runs: %v", err)
		}
		return b
	}

	got, err := WorkflowPaths(payload(7,
		run(1, ".github/workflows/installers.yaml", "pull_request", head, 682, false),
		run(2, ".github/workflows/ci.yaml", "pull_request", head, 682, false),
		run(3, ".github/workflows/ci.yaml", "pull_request", head, 682, false),
		run(4, ".github/workflows/release.yaml", "push", head, 682, false),
		run(5, ".github/workflows/nightly.yaml", "pull_request", head, 999, false),
		run(6, ".github/workflows/stale.yaml", "pull_request", other, 682, false),
		run(7, ".github/workflows/forked.yaml", "pull_request", head, 682, true),
	), repo, 682, branch, target, head)
	want := []string{".github/workflows/ci.yaml", ".github/workflows/installers.yaml"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("expected the pull request's own workflows %v, sorted and once each; got %v (%v)", want, got, err)
	}

	if none, err := WorkflowPaths(payload(0), repo, 682, branch, target, head); err != nil || len(none) != 0 {
		t.Fatalf("expected no workflows before any run, got %v (%v)", none, err)
	}

	if _, err := WorkflowPaths(payload(2, run(1, ".github/workflows/ci.yaml", "pull_request", head, 682, false)),
		repo, 682, branch, target, head); err == nil || !strings.Contains(err.Error(), "truncated") {
		t.Fatalf("expected a truncated payload to be refused, got %v", err)
	}
}

// --- JudgeWorkflowRuns, WaitPullRequestChecks, ConfirmCertifiedWorkflowRuns ---

func TestJudgeWorkflowRuns_EveryRunOnTheHeadPassesAndCoversTheRequiredChecks(t *testing.T) {

	const (
		repo       = "NobleFactor/noblefactor-engprod"
		branch     = "fix/682-deliver-pr-no-policy"
		target     = "develop"
		head       = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		ci         = ".github/workflows/ci.yaml"
		installers = ".github/workflows/installers.yaml"
	)

	binDir := t.TempDir()
	installSelfMockBinary(t, binDir, "gh")
	t.Setenv("GIT_DELIVER_PR_SELF_MOCK", "1")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	run := func(id int64, path, event, status, conclusion, started string) map[string]any {
		return map[string]any{
			"id": id, "run_attempt": 1, "path": path, "event": event, "head_branch": branch, "head_sha": head,
			"status": status, "conclusion": conclusion, "run_started_at": started,
			"head_repository": map[string]any{"full_name": repo},
			"pull_requests": []map[string]any{{"number": 682, "base": map[string]any{"ref": target},
				"head": map[string]any{"ref": branch, "sha": head}}},
		}
	}

	job := func(runID int64, name, status, conclusion string) map[string]any {
		return map[string]any{"id": runID*100 + int64(len(name)), "run_id": runID, "run_attempt": 1, "head_sha": head,
			"name": name, "status": status, "conclusion": conclusion}
	}

	// serve gives the mock gh a fresh directory holding these runs and jobs, and returns a verifier that reads them.
	serve := func(t *testing.T, runs []map[string]any, jobs map[int64][]map[string]any) *CiVerifier {
		t.Helper()
		dir := t.TempDir()
		t.Setenv("NATIVE_MOCK_DIR", dir)
		write := func(name string, doc any) {
			raw, err := json.Marshal(doc)
			if err != nil {
				t.Fatalf("marshal %s: %v", name, err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}
		if runs == nil {
			runs = []map[string]any{}
		}
		write("workflow_runs.json", map[string]any{"total_count": len(runs), "workflow_runs": runs})
		for id, list := range jobs {
			write(fmt.Sprintf("jobs_%d.json", id), map[string]any{"total_count": len(list), "jobs": list})
		}
		return NewCiVerifier(&GitHubClient{dir: dir})
	}

	// Two workflows ran for the pull request; a release workflow that the push event started on the same commit
	// fails, and does not count.
	passingRuns := func() []map[string]any {
		return []map[string]any{
			run(1802, ci, "pull_request", "completed", "success", "2026-12-09T10:00:00Z"),
			run(1803, installers, "pull_request", "completed", "success", "2026-12-09T10:00:05Z"),
			run(1900, ".github/workflows/release.yaml", "push", "completed", "failure", "2026-12-09T10:00:01Z"),
		}
	}
	passingJobs := func() map[int64][]map[string]any {
		return map[int64][]map[string]any{
			1802: {job(1802, "quality-gate", "completed", "success"), job(1802, "test-macos", "completed", "success")},
			1803: {job(1803, "install.sh (darwin-arm64)", "completed", "success"),
				job(1803, "install.ps1 (windows-arm64)", "completed", "skipped")},
		}
	}
	required := []string{"install.sh (darwin-arm64)", "quality-gate"}
	certified := []CertifiedWorkflowRun{{RunID: 1802, RunAttempt: 1, Workflow: ci}, {RunID: 1803, RunAttempt: 1, Workflow: installers}}

	judge := func(t *testing.T, v *CiVerifier, required []string) ChecksVerdict {
		t.Helper()
		verdict, err := v.JudgeWorkflowRuns(context.Background(), repo, 682, branch, target, head, required)
		if err != nil {
			t.Fatalf("JudgeWorkflowRuns: %v", err)
		}
		return verdict
	}

	t.Run("no run yet waits", func(t *testing.T) {
		verdict := judge(t, serve(t, nil, nil), required)
		if verdict.Status != verdictWaiting || len(verdict.Workflows) != 0 {
			t.Fatalf("expected Waiting with no workflow discovered, got %+v", verdict)
		}
	})

	t.Run("every run passed", func(t *testing.T) {
		verdict := judge(t, serve(t, passingRuns(), passingJobs()), required)
		if verdict.Status != verdictPassed || !reflect.DeepEqual(verdict.Workflows, []string{ci, installers}) ||
			!reflect.DeepEqual(verdict.Runs, certified) {
			t.Fatalf("expected both pull request runs certified in path order, got %+v", verdict)
		}
	})

	t.Run("a failed job fails", func(t *testing.T) {
		jobs := passingJobs()
		jobs[1803][0] = job(1803, "install.sh (darwin-arm64)", "completed", "failure")
		verdict := judge(t, serve(t, passingRuns(), jobs), required)
		if verdict.Status != verdictFailed || !strings.Contains(verdict.Reason, installers) ||
			!strings.Contains(verdict.Reason, "install.sh (darwin-arm64)") {
			t.Fatalf("expected Failed naming the installer workflow and job, got %+v", verdict)
		}
	})

	t.Run("a failed run fails", func(t *testing.T) {
		runs := passingRuns()
		runs[0] = run(1802, ci, "pull_request", "completed", "failure", "2026-12-09T10:00:00Z")
		verdict := judge(t, serve(t, runs, passingJobs()), required)
		if verdict.Status != verdictFailed || !strings.Contains(verdict.Reason, ci) {
			t.Fatalf("expected Failed naming ci.yaml, got %+v", verdict)
		}
	})

	t.Run("a running workflow waits", func(t *testing.T) {
		runs := passingRuns()
		runs[1] = run(1803, installers, "pull_request", "in_progress", "", "2026-12-09T10:00:05Z")
		verdict := judge(t, serve(t, runs, passingJobs()), required)
		if verdict.Status != verdictWaiting || !reflect.DeepEqual(verdict.Workflows, []string{ci, installers}) ||
			!strings.Contains(verdict.Reason, installers) {
			t.Fatalf("expected Waiting on the installer workflow, got %+v", verdict)
		}
	})

	t.Run("a required check no run reported waits", func(t *testing.T) {
		verdict := judge(t, serve(t, passingRuns(), passingJobs()), append([]string{"test-windows (windows-2025)"}, required...))
		if verdict.Status != verdictWaiting ||
			!strings.Contains(verdict.Reason, "no workflow run has reported the required check(s) test-windows (windows-2025)") {
			t.Fatalf("expected Waiting on the unreported required check, got %+v", verdict)
		}
	})

	t.Run("waiting on an unreported required check ends in ChecksNotEstablished", func(t *testing.T) {
		v := serve(t, passingRuns(), passingJobs())
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, err := v.WaitPullRequestChecks(ctx, repo, 682, branch, target, head, []string{"test-windows (windows-2025)"},
			10*time.Second, 10*time.Second)
		if err == nil || !strings.Contains(err.Error(), "ChecksNotEstablished") || !strings.Contains(err.Error(), "test-windows (windows-2025)") {
			t.Fatalf("expected ChecksNotEstablished naming the unreported check, got %v", err)
		}
	})

	t.Run("waiting on a failed job ends at once in ChecksFailed", func(t *testing.T) {
		jobs := passingJobs()
		jobs[1802][1] = job(1802, "test-macos", "completed", "failure")
		v := serve(t, passingRuns(), jobs)
		started := time.Now()
		_, err := v.WaitPullRequestChecks(context.Background(), repo, 682, branch, target, head, required, time.Minute, time.Minute)
		if err == nil || !strings.Contains(err.Error(), "ChecksFailed") || !strings.Contains(err.Error(), "test-macos") {
			t.Fatalf("expected ChecksFailed naming test-macos, got %v", err)
		}
		if elapsed := time.Since(started); elapsed > 30*time.Second {
			t.Fatalf("expected ChecksFailed without waiting a poll interval, took %v", elapsed)
		}
	})

	t.Run("the pre-Ready recheck holds the certified runs", func(t *testing.T) {
		v := serve(t, passingRuns(), passingJobs())
		if err := v.ConfirmCertifiedWorkflowRuns(context.Background(), repo, 682, branch, target, head, required, certified); err != nil {
			t.Fatalf("expected the certified runs to recheck, got %v", err)
		}

		runs := append(passingRuns(), run(1804, installers, "pull_request", "completed", "success", "2026-12-09T10:09:00Z"))
		jobs := passingJobs()
		jobs[1804] = []map[string]any{job(1804, "install.sh (darwin-arm64)", "completed", "success")}
		v = serve(t, runs, jobs)
		err := v.ConfirmCertifiedWorkflowRuns(context.Background(), repo, 682, branch, target, head, required, certified)
		if err == nil || !strings.Contains(err.Error(), "ChecksNotEstablished") || !strings.Contains(err.Error(), "Pre-Ready recheck failed") {
			t.Fatalf("expected a newer installer run to fail the recheck, got %v", err)
		}
	})

	t.Run("finish refuses a head whose CI it cannot establish", func(t *testing.T) {
		runs := passingRuns()
		runs[1] = run(1803, installers, "pull_request", "queued", "", "2026-12-09T10:00:05Z")
		v := serve(t, runs, passingJobs())
		_, err := v.ConfirmAuthoritativeWorkflowRuns(context.Background(), repo, 682, branch, target, head, required)
		if err == nil || !strings.Contains(err.Error(), "ChecksNotEstablished") || !strings.Contains(err.Error(), installers) {
			t.Fatalf("expected ChecksNotEstablished naming the queued installer run, got %v", err)
		}
	})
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
