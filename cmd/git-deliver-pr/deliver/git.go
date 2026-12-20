// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var (
	reAssistedBy   = regexp.MustCompile(`^Assisted-by:[ \t]+\S+`)
	reCoAuthoredBy = regexp.MustCompile(`(?i)^Co-authored-by:[ \t]+\S+`)
	reDashes       = regexp.MustCompile(`^-{3,}$`)
	reSignedOffBy  = regexp.MustCompile(`^Signed-off-by:[ \t]+\S+`)
)

// GitClient runs git, without a shell, in one working directory.
type GitClient struct {
	dir string // working directory for git commands
}

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// CloseBranch runs `git close-branch --local-only` for branch, which removes its worktree and its local branch and
// brings this worktree, the main one, up to date with target.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the pull request's branch.
//   - target: the branch it merged into.
//
// Returns:
//   - error: MainNotSynced (exit 75) when git close-branch closed the branch but could not bring the main worktree up
//     to date, or CloseBranchFailed when it failed otherwise.
func (g *GitClient) CloseBranch(ctx context.Context, branch, target string) error {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Closing %s locally", branch), true,
		"git", "close-branch", "--local-only", "--branch", branch, "--target", target)
	if err != nil {
		return err
	}

	detail := strings.TrimSpace(string(res.Stderr))
	switch res.ExitCode {
	case 0:
		return nil
	case ExitTempFail:
		return &refusalError{
			ID:       "MainNotSynced",
			ExitCode: ExitTempFail,
			Message: fmt.Sprintf("git close-branch closed %s but could not bring %s up to date with %s; fix that worktree and run finish again: %s",
				branch, g.dir, target, detail),
		}
	default:
		return newRefusal("CloseBranchFailed", fmt.Sprintf("git close-branch exited %d: %s", res.ExitCode, detail))
	}
}

// ConfirmSignOffLines confirms that commit ends with the sign-off lines, Signed-off-by and Assisted-by, as git reads
// its trailers. A squash merge on GitHub can end with a block GitHub adds below them: a line of dashes, then a
// Co-authored-by line for each commit author other than the person who merged. The lines are read above that block.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - commit: the commit the merge put on the target.
//
// Returns:
//   - error: TrailersMissing when either line is absent.
func (g *GitClient) ConfirmSignOffLines(ctx context.Context, commit string) error {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading the message of %s", commit), false,
		"git", "log", "--max-count=1", "--format=%B", commit, "--")
	if err != nil {
		return err
	}

	path, cleanup, err := writeTempFile("git-deliver-pr-message", ".txt",
		[]byte(withoutGitHubCoAuthors(string(res.Stdout))))
	if err != nil {
		return newRefusal("TempFileError",
			fmt.Sprintf("Cannot write the message of %s to a temporary file: %v", commit, err))
	}
	defer cleanup()

	res, err = runCommand(ctx, g.dir, fmt.Sprintf("Reading the trailers of %s", commit), false,
		"git", "interpret-trailers", "--parse", "--no-divider", path)
	if err != nil {
		return err
	}

	signed, assisted := false, false
	for _, line := range strings.Split(normalizeNewlines(string(res.Stdout)), "\n") {
		line = strings.TrimSpace(line)
		signed = signed || reSignedOffBy.MatchString(line)
		assisted = assisted || reAssistedBy.MatchString(line)
	}

	if !signed || !assisted {
		return newRefusal("TrailersMissing",
			fmt.Sprintf("Merged commit %s does not end with both sign-off lines, Signed-off-by and Assisted-by.", commit))
	}

	return nil
}

// DeleteRemoteBranch deletes branch on origin when origin has it, and only while it still points at head.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the pull request's branch.
//   - head: the pull request's head commit.
//
// Returns:
//   - bool: true when origin had the branch and it was deleted.
//   - error: RemoteBranchMoved when origin's branch points at another commit, or non-nil when git fails.
func (g *GitClient) DeleteRemoteBranch(ctx context.Context, branch, head string) (bool, error) {

	ref := "refs/heads/" + branch
	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading origin/%s", branch), false, "git", "ls-remote", "origin", ref)
	if err != nil {
		return false, err
	}

	remote := ""
	for _, line := range strings.Split(strings.TrimSpace(string(res.Stdout)), "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[1] == ref {
			remote = fields[0]
		}
	}

	if remote == "" {
		return false, nil
	}

	if remote != head {
		return false, newRefusal("RemoteBranchMoved",
			fmt.Sprintf("origin/%s is at %s, not at %s, the head that merged; finish leaves it.", branch, remote, head))
	}

	_, err = runCommand(ctx, g.dir, fmt.Sprintf("Deleting origin/%s", branch), false,
		"git", "push", "--no-follow-tags", fmt.Sprintf("--force-with-lease=%s:%s", ref, head), "origin", ":"+ref)

	return err == nil, err
}

// Fetch fetches branch from origin, which brings the commits merged into it into the local object store.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the branch to fetch.
//
// Returns:
//   - error: non-nil when git fetch fails.
func (g *GitClient) Fetch(ctx context.Context, branch string) error {

	_, err := runCommand(ctx, g.dir, fmt.Sprintf("Fetching origin/%s", branch), false,
		"git", "fetch", "--quiet", "--no-tags", "origin", "refs/heads/"+branch)

	return err
}

// HasLocalBranch reports whether the repository has branch locally.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the branch to look for.
//
// Returns:
//   - bool: true when refs/heads/<branch> exists.
//   - error: non-nil when git cannot be run.
func (g *GitClient) HasLocalBranch(ctx context.Context, branch string) (bool, error) {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Looking for local branch %s", branch), true,
		"git", "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if err != nil {
		return false, err
	}

	return res.ExitCode == 0, nil
}

// MainWorktree returns the path of the repository's main worktree, the first that git worktree list names.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//
// Returns:
//   - string: the main worktree's path.
//   - error: non-nil when git fails or names no worktree.
func (g *GitClient) MainWorktree(ctx context.Context) (string, error) {

	res, err := runCommand(ctx, g.dir, "Locating the main worktree", false, "git", "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", err
	}

	for _, rec := range splitGitNulRecords(res.Stdout) {
		if path, ok := strings.CutPrefix(rec, "worktree "); ok {
			return path, nil
		}
	}

	return "", newRefusal("MainWorktreeMissing", "git worktree list names no worktree.")
}

// Repository returns origin's GitHub repository.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//
// Returns:
//   - string: the repository as owner/repo.
//   - error: non-nil when origin is missing or is not a GitHub repository.
func (g *GitClient) Repository(ctx context.Context) (string, error) {

	res, err := runCommand(ctx, g.dir, "Reading origin's URL", false, "git", "remote", "get-url", "origin")
	if err != nil {
		return "", err
	}

	return parseGitHubRepository(string(res.Stdout))
}

// endregion

// endregion
