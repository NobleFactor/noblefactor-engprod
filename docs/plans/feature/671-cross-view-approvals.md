---
title: "Implement and qualify human approvals, replay, and scoped control"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/671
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

# Implement and qualify human approvals, replay, and scoped control

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Exactly one answer resolves the original action. Unknown replies are reconciled. A stale stop cannot interrupt a later turn.

## Issue 671

[Task #671](https://github.com/NobleFactor/noblefactor-engprod/issues/671) · [Schedule A, Step 8](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

Concurrent views can see the same pending action and return conflicting or delayed answers.

The RFC §§5.2–5.4 and 6.2 specify the approval slot, collection watch, full-scope relist and scoped lifecycle mutations.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-001, WCP-002, WCP-008 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Implement one durable approval slot per native action with canonical payload, scope and expected state. Expose replay and human-only resolution through the router.

Implement target-specific stop and resume. Fence stale requests by role, native session and turn as applicable. Keep a terminal detach local to its view.

Implement Q7 compaction recovery by listing canonical approval scope and resuming the collection watch. Make idle_timeout a durable lifecycle transition. Apply the accepted StopScopedTarget preconditions through gRPC and REST. Apply I7 configuration conflict handling and record delegated child identity separately from its parent.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

A durable decision slot permits only one accepted answer. Per-view approval slots could each accept an answer after disconnect.

**Proposed effort: High.** Requires concurrent views and controlled delayed or lost replies.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Exactly one answer resolves the original action. Unknown replies are reconciled. A stale stop cannot interrupt a later turn. | Compare recorded identities and state before and after the operation. | A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock. |
| Failure and recovery | Race two answers, disconnect after submission and replay the old answer against another request. Stop a view, editor and turn while siblings run. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock. |
| Q7 compaction | After RESET, ListApprovals distinguishes two identical short summaries by canonical_action_payload or immutable_scope_artifact_ref bound to expected_scope_hash. WatchApprovals resumes at list_revision. | Compact while clients are disconnected, relist and watch over gRPC and SSE. Resolve one target and compare the other slot. | A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock. |
| Q12 scoped stop | idle_timeout sets desired_state=STOPPED. A delayed stop for turn A leaves turn B running. A stale expected_target_etag returns ABORTED. Retirement lacking owner_approval_ref returns FAILED_PRECONDITION. | Advance the clock and replay a delayed StopScopedTarget over both facades. Record durable state and error details. | A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock. |
| I7 configuration and delegation | Conflicting view configuration or an attempted native session switch preserves the managed role binding. A delegated child carries its parent and evidence identity and cannot replace the top-level role. | Compare effective configuration, binding revisions, parent/child IDs and view identities before and after the conflict. | A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock. |
| Live approvals | One human answer via A2r resolves the live A5 slot across devices. | Race both clients against the live handler and reconcile by operation ID. | A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A5 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A3n native adapters, the A2r human router, two authenticated views and a store with controllable compaction and clock.

1. [ ] Implement one durable approval slot per native action with canonical payload, scope and expected state. Expose replay and human-only resolution through the router.
2. [ ] Implement target-specific stop and resume. Fence stale requests by role, native session and turn as applicable. Keep a terminal detach local to its view.
3. [ ] Race two answers, disconnect after submission and replay the old answer against another request. Stop a view, editor and turn while siblings run.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Approval store, replay endpoints, scoped stop handlers, native driver and human-router integration tests.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A3n](https://github.com/NobleFactor/noblefactor-engprod/issues/667), [A2r](https://github.com/NobleFactor/noblefactor-engprod/issues/663).

A3n supplies role fencing and native inventory. A2r now routes to A5's live human-approval handler. Later A8 consumes scoped approval for succession.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
