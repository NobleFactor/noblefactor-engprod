// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reStageEntry = regexp.MustCompile(`^(100644|100755|120000) ([0-9a-f]{40}) 0$`)
	reTreeEntry  = regexp.MustCompile(`^([0-9]+) (blob|tree|commit) ([0-9a-f]{40})$`)
)

// CheckoutFacts describes a verified local Git checkout or linked worktree.
type CheckoutFacts struct {
	Repository     string // canonical owner/repo from origin
	WorktreeRoot   string // canonical physical worktree root path
	WorktreeGitDir string // canonical physical worktree gitdir path
	CommonGitDir   string // canonical physical common .git directory path
	Branch         string // current short branch name (empty when detached)
	HeadOID        string // current 40-char HEAD commit OID
}

// TreeEntry describes a single entry returned by git ls-tree for a literal repository-relative path.
type TreeEntry struct {
	Present bool   // true when the path exists in the commit tree
	Mode    string // octal Git mode (e.g. 100644)
	Type    string // Git object type (blob, tree, commit)
	OID     string // 40-char object OID
}

// IndexCheckResult reports the result of verifying the staged index against a manifest.
type IndexCheckResult struct {
	HasStaged      bool     // true when staged index differs from HEAD
	StagedPaths    []string // literal staged paths differing from HEAD
	PlainFileLinks []string // declared paths the index holds as links and the worktree as plain files (core.symlinks off)
}

// GitClient executes literal, shell-free Git operations anchored to a working directory.
type GitClient struct {
	dir string // working directory for git commands
}

// region EXPORTED METHODS

// region State management

// SetWorkDir updates the working directory used for subsequent git commands.
//
// Parameters:
//   - dir: canonical directory path.
func (g *GitClient) SetWorkDir(dir string) {

	g.dir = dir
}

// WorkDir returns the current working directory used for git commands.
//
// Returns:
//   - string: working directory path.
func (g *GitClient) WorkDir() string {

	return g.dir
}

// endregion

// region Behaviors

// Fallible actions

// CatFileBlob reads exact raw bytes of a Git blob object.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - oid: 40-char blob OID.
//
// Returns:
//   - []byte: exact blob bytes.
//   - error: non-nil if git cat-file fails.
func (g *GitClient) CatFileBlob(ctx context.Context, oid string) ([]byte, error) {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading Git blob %s", oid), false,
		"git", "cat-file", "blob", oid)
	if err != nil {
		return nil, err
	}

	return res.Stdout, nil
}

// CommitTreeEntry reads the literal tree entry for relPath at commitOID without globbing or quoting.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - commitOID: commit or tree-ish to inspect.
//   - relPath: literal repository-relative path.
//
// Returns:
//   - TreeEntry: parsed entry (Present=false when absent).
//   - error: non-nil if git ls-tree fails.
func (g *GitClient) CommitTreeEntry(ctx context.Context, commitOID, relPath string) (TreeEntry, error) {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Inspecting %s in %s", relPath, commitOID), false,
		"git", "--literal-pathspecs", "ls-tree", "-z", "--full-tree", commitOID, "--", relPath)
	if err != nil {
		return TreeEntry{}, err
	}

	for _, rec := range splitGitNulRecords(res.Stdout) {
		tab := strings.IndexByte(rec, '\t')
		if tab <= 0 || rec[tab+1:] != relPath {
			continue
		}

		m := reTreeEntry.FindStringSubmatch(rec[:tab])
		if m != nil {
			return TreeEntry{Present: true, Mode: m[1], Type: m[2], OID: m[3]}, nil
		}
	}

	return TreeEntry{}, nil
}

