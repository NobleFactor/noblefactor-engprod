---
title: "Select the schedule before reading its Worktree field"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/696
status: active
created: 2026-12-15
updated: 2026-12-15
documents:
  - kind: PR delivery
    url: https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/procedures/pull-request.md
    text: "Handbook procedure"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/551
    text: "Engineering handbook (#551)"
---

# Select the schedule before reading its Worktree field

## Issue 696

- [x] Search every page of project titles and read field definitions only on selected schedules. Skip schedules that lack a Worktree field. Preserve the refusal when a linked row needs an unavailable Status field. Correct the row-lookup comment to identify where the field IDs come from.
- [x] Cover the four-board failure, missing fields and later pages of projects and fields. The regression failed on the previous candidate and passed on the fix. Go tests and vet passed. With both named and default selection, the live read-only lookup returned issues #688 and #694 and the expected field IDs for [PR #695](https://github.com/NobleFactor/noblefactor-engprod/pull/695).
- [x] Rebuild all five tracked executables. Verify the target OS and architecture for each.
- [x] Record the merge and remaining delivery requirements in the [workflow deprecations plan](../feature/688-workflow-deprecations.md).
- [ ] Verify the Owner’s retry records the merge on #688 and #694, links both open schedule rows to PR #695 and removes the merged branch, worktree and script. The two issues have separate closure audits.
