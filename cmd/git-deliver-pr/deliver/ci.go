// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	verdictPassed  = "Passed"
	verdictWaiting = "Waiting"
	verdictFailed  = "Failed"
)

// CertifiedWorkflowRun identifies one verified GitHub Actions workflow run and attempt.
type CertifiedWorkflowRun struct {
	RunID      int64  `json:"run_id"`      // GitHub Actions workflow run ID
	RunAttempt int    `json:"run_attempt"` // authoritative workflow run attempt number
	Workflow   string `json:"workflow"`    // exact workflow path verified
}

// RunSelectionVerdict represents the evaluation of /actions/runs for one workflow, a specific PR, and a head SHA.
type RunSelectionVerdict struct {
	Status     string // Passed, Waiting, or Failed
	RunID      int64  // selected workflow run ID when matched
	RunAttempt int    // selected workflow run attempt when matched
	Reason     string // human-readable explanation
}

// AttemptJobsVerdict represents the evaluation of /actions/runs/{id}/attempts/{attempt}/jobs.
type AttemptJobsVerdict struct {
	Status string   // Passed, Waiting, or Failed
	Reason string   // human-readable explanation
	Checks []string // names of the jobs that passed, in response order, when Status is Passed
}

// ChecksVerdict represents the evaluation of every workflow run that a pull request's head commit started.
type ChecksVerdict struct {
	Status    string                 // Passed, Waiting, or Failed
	Workflows []string               // workflow paths with a run for the pull request at the head commit, sorted
	Runs      []CertifiedWorkflowRun // one passing run per workflow, in Workflows order, when Status is Passed
	Reason    string                 // human-readable explanation
}

// CiVerifier evaluates GitHub Actions workflow runs and attempt jobs under strict authorization rules.
type CiVerifier struct {
	gh *GitHubClient // GitHub API client
}

// region EXPORTED FUNCTIONS

// NewCiVerifier creates a CiVerifier backed by gh.
//
// Parameters:
//   - gh: GitHub client used for Actions API calls.
//
// Returns:
//   - *CiVerifier: initialized verifier.
func NewCiVerifier(gh *GitHubClient) *CiVerifier {

	return &CiVerifier{gh: gh}
}

// EvaluateAttemptJobs verifies that every job in a workflow run attempt matches the selected run, attempt, and head
// SHA, and has completed with success or skipped.
//
// Parameters:
//   - payload: raw JSON bytes returned by /actions/runs/{id}/attempts/{attempt}/jobs.
//   - selectedRunID: authoritative workflow run ID.
//   - selectedAttempt: authoritative workflow run attempt number.
//   - qualifiedHead: exact 40-char commit SHA.
//
// Returns:
//   - AttemptJobsVerdict: verdict (Passed, Waiting, or Failed) and, when Passed, the names of the jobs that passed.
func EvaluateAttemptJobs(
	payload []byte,
	selectedRunID int64,
	selectedAttempt int,
	qualifiedHead string,
) AttemptJobsVerdict {

	var resp attemptJobsResponse
	if err := json.Unmarshal(payload, &resp); err != nil {
		return AttemptJobsVerdict{Status: verdictFailed, Reason: fmt.Sprintf("invalid attempt jobs JSON: %v", err)}
	}

	if resp.TotalCount > len(resp.Jobs) {
		return AttemptJobsVerdict{
			Status: verdictFailed,
			Reason: fmt.Sprintf("attempt jobs response truncated (%d of %d jobs returned)", len(resp.Jobs), resp.TotalCount),
		}
	}

	if len(resp.Jobs) == 0 {
		return AttemptJobsVerdict{Status: verdictFailed, Reason: "authoritative workflow run attempt returned zero jobs"}
	}

	seenNames := make(map[string]bool, len(resp.Jobs))
	passedNames := make([]string, 0, len(resp.Jobs))
	hasCurrentAttemptJob := false
	var waitingNames []string

	for _, job := range resp.Jobs {
		if job.RunID != selectedRunID {
			return AttemptJobsVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("job %q belongs to run #%d, expected run #%d", job.Name, job.RunID, selectedRunID),
			}
		}

		if job.RunAttempt < 1 || job.RunAttempt > selectedAttempt {
			return AttemptJobsVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("job %q belongs to out-of-range attempt %d (expected 1..%d)", job.Name, job.RunAttempt, selectedAttempt),
			}
		}

		if job.HeadSha != qualifiedHead {
			return AttemptJobsVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("job %q ran on SHA %q, expected %s", job.Name, job.HeadSha, qualifiedHead),
			}
		}

		if seenNames[job.Name] {
			return AttemptJobsVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("duplicate job %q returned for run #%d attempt %d", job.Name, selectedRunID, selectedAttempt),
			}
		}
		seenNames[job.Name] = true

		if job.RunAttempt == selectedAttempt {
			hasCurrentAttemptJob = true
		}

		if job.Status != "completed" {
			if job.RunAttempt < selectedAttempt {
				return AttemptJobsVerdict{
					Status: verdictFailed,
					Reason: fmt.Sprintf("carried-over job %q from attempt %d is not completed (%s)", job.Name, job.RunAttempt, job.Status),
				}
			}
			waitingNames = append(waitingNames, fmt.Sprintf("%s (%s)", job.Name, job.Status))
			continue
		}

		if !passingConclusion(job.Conclusion) {
			return AttemptJobsVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("job %q on run #%d attempt %d concluded %q (expected success or skipped)",
					job.Name, selectedRunID, job.RunAttempt, job.Conclusion),
			}
		}

		passedNames = append(passedNames, job.Name)
	}

	if !hasCurrentAttemptJob {
		return AttemptJobsVerdict{
			Status: verdictFailed,
			Reason: fmt.Sprintf("run #%d attempt %d returned zero jobs executed in attempt %d", selectedRunID, selectedAttempt, selectedAttempt),
		}
	}

	if len(waitingNames) > 0 {
		return AttemptJobsVerdict{
			Status: verdictWaiting,
			Reason: "waiting for jobs to complete: " + strings.Join(waitingNames, ", "),
		}
	}

	return AttemptJobsVerdict{Status: verdictPassed, Reason: "every job passed", Checks: passedNames}
}

