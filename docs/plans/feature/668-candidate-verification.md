---
title: "Build exact-candidate verification and preserved-failure override"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/668
repository: NobleFactor/noblefactor-engprod
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Schedule plan
    path: docs/plans/feature/659-protected-workstation-work-and-publication.md
  - kind: Feature
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/519
---

# Build exact-candidate verification and preserved-failure override

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

A changed candidate or base invalidates the prior verdict. The override links the unchanged original failure and exact scope. The guest cannot issue a verifier verdict.

## Issue 668

[Task #668](https://github.com/NobleFactor/noblefactor-engprod/issues/668) · [Schedule B, Step 4](https://github.com/NobleFactor/noblefactor-engprod/issues/659) · [noblefactor-engprod#519](https://github.com/NobleFactor/noblefactor-engprod/issues/519).

<a id="current-state"></a>

## 3. Current state

An auditor conclusion needs a protected identity tying the verdict to the bytes, base and policy actually checked.

`docs/architecture/workstation/1-control-plane.md` §§5.2–5.3 and 6.3 define Git grants, verification receipts and Owner overrides. #617 owns the shared hook integration.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-008, WCP-009 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Create immutable snapshots and issue isolated verifier receipts bound to candidate identity, base, policy, environment and coverage. Preserve original failures.

Implement separate Owner override authority and record its reason and scope. Wire the existing #617 integration after successful pre-commit checks when that producer is delivered.

Implement the server-side GrantGitAuthorization and revocation operations under OPERATOR_HUMAN on A2's local socket, persisting GitAuthorizationGrant with scope, expiry and usage. GitCommit requires a matching COMMIT grant in both cases. The exact staged candidate must have either a passing PRE_COMMIT receipt or a matching Owner override that preserves its original failure. Make PUSH grants available to B5 before publication. Real router-to-handler integration is exercised at A9.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Binding a verdict to a live worktree path would permit later edits to invalidate the evidence silently. Use an immutable snapshot and capture override and failure separately.

**Proposed effort: High.** The local verifier can proceed before the hook. Final installed-hook evidence depends on the shared-hook owner.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | A changed candidate or base invalidates the prior verdict. The override links the unchanged original failure and exact scope. The guest cannot issue a verifier verdict. | Compare recorded identities and state before and after the operation. | A2's peer-authenticated host socket, B1 local writer, isolated verifier and a disposable staged candidate and base. |
| Failure and recovery | Change staged input and base after verification and try to reuse the receipt. Exercise an authorized override and verify both failed receipt and override remain retrievable. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A2's peer-authenticated host socket, B1 local writer, isolated verifier and a disposable staged candidate and base. |
| Commit and override | An exact COMMIT grant plus a passing PRE_COMMIT receipt permits GitCommit. A failed receipt blocks commit until a scoped Owner override is recorded. Restaging invalidates the previous receipt. | Use live host handlers. Compare exact stage/base identities and preserve both the original failure and authorized override. | A2's peer-authenticated host socket, B1 local writer, isolated verifier and a disposable staged candidate and base. |
| Grant issued before publisher integration | The authenticated Operator issues scoped COMMIT and PUSH grants. A guest cannot issue them. Revocation prevents consuming a revoked grant and spending a one-shot grant twice is refused. | Inspect persisted grant, scope and consumption records. B5 uses this same server and store. | A2's peer-authenticated host socket, B1 local writer, isolated verifier and a disposable staged candidate and base. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for B4 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A2's peer-authenticated host socket, B1 local writer, isolated verifier and a disposable staged candidate and base.

1. [ ] Create immutable snapshots and issue isolated verifier receipts bound to candidate identity, base, policy, environment and coverage. Preserve original failures.
2. [ ] Implement separate Owner override authority and record its reason and scope. Wire the existing #617 integration after successful pre-commit checks when that producer is delivered.
3. [ ] Change staged input and base after verification and try to reuse the receipt. Exercise an authorized override and verify both failed receipt and override remain retrievable.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

VerificationService, host-isolated verifier, immutable snapshot store, #617 integration fixture and #628 report format.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](659-protected-workstation-work-and-publication.md#issue-659).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A2](https://github.com/NobleFactor/noblefactor-engprod/issues/660), [B1](https://github.com/NobleFactor/noblefactor-engprod/issues/662). Hook integration and handbook report contract. Track the installed hook separately from core verifier development. [#617](https://github.com/NobleFactor/noblefactor-engprod/issues/617), [#628](https://github.com/NobleFactor/noblefactor-engprod/issues/628).

Build server-side GitAuthorizationGrant issuance, scope, revocation and consumption checks here before B5. Exercise the live Operator API locally; A9 qualifies the installed off-box route.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
