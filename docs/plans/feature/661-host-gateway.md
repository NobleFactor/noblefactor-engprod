---
title: "Build the per-host service and authenticated workstation-gateway"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/661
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

# Build the per-host service and authenticated workstation-gateway

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Local eligible work reaches the local writer during outage. Requests needing fresh human authority fail closed. A stale runtime cannot act under a replacement's identity.

## Issue 661

[Task #661](https://github.com/NobleFactor/noblefactor-engprod/issues/661) · [Schedule A, Step 3](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

The protected guest path needs a local authority even when the remote coordinator or developer laptop is unavailable.

`kits/workstation/src/bin/Start-AgentSession` identifies the guest entry. The host channel and four caller tiers are specified in the RFC §5.1.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-008 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Place a local service beside sandboxd on each host. Verify the gateway transport on the pinned kit and bind channel credentials to environment, runtime and fencing epoch.

Implement the local versus forwarded operation table. Revoke the previous runtime's channel on replacement. Retain local work when the coordinator disconnects.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

A runtime-bound listener with an epoch credential and a hypervisor-bound transport are the design's alternatives. Qualify the supported option on A1's pinned SBX release.

**Proposed effort: High.** Pinned SBX transport and multi-host outage behavior need installed tests.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Local eligible work reaches the local writer during outage. Requests needing fresh human authority fail closed. A stale runtime cannot act under a replacement's identity. | Compare recorded identities and state before and after the operation. | Two disposable runtimes on A1's SBX host, one A2 service and a controllable coordinator connection. |
| Failure and recovery | Exercise one authorized guest, a different runtime, a stale epoch and a remote outage. Record identity, routing, result and first successful operation after reconnection. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | Two disposable runtimes on A1's SBX host, one A2 service and a controllable coordinator connection. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A2g at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: Two disposable runtimes on A1's SBX host, one A2 service and a controllable coordinator connection.

1. [ ] Place a local service beside sandboxd on each host. Verify the gateway transport on the pinned kit and bind channel credentials to environment, runtime and fencing epoch.
2. [ ] Implement the local versus forwarded operation table. Revoke the previous runtime's channel on replacement. Retain local work when the coordinator disconnects.
3. [ ] Exercise one authorized guest, a different runtime, a stale epoch and a remote outage. Record identity, routing, result and first successful operation after reconnection.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

workstation-gateway, host service adapter, kit guest configuration and RPC-tier fixtures; coordinate with Feature #520.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A1](https://github.com/NobleFactor/noblefactor-engprod/issues/658), [A2](https://github.com/NobleFactor/noblefactor-engprod/issues/660).

Use an instrumented local writer to qualify dispatch. B1/B2 own durable Git retention. A2g can demonstrate routing without those Tasks.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
