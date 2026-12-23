// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// keepsOwnFolder says that the system won't remove a folder that is a running program's working directory, as Windows
// won't. A test sets it.
var keepsOwnFolder = runtime.GOOS == "windows"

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

// CheckCloseBranch asks `git close-branch --dry-run` what stands in the way of closing branch as CloseBranch does. It
// removes nothing, and moves no worktree.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the pull request's branch.
//   - target: the branch it merged into.
//
// Returns:
//   - []error: CloseRefused when it would not remove the worktree and the local branch, and MainNotSynced when it could
//     not bring the main worktree up to date; or CloseNotChecked when it could not say.
func (g *GitClient) CheckCloseBranch(ctx context.Context, branch, target string) []error {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Checking that %s can be closed locally", branch), true,
		"git", "close-branch", "--dry-run", "--local-only", "--branch", branch, "--target", target)
	if err != nil {
		return []error{err}
	}

	var failures []error
	text := strings.TrimSpace(normalizeNewlines(string(res.Stderr)))
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, ".")
		if _, reason, found := strings.Cut(line, "REFUSED: "); found {
			failures = append(failures, newRefusal("CloseRefused", fmt.Sprintf("%s can't be closed here: %s.", branch, reason)))
		}
		if _, reason, found := strings.Cut(line, "Would fail to sync "); found {
			failures = append(failures, newRefusal("MainNotSynced",
				fmt.Sprintf("The main worktree can't be brought up to date, %s.", reason)))
		}
	}

	if len(failures) == 0 && res.ExitCode != 0 {
		failures = []error{newRefusal("CloseNotChecked", fmt.Sprintf("git close-branch --dry-run exited %d: %s", res.ExitCode, text))}
	}

	return failures
}

// CheckRemoteBranch checks that DeleteRemoteBranch can delete branch: that origin's copy, when it has one, is still at
// head, and that origin takes the push, which git asks of it without making it.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the pull request's branch.
//   - head: the pull request's head commit.
//
// Returns:
//   - error: RemoteBranchMoved when origin's branch points at another commit, or non-nil when git fails.
func (g *GitClient) CheckRemoteBranch(ctx context.Context, branch, head string) error {

	_, err := g.deleteRemoteBranch(ctx, branch, head, "--dry-run")

	return err
}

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

	return g.deleteRemoteBranch(ctx, branch, head)
}

// deleteRemoteBranch pushes the deletion of branch to origin when origin has it, and only while it still points at head.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the pull request's branch.
//   - head: the pull request's head commit.
//   - options: further options for git push, such as --dry-run.
//
// Returns:
//   - bool: true when origin had the branch and git pushed.
//   - error: RemoteBranchMoved when origin's branch points at another commit, or non-nil when git fails.
func (g *GitClient) deleteRemoteBranch(ctx context.Context, branch, head string, options ...string) (bool, error) {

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
			fmt.Sprintf("origin/%s is at %s, not at %s, the head that merged. Deliver the commits pushed after the merge "+
				"from another branch, and delete this one.", branch, remote, head))
	}

	push := append([]string{"push", "--no-follow-tags", fmt.Sprintf("--force-with-lease=%s:%s", ref, head)}, options...)
	_, err = runCommand(ctx, g.dir, fmt.Sprintf("Deleting origin/%s", branch), false, "git", append(push, "origin", ":"+ref)...)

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

// Worktrees returns the paths of the repository's main worktree, the first that git worktree list names, and of the
// linked worktree that has branch checked out.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: the branch to look for.
//
// Returns:
//   - string: the main worktree's path.
//   - string: the linked worktree's path, or empty when no linked worktree has branch checked out.
//   - error: non-nil when git fails or names no worktree.
func (g *GitClient) Worktrees(ctx context.Context, branch string) (string, string, error) {

	res, err := runCommand(ctx, g.dir, "Listing the worktrees", false, "git", "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", "", err
	}

	main, path := "", ""
	for _, rec := range splitGitNulRecords(res.Stdout) {
		if found, ok := strings.CutPrefix(rec, "worktree "); ok {
			path = found
			if main == "" {
				main = path
			}
		} else if rec == "branch refs/heads/"+branch && path != main {
			return main, path, nil
		}
	}

	if main == "" {
		return "", "", newRefusal("MainWorktreeMissing", "git worktree list names no worktree.")
	}

	return main, "", nil
}

// endregion

// endregion

// region HELPER FUNCTIONS

// isWithin reports whether dir is root or a folder under it, with the links in both followed.
//
// Parameters:
//   - dir: the folder.
//   - root: the folder it may be under, as git prints it.
//
// Returns:
//   - bool: true when it is.
func isWithin(dir, root string) bool {

	paths := []string{filepath.FromSlash(root), dir}
	for i, path := range paths {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			paths[i] = real
		}
	}

	rel, err := filepath.Rel(paths[0], paths[1])

	return err == nil && filepath.IsLocal(rel)
}

// endregion
