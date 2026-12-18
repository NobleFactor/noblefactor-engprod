---
title: "Select the schedule before reading its Worktree field"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/696
status: active
created: 2026-12-15
updated: 2026-12-17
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
- [x] From the canonical engprod clone, run `/Users/david-noble/Workspace/NobleFactor/noblefactor-engprod.696-finish-schedule-lookup/Home/common.Darwin.arm64/.local/bin/git-deliver-pr finish --pr 695 --schedule-project 'Schedule: engprod'`. Use this same executable from each rollout repository’s canonical clone to finish its PR until the corrected build is installed. Verify that #688 and #694 each have one PR #695 merge comment and their open schedule rows link to PR #695. Verify the old branch, worktree and script are gone and the canonical clone includes the merge. The run on December 17 did all of this, [as recorded on #696](https://github.com/NobleFactor/noblefactor-engprod/issues/696#issuecomment-7828080966). The same build finished devlore.noblefactor.com #556, devlore-cli #1249 and #639 that day.

## Close three issues in PR #697

Merging [PR #697](https://github.com/NobleFactor/noblefactor-engprod/pull/697) into `develop` closes [workflow deprecations (#688)](https://github.com/NobleFactor/noblefactor-engprod/issues/688), [parallel schedule planning (#694)](https://github.com/NobleFactor/noblefactor-engprod/issues/694) and [the schedule lookup bug (#696)](https://github.com/NobleFactor/noblefactor-engprod/issues/696). The Owner marked the PR ready for review on December 15. Merge waits for the closure evidence and independent verdicts below.

- [x] **Workflow deprecations (#688).** Follow the [rollout plan](../feature/688-workflow-deprecations.md#issue-688). Verify the installed `star github model diff` and account-wide client-ID setting. The [organization templates](https://github.com/NobleFactor/.github/pull/28) merged into `main` at [`0c93ce80`](https://github.com/NobleFactor/.github/commit/0c93ce809d11be33b9c7ffec56923c848e49d12b). Compare each consumer’s installed copies with those templates before merging its PR. Record eleven warning-free runs, including full logs through cleanup and all annotations. #688 holds the [installed star check](https://github.com/NobleFactor/noblefactor-engprod/issues/688#issuecomment-7829109366), the [credentials guide](https://github.com/NobleFactor/noblefactor-engprod/issues/688#issuecomment-7829336888) and all eleven runs, which the rollout plan lists.
- [x] **Parallel schedule planning (#694).** Verify the installed skill matches the merged version, then use it to select two or more ready issues from the live engineering handbook schedule (#551). Record their issue numbers before starting distinct agents, then record each agent’s start time, target PR and any dependency that orders its work. Link the handoff alongside the three published edits on #694. On December 17 #694 recorded the [selection](https://github.com/NobleFactor/noblefactor-engprod/issues/694#issuecomment-7828200717), with the installed skill matching develop byte for byte, at 18:34:19 PST. Both rollout agents started after it, at 18:34:45 and 18:34:53 PST, and their [start record](https://github.com/NobleFactor/noblefactor-engprod/issues/694#issuecomment-7828214854) followed.
- [ ] **Pre-merge decision.** Record the Owner’s dispositions on PR #695’s retrospective review and the earlier incomplete script handoff for PR #697. After verifying the two PR #695 delivery rows, set all three schedule Worktree links to PR #697 so its finish command can find them. Have the Reviewer and Standards Auditor check the final PR #697 head, and have the Auditor record a closure verdict for each issue against its evidence. Verify all four CI jobs passed and GitHub lists exactly #688, #694 and #696 as closing issues before the Owner merges. The Owner accepted both on December 17, [as recorded on each issue](https://github.com/NobleFactor/noblefactor-engprod/issues/696#issuecomment-7829335047), and all three rows link PR #697.
- [ ] **After merge.** Finish PR #697. On each of #688, #694 and #696, record the merge SHA and verify the new PR #697 merge comment, closed issue state and Closed schedule row linking to PR #697. Verify #688 and #694 retain their PR #695 merge comments. Open the documentation-only branch `doc/551-complete-rollout-plans` from the open [engineering handbook schedule (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551). Its PR, “Complete the workflow rollout and schedule lookup plans,” references the schedule and links the three closed issues, ticks the verified boxes and marks both plans complete. The schedule stays open for its other steps.