// ConfirmFinalDeliveryCommit verifies clean worktree, exact manifest bytes/deletions in finalHead, no unexpected paths
// relative to preCommitHead or baselineOID (permitting paths inherited byte-for-byte unchanged from an integrated
// targetTipOID), and valid recorded commit messages after Git hooks ran.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - worktreeRoot: canonical worktree root.
//   - manifest: validated delivery manifest.
//   - finalHead: final candidate HEAD commit OID.
//   - preCommitHead: HEAD commit OID immediately prior to creating the delivery commit (empty when no commit was made).
//   - baselineOID: baseline commit OID (origin/<target> or prior live PR head).
//   - targetTipOID: freshly fetched origin/<target> tip OID (or recorded target tip on clean retry).
//
// Returns:
//   - error: refusal if any tree, diff, worktree, or commit-message invariant fails.
func (g *GitClient) ConfirmFinalDeliveryCommit(
	ctx context.Context,
	worktreeRoot string,
	manifest Manifest,
	finalHead, preCommitHead, baselineOID, targetTipOID string,
) error {

	statusRes, err := runCommand(ctx, g.dir, "Checking clean worktree after commit", false,
		"git", "--literal-pathspecs", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return err
	}

	if len(statusRes.Stdout) > 0 {
		return newRefusal("WorktreeDirtyAfterCommit",
			"Worktree is not clean after commit/gate (hooks or external edits modified tracked or untracked files); refusing with zero pushes.")
	}

	allowed := manifest.AllowedPaths()
	for _, entry := range manifest.Files {
		te, err := g.CommitTreeEntry(ctx, finalHead, entry.Path)
		if err != nil {
			return err
		}

		if entry.Delete {
			if te.Present {
				return newRefusal("FinalDeliveryMismatch",
					fmt.Sprintf("Manifest marks %q for deletion, but it is still present in commit %s; refusing with zero pushes.", entry.Path, finalHead))
			}
			continue
		}

		if !te.Present || te.Type != "blob" {
			return newRefusal("FinalDeliveryMismatch",
				fmt.Sprintf("Manifest path %q is missing from commit %s; refusing with zero pushes.", entry.Path, finalHead))
		}

		blob, err := g.CatFileBlob(ctx, te.OID)
		if err != nil {
			return err
		}

		actualSha := sha256Bytes(blob)
		if actualSha != entry.Sha256 {
			return newRefusal("FinalDeliveryMismatch",
				fmt.Sprintf("Committed bytes for %q (%s) differ from manifest (%s); refusing with zero pushes.",
					entry.Path, actualSha, entry.Sha256))
		}

		diskPath := filepath.Join(worktreeRoot, filepath.FromSlash(entry.Path))
		diskSha, _, err := sha256AsGitStores(diskPath)
		if err != nil || diskSha != entry.Sha256 {
			return newRefusal("FinalDeliveryMismatch",
				fmt.Sprintf("Working file %q no longer matches manifest after commit; refusing with zero pushes.", entry.Path))
		}
	}

	if preCommitHead != "" && preCommitHead != finalHead {
		commitDiffRes, err := runCommand(ctx, g.dir, "Checking newly created delivery commit diff against manifest", false,
			"git", "-c", "diff.renames=false", "--literal-pathspecs", "diff", "--no-renames", "--name-only", "-z", preCommitHead, finalHead)
		if err != nil {
			return err
		}

		for _, changed := range splitGitNulRecords(commitDiffRes.Stdout) {
			if !hasString(allowed, changed) {
				return newRefusal("UnexpectedDeliveryPath",
					fmt.Sprintf("Delivery commit %s changes undeclared path %q relative to pre-commit HEAD %s; refusing with zero pushes.",
						finalHead, changed, preCommitHead))
			}
		}
	}

	diffRes, err := runCommand(ctx, g.dir, "Checking outgoing diff against manifest", false,
		"git", "-c", "diff.renames=false", "--literal-pathspecs", "diff", "--no-renames", "--name-only", "-z", baselineOID, finalHead)
	if err != nil {
		return err
	}

	targetIntegrated := false
	baseTargetMergeBase := ""
	if baselineOID != targetTipOID && reSha1Hex.MatchString(targetTipOID) {
		targetIntegrated, err = g.IsAncestor(ctx, targetTipOID, finalHead)
		if err != nil {
			return err
		}

		if targetIntegrated {
			baseTargetMergeBase, err = g.MergeBase(ctx, baselineOID, targetTipOID)
			if err != nil {
				return err
			}
		}
	}

	for _, changed := range splitGitNulRecords(diffRes.Stdout) {
		if hasString(allowed, changed) {
			continue
		}

		if targetIntegrated && baseTargetMergeBase != "" {
			inherited, inheritErr := g.isUnchangedTargetInheritance(ctx, changed, baselineOID, baseTargetMergeBase, targetTipOID, finalHead)
			if inheritErr != nil {
				return inheritErr
			}

			if inherited {
				continue
			}
		}

		return newRefusal("UnexpectedDeliveryPath",
			fmt.Sprintf("Outgoing commit %s changes undeclared path %q relative to %s; refusing with zero pushes.",
				finalHead, changed, baselineOID))
	}

	return g.ConfirmOutgoingHistory(ctx, manifest, finalHead, baselineOID, targetTipOID)
}

// ConfirmOutgoingHistory verifies that every newly outgoing commit reachable from finalHead but not from baselineOID or
// targetTipOID touches only manifest-authorized paths (allowing clean unchanged upstream inheritance at target
// integration merge commits) and carries valid commit messages free of disallowed trailers.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - manifest: validated delivery manifest.
//   - finalHead: candidate head commit OID to inspect.
//   - baselineOID: prior PR head commit OID or target tip OID.
//   - targetTipOID: integrated origin/<target> commit OID.
//
// Returns:
//   - error: refusal naming any undeclared path, commit message mismatch, or forbidden trailer.
func (g *GitClient) ConfirmOutgoingHistory(
	ctx context.Context,
	manifest Manifest,
	finalHead, baselineOID, targetTipOID string,
) error {

	allowed := manifest.AllowedPaths()
	revArgs := []string{"rev-list", "--parents", finalHead, "--not"}
	if reSha1Hex.MatchString(baselineOID) {
		revArgs = append(revArgs, baselineOID)
	}
	if reSha1Hex.MatchString(targetTipOID) && targetTipOID != baselineOID {
		revArgs = append(revArgs, targetTipOID)
	}
	if len(revArgs) == 4 {
		return newRefusal("InvalidBaseline",
			fmt.Sprintf("Cannot validate outgoing history for %s without a valid baseline or target commit OID.", finalHead))
	}

	revRes, err := runCommand(ctx, g.dir, "Listing newly outgoing commits for path and message validation", false,
		"git", revArgs...)
	if err != nil {
		return err
	}

	for _, line := range strings.Split(strings.TrimSpace(string(revRes.Stdout)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		oid := fields[0]
		if !reSha1Hex.MatchString(oid) {
			continue
		}

		parents := fields[1:]
		if err := g.confirmOutgoingCommitPaths(ctx, allowed, oid, parents, targetTipOID); err != nil {
			return err
		}

		msgRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading recorded commit message for %s", oid), false,
			"git", "log", "--max-count=1", "--format=%B", oid, "--")
		if err != nil {
			return err
		}

		msgText := string(msgRes.Stdout)
		problems := CheckIssueDisposition(msgText, manifest.Repository,
			manifest.Disposition(), fmt.Sprintf("Recorded commit %s message", oid), false)
		if len(problems) > 0 {
			return newRefusal("CommitMessageDispositionMismatch",
				strings.Join(problems, " ")+" Refusing with zero pushes.")
		}

		if hasDisallowedTrailers(ctx, g, msgText) {
			return newRefusal("CommitMessageTrailersForbidden",
				fmt.Sprintf("Recorded commit %s message contains Signed-off-by: or Assisted-by: trailers; branch commits must not carry trailers. Refusing with zero pushes.", oid))
		}
	}

	return nil
}

