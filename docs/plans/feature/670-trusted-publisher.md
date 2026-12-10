---
title: "Implement the trusted publisher and verify integration"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/670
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
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/518
---

# Implement the trusted publisher and verify integration

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

A stale tip or out-of-scope source refuses topic publication. Reconciliation identifies what landed. Protected-branch integration remains an Owner operation with independently checked content.

## Issue 670

[Task #670](https://github.com/NobleFactor/noblefactor-engprod/issues/670) · [Schedule B, Step 5](https://github.com/NobleFactor/noblefactor-engprod/issues/659) · [noblefactor-engprod#518](https://github.com/NobleFactor/noblefactor-engprod/issues/518).

<a id="current-state"></a>

## 3. Current state

Topic publication precedes PR review. The host publishes an already authorized topic and later verifies the actual integration candidate.

`cmd/git-deliver-pr/deliver/ci.go`, `.github/delivery-policy.json` and `docs/github-branch-protection.md` distinguish publication checks from GitHub merge requirements.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-006, WCP-008, WCP-009 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Authorize ordinary topic GitPush with the active PUSH grant, repository, topic ref, source OID and expected_old_oid. Capture the operation on the host and use the host-held noblefactor-agents credential. A pre-review push requires no verification receipt or override.

Record intent before dispatch. Distinguish pre-dispatch failure from unknown remote outcome. Reconcile the remote ref with the durable push intent and captured outcome before any retry.

After PR creation, VerifyIntegrationGate checks the PR_REVIEW receipt or scoped OwnerGateOverride against the candidate integration tree and target parent. GitHub ruleset 12426847 enforces target freshness with strict quality-gate. The delivery tool checks all four configured PR jobs at the same head. A separate required devlore-verification-gate is an optional future Owner decision.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Waiting for a PR-review receipt before publishing prevents the PR from being opened. Publish under the scoped host grant. Verify the closing-review receipt at integration.

**Proposed effort: High.** Requires a controlled remote plus separate authorization for live topic publication.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | A stale tip or out-of-scope source refuses topic publication. Reconciliation identifies what landed. Protected-branch integration remains an Owner operation with independently checked content. | Compare recorded identities and state before and after the operation. | B2 protected repos, B3 credential routing, B4 grant/receipt services and an Owner-authorized disposable topic ref and protected test PR. |
| Failure and recovery | Publish a disposable authorized topic and simulate changed old tip and lost reply. Compare the reviewed candidate, published remote ref, and eventual Owner-merged content. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | B2 protected repos, B3 credential routing, B4 grant/receipt services and an Owner-authorized disposable topic ref and protected test PR. |
| Q9 ordinary topic push | With the Owner laptop and iPad offline and no review receipt or override, the host-held noblefactor-agents identity publishes the authorized topic. A mismatched expected_old_oid, spent grant or wrong source refuses. | Observe the remote OID and captured host outcome. Test pre-dispatch error and lost reply after dispatch, then reconcile before retry. | B2 protected repos, B3 credential routing, B4 grant/receipt services and an Owner-authorized disposable topic ref and protected test PR. |
| Q9 strict target freshness | An out-of-date PR is blocked by ruleset 12426847. Merge the target into the topic, without rebasing. Verify successful quality-gate, test-macos, test-windows (windows-11-arm) and test-windows (windows-2025) on the exact updated PR head. | Record the target and head OIDs, PR workflow and latest attempt, and the four job conclusions. Ruleset freshness and delivery-tool job checks have distinct evidence. | B2 protected repos, B3 credential routing, B4 grant/receipt services and an Owner-authorized disposable topic ref and protected test PR. |
| Q9 integration receipt | VerifyIntegrationGate accepts a matching PR_REVIEW receipt or scoped override with the expected target, first parent and integration tree. An unrelated restage leaves the result intact. A moved target or changed tree fails. | Record the receipt scope, expected and actual tree, first parent and target OIDs. Preserve the original failure alongside any authorized override. | B2 protected repos, B3 credential routing, B4 grant/receipt services and an Owner-authorized disposable topic ref and protected test PR. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for B5 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: B2 protected repos, B3 credential routing, B4 grant/receipt services and an Owner-authorized disposable topic ref and protected test PR.

1. [ ] Authorize ordinary topic GitPush with the active PUSH grant, repository, topic ref, source OID and expected_old_oid. Capture the operation on the host and use the host-held noblefactor-agents credential. A pre-review push requires no verification receipt or override.
2. [ ] Record intent before dispatch. Distinguish pre-dispatch failure from unknown remote outcome. Reconcile the remote ref with the durable push intent and captured outcome before any retry.
3. [ ] Publish a disposable authorized topic and simulate changed old tip and lost reply. Compare the reviewed candidate, published remote ref, and eventual Owner-merged content.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

Trusted Publisher in git-recovery, host grant store, remote-ref reconciliation and integrated-content comparison; coordinate with #519.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](659-protected-workstation-work-and-publication.md#issue-659).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [B2](https://github.com/NobleFactor/noblefactor-engprod/issues/664), [B3](https://github.com/NobleFactor/noblefactor-engprod/issues/666), [B4](https://github.com/NobleFactor/noblefactor-engprod/issues/668).

B4 owns server-side grants and pre-commit receipt enforcement. B5 consumes the PUSH grant, then verifies the actual candidate integration tree at the later PR boundary.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
