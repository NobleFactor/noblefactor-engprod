// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/NobleFactor/devlore-cli/pkg/iox"
	"github.com/NobleFactor/devlore-cli/pkg/xdg"
)

// DeliveryReceipt records the durable external publication and finish state for a single PR.
type DeliveryReceipt struct {
	SchemaVersion               int                    `json:"schema_version"`
	Repository                  string                 `json:"repository"`
	PrNumber                    int                    `json:"pr_number"`
	PrURL                       string                 `json:"pr_url"`
	WorktreeRoot                string                 `json:"worktree_root"`
	Branch                      string                 `json:"branch"`
	Target                      string                 `json:"target"`
	BaselineHeadSha             string                 `json:"baseline_head_sha"`
	TargetTipSha                string                 `json:"target_tip_sha,omitempty"`
	PublishedHeadSha            string                 `json:"published_head_sha"`
	RemoteHeadSha               string                 `json:"remote_head_sha"`
	ManifestSha256              string                 `json:"manifest_sha256"`
	PolicySha256                string                 `json:"policy_sha256"`
	PolicySource                string                 `json:"policy_source"`
	Issue                       int                    `json:"issue"`
	ForeignIssue                *IssueRef              `json:"foreign_issue,omitempty"`
	IssuesAdvanced              []int                  `json:"issues_advanced"`
	IssuesClosed                []int                  `json:"issues_closed"`
	ForeignIssuesAdvanced       []IssueRef             `json:"foreign_issues_advanced,omitempty"`
	ForeignIssuesClosed         []IssueRef             `json:"foreign_issues_closed,omitempty"`
	ScheduleProject             string                 `json:"schedule_project"`
	PublishedAt                 string                 `json:"published_at"`
	CiVerified                  bool                   `json:"ci_verified"`
	CiVerifiedHeadSha           string                 `json:"ci_verified_head_sha"`
	CiVerifiedPolicySha256      string                 `json:"ci_verified_policy_sha256"`
	CiWorkflow                  string                 `json:"ci_workflow"`
	CiRunID                     int64                  `json:"ci_run_id"`
	CiRunAttempt                int                    `json:"ci_run_attempt"`
	CiRuns                      []CertifiedWorkflowRun `json:"ci_runs,omitempty"`
	CiVerifiedAt                string                 `json:"ci_verified_at"`
	CiRefreshStatus             string                 `json:"ci_refresh_status"`
	CiRefreshError              string                 `json:"ci_refresh_error"`
	CiRefreshAt                 string                 `json:"ci_refresh_at"`
	GitHubRecorded              bool                   `json:"github_recorded"`
	TrailersVerified            bool                   `json:"trailers_verified"`
	RemoteBranchDeleteAttempted bool                   `json:"remote_branch_delete_attempted,omitempty"`
	RemoteBranchDeleted         bool                   `json:"remote_branch_deleted,omitempty"`
	MergeCommitOID              string                 `json:"merge_commit_oid,omitempty"`
	MergedAt                    string                 `json:"merged_at,omitempty"`
	MainWorktree                string                 `json:"main_worktree,omitempty"`
	FinishedAt                  string                 `json:"finished_at"`
}

// RemoteDeleteClaim reports the atomic compare-and-swap outcome when a finish invocation attempts to claim the sole
// first remote branch deletion under the PR receipt lock.
type RemoteDeleteClaim int

const (
	// RemoteDeleteClaimed indicates this caller atomically persisted remote_branch_delete_attempted=true and owns the sole first leased delete push.
	RemoteDeleteClaimed RemoteDeleteClaim = iota
	// RemoteDeleteAlreadyAttempted indicates a prior or concurrent caller already claimed remote_branch_delete_attempted=true without completing remote_branch_deleted.
	RemoteDeleteAlreadyAttempted
	// RemoteDeleteAlreadyCompleted indicates remote_branch_deleted=true is already durably checkpointed on the receipt.
	RemoteDeleteAlreadyCompleted
)

