---
title: "Cut over to the broker and accept the installed control plane"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/676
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
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/520
---

# Cut over to the broker and accept the installed control plane

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

The Owner can inspect the per-method results, writable rollback, repeated installed operation and outstanding limitations before accepting G5/G6.

## Issue 676

[Task #676](https://github.com/NobleFactor/noblefactor-engprod/issues/676) · [Schedule A, Step 15](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#520](https://github.com/NobleFactor/noblefactor-engprod/issues/520).

<a id="current-state"></a>

## 3. Current state

The standalone service and product-side lifecycle work require one installed end-to-end acceptance.

Accepted RFC §5.3 enumerates the 70 mappings. `pkg/op/broker.go` and `pkg/op/provider/service/resource.go` in DevLore supply the product integration points.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-001 through WCP-009, D5, D6 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Mount both facades on the broker. Run a method-level conformance matrix for all 70 RPCs across the seven declared services, including replay, preconditions, authorization and errors.

Run the G5 lifecycle and failed-upgrade recovery on the target machine. Verify fresh writable state after rollback and compare service/role/evidence IDs.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

A single service at cutover reduces operational risk. Switching every service at once would make rollback and wire-parity failures harder to isolate.

**Proposed effort: High.** Includes real operations, multi-repository artifacts and Owner acceptance.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | The Owner can inspect the per-method results, writable rollback, repeated installed operation and outstanding limitations before accepting G5/G6. | Compare recorded identities and state before and after the operation. | The selected installed always-awake host, pinned DevLore lifecycle and service graphs, and both wire clients under representative load. |
| Failure and recovery | Repeat real delivery, outage, restore and upgrade scenarios alongside normal host load for G6. Record measured resource budget, operational procedures and named limitations. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | The selected installed always-awake host, pinned DevLore lifecycle and service graphs, and both wire clients under representative load. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A12 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: The selected installed always-awake host, pinned DevLore lifecycle and service graphs, and both wire clients under representative load.

1. [ ] Mount both facades on the broker. Run a method-level conformance matrix for all 70 RPCs across the seven declared services, including replay, preconditions, authorization and errors.
2. [ ] Run the G5 lifecycle and failed-upgrade recovery on the target machine. Verify fresh writable state after rollback and compare service/role/evidence IDs.
3. [ ] Repeat real delivery, outage, restore and upgrade scenarios alongside normal host load for G6. Record measured resource budget, operational procedures and named limitations.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Broker mount and conformance fixtures, installed launch/service configuration, restore runbook and G5/G6 acceptance record.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A9](https://github.com/NobleFactor/noblefactor-engprod/issues/675), [A10](https://github.com/NobleFactor/devlore-cli/issues/1246), [A11](https://github.com/NobleFactor/devlore-cli/issues/1247).

Require the A9 delivery trace, A10 lifecycle operations and A11 writable rollback before cutover. David owns the G5/G6 decision.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
