---
title: "Build the durable Go core and standalone local dual facade"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/660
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

# Build the durable Go core and standalone local dual facade

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

One durable mutation and receipt survive restart. Both clients agree on state, error and cursor. A stale precondition leaves state intact.

## Issue 660

[Task #660](https://github.com/NobleFactor/noblefactor-engprod/issues/660) · [Schedule A, Step 2](https://github.com/NobleFactor/noblefactor-engprod/issues/657) · [noblefactor-engprod#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517).

<a id="current-state"></a>

## 3. Current state

The accepted RFC contains a Protobuf schema and method mapping. The Wave 1 deliverable needs an independently runnable service.

The seven service schemas and wire mappings are in `docs/architecture/workstation/1-control-plane.md` §§5.2–5.4. The separate DevLore broker surface lives in `pkg/op/broker.go`.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-001, WCP-002 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Extract the canonical schema, generate bindings and route both transports into one Go implementation. Bind a peer-authenticated host-local h2c Unix domain socket.

Persist operations, idempotency keys, revisions and watch cursors in transactions. Implement a representative mutation, list and watch through gRPC and REST/SSE before expanding service coverage.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

One transaction handler shared by both transports keeps idempotency and watch order consistent. Two independent handlers would require reconciling differences after restart.

**Proposed effort: High.** Durable replay, concurrency and schema generation dominate effort.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | One durable mutation and receipt survive restart. Both clients agree on state, error and cursor. A stale precondition leaves state intact. | Compare recorded identities and state before and after the operation. | A standalone Go service with a temporary store and a local Unix socket, plus independent gRPC and REST/SSE clients. |
| Failure and recovery | Restart between a write and its reply. Retry through the other facade. Reconnect the watch with its cursor and exercise compaction and relist. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A standalone Go service with a temporary store and a local Unix socket, plus independent gRPC and REST/SSE clients. |
| Q7 watch cursor | For two resource events in one transaction, reconnecting after ordinal 1 returns ordinal 2 under the same store revision. | Compare SSE Last-Event-ID and gRPC cursors and relist after compaction. | A standalone Go service with a temporary store and a local Unix socket, plus independent gRPC and REST/SSE clients. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for A2 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A standalone Go service with a temporary store and a local Unix socket, plus independent gRPC and REST/SSE clients.

1. [ ] Extract the canonical schema, generate bindings and route both transports into one Go implementation. Bind a peer-authenticated host-local h2c Unix domain socket.
2. [ ] Persist operations, idempotency keys, revisions and watch cursors in transactions. Implement a representative mutation, list and watch through gRPC and REST/SSE before expanding service coverage.
3. [ ] Restart between a write and its reply. Retry through the other facade. Reconnect the watch with its cursor and exercise compaction and relist.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Accepted control-plane RFC §§5.2–5.4; proposed workstation-cp Go command, store and transport adapters; parity fixtures.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](657-workstation-control-plane-development.md#issue-657).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: None within the Schedules.

A2 supplies store semantics to B4 and the per-host service and router. Broker mounting waits for A12.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