// SelectWorkflowRun selects the sole authoritative latest GitHub Actions workflow run for the exact workflow, PR,
// branch, target, and head SHA, withholding Ready whenever any matching run is still unfinished.
//
// Parameters:
//   - payload: raw JSON bytes from /actions/runs?head_sha=<sha>&per_page=100.
//   - repo: canonical owner/repo slug.
//   - prNumber: target pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - workflowPath: exact workflow path (e.g. .github/workflows/ci.yaml).
//   - qualifiedHead: exact 40-char commit SHA.
//
// Returns:
//   - RunSelectionVerdict: verdict (Passed, Waiting, or Failed) plus selected RunID and RunAttempt.
func SelectWorkflowRun(
	payload []byte,
	repo string,
	prNumber int,
	branch, target, workflowPath, qualifiedHead string,
) RunSelectionVerdict {

	resp, err := parseWorkflowRuns(payload)
	if err != nil {
		return RunSelectionVerdict{Status: verdictFailed, Reason: err.Error()}
	}

	var matched []parsedWorkflowRun
	var unfinished *workflowRunItem
	for _, run := range resp.WorkflowRuns {
		if run.Path != workflowPath || !workflowRunBindsPR(run, repo, prNumber, branch, target, qualifiedHead) {
			continue
		}

		if run.ID <= 0 || run.RunAttempt <= 0 {
			return RunSelectionVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("matching workflow run carries invalid id=%d or run_attempt=%d", run.ID, run.RunAttempt),
			}
		}

		if run.Status != "completed" {
			if unfinished == nil {
				copyRun := run
				unfinished = &copyRun
			}
			continue
		}

		if strings.TrimSpace(run.RunStartedAt) == "" {
			return RunSelectionVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("matching workflow run #%d is missing run_started_at; cannot order runs safely", run.ID),
			}
		}

		startedAt, err := time.Parse(time.RFC3339, run.RunStartedAt)
		if err != nil {
			return RunSelectionVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("matching workflow run #%d has invalid run_started_at %q: %v", run.ID, run.RunStartedAt, err),
			}
		}

		matched = append(matched, parsedWorkflowRun{raw: run, startedAt: startedAt.UTC()})
	}

	if unfinished != nil {
		return RunSelectionVerdict{
			Status:     verdictWaiting,
			RunID:      unfinished.ID,
			RunAttempt: unfinished.RunAttempt,
			Reason:     fmt.Sprintf("matching workflow run #%d attempt %d is still %s; withholding Ready until all matching runs finish", unfinished.ID, unfinished.RunAttempt, unfinished.Status),
		}
	}

	if len(matched) == 0 {
		return RunSelectionVerdict{
			Status: verdictWaiting,
			Reason: fmt.Sprintf("no %s pull_request workflow run found yet for #%d at %s", workflowPath, prNumber, qualifiedHead),
		}
	}

	latest := matched[0]
	tied := false
	for _, cand := range matched[1:] {
		if cand.startedAt.After(latest.startedAt) {
			latest = cand
			tied = false
		} else if cand.startedAt.Equal(latest.startedAt) {
			tied = true
		}
	}

	if tied {
		return RunSelectionVerdict{
			Status: verdictFailed,
			Reason: fmt.Sprintf("multiple %s workflow runs share identical latest run_started_at %s for #%d at %s; ambiguous authoritative run",
				workflowPath, formatUTCISO(latest.startedAt), prNumber, qualifiedHead),
		}
	}

	if !passingConclusion(latest.raw.Conclusion) {
		return RunSelectionVerdict{
			Status:     verdictFailed,
			RunID:      latest.raw.ID,
			RunAttempt: latest.raw.RunAttempt,
			Reason:     fmt.Sprintf("latest workflow run #%d attempt %d concluded %q (expected success or skipped)", latest.raw.ID, latest.raw.RunAttempt, latest.raw.Conclusion),
		}
	}

	return RunSelectionVerdict{
		Status:     verdictPassed,
		RunID:      latest.raw.ID,
		RunAttempt: latest.raw.RunAttempt,
		Reason:     fmt.Sprintf("workflow run #%d attempt %d succeeded", latest.raw.ID, latest.raw.RunAttempt),
	}
}

