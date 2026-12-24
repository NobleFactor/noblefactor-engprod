---
title: "The permissions check covers what a sign-in can reach"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/745
status: complete
created: 2026-12-23
updated: 2026-12-23
documents:
  - kind: "Design: the check"
    path: docs/architecture/issue-data-model/6-the-asset-and-its-sync.md
  - kind: "Design: who has which access"
    path: docs/architecture/issue-data-model/4-storage-and-reach.md
  - kind: Reference
    path: docs/reference/issue-tracking-credentials.md
  - kind: Related work
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/741
    text: "The check this extends (#741)"
  - kind: Related work
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/614
    text: "Who merges a backup's pull request (#614)"
---

# The permissions check covers what a sign-in can reach

## 1. Promised result

Before a `star github` command reads or writes anything, its check makes sure that its sign-in reaches everything the work needs. It names everything that's missing at once, each with its fix. `star github model backup` saves all that GitHub holds, or it stops and says why.

The Owner set the rule on 2026-12-23: "the model should save whatever GitHub holds. the permissions check should ensure that the identities that matter have the permissions they need to access the model elements they need."

Two things are left out. A backup isn't compared with the reference, since it saves what GitHub holds, right or wrong. Who merges a backup's pull request is [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614)'s.

## Issue 745

`check_access`, in the extension's `commands/access.star`, compares a sign-in's scopes, or an app's permissions, with the list `NEEDS`. It never asks what that sign-in can reach.

## 2. Current state

GitHub leaves out what a sign-in can't see, and gives no error. On 2026-12-23, a sign-in that doesn't own the organization `cli` asked for its teams and projects. GitHub answered that it has none. Asked for the organization's secrets, it refused, naming `admin:org` as the only scope it accepts.

| Identity | Its work | What it has to reach | What the check covers |
| --- | --- | --- | --- |
| A person's sign-in | `model get`, `diff`, `backup`, `apply` and `restore`; `token make` for an organization; a Triage sweep run by hand | The whole account: every type, field, team, label, project and secret | Its scopes, with `read:org` where the secrets take `admin:org` |
| A person's sign-in | Opening, moving, closing and reopening issues, schedules and scenarios; `plan link` | Write on each repository and project the command changes | Its scopes |
| An organization's app | The daily Triage sweep | Every participating repository and every Triage project | Its permissions, but not whether it has every repository |
| A user account's token | The daily Triage sweep | The same | Its scopes. That is enough, since the token acts as the account, which owns everything in it. |
| A team | Its members' daily work | Maintain on its repositories, and Write on its four projects | Nothing. `model diff` compares its roles on repositories. GitHub shows people only their own access to a project, so nothing can check a team's; `model apply` grants it. |

`model get` also hides a refusal. When GitHub won't list the place a secret is kept, `read_token` in `commands/credentials.star` leaves the secret out, as if GitHub didn't hold it.

On 2026-12-23, every identity in use passes the new rule. The Owner owns both accounts, holds `admin:org` and is NobleFactor's only member, and the app `noblefactor-automation` has every repository.

## 3. Changes

One pull request with five commits. This plan is the first. On 2026-12-23 the Owner ruled on five points where the design and the code disagree, and directed the changes: rows 2 and 3 of that list are this issue, and rows 1 and 5 come with it, in sections 3.3 and 3.4.

### 3.1. Commit 2: work on a whole account takes its owner

In `commands/access.star`:

- **`NEEDS`:** `backup` becomes `model`, the kind of work of `model get`, `diff` and `backup`, with the scopes `repo`, `admin:org` and `read:project`. `sweep` is new, with the scopes and permissions of `write`. Each kind says in which accounts its sign-in has to be the owner: `model`, `configure` and `sweep` in either, and `token` in an organization alone.
- **`_check_owner`** runs after the scopes and the account's own checks. It makes no request for an app, or when a user account's own sign-in runs the command. Otherwise one request, `starAccess`, asks an organization for `viewerCanAdminister`, or a user for `isViewer`. Anyone but an owner is stopped, and told what GitHub would leave out, and who can run the command or make them an owner. A fine-grained token is stopped too, because GitHub shows nobody what it can reach.
- **`_check_app`** stops an app whose installation has a `repository_selection` other than `all`. It says so beside any permission the app lacks, with the page that gives it every repository. The answer it reads already has this, so it makes no new request.

Elsewhere:

- `read_token` in `commands/credentials.star` stops, naming the place, when GitHub refuses to list the secrets there.
- `schedule list` and `scenario list` check the account they name, as section 6 says every command that names one does. They passed it on unchecked, so an organization that refuses the login gave GitHub's raw error.
- `github-model-get.star`, `github-model-diff.star` and `github-model-backup.star` name `model`, and `github-triage-sweep.star` names `sweep`. `extension.yaml` lists the kinds in the help of `access check --for`.

### 3.2. Commit 3: commands that change issues check first that they may

In `commands/steps.star`, with no new request, since each answer comes with a read the commands already make:

- `issue` also reads its repository's `viewerPermission`, and `viewerCanUpdate` of the project of each of its rows. `project_of` reads `viewerCanUpdate`. `open_titled` returns the repository's `viewerPermission` with the issue's number.
- `refuse_unwritable(refused, model, issues, projects)` adds a line to a command's refusals for each repository where the sign-in has less than Write, and for each project it can't change. Each is named once, with the team to join, or, in a user account, who gives access. Only when something is lacking does it ask who is signed in, and it passes an app, whose permissions were checked at the start.

Each command calls it where it gathers its refusals, before its first write: `make_collection`, `close_schedule`, `close_scenario`, `schedule reopen`, `scenario reopen`, and `issue open`, `close`, `reopen` and `move`. An issue or a schedule with nothing left to write isn't refused.

`plan link` keeps the ruling of 2026-11-15 that an error on one issue stops no other. It tries each write, goes on after a refused one, and its report now names the repository that takes Write.

### 3.3. Commit 4: the design, the handbook and the guide say so

- [Section 6](../../architecture/issue-data-model/6-the-asset-and-its-sync.md#access), § 8: a column for what each kind has to reach, a row for each new failure, and no sentence saying that the check leaves access to repositories, organizations and projects out. § 1.1: `get` stops when GitHub refuses to list a secret's place.
- [Section 4](../../architecture/issue-data-model/4-storage-and-reach.md), § 5: the check holds a command to this table.
- A decision, ACCESS-011, that records the Owner's rule, and the comparison with the reference as the alternative the Owner rejected.
- The [credentials reference](../../reference/issue-tracking-credentials.md): a backup takes an owner with `admin:org`, and an app takes every repository.
- Row 1, "update the design": the model commands merge the pull requests they open. [Decision 71](../../engineering/review/decisions.md#decision-71) replaces decision 62. Section 6, §§ 6 to 6.2, describes the merge as the code does it, and its [delivery reference](../../architecture/issue-data-model/6-the-asset-and-its-sync.status.md) lists the three differences that stay with #614.

### 3.4. Commit 5: the plan of the parallel runs is complete

Row 5: the [plan for #718](../feature/718-parallel-runs.md) said `active` after its issue closed. It gets its last two results, measured on #735, and the status `complete`.

## 4. Alternatives

- **Compare the backup with the reference before saving it.** The Owner ruled it out: a backup saves whatever GitHub holds.
- **Check every repository and project of the account at the start.** It costs a request for every command, and it would refuse a person for something the command doesn't touch.
- **Let GitHub refuse.** That's what happens without this change. The refusal comes after the first write, or, for a read, doesn't come at all.

## 5. Verification

The stand-in for GitHub in `tests/lib/StarGitHub.bash` learns three things. `starAccess` says that the sign-in owns the account, unless `not-owner` names that account. An installation has every repository, unless a case says otherwise. The world's `read_only` lists the repositories and projects that the sign-in can only read.

| Criterion | How it's checked |
| --- | --- |
| Work on a whole account stops for anyone but its owner, before the model is read | Cases 279 to 282 in `tests/Test-StarGitHub-6`: every such command, in an organization and in a user account, and a fine-grained token. Also live: `model get cli` is refused. |
| `model get`, `diff` and `backup` ask for `admin:org`, and `get` stops when GitHub refuses to list a secret | Case 273's table, changed, and case 283 |
| An app with only some repositories is stopped, with the page that gives it all of them | Case 284 |
| Every command that changes issues stops before its first write, naming each repository and project it can't change | Cases 285 to 288 in `tests/Test-StarGitHub-5`: each command, with a repository and projects it can only read. The world is unchanged after it. |
| Commands that change issues make no new request | Case 289, and case 274, changed: work on a whole account makes one more |
| The Owner's own work is unaffected | With the Owner's sign-in on 2026-12-23, `model get` gave the same bytes from the branch as from `develop`, for NobleFactor and for David-Noble-at-work |
| The daily sweep still passes | A sweep run from the branch in both accounts before the merge, as for #743 |

All six parts of the star tests, the frontmatter, spelling, shell and Starlark checks, and CI pass before the Owner merges.
