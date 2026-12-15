---
title: "Implement and qualify whole-VM quiescence, export, and replacement"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/673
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

# Implement and qualify whole-VM quiescence, export, and replacement

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Stale inventory blocks destruction, cancellation restores writeability and invalidates the old approval, and a verified replacement restores the original identities.

## Issue 673

[Task #673](https://github.com/NobleFactor/noblefactor-engprod/issues/673) · [Schedule A, Step 10](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

Replacing a shared runtime affects every role and every acknowledged workspace operation.

The RFC §6.5 defines `QuiesceRuntime`, host-side verification, `ResumeQuiescedRuntime` and replacement. The sandbox contract is in `docs/architecture/workstation/2-sandbox.md`.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, WCP-003, WCP-008, WCP-009 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Quiesce editors and fence native producers before final export. Capture host-observed generations, manifests, protected Git and permanent-draft inventory.

Pause guest execution and verify host artifacts. Classify resumable and blocking approvals; require whole-runtime authorization bound to the final inventory.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Fencing before export and checking host-side generations after pause costs a service interruption. Exporting from still-writable producers leaves a freshness gap.

**Proposed effort: High.** Crosses VM, native-host and storage boundaries under concurrent writes.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Stale inventory blocks destruction, cancellation restores writeability and invalidates the old approval, and a verified replacement restores the original identities. | Compare recorded identities and state before and after the operation. | One replaceable multi-role test VM on the qualification host, A3n manifests, B2 retained stores and the live A2r human route. |
| Failure and recovery | Inject a late native event between export and pause, then cancel a replacement. Resume writes and submit the old replacement request. Also exercise an authorized replacement. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | One replaceable multi-role test VM on the qualification host, A3n manifests, B2 retained stores and the live A2r human route. |
| Live barrier release | Cancellation through the A2r human route releases the write barrier and invalidates the previous inventory revision. | Save after release and retry the stale replace request. Record the refusal and restored write. | One replaceable multi-role test VM on the qualification host, A3n manifests, B2 retained stores and the live A2r human route. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A7 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: One replaceable multi-role test VM on the qualification host, A3n manifests, B2 retained stores and the live A2r human route.

1. [ ] Quiesce editors and fence native producers before final export. Capture host-observed generations, manifests, protected Git and permanent-draft inventory.
2. [ ] Pause guest execution and verify host artifacts. Classify resumable and blocking approvals; require whole-runtime authorization bound to the final inventory.
3. [ ] Inject a late native event between export and pause, then cancel a replacement. Resume writes and submit the old replacement request. Also exercise an authorized replacement.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Runtime lifecycle handlers, native manifests, host write barrier and preservation receipts; joint sandbox RFC §6.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A3n](https://github.com/NobleFactor/noblefactor-engprod/issues/667), [A2r](https://github.com/NobleFactor/noblefactor-engprod/issues/663), [B2](https://github.com/NobleFactor/noblefactor-engprod/issues/664).

Use A2r with the live A7 barrier release. B2 supplies multi-repository retention and A3n supplies each claimed host's preservation evidence.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
