// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"fmt"
	"strings"

	"github.com/NobleFactor/devlore-cli/pkg/sink"
	"github.com/NobleFactor/devlore-cli/pkg/status"
)

// FinishOptions holds the parameters of `git deliver-pr finish`.
type FinishOptions struct {
	PrNumber        int    // the merged pull request
	ScheduleProject string // the one Schedule project to look on (--schedule-project), or empty for every "Schedule: …"
}

// FinishSummary is the result finish emits.
type FinishSummary struct {
	Action      string             `json:"action"`
	Repository  string             `json:"repository"`
	PullRequest int                `json:"pull_request"`
	Link        string             `json:"link"`
	Head        string             `json:"head"`
	MergeCommit string             `json:"merge_commit"`
	Merged      string             `json:"merged"`
	Steps       []StepFinishResult `json:"steps"`
}

// StepFinishResult is one issue's Schedule row as finish left it.
type StepFinishResult struct {
	Repository string `json:"repository"`
	Step       int    `json:"step"`
	Project    string `json:"project"`
	State      string `json:"state"`
	Status     string `json:"status"`
	Worktree   string `json:"worktree"`
}

// Deliverer runs `git deliver-pr finish`.
type Deliverer struct {
	git  *GitClient       // git, in the caller's working directory
	gh   *GitHubClient    // gh, in the caller's working directory
	star *StarClient      // star, in the caller's working directory
	narr *status.Narrator // status narration on stderr
}

// region EXPORTED FUNCTIONS

// NewDeliverer constructs a Deliverer that runs git, gh and star in dir.
//
// Parameters:
//   - dir: the caller's working directory, inside the repository.
//   - narr: status narrator, or nil for none.
//
// Returns:
//   - *Deliverer: the deliverer.
func NewDeliverer(dir string, narr *status.Narrator) *Deliverer {

	if narr == nil {
		narr = status.NewNarrator("git-deliver-pr", sink.Discard())
	}

	return &Deliverer{git: &GitClient{dir: dir}, gh: &GitHubClient{dir: dir}, star: &StarClient{dir: dir}, narr: narr}
}

// endregion

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// Finish records a merged pull request. It first checks every precondition of every step below, and stops with nothing
// changed when one doesn't hold (#725). Then it writes the time comment, records each issue whose Schedule row links the
// branch or the pull request, deletes the branch on origin, and closes it locally with git close-branch. Each step asks
// git or GitHub where things stand, so running finish again completes what an interrupted run left.
//
// Parameters:
//   - ctx: parent context.
//   - opts: finish options.
//
// Returns:
//   - FinishSummary: what finish recorded.
//   - error: preconditionsError, with everything that stands in the way, or a refusal naming the step that stopped it.
func (d *Deliverer) Finish(ctx context.Context, opts FinishOptions) (FinishSummary, error) {

	d.narr.Note(fmt.Sprintf("Checking everything #%d needs to finish, before changing anything", opts.PrNumber))

	plan, err := d.checkFinish(ctx, opts)
	if err != nil {
		return FinishSummary{}, err
	}

	pr := plan.pr

	// 1. The time comment.

	if err := d.gh.UpdatePrTimeComment(ctx, plan.repo, opts.PrNumber, plan.timeSection); err != nil {
		return FinishSummary{}, err
	}

	// 2. The issues whose Schedule rows link the branch or, after an earlier run, the pull request.

	if len(plan.rows) == 0 {
		d.narr.Warn(fmt.Sprintf("No Schedule row links %s or %s, so no issue is recorded.",
			branchLink(plan.repo, pr.HeadRefName), pr.URL))
	}

	steps := make([]StepFinishResult, 0, len(plan.rows))
	for _, row := range plan.rows {
		step, err := d.recordStep(ctx, row, plan.repo, pr)
		if err != nil {
			return FinishSummary{}, err
		}

		steps = append(steps, step)
	}

	// 3. The branch: origin's copy, then its worktree and local branch, from the main worktree.

	if _, err := d.git.DeleteRemoteBranch(ctx, pr.HeadRefName, pr.HeadRefOID); err != nil {
		return FinishSummary{}, err
	}

	if plan.mainWorktree != "" {
		if err := (&GitClient{dir: plan.mainWorktree}).CloseBranch(ctx, pr.HeadRefName, pr.BaseRefName); err != nil {
			return FinishSummary{}, err
		}
	}

	d.narr.Succeed(fmt.Sprintf("Finished #%d (%s)", opts.PrNumber, pr.MergeCommitOID[:7]))

	return FinishSummary{
		Action:      "finish",
		Repository:  plan.repo,
		PullRequest: opts.PrNumber,
		Link:        pr.URL,
		Head:        pr.HeadRefOID,
		MergeCommit: pr.MergeCommitOID,
		Merged:      datePrefix(pr.MergedAt),
		Steps:       steps,
	}, nil
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// Fallible actions

// recordStep records the merge on one issue: a comment naming the pull request and the merged commit, posted once,
// and its Schedule row's Status, Closed or In progress as GitHub reports the issue, with the pull request as its link.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - row: the issue's Schedule row.
//   - repo: owner/repo of the pull request.
//   - pr: the merged pull request.
//
// Returns:
//   - StepFinishResult: the row as finish left it.
//   - error: non-nil when GitHub cannot be read or written.
func (d *Deliverer) recordStep(ctx context.Context, row *StepRow, repo string, pr PullRequestView) (StepFinishResult, error) {

	ref := fmt.Sprintf("#%d", pr.Number)
	if !strings.EqualFold(row.Repository, repo) {
		ref = fmt.Sprintf("%s#%d", repo, pr.Number)
	}

	note := fmt.Sprintf("Merged in %s as `%s` on %s (UTC).", ref, pr.MergeCommitOID[:7], datePrefix(pr.MergedAt))
	comments, err := d.gh.GetIssueComments(ctx, row.Repository, row.Issue)
	if err != nil {
		return StepFinishResult{}, err
	}

	if !containsCommentBody(comments, note) {
		if err := d.gh.CommentOnIssue(ctx, row.Repository, row.Issue, note); err != nil {
			return StepFinishResult{}, err
		}
	}

	rowStatus := row.recordedStatus()
	if err := d.gh.SetStepRow(ctx, row, rowStatus, pr.URL); err != nil {
		return StepFinishResult{}, err
	}

	return StepFinishResult{
		Repository: row.Repository,
		Step:       row.Issue,
		Project:    row.ProjectTitle,
		State:      row.IssueState,
		Status:     rowStatus,
		Worktree:   pr.URL,
	}, nil
}

// endregion

// endregion

// region HELPER FUNCTIONS

// containsCommentBody reports whether any comment's text is exactly target.
//
// Parameters:
//   - entries: the comments.
//   - target: the text to look for.
//
// Returns:
//   - bool: true when a comment matches.
func containsCommentBody(entries []CommentEntry, target string) bool {

	for _, e := range entries {
		if e.Body == target {
			return true
		}
	}

	return false
}

// datePrefix returns the YYYY-MM-DD part of an ISO-8601 timestamp, or empty when it is shorter.
//
// Parameters:
//   - ts: the timestamp.
//
// Returns:
//   - string: its date.
func datePrefix(ts string) string {

	if len(ts) >= 10 {
		return ts[:10]
	}

	return ""
}

// endregion
