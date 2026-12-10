---
title: "Deliver a real assignment across protected PRs"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/675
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
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/519
---

# Deliver a real assignment across protected PRs

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

The delivery trace spans multiple merges and one amendment without a global reset. A stale candidate is rejected and the final Feature disposition is recorded by its Owner.

## Issue 675

[Task #675](https://github.com/NobleFactor/noblefactor-engprod/issues/675) · [Schedule A, Step 12](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#519](https://github.com/NobleFactor/noblefactor-engprod/issues/519).

<a id="current-state"></a>

## 3. Current state

Component fixtures do not demonstrate continuity through real Schedule amendments, protected PRs and integrated reviews.

`cmd/git-deliver-pr/deliver/ci.go` and `.github/delivery-policy.json` on develop define the existing publication checks. B5 supplies the host publisher and integration verifier.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, WCP-009, G4 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Select a bounded, Owner-approved assignment spanning at least two PRs. Record initial Schedule, role IDs, source/base and applicable policy and report revision.

Run design, plan, code, audit and review through a real change and amendment. Preserve the reason, original evidence, correction and superseding verdict.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Controlled fixtures expose races cheaply. Two real PRs expose review, history and integration behavior that fixtures cannot establish.

**Proposed effort: High.** Elapsed time depends on finding a real multi-PR assignment and review windows.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | The delivery trace spans multiple merges and one amendment without a global reset. A stale candidate is rejected and the final Feature disposition is recorded by its Owner. | Compare recorded identities and state before and after the operation. | One Owner-authorized assignment, its real PR worktrees, approved topic refs, existing protected target and the supported clients. |
| Failure and recovery | Verify actual merged content independently against authorized candidates. Compare role identities and unresolved work across merges and report repair effort. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | One Owner-authorized assignment, its real PR worktrees, approved topic refs, existing protected target and the supported clients. |
| Installed router and authority | The human route reaches live grant and override handlers, the preauthorized topic push completes offline, and verification resolves the actual PR integration candidate. | Join the installed A2r, B4 and B5 paths in the approved assignment. Compare the grant ID, immutable failure/override and integration receipt against the PR. | One Owner-authorized assignment, its real PR worktrees, approved topic refs, existing protected target and the supported clients. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A9 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Via the installed system used for the assignment | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: One Owner-authorized assignment, its real PR worktrees, approved topic refs, existing protected target and the supported clients.

1. [ ] Select a bounded, Owner-approved assignment spanning at least two PRs. Record initial Schedule, role IDs, source/base and applicable policy and report revision.
2. [ ] Run design, plan, code, audit and review through a real change and amendment. Preserve the reason, original evidence, correction and superseding verdict.
3. [ ] Verify actual merged content independently against authorized candidates. Compare role identities and unresolved work across merges and report repair effort.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Real assignment issues/PRs, Schedule amendment, candidate/merge comparison and Feature completion evidence.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A4](https://github.com/NobleFactor/noblefactor-engprod/issues/669), [A5](https://github.com/NobleFactor/noblefactor-engprod/issues/671), [A8](https://github.com/NobleFactor/noblefactor-engprod/issues/674), [B5](https://github.com/NobleFactor/noblefactor-engprod/issues/670). Coordinating handbook work. Record the version actually consumed. [#628](https://github.com/NobleFactor/noblefactor-engprod/issues/628).

A4, A5, A8 and B5 must supply live clients and services. Record the handbook/report revision and actual Owner actions before claiming delivery.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
