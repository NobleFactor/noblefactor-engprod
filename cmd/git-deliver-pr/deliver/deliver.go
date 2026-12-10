// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/NobleFactor/devlore-cli/pkg/sink"
	"github.com/NobleFactor/devlore-cli/pkg/status"
)

// PublishOptions holds resolved parameters for `git deliver-pr publish`.
type PublishOptions struct {
	ManifestPath           string // resolved manifest path
	ExplicitPrNumber       *int   // optional CLI --pr override
	ScheduleProject        string // optional Schedule project title (--schedule-project)
	StateDirectoryOverride string // optional resolved GIT_DELIVER_PR_STATE_DIR override
	InitialWorkDir         string // caller's initial working directory
}

// PublishSummary is the structured result emitted when publish reports Ready.
type PublishSummary struct {
	Action           string           `json:"action"`
	Repository       string           `json:"repository"`
	PullRequest      int              `json:"pull_request"`
	Link             string           `json:"link"`
	PublishedHeadSha string           `json:"published_head_sha"`
	Checks           []CertifiedCheck `json:"checks"`
	RecordPath       string           `json:"record_path"`
	State            string           `json:"state"`
}

// FinishOptions holds resolved parameters for `git deliver-pr finish`.
type FinishOptions struct {
	PrNumber               int    // required PR number
	ScheduleProject        string // optional --schedule-project title; empty takes each issue's one "Schedule: …" project
	StateDirectoryOverride string // optional resolved GIT_DELIVER_PR_STATE_DIR override
	InitialWorkDir         string // caller's initial working directory
}

// StepFinishResult summarizes one updated Schedule issue row after finish.
type StepFinishResult struct {
	Repository string `json:"repository"`
	Step       int    `json:"step"`
	Project    string `json:"project"`
	State      string `json:"state"`
	Status     string `json:"status"`
	Worktree   string `json:"worktree"`
}

// FinishSummary is the structured result emitted when finish completes.
type FinishSummary struct {
	Action        string             `json:"action"`
	Repository    string             `json:"repository"`
	PullRequest   int                `json:"pull_request"`
	Link          string             `json:"link"`
	PublishedHead string             `json:"published_head"`
	MergeCommit   string             `json:"merge_commit"`
	Merged        string             `json:"merged"`
	Steps         []StepFinishResult `json:"steps"`
	State         string             `json:"state,omitempty"`
}

// Deliverer orchestrates `git deliver-pr publish` and `git deliver-pr finish`.
type Deliverer struct {
	git  *GitClient       // Git command client
	gh   *GitHubClient    // GitHub CLI client
	ci   *CiVerifier      // verifier of the checks GitHub reports on a commit
	narr *status.Narrator // devlore categorized status narrator
}

// region EXPORTED FUNCTIONS

// NewDeliverer constructs a Deliverer anchored to initialDir with the supplied devlore status narrator.
//
// Parameters:
//   - initialDir: caller's initial working directory.
//   - narr: optional status narrator (defaults to Discard when nil).
//
// Returns:
//   - *Deliverer: initialized deliverer.
func NewDeliverer(initialDir string, narr *status.Narrator) *Deliverer {

	if narr == nil {
		narr = status.NewNarrator("git-deliver-pr", sink.Discard())
	}

	git := &GitClient{dir: initialDir}
	gh := &GitHubClient{dir: initialDir}
	return &Deliverer{
		git:  git,
		gh:   gh,
		ci:   NewCiVerifier(gh),
		narr: narr,
	}
}

