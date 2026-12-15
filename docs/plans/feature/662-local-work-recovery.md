---
title: "Build host Git and draft recovery for the first protected workspace"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/662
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

# Build host Git and draft recovery for the first protected workspace

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Every acknowledged protected version can be recovered by identity. On capture failure the mutation refuses before acknowledging loss.

## Issue 662

[Task #662](https://github.com/NobleFactor/noblefactor-engprod/issues/662) · [Schedule B, Step 1](https://github.com/NobleFactor/noblefactor-engprod/issues/659) · [noblefactor-engprod#518](https://github.com/NobleFactor/noblefactor-engprod/issues/518).

<a id="current-state"></a>

## 3. Current state

The RFC defines retained work. The first protected workspace requires a local writer that can prove preservation at acknowledgment time.

The RFC §6.3 defines the host writer and recovery record. `docs/architecture/workstation/2-sandbox.md` identifies the guest/host storage split for later integration.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-003, WCP-009 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Create host-owned Git metadata and a pinned, read-only object lender for the primary workspace. Exercise the host API and shim in a disposable host-side fixture. Use controlled commit authorization inputs to verify retention independently of the later live grant and verifier services.

Capture index, commit and stash evidence at acknowledgment. Define the local push receipt and exercise it with a fixture so B5 can supply the live publisher outcome. Intercept protected file create, overwrite, atomic rename-over and delete before acknowledging success.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

A teardown-time backup is cheaper but misses index and stash states that disappear mid-session. Capture each acknowledgment in the host fixture.

**Proposed effort: High.** Atomic editor saves and Git index/stash capture require filesystem-level evidence.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Every acknowledged protected version can be recovered by identity. On capture failure the mutation refuses before acknowledging loss. | Compare recorded identities and state before and after the operation. | A disposable host-side directory, bare Git lender, host writer and removable directory simulating guest storage. |
| Failure and recovery | Start with a staged-only change, dropped stash, amended commit and versions of an atomically saved draft. Simulate guest removal by discarding the disposable guest-side fixture, restart the host writer, then restore all originals from host retention. A3 and B2 exercise live SBX restart. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A disposable host-side directory, bare Git lender, host writer and removable directory simulating guest storage. |
| Independent first Step | The host fixture retains pre-amend commits, staged-only content, dropped stashes and overwritten drafts after its guest-side directory is removed. | Reconstruct from retained host metadata and digests with no installed SBX or remote publisher. | A disposable host-side directory, bare Git lender, host writer and removable directory simulating guest storage. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for B1 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A disposable host-side directory, bare Git lender, host writer and removable directory simulating guest storage.

1. [ ] Create host-owned Git metadata and a pinned, read-only object lender for the primary workspace. Exercise the host API and shim in a disposable host-side fixture. Use controlled commit authorization inputs to verify retention independently of the later live grant and verifier services.
2. [ ] Capture index, commit and stash evidence at acknowledgment. Define the local push receipt and exercise it with a fixture so B5 can supply the live publisher outcome. Intercept protected file create, overwrite, atomic rename-over and delete before acknowledging success.
3. [ ] Start with a staged-only change, dropped stash, amended commit and versions of an atomically saved draft. Simulate guest removal by discarding the disposable guest-side fixture, restart the host writer, then restore all originals from host retention. A3 and B2 exercise live SBX restart.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

git-recovery writer and retained refs, protected mount interception, recovery receipts and disposable Git fixtures.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](659-protected-workstation-work-and-publication.md#issue-659).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: None within the Schedules.

No Task precedes B1. A3 and B2 perform installed SBX restart verification. B5 supplies live remote push outcomes.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