// PendingJournal records a pushed commit immediately before gh pr create so interrupted runs reconcile safely.
type PendingJournal struct {
	SchemaVersion    int    `json:"schema_version"`
	Repository       string `json:"repository"`
	WorktreeRoot     string `json:"worktree_root"`
	Branch           string `json:"branch"`
	Target           string `json:"target"`
	BaselineHeadSha  string `json:"baseline_head_sha"`
	TargetTipSha     string `json:"target_tip_sha"`
	PublishedHeadSha string `json:"published_head_sha"`
	ManifestSha256   string `json:"manifest_sha256"`
	PolicySha256     string `json:"policy_sha256"`
	KnownPrNumbers   []int  `json:"known_pr_numbers"`
	StartedAt        string `json:"started_at"`
}

// GatePassReceipt records durable external proof that an exact tree passed an exact approved policy gate.
type GatePassReceipt struct {
	SchemaVersion int    `json:"schema_version"`
	Repository    string `json:"repository"`
	WorktreeRoot  string `json:"worktree_root"`
	TreeOID       string `json:"tree_oid"`
	PolicySha256  string `json:"policy_sha256"`
	PassedAt      string `json:"passed_at"`
}

// StateStore manages external publication receipts, pending journals, and gate-pass receipts outside all worktrees.
type StateStore struct {
	root          string   // canonical external state root directory
	forbiddenDirs []string // forbidden repository/worktree directories
}

// region EXPORTED FUNCTIONS

// NewStateStore resolves and verifies the external state directory outside every forbidden directory, delegating the
// default base to devlore-cli/pkg/xdg.StatePath so every platform shares ~/.local/state/noblefactor-engprod/git-deliver-pr.
//
// Parameters:
//   - overridePath: resolved GIT_DELIVER_PR_STATE_DIR override, or empty for xdg.StatePath default.
//   - forbiddenDirs: repository and worktree directories that must not contain state files.
//
// Returns:
//   - *StateStore: verified state store.
//   - error: refusal if the state directory resolves inside a forbidden directory.
func NewStateStore(overridePath string, forbiddenDirs []string) (*StateStore, error) {

	candidate := strings.TrimSpace(overridePath)
	if candidate == "" {
		candidate = xdg.StatePath("noblefactor-engprod", "git-deliver-pr")
	}

	canon, err := confirmExternalPath(candidate, forbiddenDirs, "State directory", false)
	if err != nil {
		return nil, err
	}

	return &StateStore{root: canon, forbiddenDirs: forbiddenDirs}, nil
}

// endregion

// region EXPORTED METHODS

// region State management

// Root returns the canonical external state root directory.
//
// Returns:
//   - string: state directory path.
func (s *StateStore) Root() string {

	return s.root
}

// endregion

// region Behaviors

// Fallible actions

// FindMatchingReceipt searches external receipts for an unfinished record bound to the exact repo, worktree, branch,
// target, and manifest digest.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - worktreeRoot: canonical topic worktree root.
//   - branch: topic branch name.
//   - target: target branch name.
//   - manifestSha: manifest SHA-256 hex digest.
//
// Returns:
//   - *DeliveryReceipt: matching receipt, or nil when none exists.
//   - error: refusal if multiple ambiguous receipts match or a candidate violates external-path checks.
func (s *StateStore) FindMatchingReceipt(repo, worktreeRoot, branch, target, manifestSha string) (*DeliveryReceipt, error) {

	dir := filepath.Join(s.root, repoSlugDir(repo))
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, newRefusal("StateReadFailed", fmt.Sprintf("Cannot read state directory %q: %v", dir, err))
	}

	var matched *DeliveryReceipt
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "pr-") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		p := filepath.Join(dir, entry.Name())
		if _, err := confirmExternalPath(p, s.forbiddenDirs, "Publication receipt", true); err != nil {
			return nil, err
		}

		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}

		var rec DeliveryReceipt
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}

		if rec.SchemaVersion == 1 &&
			rec.Repository == repo &&
			rec.Branch == branch &&
			rec.Target == target &&
			rec.ManifestSha256 == manifestSha &&
			rec.FinishedAt == "" &&
			canonicalPathsEqual(rec.WorktreeRoot, worktreeRoot) {
			if matched != nil {
				return nil, newRefusal("AmbiguousPublicationRecord",
					fmt.Sprintf("Multiple unfinished receipts match %s (%s -> %s); pass --pr <number>.", repo, branch, target))
			}
			copyRec := rec
			matched = &copyRec
		}
	}

	return matched, nil
}