// ConfirmIndexMatchesManifest verifies without altering the Git index that every manifest file's working copy and
// stage-0 index blob (or deletion absence) match the manifest, with zero unexpected staged, unstaged, or untracked
// files.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - worktreeRoot: canonical worktree root.
//   - manifest: validated delivery manifest.
//   - requireStaged: when true, refuse if the staged diff against HEAD is empty.
//
// Returns:
//   - IndexCheckResult: staged state summary.
//   - error: refusal leaving the index untouched on any mismatch.
func (g *GitClient) ConfirmIndexMatchesManifest(
	ctx context.Context,
	worktreeRoot string,
	manifest Manifest,
	requireStaged bool,
) (IndexCheckResult, error) {

	allowed := manifest.AllowedPaths()
	var plainFileLinks []string

	for _, entry := range manifest.Files {
		diskPath := filepath.Join(worktreeRoot, filepath.FromSlash(entry.Path))

		if entry.Delete {
			if _, err := os.Lstat(diskPath); err == nil {
				return IndexCheckResult{}, newRefusal("ManifestContentMismatch",
					fmt.Sprintf("Manifest marks %q for deletion, but it still exists in the worktree; run 'git rm -- %s' and review before publishing.",
						entry.Path, entry.Path))
			} else if !errors.Is(err, os.ErrNotExist) {
				return IndexCheckResult{}, newRefusal("ManifestContentMismatch",
					fmt.Sprintf("Cannot inspect deleted path %q: %v", entry.Path, err))
			}

			lsRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Confirming deleted path %s is absent from index", entry.Path), false,
				"git", "--literal-pathspecs", "ls-files", "-z", "--stage", "--", entry.Path)
			if err != nil {
				return IndexCheckResult{}, err
			}

			if len(splitGitNulRecords(lsRes.Stdout)) > 0 {
				return IndexCheckResult{}, newRefusal("StagedContentMismatch",
					fmt.Sprintf("Manifest marks %q for deletion, but the deletion is not staged in the Git index; run 'git rm -- %s' and review before publishing (index left unchanged).",
						entry.Path, entry.Path))
			}
			continue
		}

		actualSha, diskIsLink, err := sha256AsGitStores(diskPath)
		if err != nil {
			return IndexCheckResult{}, newRefusal("ManifestContentMismatch",
				fmt.Sprintf("Manifest declares %q, but it cannot be read as a file or link in the worktree: %v", entry.Path, err))
		}

		if actualSha != entry.Sha256 {
			return IndexCheckResult{}, newRefusal("ManifestContentMismatch",
				fmt.Sprintf("Content of %q changed after review (actual SHA-256 %s != manifest %s); update and re-review.",
					entry.Path, actualSha, entry.Sha256))
		}

		lsRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading index entry for %s", entry.Path), false,
			"git", "--literal-pathspecs", "ls-files", "-z", "--stage", "--", entry.Path)
		if err != nil {
			return IndexCheckResult{}, err
		}

		blobOID, blobMode := "", ""
		for _, rec := range splitGitNulRecords(lsRes.Stdout) {
			tab := strings.IndexByte(rec, '\t')
			if tab > 0 && rec[tab+1:] == entry.Path {
				if m := reStageEntry.FindStringSubmatch(rec[:tab]); m != nil {
					blobMode, blobOID = m[1], m[2]
					break
				}
			}
		}

		if blobOID == "" {
			return IndexCheckResult{}, newRefusal("StagedContentMismatch",
				fmt.Sprintf("Declared path %q is not staged as a file or link in the Git index; stage and review the complete candidate (git add -- %s) before publishing (index left unchanged).",
					entry.Path, entry.Path))
		}

		if blobMode == "120000" && !diskIsLink {
			plainFileLinks = append(plainFileLinks, entry.Path)
		}

		blobBytes, err := g.CatFileBlob(ctx, blobOID)
		if err != nil {
			return IndexCheckResult{}, err
		}

		blobSha := sha256Bytes(blobBytes)
		if blobSha != entry.Sha256 {
			return IndexCheckResult{}, newRefusal("StagedContentMismatch",
				fmt.Sprintf("Staged index bytes for %q (%s) differ from manifest-approved working copy (%s); refusing without altering the index so staged-only work is preserved.",
					entry.Path, blobSha, entry.Sha256))
		}
	}

	stagedRes, err := runCommand(ctx, g.dir, "Listing staged paths", false,
		"git", "-c", "diff.renames=false", "--literal-pathspecs", "diff", "--cached", "--no-renames", "--name-only", "-z")
	if err != nil {
		return IndexCheckResult{}, err
	}

	stagedPaths := splitGitNulRecords(stagedRes.Stdout)
	for _, sp := range stagedPaths {
		if !hasString(allowed, sp) {
			return IndexCheckResult{}, newRefusal("UnexpectedStagedPath",
				fmt.Sprintf("Staged path %q is not declared in the manifest; refusing without altering the index.", sp))
		}
	}

	statusRes, err := runCommand(ctx, g.dir, "Checking worktree status against manifest", false,
		"git", "--literal-pathspecs", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return IndexCheckResult{}, err
	}

	rawParts := bytes.Split(statusRes.Stdout, []byte{0})
	for i := 0; i < len(rawParts); i++ {
		rec := string(rawParts[i])
		if rec == "" {
			continue
		}

		xy := rec
		if len(xy) >= 2 {
			xy = rec[:2]
		}
		rel := ""
		if len(rec) > 3 {
			rel = rec[3:]
		}

		if xy == "??" {
			return IndexCheckResult{}, newRefusal("UntrackedFileRemains",
				fmt.Sprintf("Untracked file remains (%q); stage declared files or remove/ignore unexpected untracked files before publishing (index left unchanged).", rel))
		}

		if len(xy) >= 2 && xy[1] != ' ' {
			return IndexCheckResult{}, newRefusal("UnstagedChangeRemains",
				fmt.Sprintf("Unstaged change remains (%q); stage and review the complete candidate or revert the unstaged edit before publishing (index left unchanged).", rel))
		}

		if len(xy) >= 2 && (xy[0] == 'R' || xy[0] == 'C' || xy[1] == 'R' || xy[1] == 'C') {
			i++
		}
	}

	quietRes, err := runCommand(ctx, g.dir, "Confirming staged diff state", true,
		"git", "-c", "diff.renames=false", "diff", "--cached", "--no-renames", "--quiet")
	if err != nil {
		return IndexCheckResult{}, err
	}

	if quietRes.ExitCode != 0 && quietRes.ExitCode != 1 {
		return IndexCheckResult{}, newRefusal("GitDiffFailed",
			fmt.Sprintf("git diff --cached --quiet failed with exit code %d.", quietRes.ExitCode))
	}

	hasStaged := quietRes.ExitCode == 1
	if hasStaged && len(stagedPaths) == 0 {
		return IndexCheckResult{}, newRefusal("UnexpectedStagedPath",
			"Staged diff is non-empty but no staged paths were reported; refusing.")
	}

	if requireStaged && !hasStaged {
		return IndexCheckResult{}, newRefusal("StagedDiffLost",
			"Expected staged manifest changes, but the index diff is empty; refusing.")
	}

	return IndexCheckResult{HasStaged: hasStaged, StagedPaths: stagedPaths, PlainFileLinks: plainFileLinks}, nil
}

