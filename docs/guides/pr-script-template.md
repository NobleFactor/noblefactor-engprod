---
title: "PR delivery with git deliver-pr"
description: "Owner workflow, prepared delivery contract, data-only manifest, repository policy, and rules for git deliver-pr"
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
git deliver-pr finish --pr <number>
```

Both commands run from the same compiled Go binary whether called from Bash, Zsh, or PowerShell on macOS, Linux, or Windows. Only the Owner merges in GitHub; `git deliver-pr` never merges and never prints a merge command. Plan approval does not authorize an agent to run `git deliver-pr`.

<a id="the-pre-flight-command-is-discovered-not-remembered"></a>

<a id="1-the-pre-flight-command-is-discovered-not-remembered"></a>

## 1. Repository delivery policy

The pre-commit gate command, GitHub Actions workflow path, and required CI job names live in `.github/delivery-policy.json` inside each repository, never in an agent-supplied manifest. That policy file is reviewed and tracked with the repository, right beside its CI workflows.

`git deliver-pr publish` always loads the active policy from the Owner-approved revision on `origin/<target>` (`<target-tip>:.github/delivery-policy.json`) via a literal repository-root lookup (`--full-tree`), never from the local worktree. Running from a subdirectory such as `docs/` selects the exact same policy and executes repository checks and the gate from the verified worktree root. If a branch proposes a policy change — including reducing the gate, changing the workflow, or dropping a required CI job — that PR still faces the previously approved checks on `origin/<target>` until the Owner merges the change.

### Establishing the initial policy

When a repository does not yet have `.github/delivery-policy.json` on `origin/<target>`, `publish` refuses to trust an unapproved policy sitting inside the worktree. The Owner establishes the initial policy in either of two ways:

1. Land the reviewed `.github/delivery-policy.json` directly on `<target>` first so `origin/<target>` carries the approved baseline.
2. Copy the Owner-reviewed policy file to a path outside every registered worktree and the common Git directory (for example, `~/Workspace/<org>/<repo>.delivery-policy.json`) and pass it explicitly once:

```text
git deliver-pr publish --manifest <delivery.json> --bootstrap-policy <policy.json>
```

`--bootstrap-policy` is accepted only when `origin/<target>` has no `.github/delivery-policy.json` yet, and its path must resolve physically outside every registered worktree and the common Git directory. Once `origin/<target>` contains `.github/delivery-policy.json`, passing `--bootstrap-policy` is refused from any directory.

Example `.github/delivery-policy.json` for `NobleFactor/noblefactor-engprod`:

```json
{
  "schema_version": 1,
  "repository": "NobleFactor/noblefactor-engprod",
  "default_target": "develop",
  "schedule_project": "Schedule: engprod",
  "workflow": ".github/workflows/ci.yaml",
  "gate": {
    "unix": ["make", "check"],
    "windows": ["pwsh", "-NoProfile", "-NonInteractive", "-File", "./bin/Test-Here.ps1"]
  },
  "required_checks": [
    "quality-gate",
    "test-macos",
    "test-windows (windows-11-arm)",
    "test-windows (windows-2025)"
  ]
}
```

Other repositories define their own `.github/delivery-policy.json` with their own `workflow` path (`.github/workflows/<name>.yaml` or `.yml`), `gate` argv (a single string array or a `{ "unix": [...], "windows": [...] }` map), and `required_checks` list. `git deliver-pr` executes the gate argv directly without a shell and refuses any missing, malformed, or empty policy.

A repository whose target branch requires checks from more than one workflow names them all in a `workflows` list in place of `workflow` and `required_checks`, each entry with its own `workflow` path and `required_checks`. A policy declares one form or the other, never both, and no workflow path or check name appears twice. The workflow part of such a policy:

```json
{
  "workflows": [
    { "workflow": ".github/workflows/ci.yaml", "required_checks": ["quality-gate", "test (linux-amd64)"] },
    { "workflow": ".github/workflows/installers.yaml", "required_checks": ["install.sh (darwin-arm64)"] }
  ]
}
```

`publish` certifies a passing run of every workflow the policy names before it reports Ready, and the receipt records each run in `ci_runs`. Before it runs the gate, `publish` reads the rules active on the target branch (`repos/<repo>/rules/branches/<target>`) and refuses with `PolicyBehindBranchRules` when they require a status check the policy does not name, so that it never reports Ready while a required check it did not certify is still running or has failed.

### Clean retry and durable gate receipts (#654)

When `publish` runs the approved gate and re-verifies the index and worktree against the manifest, it saves an external gate-pass receipt keyed to the exact Git tree OID, repository, worktree root, policy digest, and gate argv (`gate-passes/<repo-slug>/<tree-oid>.json`). On a clean retry for that exact tree under the same approved policy, `publish` skips re-running the gate and commit. A clean index alone without durable gate-pass evidence never skips the gate or authorizes unpublished commits.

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

The manifest contains data only. `git deliver-pr` rejects any unknown key, so no executable command, gate override, workflow override, or check-name override can be supplied through the manifest. Every declared file carries its exact lowercase 64-character SHA-256 byte digest (or `"delete": true` for removed files). If even one byte differs between disk, the staged index blob, and the manifest, `publish` refuses before altering the index, running the gate, committing, or touching GitHub.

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
- `repository`: `<owner>/<repo>`, checked against every effective `origin` fetch and push URL and the approved policy on `origin/<target>`.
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

1. Resolves caller-supplied paths (`--manifest`, `--bootstrap-policy`, `GIT_DELIVER_PR_STATE_DIR`) against the caller's directory, validates the manifest schema and disposition rules, changes to the verified worktree root, checks the branch, every effective `origin` fetch and push URL (`--all` and `--push --all`), non-identical source and target refs, and verifies that external state resolves physically outside **every registered worktree** (`git worktree list --porcelain -z`) and the shared common Git directory (`--git-common-dir`), checking symlinks, dangling links, and case aliases.
2. Fetches `origin/<target>` (read-only on the local branch) and loads the active policy from `origin/<target>:.github/delivery-policy.json` via `--literal-pathspecs ls-tree -z --full-tree` and `cat-file blob` (or an external `--bootstrap-policy` only when `origin/<target>` has none yet). It then reads the rules active on `<target>` and refuses, before any gate run, commit, or push, a policy that lacks a status check those rules require.
3. Reconciles any pending first-publication journal or existing PR receipt BEFORE gating, committing, or pushing — identically whether `--pr <number>` was supplied or omitted:
   - If a pending journal exists, verifies local `HEAD`, worktree cleanliness, and `origin/<branch>` against the saved SHA, recovers the single matching PR (or resumes `gh pr create` when none was created) at that saved SHA with zero additional pushes even if `<target>` has since advanced, and refuses ambiguous or conflicting PR history without mutating the remote ref.
   - For explicit `--pr`/`pr_number` without a pending journal, checks any existing receipt binding and acquires/updates the PR receipt atomically under an exclusive lock so two checkouts racing on the same PR cannot both win or overwrite `worktree_root`.
   - For an unbound branch with existing PR history and no pending journal, refuses with zero writes and lists every conflicting PR number.
4. Verifies the prepared index and working tree without calling `git add`:
   - Uses NUL-delimited Git output (`-z` with `-c core.quotePath=false`), `--literal-pathspecs`, `--full-tree`, and blob OIDs (`git cat-file blob <oid>`) so non-ASCII filenames (such as `café-731.md`) and pathspec metacharacters (such as `docs/[slug].md`) are verified literally.
   - Every manifest entry must match both disk bytes and the stage-0 index blob (or be absent from both disk and index for `"delete": true`). Any partially staged file, unstaged edit, unexpected staged path, or unexpected untracked file stops before altering the index, preserving staged-only work.
5. For any new delivery (not an already-pushed clean retry or pending-journal recovery), requires the topic branch to already contain freshly fetched `origin/<target>` (`git merge-base --is-ancestor`). If behind, `publish` refuses with zero local or remote changes and instructs the Owner to merge `<target>` and review the resulting candidate.
6. Runs the approved policy gate from the worktree root when changes are staged or when no durable gate-pass receipt exists for the exact tree under the active policy, then re-verifies the index and worktree after the gate before writing the gate-pass receipt and committing.
7. Verifies the actual committed tree and actual recorded commit message after hooks run (refusing any hook that altered reviewed bytes, added files, or injected an unauthorized issue-closing directive such as `Fixes #644`), reconfirms `<target>` is still integrated, rechecks every effective push URL, and pushes ONLY the verified branch OID with `--no-follow-tags` (`git push --no-follow-tags origin <oid>:refs/heads/<branch>`) so local tags are never leaked even when `push.followTags=true`.
8. Verifies `git ls-remote --heads origin refs/heads/<branch>` equals the pushed OID. On a first publication, writes a pending journal outside the worktree before calling `gh pr create`. Verifies the live PR is `OPEN` at that exact `headRefOid`, atomically writes the publication receipt outside every worktree, and removes the pending journal.
9. Enforces **one hard 30-minute deadline (`<= 1800s`)** across CI polling and all final PR, thread, and recheck reads (environment timing overrides may only shorten it; values `> 1800` are refused). Polls `repos/<repo>/actions/runs?head_sha=<sha>&per_page=100` and `repos/<repo>/actions/runs/<run_id>/attempts/<attempt>/jobs?per_page=100`, binding readiness strictly to the intended PR, approved workflow paths, branch, target, and exact pushed SHA. For each workflow the policy names, certifies one complete successful run and attempt with all of that workflow's required jobs passing (preserving successful failed-jobs-only reruns where carried-over jobs belong to the same `run_id` and `1 <= run_attempt <= selectedAttempt`, while refusing mixed runs, other workflows, other PRs on the same SHA, queued reruns, and competing runs with equal or missing `run_started_at`).
10. Checks the live PR description read-only — verifying an affirmative AI assistance disclosure outside code blocks, actual trailing `Signed-off-by:` and `Assisted-by:` trailers parsed by Git (`git interpret-trailers --parse --unfold`), textual closing directives, and GitHub's server-reported `closingIssuesReferences` — along with mergeability and resolved review threads. Right before reporting Ready, reconfirms the certified workflow run/attempt and live PR head under the same deadline. On a failed CI refresh of an already-verified SHA/policy/workflow, preserves the prior successful `ci_verified` binding and records the failed refresh separately.

