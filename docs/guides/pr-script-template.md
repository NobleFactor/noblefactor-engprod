---
title: "Pull request scripts and git deliver-pr"
description: "What a worktree's pull request script does with git and gh, what git deliver-pr finish records after the merge, and the delivery rules"
type: Process
audience: Engineers, agents
status: Draft
created: 2026-03-16
updated: 2026-12-25
---

<a id="pr-script-template"></a>

# Pull request scripts and `git deliver-pr`

[Up: Engineering documentation](../index.md)

A pull request goes out from a short script written for its worktree and run by the Owner: `~/Workspace/<org>/<worktree>.bash` on macOS and Linux, or `<worktree>.ps1` on Windows, where `<worktree>` is `<clone>.<issue>-<name>`, the directory `git open-branch` made. The script runs `git` and `gh` itself. After the Owner merges the pull request in GitHub, `git deliver-pr finish --pr <number>` records the merge and closes the branch. Follow the [PR procedure](../engineering/procedures/pull-request.md) for authority, review, merge, disclosure, and completion.

Git and GitHub do the rest: `git commit` runs the repository's hooks, `git push` refuses what it must, `gh pr checks --watch` waits for the checks, and GitHub's branch rules hold the merge until the required checks and reviews pass. Neither the script nor `git deliver-pr` repeats that work.

<a id="2-publish-the-plan"></a>

<a id="a-worktrees-first-script"></a>

<a id="2-a-worktrees-first-script"></a>

## 1. A worktree's first script

For implementation, the first script opens the branch and publishes its plan:

1. `git open-branch <issue>` makes the worktree and its branch.
2. It commits the plan, `docs/plans/<type>/<issue>-<name>.md`, and pushes the branch.
3. It sets each served issue's Schedule row to `In progress`, with the branch, `https://github.com/<owner>/<repo>/tree/<branch>`, as its Worktree link. `finish` later finds the issues by that link.
4. It links the plan with `star github plan link`, with paths relative to `docs/plans`.

