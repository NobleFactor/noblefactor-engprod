---
title: "Select the schedule before reading its Worktree field"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/696
status: draft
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

- [ ] Move the Status and Worktree lookups into the selected project query. Cover the four matching boards in the regression test and rebuild the five tracked executables.
- [ ] Verify the regression on the previous and corrected versions, run the Go gate, and check the corrected read-only lookup against the two live rows for [PR #695](https://github.com/NobleFactor/noblefactor-engprod/pull/695). Record the audit chronology in the [workflow deprecations plan](../feature/688-workflow-deprecations.md).
- [ ] Verify the Owner’s retry posts the merge records for #688 and #694, links both open schedule rows to PR #695, and removes its branch, worktree, and script. The two issues have separate closure audits.