// ReadExistingReceipt loads a PR receipt when present and enforces binding to repo, worktree, branch, target, and
// unfinished state.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - worktreeRoot: canonical topic worktree root.
//   - branch: topic branch name.
//   - target: target branch name.
//   - prNumber: pull request number.
//
// Returns:
//   - *DeliveryReceipt: loaded receipt, or nil when absent.
//   - error: refusal if corrupt, bound to another checkout/branch/target, or already finished.
func (s *StateStore) ReadExistingReceipt(repo, worktreeRoot, branch, target string, prNumber int) (*DeliveryReceipt, error) {

	p := s.ReceiptPath(repo, prNumber)
	if _, err := confirmExternalPath(p, s.forbiddenDirs, fmt.Sprintf("Publication receipt for #%d", prNumber), true); err != nil {
		return nil, err
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, newRefusal("PublicationRecordUnreadable", fmt.Sprintf("Cannot read receipt %q: %v", p, err))
	}

	var rec DeliveryReceipt
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, newRefusal("PublicationRecordCorrupt",
			fmt.Sprintf("Existing publication receipt %q is corrupt: %v", p, err))
	}

	if !receiptMatchesBinding(rec, repo, prNumber, worktreeRoot, branch, target) {
		return nil, newRefusal("PublicationBindingConflict",
			fmt.Sprintf("Existing publication receipt %q binds #%d to %s (%s -> %s) at %q, not %q; refusing.",
				p, prNumber, rec.Repository, rec.Branch, rec.Target, rec.WorktreeRoot, worktreeRoot))
	}

	if rec.FinishedAt != "" {
		return nil, newRefusal("PullRequestAlreadyFinished",
			fmt.Sprintf("PR #%d is already recorded as finished at %s; refusing to publish to it again.", prNumber, rec.FinishedAt))
	}

	return &rec, nil
}

// ReadPendingJournal loads and validates a pending publication journal for repo and branch when present.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - worktreeRoot: canonical topic worktree root.
//   - branch: topic branch name.
//   - target: target branch name.
//   - manifestSha: manifest SHA-256 hex digest.
//
// Returns:
//   - *PendingJournal: loaded journal, or nil when absent.
//   - error: refusal if corrupt or bound to a different worktree/target/manifest.
func (s *StateStore) ReadPendingJournal(repo, worktreeRoot, branch, target, manifestSha string) (*PendingJournal, error) {

	p := s.PendingPath(repo, branch)
	if _, err := confirmExternalPath(p, s.forbiddenDirs, "Pending publication journal", true); err != nil {
		return nil, err
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, newRefusal("PendingJournalUnreadable", fmt.Sprintf("Cannot read pending journal %q: %v", p, err))
	}

	var j PendingJournal
	if err := json.Unmarshal(raw, &j); err != nil {
		return nil, newRefusal("PendingJournalCorrupt", fmt.Sprintf("Pending publication journal %q is corrupt: %v", p, err))
	}

	if j.SchemaVersion != 1 ||
		j.Repository != repo ||
		j.Branch != branch ||
		j.Target != target ||
		!reSha1Hex.MatchString(j.PublishedHeadSha) ||
		!canonicalPathsEqual(j.WorktreeRoot, worktreeRoot) {
		return nil, newRefusal("PendingJournalMismatch",
			fmt.Sprintf("Pending publication journal %q does not match %s (%s -> %s) at %q; reconcile manually.",
				p, repo, branch, target, worktreeRoot))
	}

	if j.ManifestSha256 != manifestSha {
		return nil, newRefusal("PendingJournalManifestMismatch",
			fmt.Sprintf("Pending publication journal %q recorded manifest %s, not %s; reconcile before retrying.",
				p, j.ManifestSha256, manifestSha))
	}

	return &j, nil
}