// ConfirmLandedCommitTrailers verifies that the commit the merge put on the target ends with the sign-off lines,
// Signed-off-by and Assisted-by, parsed via Git (rejecting fenced pseudo-trailers followed by prose). The Owner adds
// them when completing the merge, whatever the merge type.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - mergeCommit: 40-char OID of the commit the merge put on the target.
//
// Returns:
//   - error: refusal if either required trailer is absent.
func (g *GitClient) ConfirmLandedCommitTrailers(ctx context.Context, mergeCommit string) error {

	msgRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading merged commit %s message", mergeCommit), false,
		"git", "log", "--max-count=1", "--format=%B", mergeCommit, "--")
	if err != nil {
		return err
	}

	bodyTrailers, err := parseGitTrailers(ctx, g, string(msgRes.Stdout))
	if err != nil {
		return err
	}

	fmtRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Reading Git-parsed trailers for %s", mergeCommit), false,
		"git", "log", "--max-count=1", "--format=%(trailers:only,unfold)", mergeCommit, "--")
	if err != nil {
		return err
	}

	fmtLines := strings.Split(normalizeNewlines(string(fmtRes.Stdout)), "\n")
	hasSigned := false
	hasAssisted := false

	for _, t := range bodyTrailers {
		if reSignedOffBy.MatchString(t) {
			hasSigned = true
		}
		if reAssistedBy.MatchString(t) {
			hasAssisted = true
		}
	}

	fmtSigned := false
	fmtAssisted := false
	for _, line := range fmtLines {
		trimmed := strings.TrimSpace(line)
		if reSignedOffBy.MatchString(trimmed) {
			fmtSigned = true
		}
		if reAssistedBy.MatchString(trimmed) {
			fmtAssisted = true
		}
	}

	if !hasSigned || !hasAssisted || !fmtSigned || !fmtAssisted {
		return newRefusal("TrailersMissing",
			fmt.Sprintf("Merged commit %s does not end with both sign-off lines, Signed-off-by and Assisted-by (parsed via Git); they are added when the merge is completed, whatever the merge type.", mergeCommit))
	}

	return nil
}

