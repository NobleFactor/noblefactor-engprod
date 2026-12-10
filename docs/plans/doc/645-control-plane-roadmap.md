---
title: "Produce the workstation control-plane implementation roadmap"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/645
status: active
created: 2026-12-05
updated: 2026-12-06
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Related work
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/644
    text: "Control-plane design and decisions"
---

# Produce the workstation control-plane implementation roadmap

## 1. Role assignments

David Noble owns approval. Codex owns the roadmap, proposed Schedules and plans. Agy reviews each deliverable independently.

## 2. Summary and promised result

A reader can open the roadmap from the workstation design, trace delivery waves to qualification evidence, and follow each proposed Schedule Step through its Task issue to its implementation plan.

## Issue 645

[Task #645](https://github.com/NobleFactor/noblefactor-engprod/issues/645) is Step 3 of [Schedule #642](https://github.com/NobleFactor/noblefactor-engprod/issues/642), under [Feature #643](https://github.com/NobleFactor/noblefactor-engprod/issues/643).

## 3. Current state

David Noble accepted WCP-001 through WCP-009 and approved 645-R2. Schedules [#657](https://github.com/NobleFactor/noblefactor-engprod/issues/657) and [#659](https://github.com/NobleFactor/noblefactor-engprod/issues/659) are open, with 20 Task issues filed.

## 4. Design impact

The [workstation design](../../architecture/agentic-developer-workstation.md) links the [control-plane roadmap](../../roadmaps/workstation-control-plane.md). The roadmap assigns control-plane requirements to increments, gates, Tasks and evidence. Changes to resource contracts belong to #644.

## 5. Proposed implementation

Integrate the roadmap into design navigation. Draft each Schedule and its plan. For each Step, draft a Task issue with an owning repository, direct prerequisites, an observable outcome and a link to its own plan. Match the prerequisites recorded by the Schedule, issue and plan.

## 6. Alternatives and challenges

A separate protected-work Schedule lets development of host recovery start alongside the control-plane core. It requires explicit handoffs wherever one Schedule consumes another’s output. Agy reviewed the roadmap and both Schedules with their plans. All three verdicts were READY FOR OWNER APPROVAL. Design changes in #644 could require additional review.

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence | Review target |
| --- | --- | --- | --- |
| Design and coverage | The design opens the roadmap. Every Q1–Q13 requirement maps to a Task and an observable result. | Check navigation and inspect the qualification table. | Roadmap and accepted #644 design |
| Schedulable work | Each Schedule links its plan. All 20 Task issues link their own plans. | Follow each link, rebuild the graph and check that each Step can meet its acceptance tests. | Schedules A and B |
| Independent review | Agy returns a verdict for each deliverable. | Prior finding dispositions and the Owner’s decision on the reviewed revision. | Owner-approved 645-R2 |

## 8. Required completion milestones

| Milestone | Required | Evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes, documentation | Reviewed roadmap, Schedules, issues and plans | Plans approved and issues filed |
| Merge | Yes, for design publication | One PR and merge revision for design acceptance (#644) and the roadmap (#645) | Pending |
| Deployment | No | Documentation-only Task | Inapplicable |
| Verification | Yes | Agy returned READY FOR OWNER APPROVAL on all three deliverables. David approved 645-R2 on December 6, 2026. | Complete |

## 9. Implementation phases

1. Map the accepted design to delivery waves, prerequisites and qualification gates.
2. Order the Tasks and draft linked plans with acceptance criteria.
3. Check the links and graph. Address findings and give the reviewed revision to the Owner.

## 10. Files and related assets

[Schedule A](https://github.com/NobleFactor/noblefactor-engprod/issues/657) and [Schedule B](https://github.com/NobleFactor/noblefactor-engprod/issues/659) own the ordered Tasks. Their [Schedule A plan](../feature/657-workstation-control-plane-development.md#issue-657) and [Schedule B plan](../feature/659-protected-workstation-work-and-publication.md#issue-659) describe the approved work.

## 11. Dependencies, overlaps and blockers

The Owner directed this roadmap and the approved design update to land in one PR. The design, decision records and SBX reference are included with [#644](https://github.com/NobleFactor/noblefactor-engprod/issues/644). The two product plans belong to DevLore Tasks [#1246](https://github.com/NobleFactor/devlore-cli/issues/1246) and [#1247](https://github.com/NobleFactor/devlore-cli/issues/1247).

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

## 13. Completion review

Record the reviewed revision, Agy’s three verdicts, David’s disposition, the published design revision and outstanding obligations before closing #645.