// endregion

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// Finish executes `git deliver-pr finish --pr <number>` with CI recovery, Option A PR-comment timing, issue/Schedule
// bookkeeping, SHA-guarded remote branch deletion, local-only close-branch cleanup, and canonical main sync.
//
// Parameters:
//   - ctx: parent context.
//   - opts: validated finish options.
//
// Returns:
//   - FinishSummary: structured completion result.
//   - error: fail-closed refusal on any unmet invariant.
func (d *Deliverer) Finish(ctx context.Context, opts FinishOptions) (FinishSummary, error) {

	initialFacts, err := d.git.InspectCheckout(ctx, true)
	if err != nil {
		return FinishSummary{}, err
	}

	d.git.SetWorkDir(initialFacts.WorktreeRoot)
	d.gh.SetWorkDir(initialFacts.WorktreeRoot)

	mainWorktree, err := d.git.MainWorktreePath(ctx)
	if err != nil {
		return FinishSummary{}, err
	}

	forbiddenDirs, err := d.git.ForbiddenStateDirs(ctx, initialFacts.WorktreeRoot, initialFacts.WorktreeGitDir, mainWorktree)
	if err != nil {
		return FinishSummary{}, err
	}

	store, err := NewStateStore(opts.StateDirectoryOverride, forbiddenDirs)
	if err != nil {
		return FinishSummary{}, err
	}

	rec, err := store.ReadReceiptForFinish(initialFacts.Repository, opts.PrNumber)
	if err != nil {
		return FinishSummary{}, err
	}

	forbiddenWithTopic, err := d.git.ForbiddenStateDirs(ctx, initialFacts.WorktreeRoot, initialFacts.WorktreeGitDir,
		rec.WorktreeRoot, mainWorktree)
	if err != nil {
		return FinishSummary{}, err
	}

	store, err = NewStateStore(opts.StateDirectoryOverride, forbiddenWithTopic)
	if err != nil {
		return FinishSummary{}, err
	}

	if err := d.git.ConfirmOriginDestination(ctx, initialFacts.Repository); err != nil {
		return FinishSummary{}, err
	}

	prURL := rec.PrURL
	if strings.TrimSpace(prURL) == "" {
		prURL = fmt.Sprintf("https://github.com/%s/pull/%d", initialFacts.Repository, opts.PrNumber)
	}

	if rec.FinishedAt != "" {
		d.narr.Note(fmt.Sprintf("PR #%d was already finished at %s; repeating zero writes.", opts.PrNumber, rec.FinishedAt))
		return FinishSummary{
			Action:        "finish",
			Repository:    initialFacts.Repository,
			PullRequest:   opts.PrNumber,
			Link:          prURL,
			PublishedHead: rec.PublishedHeadSha,
			MergeCommit:   rec.MergeCommitOID,
			Merged:        datePrefix(rec.MergedAt),
			Steps:         []StepFinishResult{},
			State:         "Already finished",
		}, nil
	}

	persisted := rec
	persisted.PrURL = prURL
	persisted.MainWorktree = mainWorktree
	if persisted.IssuesAdvanced == nil {
		persisted.IssuesAdvanced = []int{}
	}
	if persisted.IssuesClosed == nil {
		persisted.IssuesClosed = []int{}
	}

	var stepResults []StepFinishResult

	if !rec.GitHubRecorded || !rec.TrailersVerified {
		if _, err := d.git.VerifyCheckout(ctx, initialFacts.Repository, rec.WorktreeRoot, rec.Branch, true, rec.PublishedHeadSha); err != nil {
			return FinishSummary{}, err
		}

		delivery, err := d.gh.ViewPullRequest(ctx, initialFacts.Repository, opts.PrNumber,
			"number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid,mergedAt,mergeCommit")
		if err != nil {
			return FinishSummary{}, err
		}

		if err := VerifyPrIdentity(delivery, initialFacts.Repository, rec.Branch, rec.Target, opts.PrNumber, []string{"MERGED"}, rec.PublishedHeadSha); err != nil {
			return FinishSummary{}, err
		}

		if delivery.MergedAt == "" || !reSha1Hex.MatchString(delivery.MergeCommitOID) {
			return FinishSummary{}, newRefusal("MergeOutstanding",
				fmt.Sprintf("PR #%d is not yet merged with a recorded merge commit; refusing with zero GitHub writes and zero cleanup.", opts.PrNumber))
		}

		targetTip, err := d.fetchOriginBranch(ctx, rec.Target)
		if err != nil {
			return FinishSummary{}, err
		}

		hasBoundCI := rec.CiVerified &&
			rec.CiRefreshStatus != "failed" &&
			rec.CiVerifiedHeadSha == rec.PublishedHeadSha

		if !hasBoundCI {
			d.narr.Note(fmt.Sprintf("Establishing passing checks for merged #%d at %s", opts.PrNumber, rec.PublishedHeadSha[:7]))
			required, err := d.gh.GetRequiredStatusChecks(ctx, initialFacts.Repository, rec.Target)
			if err != nil {
				return FinishSummary{}, err
			}

			established, err := d.ci.ConfirmCommitChecks(ctx, initialFacts.Repository, opts.PrNumber, rec.PublishedHeadSha, required, nil)
			if err != nil {
				return FinishSummary{}, err
			}

			persisted.CiVerified = true
			persisted.CiVerifiedHeadSha = rec.PublishedHeadSha
			persisted.CiChecks = established
			persisted.CiVerifiedAt = formatUTCISO(time.Now())
			persisted.CiRefreshStatus = ""
			persisted.CiRefreshError = ""
			persisted.CiRefreshAt = ""
		}

		persisted.MergeCommitOID = delivery.MergeCommitOID
		persisted.MergedAt = delivery.MergedAt
		if delivery.URL != "" {
			persisted.PrURL = delivery.URL
		}

		// 1. Verify the merged commit is on origin/<target> and ends with the sign-off lines, added when the merge was
		// completed whatever the merge type, BEFORE the first GitHub write.
		onTarget, err := d.git.IsAncestor(ctx, persisted.MergeCommitOID, targetTip)
		if err != nil {
			return FinishSummary{}, err
		}

		if !onTarget {
			return FinishSummary{}, newRefusal("MergeCommitMissing",
				fmt.Sprintf("Merge commit %s is not on origin/%s; refusing with zero GitHub writes and zero cleanup.", persisted.MergeCommitOID, rec.Target))
		}

		if err := d.git.ConfirmLandedCommitTrailers(ctx, persisted.MergeCommitOID); err != nil {
			return FinishSummary{}, err
		}

		// 2. Find and check every issue's Schedule row before the first GitHub write. publish made the same checks before
		// its push; they run again because a row can change while the pull request waits for review.
		steps, err := finishSteps(initialFacts.Repository, persisted)
		if err != nil {
			return FinishSummary{}, err
		}

		branchLink := fmt.Sprintf("https://github.com/%s/tree/%s", initialFacts.Repository, rec.Branch)
		rows, err := d.confirmStepRows(ctx, steps, opts.ScheduleProject, branchLink, persisted.PrURL)
		if err != nil {
			return FinishSummary{}, err
		}

		// 3. Write ## Time in a command-owned delimited PR comment (never touching the PR body).
		timeSection, err := d.gh.ComputeTimeSection(ctx, initialFacts.Repository, opts.PrNumber)
		if err != nil {
			return FinishSummary{}, err
		}

		if err := d.gh.UpdatePrTimeComment(ctx, initialFacts.Repository, rec.Branch, rec.Target, opts.PrNumber, timeSection, rec.PublishedHeadSha); err != nil {
			return FinishSummary{}, err
		}

		// 4. Record merge evidence and the Schedule row of every advanced and closed issue, in the issue's own
		//    repository and on the project its row was found on, with readback.
		sha7 := persisted.MergeCommitOID[:7]
		day := datePrefix(persisted.MergedAt)

		for i, step := range steps {
			row := rows[i]
			recordComment := fmt.Sprintf("Merged in #%d as `%s` on %s (UTC).", opts.PrNumber, sha7, day)
			if step.Foreign {
				recordComment = fmt.Sprintf("Merged in %s#%d as `%s` on %s (UTC).", initialFacts.Repository, opts.PrNumber, sha7, day)
			}

			comments, err := d.gh.GetIssueComments(ctx, step.Repository, step.Number)
			if err != nil {
				return FinishSummary{}, err
			}

			if !containsCommentBody(comments, recordComment) {
				if err := d.gh.CommentOnIssue(ctx, step.Repository, step.Number, recordComment); err != nil {
					return FinishSummary{}, err
				}
			}

			issueState, err := d.gh.GetIssueState(ctx, step.Repository, step.Number)
			if err != nil {
				return FinishSummary{}, err
			}

			expectedState := "OPEN"
			expectedStatus := "In progress"
			if step.Close {
				if issueState != "CLOSED" {
					if err := d.gh.CloseIssue(ctx, step.Repository, step.Number); err != nil {
						return FinishSummary{}, err
					}
				}
				expectedState = "CLOSED"
				expectedStatus = "Closed"
			} else if issueState != "OPEN" {
				return FinishSummary{}, newRefusal("ClosureNotEstablished",
					fmt.Sprintf("%s is already closed; inspect its completion disposition before changing its row.", step.label()))
			}

			if err := d.gh.SetStepRow(ctx, row.ProjectTitle, row, expectedStatus, persisted.PrURL); err != nil {
				return FinishSummary{}, err
			}

			afterRow, err := d.gh.GetStepRow(ctx, step.Repository, row.ProjectTitle, step.Number)
			if err != nil {
				return FinishSummary{}, err
			}

			commentsBack, err := d.gh.GetIssueComments(ctx, step.Repository, step.Number)
			if err != nil {
				return FinishSummary{}, err
			}

			stateBack, err := d.gh.GetIssueState(ctx, step.Repository, step.Number)
			if err != nil {
				return FinishSummary{}, err
			}

			if afterRow == nil ||
				afterRow.ProjectID != row.ProjectID ||
				!containsCommentBody(commentsBack, recordComment) ||
				stateBack != expectedState ||
				afterRow.Status != expectedStatus ||
				afterRow.Worktree != persisted.PrURL {
				return FinishSummary{}, newRefusal("StepNotRecorded",
					fmt.Sprintf("%s did not read back as merged on %s.", step.label(), row.ProjectTitle))
			}

			stepResults = append(stepResults, StepFinishResult{
				Repository: step.Repository,
				Step:       step.Number,
				Project:    row.ProjectTitle,
				State:      stateBack,
				Status:     afterRow.Status,
				Worktree:   afterRow.Worktree,
			})
		}

		persisted.GitHubRecorded = true
		persisted.TrailersVerified = true
		if err := store.WriteReceiptAtomic(ctx, persisted, false); err != nil {
			return FinishSummary{}, err
		}
	} else {
		if !reSha1Hex.MatchString(persisted.MergeCommitOID) || strings.TrimSpace(persisted.MergedAt) == "" {
			return FinishSummary{}, newRefusal("PublicationRecordCorrupt",
				fmt.Sprintf("Publication record for #%d marked github_recorded=true but lacks valid merge_commit_oid/merged_at.", opts.PrNumber))
		}

		if rec.MainWorktree != "" && !canonicalPathsEqual(rec.MainWorktree, mainWorktree) {
			return FinishSummary{}, newRefusal("WorktreeRootMismatch",
				fmt.Sprintf("Recovery retry main worktree %q does not match recorded %q.", mainWorktree, rec.MainWorktree))
		}

		topicExists := dirExists(rec.WorktreeRoot)
		inMain := canonicalPathsEqual(initialFacts.WorktreeRoot, mainWorktree)
		inTopic := topicExists && canonicalPathsEqual(initialFacts.WorktreeRoot, rec.WorktreeRoot)

		if !topicExists && !inMain {
			return FinishSummary{}, newRefusal("WorktreeRootMismatch",
				fmt.Sprintf("Topic worktree %q was already removed; re-run finish from %q.", rec.WorktreeRoot, mainWorktree))
		}

		if topicExists && !inTopic && !inMain {
			return FinishSummary{}, newRefusal("WorktreeRootMismatch",
				fmt.Sprintf("Current worktree %q is neither recorded topic worktree %q nor main worktree %q.",
					initialFacts.WorktreeRoot, rec.WorktreeRoot, mainWorktree))
		}
	}

	// 5. Pre-cleanup topic recheck, conditional remote branch delete (--force-with-lease + --no-follow-tags)
	//    checkpointed once to the external receipt, and local-only git close-branch.
	if dirExists(rec.WorktreeRoot) {
		topicGit := &GitClient{dir: rec.WorktreeRoot}
		if _, err := topicGit.VerifyCheckout(ctx, initialFacts.Repository, rec.WorktreeRoot, rec.Branch, true, rec.PublishedHeadSha); err != nil {
			return FinishSummary{}, err
		}
	}

	if err := d.git.ConfirmOriginDestination(ctx, initialFacts.Repository); err != nil {
		return FinishSummary{}, err
	}

	if !persisted.RemoteBranchDeleted {
		latest, err := store.ReadReceiptLocked(ctx, persisted)
		if err != nil {
			return FinishSummary{}, err
		}
		mergeMonotonicReceiptFields(&persisted, latest)
	}

	if !persisted.RemoteBranchDeleted {
		if persisted.RemoteBranchDeleteAttempted {
			if err := d.resolveUncertainRemoteBranchDelete(ctx, store, &persisted); err != nil {
				return FinishSummary{}, err
			}
		} else {
			remoteNow, err := d.git.RemoteBranchHead(ctx, rec.Branch)
			if err != nil {
				return FinishSummary{}, err
			}

			if remoteNow == "" {
				persisted.RemoteBranchDeleted = true
				if err := store.WriteReceiptAtomic(ctx, persisted, false); err != nil {
					return FinishSummary{}, err
				}
			} else if remoteNow != rec.PublishedHeadSha {
				latest, err := store.ReadReceiptLocked(ctx, persisted)
				if err != nil {
					return FinishSummary{}, err
				}
				mergeMonotonicReceiptFields(&persisted, latest)

				if !persisted.RemoteBranchDeleted {
					if persisted.RemoteBranchDeleteAttempted {
						if err := d.resolveUncertainRemoteBranchDelete(ctx, store, &persisted); err != nil {
							return FinishSummary{}, err
						}
					} else {
						return FinishSummary{}, newRefusal("RemoteBranchAdvanced",
							fmt.Sprintf("Remote branch origin/%s advanced to %s (expected published SHA %s); preserving the newer remote ref and refusing cleanup.",
								rec.Branch, remoteNow, rec.PublishedHeadSha))
					}
				}
			} else {
				// Atomically claim the sole first leased delete under the OS-atomic receipt lock.
				// Any concurrent caller that loses the claim follows the uncertain-delete or post-checkpoint path
				// with zero further delete pushes.
				claim, latest, err := store.ClaimRemoteBranchDelete(ctx, persisted)
				if err != nil {
					return FinishSummary{}, err
				}
				persisted = latest

				switch claim {
				case RemoteDeleteAlreadyCompleted:
					// Another caller already completed remote deletion checkpoint; skip remote deletion.
				case RemoteDeleteAlreadyAttempted:
					if err := d.resolveUncertainRemoteBranchDelete(ctx, store, &persisted); err != nil {
						return FinishSummary{}, err
					}
				case RemoteDeleteClaimed:
					leaseArg := fmt.Sprintf("--force-with-lease=refs/heads/%s:%s", rec.Branch, rec.PublishedHeadSha)
					if _, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Conditionally deleting origin/%s at %s", rec.Branch, rec.PublishedHeadSha), false,
						"git", "push", "--no-follow-tags", leaseArg, "origin", ":refs/heads/"+rec.Branch); err != nil {
						return FinishSummary{}, err
					}

					afterDel, err := d.git.RemoteBranchHead(ctx, rec.Branch)
					if err != nil {
						return FinishSummary{}, err
					}

					if afterDel != "" {
						return FinishSummary{}, newRefusal("RemoteBranchDeleteUncertain",
							fmt.Sprintf("Remote branch origin/%s still exists at %s after conditional delete attempt; preserving origin/%s with zero further delete pushes for Owner inspection.",
								rec.Branch, afterDel, rec.Branch))
					}

					persisted.RemoteBranchDeleted = true
					if err := store.WriteReceiptAtomic(ctx, persisted, false); err != nil {
						return FinishSummary{}, err
					}
				}
			}
		}
	}

	if persisted.FinishedAt != "" {
		return FinishSummary{
			PullRequest:   opts.PrNumber,
			Link:          prURL,
			PublishedHead: persisted.PublishedHeadSha,
			MergeCommit:   persisted.MergeCommitOID,
			Merged:        datePrefix(persisted.MergedAt),
			Steps:         []StepFinishResult{},
			State:         "Already finished",
		}, nil
	}

	d.git.SetWorkDir(mainWorktree)
	d.gh.SetWorkDir(mainWorktree)

	topicExists := dirExists(rec.WorktreeRoot)
	localBranchRes, err := runCommand(ctx, mainWorktree, fmt.Sprintf("Checking local branch %s", rec.Branch), true,
		"git", "rev-parse", "--verify", "--quiet", "refs/heads/"+rec.Branch)
	if err != nil {
		return FinishSummary{}, err
	}
	localBranchExists := localBranchRes.ExitCode == 0

	if topicExists || localBranchExists {
		closeRes, err := runCommand(ctx, mainWorktree, fmt.Sprintf("Closing %s locally", rec.Branch), true,
			"git", "close-branch", "--local-only", "--branch", rec.Branch, "--target", rec.Target)
		if err != nil {
			return FinishSummary{}, err
		}

		if closeRes.ExitCode == 75 {
			return FinishSummary{}, &refusalError{
				ID:       "CanonicalSyncTempFail",
				ExitCode: ExitTempFail,
				Message: fmt.Sprintf("git close-branch closed %q locally but could not sync main worktree %q to %s (exit 75); reconcile %q and re-run finish (checkpoint preserved with finished_at unset).",
					rec.Branch, mainWorktree, rec.Target, mainWorktree),
			}
		}

		if closeRes.ExitCode != 0 {
			return FinishSummary{}, newRefusal("CloseBranchFailed",
				fmt.Sprintf("git close-branch exited %d: %s", closeRes.ExitCode, strings.TrimSpace(string(closeRes.Stderr))))
		}
	} else {
		branchRes, err := runCommand(ctx, mainWorktree, "Reading main worktree branch", true,
			"git", "symbolic-ref", "--quiet", "--short", "HEAD")
		if err != nil {
			return FinishSummary{}, err
		}

		mainBranch := ""
		if branchRes.ExitCode == 0 {
			mainBranch = strings.TrimSpace(string(branchRes.Stdout))
		}

		if mainBranch != rec.Target {
			dirtRes, err := runCommand(ctx, mainWorktree, "Checking main worktree tracked status before switch", false,
				"git", "status", "--porcelain=v1", "--untracked-files=no")
			if err != nil {
				return FinishSummary{}, err
			}

			if len(dirtRes.Stdout) > 0 {
				return FinishSummary{}, &refusalError{
					ID:       "CanonicalSyncTempFail",
					ExitCode: ExitTempFail,
					Message:  fmt.Sprintf("Cannot switch main worktree %q to %s because it has uncommitted tracked changes.", mainWorktree, rec.Target),
				}
			}

			if _, err := runCommand(ctx, mainWorktree, fmt.Sprintf("Switching main worktree to %s", rec.Target), false,
				"git", "checkout", rec.Target); err != nil {
				return FinishSummary{}, err
			}
		}
	}

	finalBranchRes, err := runCommand(ctx, mainWorktree, "Confirming main worktree branch", true,
		"git", "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return FinishSummary{}, err
	}

	if finalBranchRes.ExitCode != 0 || strings.TrimSpace(string(finalBranchRes.Stdout)) != rec.Target {
		return FinishSummary{}, &refusalError{
			ID:       "CanonicalSyncTempFail",
			ExitCode: ExitTempFail,
			Message:  fmt.Sprintf("Main worktree %q is not on %s; reconcile and re-run finish (checkpoint preserved with finished_at unset).", mainWorktree, rec.Target),
		}
	}

	freshTargetTip, err := d.fetchOriginBranchIntoRemoteRef(ctx, rec.Target)
	if err != nil {
		return FinishSummary{}, err
	}

	mainHeadRes, err := runCommand(ctx, mainWorktree, "Reading main worktree HEAD", false,
		"git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return FinishSummary{}, err
	}
	mainHead := strings.TrimSpace(string(mainHeadRes.Stdout))

	if mainHead != freshTargetTip {
		canFF, err := d.git.IsAncestor(ctx, mainHead, freshTargetTip)
		if err != nil {
			return FinishSummary{}, err
		}

		if !canFF {
			return FinishSummary{}, &refusalError{
				ID:       "CanonicalHeadMismatch",
				ExitCode: ExitTempFail,
				Message: fmt.Sprintf("Main worktree %q HEAD (%s) is ahead of or diverged from freshly fetched origin/%s (%s); reconcile and re-run finish (checkpoint preserved with finished_at unset).",
					mainWorktree, mainHead, rec.Target, freshTargetTip),
			}
		}

		ffRes, err := runCommand(ctx, mainWorktree, fmt.Sprintf("Fast-forwarding main worktree to origin/%s", rec.Target), true,
			"git", "merge", "--ff-only", freshTargetTip)
		if err != nil {
			return FinishSummary{}, err
		}

		if ffRes.ExitCode != 0 {
			return FinishSummary{}, &refusalError{
				ID:       "CanonicalSyncTempFail",
				ExitCode: ExitTempFail,
				Message: fmt.Sprintf("Could not fast-forward main worktree %q to origin/%s: %s",
					mainWorktree, rec.Target, strings.TrimSpace(string(ffRes.Stderr))),
			}
		}

		mainHeadRes, err = runCommand(ctx, mainWorktree, "Reading main worktree HEAD after fast-forward", false,
			"git", "rev-parse", "--verify", "HEAD")
		if err != nil {
			return FinishSummary{}, err
		}
		mainHead = strings.TrimSpace(string(mainHeadRes.Stdout))
	}

	if mainHead != freshTargetTip {
		return FinishSummary{}, &refusalError{
			ID:       "CanonicalHeadMismatch",
			ExitCode: ExitTempFail,
			Message: fmt.Sprintf("Main worktree %q HEAD (%s) does not equal freshly fetched origin/%s (%s); checkpoint preserved with finished_at unset.",
				mainWorktree, mainHead, rec.Target, freshTargetTip),
		}
	}

	hasLanded, err := d.git.IsAncestor(ctx, persisted.MergeCommitOID, mainHead)
	if err != nil {
		return FinishSummary{}, err
	}

	if !hasLanded {
		return FinishSummary{}, newRefusal("MergeCommitMissing",
			fmt.Sprintf("Main worktree %q (%s) does not contain merged commit %s.", mainWorktree, mainHead, persisted.MergeCommitOID))
	}

	if err := d.git.ConfirmLandedCommitTrailers(ctx, persisted.MergeCommitOID); err != nil {
		return FinishSummary{}, err
	}

	persisted.FinishedAt = formatUTCISO(time.Now())
	if err := store.WriteReceiptAtomic(ctx, persisted, false); err != nil {
		return FinishSummary{}, err
	}

	if stepResults == nil {
		stepResults = []StepFinishResult{}
	}

	d.narr.Succeed(fmt.Sprintf("Finished PR #%d (%s)", opts.PrNumber, persisted.MergeCommitOID[:7]))

	return FinishSummary{
		Action:        "finish",
		Repository:    initialFacts.Repository,
		PullRequest:   opts.PrNumber,
		Link:          persisted.PrURL,
		PublishedHead: rec.PublishedHeadSha,
		MergeCommit:   persisted.MergeCommitOID,
		Merged:        datePrefix(persisted.MergedAt),
		Steps:         stepResults,
	}, nil
}