// WorkflowPaths returns the paths of the workflows that the pull_request event ran for the exact PR, branch, target,
// and head SHA: the workflows whose runs must all pass before the pull request is ready.
//
// Parameters:
//   - payload: raw JSON bytes from /actions/runs?head_sha=<sha>&per_page=100.
//   - repo: canonical owner/repo slug.
//   - prNumber: target pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - qualifiedHead: exact 40-char commit SHA.
//
// Returns:
//   - []string: distinct workflow paths, sorted.
//   - error: non-nil when the payload is not valid JSON or is truncated.
func WorkflowPaths(payload []byte, repo string, prNumber int, branch, target, qualifiedHead string) ([]string, error) {

	resp, err := parseWorkflowRuns(payload)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	var paths []string
	for _, run := range resp.WorkflowRuns {
		if !workflowRunBindsPR(run, repo, prNumber, branch, target, qualifiedHead) || seen[run.Path] {
			continue
		}

		seen[run.Path] = true
		paths = append(paths, run.Path)
	}

	sort.Strings(paths)
	return paths, nil
}

// endregion

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// ConfirmAuthoritativeWorkflowRuns performs a single non-polling check that every workflow run the pull request's head
// commit started has passed (used by finish, which certifies the merged head itself).
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: merged PR number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - qualifiedHead: exact 40-char published head SHA.
//   - requiredChecks: check names the target branch's rules require.
//
// Returns:
//   - []CertifiedWorkflowRun: one passing run per workflow, in workflow path order.
//   - error: refusal if passing CI cannot be established.
func (v *CiVerifier) ConfirmAuthoritativeWorkflowRuns(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, qualifiedHead string,
	requiredChecks []string,
) ([]CertifiedWorkflowRun, error) {

	verdict, err := v.JudgeWorkflowRuns(ctx, repo, prNumber, branch, target, qualifiedHead, requiredChecks)
	if err != nil {
		return nil, err
	}

	if verdict.Status != verdictPassed {
		return nil, newRefusal("ChecksNotEstablished",
			fmt.Sprintf("Passing CI for merged #%d on %s@%s could not be established (%s); refusing before any GitHub write or cleanup.",
				prNumber, repo, qualifiedHead, verdict.Reason))
	}

	return verdict.Runs, nil
}