// ConfirmOriginDestination verifies every configured fetch and effective push URL for origin resolves to expectedRepo.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - expectedRepo: canonical owner/repo slug.
//
// Returns:
//   - error: refusal if any fetch or push URL targets another repository or remote.
func (g *GitClient) ConfirmOriginDestination(ctx context.Context, expectedRepo string) error {

	fetchRes, err := runCommand(ctx, g.dir, "Reading origin fetch URLs", false,
		"git", "remote", "get-url", "--all", "origin")
	if err != nil {
		return err
	}

	pushRes, err := runCommand(ctx, g.dir, "Reading effective origin push URLs", false,
		"git", "remote", "get-url", "--push", "--all", "origin")
	if err != nil {
		return err
	}

	checkURLs := func(raw []byte, kind string) error {
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		count := 0
		for _, line := range lines {
			u := strings.TrimSpace(line)
			if u == "" {
				continue
			}
			count++
			slug, err := parseGitHubRepository(u)
			if err != nil {
				return newRefusal("OriginDestinationMismatch",
					fmt.Sprintf("origin %s URL %q is not a supported GitHub URL for %s.", kind, u, expectedRepo))
			}
			if slug != expectedRepo {
				return newRefusal("OriginDestinationMismatch",
					fmt.Sprintf("origin %s URL %q resolves to %q, expected %q; refusing.", kind, u, slug, expectedRepo))
			}
		}

		if count == 0 {
			return newRefusal("OriginDestinationMismatch", fmt.Sprintf("origin has no %s URL configured.", kind))
		}

		return nil
	}

	if err := checkURLs(fetchRes.Stdout, "fetch"); err != nil {
		return err
	}

	return checkURLs(pushRes.Stdout, "push")
}

