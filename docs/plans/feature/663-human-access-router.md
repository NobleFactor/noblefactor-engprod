---
title: "Build the off-box human access-router"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/663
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

# Build the off-box human access-router

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Only an authenticated Operator request is forwarded to a stub for its declared action and scope. Ambiguous outcomes can be reconciled by operation ID. Guest requests cannot obtain human-only credentials.

## Issue 663

[Task #663](https://github.com/NobleFactor/noblefactor-engprod/issues/663) · [Schedule A, Step 4](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

Desktop and iPad need a human authority path outside the guest for wake, admissions and approvals.

The Operator facade and the separate guest channel are specified in the RFC §5.1. D2 in `docs/architecture/agentic-developer-workstation.decisions.md` leaves human access transport to qualification.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-004, WCP-007, WCP-008, D2 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Build the access-router as an Operator client of the local facade. Bind authenticated human identity, target, requested action and expected revision.

Implement the router side of grant, override, successor admission and barrier-release routes against instrumented contract stubs. Authenticate each human request before forwarding and leave the native session endpoints private.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Forwarding human actions through the guest would lose the independent authority boundary. Terminate authentication on the host and test the downstream wire contracts with replaceable stubs.

**Proposed effort: High.** Human transport and browser authentication determine integration effort.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Only an authenticated Operator request is forwarded to a stub for its declared action and scope. Ambiguous outcomes can be reconciled by operation ID. Guest requests cannot obtain human-only credentials. | Compare recorded identities and state before and after the operation. | A2 local facade, a router test host, desktop/iPad clients and instrumented contract stubs for the later service handlers. |
| Failure and recovery | Exercise desktop and iPad against those stubs. Record the forwarded principal, action, target and revision for success, stale requests, disconnect and replay. The live handlers are qualified in A5 (approval), A7 (barrier release), A8 (admission), B4 (grants and overrides) and B5 (publisher consumption), with the combined off-box flow in A9. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A2 local facade, a router test host, desktop/iPad clients and instrumented contract stubs for the later service handlers. |
| Router contract independent of handlers | Approval, admission, grant, override and barrier release reach their designated stubs with the correct authenticated identity and scope. An unauthenticated request reaches none. | Capture stub invocations and the router's response for both clients, including a dropped reply. | A2 local facade, a router test host, desktop/iPad clients and instrumented contract stubs for the later service handlers. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A2r at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A2 local facade, a router test host, desktop/iPad clients and instrumented contract stubs for the later service handlers.

1. [ ] Build the access-router as an Operator client of the local facade. Bind authenticated human identity, target, requested action and expected revision.
2. [ ] Implement the router side of grant, override, successor admission and barrier-release routes against instrumented contract stubs. Authenticate each human request before forwarding and leave the native session endpoints private.
3. [ ] Exercise desktop and iPad against those stubs. Record the forwarded principal, action, target and revision for success, stale requests, disconnect and replay. The live handlers are qualified in A5 (approval), A7 (barrier release), A8 (admission), B4 (grants and overrides) and B5 (publisher consumption), with the combined off-box flow in A9.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Host access-router, Operator transport, authenticated human client and D2 qualification record; coordinate with #520.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A2](https://github.com/NobleFactor/noblefactor-engprod/issues/660).

D2 selects the human authentication transport. Live handler ownership is A5 approvals, A7 barrier release, A8 admission, B4 grants and overrides, and B5 grant consumption. A9 joins their off-box paths.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
