---
title: "Complete the workflow rollout and schedule lookup plans after #697"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/702
status: complete
created: 2026-12-18
updated: 2026-12-18
documents:
  - kind: Related plan
    path: docs/plans/feature/688-workflow-deprecations.md
  - kind: Related plan
    path: docs/plans/fix/696-finish-schedule-lookup.md
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/551
    text: "Engineering handbook (#551)"
---

# Complete the workflow rollout and schedule lookup plans after #697

## Issue 702

[PR #697](https://github.com/NobleFactor/noblefactor-engprod/pull/697) merged as `1a13b17` on December 18 and closed #688, #694 and #696. This plan completes their two plans: the [workflow deprecations plan](../feature/688-workflow-deprecations.md) and the [schedule lookup plan](../fix/696-finish-schedule-lookup.md). When it is done, neither plan has an open box or a claim without its record, and both follow the [plan template](../../templates/plan.md) as it now stands on develop.

- [x] Remove from both plans what the plan template no longer allows: the Owner's approvals and the log of reviews and audits. The issues keep those records. In the workflow deprecations plan, they are the "Audit before issue closure" section. In the schedule lookup plan, they are the pre-merge decision box.
- [x] Tick the schedule lookup plan's after-merge box with the merge and its finish. It names this issue in place of a branch from #551.
- [x] Narrow the schedule lookup plan's box for PR #695's finish to the finishes that ran the #696 worktree's build from the retry on: the #695 retry, devlore.noblefactor.com #556, devlore-cli #1249 and #639. Link the record of the build each finish ran, and the Time comments of the last three as records that they ran.
- [x] Give the start time in the schedule lookup plan's box for #694 to the minute, 18:34 PST, as the start record does.
- [x] Set both plans' status to complete.
- [x] Carry the Owner's presentation, the [workstation funder briefing](../../workstation-funder-briefing.pptx), at the root of `docs`.

The commit's pre-commit checks pass: frontmatter, spelling and shell lint. CI runs the full suite on the pull request. A read of both plans finds no open box, no claim without its record, and no approval or review record.
