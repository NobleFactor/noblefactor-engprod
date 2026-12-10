---
title: "PR delivery with git deliver-pr"
description: "Owner workflow, prepared delivery contract, data-only manifest, the checks a delivery relies on, and rules for git deliver-pr"
type: Process
audience: Engineers, agents
status: Draft
created: 2026-03-16
updated: 2026-12-09
---

<a id="pr-script-template"></a>

# PR delivery with `git deliver-pr`

[Up: Engineering documentation](../index.md)

Pull request delivery uses one installed command, `git deliver-pr` (built from `cmd/git-deliver-pr` into `Home/common.<OS>.<arch>/.local/bin/git-deliver-pr`), alongside `git open-branch` and `git close-branch`. Agents do not generate executable Bash or PowerShell delivery scripts. Instead, preparation produces a fully integrated, staged candidate and a data-only JSON manifest outside the worktree, and the Owner reviews that exact candidate before running `git deliver-pr`. Follow the [PR procedure](../engineering/procedures/pull-request.md) for authority, review, merge, disclosure, and completion.

The Owner runs two commands from inside the worktree (from the root or any subdirectory):

```text
git deliver-pr publish --manifest <delivery.json>
git deliver-pr finish --pr <number> --schedule-project <title>
```

Both commands run from the same compiled Go binary whether called from Bash, Zsh, or PowerShell on macOS, Linux, or Windows. Only the Owner merges in GitHub; `git deliver-pr` never merges and never prints a merge command. Plan approval does not authorize an agent to run `git deliver-pr`.

<a id="the-pre-flight-command-is-discovered-not-remembered"></a>

<a id="1-the-pre-flight-command-is-discovered-not-remembered"></a>

<a id="the-checks-a-delivery-relies-on"></a>

## 1. The checks a delivery relies on

`git deliver-pr` reads no configuration of its own. It checks a delivery against the repository and GitHub as they stand, and the manifest cannot change what it checks.

- **Before the commit, the hooks Git runs.** `publish` commits with `git commit`, which runs the pre-commit hooks Git is configured to run for the repository, and never passes `--no-verify`. `publish` runs no check of its own. A hook that fails stops the delivery before anything is pushed (`CommandFailed`), and a hook that changes the committed tree is refused (`FinalDeliveryMismatch`), because the tree that would be pushed is no longer the one reviewed. The checks a repository wants run before every commit belong in its hooks, and the preparer runs the repository's checks during preparation in any case.
- **Before Ready, every workflow the pull request ran.** `publish` reads the GitHub Actions runs on the pushed head (`repos/<repo>/actions/runs?head_sha=<sha>`) and counts every run that the `pull_request` event started for this pull request, branch and target. The latest run of each workflow must have completed, and every job in its latest attempt must have succeeded or been skipped. Nothing names the workflows: a workflow added under `.github/workflows/` counts on the next pull request it runs on, and runs of other events (such as `push`) on the same commit do not count.
- **The checks the target's rules require.** `publish` reads the rules active on the target branch (`repos/<repo>/rules/branches/<target>`), and the jobs that passed must include every status check those rules require. A required check that no run has reported keeps `publish` waiting; when the deadline passes it refuses with `ChecksNotEstablished`, naming the check.
- **Where `finish` records the merge.** `finish --schedule-project <title>` names the Schedule project whose rows it records, for example `Schedule: engprod`. The title comes from the command line on every `finish`, because the pull requests of one repository serve more than one Schedule.

A failed run or job refuses at once with `ChecksFailed`. `finish` certifies the merged head by the same rule in one pass, whatever `publish` recorded, and refuses with zero GitHub writes when it cannot.

### Retries

A retry that finds the delivery commit already made (after an interrupted run, or a commit made during preparation) makes no new commit, so no hook runs. `publish` pushes that commit only when its tree matches the manifest exactly and every newly outgoing commit stays within the manifest's paths, and CI checks it before Ready like any other.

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

The manifest contains data only. `git deliver-pr` rejects any unknown key, so no executable command, workflow, check name, or other setting can be supplied through the manifest. Every declared file carries its exact lowercase 64-character SHA-256 byte digest (or `"delete": true` for removed files). If even one byte differs between disk, the staged index blob, and the manifest, `publish` refuses before altering the index, committing, or touching GitHub.