// ConfirmCertifiedWorkflowRuns reconfirms immediately before reporting Ready that the certified runs are still the
// latest runs of every workflow on the head commit and that every one of them still passes.
//
// Parameters:
//   - ctx: context carrying the shared readiness deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - qualifiedHead: exact 40-char published head SHA.
//   - requiredChecks: check names the target branch's rules require.
//   - certified: runs certified by WaitPullRequestChecks.
//
// Returns:
//   - error: refusal if a workflow or a newer run appeared, a run changed state, or a job no longer passes.
func (v *CiVerifier) ConfirmCertifiedWorkflowRuns(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, qualifiedHead string,
	requiredChecks []string,
	certified []CertifiedWorkflowRun,
) error {

	verdict, err := v.JudgeWorkflowRuns(ctx, repo, prNumber, branch, target, qualifiedHead, requiredChecks)
	if err != nil {
		return err
	}

	if verdict.Status != verdictPassed || !sameWorkflowRuns(verdict.Runs, certified) {
		return newRefusal("ChecksNotEstablished",
			fmt.Sprintf("Pre-Ready recheck failed for #%d (certified %s; observed %s: %s).",
				prNumber, describeCiRuns(certified), verdict.Status, verdict.Reason))
	}

	return nil
}

// JudgeWorkflowRuns evaluates once every GitHub Actions workflow run that the pull_request event started for the exact
// PR, branch, target, and head SHA. It passes when the latest run of every such workflow completed with every job
// passed, and those jobs include every check the target branch's rules require.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - qualifiedHead: exact 40-char head SHA.
//   - requiredChecks: check names the target branch's rules require.
//
// Returns:
//   - ChecksVerdict: Passed with one run per workflow, Waiting while a run, job, or required check is outstanding, or
//     Failed when a run or job failed.
//   - error: non-nil when GitHub cannot be read.
func (v *CiVerifier) JudgeWorkflowRuns(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, qualifiedHead string,
	requiredChecks []string,
) (ChecksVerdict, error) {

	runsPayload, err := v.gh.GetWorkflowRuns(ctx, repo, qualifiedHead)
	if err != nil {
		return ChecksVerdict{}, err
	}

	paths, err := WorkflowPaths(runsPayload, repo, prNumber, branch, target, qualifiedHead)
	if err != nil {
		return ChecksVerdict{Status: verdictFailed, Reason: err.Error()}, nil
	}

	if len(paths) == 0 {
		return ChecksVerdict{
			Status: verdictWaiting,
			Reason: fmt.Sprintf("no pull_request workflow run found yet for #%d at %s", prNumber, qualifiedHead),
		}, nil
	}

	runs := make([]CertifiedWorkflowRun, 0, len(paths))
	reported := make(map[string]bool)
	var waiting []string

	for _, path := range paths {
		sel := SelectWorkflowRun(runsPayload, repo, prNumber, branch, target, path, qualifiedHead)
		switch sel.Status {
		case verdictFailed:
			return ChecksVerdict{Status: verdictFailed, Workflows: paths, Reason: fmt.Sprintf("%s: %s", path, sel.Reason)}, nil
		case verdictWaiting:
			waiting = append(waiting, fmt.Sprintf("%s: %s", path, sel.Reason))
			continue
		}

		jobsPayload, err := v.gh.GetAttemptJobs(ctx, repo, sel.RunID, sel.RunAttempt)
		if err != nil {
			return ChecksVerdict{}, err
		}

		jobs := EvaluateAttemptJobs(jobsPayload, sel.RunID, sel.RunAttempt, qualifiedHead)
		switch jobs.Status {
		case verdictFailed:
			return ChecksVerdict{Status: verdictFailed, Workflows: paths, Reason: fmt.Sprintf("%s: %s", path, jobs.Reason)}, nil
		case verdictWaiting:
			waiting = append(waiting, fmt.Sprintf("%s: %s", path, jobs.Reason))
			continue
		}

		for _, name := range jobs.Checks {
			reported[name] = true
		}

		runs = append(runs, CertifiedWorkflowRun{RunID: sel.RunID, RunAttempt: sel.RunAttempt, Workflow: path})
	}

	if len(waiting) > 0 {
		return ChecksVerdict{Status: verdictWaiting, Workflows: paths, Reason: strings.Join(waiting, "; ")}, nil
	}

	var missing []string
	for _, check := range requiredChecks {
		if !reported[check] {
			missing = append(missing, check)
		}
	}

	if len(missing) > 0 {
		return ChecksVerdict{
			Status:    verdictWaiting,
			Workflows: paths,
			Reason:    "no workflow run has reported the required check(s) " + strings.Join(missing, ", "),
		}, nil
	}

	return ChecksVerdict{Status: verdictPassed, Workflows: paths, Runs: runs, Reason: "every workflow run passed"}, nil
}

