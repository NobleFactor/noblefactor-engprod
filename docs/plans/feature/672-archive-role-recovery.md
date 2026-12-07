---
title: "Integrate archive evidence and restore unfinished role work"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/672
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
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/494
---

# Integrate archive evidence and restore unfinished role work

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Restored work cites the same originals, preserves access scope and reports capture gaps. The record distinguishes native-session restoration from reconstruction.

## Issue 672

[Task #672](https://github.com/NobleFactor/noblefactor-engprod/issues/672) · [Schedule A, Step 9](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#494](https://github.com/NobleFactor/noblefactor-engprod/issues/494).

<a id="current-state"></a>

## 3. Current state

Wave 1 capture supplies initial evidence. Full recovery depends on delivered archive interfaces and source-linked checkpoints.

Archive design work is tracked in #623 and #624. `docs/roadmaps/agentic-developer-workstation.md` §6 specifies source-linked evidence and recovery.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, D4 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Map the delivered archive Tasks under #491–#496 to capture, catalog, retrieval, checkpoint, decision trace and restore interfaces. Pin the accepted #623 design and #624 roadmap.

Capture original records and watermarks, create a source-linked checkpoint, and verify access, gap marking and idempotent re-import.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Native restore retains conversation identity when supported. Archive reconstruction can recover evidence and work but must record missing native state explicitly.

**Proposed effort: High.** Delivery dates and restore behavior belong to the archive owners.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Restored work cites the same originals, preserves access scope and reports capture gaps. The record distinguishes native-session restoration from reconstruction. | Compare recorded identities and state before and after the operation. | An A3 session with an unfinished assignment, an authorized archive test catalog, durable originals and a separate restore target. |
| Failure and recovery | Retrieve a rejected approach and its original result. Correct an incomplete checkpoint and restore unfinished role work using retained evidence. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | An A3 session with an unfinished assignment, an authorized archive test catalog, durable originals and a separate restore target. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A6 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: An A3 session with an unfinished assignment, an authorized archive test catalog, durable originals and a separate restore target.

1. [ ] Map the delivered archive Tasks under #491–#496 to capture, catalog, retrieval, checkpoint, decision trace and restore interfaces. Pin the accepted #623 design and #624 roadmap.
2. [ ] Capture original records and watermarks, create a source-linked checkpoint, and verify access, gap marking and idempotent re-import.
3. [ ] Retrieve a rejected approach and its original result. Correct an incomplete checkpoint and restore unfinished role work using retained evidence.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Archive adapters, checkpoint schema and restore fixtures; evidence owners #490–#496, #623 and #624.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A3](https://github.com/NobleFactor/noblefactor-engprod/issues/665). Archive prerequisites and capability owners. Identify the delivered Tasks under each Feature before integration. [#623](https://github.com/NobleFactor/noblefactor-engprod/issues/623), [#624](https://github.com/NobleFactor/noblefactor-engprod/issues/624), [#491](https://github.com/NobleFactor/noblefactor-engprod/issues/491), [#492](https://github.com/NobleFactor/noblefactor-engprod/issues/492), [#493](https://github.com/NobleFactor/noblefactor-engprod/issues/493), [#494](https://github.com/NobleFactor/noblefactor-engprod/issues/494), [#495](https://github.com/NobleFactor/noblefactor-engprod/issues/495), [#496](https://github.com/NobleFactor/noblefactor-engprod/issues/496).

Obtain verified producer Tasks and interfaces under #491–#496 before A6 starts. Publish the restoration outcome and original locators for A8.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
