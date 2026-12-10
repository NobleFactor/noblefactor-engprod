---
title: "PR delivery with git deliver-pr"
description: "Owner workflow, prepared delivery contract, data-only manifest, what the tool reads from GitHub, and rules for git deliver-pr"
type: Process
audience: Engineers, agents
status: Draft
created: 2026-03-16
updated: 2026-12-10
---

<a id="pr-script-template"></a>

# PR delivery with `git deliver-pr`

[Up: Engineering documentation](../index.md)

Pull request delivery uses one installed command, `git deliver-pr` (built from `cmd/git-deliver-pr` into `Home/common.<OS>.<arch>/.local/bin/git-deliver-pr`), alongside `git open-branch` and `git close-branch`. Agents do not generate executable Bash or PowerShell delivery scripts. Instead, preparation produces a fully integrated, staged candidate and a data-only JSON manifest outside the worktree, and the Owner reviews that exact candidate before running `git deliver-pr`. Follow the [PR procedure](../engineering/procedures/pull-request.md) for authority, review, merge, disclosure, and completion.

The Owner runs two commands from inside the worktree (from the root or any subdirectory):

```text
git deliver-pr publish --manifest <delivery.json>
git deliver-pr finish --pr <number>
```

Both commands run from the same compiled Go binary whether called from Bash, Zsh, or PowerShell on macOS, Linux, or Windows. Only the Owner merges in GitHub; `git deliver-pr` never merges and never prints a merge command. Plan approval does not authorize an agent to run `git deliver-pr`.

<a id="the-pre-flight-command-is-discovered-not-remembered"></a>

<a id="1-the-pre-flight-command-is-discovered-not-remembered"></a>

## 1. What `git deliver-pr` reads from GitHub