// Publish executes `git deliver-pr publish` under tightened v1 entry conditions (no automatic staging, no automatic
// target merge), atomic first PR receipt binding, --no-follow-tags push, post-hook commit message verification, and
// single-deadline CI + readiness checks.
//
// Parameters:
//   - ctx: parent context.
//   - opts: validated publish options.
//
// Returns:
//   - PublishSummary: structured Ready summary.
//   - error: fail-closed refusal on any violation.
func (d *Deliverer) Publish(ctx context.Context, opts PublishOptions) (PublishSummary, error) {

	initialFacts, err := d.git.InspectCheckout(ctx, false)
	if err != nil {
		return PublishSummary{}, err
	}

	d.git.SetWorkDir(initialFacts.WorktreeRoot)
	d.gh.SetWorkDir(initialFacts.WorktreeRoot)

	forbiddenDirs, err := d.git.ForbiddenStateDirs(ctx, initialFacts.WorktreeRoot, initialFacts.WorktreeGitDir)
	if err != nil {
		return PublishSummary{}, err
	}

	manifest, err := LoadManifest(ctx, d.git, opts.ManifestPath, forbiddenDirs)
	if err != nil {
		return PublishSummary{}, err
	}

	if manifest.Target == "" {
		manifest.Target, err = d.gh.GetDefaultBranch(ctx, manifest.Repository)
		if err != nil {
			return PublishSummary{}, err
		}

		d.narr.Note(fmt.Sprintf("The manifest names no target; delivering to %s, the default branch of %s", manifest.Target, manifest.Repository))
	}

	if opts.ExplicitPrNumber != nil && manifest.PrNumber != nil && *opts.ExplicitPrNumber != *manifest.PrNumber {
		return PublishSummary{}, newRefusal("PullRequestPinConflict",
			fmt.Sprintf("CLI --pr #%d conflicts with manifest pr_number #%d; refusing.", *opts.ExplicitPrNumber, *manifest.PrNumber))
	}

	var pinnedPr *int
	if opts.ExplicitPrNumber != nil {
		pinnedPr = opts.ExplicitPrNumber
	} else {
		pinnedPr = manifest.PrNumber
	}

	checkout, err := d.git.VerifyCheckout(ctx, manifest.Repository, initialFacts.WorktreeRoot, manifest.Branch, false, "")
	if err != nil {
		return PublishSummary{}, err
	}

	if err := d.validateBranchRefs(ctx, manifest.Branch, manifest.Target); err != nil {
		return PublishSummary{}, err
	}

	store, err := NewStateStore(opts.StateDirectoryOverride, forbiddenDirs)
	if err != nil {
		return PublishSummary{}, err
	}

	if err := d.git.ConfirmOriginDestination(ctx, manifest.Repository); err != nil {
		return PublishSummary{}, err
	}

	targetTipOID, err := d.fetchOriginBranch(ctx, manifest.Target)
	if err != nil {
		return PublishSummary{}, err
	}

	pendingJournal, err := store.ReadPendingJournal(manifest.Repository, checkout.WorktreeRoot, manifest.Branch, manifest.Target, manifest.ManifestSha256)
	if err != nil {
		return PublishSummary{}, err
	}

	var existingRecord *DeliveryReceipt
	livePrHeadBeforePush := ""
	recoveredFromPending := false
	resumePendingCreate := false
	pendingSavedSha := ""
	pendingSavedBaseline := ""
	pendingSavedTargetTip := ""

	if pendingJournal != nil {
		recov, err := d.reconcilePendingJournal(ctx, store, checkout, manifest, targetTipOID, pendingJournal, pinnedPr)
		if err != nil {
			return PublishSummary{}, err
		}

		pinnedPr = recov.pinnedPr
		existingRecord = recov.existingRecord
		livePrHeadBeforePush = recov.liveHead
		recoveredFromPending = recov.recovered
		resumePendingCreate = recov.resumeCreate
		pendingSavedSha = recov.savedSha
		pendingSavedBaseline = recov.savedBaseline
		pendingSavedTargetTip = recov.savedTargetTip
	} else if pinnedPr != nil {
		existingRecord, err = store.ReadExistingReceipt(manifest.Repository, checkout.WorktreeRoot, manifest.Branch, manifest.Target, *pinnedPr)
		if err != nil {
			return PublishSummary{}, err
		}

		preView, err := d.gh.ViewPullRequest(ctx, manifest.Repository, *pinnedPr,
			"number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid")
		if err != nil {
			return PublishSummary{}, err
		}

		if err := VerifyPrIdentity(preView, manifest.Repository, manifest.Branch, manifest.Target, *pinnedPr, []string{"OPEN"}, ""); err != nil {
			return PublishSummary{}, err
		}

		livePrHeadBeforePush = preView.HeadRefOID
	} else {
		existingRecord, err = store.FindMatchingReceipt(manifest.Repository, checkout.WorktreeRoot, manifest.Branch, manifest.Target, manifest.ManifestSha256)
		if err != nil {
			return PublishSummary{}, err
		}

		if existingRecord != nil {
			num := existingRecord.PrNumber
			pinnedPr = &num
			existingRecord, err = store.ReadExistingReceipt(manifest.Repository, checkout.WorktreeRoot, manifest.Branch, manifest.Target, num)
			if err != nil {
				return PublishSummary{}, err
			}

			preView, err := d.gh.ViewPullRequest(ctx, manifest.Repository, num,
				"number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid")
			if err != nil {
				return PublishSummary{}, err
			}

			if err := VerifyPrIdentity(preView, manifest.Repository, manifest.Branch, manifest.Target, num, []string{"OPEN"}, ""); err != nil {
				return PublishSummary{}, err
			}

			livePrHeadBeforePush = preView.HeadRefOID
		} else {
			prList, err := d.gh.ListPullRequests(ctx, manifest.Repository, manifest.Branch)
			if err != nil {
				return PublishSummary{}, err
			}

			if len(prList) > 0 {
				var conflicts []string
				for _, item := range prList {
					conflicts = append(conflicts, fmt.Sprintf("#%d (%s)", item.Number, item.State))
				}

				return PublishSummary{}, newRefusal("AmbiguousPullRequestHistory",
					fmt.Sprintf("Branch %q in %s already has PR history (%s); pass --pr <number> to target an open PR explicitly. Refusing with zero writes.",
						manifest.Branch, manifest.Repository, strings.Join(conflicts, ", ")))
			}
		}
	}

	// Fail fast: before any commit or push, check what needs nothing the push or the merge makes.
	if err := d.confirmBeforePush(ctx, manifest, pinnedPr, opts.ScheduleProject); err != nil {
		return PublishSummary{}, err
	}

	baselineOID := targetTipOID
	recordedTargetTip := ""
	pushedHead := ""
	remoteHead := ""

	if recoveredFromPending || resumePendingCreate {
		staging, err := d.git.ConfirmIndexMatchesManifest(ctx, checkout.WorktreeRoot, manifest, false)
		if err != nil {
			return PublishSummary{}, err
		}

		d.warnPlainFileLinks(staging)

		if err := d.git.ConfirmFinalDeliveryCommit(ctx, checkout.WorktreeRoot, manifest, pendingSavedSha, "", pendingSavedBaseline, pendingSavedTargetTip); err != nil {
			return PublishSummary{}, err
		}

		baselineOID = pendingSavedBaseline
		recordedTargetTip = pendingSavedTargetTip
		pushedHead = pendingSavedSha
		remoteHead = pendingSavedSha
	} else {
		// Tightened v1 rule 1: require the complete delivery to already be staged matching the manifest (ZERO git add).
		staging, err := d.git.ConfirmIndexMatchesManifest(ctx, checkout.WorktreeRoot, manifest, false)
		if err != nil {
			return PublishSummary{}, err
		}

		d.warnPlainFileLinks(staging)

		isAlreadyPushedRetry := pinnedPr != nil && livePrHeadBeforePush == checkout.HeadOID && !staging.HasStaged

		if pinnedPr != nil && reSha1Hex.MatchString(livePrHeadBeforePush) {
			if err := d.ensureLocalCommitPresent(ctx, livePrHeadBeforePush, manifest.Branch); err != nil {
				return PublishSummary{}, err
			}

			isAnc, err := d.git.IsAncestor(ctx, livePrHeadBeforePush, checkout.HeadOID)
			if err != nil {
				return PublishSummary{}, err
			}

			if !isAnc {
				return PublishSummary{}, newRefusal("BaselineDiverged",
					fmt.Sprintf("Local HEAD %s does not descend from live PR #%d head %s; never rebase or diverge.",
						checkout.HeadOID, *pinnedPr, livePrHeadBeforePush))
			}

			if isAlreadyPushedRetry && existingRecord != nil && reSha1Hex.MatchString(existingRecord.BaselineHeadSha) {
				if d.commitExistsLocally(ctx, existingRecord.BaselineHeadSha) {
					baselineOID = existingRecord.BaselineHeadSha
				} else {
					baselineOID = livePrHeadBeforePush
				}
			} else {
				baselineOID = livePrHeadBeforePush
			}
		}

		// Tightened v1 rule 2: NO automatic target merge. New deliveries must already contain freshly fetched origin/<target>.
		if !isAlreadyPushedRetry {
			integrated, err := d.git.IsAncestor(ctx, targetTipOID, checkout.HeadOID)
			if err != nil {
				return PublishSummary{}, err
			}

			if !integrated {
				return PublishSummary{}, newRefusal("TargetNotIntegrated",
					fmt.Sprintf("Topic branch %q (%s) does not contain freshly fetched origin/%s (%s); integrate origin/%s and review the resulting candidate before publishing (branch and index left untouched).",
						manifest.Branch, checkout.HeadOID, manifest.Target, targetTipOID, manifest.Target))
			}

			if err := d.git.ConfirmOutgoingHistory(ctx, manifest, checkout.HeadOID, baselineOID, targetTipOID); err != nil {
				return PublishSummary{}, err
			}
		}

		committedHead := checkout.HeadOID
		preCommitHead := ""

		if staging.HasStaged {
			preCommitHead = checkout.HeadOID
			if _, err := d.git.ConfirmIndexMatchesManifest(ctx, checkout.WorktreeRoot, manifest, true); err != nil {
				return PublishSummary{}, err
			}

			stagedTreeRes, err := runCommand(ctx, d.git.WorkDir(), "Computing verified staged tree OID", false,
				"git", "write-tree")
			if err != nil {
				return PublishSummary{}, err
			}
			stagedTree := strings.TrimSpace(string(stagedTreeRes.Stdout))

			msgFile, cleanupMsg, err := writeTempFile("git-deliver-pr-commit", ".txt", []byte(manifest.CommitMessage))
			if err != nil {
				return PublishSummary{}, newRefusal("TempFileError", fmt.Sprintf("Cannot write commit message temp file: %v", err))
			}
			defer cleanupMsg()

			d.narr.Note("Committing verified staged delivery changes")
			if _, err := runCommand(ctx, d.git.WorkDir(), "Committing staged delivery changes", false,
				"git", "commit", "-F", msgFile); err != nil {
				return PublishSummary{}, err
			}

			committedHead, err = d.revParseHead(ctx)
			if err != nil {
				return PublishSummary{}, err
			}

			committedTree, err := d.revParseTree(ctx, committedHead)
			if err != nil {
				return PublishSummary{}, err
			}

			if committedTree != stagedTree {
				return PublishSummary{}, newRefusal("FinalDeliveryMismatch",
					fmt.Sprintf("Committed tree %s differs from verified staged tree %s (a commit hook changed it); refusing with zero pushes.", committedTree, stagedTree))
			}
		}

		if err := d.git.ConfirmOriginDestination(ctx, manifest.Repository); err != nil {
			return PublishSummary{}, err
		}

		latestTargetTip, err := d.fetchOriginBranch(ctx, manifest.Target)
		if err != nil {
			return PublishSummary{}, err
		}

		if latestTargetTip != targetTipOID {
			targetTipOID = latestTargetTip
			if pinnedPr == nil {
				baselineOID = targetTipOID
			}
		}

		recordedTargetTip = targetTipOID
		if isAlreadyPushedRetry && existingRecord != nil && reSha1Hex.MatchString(existingRecord.TargetTipSha) &&
			d.commitExistsLocally(ctx, existingRecord.TargetTipSha) {
			recordedTargetTip = existingRecord.TargetTipSha
		}

		if !isAlreadyPushedRetry {
			integratedNow, err := d.git.IsAncestor(ctx, targetTipOID, committedHead)
			if err != nil {
				return PublishSummary{}, err
			}

			if !integratedNow {
				return PublishSummary{}, newRefusal("TargetNotIntegrated",
					fmt.Sprintf("origin/%s advanced to %s and is no longer integrated in %q (%s); integrate origin/%s and review before publishing (refusing with zero pushes).",
						manifest.Target, targetTipOID, manifest.Branch, committedHead, manifest.Target))
			}
		}

		finalHead := committedHead
		if err := d.git.ConfirmFinalDeliveryCommit(ctx, checkout.WorktreeRoot, manifest, finalHead, preCommitHead, baselineOID, recordedTargetTip); err != nil {
			return PublishSummary{}, err
		}

		if err := d.git.ConfirmOriginDestination(ctx, manifest.Repository); err != nil {
			return PublishSummary{}, err
		}

		headNow, err := d.revParseHead(ctx)
		if err != nil {
			return PublishSummary{}, err
		}

		if headNow != finalHead {
			return PublishSummary{}, newRefusal("LocalHeadMismatch",
				fmt.Sprintf("HEAD moved concurrently from verified commit %s to %s; refusing push.", finalHead, headNow))
		}

		remoteBeforePush, err := d.git.RemoteBranchHead(ctx, manifest.Branch)
		if err != nil {
			return PublishSummary{}, err
		}

		if remoteBeforePush != finalHead {
			d.narr.Note(fmt.Sprintf("Pushing %s to refs/heads/%s (--no-follow-tags)", finalHead[:7], manifest.Branch))
			if _, err := runCommand(ctx, d.git.WorkDir(),
				fmt.Sprintf("Pushing verified commit %s to refs/heads/%s", finalHead, manifest.Branch), false,
				"git", "push", "--no-follow-tags", "origin", fmt.Sprintf("%s:refs/heads/%s", finalHead, manifest.Branch)); err != nil {
				return PublishSummary{}, err
			}
		}

		trackingRes, _ := runCommand(ctx, d.git.WorkDir(), "Checking remote tracking ref", true,
			"git", "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+manifest.Branch)
		if trackingRes.ExitCode == 0 {
			_, _ = runCommand(ctx, d.git.WorkDir(), "Ensuring upstream branch tracking", true,
				"git", "branch", "--set-upstream-to", "origin/"+manifest.Branch, manifest.Branch)
		}

		pushedHead = finalHead
		remoteHead, err = d.git.RemoteBranchHead(ctx, manifest.Branch)
		if err != nil {
			return PublishSummary{}, err
		}

		if remoteHead != pushedHead {
			return PublishSummary{}, newRefusal("RemoteHeadMismatch",
				fmt.Sprintf("Remote head for origin/%s is %q, expected pushed commit %q.", manifest.Branch, remoteHead, pushedHead))
		}
	}

	var prNumber int
	if pinnedPr != nil {
		prNumber = *pinnedPr
	} else {
		concurrent, err := d.gh.ListPullRequests(ctx, manifest.Repository, manifest.Branch)
		if err != nil {
			return PublishSummary{}, err
		}

		if len(concurrent) > 0 {
			var conflicts []string
			for _, item := range concurrent {
				conflicts = append(conflicts, fmt.Sprintf("#%d (%s)", item.Number, item.State))
			}

			return PublishSummary{}, newRefusal("AmbiguousPullRequestHistory",
				fmt.Sprintf("Branch %q has existing PR(s) (%s); refusing to create a duplicate PR.",
					manifest.Branch, strings.Join(conflicts, ", ")))
		}

		journal := PendingJournal{
			SchemaVersion:    1,
			Repository:       manifest.Repository,
			WorktreeRoot:     checkout.WorktreeRoot,
			Branch:           manifest.Branch,
			Target:           manifest.Target,
			BaselineHeadSha:  baselineOID,
			TargetTipSha:     targetTipOID,
			PublishedHeadSha: pushedHead,
			ManifestSha256:   manifest.ManifestSha256,
			KnownPrNumbers:   []int{},
			StartedAt:        formatUTCISO(time.Now()),
		}
		if err := store.WritePendingJournal(journal); err != nil {
			return PublishSummary{}, err
		}

		d.narr.Note(fmt.Sprintf("Opening pull request for %s -> %s", manifest.Branch, manifest.Target))
		prNumber, err = d.gh.CreatePullRequest(ctx, manifest.Repository, manifest.Target, manifest.Branch,
			manifest.PrTitle, manifest.RenderPullRequestBody())
		if err != nil {
			return PublishSummary{}, err
		}
	}

	livePR, err := d.gh.ViewPullRequest(ctx, manifest.Repository, prNumber,
		"number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid")
	if err != nil {
		return PublishSummary{}, err
	}

	if err := VerifyPrIdentity(livePR, manifest.Repository, manifest.Branch, manifest.Target, prNumber, []string{"OPEN"}, pushedHead); err != nil {
		return PublishSummary{}, err
	}

	rec := DeliveryReceipt{
		SchemaVersion:         1,
		Repository:            manifest.Repository,
		PrNumber:              prNumber,
		PrURL:                 livePR.URL,
		WorktreeRoot:          checkout.WorktreeRoot,
		Branch:                manifest.Branch,
		Target:                manifest.Target,
		BaselineHeadSha:       baselineOID,
		TargetTipSha:          recordedTargetTip,
		PublishedHeadSha:      pushedHead,
		RemoteHeadSha:         remoteHead,
		ManifestSha256:        manifest.ManifestSha256,
		Issue:                 manifest.Issue,
		ForeignIssue:          manifest.ForeignIssue,
		IssuesAdvanced:        manifest.IssuesAdvanced,
		IssuesClosed:          manifest.IssuesClosed,
		ForeignIssuesAdvanced: manifest.ForeignAdvanced,
		ForeignIssuesClosed:   manifest.ForeignClosed,
		PublishedAt:           formatUTCISO(time.Now()),
	}

	if existingRecord != nil &&
		existingRecord.CiVerified &&
		existingRecord.CiVerifiedHeadSha == pushedHead {
		rec.CiVerified = true
		rec.CiVerifiedHeadSha = existingRecord.CiVerifiedHeadSha
		rec.CiChecks = existingRecord.CiChecks
		rec.CiVerifiedAt = existingRecord.CiVerifiedAt
	}

	// Acquire/verify receipt binding atomically BEFORE CI polling so racing checkouts cannot overwrite each other.
	if err := store.WriteReceiptAtomic(ctx, rec, true); err != nil {
		return PublishSummary{}, err
	}

	_ = store.RemovePendingJournal(manifest.Repository, manifest.Branch)

	fallbackBudget, err := parsePositiveIntEnv("GIT_DELIVER_PR_POLL_BUDGET_SECONDS", maxBudgetSeconds, maxBudgetSeconds)
	if err != nil {
		return PublishSummary{}, err
	}

	ciBudget, err := parsePositiveIntEnv("GIT_DELIVER_PR_BUDGET_SECONDS", fallbackBudget, maxBudgetSeconds)
	if err != nil {
		return PublishSummary{}, err
	}

	discoveryNapSec, err := parsePositiveIntEnv("GIT_DELIVER_PR_FIRST_NAP_SECONDS", 10, maxBudgetSeconds)
	if err != nil {
		return PublishSummary{}, err
	}

	pollNapSec, err := parsePositiveIntEnv("GIT_DELIVER_PR_POLL_NAP_SECONDS", 30, maxBudgetSeconds)
	if err != nil {
		return PublishSummary{}, err
	}

	readyCtx, cancel := context.WithTimeout(ctx, time.Duration(ciBudget)*time.Second)
	defer cancel()

	d.narr.Note(fmt.Sprintf("Waiting for the checks on PR #%d (%s)", prNumber, pushedHead[:7]))
	certified, verifyErr := d.verifyReadiness(readyCtx, manifest, prNumber, pushedHead,
		time.Duration(discoveryNapSec)*time.Second, time.Duration(pollNapSec)*time.Second)
	if verifyErr != nil {
		rec.CiRefreshStatus = "failed"
		rec.CiRefreshError = verifyErr.Error()
		rec.CiRefreshAt = formatUTCISO(time.Now())
		failCtx, failCancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = store.WriteReceiptAtomic(failCtx, rec, true)
		failCancel()
		return PublishSummary{}, verifyErr
	}

	rec.CiVerified = true
	rec.CiVerifiedHeadSha = pushedHead
	rec.CiChecks = certified
	rec.CiVerifiedAt = formatUTCISO(time.Now())
	rec.CiRefreshStatus = ""
	rec.CiRefreshError = ""
	rec.CiRefreshAt = ""

	if err := store.WriteReceiptAtomic(readyCtx, rec, true); err != nil {
		return PublishSummary{}, err
	}

	if readyCtx.Err() != nil {
		return PublishSummary{}, newRefusal("DeadlineExceeded",
			fmt.Sprintf("Hard readiness deadline expired before reporting Ready for PR #%d.", prNumber))
	}

	d.narr.Succeed(fmt.Sprintf("PR #%d is ready (%d checks passed: %s)", prNumber, len(certified), describeChecks(certified)))

	return PublishSummary{
		Action:           "publish",
		Repository:       manifest.Repository,
		PullRequest:      prNumber,
		Link:             livePR.URL,
		PublishedHeadSha: pushedHead,
		Checks:           certified,
		RecordPath:       store.ReceiptPath(manifest.Repository, prNumber),
		State:            "Ready for Owner review and merge in GitHub",
	}, nil
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// adoptRecoveredPR verifies and persists a receipt for an interrupted PR creation that succeeded on GitHub.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - store: external state store.
//   - checkout: verified checkout facts.
//   - manifest: validated manifest.
//   - pr: matched open PR at savedSha.
//   - savedSha: journaled commit SHA.
//   - savedBaseline: journaled baseline SHA.
//   - savedTargetTip: journaled target tip SHA.
//
// Returns:
//   - pendingRecovery: adopted recovery state.
//   - error: refusal on identity or receipt binding conflict.
func (d *Deliverer) adoptRecoveredPR(
	ctx context.Context,
	store *StateStore,
	checkout CheckoutFacts,
	manifest Manifest,
	pr PullRequestView,
	savedSha, savedBaseline, savedTargetTip string,
) (pendingRecovery, error) {

	if err := VerifyPrIdentity(pr, manifest.Repository, manifest.Branch, manifest.Target, pr.Number, []string{"OPEN"}, savedSha); err != nil {
		return pendingRecovery{}, err
	}

	if _, err := store.ReadExistingReceipt(manifest.Repository, checkout.WorktreeRoot, manifest.Branch, manifest.Target, pr.Number); err != nil {
		return pendingRecovery{}, err
	}

	rec := DeliveryReceipt{
		SchemaVersion:         1,
		Repository:            manifest.Repository,
		PrNumber:              pr.Number,
		PrURL:                 pr.URL,
		WorktreeRoot:          checkout.WorktreeRoot,
		Branch:                manifest.Branch,
		Target:                manifest.Target,
		BaselineHeadSha:       savedBaseline,
		TargetTipSha:          savedTargetTip,
		PublishedHeadSha:      savedSha,
		RemoteHeadSha:         savedSha,
		ManifestSha256:        manifest.ManifestSha256,
		Issue:                 manifest.Issue,
		ForeignIssue:          manifest.ForeignIssue,
		IssuesAdvanced:        manifest.IssuesAdvanced,
		IssuesClosed:          manifest.IssuesClosed,
		ForeignIssuesAdvanced: manifest.ForeignAdvanced,
		ForeignIssuesClosed:   manifest.ForeignClosed,
		PublishedAt:           formatUTCISO(time.Now()),
	}

	if err := store.WriteReceiptAtomic(ctx, rec, true); err != nil {
		return pendingRecovery{}, err
	}

	_ = store.RemovePendingJournal(manifest.Repository, manifest.Branch)
	num := pr.Number
	return pendingRecovery{
		pinnedPr:       &num,
		existingRecord: &rec,
		liveHead:       savedSha,
		recovered:      true,
		savedSha:       savedSha,
		savedBaseline:  savedBaseline,
		savedTargetTip: savedTargetTip,
	}, nil
}

// commitExistsLocally reports whether commitOID exists as a commit object in the local repository.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - commitOID: 40-char commit OID.
//
// Returns:
//   - bool: true when commitOID exists locally.
func (d *Deliverer) commitExistsLocally(ctx context.Context, commitOID string) bool {

	res, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Checking local commit %s", commitOID), true,
		"git", "cat-file", "-e", commitOID+"^{commit}")
	return err == nil && res.ExitCode == 0
}

// ensureLocalCommitPresent verifies that commitOID exists locally, fetching origin/<branch> once if needed.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - commitOID: required baseline commit OID.
//   - branch: remote branch to fetch if absent.
//
// Returns:
//   - error: refusal if commitOID cannot be found locally.
func (d *Deliverer) ensureLocalCommitPresent(ctx context.Context, commitOID, branch string) error {

	if d.commitExistsLocally(ctx, commitOID) {
		return nil
	}

	_, _ = runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Fetching origin/%s for baseline verification", branch), true,
		"git", "fetch", "--quiet", "origin", "refs/heads/"+branch)
	if d.commitExistsLocally(ctx, commitOID) {
		return nil
	}

	return newRefusal("BaselineMissing",
		fmt.Sprintf("Live PR head %s is not present in local Git history; fetch or reconcile before publishing.", commitOID))
}

