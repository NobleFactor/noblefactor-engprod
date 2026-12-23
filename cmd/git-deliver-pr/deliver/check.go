// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// The fields finish reads of the pull request, in one request.
const finishFields = "number,state,url,headRefName,baseRefName,headRefOid,createdAt,mergedAt,mergeCommit,commits"

// finishPlan is what finish found when it checked its preconditions, and all that its steps act on.
type finishPlan struct {
	repo         string          // owner/repo of the pull request
	pr           PullRequestView // the merged pull request
	timeSection  string          // the ## Time section for its comment
	rows         []*StepRow      // the Schedule rows that link its branch, or the pull request itself
	mainWorktree string          // where git close-branch runs, or empty when there is no local branch to close
}

// preconditionsError holds every precondition of finish that does not hold. finish returns it before its first write, so
// nothing has changed.
type preconditionsError struct {
	command  string  // the finish command, for the user to run again
	failures []error // what stands in the way, in the order of finish's steps
}

// region EXPORTED METHODS

// Error lists what stands in the way, each on a line of its own, and says what to do.
//
// Returns:
//   - string: the message.
func (e *preconditionsError) Error() string {

	things, them := "one thing stands", "it"
	if len(e.failures) > 1 {
		things, them = fmt.Sprintf("%d things stand", len(e.failures)), "them"
	}

	lines := []string{fmt.Sprintf("Nothing was changed: %s in the way of finishing.", things)}
	for i, failure := range e.failures {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, strings.ReplaceAll(failure.Error(), "\n", "\n   ")))
	}

	return strings.Join(append(lines, fmt.Sprintf("Fix %s, then run: %s", them, e.command)), "\n")
}

// Unwrap returns the failures, for errors.As and errors.Is.
//
// Returns:
//   - []error: what stands in the way.
func (e *preconditionsError) Unwrap() []error {

	return e.failures
}

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// Fallible actions

// checkFinish reads all that finish acts on, and checks every precondition of every step, before the first write (#725).
// It changes nothing on GitHub, on origin or in a worktree. What stands in the way is reported all at once, so that one
// round of fixes is enough: after it, finish runs to completion unless something changes meanwhile.
//
// Parameters:
//   - ctx: parent context.
//   - opts: finish options.
//
// Returns:
//   - finishPlan: what the steps act on.
//   - error: preconditionsError with everything that stands in the way; or NotMerged or MergeCommitMissing.
func (d *Deliverer) checkFinish(ctx context.Context, opts FinishOptions) (finishPlan, error) {

	repo, err := d.git.Repository(ctx)
	if err != nil {
		return finishPlan{}, err
	}

	owner, _, _ := strings.Cut(repo, "/")
	command := fmt.Sprintf("git deliver-pr finish --pr %d", opts.PrNumber)

	// star's check of the sign-in runs beside the reads, which change nothing, so it adds no time of its own.
	var signIn, refused error
	var plan finishPlan
	var failures []error
	atOnce(
		func() { signIn = d.star.CheckAccess(ctx, owner, command) },
		func() { plan, failures, refused = d.checkSteps(ctx, owner, repo, opts) },
	)

	// A sign-in that falls short is reported alone: it is also why anything else could not be read.
	if signIn != nil {
		return finishPlan{}, &preconditionsError{command: command, failures: []error{signIn}}
	}

	if refused != nil {
		return finishPlan{}, refused
	}

	if len(failures) > 0 {
		return finishPlan{}, &preconditionsError{command: command, failures: failures}
	}

	return plan, nil
}