```json
{
  "schema_version": 1,
  "repository": "NobleFactor/noblefactor-engprod",
  "issue": 644,
  "branch": "doc/644-design-control-plane",
  "target": "develop",
  "pr_number": 656,
  "assisting_agent": "Antigravity",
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
- `branch` and `target`: expected local branch and base branch. Identical source and target refs are refused.
- `pr_number`: optional positive integer (or `null` for a first publication). Pass `--pr <number>` on the command line or set `pr_number` in the manifest when updating an existing open PR such as `#656`. If both are given, they must match.
- `assisting_agent`: submitting agent name (for example, `Antigravity`, `Codex`, or `Claude Code`).
- `commit_message`: literal commit message for the branch commit; must not contain `Signed-off-by:` or `Assisted-by:` trailers and must not contain issue-closing directives for issues outside `issues_closed`.
- `pr_title`: single-line pull request title; must not contain issue-closing directives for issues outside `issues_closed`.
- `pr_body`: pull request description containing an affirmative AI assistance disclosure outside code blocks (`Written with AI assistance.`). Do not hardcode `Signed-off-by:` or `Assisted-by:` trailers outside code blocks, and do not include closing directives for issues outside `issues_closed`. When creating a new PR, `git deliver-pr` appends a `Closes #<n>.` line for each issue in `issues_closed` in `repository` and a `Closes <owner>/<repo>#<n>.` line for each in another repository, plus `Signed-off-by:` from `git config` and `Assisted-by:` from `assisting_agent`, and checks the rendered text against the same readiness rules.
- `issues_advanced` and `issues_closed`: disjoint arrays whose entries are positive integers, naming issues in `repository`, or strings `"<owner>/<repo>#<number>"`, naming issues in any repository; a string naming `repository` itself is the same issue as its number. Advanced issues stay `OPEN` (`In progress`) after merge; closed issues receive closing keywords and become `CLOSED` (`Closed`).
- `files`: non-empty list of repository-relative POSIX paths (no `..`, no `.git/`, no duplicates), each with either `"sha256"` (exact raw-byte SHA-256 digest) or `"delete": true`.

### What `publish` does

1. Resolves caller-supplied paths (`--manifest`, `GIT_DELIVER_PR_STATE_DIR`) against the caller's directory, validates the manifest schema and disposition rules, changes to the verified worktree root, checks the branch, every effective `origin` fetch and push URL (`--all` and `--push --all`), non-identical source and target refs, and verifies that external state resolves physically outside **every registered worktree** (`git worktree list --porcelain -z`) and the shared common Git directory (`--git-common-dir`), checking symlinks, dangling links, and case aliases.
2. Fetches `origin/<target>` (read-only on the local branch) and reads the status checks that the rules active on `<target>` require (`repos/<repo>/rules/branches/<target>`).
3. Reconciles any pending first-publication journal or existing PR receipt BEFORE committing or pushing — identically whether `--pr <number>` was supplied or omitted:
   - If a pending journal exists, verifies local `HEAD`, worktree cleanliness, and `origin/<branch>` against the saved SHA, recovers the single matching PR (or resumes `gh pr create` when none was created) at that saved SHA with zero additional pushes even if `<target>` has since advanced, and refuses ambiguous or conflicting PR history without mutating the remote ref.
   - For explicit `--pr`/`pr_number` without a pending journal, checks any existing receipt binding and acquires/updates the PR receipt atomically under an exclusive lock so two checkouts racing on the same PR cannot both win or overwrite `worktree_root`.
   - For an unbound branch with existing PR history and no pending journal, refuses with zero writes and lists every conflicting PR number.
4. Verifies the prepared index and working tree without calling `git add`:
   - Uses NUL-delimited Git output (`-z` with `-c core.quotePath=false`), `--literal-pathspecs`, `--full-tree`, and blob OIDs (`git cat-file blob <oid>`) so non-ASCII filenames (such as `café-731.md`) and pathspec metacharacters (such as `docs/[slug].md`) are verified literally.
   - Every manifest entry must match both disk bytes and the stage-0 index blob (or be absent from both disk and index for `"delete": true`). Any partially staged file, unstaged edit, unexpected staged path, or unexpected untracked file stops before altering the index, preserving staged-only work.
