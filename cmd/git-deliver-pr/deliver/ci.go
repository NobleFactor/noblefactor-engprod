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

const (
	checkKindRun    = "check_run"
	checkKindStatus = "status"
)

// CertifiedCheck identifies one check that passed on a published head: a check run, or a commit status.
type CertifiedCheck struct {
	Name string `json:"name"` // check-run name or commit-status context
	Kind string `json:"kind"` // check_run or status
	ID   int64  `json:"id"`   // check-run or commit-status ID
}

// ChecksVerdict is the judgment of every check GitHub reports on a commit.
type ChecksVerdict struct {
	Status string           // Passed, Waiting, or Failed
	Reason string           // human-readable explanation
	Checks []CertifiedCheck // every check on the commit, in name order, when Status is Passed
}

// CiVerifier judges the checks GitHub reports on a pull request's commit.
type CiVerifier struct {
	gh *GitHubClient // GitHub API client
}

// region EXPORTED FUNCTIONS

// NewCiVerifier creates a CiVerifier backed by gh.
//
// Parameters:
//   - gh: GitHub client used to read checks.
//
// Returns:
//   - *CiVerifier: initialized verifier.
func NewCiVerifier(gh *GitHubClient) *CiVerifier {

	return &CiVerifier{gh: gh}
}

// EvaluateCommitChecks judges the checks GitHub reports on head. A pull request is ready when every check on its
// commit has finished and passed, and every check the target's branch rules require is among them. A check run passes
// when it concludes success, neutral, or skipped; a commit status passes when its state is success. A commit with no
// checks at all is not ready: right after a push, CI may not have reported yet.
//
// Parameters:
//   - checkRunPages: the check-run pages, as GetCommitCheckRuns returns them.
//   - statusPages: the commit-status pages, as GetCommitStatuses returns them.
//   - head: exact 40-char commit SHA.
//   - required: the check names the target's branch rules require.
//
// Returns:
//   - ChecksVerdict: Failed when a finished check did not pass or a response cannot be trusted; Waiting while no check
//     has reported, a check is unfinished, or a required check has not reported; Passed otherwise, with every check on
//     the commit.
func EvaluateCommitChecks(checkRunPages, statusPages []byte, head string, required []string) ChecksVerdict {

	checks, err := parseCommitChecks(checkRunPages, statusPages, head)
	if err != nil {
		return ChecksVerdict{Status: verdictFailed, Reason: err.Error()}
	}

	var failed, running []string
	reported := make(map[string]bool, len(checks))
	for _, check := range checks {
		reported[check.Name] = true
		switch {
		case !check.finished:
			running = append(running, fmt.Sprintf("%s (%s)", check.Name, check.state))
		case !check.passed:
			failed = append(failed, fmt.Sprintf("%s (%s)", check.Name, check.state))
		}
	}

	if len(failed) > 0 {
		return ChecksVerdict{Status: verdictFailed, Reason: "checks did not pass: " + strings.Join(failed, ", ")}
	}

	var missing []string
	for _, name := range required {
		if !reported[name] {
			missing = append(missing, name)
		}
	}

	if len(checks) == 0 || len(running) > 0 || len(missing) > 0 {
		var parts []string
		if len(checks) == 0 {
			parts = append(parts, "no checks reported yet")
		}

		if len(running) > 0 {
			parts = append(parts, "checks still running: "+strings.Join(running, ", "))
		}

		if len(missing) > 0 {
			parts = append(parts, "required checks not reported: "+strings.Join(missing, ", "))
		}

		return ChecksVerdict{Status: verdictWaiting, Reason: strings.Join(parts, "; ")}
	}

	certified := make([]CertifiedCheck, 0, len(checks))
	for _, check := range checks {
		certified = append(certified, check.CertifiedCheck)
	}

	return ChecksVerdict{Status: verdictPassed, Reason: fmt.Sprintf("%d checks passed", len(certified)), Checks: certified}
}