// fetchOriginBranch fetches origin's refs/heads/<branch> into FETCH_HEAD and returns its verified 40-char OID.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: remote branch short name.
//
// Returns:
//   - string: fetched 40-char commit OID.
//   - error: non-nil if git fetch or rev-parse fails.
func (d *Deliverer) fetchOriginBranch(ctx context.Context, branch string) (string, error) {

	if _, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Fetching origin/%s", branch), false,
		"git", "fetch", "--quiet", "origin", "refs/heads/"+branch); err != nil {
		return "", err
	}

	res, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Reading fetched origin/%s tip", branch), false,
		"git", "rev-parse", "--verify", "FETCH_HEAD")
	if err != nil {
		return "", err
	}

	oid := strings.TrimSpace(string(res.Stdout))
	if !reSha1Hex.MatchString(oid) {
		return "", newRefusal("RemoteHeadInvalid", fmt.Sprintf("Fetched origin/%s tip %q is invalid.", branch, oid))
	}

	return oid, nil
}

// fetchOriginBranchIntoRemoteRef fetches origin/<branch> updating refs/remotes/origin/<branch> and returns FETCH_HEAD.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: remote branch short name.
//
// Returns:
//   - string: fetched 40-char commit OID.
//   - error: non-nil on failure.
func (d *Deliverer) fetchOriginBranchIntoRemoteRef(ctx context.Context, branch string) (string, error) {

	refspec := fmt.Sprintf("+refs/heads/%s:refs/remotes/origin/%s", branch, branch)
	if _, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Fetching updated origin/%s", branch), false,
		"git", "fetch", "--quiet", "origin", refspec); err != nil {
		return "", err
	}

	res, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Reading fetched origin/%s tip", branch), false,
		"git", "rev-parse", "--verify", "FETCH_HEAD")
	if err != nil {
		return "", err
	}

	oid := strings.TrimSpace(string(res.Stdout))
	if !reSha1Hex.MatchString(oid) {
		return "", newRefusal("CanonicalHeadMismatch", fmt.Sprintf("Fetched target tip %q for origin/%s is invalid.", oid, branch))
	}

	return oid, nil
}