// ReadReceiptForFinish loads a PR receipt for finish without requiring unfinished state.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//
// Returns:
//   - DeliveryReceipt: loaded receipt.
//   - error: refusal if missing, corrupt, or invalid.
func (s *StateStore) ReadReceiptForFinish(repo string, prNumber int) (DeliveryReceipt, error) {

	p := s.ReceiptPath(repo, prNumber)
	if _, err := confirmExternalPath(p, s.forbiddenDirs, fmt.Sprintf("Publication receipt for #%d", prNumber), true); err != nil {
		return DeliveryReceipt{}, err
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DeliveryReceipt{}, newRefusal("PublicationRecordMissing",
				fmt.Sprintf("No publication record found for #%d at %q; refusing with zero GitHub writes and zero cleanup.", prNumber, p))
		}
		return DeliveryReceipt{}, newRefusal("PublicationRecordUnreadable", fmt.Sprintf("Cannot read receipt %q: %v", p, err))
	}

	var rec DeliveryReceipt
	if err := json.Unmarshal(raw, &rec); err != nil {
		return DeliveryReceipt{}, newRefusal("PublicationRecordCorrupt",
			fmt.Sprintf("Publication record %q is corrupt; refusing with zero GitHub writes and zero cleanup.", p))
	}

	if rec.SchemaVersion != 1 ||
		rec.Repository != repo ||
		rec.PrNumber != prNumber ||
		strings.TrimSpace(rec.WorktreeRoot) == "" ||
		strings.TrimSpace(rec.Branch) == "" ||
		strings.TrimSpace(rec.Target) == "" ||
		!reSha1Hex.MatchString(rec.PublishedHeadSha) {
		return DeliveryReceipt{}, newRefusal("PublicationRecordMismatch",
			fmt.Sprintf("Publication record %q does not match PR #%d in %s; refusing with zero GitHub writes and zero cleanup.", p, prNumber, repo))
	}

	return rec, nil
}