// checkSteps reads the pull request, then checks at once what each step needs of git and GitHub.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - owner: the organization or user that owns the repository and the Schedule projects.
//   - repo: owner/repo of the pull request.
//   - opts: finish options.
//
// Returns:
//   - finishPlan: what the steps act on.
//   - []error: what stands in the way, in the order of the steps.
//   - error: NotMerged or MergeCommitMissing, when there is nothing to finish yet.
func (d *Deliverer) checkSteps(ctx context.Context, owner, repo string, opts FinishOptions) (finishPlan, []error, error) {

	pr, err := d.gh.ViewPullRequest(ctx, repo, opts.PrNumber, finishFields)
	if err != nil {
		return finishPlan{}, []error{err}, nil
	}

	if pr.State != "MERGED" {
		return finishPlan{}, nil, newRefusal("NotMerged",
			fmt.Sprintf("#%d is %s; merge it, then run finish.", opts.PrNumber, strings.ToLower(pr.State)))
	}

	if !reSha1Hex.MatchString(pr.MergeCommitOID) {
		return finishPlan{}, nil, newRefusal("MergeCommitMissing", fmt.Sprintf("GitHub reports no merge commit for #%d.", opts.PrNumber))
	}

	plan := finishPlan{repo: repo, pr: pr}
	var commit, timing, rows, origin, closing []error
	atOnce(
		func() { plan.mainWorktree, commit, closing = d.checkClone(ctx, pr) },
		func() { plan.rows, rows = d.checkRows(ctx, owner, opts.ScheduleProject, repo, pr) },
		func() {
			if err := d.git.CheckRemoteBranch(ctx, pr.HeadRefName, pr.HeadRefOID); err != nil {
				origin = []error{err}
			}
		},
	)

	if plan.timeSection, err = timeSection(pr); err != nil {
		timing = []error{err}
	}

	return plan, slices.Concat(commit, timing, rows, origin, closing), nil
}

// checkClone checks what finish needs of this clone: the merged commit, fetched, ends with the sign-off lines, and git
// close-branch would close the branch and bring the main worktree up to date.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - pr: the merged pull request.
//
// Returns:
//   - string: the main worktree, or empty when there is no local branch to close.
//   - []error: what stands in the way of the merged commit's check.
//   - []error: what stands in the way of closing the branch.
func (d *Deliverer) checkClone(ctx context.Context, pr PullRequestView) (string, []error, []error) {

	if err := d.git.Fetch(ctx, pr.BaseRefName); err != nil {
		return "", []error{err}, nil
	}

	var commit []error
	if err := d.git.ConfirmSignOffLines(ctx, pr.MergeCommitOID); err != nil {
		commit = []error{err}
	}

	main, topic, err := d.git.Worktrees(ctx, pr.HeadRefName)
	if err != nil {
		return "", commit, []error{err}
	}

	mainGit := &GitClient{dir: main}
	local, err := mainGit.HasLocalBranch(ctx, pr.HeadRefName)
	if err != nil {
		return "", commit, []error{err}
	}

	if !local {
		return "", commit, nil
	}

	closing := mainGit.CheckCloseBranch(ctx, pr.HeadRefName, pr.BaseRefName)
	if keepsOwnFolder && topic != "" && isWithin(d.git.dir, topic) {
		closing = append(closing, newRefusal("InsideWorktree",
			fmt.Sprintf("Windows can't remove %s while a program runs in it; run finish from %s.", topic, main)))
	}

	return main, commit, closing
}

// checkRows finds the Schedule rows finish records the merge on, and checks that each can be written: its project has the
// fields and the option to set, and GitHub lets the sign-in change the project and the issue.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - owner: the organization or user that owns the projects.
//   - scheduleProject: the one project title to look on, or empty for every project titled "Schedule: …".
//   - repo: owner/repo of the pull request.
//   - pr: the merged pull request.
//
// Returns:
//   - []*StepRow: the rows.
//   - []error: what stands in the way.
func (d *Deliverer) checkRows(ctx context.Context, owner, scheduleProject, repo string, pr PullRequestView) ([]*StepRow, []error) {

	rows, err := d.gh.FindStepRows(ctx, owner, scheduleProject, branchLink(repo, pr.HeadRefName), pr.URL)
	if err != nil {
		return nil, []error{err}
	}

	if err := d.gh.ReadIssueAccess(ctx, rows); err != nil {
		return nil, []error{err}
	}

	var failures []error
	for _, row := range rows {
		failures = append(failures, row.refusals()...)
	}

	return rows, failures
}

// endregion

// endregion

// region HELPER FUNCTIONS

// atOnce runs each function in a goroutine of its own and returns when every one has.
//
// Parameters:
//   - work: the functions.
func atOnce(work ...func()) {

	var running sync.WaitGroup
	for _, one := range work {
		running.Go(one)
	}
	running.Wait()
}

// branchLink returns the link to branch that a Schedule row carries while its work is under way.
//
// Parameters:
//   - repo: owner/repo holding the branch.
//   - branch: the branch.
//
// Returns:
//   - string: the link.
func branchLink(repo, branch string) string {

	return fmt.Sprintf("https://github.com/%s/tree/%s", repo, branch)
}

// endregion