// endregion

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// ConfirmCommitChecks reads the checks on head once and requires that they pass. When certified is not nil, the checks
// must also be exactly those certified, so that a check started again after certification withholds Ready.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number, for refusal text.
//   - head: exact 40-char commit SHA.
//   - required: the check names the target's branch rules require.
//   - certified: the checks certified earlier, or nil to establish them now.
//
// Returns:
//   - []CertifiedCheck: every check on head.
//   - error: ChecksNotEstablished when the checks have not all passed or have changed, or non-nil when GitHub cannot be
//     read.
func (v *CiVerifier) ConfirmCommitChecks(
	ctx context.Context,
	repo string,
	prNumber int,
	head string,
	required []string,
	certified []CertifiedCheck,
) ([]CertifiedCheck, error) {

	verdict, err := v.readCommitChecks(ctx, repo, head, required)
	if err != nil {
		return nil, err
	}

	if verdict.Status != verdictPassed {
		return nil, newRefusal("ChecksNotEstablished",
			fmt.Sprintf("The checks on #%d (%s) have not all passed: %s.", prNumber, head, verdict.Reason))
	}

	if certified != nil && !sameChecks(certified, verdict.Checks) {
		return nil, newRefusal("ChecksNotEstablished",
			fmt.Sprintf("The checks on #%d (%s) changed after certification: %s, now %s.",
				prNumber, head, describeChecks(certified), describeChecks(verdict.Checks)))
	}

	return verdict.Checks, nil
}