// RemovePendingJournal deletes the pending journal for repo and branch if it exists.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - branch: topic branch name.
//
// Returns:
//   - error: non-nil on unexpected removal failure.
func (s *StateStore) RemovePendingJournal(repo, branch string) error {

	p := s.PendingPath(repo, branch)
	err := os.Remove(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

// TestGatePassReceipt reports whether durable external evidence proves treeOID already passed policy in worktreeRoot.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - worktreeRoot: canonical worktree root.
//   - treeOID: 40-char Git tree OID.
//   - policy: active approved delivery policy.
//
// Returns:
//   - bool: true when a valid matching gate-pass receipt exists.
//   - error: refusal if the receipt path resolves inside a forbidden directory.
func (s *StateStore) TestGatePassReceipt(repo, worktreeRoot, treeOID string, policy Policy) (bool, error) {

	p := s.GatePassPath(repo, treeOID, policy.PolicySha256)
	if _, err := confirmExternalPath(p, s.forbiddenDirs, "Gate-pass receipt", true); err != nil {
		return false, err
	}

	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, nil
	}

	var rec GatePassReceipt
	if err := json.Unmarshal(raw, &rec); err != nil {
		return false, nil
	}

	return rec.SchemaVersion == 1 &&
		rec.Repository == repo &&
		rec.TreeOID == treeOID &&
		rec.PolicySha256 == policy.PolicySha256 &&
		canonicalPathsEqual(rec.WorktreeRoot, worktreeRoot), nil
}

// WriteGatePassReceipt atomically persists a durable gate-pass receipt for treeOID under policy.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - worktreeRoot: canonical worktree root.
//   - treeOID: 40-char Git tree OID.
//   - policy: active approved delivery policy.
//
// Returns:
//   - error: non-nil if writing fails or violates external-path rules.
func (s *StateStore) WriteGatePassReceipt(repo, worktreeRoot, treeOID string, policy Policy) error {

	p := s.GatePassPath(repo, treeOID, policy.PolicySha256)
	rec := GatePassReceipt{
		SchemaVersion: 1,
		Repository:    repo,
		WorktreeRoot:  worktreeRoot,
		TreeOID:       treeOID,
		PolicySha256:  policy.PolicySha256,
		PassedAt:      formatUTCISO(time.Now()),
	}

	return s.writeJSONAtomic(p, rec, "Gate-pass receipt")
}

// WritePendingJournal atomically persists a pending publication journal before gh pr create.
//
// Parameters:
//   - journal: journal record to persist.
//
// Returns:
//   - error: non-nil on write or external-path refusal.
func (s *StateStore) WritePendingJournal(journal PendingJournal) error {

	p := s.PendingPath(journal.Repository, journal.Branch)
	return s.writeJSONAtomic(p, journal, "Pending publication journal")
}

// ClaimRemoteBranchDelete acquires the exclusive PR receipt lock and atomically claims the sole first remote branch
// deletion for rec. If another caller has already recorded remote_branch_delete_attempted or remote_branch_deleted,
// no write occurs and the authoritative merged receipt and status are returned so the caller follows the recovery path.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - rec: caller's current receipt data for the same PR binding.
//
// Returns:
//   - RemoteDeleteClaim: whether this caller won the first delete, saw an existing intent, or saw completed deletion.
//   - DeliveryReceipt: authoritative receipt state merged with monotonic flags from disk.
//   - error: refusal if the receipt is missing, corrupt, bound to another checkout, locked past timeout, or unreadable.
func (s *StateStore) ClaimRemoteBranchDelete(ctx context.Context, rec DeliveryReceipt) (RemoteDeleteClaim, DeliveryReceipt, error) {

	var (
		claim RemoteDeleteClaim
		out   DeliveryReceipt
	)

	err := s.withReceiptLock(ctx, rec.Repository, rec.PrNumber, func(p, desc string) error {
		raw, err := os.ReadFile(p)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return newRefusal("PublicationRecordMissing",
					fmt.Sprintf("Publication receipt %q for #%d is missing while claiming remote branch deletion.", p, rec.PrNumber))
			}
			return newRefusal("PublicationRecordUnreadable", fmt.Sprintf("Cannot read receipt %q inside lock: %v", p, err))
		}

		var existing DeliveryReceipt
		if unmarshalErr := json.Unmarshal(raw, &existing); unmarshalErr != nil {
			return newRefusal("PublicationRecordCorrupt",
				fmt.Sprintf("Existing publication receipt %q for #%d is corrupt; refusing without overwriting.", p, rec.PrNumber))
		}

		if !receiptMatchesBinding(existing, rec.Repository, rec.PrNumber, rec.WorktreeRoot, rec.Branch, rec.Target) {
			return newRefusal("PublicationBindingConflict",
				fmt.Sprintf("Existing publication receipt %q binds #%d to %s (%s -> %s) at %q, not %q; refusing and preserving the winning checkout's binding.",
					p, rec.PrNumber, existing.Repository, existing.Branch, existing.Target, existing.WorktreeRoot, rec.WorktreeRoot))
		}

		merged := rec
		mergeMonotonicReceiptFields(&merged, existing)

		if existing.RemoteBranchDeleted {
			claim = RemoteDeleteAlreadyCompleted
			out = merged
			return nil
		}

		if existing.RemoteBranchDeleteAttempted {
			claim = RemoteDeleteAlreadyAttempted
			out = merged
			return nil
		}

		merged.RemoteBranchDeleteAttempted = true
		if err := s.writeJSONAtomic(p, merged, desc); err != nil {
			return err
		}

		claim = RemoteDeleteClaimed
		out = merged
		return nil
	})
	if err != nil {
		return RemoteDeleteAlreadyAttempted, DeliveryReceipt{}, err
	}

	return claim, out, nil
}