// ForbiddenStateDirs enumerates every registered worktree root and the common .git directory so external state and
// manifests can never resolve inside the repository.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - worktreeRoot: current worktree root.
//   - worktreeGitDir: current worktree gitdir.
//   - extra: additional directories to forbid.
//
// Returns:
//   - []string: deduplicated slice of canonical forbidden directories.
//   - error: non-nil if worktree enumeration fails.
func (g *GitClient) ForbiddenStateDirs(ctx context.Context, worktreeRoot, worktreeGitDir string, extra ...string) ([]string, error) {

	dirs := make([]string, 0, 4+len(extra))
	addDir := func(raw string) {
		if strings.TrimSpace(raw) == "" {
			return
		}
		if canon, err := canonicalPath(raw); err == nil {
			for _, existing := range dirs {
				if canonicalPathsEqual(existing, canon) {
					return
				}
			}
			dirs = append(dirs, canon)
		}
	}

	addDir(worktreeRoot)
	addDir(worktreeGitDir)
	for _, e := range extra {
		addDir(e)
	}

	commonRes, err := runCommand(ctx, g.dir, "Reading common Git directory", false,
		"git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	addDir(strings.TrimSpace(string(commonRes.Stdout)))

	wtRes, err := runCommand(ctx, g.dir, "Listing registered Git worktrees", false,
		"git", "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}

	for _, rec := range splitGitNulRecords(wtRes.Stdout) {
		if strings.HasPrefix(rec, "worktree ") {
			addDir(strings.TrimPrefix(rec, "worktree "))
		}
	}

	return dirs, nil
}

// InspectCheckout reads repository, canonical worktree root, gitdir, common gitdir, branch, and HEAD OID.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - allowDetached: when true, detached HEAD is permitted (used during finish recovery).
//
// Returns:
//   - CheckoutFacts: verified checkout facts.
//   - error: refusal if outside a Git repo, detached when disallowed, or origin is unsupported.
func (g *GitClient) InspectCheckout(ctx context.Context, allowDetached bool) (CheckoutFacts, error) {

	topRes, err := runCommand(ctx, g.dir, "Reading worktree root", false,
		"git", "rev-parse", "--show-toplevel")
	if err != nil {
		return CheckoutFacts{}, newRefusal("NotAGitWorktree", "Current directory is not inside a Git worktree.")
	}

	rootCanon, err := canonicalPath(strings.TrimSpace(string(topRes.Stdout)))
	if err != nil {
		return CheckoutFacts{}, err
	}

	gitDirRes, err := runCommand(ctx, rootCanon, "Reading worktree gitdir", false,
		"git", "rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return CheckoutFacts{}, err
	}
	gitDirCanon, err := canonicalPath(strings.TrimSpace(string(gitDirRes.Stdout)))
	if err != nil {
		return CheckoutFacts{}, err
	}

	commonRes, err := runCommand(ctx, rootCanon, "Reading common gitdir", false,
		"git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return CheckoutFacts{}, err
	}
	commonCanon, err := canonicalPath(strings.TrimSpace(string(commonRes.Stdout)))
	if err != nil {
		return CheckoutFacts{}, err
	}

	headRes, err := runCommand(ctx, rootCanon, "Reading HEAD OID", false,
		"git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return CheckoutFacts{}, err
	}
	headOID := strings.TrimSpace(string(headRes.Stdout))
	if !reSha1Hex.MatchString(headOID) {
		return CheckoutFacts{}, newRefusal("LocalHeadInvalid", fmt.Sprintf("HEAD OID %q is invalid.", headOID))
	}

	branchRes, err := runCommand(ctx, rootCanon, "Reading checked-out branch", true,
		"git", "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return CheckoutFacts{}, err
	}

	branch := ""
	if branchRes.ExitCode == 0 {
		branch = strings.TrimSpace(string(branchRes.Stdout))
	} else if !allowDetached {
		return CheckoutFacts{}, newRefusal("DetachedHead", "HEAD is detached; check out the topic branch before publishing.")
	}

	originRes, err := runCommand(ctx, rootCanon, "Reading origin URL", false,
		"git", "remote", "get-url", "origin")
	if err != nil {
		return CheckoutFacts{}, err
	}

	repo, err := parseGitHubRepository(strings.TrimSpace(string(originRes.Stdout)))
	if err != nil {
		return CheckoutFacts{}, err
	}

	return CheckoutFacts{
		Repository:     repo,
		WorktreeRoot:   rootCanon,
		WorktreeGitDir: gitDirCanon,
		CommonGitDir:   commonCanon,
		Branch:         branch,
		HeadOID:        headOID,
	}, nil
}

// IsAncestor reports whether ancestorOID is an ancestor of descendantOID.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - ancestorOID: candidate ancestor commit OID.
//   - descendantOID: candidate descendant commit OID.
//
// Returns:
//   - bool: true when ancestorOID is reachable from descendantOID.
//   - error: non-nil if git merge-base exits with a fatal error (> 1).
func (g *GitClient) IsAncestor(ctx context.Context, ancestorOID, descendantOID string) (bool, error) {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Checking ancestry %s <= %s", ancestorOID, descendantOID), true,
		"git", "merge-base", "--is-ancestor", ancestorOID, descendantOID)
	if err != nil {
		return false, err
	}

	if res.ExitCode == 0 {
		return true, nil
	}

	if res.ExitCode == 1 {
		return false, nil
	}

	return false, newRefusal("GitMergeBaseFailed",
		fmt.Sprintf("git merge-base --is-ancestor failed (exit %d): %s", res.ExitCode, strings.TrimSpace(string(res.Stderr))))
}

// MainWorktreePath returns the canonical path of the primary (first listed) Git worktree.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//
// Returns:
//   - string: canonical path of the main worktree.
//   - error: refusal if worktree listing fails or returns no main worktree.
func (g *GitClient) MainWorktreePath(ctx context.Context) (string, error) {

	res, err := runCommand(ctx, g.dir, "Locating main worktree", false,
		"git", "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", err
	}

	for _, rec := range splitGitNulRecords(res.Stdout) {
		if strings.HasPrefix(rec, "worktree ") {
			return canonicalPath(strings.TrimPrefix(rec, "worktree "))
		}
	}

	return "", newRefusal("MainWorktreeMissing", "Could not locate primary Git worktree.")
}

// RemoteBranchHead queries origin via git ls-remote --heads for the exact 40-char OID of branch, or empty if absent.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - branch: remote branch short name.
//
// Returns:
//   - string: 40-char commit OID, or empty string if refs/heads/<branch> does not exist on origin.
//   - error: non-nil if git ls-remote fails.
func (g *GitClient) RemoteBranchHead(ctx context.Context, branch string) (string, error) {

	ref := "refs/heads/" + branch
	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Querying remote head for origin/%s", branch), false,
		"git", "ls-remote", "--heads", "origin", ref)
	if err != nil {
		return "", err
	}

	for _, line := range strings.Split(strings.TrimSpace(string(res.Stdout)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == ref && reSha1Hex.MatchString(fields[0]) {
			return fields[0], nil
		}
	}

	return "", nil
}

// VerifyCheckout enforces exact repository, worktree root, branch, optional clean worktree, and optional HEAD OID.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - expectedRepo: expected owner/repo.
//   - expectedWorktree: expected canonical worktree root.
//   - expectedBranch: expected topic branch name.
//   - requireClean: when true, refuse any tracked or untracked changes.
//   - expectedHeadOID: when non-empty, require HEAD == expectedHeadOID.
//
// Returns:
//   - CheckoutFacts: verified checkout facts.
//   - error: refusal on any mismatch.
func (g *GitClient) VerifyCheckout(
	ctx context.Context,
	expectedRepo, expectedWorktree, expectedBranch string,
	requireClean bool,
	expectedHeadOID string,
) (CheckoutFacts, error) {

	facts, err := g.InspectCheckout(ctx, false)
	if err != nil {
		return CheckoutFacts{}, err
	}

	if facts.Repository != expectedRepo {
		return CheckoutFacts{}, newRefusal("RepositoryMismatch",
			fmt.Sprintf("Origin repository is %q, expected %q.", facts.Repository, expectedRepo))
	}

	if !canonicalPathsEqual(facts.WorktreeRoot, expectedWorktree) {
		return CheckoutFacts{}, newRefusal("WorktreeRootMismatch",
			fmt.Sprintf("Current worktree %q does not match expected %q.", facts.WorktreeRoot, expectedWorktree))
	}

	if facts.Branch != expectedBranch {
		return CheckoutFacts{}, newRefusal("BranchMismatch",
			fmt.Sprintf("Current branch is %q, expected %q.", facts.Branch, expectedBranch))
	}

	if expectedHeadOID != "" && facts.HeadOID != expectedHeadOID {
		return CheckoutFacts{}, newRefusal("LocalHeadMismatch",
			fmt.Sprintf("Local HEAD is %s, expected %s.", facts.HeadOID, expectedHeadOID))
	}

	if requireClean {
		statusRes, err := runCommand(ctx, facts.WorktreeRoot, "Checking clean worktree", false,
			"git", "--literal-pathspecs", "status", "--porcelain=v1", "-z", "--untracked-files=all")
		if err != nil {
			return CheckoutFacts{}, err
		}

		if len(statusRes.Stdout) > 0 {
			return CheckoutFacts{}, newRefusal("WorktreeNotClean",
				fmt.Sprintf("Worktree %q has uncommitted or untracked changes; reconcile before proceeding.", facts.WorktreeRoot))
		}
	}

	return facts, nil
}

// MergeBase returns the Git merge-base commit OID between revA and revB.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - revA: first commit OID or ref.
//   - revB: second commit OID or ref.
//
// Returns:
//   - string: 40-char merge-base commit OID.
//   - error: non-nil if git merge-base fails or returns an invalid OID.
func (g *GitClient) MergeBase(ctx context.Context, revA, revB string) (string, error) {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Computing merge-base of %s and %s", revA, revB), false,
		"git", "merge-base", revA, revB)
	if err != nil {
		return "", err
	}

	oid := strings.TrimSpace(string(res.Stdout))
	if !reSha1Hex.MatchString(oid) {
		return "", newRefusal("GitMergeBaseFailed", fmt.Sprintf("git merge-base returned invalid OID %q.", oid))
	}

	return oid, nil
}