### What `finish` does

1. Requires `--pr <number>` (never guesses from branch name) and loads the external publication receipt (`$XDG_STATE_HOME/noblefactor-engprod/git-deliver-pr/`, defaulting to `~/.local/state/noblefactor-engprod/git-deliver-pr/` on macOS, Linux, and Windows via `devlore-cli/pkg/xdg`), verifying its physical path outside every registered worktree and the common Git directory, and verifying every effective `origin` URL.
2. Before its first GitHub write or any cleanup, verifies the expected repository, topic worktree root, local branch, exact PR number, base branch, a successful empty `git status --porcelain=v1 --untracked-files=all` read, three-way SHA equality (`local HEAD == published_head_sha == GitHub merged headRefOid`), authoritative CI for that exact recorded merged head for every workflow the approved policy on `origin/<target>` names, and that `mergeCommit.oid` landed on freshly fetched `origin/<target>` with actual trailing `Signed-off-by:` and `Assisted-by:` trailers parsed by Git (`git log --max-count=1 --format=%(trailers:only,unfold)` plus fenced-block guard). If any check fails, `finish` stops with zero GitHub writes and zero cleanup.
3. Finds the Schedule row of every issue in `issues_advanced` and `issues_closed` before its first GitHub write: the issue's row on the policy's `schedule_project` when it has one, or else its one row on a project titled `Schedule: …`. It stops with zero GitHub writes when an issue has no such row, has rows on more than one such project, or has a row whose Worktree link is neither the branch nor the pull request (`StepMoved`), or when an advanced issue is already closed.
4. Computes `## Time` from GitHub timestamps and writes it to a **command-owned PR comment** delimited by `<!-- pr-script:time:begin -->` ... `<!-- pr-script:time:end -->` with its SHA-256 integrity marker — never modifying the PR description body (so concurrent Owner edits to the PR description are never overwritten), skipping with zero writes on identical retries, refusing tampered or duplicate timing comments, and reading the comment back to verify exact bytes.
5. Posts the merge comment, closes each issue in `issues_closed`, and updates the Schedule row of each issue in `issues_advanced` and `issues_closed`, in the issue's own repository and on the project its row was found on, reading every record back. An issue in another repository gets the comment `Merged in <owner>/<repo>#<n> as ...`, naming the pull request with its repository. It then persists verified merge evidence (`github_recorded`, `trailers_verified`, `merge_commit_oid`, `merged_at`, `main_worktree`) to the external receipt before removing the topic worktree or deleting any branch.
6. Rechecks the topic checkout and clean status right before cleanup, persists `remote_branch_delete_attempted` on the external receipt before sending a single leased delete (`git push --no-follow-tags --force-with-lease=refs/heads/<branch>:<sha> origin :refs/heads/<branch>`), confirms absence via readback, and checkpoints `remote_branch_deleted` on the receipt. On a retry after a lost acknowledgment or failed readback, an absent remote ref completes the checkpoint with zero further pushes, while any present remote ref is preserved with zero further delete pushes for Owner inspection; post-checkpoint exit-75 retries preserve any recreated remote branch at either the same SHA or a newer SHA.
7. Switches to the main worktree, calls `git close-branch --local-only --branch <branch> --target <target>` (so a remote branch recreated after cleanup is never deleted without a lease), fetches `origin/<target>` explicitly, fast-forwards only if behind, and requires canonical `<target>` `HEAD` to equal the freshly fetched `origin/<target>` tip before marking `finished_at`. If canonical sync exits `75` or canonical `<target>` is ahead/diverged, `finished_at` stays unset until the Owner reconciles the main worktree and re-runs `git deliver-pr finish --pr <number>` from that surviving main worktree with zero repeated GitHub writes.

