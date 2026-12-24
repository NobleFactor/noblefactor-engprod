---
title: "Bring up the shared qualification host and kit"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/658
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
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/458
---

# Bring up the shared qualification host and kit

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Readiness identifies the exact runtime and workspace after restart. An unavailable durable mount blocks protected startup.

## Issue 658

[Task #658](https://github.com/NobleFactor/noblefactor-engprod/issues/658) · [Schedule A, Step 1](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#458](https://github.com/NobleFactor/noblefactor-engprod/issues/458).

<a id="current-state"></a>

## 3. Current state

The kit README and launcher exist. The pinned host, kit inputs and usable capacity have to be demonstrated on an installed sandbox.

`kits/workstation/README.md` and `kits/workstation/src/bin/Start-AgentSession` are on develop. The full kit at be8d8cfbc114 contains `spec.yaml`, `spec.dockerfile` and `src/launch.go`.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-002, WCP-005, D5 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Select the agreed always-awake host. Record OS, SBX, kit and launcher revisions, available disk, memory, backup destination and existing service load.

Build or select the pinned kit, allocate separate durable work and disposable space, start a test Schedule environment, and record readiness and supervision.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Boot with the existing kit to measure host overhead first. Adding role drivers to this check would make host qualification depend on A3.

**Proposed effort: Medium.** One host; installed kit and competing workload determine qualification time.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Readiness identifies the exact runtime and workspace after restart. An unavailable durable mount blocks protected startup. | Compare recorded identities and state before and after the operation. | One Owner-selected Mac mini or Minisforum host, one test SBX and a disposable marker on the designated durable volume. |
| Failure and recovery | Restart the sandbox and measure headroom under representative work. Verify the test marker on the durable volume after restart and retain the host inventory, timestamps and measured headroom. A3 captures the first role checkpoint. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | One Owner-selected Mac mini or Minisforum host, one test SBX and a disposable marker on the designated durable volume. |
| Storage readiness | The durable test marker returns after restart. A missing mount keeps protected startup blocked. | Compare the marker digest, observed mount and startup result across both runs. | One Owner-selected Mac mini or Minisforum host, one test SBX and a disposable marker on the designated durable volume. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A1 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: One Owner-selected Mac mini or Minisforum host, one test SBX and a disposable marker on the designated durable volume.

1. [ ] Select the agreed always-awake host. Record OS, SBX, kit and launcher revisions, available disk, memory, backup destination and existing service load.
2. [ ] Build or select the pinned kit, allocate separate durable work and disposable space, start a test Schedule environment, and record readiness and supervision.
3. [ ] Restart the sandbox and measure headroom under representative work. Verify the test marker on the durable volume after restart and retain the host inventory, timestamps and measured headroom. A3 captures the first role checkpoint.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Kit README, build inputs and launcher under kits/workstation; qualification manifest and resource measurements.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: None within the Schedules.

D5 supplies the host and backup destination. A1 passes its version and storage inventory to A2g. A3 owns the first role checkpoint.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