// SignOffIdentity reads user.name and user.email from Git configuration and returns "Name <email>".
//
// Parameters:
//   - ctx: context carrying optional deadline.
//
// Returns:
//   - string: formatted sign-off identity.
//   - error: refusal if user.name or user.email is unset, blank, or multi-line.
func (g *GitClient) SignOffIdentity(ctx context.Context) (string, error) {

	nameRes, err := runCommand(ctx, g.dir, "Reading git config user.name", true, "git", "config", "--get", "user.name")
	if err != nil {
		return "", err
	}

	emailRes, err := runCommand(ctx, g.dir, "Reading git config user.email", true, "git", "config", "--get", "user.email")
	if err != nil {
		return "", err
	}

	name := strings.TrimSpace(string(nameRes.Stdout))
	email := strings.TrimSpace(string(emailRes.Stdout))

	if nameRes.ExitCode != 0 || emailRes.ExitCode != 0 || name == "" || email == "" ||
		strings.ContainsAny(name, "\r\n") || strings.ContainsAny(email, "\r\n") {
		return "", newRefusal("GitIdentityMissing",
			"Git user.name and user.email must be configured to render the Signed-off-by: trailer.")
	}

	return fmt.Sprintf("%s <%s>", name, email), nil
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// confirmOutgoingCommitPaths verifies that every path modified by a single newly outgoing commit oid is declared in
// allowed, permitting only clean unchanged upstream inheritance from a target-ancestor parent at 2-parent target
// integration merge commits.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - allowed: manifest-authorized repository-relative paths.
//   - oid: newly outgoing commit OID.
//   - parents: parent OIDs of oid in parent order.
//   - targetTipOID: integrated origin/<target> commit OID.
//
// Returns:
//   - error: UnexpectedDeliveryPath refusal naming any unauthorized path and commit OID.
func (g *GitClient) confirmOutgoingCommitPaths(
	ctx context.Context,
	allowed []string,
	oid string,
	parents []string,
	targetTipOID string,
) error {

	if len(parents) == 0 {
		diffRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Checking root commit %s paths against manifest", oid), false,
			"git", "-c", "diff.renames=false", "--literal-pathspecs", "diff-tree", "--no-commit-id", "--no-renames", "--name-only", "-r", "-z", "--root", oid)
		if err != nil {
			return err
		}

		for _, changed := range splitGitNulRecords(diffRes.Stdout) {
			if !hasString(allowed, changed) {
				return newRefusal("UnexpectedDeliveryPath",
					fmt.Sprintf("Outgoing root commit %s introduces undeclared path %q; refusing with zero pushes.", oid, changed))
			}
		}

		return nil
	}

	if len(parents) == 1 {
		diffRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Checking outgoing commit %s paths against manifest", oid), false,
			"git", "-c", "diff.renames=false", "--literal-pathspecs", "diff", "--no-renames", "--name-only", "-z", parents[0], oid)
		if err != nil {
			return err
		}

		for _, changed := range splitGitNulRecords(diffRes.Stdout) {
			if !hasString(allowed, changed) {
				return newRefusal("UnexpectedDeliveryPath",
					fmt.Sprintf("Outgoing commit %s changes undeclared path %q relative to parent %s; refusing with zero pushes.",
						oid, changed, parents[0]))
			}
		}

		return nil
	}

	topicParent := parents[0]
	targetParent := ""

	if len(parents) == 2 && reSha1Hex.MatchString(targetTipOID) {
		p1IsTarget, err := g.IsAncestor(ctx, parents[0], targetTipOID)
		if err != nil {
			return err
		}

		p2IsTarget, err := g.IsAncestor(ctx, parents[1], targetTipOID)
		if err != nil {
			return err
		}

		if p2IsTarget && !p1IsTarget {
			topicParent = parents[0]
			targetParent = parents[1]
		} else if p1IsTarget && !p2IsTarget {
			topicParent = parents[1]
			targetParent = parents[0]
		}
	}

	diffRes, err := runCommand(ctx, g.dir, fmt.Sprintf("Checking outgoing merge commit %s paths against manifest", oid), false,
		"git", "-c", "diff.renames=false", "--literal-pathspecs", "diff", "--no-renames", "--name-only", "-z", topicParent, oid)
	if err != nil {
		return err
	}

	var bases []string
	basesLoaded := false

	for _, changed := range splitGitNulRecords(diffRes.Stdout) {
		if hasString(allowed, changed) {
			continue
		}

		if targetParent != "" {
			if !basesLoaded {
				bases, err = g.mergeBases(ctx, topicParent, targetParent)
				if err != nil {
					return err
				}
				basesLoaded = true
			}

			inherited, inheritErr := g.isUnchangedMergeTargetInheritance(ctx, changed, topicParent, bases, targetParent, oid)
			if inheritErr != nil {
				return inheritErr
			}

			if inherited {
				continue
			}
		}

		return newRefusal("UnexpectedDeliveryPath",
			fmt.Sprintf("Outgoing merge commit %s changes undeclared path %q relative to parent %s; refusing with zero pushes.",
				oid, changed, topicParent))
	}

	return nil
}