5. For any new delivery (not an already-pushed clean retry or pending-journal recovery), requires the topic branch to already contain freshly fetched `origin/<target>` (`git merge-base --is-ancestor`). If behind, `publish` refuses with zero local or remote changes and instructs the Owner to merge `<target>` and review the resulting candidate.
6. Commits the staged candidate with `git commit`, which runs the pre-commit hooks Git is configured to run (never `--no-verify`): a failing hook stops the delivery with nothing pushed, and a hook that changes the committed tree is refused. When the delivery commit already exists, makes no commit and runs no hook.
7. Verifies the actual committed tree and actual recorded commit message after hooks run (refusing any hook that altered reviewed bytes, added files, or injected an unauthorized issue-closing directive such as `Fixes #644`), reconfirms `<target>` is still integrated, rechecks every effective push URL, and pushes ONLY the verified branch OID with `--no-follow-tags` (`git push --no-follow-tags origin <oid>:refs/heads/<branch>`) so local tags are never leaked even when `push.followTags=true`.
8. Verifies `git ls-remote --heads origin refs/heads/<branch>` equals the pushed OID. On a first publication, writes a pending journal outside the worktree before calling `gh pr create`. Verifies the live PR is `OPEN` at that exact `headRefOid`, atomically writes the publication receipt outside every worktree, and removes the pending journal.
9. Enforces **one hard 30-minute deadline (`<= 1800s`)** across CI polling and all final PR, thread, and recheck reads (environment timing overrides may only shorten it; values `> 1800` are refused). Polls `repos/<repo>/actions/runs?head_sha=<sha>&per_page=100` and `repos/<repo>/actions/runs/<run_id>/attempts/<attempt>/jobs?per_page=100`, binding readiness strictly to the intended PR, branch, target, and exact pushed SHA. Every workflow whose run the `pull_request` event started for the PR at that SHA counts. For each, certifies its latest run and attempt with every job succeeded or skipped (preserving successful failed-jobs-only reruns where carried-over jobs belong to the same `run_id` and `1 <= run_attempt <= selectedAttempt`, while refusing mixed runs, other PRs on the same SHA, queued reruns, and competing runs with equal or missing `run_started_at`), and requires the jobs that passed to include every check the target's rules require. Waits while any run or job is unfinished or a required check is unreported, refuses at once with `ChecksFailed` on a failed run or job, and refuses with `ChecksNotEstablished` when the deadline passes.
10. Checks the live PR description read-only — verifying an affirmative AI assistance disclosure outside code blocks, actual trailing `Signed-off-by:` and `Assisted-by:` trailers parsed by Git (`git interpret-trailers --parse --unfold`), textual closing directives, and GitHub's server-reported `closingIssuesReferences` — along with mergeability and resolved review threads. Right before reporting Ready, reconfirms under the same deadline that the certified runs are still the latest runs of every workflow on the head, and the live PR head. On a failed CI refresh of an already-verified head, preserves the prior successful `ci_verified` binding and its runs, and records the failed refresh separately.

### What `finish` does