// reconcilePendingJournal resolves an interrupted publication journal against its saved SHA without modifying branch
// or remote refs.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - store: external state store.
//   - checkout: verified checkout facts.
//   - manifest: validated manifest.
//   - targetTipOID: freshly fetched origin/<target> tip.
//   - journal: pending publication journal.
//   - pinnedPr: optional explicit CLI/manifest PR number.
//
// Returns:
//   - pendingRecovery: reconciled journal state.
//   - error: refusal on mismatch or ambiguous PR history.
func (d *Deliverer) reconcilePendingJournal(
	ctx context.Context,
	store *StateStore,
	checkout CheckoutFacts,
	manifest Manifest,
	targetTipOID string,
	journal *PendingJournal,
	pinnedPr *int,
) (pendingRecovery, error) {

	savedSha := journal.PublishedHeadSha
	savedBaseline := targetTipOID
	if reSha1Hex.MatchString(journal.BaselineHeadSha) {
		savedBaseline = journal.BaselineHeadSha
	}
	savedTargetTip := savedBaseline
	if reSha1Hex.MatchString(journal.TargetTipSha) {
		savedTargetTip = journal.TargetTipSha
	}

	if checkout.HeadOID != savedSha {
		return pendingRecovery{}, newRefusal("PendingJournalHeadMismatch",
			fmt.Sprintf("Pending publication journal recorded head %s, but local HEAD is %s; reconcile before retrying (remote ref left unchanged).",
				savedSha, checkout.HeadOID))
	}

	dirtyRes, err := runCommand(ctx, d.git.WorkDir(), "Checking worktree cleanliness before journal recovery", false,
		"git", "--literal-pathspecs", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return pendingRecovery{}, err
	}

	if len(dirtyRes.Stdout) > 0 {
		return pendingRecovery{}, newRefusal("PendingJournalDirtyWorktree",
			fmt.Sprintf("Worktree has uncommitted changes while pending publication journal at %s is unresolved; reconcile first.", savedSha))
	}

	remoteBefore, err := d.git.RemoteBranchHead(ctx, manifest.Branch)
	if err != nil {
		return pendingRecovery{}, err
	}

	if remoteBefore != savedSha {
		return pendingRecovery{}, newRefusal("PendingJournalRemoteMismatch",
			fmt.Sprintf("Remote head for origin/%s is %q, expected pending journal SHA %q.", manifest.Branch, remoteBefore, savedSha))
	}

	allPRs, err := d.gh.ListPullRequests(ctx, manifest.Repository, manifest.Branch)
	if err != nil {
		return pendingRecovery{}, err
	}

	repoOwner, repoName, _ := strings.Cut(manifest.Repository, "/")
	var unknownPRs []PullRequestView
	var candidates []PullRequestView
	for _, pr := range allPRs {
		if hasInt(journal.KnownPrNumbers, pr.Number) {
			continue
		}
		unknownPRs = append(unknownPRs, pr)
		if pr.State == "OPEN" &&
			!pr.IsCrossRepository &&
			pr.HeadRepoOwner == repoOwner &&
			pr.HeadRepoName == repoName &&
			pr.HeadRefName == manifest.Branch &&
			pr.BaseRefName == manifest.Target &&
			pr.HeadRefOID == savedSha {
			candidates = append(candidates, pr)
		}
	}

	if pinnedPr != nil {
		if hasInt(journal.KnownPrNumbers, *pinnedPr) {
			return pendingRecovery{}, newRefusal("PendingJournalPrMismatch",
				fmt.Sprintf("Explicit --pr #%d predates pending journal at %s.", *pinnedPr, savedSha))
		}

		if len(candidates) != 1 || len(unknownPRs) != 1 || candidates[0].Number != *pinnedPr {
			return pendingRecovery{}, newRefusal("PendingJournalPrMismatch",
				fmt.Sprintf("Pending publication journal at %s does not uniquely match explicit --pr #%d.", savedSha, *pinnedPr))
		}

		return d.adoptRecoveredPR(ctx, store, checkout, manifest, candidates[0], savedSha, savedBaseline, savedTargetTip)
	}

	if len(candidates) == 1 && len(unknownPRs) == 1 {
		return d.adoptRecoveredPR(ctx, store, checkout, manifest, candidates[0], savedSha, savedBaseline, savedTargetTip)
	}

	if len(candidates) == 0 && len(unknownPRs) == 0 {
		return pendingRecovery{
			resumeCreate:   true,
			savedSha:       savedSha,
			savedBaseline:  savedBaseline,
			savedTargetTip: savedTargetTip,
		}, nil
	}

	return pendingRecovery{}, newRefusal("AmbiguousPullRequestHistory",
		"Interrupted publication journal reconciliation found ambiguous PR history; refusing before modifying branch or remote ref.")
}

