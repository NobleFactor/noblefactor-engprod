---
title: "Pull request procedure"
status: draft
created: 2026-10-28
updated: 2026-12-10
---

# Pull request procedure

[Up: Procedures](index.md)

<a id="1-dedicated-pr-script-standard"></a>

<a id="dedicated-pr-script-standard"></a>

## 1. PR delivery command (`git deliver-pr`)

Use the installed `git deliver-pr` command (`cmd/git-deliver-pr`, built into `Home/common.<OS>.<arch>/.local/bin/git-deliver-pr`) and its [usage guide](../../guides/pr-script-template.md). Do not generate executable per-PR Bash or PowerShell delivery scripts. The same installed command runs natively from Bash, Zsh, and PowerShell on macOS, Linux, and Windows.

During preparation, merge the latest `origin/<target>` into the topic branch (never rebase), stage every intended file change and explicit deletion in the Git index, confirm there are no unstaged edits or unexpected untracked files, and write a data-only JSON manifest (`<worktree>.delivery.json`) outside every registered worktree and the common Git directory containing the issue, target branch, exact SHA-256 digests (or deletion markers) of the staged changes, commit message, PR title and body, and issues advanced or closed. The manifest contains no executable commands, and the tool keeps no settings of its own: the checks a pull request must pass are the ones GitHub reports on its commit and the ones the target's branch rules require, and `git commit` runs the repository's hooks. Hand the Owner the prepared staged diff, the manifest, and the exact `git deliver-pr publish --manifest <delivery.json>` command to review and run. The Owner runs `git deliver-pr` unless explicitly granting one agent run. A failed run needs diagnosis and a fresh authority decision before retry.

<a id="review-boundary"></a>

## 2. Review boundary

Review the staged candidate and declare every intended path with its exact SHA-256 digest (or deletion marker) in the delivery manifest. `git deliver-pr publish` never auto-stages files and never auto-merges `<target>`: if any file is unstaged, partially staged with different index bytes, untracked, or behind `origin/<target>`, or if commit hooks alter reviewed bytes, stage an extra path, or add an unauthorized issue-closing directive to the recorded commit message, `publish` refuses with zero pushes and preserves staged-only work. Never bypass repository hooks. Local success does not establish CI or readiness for the published revision.

Never rebase. Integrate the target during preparation before staging and review, and let `publish` push only the verified commit by immutable OID with `--no-follow-tags`. The Owner merges in GitHub, with the merge type he chooses; `git deliver-pr` never merges and never deletes a branch before the merge lands. Obtain separate [canonical-clone maintenance authority](../agent-operation.md#owner-supervised-agents-authority-and-progression) for cleanup and synchronization that updates the main clone.

Before merge, the PR description contains an affirmative AI assistance disclosure outside code blocks and ends with the two sign-off lines the [shared agent rules](../../../Home/common/.config/agents/AGENTS.md) require: the accountable human's `Signed-off-by:` and `Assisted-by: <host> (<model ID>)`, naming the submitting agent's host, such as Codex, Claude Code, Antigravity, or OpenCode, and the model it ran on. `git deliver-pr` appends closing keywords for `issues_closed`, `Signed-off-by:` from `git config`, and `Assisted-by:` from the manifest's `assisting_agent` when opening a PR, validates generated text and actual post-hook commit messages for unintended closing directives, and reads the live PR description and GitHub `closingIssuesReferences` read-only (verifying actual trailing trailers via Git's trailer parser) before reporting Ready. We add both lines to the commit message when we complete the merge, whatever the merge type, and `finish` verifies them on the merged commit with Git's trailer parser before removing the topic worktree. Branch commits carry no trailers. Do not add AI co-authorship or promotional footers, or credit every agent consulted in review.

Use the current [git deliver-pr guide](../../guides/pr-script-template.md); preserved source snapshots document earlier behavior and are not alternate delivery mechanisms.

<a id="3-merge-authorization-and-gates"></a>

<a id="merge-authorization-and-gates"></a>

## 3. Owner review and merge