1. Requires `--pr <number>` (never guesses from branch name) and `--schedule-project <title>`, refusing before it reads anything without either, and loads the external publication receipt (`$XDG_STATE_HOME/noblefactor-engprod/git-deliver-pr/`, defaulting to `~/.local/state/noblefactor-engprod/git-deliver-pr/` on macOS, Linux, and Windows via `devlore-cli/pkg/xdg`), verifying its physical path outside every registered worktree and the common Git directory, and verifying every effective `origin` URL.
2. Before its first GitHub write or any cleanup, verifies the expected repository, topic worktree root, local branch, exact PR number, base branch, a successful empty `git status --porcelain=v1 --untracked-files=all` read, three-way SHA equality (`local HEAD == published_head_sha == GitHub merged headRefOid`), passing CI for that exact recorded merged head by the rule `publish` applies (every workflow run the pull request's `pull_request` event started at that head passed, and its jobs include every check the target's rules require), certified in one pass whatever `publish` recorded, and that `mergeCommit.oid` landed on freshly fetched `origin/<target>` with actual trailing `Signed-off-by:` and `Assisted-by:` trailers parsed by Git (`git log --max-count=1 --format=%(trailers:only,unfold)` plus fenced-block guard). If any check fails, `finish` stops with zero GitHub writes and zero cleanup.
3. Finds the Schedule row of every issue in `issues_advanced` and `issues_closed` before its first GitHub write: the issue's row on the project `--schedule-project` names when it has one, or else its one row on a project titled `Schedule: …`. It stops with zero GitHub writes when an issue has no such row, has rows on more than one such project, or has a row whose Worktree link is neither the branch nor the pull request (`StepMoved`), or when an advanced issue is already closed.
4. Computes `## Time` from GitHub timestamps and writes it to a **command-owned PR comment** delimited by `<!-- pr-script:time:begin -->` ... `<!-- pr-script:time:end -->` with its SHA-256 integrity marker — never modifying the PR description body (so concurrent Owner edits to the PR description are never overwritten), skipping with zero writes on identical retries, refusing tampered or duplicate timing comments, and reading the comment back to verify exact bytes.
5. Posts the merge comment, closes each issue in `issues_closed`, and updates the Schedule row of each issue in `issues_advanced` and `issues_closed`, in the issue's own repository and on the project its row was found on, reading every record back. An issue in another repository gets the comment `Merged in <owner>/<repo>#<n> as ...`, naming the pull request with its repository. It then persists verified merge evidence (`github_recorded`, `trailers_verified`, `merge_commit_oid`, `merged_at`, `main_worktree`) to the external receipt before removing the topic worktree or deleting any branch.
6. Rechecks the topic checkout and clean status right before cleanup, persists `remote_branch_delete_attempted` on the external receipt before sending a single leased delete (`git push --no-follow-tags --force-with-lease=refs/heads/<branch>:<sha> origin :refs/heads/<branch>`), confirms absence via readback, and checkpoints `remote_branch_deleted` on the receipt. On a retry after a lost acknowledgment or failed readback, an absent remote ref completes the checkpoint with zero further pushes, while any present remote ref is preserved with zero further delete pushes for Owner inspection; post-checkpoint exit-75 retries preserve any recreated remote branch at either the same SHA or a newer SHA.
7. Switches to the main worktree, calls `git close-branch --local-only --branch <branch> --target <target>` (so a remote branch recreated after cleanup is never deleted without a lease), fetches `origin/<target>` explicitly, fast-forwards only if behind, and requires canonical `<target>` `HEAD` to equal the freshly fetched `origin/<target>` tip before marking `finished_at`. If canonical sync exits `75` or canonical `<target>` is ahead/diverged, `finished_at` stays unset until the Owner reconciles the main worktree and re-runs `git deliver-pr finish --pr <number> --schedule-project <title>` from that surviving main worktree with zero repeated GitHub writes.

<a id="rules"></a>

<a id="4-rules"></a>

## 4. Delivery requirements

The rule numbers are stable references used across the handbook and plans.