// WaitPullRequestChecks polls GitHub Actions until every workflow run on the head commit passes, one fails, or ctx
// expires.
//
// Parameters:
//   - ctx: context carrying the single hard readiness deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - qualifiedHead: exact 40-char published head SHA.
//   - requiredChecks: check names the target branch's rules require.
//   - discoveryNap: sleep duration while no workflow run is discovered yet.
//   - pollNap: sleep duration while waiting on discovered runs.
//
// Returns:
//   - []CertifiedWorkflowRun: one passing run per workflow, in workflow path order.
//   - error: refusal on failure or deadline expiry.
func (v *CiVerifier) WaitPullRequestChecks(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, qualifiedHead string,
	requiredChecks []string,
	discoveryNap, pollNap time.Duration,
) ([]CertifiedWorkflowRun, error) {

	reason := "no workflow run read yet"
	for {
		if ctx.Err() != nil {
			return nil, newRefusal("ChecksNotEstablished",
				fmt.Sprintf("Timed out waiting for CI on #%d (%s): %s.", prNumber, qualifiedHead, reason))
		}

		verdict, err := v.JudgeWorkflowRuns(ctx, repo, prNumber, branch, target, qualifiedHead, requiredChecks)
		if err != nil {
			return nil, err
		}

		switch verdict.Status {
		case verdictPassed:
			return verdict.Runs, nil
		case verdictFailed:
			return nil, newRefusal("ChecksFailed", fmt.Sprintf("CI failed for #%d: %s", prNumber, verdict.Reason))
		}

		reason = verdict.Reason
		nap := pollNap
		if len(verdict.Workflows) == 0 {
			nap = discoveryNap
		}

		if err := sleepWithContext(ctx, nap); err != nil {
			return nil, newRefusal("ChecksNotEstablished",
				fmt.Sprintf("Timed out waiting for CI on #%d (%s): %s.", prNumber, qualifiedHead, reason))
		}
	}
}

// endregion

// endregion

// region SUPPORTING TYPES

type workflowRunsResponse struct {
	TotalCount   int               `json:"total_count"`
	WorkflowRuns []workflowRunItem `json:"workflow_runs"`
}

type workflowRunItem struct {
	ID             int64                  `json:"id"`
	RunAttempt     int                    `json:"run_attempt"`
	Path           string                 `json:"path"`
	Event          string                 `json:"event"`
	HeadBranch     string                 `json:"head_branch"`
	HeadSha        string                 `json:"head_sha"`
	Status         string                 `json:"status"`
	Conclusion     string                 `json:"conclusion"`
	RunStartedAt   string                 `json:"run_started_at"`
	HeadRepository *workflowRunRepository `json:"head_repository"`
	PullRequests   []workflowRunPRRef     `json:"pull_requests"`
}

type workflowRunRepository struct {
	FullName string `json:"full_name"`
}

type workflowRunPRRef struct {
	Number int               `json:"number"`
	Base   *workflowRunPRTip `json:"base"`
	Head   *workflowRunPRTip `json:"head"`
}

type workflowRunPRTip struct {
	Ref string `json:"ref"`
	Sha string `json:"sha"`
}

type parsedWorkflowRun struct {
	raw       workflowRunItem
	startedAt time.Time
}

type attemptJobsResponse struct {
	TotalCount int              `json:"total_count"`
	Jobs       []attemptJobItem `json:"jobs"`
}

