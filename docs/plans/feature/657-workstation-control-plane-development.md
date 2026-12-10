---
title: "Workstation control-plane development — Schedule plan"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/657
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Companion Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/659
---

# Schedule A plan · Workstation control-plane development

## Issue 657

[Schedule A and its ordered Tasks](https://github.com/NobleFactor/noblefactor-engprod/issues/657)

<a id="role-assignments"></a>

## 1. Role assignments

David Noble owns the deliverable. Codex prepares the design and plans. Agy independently reviews the candidate. David assigns implementation responsibility and authorizes progression after review.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

David can open and resume five protected roles from desktop or iPad, reconcile pending work and approvals, recover a role or runtime, and operate and upgrade the installation through DevLore.

<a id="current-state"></a>

## 3. Current state

The accepted architecture describes the service and its public contracts. Installed behavior and DevLore lifecycle integration still require implementation and qualification.

<a id="design-impact"></a>

## 4. Design impact

The governing design is the [accepted control-plane RFC](../../architecture/workstation/1-control-plane.md), with [nine accepted decisions](../../architecture/workstation/1-control-plane.decisions.md). The [roadmap](../../roadmaps/workstation-control-plane.md) maps the implementation outcomes to G1 through G6. Contract changes require a recorded design disposition.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

**Establish one protected session.** Start A1 and A2 alongside B1. Use A2g and B1 to demonstrate five roles in A3. Build the router in A2r off the core.

**Qualify control and recovery.** Use A3n for host evidence, A4/A5 for desktop and iPad control, A6 for evidence, and A7/A8 for distinct runtime and single-role recovery.

**Deliver, cut over and operate.** A9 proves real delivery with B5. A10 and A11 build the product-side integrations once the DevLore prerequisites are available. A12 verifies installed broker parity, operations and recovery.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

The two Schedules give the local protection writer an independent start while preserving the eight declared interfaces. **Effort estimate: High.** Host-specific native APIs, DevLore product dependencies and archive delivery dominate elapsed time. Qualify a single pinned configuration first, then repeat for every supported combination before claiming coverage. Per-Task plans identify work size and the reasons an estimate may change. No calendar date has been committed.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

1. G1. Five distinct roles finish bounded work and reconnect to their original sessions. Protected work survives restart. The standalone h2c socket serves both facades.
2. G2. All eight startup rows pass for the supported desktop and iPad paths. Concurrent opens and uncertain replies reconcile. Human-only approvals and scoped controls retain their authority across views.
3. G3. Recover unfinished work from original evidence. Demonstrate whole-VM recovery and separately demonstrate single-role succession while siblings continue.
4. G4. A real assignment spans several protected PRs and an amendment. Independent review compares the candidate with integrated content.
5. G5/G6. Verify all seven services and 70 method mappings, DevLore lifecycle operations, writable post-rollback service, and repeated installed use. David dispositions the measured results and limitations.

Retain the pinned kit/host manifest, role and D3 matrices, device traces, archive restore and S8 records, PR and verification receipts, lifecycle replay, per-method parity results, writable rollback and installed resource measurements.

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Evidence | State |
| --- | --- | --- |
| Implementation | Accepted revisions for the 15 Tasks | Pending |
| Merge | Linked PRs and actual integrated revisions | Pending |
| Deployment | Installed artifacts and configuration on approved targets | Pending |
| Verification | G1 through G6 evidence and Owner disposition | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

- [ ] **Establish one protected session.** Start A1 and A2 alongside B1. Use A2g and B1 to demonstrate five roles in A3. Build the router in A2r off the core.
- [ ] **Qualify control and recovery.** Use A3n for host evidence, A4/A5 for desktop and iPad control, A6 for evidence, and A7/A8 for distinct runtime and single-role recovery.
- [ ] **Deliver, cut over and operate.** A9 proves real delivery with B5. A10 and A11 build the product-side integrations once the DevLore prerequisites are available. A12 verifies installed broker parity, operations and recovery.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

The [Schedule and project rows](https://github.com/NobleFactor/noblefactor-engprod/issues/657) link each Task to its individual plan. Engprod integration uses the accepted RFC, kit, host service and review evidence. The A10 and A11 plan files belong in DevLore's product repository when filed.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Consumes B1 at A3, B2/B3 at A4, B2 at A7 and B5 at A9. Supplies A2g to B2 and B3 and A2 to B4. A6 depends on delivered archive capabilities. A10/A11 live in NobleFactor/devlore-cli and retain same-account Feature ownership and Schedule membership. Primary owners: Engprod #517, #518, #519, #520, #458 and #459, archive #494, and DevLore lifecycle owners.

A1 qualifies storage with a durable marker. A3 owns the first role checkpoint. A2r builds the human routing contract with stubs, A3n supplies inventory directly to A4, and the owning Tasks qualify their live handlers.

[DevLore #671](https://github.com/NobleFactor/devlore-cli/issues/671) owns real-machine platform execution, and [engprod #374](https://github.com/NobleFactor/noblefactor-engprod/issues/374) owns unattended Windows Git/SSH. Retain those issues with their existing owners and qualify Windows execution when the corresponding platform is claimed. [DevLore #1245](https://github.com/NobleFactor/devlore-cli/issues/1245) owns reusable CLI/XDG helpers. Evaluate the public helpers when integrating a consuming CLI. None of the three blocks opening this Schedule or the first single-host proof.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Review all 15 issue outcomes against the promised result and exit criteria. Record the actual revision, deployment, evidence location, remaining limitations and Owner's closing decision.
