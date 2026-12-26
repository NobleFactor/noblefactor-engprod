---
title: "Pull request procedure"
status: draft
created: 2026-10-28
updated: 2026-12-25
---

# Pull request procedure

[Up: Procedures](index.md)

<a id="1-dedicated-pr-script-standard"></a>

<a id="dedicated-pr-script-standard"></a>

## 1. Pull request scripts and `git deliver-pr`

A pull request goes out from a short script for its worktree, which runs `git commit`, `git push`, and `gh pr create` itself. After the Owner merges, `git deliver-pr finish` (`cmd/git-deliver-pr`, built into `Home/common.<OS>.<arch>/.local/bin/git-deliver-pr`) records the merge. The [guide](../../guides/pr-script-template.md) says what each does.

During preparation, merge the latest `origin/<target>` into the topic branch, never rebasing. Show the Owner the script and say in plain words what it will do. The Owner runs it unless explicitly granting one agent run. A failed run needs diagnosis and a fresh authority decision before retry.

<a id="review-boundary"></a>

## 2. Review boundary

The script stages the reviewed files by name and stops unless `git status` lists exactly them. `git commit` runs the repository's hooks; never bypass them. Local success does not establish CI or readiness for the published revision.

Never rebase. Integrate the target during preparation, before staging and review. The Owner merges in GitHub, with the merge type he chooses; `git deliver-pr` never merges and never deletes a branch before the merge lands. Obtain separate [canonical-clone maintenance authority](../agent-operation.md#owner-supervised-agents-authority-and-progression) for cleanup and synchronization that updates the main clone.

Before merge, the PR description ends with a horizontal rule, `---`, then an affirmative AI assistance disclosure outside code blocks, `Written with AI assistance.`, then the two sign-off lines the [shared agent rules](../../../Home/common/.config/agents/AGENTS.md) require: the accountable human's `Signed-off-by:` and `Assisted-by: <host> (<model ID>)`, naming the submitting agent's host, such as Codex, Claude Code, Antigravity, or OpenCode, and the model it ran on. We add both lines to the commit message when we complete the merge, whatever the merge type, and `finish` checks them on the merged commit, with Git's trailer parser, before it records anything. Branch commits carry no trailers. Do not add AI co-authorship or promotional footers, or credit every agent consulted in review.

Use the current [pull request script guide](../../guides/pr-script-template.md); preserved source snapshots document earlier behavior and are not alternate delivery mechanisms.

<a id="3-merge-authorization-and-gates"></a>

<a id="merge-authorization-and-gates"></a>

## 3. Owner review and merge

The script opens the pull request, or updates the open one by pushing to its branch, waits with `gh pr checks --watch --fail-fast` until every check on it has finished, and stops, failing when a check failed. GitHub's branch rules hold the merge until the checks and reviews they require pass. The script prints no merge command.

An absent check immediately after push does not prove CI is unconfigured. Wait for results on the current head and stop when status cannot be established. Inspect the actual check conclusions, required reviews and unresolved conversations rather than infer readiness from `UNSTABLE` or `BLOCKED` alone.

Every pull request, without exception, goes through the [review and audit cycle](../process.md#review-and-audit-cycle) before it merges. Until the cycle ends, the Developer says in each message about the pull request that it must not merge yet, and whether it waits for the review or the audit.

Report a pull request as ready only when the cycle has ended on its head and it waits for nothing but the Owner. Other unmet requirements must remain visible. Don't claim that a pull request that's ready for review meets every merge requirement.

The Owner merges a head that has come through the cycle, once its checks have passed and no open conversation remains. Administrative bypass requires separate explicit approval naming the PR and bypassed requirement, and never skips the cycle. Delivery or integration authority doesn't include that approval, and this procedure changes no protection setting.

The model commands have no exemption either. `star github model backup`, `apply` and `restore` merge the pull requests that they open, once every required check has passed, and so skip the cycle. Don't run one of them on an account of Noble Factor's until it stops at the open pull request. The [delivery reference](../../architecture/issue-data-model/6-the-asset-and-its-sync.status.md#publication-gaps) says how far that change is, and [decision 79](../review/decisions.md#decision-79) says what this replaces.

<a id="4-issue-closure"></a>

<a id="issue-closure"></a>

## 4. Closure and delivery records

Follow [completion and progression](../process.md#completion-and-progression): use closing keywords for issues completed by the PR, ordinary references for partial delivery, and reopen an issue with its reason if deployment or verification fails.

Before handoff, identify every issue the schedule and agreed PR scope promise to close. For each issue, verify every acceptance criterion against the proposed revision and compare the result with GitHub’s closing issues for the PR. Recheck the published head and closing list after a push or description edit. If a promised issue will stay open, tell the Owner in chat as soon as you know. Name the step, the missing evidence and where the remaining work belongs. A plan or PR description can propose a deferral. Wait for the Owner’s decision in chat before changing the scheduled closure. Record the answer on the issue or, if the step moves, in the move’s `--reason`. Update the plan’s scope and remaining work to match. See [Schedule commitment](../work-organization.md#schedule-commitment).

After the Owner merges in GitHub, the Owner runs `git deliver-pr finish --pr <number>`, adding `--schedule-project <title>` to look on one Schedule project only. It first checks [everything its steps need](../../guides/pr-script-template.md#what-finish-does): that the pull request is merged and the merged commit ends with the sign-off lines, above any `Co-authored-by:` lines GitHub adds when it squashes; that the sign-in has every permission; and that the schedule rows, the branch on origin, its worktree and the main worktree are ready. When any of these fails, it lists them all and changes nothing. It then writes `## Time` as a marked comment on the pull request, never editing the description, and records the merge on each issue whose Schedule row links the branch: a comment, the row's Status as GitHub reports the issue, so a partly delivered issue stays In progress, and the pull request as the row's link. It deletes the remote branch with a lease, only while the branch points at the merged head, and runs `git close-branch --local-only --branch <branch> --target <target>` from the main clone. It keeps no state of its own, so a rerun completes what an interrupted run left. Exit 75, `EX_TEMPFAIL`, means the main clone could not be brought up to date; reconcile it and run `finish` again.

After merge and delivery recording, verify the actual merge SHA, each promised issue’s state and its schedule row, including status and PR link. Record the observed result on the issue. For partial delivery, retain the missing evidence and the Owner’s disposition. Correct discrepancies only within granted authority, read back any correction, and bring remaining mismatches to the Owner.

Record delivery before removing the worktree, and move to the main clone before cleanup. An end-of-PR issue report is printed only when requested and scoped to the served work.

<a id="5-documentation-only-completion-follow-up"></a>

<a id="documentation-only-completion-follow-up"></a>

## 5. Completion-only documentation

Follow the [post-merge documentation policy](../process.md#completion-and-progression). Completion-only records need documentation validation, the [review and audit cycle](../process.md#review-and-audit-cycle) and merge authority, without creating another delivery milestone. Keep the existing required checks until the lightweight CI path exists; a skipped workflow can't stand in for a required result.
