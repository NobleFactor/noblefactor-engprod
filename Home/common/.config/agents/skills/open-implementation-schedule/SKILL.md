---
name: open-implementation-schedule
title: "Open the implementation schedules"
description: "Propose the implementation schedules and their issues from an approved design's roadmap, open them once the Owner approves, and hand each to its Developer. Use as the last step of a design schedule."
---

# Open the implementation schedules

The design schedule's Developer uses this skill as the design's last step, as the handbook's [implementation schedules](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/work-organization.md#implementation-schedules) section sets out. Its input is an approved design and its roadmap's handoff section. Drafting doesn't authorize filing or moving issues.

## 1. Propose the schedules and their issues

1. Read the accepted design, its architecture decisions and its roadmap at the revisions the Owner approved.
2. From the roadmap's handoff section, propose each implementation schedule: the part of the roadmap that it carries out, its deliverables as before → after, its exit criteria, and its evidence of completion.
3. For each schedule, propose its issues in order, with each issue's native parent, Area, dependencies and the design sections it applies. Reuse existing issues where they fit, and follow the [Schedule template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/templates/schedule.md) and the [issue template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/templates/issue.md).
4. Give the Owner the proposal, and wait for approval before opening anything.

## 2. Open each schedule and place its issues

Once the Owner approves, open each schedule and place its issues in order, with their dependencies:

```sh
star github schedule open REPOSITORY "SCHEDULE_NAME" \
  --area AREA --deliverable "DELIVERABLE" \
  --exit-criteria "EXIT_CRITERIA" \
  --evidence "COMPLETION_EVIDENCE"

star github issue move REPOSITORY#ISSUE_NUMBER \
  --schedule REPOSITORY#SCHEDULE_NUMBER \
  --blocked-by REPOSITORY#BLOCKING_NUMBER \
  --reason "APPROVED_REASON"
```

Replace the example values with the approved content and the actual returned keys. Open a missing issue with `star github issue open` under its verified native parent before placing it. Don't repeat `issue open` after a lost response; each invocation creates a new issue. Read back each schedule with `star github schedule get` and check its rows, order and dependencies.

The command leaves the form's own text in the `Plan and design documents` table of the Schedule issue, where the roadmap isn't written yet. Fill that table before the handoff. In the Roadmap row, link the approved roadmap on the default branch, and name the section that this schedule carries out. Add a row for each design that applies. Then read the issue back, and check that no row still has the form's text.

## 3. Hand each schedule to its Developer

Hand each schedule to the Developer the Owner assigns to it. Give the schedule's key, the accepted design and roadmap revisions, the issues in order, and the open questions, as the [context contract's handoffs](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agents/context.md#5-handoffs) set out. Each implementation schedule's Developer plans its own issues.

Opening a schedule grants no implementation, Git, merge, or cross-session communication authority.