type attemptJobItem struct {
	ID         int64  `json:"id"`
	RunID      int64  `json:"run_id"`
	RunAttempt int    `json:"run_attempt"`
	HeadSha    string `json:"head_sha"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// endregion

// region HELPER FUNCTIONS

// parseWorkflowRuns decodes an /actions/runs payload and refuses a truncated one.
//
// Parameters:
//   - payload: raw JSON bytes from /actions/runs?head_sha=<sha>&per_page=100.
//
// Returns:
//   - workflowRunsResponse: decoded runs.
//   - error: non-nil when the payload is invalid JSON or holds fewer runs than its total_count.
func parseWorkflowRuns(payload []byte) (workflowRunsResponse, error) {

	var resp workflowRunsResponse
	if err := json.Unmarshal(payload, &resp); err != nil {
		return workflowRunsResponse{}, fmt.Errorf("invalid workflow runs JSON: %v", err)
	}

	if resp.TotalCount > len(resp.WorkflowRuns) {
		return workflowRunsResponse{}, fmt.Errorf("workflow runs response truncated (%d of %d runs returned)",
			len(resp.WorkflowRuns), resp.TotalCount)
	}

	return resp, nil
}

// passingConclusion reports whether a completed run or job conclusion counts as passed: success, or skipped for a job
// whose condition excluded it.
//
// Parameters:
//   - conclusion: GitHub Actions conclusion value.
//
// Returns:
//   - bool: true for success or skipped.
func passingConclusion(conclusion string) bool {

	return conclusion == "success" || conclusion == "skipped"
}

// sameWorkflowRuns reports whether two certified run lists name the same runs and attempts of the same workflows, in
// the same order.
//
// Parameters:
//   - a: first run list.
//   - b: second run list.
//
// Returns:
//   - bool: true when both lists are equal.
func sameWorkflowRuns(a, b []CertifiedWorkflowRun) bool {

	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// sleepWithContext waits for duration or returns ctx.Err() immediately if ctx expires first.
//
// Parameters:
//   - ctx: context carrying deadline.
//   - d: sleep duration.
//
// Returns:
//   - error: nil after duration elapses, or ctx.Err() on cancellation/deadline.
func sleepWithContext(ctx context.Context, d time.Duration) error {

	if d <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return errors.New("deadline exceeded")
	case <-timer.C:
		return nil
	}
}

// workflowRunBindsPR reports whether a workflow run was started by the pull_request event for the exact PR, branch,
// target, and head SHA, in repo itself rather than a fork.
//
// Parameters:
//   - run: workflow run from /actions/runs.
//   - repo: canonical owner/repo slug.
//   - prNumber: expected pull request number.
//   - branch: expected topic branch name.
//   - target: expected base branch name.
//   - qualifiedHead: expected 40-char commit SHA.
//
// Returns:
//   - bool: true when the run belongs to the pull request at qualifiedHead.
func workflowRunBindsPR(run workflowRunItem, repo string, prNumber int, branch, target, qualifiedHead string) bool {

	if run.HeadSha != qualifiedHead || run.HeadBranch != branch || run.Event != "pull_request" {
		return false
	}

	if run.HeadRepository != nil && run.HeadRepository.FullName != "" &&
		!strings.EqualFold(run.HeadRepository.FullName, repo) {
		return false
	}

	return workflowRunMatchesPR(run.PullRequests, prNumber, branch, target, qualifiedHead)
}

// workflowRunMatchesPR checks whether any pull_requests entry on a workflow run binds the exact PR number, branch,
// target, and head SHA.
//
// Parameters:
//   - refs: pull_requests entries attached to the workflow run.
//   - prNumber: expected pull request number.
//   - branch: expected topic branch name.
//   - target: expected base branch name.
//   - qualifiedHead: expected 40-char commit SHA.
//
// Returns:
//   - bool: true when a matching entry is found.
func workflowRunMatchesPR(refs []workflowRunPRRef, prNumber int, branch, target, qualifiedHead string) bool {

	for _, pr := range refs {
		if pr.Number != prNumber {
			continue
		}

		if pr.Base != nil && pr.Base.Ref != "" && pr.Base.Ref != target {
			continue
		}

		if pr.Head != nil && pr.Head.Ref != "" && pr.Head.Ref != branch {
			continue
		}

		if pr.Head != nil && pr.Head.Sha != "" && pr.Head.Sha != qualifiedHead {
			continue
		}

		return true
	}

	return false
}

// endregion
