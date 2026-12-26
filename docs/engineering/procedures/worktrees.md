---
title: "Worktree procedure"
status: draft
created: 2026-11-15
updated: 2026-12-25
---

# Worktree procedure

[Up: Procedures](index.md)

## 1. Establish the work

Start with a classified issue and its approved schedule assignment where applicable. The issue states the intended result and links its applicable designs. Work assets owns [locations and identities](../work-assets.md#workspace-locations); the canonical clone remains read-only for development.

Open the worktree with the [open-branch command](../../../Home/common/.local/share/man/man1/git-open-branch.1) for the issue and chosen PR target. Follow the [first publication steps](../../guides/pr-script-template.md#a-worktrees-first-script) to commit and push the implementation plan or the [design schedule’s deliverables](../work-assets.md#role-deliverables), record the Schedule row and link the documents. The Owner runs the commands unless an explicit exception covers one agent run.

<a id="2-review-the-committed-plan"></a>

## 2. Review the applicable proposal

For implementation, show the Owner the exact committed plan revision. For design, present the design, architecture decisions, and roadmap at their committed review revisions. Resolve open questions and record the resulting scope, acceptance evidence and authority before implementation. Current instructions and explicit grants govern the session; neither a worktree nor a plan grants Git authority.

## 3. Implement and verify

Work inside the assigned worktree. Follow the approved plan, update affected documents in the [pull request that changes their facts](../work-assets.md#lifecycle-and-freshness), and run the repository's required checks. Keep assignment and schedule records current. Surface necessary departures to the Owner and preserve blocked work.

## 4. Deliver the change

Follow the [PR procedure](pull-request.md): the worktree's pull request script runs `git commit`, `git push`, and `gh pr create`, then waits for every check with `gh pr checks --watch`. Integrate the target by merge, never bypass the repository's hooks, and distinguish implementation readiness from completion. The PR closes each issue that it completes, even when a deployment or a check follows the merge. If one of those fails, reopen the issue. A partial delivery leaves its issue open. [Completion and progression](../process.md#completion-and-progression) has the rule.

## 5. Verify and clean up

After the Owner merges in GitHub, `git deliver-pr finish --pr <number>` checks everything it needs before it changes anything, the worktree's own state among it. It verifies that the merged commit ends with the sign-off lines, which we add when we complete the merge, whatever the merge type, records the merge on each issue whose Schedule row links the branch, and calls the supported [close-branch command](../../../Home/common/.local/share/man/man1/git-close-branch.1) with explicit `--branch` and `--target` from the main clone. Preserve outstanding records before removing their worktree.

Canonical-clone maintenance needs its separate authorization. On Windows, leave the worktree directory before cleanup; after cleanup on every platform, run subsequent commands from a directory that still exists. Verify the cleanup and the actual deployed entrypoints when the change affects a layer.