// ReadReceiptLocked reads the latest PR receipt under the exclusive receipt lock and validates its binding.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - rec: caller's expected PR binding.
//
// Returns:
//   - DeliveryReceipt: latest authoritative receipt from disk.
//   - error: refusal if missing, corrupt, mismatched, or lock acquisition fails.
func (s *StateStore) ReadReceiptLocked(ctx context.Context, rec DeliveryReceipt) (DeliveryReceipt, error) {

	var latest DeliveryReceipt

	err := s.withReceiptLock(ctx, rec.Repository, rec.PrNumber, func(p, _ string) error {
		raw, err := os.ReadFile(p)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return newRefusal("PublicationRecordMissing",
					fmt.Sprintf("Publication receipt %q for #%d is missing.", p, rec.PrNumber))
			}
			return newRefusal("PublicationRecordUnreadable", fmt.Sprintf("Cannot read receipt %q inside lock: %v", p, err))
		}

		var existing DeliveryReceipt
		if unmarshalErr := json.Unmarshal(raw, &existing); unmarshalErr != nil {
			return newRefusal("PublicationRecordCorrupt",
				fmt.Sprintf("Existing publication receipt %q for #%d is corrupt.", p, rec.PrNumber))
		}

		if !receiptMatchesBinding(existing, rec.Repository, rec.PrNumber, rec.WorktreeRoot, rec.Branch, rec.Target) {
			return newRefusal("PublicationBindingConflict",
				fmt.Sprintf("Existing publication receipt %q binds #%d to %s (%s -> %s) at %q, not %q.",
					p, rec.PrNumber, existing.Repository, existing.Branch, existing.Target, existing.WorktreeRoot, rec.WorktreeRoot))
		}

		latest = existing
		return nil
	})
	if err != nil {
		return DeliveryReceipt{}, err
	}

	return latest, nil
}

// WriteReceiptAtomic acquires an OS-atomic O_CREATE|O_EXCL lockfile for the PR receipt, verifies that any existing
// receipt belongs to the same checkout/branch/target (and is unfinished when refuseFinished is true), preserves
// monotonic remote-deletion and finish flags against stale concurrent writers, and atomically writes the updated
// receipt before releasing the lock while honoring ctx deadlines.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - rec: receipt data to persist.
//   - refuseFinished: when true, refuse overwriting an already-finished receipt.
//
// Returns:
//   - error: refusal if another checkout owns the receipt, the lock times out, ctx expires, or writing fails.
func (s *StateStore) WriteReceiptAtomic(ctx context.Context, rec DeliveryReceipt, refuseFinished bool) error {

	return s.withReceiptLock(ctx, rec.Repository, rec.PrNumber, func(p, desc string) error {
		if raw, err := os.ReadFile(p); err == nil {
			var existing DeliveryReceipt
			if unmarshalErr := json.Unmarshal(raw, &existing); unmarshalErr != nil {
				return newRefusal("PublicationRecordCorrupt",
					fmt.Sprintf("Existing publication receipt %q for #%d is corrupt; refusing without overwriting.", p, rec.PrNumber))
			}

			if !receiptMatchesBinding(existing, rec.Repository, rec.PrNumber, rec.WorktreeRoot, rec.Branch, rec.Target) {
				return newRefusal("PublicationBindingConflict",
					fmt.Sprintf("Existing publication receipt %q binds #%d to %s (%s -> %s) at %q, not %q; refusing and preserving the winning checkout's binding.",
						p, rec.PrNumber, existing.Repository, existing.Branch, existing.Target, existing.WorktreeRoot, rec.WorktreeRoot))
			}

			if refuseFinished && existing.FinishedAt != "" {
				return newRefusal("PullRequestAlreadyFinished",
					fmt.Sprintf("PR #%d is already recorded as finished at %s; refusing to publish to it again.", rec.PrNumber, existing.FinishedAt))
			}

			mergeMonotonicReceiptFields(&rec, existing)
		} else if !errors.Is(err, os.ErrNotExist) {
			return newRefusal("PublicationRecordUnreadable", fmt.Sprintf("Cannot read receipt %q inside lock: %v", p, err))
		}

		return s.writeJSONAtomic(p, rec, desc)
	})
}

