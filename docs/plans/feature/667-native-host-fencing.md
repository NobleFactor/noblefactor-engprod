---
title: "Build native inventory, restoration, and attachment fencing"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/667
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
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/459
---

# Build native inventory, restoration, and attachment fencing

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Every claimed capability has live evidence. An unsupported or unverified host emits an explicit degraded result and cannot certify a verified enforcement outcome.

## Issue 667

[Task #667](https://github.com/NobleFactor/noblefactor-engprod/issues/667) · [Schedule A, Step 6](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#459](https://github.com/NobleFactor/noblefactor-engprod/issues/459).

<a id="current-state"></a>

## 3. Current state

Native inventory, persistence and attachment enforcement remain unverified for each pinned host release.

Kit source at be8d8cfbc114 includes `src/internal/state/record.go` and `src/internal/host/{agy,claude,codex,opencode}.go` under `kits/workstation/`.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, WCP-008, D3 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Implement per-host inventory and original-session discovery. Distinguish absence, loss of contact, and ambiguous creation before authorizing a new session.

Implement native export or persistence checks, binding revisions, attachment grants and revocation. Record session IDs, generation and pending approvals per host.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Prefer a supported native persistence or export mechanism where it preserves identity and pending approvals. Evidence reconstruction alone cannot certify native restoration.

**Proposed effort: High.** Host APIs and fence enforcement vary by pinned version.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Every claimed capability has live evidence. An unsupported or unverified host emits an explicit degraded result and cannot certify a verified enforcement outcome. | Compare recorded identities and state before and after the operation. | The A3 role installation with an isolated session per pinned native host and recorded native inventory. |
| Failure and recovery | Test Agy, Claude, Codex and OpenCode individually. Revoke an open viewer and try a stale grant. Restart with a pending approval and reconcile by original ID. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | The A3 role installation with an isolated session per pinned native host and recorded native inventory. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A3n at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: The A3 role installation with an isolated session per pinned native host and recorded native inventory.

1. [ ] Implement per-host inventory and original-session discovery. Distinguish absence, loss of contact, and ambiguous creation before authorizing a new session.
2. [ ] Implement native export or persistence checks, binding revisions, attachment grants and revocation. Record session IDs, generation and pending approvals per host.
3. [ ] Test Agy, Claude, Codex and OpenCode individually. Revoke an open viewer and try a stale grant. Restart with a pending approval and reconcile by original ID.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Feature #459 host drivers, inventory/export adapters, attachment test matrix and RFC §5.2.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A3](https://github.com/NobleFactor/noblefactor-engprod/issues/665).

Publish inventory semantics for A4 and native state and fencing capabilities for A5/A7/A8. Carry each unverified capability into the consuming Task.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
