// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	verdictPassed  = "Passed"
	verdictWaiting = "Waiting"
	verdictFailed  = "Failed"
)

// CertifiedWorkflowRun identifies the verified authoritative GitHub Actions workflow run and attempt.
type CertifiedWorkflowRun struct {
	RunID      int64  `json:"run_id"`      // GitHub Actions workflow run ID
	RunAttempt int    `json:"run_attempt"` // authoritative workflow run attempt number
	Workflow   string `json:"workflow"`    // exact workflow path verified
}

// RunSelectionVerdict represents the evaluation of /actions/runs for a specific PR and head SHA.
type RunSelectionVerdict struct {
	Status     string // Passed, Waiting, or Failed
	RunID      int64  // selected workflow run ID when matched
	RunAttempt int    // selected workflow run attempt when matched
	Reason     string // human-readable explanation
}

// AttemptJobsVerdict represents the evaluation of /actions/runs/{id}/attempts/{attempt}/jobs.
type AttemptJobsVerdict struct {
	Status string // Passed, Waiting, or Failed
	Reason string // human-readable explanation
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

// EvaluateAttemptJobs verifies that every job in the authoritative workflow run attempt matches the selected run,
// attempt, and head SHA, has completed with success, and covers every required check.
//
// Parameters:
//   - payload: raw JSON bytes returned by /actions/runs/{id}/attempts/{attempt}/jobs.
//   - selectedRunID: authoritative workflow run ID.
//   - selectedAttempt: authoritative workflow run attempt number.
//   - qualifiedHead: exact 40-char commit SHA.
//   - requiredChecks: required job names from approved policy.
//
// Returns:
//   - AttemptJobsVerdict: verdict (Passed, Waiting, or Failed).
func EvaluateAttemptJobs(
	payload []byte,
	selectedRunID int64,
	selectedAttempt int,
	qualifiedHead string,
	requiredChecks []string,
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

	passedNames := make(map[string]bool, len(resp.Jobs))
	seenNames := make(map[string]bool, len(resp.Jobs))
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

		if job.Conclusion != "success" {
			return AttemptJobsVerdict{
				Status: verdictFailed,
				Reason: fmt.Sprintf("job %q on run #%d attempt %d concluded %q (expected success)",
					job.Name, selectedRunID, job.RunAttempt, job.Conclusion),
			}
		}

		passedNames[job.Name] = true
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

	var missing []string
	for _, req := range requiredChecks {
		if !passedNames[req] {
			missing = append(missing, req)
		}
	}

	if len(missing) > 0 {
		return AttemptJobsVerdict{
			Status: verdictFailed,
			Reason: fmt.Sprintf("completed run #%d attempt %d is missing required check(s): %s",
				selectedRunID, selectedAttempt, strings.Join(missing, ", ")),
		}
	}

	return AttemptJobsVerdict{Status: verdictPassed, Reason: "all required jobs succeeded"}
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
//   - workflowPath: exact approved workflow path (e.g. .github/workflows/ci.yaml).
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

	var resp workflowRunsResponse
	if err := json.Unmarshal(payload, &resp); err != nil {
		return RunSelectionVerdict{Status: verdictFailed, Reason: fmt.Sprintf("invalid workflow runs JSON: %v", err)}
	}

	if resp.TotalCount > len(resp.WorkflowRuns) {
		return RunSelectionVerdict{
			Status: verdictFailed,
			Reason: fmt.Sprintf("workflow runs response truncated (%d of %d runs returned)", len(resp.WorkflowRuns), resp.TotalCount),
		}
	}

	var matched []parsedWorkflowRun
	var unfinished *workflowRunItem
	for _, run := range resp.WorkflowRuns {
		if run.Path != workflowPath ||
			run.HeadSha != qualifiedHead ||
			run.HeadBranch != branch ||
			run.Event != "pull_request" {
			continue
		}

		if run.HeadRepository != nil && run.HeadRepository.FullName != "" &&
			!strings.EqualFold(run.HeadRepository.FullName, repo) {
			continue
		}

		if !workflowRunMatchesPR(run.PullRequests, prNumber, branch, target, qualifiedHead) {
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

	if latest.raw.Conclusion != "success" {
		return RunSelectionVerdict{
			Status:     verdictFailed,
			RunID:      latest.raw.ID,
			RunAttempt: latest.raw.RunAttempt,
			Reason:     fmt.Sprintf("latest workflow run #%d attempt %d concluded %q (expected success)", latest.raw.ID, latest.raw.RunAttempt, latest.raw.Conclusion),
		}
	}

	return RunSelectionVerdict{
		Status:     verdictPassed,
		RunID:      latest.raw.ID,
		RunAttempt: latest.raw.RunAttempt,
		Reason:     fmt.Sprintf("workflow run #%d attempt %d succeeded", latest.raw.ID, latest.raw.RunAttempt),
	}
}

// endregion

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// ConfirmAuthoritativeWorkflowRun performs a single non-polling check establishing the authoritative passing workflow
// run and attempt jobs for repo@qualifiedHead (used by finish when publish CI verification was interrupted or refresh
// failed before the Owner merged the exact published head).
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: merged PR number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - workflowPath: exact approved workflow path.
//   - qualifiedHead: exact 40-char published head SHA.
//   - requiredChecks: required check names from approved policy.
//
// Returns:
//   - CertifiedWorkflowRun: established authoritative workflow run metadata.
//   - error: refusal if authoritative passing CI cannot be established.
func (v *CiVerifier) ConfirmAuthoritativeWorkflowRun(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, workflowPath, qualifiedHead string,
	requiredChecks []string,
) (CertifiedWorkflowRun, error) {

	runsPayload, err := v.gh.GetWorkflowRuns(ctx, repo, qualifiedHead)
	if err != nil {
		return CertifiedWorkflowRun{}, err
	}

	sel := SelectWorkflowRun(runsPayload, repo, prNumber, branch, target, workflowPath, qualifiedHead)
	if sel.Status != verdictPassed {
		return CertifiedWorkflowRun{}, newRefusal("ChecksNotEstablished",
			fmt.Sprintf("Authoritative CI run for merged #%d on %s@%s could not be established (%s); refusing before any GitHub write or cleanup.",
				prNumber, repo, qualifiedHead, sel.Reason))
	}

	jobsPayload, err := v.gh.GetAttemptJobs(ctx, repo, sel.RunID, sel.RunAttempt)
	if err != nil {
		return CertifiedWorkflowRun{}, err
	}

	jobs := EvaluateAttemptJobs(jobsPayload, sel.RunID, sel.RunAttempt, qualifiedHead, requiredChecks)
	if jobs.Status != verdictPassed {
		return CertifiedWorkflowRun{}, newRefusal("ChecksNotEstablished",
			fmt.Sprintf("Required CI attempt jobs for merged #%d run #%d attempt %d did not pass (%s); refusing before any GitHub write or cleanup.",
				prNumber, sel.RunID, sel.RunAttempt, jobs.Reason))
	}

	return CertifiedWorkflowRun{
		RunID:      sel.RunID,
		RunAttempt: sel.RunAttempt,
		Workflow:   workflowPath,
	}, nil
}

// ConfirmCertifiedWorkflowRun reconfirms immediately before reporting Ready that expectedRunID/expectedAttempt remains
// the sole authoritative passing workflow run and all its attempt jobs still pass.
//
// Parameters:
//   - ctx: context carrying the shared readiness deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - workflowPath: exact approved workflow path.
//   - qualifiedHead: exact 40-char published head SHA.
//   - requiredChecks: required check job names.
//   - expectedRunID: previously verified run ID.
//   - expectedAttempt: previously verified attempt number.
//
// Returns:
//   - error: refusal if a newer run appeared, the run changed state, or jobs no longer pass.
func (v *CiVerifier) ConfirmCertifiedWorkflowRun(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, workflowPath, qualifiedHead string,
	requiredChecks []string,
	expectedRunID int64,
	expectedAttempt int,
) error {

	runsPayload, err := v.gh.GetWorkflowRuns(ctx, repo, qualifiedHead)
	if err != nil {
		return err
	}

	sel := SelectWorkflowRun(runsPayload, repo, prNumber, branch, target, workflowPath, qualifiedHead)
	if sel.Status != verdictPassed || sel.RunID != expectedRunID || sel.RunAttempt != expectedAttempt {
		return newRefusal("ChecksNotEstablished",
			fmt.Sprintf("Pre-Ready recheck failed for #%d (expected run #%d attempt %d, observed status=%s run=#%d attempt=%d: %s).",
				prNumber, expectedRunID, expectedAttempt, sel.Status, sel.RunID, sel.RunAttempt, sel.Reason))
	}

	jobsPayload, err := v.gh.GetAttemptJobs(ctx, repo, expectedRunID, expectedAttempt)
	if err != nil {
		return err
	}

	jobs := EvaluateAttemptJobs(jobsPayload, expectedRunID, expectedAttempt, qualifiedHead, requiredChecks)
	if jobs.Status != verdictPassed {
		return newRefusal("ChecksNotEstablished",
			fmt.Sprintf("Pre-Ready recheck of run #%d attempt %d jobs failed: %s", expectedRunID, expectedAttempt, jobs.Reason))
	}

	return nil
}

// WaitPullRequestChecks polls GitHub Actions workflow runs and attempt jobs until the authoritative run passes, fails,
// or ctx expires.
//
// Parameters:
//   - ctx: context carrying the single hard readiness deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//   - branch: topic branch name.
//   - target: target branch name.
//   - workflowPath: exact approved workflow path.
//   - qualifiedHead: exact 40-char published head SHA.
//   - requiredChecks: required check job names.
//   - discoveryNap: initial sleep duration when no run is discovered yet.
//   - pollNap: subsequent sleep duration while waiting.
//
// Returns:
//   - CertifiedWorkflowRun: certified passing workflow run metadata.
//   - error: refusal on failure or deadline expiry.
func (v *CiVerifier) WaitPullRequestChecks(
	ctx context.Context,
	repo string,
	prNumber int,
	branch, target, workflowPath, qualifiedHead string,
	requiredChecks []string,
	discoveryNap, pollNap time.Duration,
) (CertifiedWorkflowRun, error) {

	discovered := false
	for {
		if ctx.Err() != nil {
			return CertifiedWorkflowRun{}, newRefusal("ChecksNotEstablished",
				fmt.Sprintf("Timed out waiting for required CI workflow %s on #%d (%s).", workflowPath, prNumber, qualifiedHead))
		}

		runsPayload, err := v.gh.GetWorkflowRuns(ctx, repo, qualifiedHead)
		if err != nil {
			return CertifiedWorkflowRun{}, err
		}

		sel := SelectWorkflowRun(runsPayload, repo, prNumber, branch, target, workflowPath, qualifiedHead)
		if sel.RunID > 0 {
			discovered = true
		}

		switch sel.Status {
		case verdictFailed:
			return CertifiedWorkflowRun{}, newRefusal("ChecksFailed",
				fmt.Sprintf("Required CI workflow %s failed for #%d: %s", workflowPath, prNumber, sel.Reason))
		case verdictPassed:
			jobsPayload, err := v.gh.GetAttemptJobs(ctx, repo, sel.RunID, sel.RunAttempt)
			if err != nil {
				return CertifiedWorkflowRun{}, err
			}

			jobs := EvaluateAttemptJobs(jobsPayload, sel.RunID, sel.RunAttempt, qualifiedHead, requiredChecks)
			switch jobs.Status {
			case verdictPassed:
				return CertifiedWorkflowRun{
					RunID:      sel.RunID,
					RunAttempt: sel.RunAttempt,
					Workflow:   workflowPath,
				}, nil
			case verdictFailed:
				return CertifiedWorkflowRun{}, newRefusal("ChecksFailed",
					fmt.Sprintf("Required CI attempt jobs failed for #%d run #%d attempt %d: %s",
						prNumber, sel.RunID, sel.RunAttempt, jobs.Reason))
			}
		}

		nap := pollNap
		if !discovered {
			nap = discoveryNap
		}

		if err := sleepWithContext(ctx, nap); err != nil {
			return CertifiedWorkflowRun{}, newRefusal("ChecksNotEstablished",
				fmt.Sprintf("Timed out waiting for required CI workflow %s on #%d (%s).", workflowPath, prNumber, qualifiedHead))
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
