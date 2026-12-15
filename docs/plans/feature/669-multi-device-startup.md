---
title: "Implement and qualify desktop/iPad startup, admission, and reconnect"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/669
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

# Implement and qualify desktop/iPad startup, admission, and reconnect

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Each successful reopen returns the intended session. Concurrent first opens create one conversation. Unknown outcomes remain explicit until reconciled.

## Issue 669

[Task #669](https://github.com/NobleFactor/noblefactor-engprod/issues/669) · [Schedule A, Step 7](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

G1 proves a bounded role path. G2 must cover independent editor, daemon and stored binding state on each supported device.

`kits/workstation/src/launch.go` and `src/internal/state/record.go` in the full kit implement prototype launch/state paths. Q2/Q10 define the missing inventory, naming, readiness and relay qualification.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-004, WCP-005, WCP-008, D2 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Implement the eight G2 paths in the roadmap, readiness checks, per-target serialization and authoritative never-created handling.

Connect desktop and iPad through authenticated editor profiles. Reconcile overlapping first opens and a lost creation reply; test laptop asleep and separate wake of a stopped sandbox.

Use A3n native inventory before deciding that a role was never created. Apply WCP-005/Q10 naming and readiness to every G2 row. Derive the D1 environment_identity_key from the epic/Feature key or environment UID when the Schedule key is empty. Reserve tunnel identity at the host and expose StartupReadinessStatus to each client.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Share backend d0 where client routing permits. Independent d1/i1 backends cost resources but let devices keep separate presentations while retaining role identity.

**Proposed effort: High.** Requires real desktop/iPad, working policy and recovery readiness.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Each successful reopen returns the intended session. Concurrent first opens create one conversation. Unknown outcomes remain explicit until reconciled. | Compare recorded identities and state before and after the operation. | A1's host, two authenticated devices, A3n inventory, two test relay accounts or controlled relay identities, and an instrumented startup hook. |
| Failure and recovery | Run the eight-row matrix with both devices. Record native IDs, backend identity, retries, clipboard, resize and browser suspend/reconnect behavior. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A1's host, two authenticated devices, A3n inventory, two test relay accounts or controlled relay identities, and an instrumented startup hook. |
| Q2 concurrent and lost reply | Two opens or a lost create reply converge on the original native ID. An ambiguous inventory result leaves creation pending. | Cross-check A3n inventory, creation receipts and the persisted binding. | A1's host, two authenticated devices, A3n inventory, two test relay accounts or controlled relay identities, and an instrumented startup hook. |
| Q10 runtime and tunnel names | Schedule 1024 yields a dotted local sandbox name, a hyphen-only portable_runtime_name, and relay reservations of at most 20 ASCII characters. A D1 pre-Schedule environment with empty schedule_key retains its environment_identity_key. | Test the four-digit identity and a collision. A foreign inactive relay_tunnel_id is refused. Observe a new collision_salt and a correctly bound reservation. | A1's host, two authenticated devices, A3n inventory, two test relay accounts or controlled relay identities, and an instrumented startup hook. |
| Q10 backends and readiness | Both clients share d0 when requested and retain role identity through independent d1/i1 backends. A slow or failed startup hook keeps protected work blocked. | Inspect StartupReadinessStatus, failed_step, base_layer_commit_oid and devlore_version on both clients, then verify the successful readiness transition. | A1's host, two authenticated devices, A3n inventory, two test relay accounts or controlled relay identities, and an instrumented startup hook. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A4 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A1's host, two authenticated devices, A3n inventory, two test relay accounts or controlled relay identities, and an instrumented startup hook.

1. [ ] Implement the eight G2 paths in the roadmap, readiness checks, per-target serialization and authoritative never-created handling.
2. [ ] Connect desktop and iPad through authenticated editor profiles. Reconcile overlapping first opens and a lost creation reply; test laptop asleep and separate wake of a stopped sandbox.
3. [ ] Run the eight-row matrix with both devices. Record native IDs, backend identity, retries, clipboard, resize and browser suspend/reconnect behavior.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Editor profiles, tunnel reservations, opener state machine, G2 evidence matrix and WCP RFC §6.1.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A3](https://github.com/NobleFactor/noblefactor-engprod/issues/665), [A2r](https://github.com/NobleFactor/noblefactor-engprod/issues/663), [A3n](https://github.com/NobleFactor/noblefactor-engprod/issues/667), [B2](https://github.com/NobleFactor/noblefactor-engprod/issues/664), [B3](https://github.com/NobleFactor/noblefactor-engprod/issues/666).

A3n supplies native inventory and creation-ambiguity reconciliation. A2r supplies the routing contract. B2 and B3 supply workspace and policy readiness. A8 qualifies live successor admission.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