`git deliver-pr publish --manifest <delivery.json>` verifies the prepared staged candidate and target integration from the worktree root. Before it commits or pushes, it checks what needs nothing from the push: every issue the manifest records has the Schedule row `finish` will update, and an open PR being updated has a ready description and linked issues and no unresolved review thread. It then commits with `git commit`, which runs the repository's hooks, verifies the post-hook tree and message, pushes only the intended branch OID with `--no-follow-tags`, records publication state atomically outside every registered worktree and the common Git directory, and enforces one hard 30-minute deadline (`<= 1800s`) across CI polling and final PR/thread/check rechecks. Before it waits for CI, it checks the live PR description, `closingIssuesReferences`, and review threads read-only, and refuses at once when the PR conflicts with the target, so a problem that needs nothing from CI stops the run in seconds; after the wait it checks them again. Readiness requires every check GitHub reports on the exact pushed SHA to have finished and passed, and every check the target's branch rules require to be among them. It reads the checks and the live PR head again right before Ready, and stops for Owner review and merge in GitHub without printing a merge command.

An absent check immediately after push does not prove CI is unconfigured. Wait for results on the current head and stop when status cannot be established. Inspect the actual check conclusions, required reviews and unresolved conversations rather than infer readiness from `UNSTABLE` or `BLOCKED` alone.

A candidate blocked solely on the Owner's review can be reported ready for that review. Other unmet requirements must remain visible. Do not claim that ready for review means every merge requirement has been satisfied.

The Owner merges after the required reviews, checks and conversations are resolved. Administrative bypass requires separate explicit approval naming the PR and bypassed requirement. Delivery or integration authority does not include that approval, and this procedure changes no protection setting.

Model-command PRs use this same boundary. Backup, apply and restore may prepare or reuse publication PRs and report their head/check state, then stop for the Owner's review and merge in GitHub. Invoking a command, using --unattended or satisfying CI does not authorize an automatic merge. Observe the Owner's actual merge before reporting a checkpoint as delivered or performing authorized post-merge cleanup.

<a id="4-issue-closure"></a>

<a id="issue-closure"></a>

## 4. Closure and delivery records

Follow [completion and progression](../process.md#completion-and-progression): use closing keywords for issues completed by the PR, ordinary references for partial delivery, and reopen an issue with its reason if deployment or verification fails.

After the Owner merges in GitHub, the Owner runs `git deliver-pr finish --pr <number>`, adding `--schedule-project <title>` when an issue has rows on more than one Schedule project, as for `publish`, which checks the same rows before it pushes. Before its first GitHub write or any cleanup, `finish` verifies the saved publication record outside every worktree and the common Git directory, every effective `origin` URL, exact PR number, checkout repository/worktree/branch, a successful empty `git status --porcelain=v1 --untracked-files=all` read, equality of local `HEAD`, recorded published SHA, and GitHub's merged `headRefOid`, and that every check on that exact merged head passed (establishing it directly from GitHub if `publish` was interrupted before saving verification or after a failed refresh). It reads the PR's distinct `mergeCommit.oid`, records `## Time` in a command-owned delimited PR comment (skipping identical retries with zero writes and never editing the PR description body), records each scheduled issue's merge independently of closure (leaving partial issues Open/In progress), verifies actual trailing trailers on `mergeCommit.oid` via Git's trailer parser and persists merge evidence before removing the topic worktree, deletes the remote branch with `--force-with-lease` and `--no-follow-tags` only if its ref still equals the published SHA, calls `git close-branch --local-only --branch <branch> --target <target>` from the main clone, and requires canonical `<target>` `HEAD` to equal freshly fetched `origin/<target>` before marking `finished_at`. If canonical sync exits 75 or canonical `<target>` is ahead/diverged, retrying from the surviving main clone after reconciling finishes without repeating GitHub writes.

Guard writes against changed records and read them back. Stop and reconcile stale state rather than overwrite it. Record delivery before removing the worktree, and move to the main clone before cleanup. An end-of-PR issue report is printed only when requested and scoped to the served work.

<a id="5-documentation-only-completion-follow-up"></a>

<a id="documentation-only-completion-follow-up"></a>

## 5. Completion-only documentation

Follow the [post-merge documentation policy](../process.md#completion-and-progression). Completion-only records need documentation validation, review and merge authority without creating another delivery milestone. Until the lightweight CI path is implemented, retain existing required checks; a skipped workflow cannot stand in for a required result.