// WaitCommitChecks reads the checks on head until they all pass or one fails, or ctx expires. It waits discoveryNap
// before its first read, so that the checks the push started have reported, then pollNap between reads.
//
// Parameters:
//   - ctx: context carrying the single hard readiness deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number, for refusal text.
//   - head: exact 40-char published head SHA.
//   - required: the check names the target's branch rules require.
//   - discoveryNap: sleep before the first read.
//   - pollNap: sleep between later reads.
//
// Returns:
//   - []CertifiedCheck: every check on head, once they all pass.
//   - error: ChecksFailed when a check fails, ChecksNotEstablished when ctx expires first, or non-nil when GitHub cannot
//     be read.
func (v *CiVerifier) WaitCommitChecks(
	ctx context.Context,
	repo string,
	prNumber int,
	head string,
	required []string,
	discoveryNap, pollNap time.Duration,
) ([]CertifiedCheck, error) {

	nap := discoveryNap
	reason := "no checks read yet"
	for {
		if err := sleepWithContext(ctx, nap); err != nil {
			return nil, newRefusal("ChecksNotEstablished",
				fmt.Sprintf("Timed out waiting for the checks on #%d (%s): %s.", prNumber, head, reason))
		}

		verdict, err := v.readCommitChecks(ctx, repo, head, required)
		if err != nil {
			return nil, err
		}

		switch verdict.Status {
		case verdictPassed:
			return verdict.Checks, nil
		case verdictFailed:
			return nil, newRefusal("ChecksFailed",
				fmt.Sprintf("The checks on #%d (%s) failed: %s.", prNumber, head, verdict.Reason))
		}

		reason = verdict.Reason
		nap = pollNap
	}
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// readCommitChecks reads the check runs and commit statuses on head and judges them.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - head: exact 40-char commit SHA.
//   - required: the check names the target's branch rules require.
//
// Returns:
//   - ChecksVerdict: the judgment of every check on head.
//   - error: non-nil when GitHub cannot be read.
func (v *CiVerifier) readCommitChecks(ctx context.Context, repo, head string, required []string) (ChecksVerdict, error) {

	runs, err := v.gh.GetCommitCheckRuns(ctx, repo, head)
	if err != nil {
		return ChecksVerdict{}, err
	}

	statuses, err := v.gh.GetCommitStatuses(ctx, repo, head)
	if err != nil {
		return ChecksVerdict{}, err
	}

	return EvaluateCommitChecks(runs, statuses, head, required), nil
}

// endregion

// endregion

// region SUPPORTING TYPES

type checkRunsPage struct {
	TotalCount int            `json:"total_count"`
	CheckRuns  []checkRunItem `json:"check_runs"`
}

type checkRunItem struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	HeadSha    string `json:"head_sha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

type commitStatusPage struct {
	Sha        string             `json:"sha"`
	TotalCount int                `json:"total_count"`
	Statuses   []commitStatusItem `json:"statuses"`
}

type commitStatusItem struct {
	ID      int64  `json:"id"`
	Context string `json:"context"`
	State   string `json:"state"`
}

// commitCheck is one check parsed from GitHub's reply, with what it reported.
type commitCheck struct {
	CertifiedCheck
	state    string // the status or conclusion GitHub reported
	finished bool   // the check has finished
	passed   bool   // the check finished and passed
}

// endregion

// region HELPER FUNCTIONS

// describeChecks renders checks for narration and refusal text, e.g. "quality-gate, test-macos".
//
// Parameters:
//   - checks: certified checks.
//
// Returns:
//   - string: the check names, comma-separated, or "no checks".
func describeChecks(checks []CertifiedCheck) string {

	if len(checks) == 0 {
		return "no checks"
	}

	names := make([]string, 0, len(checks))
	for _, check := range checks {
		names = append(names, check.Name)
	}

	return strings.Join(names, ", ")
}

// parseCommitChecks parses the check-run and commit-status pages for head into one list in name order.
//
// Parameters:
//   - checkRunPages: the check-run pages.
//   - statusPages: the commit-status pages.
//   - head: exact 40-char commit SHA every check must report on.
//
// Returns:
//   - []commitCheck: every check, sorted by name, kind, and ID.
//   - error: non-nil when a reply is malformed, incomplete, or reports on another commit.
func parseCommitChecks(checkRunPages, statusPages []byte, head string) ([]commitCheck, error) {

	var runPages []checkRunsPage
	if err := json.Unmarshal(checkRunPages, &runPages); err != nil {
		return nil, fmt.Errorf("invalid check runs JSON: %v", err)
	}

	var checks []commitCheck
	runTotal, runCount := 0, 0
	for _, page := range runPages {
		runTotal = max(runTotal, page.TotalCount)
		for _, run := range page.CheckRuns {
			runCount++
			if run.ID <= 0 || strings.TrimSpace(run.Name) == "" {
				return nil, fmt.Errorf("check run carries invalid id=%d or name=%q", run.ID, run.Name)
			}

			if run.HeadSha != head {
				return nil, fmt.Errorf("check run %q reports on %q, expected %s", run.Name, run.HeadSha, head)
			}

			check := commitCheck{CertifiedCheck: CertifiedCheck{Name: run.Name, Kind: checkKindRun, ID: run.ID}, state: run.Status}
			if run.Status == "completed" {
				check.finished = true
				check.state = run.Conclusion
				check.passed = run.Conclusion == "success" || run.Conclusion == "neutral" || run.Conclusion == "skipped"
			}

			checks = append(checks, check)
		}
	}

	if runCount < runTotal {
		return nil, fmt.Errorf("check runs response incomplete (%d of %d returned)", runCount, runTotal)
	}

	var statusPagesParsed []commitStatusPage
	if err := json.Unmarshal(statusPages, &statusPagesParsed); err != nil {
		return nil, fmt.Errorf("invalid commit status JSON: %v", err)
	}

	statusTotal, statusCount := 0, 0
	for _, page := range statusPagesParsed {
		if page.Sha != "" && page.Sha != head {
			return nil, fmt.Errorf("commit statuses report on %q, expected %s", page.Sha, head)
		}

		statusTotal = max(statusTotal, page.TotalCount)
		for _, status := range page.Statuses {
			statusCount++
			if status.ID <= 0 || strings.TrimSpace(status.Context) == "" {
				return nil, fmt.Errorf("commit status carries invalid id=%d or context=%q", status.ID, status.Context)
			}

			check := commitCheck{CertifiedCheck: CertifiedCheck{Name: status.Context, Kind: checkKindStatus, ID: status.ID}, state: status.State}
			switch status.State {
			case "success":
				check.finished, check.passed = true, true
			case "failure", "error":
				check.finished = true
			}

			checks = append(checks, check)
		}
	}

	if statusCount < statusTotal {
		return nil, fmt.Errorf("commit statuses response incomplete (%d of %d returned)", statusCount, statusTotal)
	}

	sort.Slice(checks, func(i, j int) bool {
		if checks[i].Name != checks[j].Name {
			return checks[i].Name < checks[j].Name
		}
		if checks[i].Kind != checks[j].Kind {
			return checks[i].Kind < checks[j].Kind
		}
		return checks[i].ID < checks[j].ID
	})

	return checks, nil
}

// sameChecks reports whether two lists hold the same checks, in the same order.
//
// Parameters:
//   - a: first list.
//   - b: second list.
//
// Returns:
//   - bool: true when every check matches by name, kind, and ID.
func sameChecks(a, b []CertifiedCheck) bool {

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

// endregion