// Actions

// GatePassPath returns the external file path for a gate-pass receipt.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - treeOID: 40-char Git tree OID.
//   - policySha: 64-char policy SHA-256 hex digest.
//
// Returns:
//   - string: gate-pass receipt path.
func (s *StateStore) GatePassPath(repo, treeOID, policySha string) string {

	key := sha256Text(treeOID + ":" + policySha)
	return filepath.Join(s.root, repoSlugDir(repo), fmt.Sprintf("gate-%s.json", key[:24]))
}

// PendingPath returns the external file path for a branch's pending publication journal.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - branch: topic branch name.
//
// Returns:
//   - string: pending journal path.
func (s *StateStore) PendingPath(repo, branch string) string {

	key := sha256Text(branch)
	return filepath.Join(s.root, repoSlugDir(repo), fmt.Sprintf("pending-%s.json", key[:24]))
}

// ReceiptPath returns the external file path for a PR's publication receipt.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//
// Returns:
//   - string: publication receipt path.
func (s *StateStore) ReceiptPath(repo string, prNumber int) string {

	return filepath.Join(s.root, repoSlugDir(repo), fmt.Sprintf("pr-%d.json", prNumber))
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// withReceiptLock acquires the OS-atomic O_CREATE|O_EXCL receipt lockfile while honoring ctx deadlines, invokes fn
// with the verified receipt path and description, and releases the lockfile on return.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - prNumber: pull request number.
//   - fn: critical section executed while holding the exclusive lockfile.
//
// Returns:
//   - error: refusal on deadline expiry, invalid path, lock timeout, or fn failure.
func (s *StateStore) withReceiptLock(
	ctx context.Context,
	repo string,
	prNumber int,
	fn func(p, desc string) error,
) (retErr error) {

	if ctx.Err() != nil {
		return newRefusal("DeadlineExceeded",
			fmt.Sprintf("Hard readiness deadline exceeded before writing publication receipt for #%d.", prNumber))
	}

	p := s.ReceiptPath(repo, prNumber)
	desc := fmt.Sprintf("Publication receipt for #%d", prNumber)

	if _, err := confirmExternalPath(p, s.forbiddenDirs, desc, true); err != nil {
		return err
	}

	parent := filepath.Dir(p)
	if _, err := confirmExternalPath(parent, s.forbiddenDirs, desc+" parent directory", false); err != nil {
		return err
	}

	if err := os.MkdirAll(parent, 0o750); err != nil {
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot create state directory %q: %v", parent, err))
	}

	lockPath := p + ".lock"
	if _, err := confirmExternalPath(lockPath, s.forbiddenDirs, desc+" lockfile", true); err != nil {
		return err
	}

	deadline := time.Now().Add(10 * time.Second)
	var lockFile *os.File
	for {
		if ctx.Err() != nil {
			return newRefusal("DeadlineExceeded",
				fmt.Sprintf("Hard readiness deadline exceeded while acquiring receipt lock %q for #%d.", lockPath, prNumber))
		}

		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			lockFile = f
			break
		}

		if !errors.Is(err, os.ErrExist) {
			return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot acquire receipt lock %q: %v", lockPath, err))
		}

		if time.Now().After(deadline) {
			return newRefusal("PublicationReceiptBusy",
				fmt.Sprintf("Could not acquire exclusive receipt lock %q for #%d within 10 seconds.", lockPath, prNumber))
		}

		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return newRefusal("DeadlineExceeded",
				fmt.Sprintf("Hard readiness deadline exceeded while waiting for receipt lock %q for #%d.", lockPath, prNumber))
		case <-timer.C:
		}
	}

	defer func() {
		iox.Close(&retErr, lockFile)
		_ = os.Remove(lockPath)
	}()

	return fn(p, desc)
}