A repository needs no settings file for `git deliver-pr`. The tool reads what it needs from the clone and from GitHub (#682):

- **Repository:** the manifest's `repository`, which must match every effective `origin` fetch and push URL.
- **Target:** the branch the manifest's `target` names, or the repository's default branch on GitHub when `target` is empty or absent.
- **Checks:** a pull request is ready when every check GitHub reports on its commit, check runs and commit statuses alike, has finished and passed, and every check the target's branch rules require (`repos/<repo>/rules/branches/<target>`) is among them. A commit that no check has reported on yet is not ready.
- **Hooks:** the repository's own. `publish` commits with `git commit`, which runs them. The tool runs no gate of its own. This repository's `.github/hooks/pre-commit` runs the quick CI gates, `make frontmatter spelling shell-lint`, so a commit that would fail them stops before anything is pushed. A clone runs it through its own `.git/hooks/pre-commit`, three lines: `#!/bin/sh`, `[ -x .github/hooks/pre-commit ] || exit 0`, and `exec .github/hooks/pre-commit "$@"`. A global `core.hooksPath` hook that hands off to the clone's hook must find it through `git rev-parse --git-common-dir`, which names the clone's `.git` folder from every worktree; `--git-dir` names a worktree's own folder, which holds no hooks.
- **Schedule project:** `publish` checks each issue's row before it pushes, and `finish` updates it: the row on the project `--schedule-project <title>` names, when the issue has a row there, or else its one row on a project titled `Schedule: …`. Pass the flag to both when an issue has rows on more than one such project.

The tool no longer reads `.github/delivery-policy.json` or takes `--bootstrap-policy`. A repository that still has the file can delete it.

<a id="a-worktrees-first-script"></a>

<a id="2-a-worktrees-first-script"></a>

## 2. Prepare, stage, and review before running `publish`

`git deliver-pr publish` does **not** automatically run `git add` and does **not** automatically merge `origin/<target>`. Those two steps belong to preparation so the Owner reviews the exact candidate that will be committed and pushed.

### Preparation (agent or Owner)

1. Open the topic worktree with `git open-branch` and link the plan once pushed (updating each served issue's Schedule row to `In progress` and running `star github plan link` with paths relative to `docs/plans`).
2. Integrate the latest `origin/<target>` into the topic branch by merge (never rebase):

```text
git fetch origin <target>
git merge --no-edit origin/<target>
```

3. Stage every intended change and explicit deletion in the Git index (never `git add -A` or `git add .` blindly):

```text
git add -- <intended-files...>
git rm -- <deleted-files...>
```

4. Confirm the worktree has zero unstaged changes and zero unexpected untracked files (`git status --short --untracked-files=all`), and generate the data-only manifest (`delivery.json`) outside every registered worktree and the common Git directory with the exact SHA-256 digest of each staged file (or `"delete": true`).

### Owner review

Before running `publish`, the Owner reviews:

- The exact staged candidate (`git status --short --untracked-files=all` and `git diff --cached`).
- The delivery manifest (`delivery.json`), including `files`, `commit_message`, `pr_title`, `pr_body`, `issues_advanced`, and `issues_closed`.

### When to run `publish`

Run `git deliver-pr publish --manifest <delivery.json>` (adding `--pr <number>` when updating an existing open PR) only once the candidate is integrated with `origin/<target>`, completely staged, and reviewed. If anything is unstaged, partially staged with different index bytes, untracked, or behind `origin/<target>`, `publish` stops before touching the index, committing, pushing, or modifying GitHub so you can inspect and reconcile safely.

<a id="template"></a>

<a id="3-template"></a>

## 3. Data-only delivery manifest (`delivery.json`)

Write the JSON manifest outside every worktree — conventionally at `~/Workspace/<org>/<clone>.<issue>-<name>.delivery.json` — and give the Owner the exact `git deliver-pr publish --manifest <path>` command to review and run.

The manifest contains data only. `git deliver-pr` rejects any unknown key, so no executable command or check name can be supplied through the manifest. Every declared path carries the lowercase 64-character SHA-256 digest of what Git stores for it, a file's exact bytes or the path a symbolic link points to (or `"delete": true` for removed files). If even one byte differs between disk, the staged index blob, and the manifest, `publish` refuses before altering the index, committing, or touching GitHub.

```json
{
  "schema_version": 1,
  "repository": "NobleFactor/noblefactor-engprod",
  "issue": 644,
  "branch": "doc/644-design-control-plane",
  "target": "develop",
  "pr_number": 656,
  "assisting_agent": "Antigravity (<model ID>)",
  "commit_message": "feat(pr-delivery): add git deliver-pr command\n\nExplain the change here.",
  "pr_title": "docs(workstation): land round 8 design and git deliver-pr (#644)",
  "pr_body": "## Summary\n\n- **Change** — description\n\n## Test plan\n\n- [x] Verified item\n\nWritten with AI assistance.",
  "issues_advanced": [644],
  "issues_closed": [],
  "files": [
    {
      "path": "cmd/git-deliver-pr/main.go",
      "sha256": "<64-char-lowercase-sha256>"
    },
    {
      "path": "tests/Test-PrScriptLifecycle",
      "delete": true
    }
  ]
}
```

Field contract:

- `schema_version`: must be `1`.
- `repository`: `<owner>/<repo>`, checked against every effective `origin` fetch and push URL.
- `issue`: the primary issue, which must also appear in `issues_advanced` or `issues_closed`: a positive integer naming an issue in `repository`, or a string `"<owner>/<repo>#<number>"` naming an issue in any repository.
- `branch` and `target`: expected local branch and base branch. Leave `target` out, or empty, to deliver to the repository's default branch on GitHub. Identical source and target refs are refused.
- `pr_number`: optional positive integer (or `null` for a first publication). Pass `--pr <number>` on the command line or set `pr_number` in the manifest when updating an existing open PR such as `#656`. If both are given, they must match.
- `assisting_agent`: the submitting agent's host and the model it runs, `<host> (<model ID>)`, as the [shared agent rules](../../Home/common/.config/agents/AGENTS.md) say: for example, `Codex (<model ID>)`. `git deliver-pr` writes it as the `Assisted-by:` line.
- `commit_message`: literal commit message for the branch commit; must not contain `Signed-off-by:` or `Assisted-by:` trailers and must not contain issue-closing directives for issues outside `issues_closed`.
- `pr_title`: single-line pull request title; must not contain issue-closing directives for issues outside `issues_closed`.
- `pr_body`: pull request description containing an affirmative AI assistance disclosure outside code blocks (`Written with AI assistance.`). Do not hardcode `Signed-off-by:` or `Assisted-by:` trailers outside code blocks, and do not include closing directives for issues outside `issues_closed`. When creating a new PR, `git deliver-pr` appends a `Closes #<n>.` line for each issue in `issues_closed` in `repository` and a `Closes <owner>/<repo>#<n>.` line for each in another repository, plus `Signed-off-by:` from `git config` and `Assisted-by:` from `assisting_agent`, and checks the rendered text against the same readiness rules.
- `issues_advanced` and `issues_closed`: disjoint arrays whose entries are positive integers, naming issues in `repository`, or strings `"<owner>/<repo>#<number>"`, naming issues in any repository; a string naming `repository` itself is the same issue as its number. Advanced issues stay `OPEN` (`In progress`) after merge; closed issues receive closing keywords and become `CLOSED` (`Closed`).
- `files`: non-empty list of repository-relative POSIX paths (no `..`, no `.git/`, no duplicates), each with either `"sha256"` or `"delete": true`. A file's `sha256` is the SHA-256 digest of its exact bytes. A symbolic link's `sha256` is the digest of the path it points to, which is what Git stores for a link: `printf '%s' "$(readlink <path>)" | shasum -a 256`.

### What `publish` does

1. Resolves caller-supplied paths (`--manifest`, `GIT_DELIVER_PR_STATE_DIR`) against the caller's directory, validates the manifest schema and disposition rules, changes to the verified worktree root, checks the branch, every effective `origin` fetch and push URL (`--all` and `--push --all`), non-identical source and target refs, and verifies that external state resolves physically outside **every registered worktree** (`git worktree list --porcelain -z`) and the shared common Git directory (`--git-common-dir`), checking symlinks, dangling links, and case aliases.
2. When the manifest names no target, reads the repository's default branch from GitHub, says so, and delivers to it. Fetches `origin/<target>` (read-only on the local branch).
3. Reconciles any pending first-publication journal or existing PR receipt BEFORE committing or pushing — identically whether `--pr <number>` was supplied or omitted:
   - If a pending journal exists, verifies local `HEAD`, worktree cleanliness, and `origin/<branch>` against the saved SHA, recovers the single matching PR (or resumes `gh pr create` when none was created) at that saved SHA with zero additional pushes even if `<target>` has since advanced, and refuses ambiguous or conflicting PR history without mutating the remote ref.
   - For explicit `--pr`/`pr_number` without a pending journal, checks any existing receipt binding and acquires/updates the PR receipt atomically under an exclusive lock so two checkouts racing on the same PR cannot both win or overwrite `worktree_root`.
   - For an unbound branch with existing PR history and no pending journal, refuses with zero writes and lists every conflicting PR number.
4. Checks, before committing or pushing, what needs nothing from the push, so a problem stops the run with zero commits and zero pushes:
   - Every issue in `issues_advanced` and `issues_closed` has the Schedule row `finish` will update, found as step 3 of [What `finish` does](#what-finish-does) says, and the row links the branch, or the PR when one exists. An advanced issue must still be open.
   - For an open PR being updated, the live description and `closingIssuesReferences` are ready, as step 11 checks them, and no review thread is unresolved.
5. Verifies the prepared index and working tree without calling `git add`:
   - Uses NUL-delimited Git output (`-z` with `-c core.quotePath=false`), `--literal-pathspecs`, `--full-tree`, and blob OIDs (`git cat-file blob <oid>`) so non-ASCII filenames (such as `café-731.md`) and pathspec metacharacters (such as `docs/[slug].md`) are verified literally.
   - Every manifest entry must match both disk bytes and the stage-0 index blob (or be absent from both disk and index for `"delete": true`). Any partially staged file, unstaged edit, unexpected staged path, or unexpected untracked file stops before altering the index, preserving staged-only work.
   - A declared symbolic link is staged as a link (mode `120000`) and read without following it (#681). Where Git checked a link out as a plain file holding the path it points to, as it does when `core.symlinks` is false (the usual case on Windows), the file passes the same check, and `publish` warns, naming each such link. Git still publishes it as a link.
6. For any new delivery (not an already-pushed clean retry or pending-journal recovery), requires the topic branch to already contain freshly fetched `origin/<target>` (`git merge-base --is-ancestor`). If behind, `publish` refuses with zero local or remote changes and instructs the Owner to merge `<target>` and review the resulting candidate.
7. When changes are staged, commits them with `git commit`, which runs the repository's hooks, and refuses with zero pushes when a hook changed the committed tree. With nothing staged, as on a retry after the commit was made, it commits nothing and verifies the existing commit in the next step.
8. Verifies the actual committed tree and actual recorded commit message after hooks run (refusing any hook that altered reviewed bytes, added files, or injected an unauthorized issue-closing directive such as `Fixes #644`), reconfirms `<target>` is still integrated, rechecks every effective push URL, and pushes ONLY the verified branch OID with `--no-follow-tags` (`git push --no-follow-tags origin <oid>:refs/heads/<branch>`) so local tags are never leaked even when `push.followTags=true`.
9. Verifies `git ls-remote --heads origin refs/heads/<branch>` equals the pushed OID. On a first publication, writes a pending journal outside the worktree before calling `gh pr create`. Verifies the live PR is `OPEN` at that exact `headRefOid`, atomically writes the publication receipt outside every worktree, and removes the pending journal.
10. Enforces **one hard 30-minute deadline (`<= 1800s`)** across CI polling and all final PR, thread, and recheck reads (environment timing overrides may only shorten it; values `> 1800` are refused). Before the first read of the checks, checks the live PR description, `closingIssuesReferences`, and review threads, and refuses with `NotMergeable` at once when the PR conflicts with `<target>`, so a problem that needs nothing from CI stops the run in seconds. Reads the checks the rules active on `<target>` require (`repos/<repo>/rules/branches/<target>`), then polls `repos/<repo>/commits/<sha>/check-runs?filter=latest` and `repos/<repo>/commits/<sha>/status` for the exact pushed SHA. Waits while no check has reported, while a check is unfinished, or while a required check has not reported, and refuses with `ChecksFailed` as soon as a finished check did not pass. A check run passes when it concludes `success`, `neutral`, or `skipped`; a commit status passes when its state is `success`. The receipt records every check that passed in `ci_checks`.
11. After the wait, checks the live PR description read-only again — verifying an affirmative AI assistance disclosure outside code blocks, actual trailing `Signed-off-by:` and `Assisted-by:` trailers parsed by Git (`git interpret-trailers --parse --unfold`), textual closing directives, and GitHub's server-reported `closingIssuesReferences` — along with mergeability and resolved review threads. Right before reporting Ready, reads the checks and the live PR head again under the same deadline and refuses with `ChecksNotEstablished` when the checks changed. On a failed CI refresh of an already-verified SHA, preserves the prior successful `ci_verified` binding and records the failed refresh separately.

### What `finish` does

1. Requires `--pr <number>` (never guesses from branch name) and loads the external publication receipt (`$XDG_STATE_HOME/noblefactor-engprod/git-deliver-pr/`, defaulting to `~/.local/state/noblefactor-engprod/git-deliver-pr/` on macOS, Linux, and Windows via `devlore-cli/pkg/xdg`), verifying its physical path outside every registered worktree and the common Git directory, and verifying every effective `origin` URL.
2. Before its first GitHub write or any cleanup, verifies the expected repository, topic worktree root, local branch, exact PR number, base branch, a successful empty `git status --porcelain=v1 --untracked-files=all` read, three-way SHA equality (`local HEAD == published_head_sha == GitHub merged headRefOid`), that every check on that exact recorded merged head passed (read again from GitHub, with the checks the target's branch rules require, when `publish` was interrupted or a CI refresh failed), and that `mergeCommit.oid` landed on freshly fetched `origin/<target>` with actual trailing `Signed-off-by:` and `Assisted-by:` trailers parsed by Git (`git log --max-count=1 --format=%(trailers:only,unfold)` plus fenced-block guard). If any check fails, `finish` stops with zero GitHub writes and zero cleanup.
3. Finds the Schedule row of every issue in `issues_advanced` and `issues_closed` before its first GitHub write: the issue's row on the project `--schedule-project <title>` names, when it has one there, or else its one row on a project titled `Schedule: …`. It stops with zero GitHub writes when an issue has no such row, has rows on more than one such project, or has a row whose Worktree link is neither the branch nor the pull request (`StepMoved`), or when an advanced issue is already closed. `publish` makes the same checks before its push.
4. Computes `## Time` from GitHub timestamps and writes it to a **command-owned PR comment** delimited by `<!-- pr-script:time:begin -->` ... `<!-- pr-script:time:end -->` with its SHA-256 integrity marker — never modifying the PR description body (so concurrent Owner edits to the PR description are never overwritten), skipping with zero writes on identical retries, refusing tampered or duplicate timing comments, and reading the comment back to verify exact bytes.
5. Posts the merge comment, closes each issue in `issues_closed`, and updates the Schedule row of each issue in `issues_advanced` and `issues_closed`, in the issue's own repository and on the project its row was found on, reading every record back. An issue in another repository gets the comment `Merged in <owner>/<repo>#<n> as ...`, naming the pull request with its repository. It then persists verified merge evidence (`github_recorded`, `trailers_verified`, `merge_commit_oid`, `merged_at`, `main_worktree`) to the external receipt before removing the topic worktree or deleting any branch.
6. Rechecks the topic checkout and clean status right before cleanup, persists `remote_branch_delete_attempted` on the external receipt before sending a single leased delete (`git push --no-follow-tags --force-with-lease=refs/heads/<branch>:<sha> origin :refs/heads/<branch>`), confirms absence via readback, and checkpoints `remote_branch_deleted` on the receipt. On a retry after a lost acknowledgment or failed readback, an absent remote ref completes the checkpoint with zero further pushes, while any present remote ref is preserved with zero further delete pushes for Owner inspection; post-checkpoint exit-75 retries preserve any recreated remote branch at either the same SHA or a newer SHA.
7. Switches to the main worktree, calls `git close-branch --local-only --branch <branch> --target <target>` (so a remote branch recreated after cleanup is never deleted without a lease), fetches `origin/<target>` explicitly, fast-forwards only if behind, and requires canonical `<target>` `HEAD` to equal the freshly fetched `origin/<target>` tip before marking `finished_at`. If canonical sync exits `75` or canonical `<target>` is ahead/diverged, `finished_at` stays unset until the Owner reconciles the main worktree and re-runs `git deliver-pr finish --pr <number>` from that surviving main worktree with zero repeated GitHub writes.

<a id="rules"></a>

<a id="4-rules"></a>

## 4. Delivery requirements

The rule numbers are stable references used across the handbook and plans.

1. **Prepare and stage declared manifest files only, then verify the actual commit.** `publish` never runs `git add`. Every staged path and blob must match `delivery.json` (including explicit deletions; rename detection disabled) using literal NUL-delimited Git paths, the committed tree must equal the verified staged tree after the hooks run, and every newly outgoing commit reachable from `HEAD` (excluding history already reachable from the pinned PR head or `origin/<target>`) as well as the final commit tree (permitting unchanged files inherited at target-integration merges) and post-hook commit messages are verified before pushing only the intended branch OID with `--no-follow-tags`.
2. **Disclose assistance and check the live PR description and linked issues.** Follow the [PR disclosure requirements](../engineering/procedures/pull-request.md#review-boundary). State affirmative AI assistance outside code blocks in `pr_body`; `git deliver-pr` appends `Closes #<n>.` lines for `issues_closed`, `Signed-off-by:` from `git config`, and `Assisted-by:` from `assisting_agent` when creating a PR, validates generated text and actual post-hook commit messages for unintended issue-closing directives, and checks the live PR description (requiring both Git-parsed trailing `Signed-off-by:` and `Assisted-by:` trailers) and GitHub `closingIssuesReferences` read-only before reporting Ready. Branch commits carry no trailers. We add both lines to the commit message when we complete the merge, whatever the merge type, and `finish` verifies actual trailing trailers on `mergeCommit.oid` via Git before the first GitHub write or worktree removal.
3. **Preserve literal messages.** `delivery.json` holds literal commit and PR text, and `git deliver-pr` passes commit messages, PR bodies, comment payloads, and GraphQL queries through UTF-8 files without shell interpolation.
4. **Bind delivery atomically and wait for every check.** `publish` verifies every effective `origin` fetch and push URL, rejects identical source and target refs, stores receipts physically outside every registered worktree and the common Git directory, acquires first PR receipt bindings atomically, pushes by immutable OID with `--no-follow-tags`, and waits until every check GitHub reports on the exact pushed SHA has finished and passed and every check the target's branch rules require is among them, under one hard 30-minute deadline (`<= 1800s`) covering CI polling, final reads, and receipt persistence, reading the checks again right before Ready. Prior successful CI verification stays bound to its SHA and checks while failed refreshes are recorded separately, and `finish` can establish from GitHub that the checks on the exact recorded merged head passed when interrupted.
5. **Check readiness, then stop.** `publish` makes the checks that need nothing from the push before it commits, and the ones that need nothing from CI before it waits for CI. It verifies live PR description and `closingIssuesReferences` (read-only), merge state, review decision, resolved review threads, and a final read of the checks and the PR head under one hard deadline, then stops for the Owner to review and merge in GitHub. A PR waiting solely for the Owner's review can be reported ready for that review. Administrative bypass requires separate explicit Owner approval.
6. **Verify the checkout before writes and before cleanup, delete the remote ref with a lease, and keep cleanup recoverable.** Before `finish`'s first GitHub write and again immediately before cleanup, verify expected repository, worktree root, local branch, PR number, base branch, three-way SHA match (`published_head_sha == local HEAD == merged headRefOid`), and a successful empty `git status --porcelain=v1 --untracked-files=all`. Verify landed merge commit ancestry and trailers before the first GitHub write, persist verified merge evidence before worktree removal, persist remote delete intent before sending a single `--force-with-lease` delete and checkpoint completion before calling `git close-branch --local-only --branch <branch> --target <target>` from the main worktree, and require canonical `<target>` `HEAD` to equal freshly fetched `origin/<target>` before recording `finished_at`.
7. **Respect the worktree boundary.** One active PR belongs to a worktree. Never suppress lookup failures, never guess a PR number when prior history exists, never overwrite another checkout's PR binding (even under concurrent publication), and never touch another worker's worktree or PR.
8. **Keep merge with the Owner.** `git deliver-pr` never merges or prints a merge command. Only the Owner merges in GitHub; `finish` runs only after that merge lands.
9. **Provide a report when asked.** An end-of-PR schedule report is printed only when requested and scoped to the served work.
10. **Leave no staged, unstaged, or untracked work overlooked.** Both `publish` and `finish` require a successful `git status --porcelain=v1 --untracked-files=all` read so config-hidden untracked files and unstaged changes cannot slip past. Partially staged files retain their original staged blob OID on refusal.
11. **Record time in a command-owned PR comment.** `finish` computes `## Time` from GitHub timestamps and writes/reads back a single delimited command-owned PR comment, skipping identical retries with zero writes and never editing the PR description body.
12. **Integrate before running `publish`, never rebase, and confirm exact sync.** Integrate `origin/<target>` during preparation before staging and reviewing the candidate; `publish` refuses a behind-target branch rather than merging silently (except already-pushed retries, which remain bound to their saved SHA). `finish` confirms canonical `<target>` `HEAD` equals the freshly fetched `origin/<target>` tip.
13. **Record progress as it happens.** Link plans after pushing the branch, and let `finish` record the merged commit and Schedule row and persist verified merge evidence before removing the worktree.

<a id="on-windows-powershell"></a>

<a id="5-on-windows-powershell"></a>

## 5. Calling from Bash, Zsh, and PowerShell (including Windows)

There is no separate Windows template or per-PR `.ps1` script. Run the same installed command from Bash, Zsh, or PowerShell on macOS, Linux, and Windows:

```powershell
git deliver-pr publish --manifest C:/Users/<you>/Workspace/<org>/<clone>.<n>-<name>.delivery.json --verbose
git deliver-pr finish --pr <number> --verbose
```

With `~/.local/bin` and Git for Windows' `Git/cmd/git.exe` on `PATH`, Git launches `git-deliver-pr.exe` directly with no shell or PowerShell wrapper. Runtime prerequisites still apply to invoked tools: `finish` delegates local cleanup to the sibling Bash helper `git-close-branch` (requiring Bash / Git Bash). Where Git checks symbolic links out as plain files, `publish` accepts them and warns, as step 5 of [What `publish` does](#what-publish-does) says.
