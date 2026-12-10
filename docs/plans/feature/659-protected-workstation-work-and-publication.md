---
title: "Protected workstation work and publication — Schedule plan"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/659
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Companion Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/657
---

# Schedule B plan · Protected workstation work and publication

## Issue 659

[Schedule B and its ordered Tasks](https://github.com/NobleFactor/noblefactor-engprod/issues/659)

<a id="role-assignments"></a>

## 1. Role assignments

David Noble owns the deliverable. Codex prepares the design and plans. Agy independently reviews the candidate. David assigns implementation responsibility and authorizes progression after review.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

David can recover acknowledged protected work, inspect the exact verified candidate and authorize host-only topic publication with a trace through integration.

<a id="current-state"></a>

## 3. Current state

Staged changes, stashes, drafts and reviewed candidates need durable host evidence across guest actions, runtime loss and publication.

<a id="design-impact"></a>

## 4. Design impact

The governing design is the [accepted control-plane RFC](../../architecture/workstation/1-control-plane.md), with [nine accepted decisions](../../architecture/workstation/1-control-plane.decisions.md). The [roadmap](../../roadmaps/workstation-control-plane.md) maps the implementation outcomes to G1 recovery through G4 trusted delivery. Contract changes require a recorded design disposition.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

**Preserve acknowledged work locally.** Start B1 on a disposable repository without waiting on A. Demonstrate restore of staged-only work, dropped stashes, replaced drafts and amended commits.

**Apply protection to the installed sandbox.** After A2g, B2 covers both repository types and B3 qualifies native policy and credential separation. B4 can begin with A2 and B1.

**Publish and verify the integrated revision.** B5 consumes B2, B3 and B4. Exercise authorization, stale tips and an unknown push response before supplying the publication evidence to A9.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

The two Schedules give the local protection writer an independent start while preserving the eight declared interfaces. **Effort estimate: High.** Filesystem interception and Git retention semantics drive the first proof. The later stages need installed SBX policy, the shared hook integration and a controlled remote for verification. Per-Task plans identify work size and the reasons an estimate may change. No calendar date has been committed.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

1. Recover acknowledged stage, commit, stash and topic-push evidence and every designated draft version from host retention. Demonstrate failure before acknowledgment when capture fails.
2. Run the same protection fixtures in primary and secondary protected repositories. Distinguish HOST_MANAGED_WORKTREE from SCRATCH and verify authoritative Git metadata stays on the host.
3. Demonstrate native SBX policy and scoped secret injection. Record preview/enforcement agreement, unsupported coverage, boot-immutable kit behavior and separate credential custody.
4. An isolated verifier binds receipts to exact inputs and base. Stale inputs require a new verdict. An Owner override retains the original failure and exact scope.
5. Publish the authorized topic through the host, reconcile a lost response and verify what was integrated against the reviewed candidate.

Retain original and recovered IDs/digests for both repository types, local outage results, native policy/log evidence, verifier receipts, overrides, grant scopes, remote observations and integrated-content comparison.

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Evidence | State |
| --- | --- | --- |
| Implementation | Accepted revisions for the 5 Tasks | Pending |
| Merge | Linked PRs and actual integrated revisions | Pending |
| Deployment | Installed artifacts and configuration on approved targets | Pending |
| Verification | G1 recovery through G4 trusted delivery evidence and Owner disposition | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

- [ ] **Preserve acknowledged work locally.** Start B1 on a disposable repository without waiting on A. Demonstrate restore of staged-only work, dropped stashes, replaced drafts and amended commits.
- [ ] **Apply protection to the installed sandbox.** After A2g, B2 covers both repository types and B3 qualifies native policy and credential separation. B4 can begin with A2 and B1.
- [ ] **Publish and verify the integrated revision.** B5 consumes B2, B3 and B4. Exercise authorization, stale tips and an unknown push response before supplying the publication evidence to A9.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

The [Schedule and project rows](https://github.com/NobleFactor/noblefactor-engprod/issues/659) link each Task to its individual plan. Engprod integration uses the accepted RFC, kit, host service and review evidence. The personal shared-hook change associated with #617 retains its own issue, plan and PR boundary.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Supplies B1 to A3, B2/B3 to A4, B2 to A7, and B5 to A9. Receives A2g for B2/B3 and A2 for B4. #617 owns the hook integration and the personal repository owns changes to its installed hook. Primary owners: Engprod #518, #519 and #520; shared-hook #617 and reporting #628.

B1 proves host recovery in a disposable host fixture. B2 qualifies installed repositories with fixture grant and receipt responses for commit/amend. B4 implements server-side GitAuthorizationGrant issuance and exact PRE_COMMIT verification. B5 exercises ordinary topic GitPush before PR creation using a PUSH grant, expected_old_oid and host capture. Closing-review receipts belong to VerifyIntegrationGate. B5 proves publication with the Owner offline and checks target freshness and all four PR jobs on the updated head.

[DevLore #671](https://github.com/NobleFactor/devlore-cli/issues/671) owns real-machine platform execution, and [engprod #374](https://github.com/NobleFactor/noblefactor-engprod/issues/374) owns unattended Windows Git/SSH. Retain those issues with their existing owners and qualify Windows execution when the corresponding platform is claimed. [DevLore #1245](https://github.com/NobleFactor/devlore-cli/issues/1245) owns reusable CLI/XDG helpers. Evaluate the public helpers when integrating a consuming CLI. None of the three blocks opening this Schedule or the first single-host proof.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Review all 5 issue outcomes against the promised result and exit criteria. Record the actual revision, deployment, evidence location, remaining limitations and Owner's closing decision.