// isUnchangedMergeTargetInheritance reports whether relPath changed between topicParent and mergeOID solely by
// inheriting targetParent's exact tree entry without any topic-side edit or conflict resolution across all merge bases.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - relPath: literal repository-relative POSIX path.
//   - topicParent: topic-side parent commit OID of the merge.
//   - mergeBases: all Git merge-base commit OIDs between topicParent and targetParent.
//   - targetParent: target-ancestor parent commit OID of the merge.
//   - mergeOID: merge commit OID.
//
// Returns:
//   - bool: true when mergeOID matches targetParent and topicParent matches every merge base at relPath.
//   - error: non-nil if tree inspection fails.
func (g *GitClient) isUnchangedMergeTargetInheritance(
	ctx context.Context,
	relPath, topicParent string,
	mergeBases []string,
	targetParent, mergeOID string,
) (bool, error) {

	if len(mergeBases) == 0 {
		return false, nil
	}

	mergeEntry, err := g.CommitTreeEntry(ctx, mergeOID, relPath)
	if err != nil {
		return false, err
	}

	targetEntry, err := g.CommitTreeEntry(ctx, targetParent, relPath)
	if err != nil {
		return false, err
	}

	if mergeEntry != targetEntry {
		return false, nil
	}

	topicEntry, err := g.CommitTreeEntry(ctx, topicParent, relPath)
	if err != nil {
		return false, err
	}

	for _, baseOID := range mergeBases {
		baseEntry, err := g.CommitTreeEntry(ctx, baseOID, relPath)
		if err != nil {
			return false, err
		}

		if topicEntry != baseEntry {
			return false, nil
		}
	}

	return true, nil
}

// mergeBases returns all Git merge-base commit OIDs between revA and revB, or an empty slice if unrelated.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - revA: first commit revision.
//   - revB: second commit revision.
//
// Returns:
//   - []string: valid 40-char merge-base commit OIDs.
//   - error: non-nil if git merge-base fails fatally (> 1).
func (g *GitClient) mergeBases(ctx context.Context, revA, revB string) ([]string, error) {

	res, err := runCommand(ctx, g.dir, fmt.Sprintf("Computing merge-bases %s..%s", revA, revB), true,
		"git", "merge-base", "--all", revA, revB)
	if err != nil {
		return nil, err
	}

	if res.ExitCode == 1 {
		return nil, nil
	}

	if res.ExitCode != 0 {
		return nil, newRefusal("GitMergeBaseFailed",
			fmt.Sprintf("git merge-base --all failed (exit %d): %s", res.ExitCode, strings.TrimSpace(string(res.Stderr))))
	}

	var bases []string
	for _, line := range strings.Split(strings.TrimSpace(string(res.Stdout)), "\n") {
		oid := strings.TrimSpace(line)
		if reSha1Hex.MatchString(oid) {
			bases = append(bases, oid)
		}
	}

	return bases, nil
}

// isUnchangedTargetInheritance reports whether relPath changed between baselineOID and finalHead solely by inheriting
// the exact tree state of targetTipOID without any topic-side modification or merge conflict resolution.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - relPath: literal repository-relative POSIX path.
//   - baselineOID: prior PR head commit OID.
//   - mergeBaseOID: merge-base of baselineOID and targetTipOID.
//   - targetTipOID: integrated origin/<target> commit OID.
//   - finalHead: candidate final commit OID.
//
// Returns:
//   - bool: true when finalHead matches targetTipOID and baselineOID matched mergeBaseOID at relPath.
//   - error: non-nil if tree inspection fails.
func (g *GitClient) isUnchangedTargetInheritance(
	ctx context.Context,
	relPath, baselineOID, mergeBaseOID, targetTipOID, finalHead string,
) (bool, error) {

	finalEntry, err := g.CommitTreeEntry(ctx, finalHead, relPath)
	if err != nil {
		return false, err
	}

	targetEntry, err := g.CommitTreeEntry(ctx, targetTipOID, relPath)
	if err != nil {
		return false, err
	}

	if finalEntry != targetEntry {
		return false, nil
	}

	baseEntry, err := g.CommitTreeEntry(ctx, baselineOID, relPath)
	if err != nil {
		return false, err
	}

	mergeBaseEntry, err := g.CommitTreeEntry(ctx, mergeBaseOID, relPath)
	if err != nil {
		return false, err
	}

	return baseEntry == mergeBaseEntry, nil
}

// endregion

// endregion