1. **Prepare and stage declared manifest files only, then verify the actual commit.** `publish` never runs `git add`. Every staged path and blob must match `delivery.json` (including explicit deletions; rename detection disabled) using literal NUL-delimited Git paths, the commit is made by `git commit` with the pre-commit hooks running (never `--no-verify`) and its tree must equal the reviewed staged tree, and every newly outgoing commit reachable from `HEAD` (excluding history already reachable from the pinned PR head or `origin/<target>`) as well as the final commit tree (permitting unchanged files inherited at target-integration merges) and post-hook commit messages are verified before pushing only the intended branch OID with `--no-follow-tags`.
2. **Disclose assistance and check the live PR description and linked issues.** Follow the [PR disclosure requirements](../engineering/procedures/pull-request.md#review-boundary). State affirmative AI assistance outside code blocks in `pr_body`; `git deliver-pr` appends `Closes #<n>.` lines for `issues_closed`, `Signed-off-by:` from `git config`, and `Assisted-by:` from `assisting_agent` when creating a PR, validates generated text and actual post-hook commit messages for unintended issue-closing directives, and checks the live PR description (requiring both Git-parsed trailing `Signed-off-by:` and `Assisted-by:` trailers) and GitHub `closingIssuesReferences` read-only before reporting Ready. Branch commits carry no trailers, and `finish` verifies actual trailing trailers on `mergeCommit.oid` via Git before the first GitHub write or worktree removal.
3. **Preserve literal messages.** `delivery.json` holds literal commit and PR text, and `git deliver-pr` passes commit messages, PR bodies, comment payloads, and GraphQL queries through UTF-8 files without shell interpolation.
4. **Bind delivery atomically and certify every workflow run.** `publish` verifies every effective `origin` fetch and push URL from any subdirectory, rejects identical source and target refs, stores receipts physically outside every registered worktree and the common Git directory, acquires first PR receipt bindings atomically, pushes by immutable OID with `--no-follow-tags`, and certifies the latest run and attempt of every GitHub Actions workflow the pull request's `pull_request` event ran at the exact pushed SHA, every job succeeded or skipped and every check the target's rules require among them, under one hard 30-minute deadline (`<= 1800s`) covering CI polling, final reads, and receipt persistence, reconfirming right before Ready. Prior successful CI verification stays bound to its head and runs while failed refreshes are recorded separately, and `finish` certifies the exact recorded merged head itself.
5. **Check readiness, then stop.** `publish` verifies live PR description and `closingIssuesReferences` (read-only), merge state, review decision, resolved review threads, and final reconfirmation of the certified runs and PR head under one hard deadline, then stops for the Owner to review and merge in GitHub. A PR waiting solely for the Owner's review can be reported ready for that review. Administrative bypass requires separate explicit Owner approval.
6. **Verify the checkout before writes and before cleanup, delete the remote ref with a lease, and keep cleanup recoverable.** Before `finish`'s first GitHub write and again immediately before cleanup, verify expected repository, worktree root, local branch, PR number, base branch, three-way SHA match (`published_head_sha == local HEAD == merged headRefOid`), and a successful empty `git status --porcelain=v1 --untracked-files=all`. Verify landed merge commit ancestry and trailers before the first GitHub write, persist verified merge evidence before worktree removal, persist remote delete intent before sending a single `--force-with-lease` delete and checkpoint completion before calling `git close-branch --local-only --branch <branch> --target <target>` from the main worktree, and require canonical `<target>` `HEAD` to equal freshly fetched `origin/<target>` before recording `finished_at`.
7. **Respect the worktree boundary.** One active PR belongs to a worktree. Never suppress lookup failures, never guess a PR number when prior history exists, never overwrite another checkout's PR binding (even under concurrent publication), and never touch another worker's worktree or PR.
8. **Keep merge with the Owner.** `git deliver-pr` never merges or prints a merge command. Only the Owner merges in GitHub; `finish` runs only after that merge lands.
9. **Provide a report when asked.** An end-of-PR schedule report is printed only when requested and scoped to the served work.
10. **Leave no staged, unstaged, or untracked work overlooked.** Both `publish` and `finish` require a successful `git status --porcelain=v1 --untracked-files=all` read so config-hidden untracked files and unstaged changes cannot slip past. Partially staged files retain their original staged blob OID on refusal.
11. **Record time in a command-owned PR comment.** `finish` computes `## Time` from GitHub timestamps and writes/reads back a single delimited command-owned PR comment, skipping identical retries with zero writes and never editing the PR description body.
12. **Integrate before running `publish`, never rebase, and confirm exact sync.** Integrate `origin/<target>` during preparation before staging and reviewing the candidate; `publish` refuses a behind-target branch rather than merging silently (except already-pushed retries, which remain bound to their saved SHA). `finish` confirms canonical `<target>` `HEAD` equals the freshly fetched `origin/<target>` tip.
13. **Record progress as it happens.** Link plans after pushing the branch, and let `finish` record the squash commit and Schedule row and persist verified merge evidence before removing the worktree.

<a id="on-windows-powershell"></a>

<a id="5-on-windows-powershell"></a>

## 5. Calling from Bash, Zsh, and PowerShell (including Windows)

There is no separate Windows template or per-PR `.ps1` script. Run the same installed command from Bash, Zsh, or PowerShell on macOS, Linux, and Windows:

```powershell
git deliver-pr publish --manifest C:/Users/<you>/Workspace/<org>/<clone>.<n>-<name>.delivery.json --verbose
git deliver-pr finish --pr <number> --schedule-project <title> --verbose
```

With `~/.local/bin` and Git for Windows' `Git/cmd/git.exe` on `PATH`, Git launches `git-deliver-pr.exe` directly with no shell or PowerShell wrapper. Runtime prerequisites still apply to invoked tools: `finish` delegates local cleanup to the sibling Bash helper `git-close-branch` (requiring Bash / Git Bash), and the pre-commit hooks `git commit` runs need the tools they call on `PATH`.
