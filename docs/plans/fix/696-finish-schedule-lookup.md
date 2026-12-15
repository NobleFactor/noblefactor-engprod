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
- [x] Cover the four-board failure, missing fields and later pages of projects and fields. The regression failed on the previous candidate and passed on the fix. Go tests and vet passed. With both named and default selection, the live read-only lookup for [PR #695](https://github.com/NobleFactor/noblefactor-engprod/pull/695) returned issues #688 and #694. Both rows had Worktree and Status field IDs and an In progress option.
- [x] Test partial delivery and retry. A later board lookup failure leaves only the PR timing comment. If a row lacks Status, its issue gets the merge comment, and the row and all later rows stay untouched. Both failures preserve the branch. After repair, retry finishes the remaining writes, deletes the remote branch and invokes local cleanup.
- [x] Rebuild all five tracked executables. The file headers and embedded Go build settings match each target OS and architecture.
- [x] Record the merge and remaining delivery requirements in the [workflow deprecations plan](../feature/688-workflow-deprecations.md).
- [ ] From the canonical engprod clone, run `/Users/david-noble/Workspace/NobleFactor/noblefactor-engprod.696-finish-schedule-lookup/Home/common.Darwin.arm64/.local/bin/git-deliver-pr finish --pr 695 --schedule-project 'Schedule: engprod'`. Use this same executable from each rollout repository’s canonical clone to finish its PR until the corrected build is installed. Verify that #688 and #694 each have one PR #695 merge comment and their open schedule rows link to PR #695. Verify the old branch, worktree and script are gone and the canonical clone includes the merge.

## Close three issues in PR #697

Merging [PR #697](https://github.com/NobleFactor/noblefactor-engprod/pull/697) into `develop` closes [workflow deprecations (#688)](https://github.com/NobleFactor/noblefactor-engprod/issues/688), [parallel schedule planning (#694)](https://github.com/NobleFactor/noblefactor-engprod/issues/694) and [the schedule lookup bug (#696)](https://github.com/NobleFactor/noblefactor-engprod/issues/696). Keep the PR in draft while collecting evidence.

- [ ] **Workflow deprecations (#688).** Follow the [rollout plan](../feature/688-workflow-deprecations.md#issue-688). Verify the installed `star github model diff` and account-wide client-ID setting. Publish the templates in `.github`, then merge the three consumer PRs after comparing their installed copies. Record eleven warning-free runs, including full logs through cleanup and all annotations.
- [ ] **Parallel schedule planning (#694).** Verify the installed skill matches the merged version, then use it to select two or more ready issues from the live engineering handbook schedule (#551). Record their issue numbers before starting distinct agents, then record each agent’s start time, target PR and any dependency that orders its work. Link the handoff alongside the three published edits on #694.
- [ ] **Pre-merge decision.** Record the Owner’s disposition on PR #695’s retrospective review. After verifying the two PR #695 delivery rows, set all three schedule Worktree links to PR #697 so its finish command can find them. Have the Reviewer and Standards Auditor check the final PR #697 head, and have the Auditor record a closure verdict for each issue against its evidence. Verify all four CI jobs passed and GitHub lists exactly #688, #694 and #696 as closing issues before the Owner merges.
- [ ] **After merge.** Finish PR #697. On each of #688, #694 and #696, record the merge SHA and verify the new PR #697 merge comment, closed issue state and Closed schedule row linking to PR #697. Verify #688 and #694 retain their PR #695 merge comments. Open the documentation-only follow-up PR “Complete the workflow rollout and schedule lookup plans” to link the three issue records, tick the verified boxes and mark both plans complete.