// revParseHead returns the current 40-char HEAD commit OID.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//
// Returns:
//   - string: 40-char commit OID.
//   - error: non-nil on git failure.
func (d *Deliverer) revParseHead(ctx context.Context) (string, error) {

	res, err := runCommand(ctx, d.git.WorkDir(), "Reading HEAD OID", false, "git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", err
	}

	oid := strings.TrimSpace(string(res.Stdout))
	if !reSha1Hex.MatchString(oid) {
		return "", newRefusal("LocalHeadInvalid", fmt.Sprintf("HEAD OID %q is invalid.", oid))
	}

	return oid, nil
}

// revParseTree returns the 40-char tree OID for commitOID.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - commitOID: commit OID to inspect.
//
// Returns:
//   - string: 40-char tree OID.
//   - error: non-nil on git failure.
func (d *Deliverer) revParseTree(ctx context.Context, commitOID string) (string, error) {

	res, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Reading tree OID for %s", commitOID), false,
		"git", "rev-parse", "--verify", commitOID+"^{tree}")
	if err != nil {
		return "", err
	}

	oid := strings.TrimSpace(string(res.Stdout))
	if !reSha1Hex.MatchString(oid) {
		return "", newRefusal("LocalTreeInvalid", fmt.Sprintf("Tree OID %q for %s is invalid.", oid, commitOID))
	}

	return oid, nil
}