// mergeMonotonicReceiptFields preserves irreversible remote-deletion and finish flags from existing onto rec so stale
// concurrent writers can never regress deletion intent, completed deletion, GitHub bookkeeping, or finished_at.
//
// Parameters:
//   - rec: candidate receipt being updated in memory or written to disk.
//   - existing: authoritative on-disk receipt read under the receipt lock.
func mergeMonotonicReceiptFields(rec *DeliveryReceipt, existing DeliveryReceipt) {

	if existing.RemoteBranchDeleteAttempted {
		rec.RemoteBranchDeleteAttempted = true
	}

	if existing.RemoteBranchDeleted {
		rec.RemoteBranchDeleted = true
	}

	if existing.PublishedHeadSha == rec.PublishedHeadSha {
		if existing.GitHubRecorded {
			rec.GitHubRecorded = true
		}
		if existing.TrailersVerified {
			rec.TrailersVerified = true
		}
		if existing.MergeCommitOID != "" && rec.MergeCommitOID == "" {
			rec.MergeCommitOID = existing.MergeCommitOID
		}
		if existing.MergedAt != "" && rec.MergedAt == "" {
			rec.MergedAt = existing.MergedAt
		}
		if existing.MainWorktree != "" && rec.MainWorktree == "" {
			rec.MainWorktree = existing.MainWorktree
		}
		if existing.FinishedAt != "" && rec.FinishedAt == "" {
			rec.FinishedAt = existing.FinishedAt
		}
	}
}

// writeJSONAtomic serializes value as indented UTF-8 JSON and replaces targetPath via temp file + rename.
//
// Parameters:
//   - targetPath: destination path.
//   - value: Go struct to marshal.
//   - desc: description for error diagnostics.
//
// Returns:
//   - error: non-nil on refusal or I/O failure.
func (s *StateStore) writeJSONAtomic(targetPath string, value any, desc string) error {

	if _, err := confirmExternalPath(targetPath, s.forbiddenDirs, desc, true); err != nil {
		return err
	}

	parent := filepath.Dir(targetPath)
	if _, err := confirmExternalPath(parent, s.forbiddenDirs, desc+" parent directory", false); err != nil {
		return err
	}

	if err := os.MkdirAll(parent, 0o750); err != nil {
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot create %q: %v", parent, err))
	}

	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot marshal %s: %v", desc, err))
	}
	encoded = append(encoded, '\n')

	tmp, err := os.CreateTemp(parent, ".tmp-*")
	if err != nil {
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot create temp file in %q: %v", parent, err))
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot chmod temp file for %s: %v", desc, err))
	}

	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot write %s: %v", desc, err))
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot sync %s: %v", desc, err))
	}

	if err := tmp.Close(); err != nil {
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot close %s: %v", desc, err))
	}

	if err := os.Rename(tmpName, targetPath); err != nil {
		return newRefusal("StateWriteFailed", fmt.Sprintf("Cannot rename %s into place: %v", desc, err))
	}

	return nil
}

// endregion

// endregion

// region HELPER FUNCTIONS

// receiptMatchesBinding verifies whether rec binds the exact PR to the given repository, worktree, branch, and target.
//
// Parameters:
//   - rec: existing delivery receipt.
//   - repo: expected owner/repo slug.
//   - prNumber: expected PR number.
//   - worktreeRoot: expected canonical worktree path.
//   - branch: expected branch name.
//   - target: expected target branch name.
//
// Returns:
//   - bool: true when every binding field matches.
func receiptMatchesBinding(rec DeliveryReceipt, repo string, prNumber int, worktreeRoot, branch, target string) bool {

	return rec.SchemaVersion == 1 &&
		rec.Repository == repo &&
		rec.PrNumber == prNumber &&
		rec.Branch == branch &&
		rec.Target == target &&
		strings.TrimSpace(rec.WorktreeRoot) != "" &&
		canonicalPathsEqual(rec.WorktreeRoot, worktreeRoot)
}

// repoSlugDir converts "owner/repo" into a safe directory segment.
//
// Parameters:
//   - repo: owner/repo slug.
//
// Returns:
//   - string: filesystem-safe slug.
func repoSlugDir(repo string) string {

	return strings.ReplaceAll(repo, "/", "__")
}

// endregion