<a id="rules"></a>

<a id="4-rules"></a>

## 4. Delivery requirements

The rule numbers are stable references used across the handbook and plans.

1. **Prepare and stage declared manifest files only, then verify the actual commit.** `publish` never runs `git add`. Every staged path and blob must match `delivery.json` (including explicit deletions; rename detection disabled) using literal NUL-delimited Git paths, the index is re-verified after the gate, and every newly outgoing commit reachable from `HEAD` (excluding history already reachable from the pinned PR head or `origin/<target>`) as well as the final commit tree (permitting unchanged files inherited at target-integration merges) and post-hook commit messages are verified before pushing only the intended branch OID with `--no-follow-tags`.
2. **Disclose assistance and check the live PR description and linked issues.** Follow the [PR disclosure requirements](../engineering/procedures/pull-request.md#review-boundary). State affirmative AI assistance outside code blocks in `pr_body`; `git deliver-pr` appends `Closes #<n>.` lines for `issues_closed`, `Signed-off-by:` from `git config`, and `Assisted-by:` from `assisting_agent` when creating a PR, validates generated text and actual post-hook commit messages for unintended issue-closing directives, and checks the live PR description (requiring both Git-parsed trailing `Signed-off-by:` and `Assisted-by:` trailers) and GitHub `closingIssuesReferences` read-only before reporting Ready. Branch commits carry no trailers, and `finish` verifies actual trailing trailers on `mergeCommit.oid` via Git before the first GitHub write or worktree removal.
3. **Preserve literal messages.** `delivery.json` holds literal commit and PR text, and `git deliver-pr` passes commit messages, PR bodies, comment payloads, and GraphQL queries through UTF-8 files without shell interpolation.
4. **Bind delivery atomically, enforce approved policy, and certify one CI run and attempt.** `publish` loads policy from `origin/<target>` via `--full-tree` from any subdirectory, verifies every effective `origin` fetch and push URL, rejects identical source and target refs, stores receipts physically outside every registered worktree and the common Git directory, acquires first PR receipt bindings atomically, pushes by immutable OID with `--no-follow-tags`, and certifies one GitHub Actions workflow run and attempt bound to the PR, workflow, and exact pushed SHA under one hard 30-minute deadline (`<= 1800s`) covering CI polling, final reads, and receipt persistence, reconfirming right before Ready. Prior successful CI verification stays bound to `(SHA, policy, workflow, run, attempt)` while failed refreshes are recorded separately, and `finish` can establish authoritative CI for the exact recorded merged head when interrupted.
5. **Check readiness, then stop.** `publish` verifies live PR description and `closingIssuesReferences` (read-only), merge state, review decision, resolved review threads, and final workflow run/PR head reconfirmation under one hard deadline, then stops for the Owner to review and merge in GitHub. A PR waiting solely for the Owner's review can be reported ready for that review. Administrative bypass requires separate explicit Owner approval.
6. **Verify the checkout before writes and before cleanup, delete the remote ref with a lease, and keep cleanup recoverable.** Before `finish`'s first GitHub write and again immediately before cleanup, verify expected repository, worktree root, local branch, PR number, base branch, three-way SHA match (`published_head_sha == local HEAD == merged headRefOid`), and a successful empty `git status --porcelain=v1 --untracked-files=all`. Verify landed merge commit ancestry and trailers before the first GitHub write, persist verified merge evidence before worktree removal, persist remote delete intent before sending a single `--force-with-lease` delete and checkpoint completion before calling `git close-branch --local-only --branch <branch> --target <target>` from the main worktree, and require canonical `<target>` `HEAD` to equal freshly fetched `origin/<target>` before recording `finished_at`.
7. **Respect the worktree boundary.** One active PR belongs to a worktree. Never suppress lookup failures, never guess a PR number when prior history exists, never overwrite another checkout's PR binding (even under concurrent publication), and never touch another worker's worktree or PR.
8. **Keep merge with the Owner.** `git deliver-pr` never merges or prints a merge command. Only the Owner merges in GitHub; `finish` runs only after that merge lands.
9. **Provide a report when asked.** An end-of-PR schedule report is printed only when requested and scoped to the served work.
10. **Leave no staged, unstaged, or untracked work overlooked.** Both `publish` and `finish` require a successful `git status --porcelain=v1 --untracked-files=all` read so config-hidden untracked files and unstaged changes cannot slip past. Partially staged files retain their original staged blob OID on refusal. Clean retries in `publish` skip the policy gate only when durable evidence proves that exact tree already passed the active approved policy (#654).
11. **Record time in a command-owned PR comment.** `finish` computes `## Time` from GitHub timestamps and writes/reads back a single delimited command-owned PR comment, skipping identical retries with zero writes and never editing the PR description body.
12. **Integrate before running `publish`, never rebase, and confirm exact sync.** Integrate `origin/<target>` during preparation before staging and reviewing the candidate; `publish` refuses a behind-target branch rather than merging silently (except already-pushed retries, which remain bound to their saved SHA). `finish` confirms canonical `<target>` `HEAD` equals the freshly fetched `origin/<target>` tip.
13. **Record progress as it happens.** Link plans after pushing the branch, and let `finish` record the squash commit and Schedule row and persist verified merge evidence before removing the worktree.

<a id="on-windows-powershell"></a>

<a id="5-on-windows-powershell"></a>

## 5. Calling from Bash, Zsh, and PowerShell (including Windows)

There is no separate Windows template or per-PR `.ps1` script. Run the same installed command from Bash, Zsh, or PowerShell on macOS, Linux, and Windows:

```powershell
git deliver-pr publish --manifest C:/Users/<you>/Workspace/<org>/<clone>.<n>-<name>.delivery.json --verbose
git deliver-pr finish --pr <number> --verbose
```

With `~/.local/bin` and Git for Windows' `Git/cmd/git.exe` on `PATH`, Git launches `git-deliver-pr.exe` directly with no shell or PowerShell wrapper. Runtime prerequisites still apply to invoked tools: `finish` delegates local cleanup to the sibling Bash helper `git-close-branch` (requiring Bash / Git Bash), and a repository whose `.github/delivery-policy.json` configures a `pwsh` Windows gate (such as this repository) requires `pwsh` on `PATH` to run that gate.