For a [design schedule](../engineering/work-organization.md#design-schedules), publish the design, architecture decisions and roadmap for review and link their exact revisions from the design and roadmap issues. The [design-start rule](../engineering/process.md#prepare-and-review) describes this assignment. The same worktree, publication and Owner approval requirements apply.

<a id="template"></a>

<a id="3-template"></a>

## 2. What a pull request script does

1. Writes everything it prints to `~/Workspace/<org>/scratch/<worktree>.log` as well as to the screen, and prints that path first, so that the Owner can follow the run from any terminal ([rule 14](#rules)).
2. Fetches `origin/<target>` and merges it into the branch when the branch is behind, never rebasing: `git fetch origin <target>`, then `git merge --no-edit origin/<target>`.
3. Stages the change by name, `git add -- <files>` and `git rm -- <files>`, never `git add -A`.
4. Stops unless `git status --porcelain=v1 --untracked-files=all` lists exactly the expected changes, so the script commits nothing unreviewed and leaves nothing behind.
5. Commits with `git commit --file=-` from a here-document, which runs the repository's hooks.
6. Pushes the branch with `git push --set-upstream origin HEAD`.
7. Opens the pull request with `gh pr create`, unless the branch already has an open one, which the push has just updated.
8. Waits until GitHub shows the pushed commit as the pull request's head and lists every check CI runs on it, then waits for the checks with `gh pr checks --watch --fail-fast`, which returns when every check on the pull request has finished, or fails at the first one that fails. Watched any sooner, the checks can be the previous commit's, or none at all. GitHub lists a job that needs others, as this repository's `test-macos` needs the two Macs' parts, only once they have ended, so the script waits for that check, and watches, again.

Below a horizontal rule, the description says it was written with AI assistance and ends with the sign-off lines, as [rule 2](#rules) says. A `Closes #<n>` line names each issue the change completes, and GitHub closes those issues when the pull request merges into the default branch. Run again after a failure, the script skips the commit it already made and finishes the rest.

This repository's `.pre-commit-config.yaml` runs the quick CI gates, `make frontmatter`, `make spelling`, and `make shell-lint`, so a commit that would fail them stops before anything is pushed. Git copies no hooks with a repository, so each clone installs them once with `pre-commit install --allow-missing-config`, and every worktree of that clone then runs them. No hook comes from a global setting: `pre-commit install` refuses while `core.hooksPath` is set.

```bash
#!/usr/bin/env bash

# <Nth> script for <worktree>, <date>. It commits <what>, pushes the branch, and opens the pull request.

set -euo pipefail

readonly worktree='/Users/<you>/Workspace/<org>/<worktree>'
readonly log='/Users/<you>/Workspace/<org>/scratch/<worktree>.log'
readonly subject='<type>(<scope>): <summary>'

# The Owner can follow this run in any terminal: tail -f <the log's path>.
exec > >(tee -a -- "${log}") 2>&1
echo "$(date '+%Y-%m-%d %H:%M:%S %Z') Log: ${log}"

cd "${worktree}"

if [[ "$(git log -1 --format=%s)" != "${subject}" ]]; then
    git fetch origin <target>
    git merge --no-edit origin/<target>
    git add -- <files>
    expected=$'M  <file>\nA  <file>'
    if [[ "$(git status --porcelain=v1 --untracked-files=all)" != "${expected}" ]]; then
        git status --short --untracked-files=all >&2
        exit 1
    fi

    git commit --file=- <<EOF
${subject}

<What changed and why.>
EOF
fi

git push --set-upstream origin HEAD

if [[ -z "$(gh pr list --head "$(git branch --show-current)" --state open --json number --jq '.[].number')" ]]; then
    gh pr create --base <target> --title "${subject}" --body-file - <<'EOF'
<Summary and test plan.>

---

Written with AI assistance.

Signed-off-by: <name> <<email>>
Assisted-by: <host> (<model ID>)
EOF
fi

# watch_checks waits until the pull request's head is the pushed commit and every check named is listed for it, so that
# the watch follows this commit's checks: GitHub takes a few seconds to show a push.
head="$(git rev-parse HEAD)"
function watch_checks {
    local checks="$1" i
    for ((i = 0; i < 60; i++)); do
        if [[ "$(gh pr view --json headRefOid,statusCheckRollup \
            --jq ".headRefOid == \"${head}\" and (${checks} - [.statusCheckRollup[].name] | length) == 0")" == true ]]; then
            gh pr checks --watch --fail-fast
            return
        fi
        sleep 5
    done
    echo 'GitHub has not shown the pushed commit and its checks after five minutes.' >&2
    exit 1
}
watch_checks '[<checks>]'
watch_checks '[<checks that need others>]'
```

Replace `<checks>` with the names of the checks that start with the push, as JSON strings, and `<checks that need others>` with those whose jobs wait for others, or leave its line out where there are none. In this repository they are `"quality-gate","test-macos-part (1)","test-macos-part (2)","test-windows (windows-11-arm)","test-windows (windows-2025)"`, and `"test-macos"`.

<a id="what-finish-does"></a>

## 3. What `git deliver-pr finish` does

After the Owner merges, the Owner runs `git deliver-pr finish --pr <number>` from the clone's main worktree, `~/Workspace/<org>/<clone>`, since it removes the topic worktree. It keeps no state of its own: each step asks git or GitHub where things stand, so running it again completes what an interrupted run left.

It checks everything its steps need before the first of them. When a check fails, it lists everything that stands in the way, each with what to do about it, and stops with nothing changed: one round of fixes is enough. It makes these checks at once:

- **The sign-in** has every permission the steps need, as `star github access check` finds ([ACCESS-010](../architecture/issue-data-model/4-storage-and-reach.decisions.md#access-010)).
- **The merge:** `gh pr view` reports the pull request merged, and the merged commit, once `<target>` is fetched, ends with the `Signed-off-by:` and `Assisted-by:` lines, as `git interpret-trailers --parse --no-divider` reads them. A squash merge in GitHub can add a paragraph of `Co-authored-by:` lines below them, with or without a line of dashes above it, and `finish` reads the lines above that paragraph.
- **The schedule:** GitHub lets the sign-in change each project and issue whose Schedule row the merge is recorded on, and the project has the Status to set.
- **The branch on origin,** when it is there, is still at the merged head, and origin takes the push that deletes it, which `git push --dry-run` asks.
- **The branch here:** `git close-branch --dry-run` would remove its worktree and the local branch, and bring the main worktree up to date. A changed or untracked file in the worktree, a commit made after the merge, a `<target>` that can't fast-forward, or a file in the main worktree that the update would overwrite stops `finish` here.

Then it takes these steps, in order:

1. Writes the `## Time` table, computed from the pull request's timestamps, as one comment on it between `<!-- pr-script:time:begin -->` and `<!-- pr-script:time:end -->`. A later run edits that comment, or leaves an identical one alone. The description is never edited.
2. Finds the rows whose Worktree link is the branch or the pull request, on the owner's projects titled `Schedule: …`, or on the one project `--schedule-project <title>` names. On each row's issue it posts ``Merged in #<n> as `<sha>` on <date> (UTC).`` once, naming the pull request `<owner>/<repo>#<n>` on an issue in another repository. It sets the row's Status to `Closed` or `In progress`, as GitHub reports the issue, and its Worktree link to the pull request. When no row links the branch, it says so and records no issue.
3. Deletes the branch on origin, when it is there, with `git push --force-with-lease=refs/heads/<branch>:<head>`, only while it points at the merged head. It stops when the branch has moved.
4. Runs `git close-branch --local-only --branch <branch> --target <target>` from the main worktree when the local branch exists. That removes the worktree and the local branch, and brings the main worktree up to date with `<target>`. Exit 75, `EX_TEMPFAIL`, means it could not, though its check had passed; fix the main worktree and run `finish` again.

`git deliver-pr` never merges and never prints a merge command.

<a id="rules"></a>

<a id="4-rules"></a>

## 4. Delivery rules

The rule numbers are stable references used across the handbook and plans.

1. **Commit only what was reviewed.** Stage changes by name, and stop unless `git status` lists exactly them.
2. **Disclose assistance and sign off.** Follow the [PR disclosure requirements](../engineering/procedures/pull-request.md#review-boundary). Below a horizontal rule, `---`, the description says `Written with AI assistance.`, outside code blocks, and ends with `Signed-off-by:` for the person accountable and `Assisted-by: <host> (<model ID>)`, as the [shared agent rules](../../Home/common/.config/agents/AGENTS.md) say. Branch commits carry neither line. We add both lines to the commit message when we complete the merge, whatever the merge type, and `finish` checks that the merged commit ends with them, above any `Co-authored-by:` lines GitHub adds when it squashes.
3. **Pass text through files.** Commit messages and descriptions go through here-documents or files, `git commit --file=-` and `gh pr create --body-file -`, never through interpolated arguments.
4. **Wait for every check, and let GitHub hold the merge.** The script waits until GitHub lists the checks for the pushed commit, then waits with `gh pr checks --watch --fail-fast` and fails when a check fails. GitHub's branch rules hold the merge until the checks and reviews they require pass.
5. **Stop at the open pull request.** Once the checks pass, the script stops. The pull request then goes through the [review and audit cycle](../engineering/process.md#review-and-audit-cycle), without exception, and the Owner merges it in GitHub after that. Report one as ready only when the cycle has ended and it waits for nothing but the Owner. Administrative bypass needs separate explicit approval from the Owner, and never skips the cycle.
6. **Delete the remote branch with a lease.** `finish` deletes origin's branch only while it points at the merged head, and leaves the local cleanup to `git close-branch` in the main worktree.
7. **Respect the worktree boundary.** One active pull request belongs to a worktree. Never touch another worker's worktree or pull request.
8. **Keep merge with the Owner.** Only the Owner merges in GitHub, and `finish` runs only after that merge lands.
9. **Provide a report when asked.** An end-of-PR schedule report is printed only when requested and scoped to the served work.
10. **Leave nothing overlooked.** The status check of rule 1 counts unstaged and untracked files too, so the script stops when anything else is changed.
11. **Record time in a command-owned PR comment.** `finish` writes `## Time` as one marked comment and never edits the description.
12. **Integrate by merge, never rebase.** Merge `origin/<target>` into the branch before staging. GitHub reports a conflict, and its branch rules can require an up-to-date branch.
13. **Record progress as it happens.** Link the plan after pushing the branch, and let `finish` record the merge on each issue whose Schedule row links the branch.
14. **Let the Owner follow every run.** The script adds everything it prints to its log and prints the log's path first. An agent's host can move a long run to the background, and from then on the run's output and its result reach the agent alone. The agent says so at once and gives the Owner the command that follows the log: `tail -f <log>`, or `Get-Content <log> -Wait` in PowerShell. When the run ends, the agent reports its result.

<a id="on-windows-powershell"></a>

<a id="5-on-windows-powershell"></a>

## 5. On Windows

On Windows the script is PowerShell, `<worktree>.ps1`, written to the [PowerShell style guide](powershell-style-guidelines.md), and runs the same `git` and `gh` commands. It keeps the same log by sending every stream of its script block to `Tee-Object`: `& { try { … } catch { $_; exit 1 } } *>&1 | Tee-Object -FilePath <log> -Append`. Without the `catch`, an error that stops the script never reaches the log. `Get-Content <log> -Wait` follows the log. `git deliver-pr finish` is the same compiled binary on macOS, Linux, and Windows: with `~/.local/bin` and Git for Windows' `Git/cmd/git.exe` on `PATH`, Git launches `git-deliver-pr.exe` directly. `finish` calls `git close-branch`, a Bash script, which needs Git Bash.
