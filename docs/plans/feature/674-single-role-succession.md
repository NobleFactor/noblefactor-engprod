---
title: "Implement and qualify Owner-approved single-role succession"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/674
repository: NobleFactor/noblefactor-engprod
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Schedule plan
    path: docs/plans/feature/657-workstation-control-plane-development.md
  - kind: Feature
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/517
---

# Implement and qualify Owner-approved single-role succession

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

One authorized successor is admitted. Old grants cannot reattach to it; siblings retain their sessions and continue work.

## Issue 674

[Task #674](https://github.com/NobleFactor/noblefactor-engprod/issues/674) · [Schedule A, Step 11](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

When native restoration is exhausted, only the affected role needs new authority and a successor conversation.

Single-role S8 is specified in `docs/architecture/agentic-developer-workstation.md` and the control-plane RFC §6.5.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, WCP-008, D3, D4 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Record diagnostics, retained evidence and explicit restore attempts. Hold the role recovery-blocked until the human reviews the incident and approves its exact scope.

Fence the old role, revoke grants, create the successor under lock and require fresh view admission. Retain predecessor, successor, original sources and gaps.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Restore the recorded native session first. Succession creates a new identity and requires an evidence-backed, role-limited Owner disposition.

**Proposed effort: High.** Requires prior archive, native and multi-view approval evidence.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | One authorized successor is admitted. Old grants cannot reattach to it; siblings retain their sessions and continue work. | Compare recorded identities and state before and after the operation. | A live five-role SBX, a test role whose original restoration fails, an active sibling and two distinguishable human/guest views. |
| Failure and recovery | Lose one role during another's active turn. Replay a stale attachment and duplicate succession request; verify the other four roles and runtime keep their epochs. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A live five-role SBX, a test role whose original restoration fails, an active sibling and two distinguishable human/guest views. |
| Live successor admission | A human admission token obtained through A2r grants access to the new role epoch. A revoked viewer cannot obtain a successor grant. | Exercise live MintViewAdmissionToken and RecordSuccession. Record original/successor IDs and untouched sibling epochs. | A live five-role SBX, a test role whose original restoration fails, an active sibling and two distinguishable human/guest views. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A8 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A live five-role SBX, a test role whose original restoration fails, an active sibling and two distinguishable human/guest views.

1. [ ] Record diagnostics, retained evidence and explicit restore attempts. Hold the role recovery-blocked until the human reviews the incident and approves its exact scope.
2. [ ] Fence the old role, revoke grants, create the successor under lock and require fresh view admission. Retain predecessor, successor, original sources and gaps.
3. [ ] Lose one role during another's active turn. Replay a stale attachment and duplicate succession request; verify the other four roles and runtime keep their epochs.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

RecordSuccession, recovery record, binding store, access-router admission and the S8 scenario fixture.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A6](https://github.com/NobleFactor/noblefactor-engprod/issues/672), [A3n](https://github.com/NobleFactor/noblefactor-engprod/issues/667), [A5](https://github.com/NobleFactor/noblefactor-engprod/issues/671), [A2r](https://github.com/NobleFactor/noblefactor-engprod/issues/663).

A6 provides the failed restoration record and A3n supplies fencing. Qualify fresh admission through A2r and A5 using the live A8 handler.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
