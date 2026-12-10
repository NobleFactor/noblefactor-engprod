---
title: "Implement and qualify preservation in primary and secondary protected repositories"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/664
repository: NobleFactor/noblefactor-engprod
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Schedule plan
    path: docs/plans/feature/659-protected-workstation-work-and-publication.md
  - kind: Feature
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/518
---

# Implement and qualify preservation in primary and secondary protected repositories

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

The same recoverability criteria pass for both protected repositories. Scratch is explicitly disposable. Loss of the local writer blocks protected writes.

## Issue 664

[Task #664](https://github.com/NobleFactor/noblefactor-engprod/issues/664) · [Schedule B, Step 2](https://github.com/NobleFactor/noblefactor-engprod/issues/659) · [noblefactor-engprod#518](https://github.com/NobleFactor/noblefactor-engprod/issues/518).

<a id="current-state"></a>

## 3. Current state

Secondary origin clones must have the same protection as the primary while retaining their distinct object sources.

The primary and secondary storage contracts are in `docs/architecture/workstation/1-control-plane.md` §6.3 and `docs/architecture/workstation/2-sandbox.md`.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-003, WCP-008, WCP-009 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Apply host-owned metadata and the Git shim to both repository types. Keep the primary source/lender read-only. Enforce HOST_MANAGED_WORKTREE at protected workspace creation and reserve SCRATCH for disposable work.

Qualify stage, amend, stash apply/pop/drop/clear, commit storage using typed fixture grants and receipts, and permanent draft versions across outages and restarts.

Use fixture grants and receipts for B2 storage-path tests. B4 builds real grant and receipt issuance. Model host-only metadata in both layouts, including rejection of a shared read/write host repository. Route the last-copy purge operation through live out-of-guest OPERATOR_HUMAN authorization.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Origin-cloning both repos avoids object-lender coordination at the cost of duplicating objects. Retain the primary read-only lender and compare both recovery paths.

**Proposed effort: High.** Two storage layouts and in-flight edits increase the fixture matrix.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | The same recoverability criteria pass for both protected repositories. Scratch is explicitly disposable. Loss of the local writer blocks protected writes. | Compare recorded identities and state before and after the operation. | A2g's installed SBX, two disposable repository layouts, the B1 host writer, and typed test authorization/verification responses. |
| Failure and recovery | For each repository rebuild staged contents, amended commits, removed stash entries and each draft version. Inject retention failure and record refusal before acknowledgment. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A2g's installed SBX, two disposable repository layouts, the B1 host writer, and typed test authorization/verification responses. |
| Q3 protected mode and clients | Protected work requested in SCRATCH returns UnenforceableGitBoundaryDetail. In both layouts an unmodified alternate Git client fails cleanly while the supported shim operates. | Compare the refusal and retained objects for the primary and secondary repositories. Exercise stage, amend, bound stash drop and three draft versions. | A2g's installed SBX, two disposable repository layouts, the B1 host writer, and typed test authorization/verification responses. |
| Q3 draft write failure and purge | Failure before rename-over or delete preserves the previously visible bytes. Guest purge is denied. Only an out-of-guest OPERATOR_HUMAN disposition can authorize last-copy PurgeProtectedFileVersions. | Capture before/after hashes and the caller tier on isolated sample drafts. Retain the disposition and restore results. | A2g's installed SBX, two disposable repository layouts, the B1 host writer, and typed test authorization/verification responses. |
| Q13 isolation | No read/write host repository is shared with a sandbox. Host clone/lender Git metadata and recovery refs keep their hashes through the supported guest-root isolation tests. | Verify the effective mounts and permissions and compare the host manifest before and after checks under guest sudo. | A2g's installed SBX, two disposable repository layouts, the B1 host writer, and typed test authorization/verification responses. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for B2 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A2g's installed SBX, two disposable repository layouts, the B1 host writer, and typed test authorization/verification responses.

1. [ ] Apply host-owned metadata and the Git shim to both repository types. Keep the primary source/lender read-only. Enforce HOST_MANAGED_WORKTREE at protected workspace creation and reserve SCRATCH for disposable work.
2. [ ] Qualify stage, amend, stash apply/pop/drop/clear, commit storage using typed fixture grants and receipts, and permanent draft versions across outages and restarts.
3. [ ] For each repository rebuild staged contents, amended commits, removed stash entries and each draft version. Inject retention failure and record refusal before acknowledgment.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

WorkspaceService, host Git writer, protected mounts, secondary clone and preservation inventory fixtures.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](659-protected-workstation-work-and-publication.md#issue-659).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [B1](https://github.com/NobleFactor/noblefactor-engprod/issues/662), [A2g](https://github.com/NobleFactor/noblefactor-engprod/issues/661).

B2 uses stub grants and receipts for commit/amend storage tests. B4 builds real server-side grants and receipts. B5 consumes them on the publisher path.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