// validateBranchRefs verifies branch and target ref formats and refuses identical source and target branches.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: topic branch name.
//   - target: target branch name.
//
// Returns:
//   - error: refusal on invalid ref format or identical source/target.
func (d *Deliverer) validateBranchRefs(ctx context.Context, branch, target string) error {

	if _, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Validating branch ref %s", branch), false,
		"git", "check-ref-format", "refs/heads/"+branch); err != nil {
		return err
	}

	if _, err := runCommand(ctx, d.git.WorkDir(), fmt.Sprintf("Validating target ref %s", target), false,
		"git", "check-ref-format", "refs/heads/"+target); err != nil {
		return err
	}

	symRes, err := runCommand(ctx, d.git.WorkDir(), "Confirming HEAD ref differs from target", false,
		"git", "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return err
	}

	fullRef := strings.TrimSpace(string(symRes.Stdout))
	targetRef := "refs/heads/" + target
	if fullRef == targetRef || strings.EqualFold(fullRef, targetRef) {
		return newRefusal("IdenticalSourceAndTarget",
			fmt.Sprintf("Checked-out ref %q is identical to target ref %q; refusing.", fullRef, targetRef))
	}

	return nil
}

// confirmBeforePush makes the checks that need nothing the push or the merge makes, so a problem stops publish before
// its first commit or push rather than after the CI wait or the merge: every recorded issue has the Schedule row finish
// will update, and an open pull request being updated has a ready description and no unresolved review threads.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - manifest: validated manifest, its target resolved.
//   - pinnedPr: the open pull request being updated, or nil for a first publication.
//   - scheduleProject: the Schedule project title --schedule-project names, or empty.
//
// Returns:
//   - error: StepHasNoRow, StepRowAmbiguous, StepMoved, ClosureNotEstablished, PullRequestBodyNotReady, or
//     ThreadsNotEstablished refusal, or non-nil when GitHub cannot be read.
func (d *Deliverer) confirmBeforePush(ctx context.Context, manifest Manifest, pinnedPr *int, scheduleProject string) error {

	prURL := ""
	if pinnedPr != nil {
		prURL = fmt.Sprintf("https://github.com/%s/pull/%d", manifest.Repository, *pinnedPr)
	}

	branchLink := fmt.Sprintf("https://github.com/%s/tree/%s", manifest.Repository, manifest.Branch)
	if _, err := d.confirmStepRows(ctx, manifestSteps(manifest), scheduleProject, branchLink, prURL); err != nil {
		return err
	}

	if pinnedPr != nil {
		if _, err := d.confirmDescriptionAndThreads(ctx, manifest, *pinnedPr); err != nil {
			return err
		}
	}

	return nil
}

// confirmDescriptionAndThreads reads an open pull request and refuses when its description, or the issues GitHub says it
// closes, are not ready, or when a review thread is unresolved. None of these depends on CI, so publish checks them
// before it pushes to a pull request that exists, again before it waits for the checks, and once more after.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - manifest: validated manifest.
//   - prNumber: pull request number.
//
// Returns:
//   - PullRequestView: the pull request's state, head, mergeability, merge state, review decision, and description.
//   - error: PullRequestBodyNotReady or ThreadsNotEstablished refusal, or non-nil when GitHub cannot be read.
func (d *Deliverer) confirmDescriptionAndThreads(ctx context.Context, manifest Manifest, prNumber int) (PullRequestView, error) {

	view, err := d.gh.ViewPullRequest(ctx, manifest.Repository, prNumber,
		"state,headRefOid,mergeable,mergeStateStatus,reviewDecision,body,closingIssuesReferences")
	if err != nil {
		return PullRequestView{}, err
	}

	bodyProblems, err := ValidatePullRequestDescription(
		ctx, d.git, view.Body, manifest.Repository, manifest.Disposition(),
		fmt.Sprintf("Live PR #%d description", prNumber), true,
		view.ClosingReferencesPresent, view.ClosingReferences,
	)
	if err != nil {
		return PullRequestView{}, err
	}

	if len(bodyProblems) > 0 {
		return PullRequestView{}, newRefusal("PullRequestBodyNotReady",
			fmt.Sprintf("PR #%d description or linked issues in GitHub are not ready for merge (left untouched / read-only):\n- %s",
				prNumber, strings.Join(bodyProblems, "\n- ")))
	}

	threads, err := d.gh.GetReviewThreads(ctx, manifest.Repository, prNumber)
	if err != nil {
		return PullRequestView{}, err
	}

	if threads.HasNextPage || threads.UnresolvedCount != 0 {
		return PullRequestView{}, newRefusal("ThreadsNotEstablished",
			fmt.Sprintf("#%d review threads are unresolved (%d) or incomplete.", prNumber, threads.UnresolvedCount))
	}

	return view, nil
}

// confirmStepRows finds and checks the Schedule row of every issue a delivery records: the row exists, it links the
// branch or the pull request, and an advanced issue is still open. publish runs it before its push and finish before
// its first GitHub write.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - steps: the issues the delivery records.
//   - scheduleProject: the Schedule project title --schedule-project names, or empty.
//   - branchLink: the branch's link on GitHub.
//   - prURL: the pull request's link, or empty before the pull request exists.
//
// Returns:
//   - []*StepRow: each issue's row, in the order of steps.
//   - error: StepHasNoRow, StepRowAmbiguous, StepMoved, or ClosureNotEstablished refusal, or non-nil when GitHub
//     cannot be read.
func (d *Deliverer) confirmStepRows(ctx context.Context, steps []finishStep, scheduleProject, branchLink, prURL string) ([]*StepRow, error) {

	rows := make([]*StepRow, len(steps))
	for i, step := range steps {
		row, err := d.gh.GetStepRow(ctx, step.Repository, scheduleProject, step.Number)
		if err != nil {
			return nil, err
		}

		if row == nil {
			where := "any project titled \"Schedule: …\""
			if scheduleProject != "" {
				where = fmt.Sprintf("%q nor on %s", scheduleProject, where)
			}

			return nil, newRefusal("StepHasNoRow",
				fmt.Sprintf("%s has no row on %s; refusing before the first GitHub write.", step.label(), where))
		}

		if row.Worktree != branchLink && (prURL == "" || row.Worktree != prURL) {
			expected := branchLink
			if prURL != "" {
				expected = branchLink + " or " + prURL
			}

			return nil, newRefusal("StepMoved",
				fmt.Sprintf("%s row on %s links %q, not %s: the step has moved; refusing before the first GitHub write.",
					step.label(), row.ProjectTitle, row.Worktree, expected))
		}

		if !step.Close {
			issueState, err := d.gh.GetIssueState(ctx, step.Repository, step.Number)
			if err != nil {
				return nil, err
			}

			if issueState != "OPEN" {
				return nil, newRefusal("ClosureNotEstablished",
					fmt.Sprintf("%s is already closed; inspect its completion disposition before changing its row.", step.label()))
			}
		}

		rows[i] = row
	}

	return rows, nil
}

