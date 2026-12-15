---
title: "Demonstrate five protected role contexts"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/665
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

# Demonstrate five protected role contexts

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

The inventory shows five distinct role contexts with stable IDs. No-view work persists and protected work can be recovered independently of a native viewer.

## Issue 665

[Task #665](https://github.com/NobleFactor/noblefactor-engprod/issues/665) · [Schedule A, Step 5](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#459](https://github.com/NobleFactor/noblefactor-engprod/issues/459).

<a id="current-state"></a>

## 3. Current state

The first installation needs evidence that distinct roles keep the intended work and conversation through disconnection and restart.

The kit revision be8d8cfbc114 has `src/internal/assignment/role.go`, `src/launch.go` and host adapters under `src/internal/host/` relative to `kits/workstation/`.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, WCP-003, WCP-004, WCP-005, D3 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Install five role profiles for Designer, Planner, Coder, Compliance Auditor and Reviewer. Pin host, role instructions, kit, model access and initialization inputs.

Open each role through the guest launcher. Persist binding and original checkpoint before returning success. Perform bounded work on the Claude, Codex and OpenCode paths in scope.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

A shared native server reduces startup work, but one shared conversation would collapse role identity. Allocate separate bindings and measure each supported host path.

**Proposed effort: High.** Host-specific attach and reading behavior may differ.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | The inventory shows five distinct role contexts with stable IDs. No-view work persists and protected work can be recovered independently of a native viewer. | Compare recorded identities and state before and after the operation. | A1's pinned SBX installation, the A2g gateway, B1 protected storage and five role profiles. |
| Failure and recovery | Detach, restart and return to the same roles. Recover an acknowledged staged change, dropped stash and saved draft. Record effective reading revisions and gaps. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A1's pinned SBX installation, the A2g gateway, B1 protected storage and five role profiles. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A3 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A1's pinned SBX installation, the A2g gateway, B1 protected storage and five role profiles.

1. [ ] Install five role profiles for Designer, Planner, Coder, Compliance Auditor and Reviewer. Pin host, role instructions, kit, model access and initialization inputs.
2. [ ] Open each role through the guest launcher. Persist binding and original checkpoint before returning success. Perform bounded work on the Claude, Codex and OpenCode paths in scope.
3. [ ] Detach, restart and return to the same roles. Recover an acknowledged staged change, dropped stash and saved draft. Record effective reading revisions and gaps.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Role profiles, common launcher, role binding manifest, D3 evidence and G1 fixture. Coordinate reading revisions under #551.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A2g](https://github.com/NobleFactor/noblefactor-engprod/issues/661), [B1](https://github.com/NobleFactor/noblefactor-engprod/issues/662). Coordinating handbook work. Record the version actually consumed. [#551](https://github.com/NobleFactor/noblefactor-engprod/issues/551), [#561](https://github.com/NobleFactor/noblefactor-engprod/issues/561), [#562](https://github.com/NobleFactor/noblefactor-engprod/issues/562), [#563](https://github.com/NobleFactor/noblefactor-engprod/issues/563), [#564](https://github.com/NobleFactor/noblefactor-engprod/issues/564), [#627](https://github.com/NobleFactor/noblefactor-engprod/issues/627), [#628](https://github.com/NobleFactor/noblefactor-engprod/issues/628).

B1 supplies recovery and A2g supplies the runtime channel. Pin the actual role entry points and reading set, then recheck changes from handbook work.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