// verifyReadiness checks what does not depend on CI first (the live PR description, closingIssuesReferences, review
// threads, and a conflict with the target), then waits for the checks on the pushed head, checks the description and
// threads again with mergeability, merge state, and review decision, and reads the checks and the head again before
// Ready, under one shared deadline.
//
// Parameters:
//   - ctx: context carrying the single hard deadline.
//   - manifest: validated manifest.
//   - prNumber: pull request number.
//   - pushedHead: exact 40-char published head SHA.
//   - discoveryNap: sleep before the first read of the checks.
//   - pollNap: interval between reads of the checks.
//
// Returns:
//   - []CertifiedCheck: every check on the pushed head, all passed, including every check the target's rules require.
//   - error: refusal on any failed readiness check or deadline expiry.
func (d *Deliverer) verifyReadiness(
	ctx context.Context,
	manifest Manifest,
	prNumber int,
	pushedHead string,
	discoveryNap, pollNap time.Duration,
) ([]CertifiedCheck, error) {

	// Fail fast: what does not depend on CI is checked before the wait, so a problem stops the run in seconds.
	earlyPR, err := d.confirmDescriptionAndThreads(ctx, manifest, prNumber)
	if err != nil {
		return nil, err
	}

	if earlyPR.Mergeable == "CONFLICTING" {
		return nil, newRefusal("NotMergeable",
			fmt.Sprintf("#%d conflicts with %s; merge origin/%s into the branch and publish again.", prNumber, manifest.Target, manifest.Target))
	}

	required, err := d.gh.GetRequiredStatusChecks(ctx, manifest.Repository, manifest.Target)
	if err != nil {
		return nil, err
	}

	certified, err := d.ci.WaitCommitChecks(ctx, manifest.Repository, prNumber, pushedHead, required, discoveryNap, pollNap)
	if err != nil {
		return nil, err
	}

	// After the wait, the same again, since the description and threads can change while CI runs, then what CI decides.
	gatePR, err := d.confirmDescriptionAndThreads(ctx, manifest, prNumber)
	if err != nil {
		return nil, err
	}

	headReady := gatePR.State == "OPEN" && gatePR.HeadRefOID == pushedHead && gatePR.Mergeable == "MERGEABLE"
	cleanState := gatePR.MergeStateStatus == "CLEAN" && (gatePR.ReviewDecision == "" || gatePR.ReviewDecision == "APPROVED")
	awaitingOwner := gatePR.MergeStateStatus == "BLOCKED" && gatePR.ReviewDecision == "REVIEW_REQUIRED"

	if !headReady || (!cleanState && !awaitingOwner) {
		return nil, newRefusal("NotMergeable",
			fmt.Sprintf("#%d head, merge state (%s), or review decision (%s) is not ready.",
				prNumber, gatePR.MergeStateStatus, gatePR.ReviewDecision))
	}

	if _, err := d.ci.ConfirmCommitChecks(ctx, manifest.Repository, prNumber, pushedHead, required, certified); err != nil {
		return nil, err
	}

	finalPR, err := d.gh.ViewPullRequest(ctx, manifest.Repository, prNumber,
		"number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid")
	if err != nil {
		return nil, err
	}

	if err := VerifyPrIdentity(finalPR, manifest.Repository, manifest.Branch, manifest.Target, prNumber, []string{"OPEN"}, pushedHead); err != nil {
		return nil, err
	}

	return certified, nil
}

// resolveUncertainRemoteBranchDelete handles a retry or concurrent loser that sees remote_branch_delete_attempted=true
// without remote_branch_deleted=true. If the remote ref is absent, it completes the remote_branch_deleted checkpoint
// with zero further pushes; if present and still uncheckpointed, it preserves the remote ref untouched for the Owner.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - store: external receipt store.
//   - persisted: caller's receipt updated in place on checkpoint completion.
//
// Returns:
//   - error: RemoteBranchDeleteUncertain refusal when the remote ref still exists without a completed checkpoint.
func (d *Deliverer) resolveUncertainRemoteBranchDelete(
	ctx context.Context,
	store *StateStore,
	persisted *DeliveryReceipt,
) error {

	remoteNow, err := d.git.RemoteBranchHead(ctx, persisted.Branch)
	if err != nil {
		return err
	}

	if remoteNow != "" {
		latest, readErr := store.ReadReceiptLocked(ctx, *persisted)
		if readErr != nil {
			return readErr
		}
		mergeMonotonicReceiptFields(persisted, latest)
		if persisted.RemoteBranchDeleted {
			return nil
		}

		if remoteNow == persisted.PublishedHeadSha {
			return newRefusal("RemoteBranchDeleteUncertain",
				fmt.Sprintf("A prior or concurrent finish attempt already sent a leased delete for origin/%s at %s without confirming the outcome, and origin/%s currently exists at %s (it may have been recreated or the prior delete may not have applied). Preserving origin/%s with zero further delete pushes; verify whether origin/%s should be kept or deleted manually by the Owner before retrying finish.",
					persisted.Branch, persisted.PublishedHeadSha, persisted.Branch, remoteNow, persisted.Branch, persisted.Branch))
		}

		return newRefusal("RemoteBranchDeleteUncertain",
			fmt.Sprintf("A prior or concurrent finish attempt already sent a leased delete for origin/%s at %s without confirming the outcome, and origin/%s now exists at newer SHA %s. Preserving origin/%s with zero further delete pushes; verify whether origin/%s should be kept or deleted manually by the Owner before retrying finish.",
				persisted.Branch, persisted.PublishedHeadSha, persisted.Branch, remoteNow, persisted.Branch, persisted.Branch))
	}

	persisted.RemoteBranchDeleted = true
	return store.WriteReceiptAtomic(ctx, *persisted, false)
}

// warnPlainFileLinks narrates a warning naming the declared links that this worktree holds as plain files, as Git
// checks a link out when core.symlinks is false. Git still publishes them as links; nothing is refused.
//
// Parameters:
//   - staging: the result of ConfirmIndexMatchesManifest.
func (d *Deliverer) warnPlainFileLinks(staging IndexCheckResult) {

	if len(staging.PlainFileLinks) == 0 {
		return
	}

	d.narr.Warn(fmt.Sprintf("Declared links held as plain files in this worktree, because core.symlinks is false: %s. Git publishes them as links.",
		strings.Join(staging.PlainFileLinks, ", ")))
}

// endregion

// endregion

// region SUPPORTING TYPES

// finishStep names one issue that finish records, in the pull request's repository or in another.
type finishStep struct {
	Repository string // owner/repo holding the issue
	Number     int    // issue number
	Foreign    bool   // true when Repository is not the pull request's repository
	Close      bool   // true when the delivery closes the issue
}

// region UNEXPORTED METHODS

// region Behaviors

// label renders the step as #number in the pull request's repository, or as owner/repo#number in another.
//
// Returns:
//   - string: the issue reference used in narration and refusal text.
func (s finishStep) label() string {

	if s.Foreign {
		return fmt.Sprintf("%s#%d", s.Repository, s.Number)
	}

	return fmt.Sprintf("#%d", s.Number)
}

// endregion

// endregion

type pendingRecovery struct {
	pinnedPr       *int
	existingRecord *DeliveryReceipt
	liveHead       string
	recovered      bool
	resumeCreate   bool
	savedSha       string
	savedBaseline  string
	savedTargetTip string
}

// endregion

// region HELPER FUNCTIONS

// containsCommentBody reports whether any comment entry carries exact body text.
//
// Parameters:
//   - entries: comment entries.
//   - target: exact comment text.
//
// Returns:
//   - bool: true when matched.
func containsCommentBody(entries []CommentEntry, target string) bool {

	for _, e := range entries {
		if e.Body == target {
			return true
		}
	}

	return false
}

// datePrefix returns the leading YYYY-MM-DD portion of an ISO timestamp, or empty string if shorter than 10 chars.
//
// Parameters:
//   - ts: ISO-8601 timestamp string.
//
// Returns:
//   - string: YYYY-MM-DD prefix.
func datePrefix(ts string) string {

	if len(ts) >= 10 {
		return ts[:10]
	}

	return ""
}

// dirExists reports whether path exists and is a directory.
//
// Parameters:
//   - path: filesystem path.
//
// Returns:
//   - bool: true when path is an existing directory.
func dirExists(path string) bool {

	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// manifestSteps lists the issues a manifest records, in the order finish records them: the pull request repository's
// advanced and closed issues, then the advanced and closed issues in other repositories.
//
// Parameters:
//   - manifest: validated manifest.
//
// Returns:
//   - []finishStep: the issues in recording order.
func manifestSteps(manifest Manifest) []finishStep {

	steps := make([]finishStep, 0, len(manifest.IssuesAdvanced)+len(manifest.IssuesClosed)+
		len(manifest.ForeignAdvanced)+len(manifest.ForeignClosed))

	for _, num := range manifest.IssuesAdvanced {
		steps = append(steps, finishStep{Repository: manifest.Repository, Number: num})
	}

	for _, num := range manifest.IssuesClosed {
		steps = append(steps, finishStep{Repository: manifest.Repository, Number: num, Close: true})
	}

	for _, ref := range manifest.ForeignAdvanced {
		steps = append(steps, finishStep{Repository: ref.Repository, Number: ref.Number, Foreign: true})
	}

	for _, ref := range manifest.ForeignClosed {
		steps = append(steps, finishStep{Repository: ref.Repository, Number: ref.Number, Foreign: true, Close: true})
	}

	return steps
}

// finishSteps lists the issues that finish records, from a receipt: the pull request repository's advanced and closed
// issues, then the advanced and closed issues in other repositories.
//
// Parameters:
//   - repo: owner/repo slug of the pull request.
//   - rec: the delivery receipt.
//
// Returns:
//   - []finishStep: the issues in recording order.
//   - error: PublicationRecordCorrupt when a recorded issue in another repository is malformed.
func finishSteps(repo string, rec DeliveryReceipt) ([]finishStep, error) {

	steps := make([]finishStep, 0, len(rec.IssuesAdvanced)+len(rec.IssuesClosed)+
		len(rec.ForeignIssuesAdvanced)+len(rec.ForeignIssuesClosed))

	for _, num := range rec.IssuesAdvanced {
		steps = append(steps, finishStep{Repository: repo, Number: num})
	}

	for _, num := range rec.IssuesClosed {
		steps = append(steps, finishStep{Repository: repo, Number: num, Close: true})
	}

	addForeign := func(refs []IssueRef, closeIssue bool) error {
		for _, ref := range refs {
			if !reRepoSlug.MatchString(ref.Repository) || ref.Number <= 0 || strings.EqualFold(ref.Repository, repo) {
				return newRefusal("PublicationRecordCorrupt",
					fmt.Sprintf("Publication record for %s#%d lists a malformed issue in another repository: %s.", repo, rec.PrNumber, ref))
			}

			steps = append(steps, finishStep{Repository: ref.Repository, Number: ref.Number, Foreign: true, Close: closeIssue})
		}

		return nil
	}

	if err := addForeign(rec.ForeignIssuesAdvanced, false); err != nil {
		return nil, err
	}

	if err := addForeign(rec.ForeignIssuesClosed, true); err != nil {
		return nil, err
	}

	return steps, nil
}

// endregion
