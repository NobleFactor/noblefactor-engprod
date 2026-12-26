---
title: "Issue model commands and recovery"
status: draft
updated: 2026-12-25
---

<a id="6-the-asset-and-its-sync"></a>

# Issue model commands and recovery

[Up: Issue data model](index.md)

GitHub is the authoritative account model. Commands read it when needed. The account's `.github/model.yaml` is a versioned backup, while extension reference files describe the definitions an account may adopt.

<a id="github-is-the-model"></a>
<a id="the-cache"></a>
<a id="every-operation-reads-first"></a>

## 1. Authority and read behavior

A command reads the model once per account during its invocation. It does not substitute a saved file or response cache for live state. Loading the extension, asking for help, or running a command that needs no model does not read one. A read failure stops the affected operation with its cause.

Each model command requires an explicit account. The extension's general account configuration does not provide an implicit target for these commands. Reports and sweeps read the model for each account whose repositories they inspect.

<a id="the-asset"></a>
<a id="one-model-per-account"></a>

### 1.1 Model record

| Record | Contents |
| --- | --- |
| `version` | Schema version; unsupported versions are refused |
| `account` | Account from which the record was read |
| `types` | Native organization types or user-account type labels, with IDs and classification information |
| `fields` | Organization issue fields and their options; absent from the user-account representation |
| `teams` | Organization teams, attributes and repository relationships |
| `labels` | Label definitions for participating repositories |
| `projects` | Organization templates or user-account template copies, including fields, options, views and shared copy configuration |
| `token` | The account's issue-tracking token: its kind, and for each secret its Triage workflow signs in with, where the value comes from: `env:`, `file:`, `vault:` or `held`; never its uses or permissions |

The token record appears when the account's `.github` repository holds a Triage workflow template ([MODEL-007](6-the-asset-and-its-sync.decisions.md#model-007)). A secret is `held` when GitHub holds it at every binding, each place a workflow reads it: a user account's repository secret in each participating repository, or an organization's secret, which must reach each participating repository, or that repository's own secret of the same name. Get writes, for each secret held at every binding, the source the account's current backup records, or `held`; it leaves out a secret not held everywhere, and stops when GitHub refuses to list a binding, since the secret would then look like one GitHub doesn't hold. A reference records the kind alone.

The schema version is 1. The record excludes issues, issue-level values, project rows, projects created from templates, built-in project workflows and organization default labels. Those exclusions define the backup's recovery limits.

Read hierarchy levels from type descriptions beginning `Level N:`; `Collection:` identifies a collection type with no hierarchy level. Invalid descriptions are model errors. Levels define the permitted parent relationships, while `unplanned: true` identifies the discovered-work leaf type. Preserve type order within a level for report rendering.

Keep resource IDs beside names. Within the same account, match by ID so a rename preserves identity; between accounts, match definitions by name. Native names are display values and may also have text consumers that need review when renamed.

<a id="two-verbs-one-hub"></a>
<a id="examples"></a>

## 2. Command interfaces

```text
star github model get <account>
star github model diff <model> <account>
star github model apply <model> <account> [--prune] [--token <sources>]
star github model backup <account>
star github model restore <account> [<revision>] [--prune] [--token <sources>]
```

| Command | Result | Writes |
| --- | --- | --- |
| `get` | One record of the live account model | None |
| `diff` | One record per difference between the supplied model and live state | None |
| `apply` | Difference records annotated with the action taken or required. A record whose files go through a pull request names it, with its status | Account configuration, and files through pull requests |
| `backup` | One status, with the pull request unless the status is `current` | The account's `.github` repository, through a pull request |
| `restore` | Apply results for the selected backup revision | The same scope as apply |

The status says what has become of a change to files:

| Status | Meaning |
| --- | --- |
| `current` | `main` holds the model already, and there is no pull request |
| `open` | The pull request waits for the Owner, and `main` doesn't hold the change yet |
| `merged` | The command merged the pull request, and `main` holds the change |

The account decides between `open` and `merged`, as [section 6.1](#61-merging) says. The [delivery reference](6-the-asset-and-its-sync.status.md#publication-gaps) says which part of this the code lacks, and where nobody runs these three commands for that reason.

A supplied model is a file in the live-record format, an account backup or an extension reference. Star's output options render returned data; `--output yaml` produces the serialized model. There is no separate model `--asset` option or default account.

Use `diff` for a read-only comparison. Model operations refuse `--dry-run` while the host skips the reads they require; the limitation is tracked in [Read operations during dry run](https://github.com/NobleFactor/devlore-cli/issues/1170). Standard-input model support depends on the command provider; do not promise that `-` is supported by the shell-based path.

<a id="reference-models-read-on-demand"></a>

## 3. Reference definitions

The extension provides `reference/organization.yaml`, `reference/user.yaml` and shared `reference/templates.yaml`. References name definitions without account-specific resource IDs. Common templates are defined once; account-kind additions supply issue fields or label columns, filters and views.

References name all compared attributes, including type colors: purple for Epic and blue for Feature. GitHub's default gray is a difference rather than an accepted substitute.

An organization reference supplies its issue fields and corresponding views. A user reference supplies type and attribute label families and the project copies used in place of organization templates. A kind-specific view replaces the common view of the same name.

The extension also carries the files that an account receives with a reference: the issue forms, the workflows and the scripts they run ([Setting up an account, § 6](11-setting-up-an-account.md#6-what-an-account-receives)). Applying a reference reads nothing from another account. It's an explicit adoption operation; merely reading an account doesn't opt it into these definitions.

A template's `copy_short_description` describes projects created from it, with `{owner}` replaced by the team slug or user account. Live reads derive this pattern from same-kind copies; a tie uses the oldest copy, and no copies yield an empty pattern.

## 4. Differences

A difference records its resource kind, path, change, live value, supplied value and any manual step. Change kinds are `missing`, `different`, `renamed` and `extra`. Diff exits successfully whether differences exist or not; a failed read or invalid model is a failure, not an empty difference set.

Compare every attribute, including colors and deliberate empty values. Normalize references into the live-record form before comparison. A reference must specify the required attributes; an intentional absence is `null`, while an omitted required attribute is an error.

Use `by_hand` to identify changes the integration cannot make through its supported API path, including view grouping or sort and pinned type fields. Name the exact value to set. A record containing a manual step is not evidence that the step was performed.

## 5. Reconcile a model

Apply reads live state, creates missing resources, changes differing resources and preserves identity during renames. It does not delete and recreate a resource merely to change its name.

Before its first write, apply, and restore, run a preflight ([ACCESS-006](4-storage-and-reach.decisions.md#access-006)). The model, or `--token`, must name a source for every secret the account's Triage workflow signs in with; every binding must be listable; a secret recorded as `held` must be held at every binding; and every named source must be readable. Any failure refuses the whole operation and writes nothing. The refusal names each failure, tells a binding GitHub refuses to list from a missing secret, and says how to make the token, with a link to the [credentials guide](../../reference/issue-tracking-credentials.md).

| Scope | Reconciliation contract |
| --- | --- |
| Issue types and fields | Preserve existing IDs; send complete option lists with existing option IDs |
| Repository labels | Use that account's backup labels or its reference label families; never import another account's repository labels |
| Templates | Create missing definitions and reconcile fields, options and supported views |
| Team or user projects | Create required copies and reconcile configuration while retaining their execution data |
| Teams and grants | Use the same account's backup; add or raise grants, never delete teams or remove or lower roles |
| Shared files and repository setup | Publish file changes through PRs, set direct settings and secrets from their named sources, and report manual work |

A new empty project can be brought exactly to its definition, including removal of native defaults and built-in workflows, without `--prune`. That rule applies to resources the operation just created, not to pre-existing account data.

Existing projects retain their rows, collection options and iteration identities. Apply keeps iteration IDs when adjusting the configured start day or duration. A new iteration field starts on the configured weekday most recently reached. A renamed template option is matched to its corresponding copy without replacing row values.

Projects copied for teams are named `<Kind>: <team>`, linked to the team and granted team Write access. User projects use `<Kind>: <account>`. Apply reconciles the template README and expanded copy description as well as fields and views.

### 5.1 Deletion boundary

Without `--prune`, retain extra account resources and report them. With it, enumerate deletions and affected issue or row counts before deleting eligible resources. Never delete a project, template or team, or lower or remove team roles, even with pruning.

For reference-based label reconciliation, pruning affects only the label families the reference defines. The organization reference leaves ordinary repository labels, including `good first issue`, to repository configuration.

Deleting a label removes issue assignments; deleting a field or option destroys values. A later restore can recreate definitions but cannot recover those assignments or values. Applying a model is a sequence of remote writes, not an atomic transaction or guaranteed rollback.

### 5.2 Account files and repository configuration

With a reference, shared files come from the extension, filled in from a profile: one for any target account, and one for NobleFactor and David-Noble-at-work, which keep the names and workflows they have. With a backup, they come from the backup's own account: replace that account's name with the target's, except in the address `NobleFactor/noblefactor-engprod`, which the checks of Noble Factor's own accounts run from. Either way, preserve the target's unrelated files, and manage the backup and installed Triage workflow separately.

Shared files and each participating repository's Triage workflow arrive through pull requests, and a variable on the repository names the owning team's Triage project or the user account's equivalent. The profile gives the names. NobleFactor and David-Noble-at-work use the branches `doc/issue-model-files` and `feature/triage-workflow`, and the variable `TRIAGE_PROJECT_URL`. For every other account, [Setting up an account](11-setting-up-an-account.md) is the one definition: [§ 5.5](11-setting-up-an-account.md#55-stopping-and-running-again) for the branches, and [§ 6](11-setting-up-an-account.md#6-what-an-account-receives) for the files, their places and the variables.

With a backup, configure squash merges with `PR_TITLE` and `PR_BODY` so the landed commit retains the PR description and its required trailers, and read back the setting. A reference leaves the account's merge settings alone. If administrator access to the repository is unavailable, identify the required manual step rather than claim configuration succeeded.

Missing workflow secrets are supplied through explicit sources or reported as manual work. Existing secrets remain unchanged without a supplied replacement.

## 6. Back up and publish

Backup saves whatever GitHub holds. It reads the live model and compares its YAML with `model.yaml` on `main` in the account's `.github` repository. When they match, it returns `current` and opens no pull request. It compares nothing with a reference: whether the model is right is what `model diff` is for.

Otherwise it commits the model on a branch named `doc/model-<date>`, and opens a pull request, or reuses the one open from that branch. [Section 6.1](#61-merging) says who merges it. It works in the clone `~/Workspace/<account>/.github`, and refuses one with uncommitted changes. When the account has no `.github` repository, it makes a public one, and when the clone is missing, it makes that too.

Apply and restore publish files the same way, but commit them through GitHub's Git data API, with no local clone.

### 6.1 Merging

In Noble Factor's accounts, backup, apply and restore stop at the open pull request, and return its status as `open`. It goes through the [review and audit cycle](../../engineering/process.md#review-and-audit-cycle), as every pull request there does, and the Owner merges it ([decision 79](../../engineering/review/decisions.md#decision-79)).

In any other account, they merge the pull requests they open. Running one of them approves the change it makes, so it asks for no other review ([decision 71](../../engineering/review/decisions.md#decision-71)). The rest of this section is about these accounts.

A command waits for every workflow run on the pull request's head commit to finish. It merges when every check on the pull request has passed or was skipped, and every check the base branch requires is among them. When the branch requires none, it merges at once. It squashes, as an administrator, with the pull request's title and description as the commit message.

It stops, says why, and leaves the pull request open in any other case: no run starts within 60 seconds, a check fails or never reports, or GitHub doesn't say what the branch requires. One refusal counts as an answer: GitHub gives a private repository on its free plan no rules, and says so with a 403, so such a repository requires no check. The next run of the command reuses the open pull request.

A pull request that stops apply or restore doesn't undo what they have already changed in the account's configuration.

### 6.2 Delivery evidence

A merge completes the delivery only once this evidence exists, whoever merged:

1. Comments on the pull request record the checks that passed, the merge, and the branch's removal.
2. After a backup, `model.yaml` on `main` is the model that the backup read, and the clone is at `main`.
3. After apply or restore, each difference that the pull request settled names it.

When a command merges, it does this work itself and leaves the evidence. Each step is a comment on the pull request, and so is the check that stopped it. Backup brings the clone to `main`, removes the branch here and on GitHub, and reads `model.yaml` back from `main`. When that isn't the model it read, it fails and says so. Apply and restore remove the branch and record the pull request on each difference it settled.

When the Owner merges, the command has ended before the merge. It's an open question who or what does this work then, and the [delivery reference](6-the-asset-and-its-sync.status.md#publication-gaps) tracks it. Until all the evidence exists, the delivery isn't complete.

Descriptions and squash messages follow the [shared disclosure requirements](../../engineering/procedures/pull-request.md#review-boundary). Branch commits have no disclosure trailers. Known differences from this design are in the [delivery reference](6-the-asset-and-its-sync.status.md).

Asking before a command creates, merges or deletes anything is separate work, in [Model command prompts (#470)](https://github.com/NobleFactor/noblefactor-engprod/issues/470).

<a id="recovery"></a>

## 7. Restore and recovery limits

Restore reads `model.yaml` from the named account's `.github` repository at a commit, tag or branch, using `main` when omitted. Refuse a missing backup, unknown schema or backup naming a different account. Reconcile it through the same rules as apply.

| Lost or damaged state | Restorable part | Limit |
| --- | --- | --- |
| Resource name, description or color | Correct the definition in place by ID | Text consumers may still need correction |
| Deleted label | Recreate its definition | Issue assignments are lost |
| Deleted field or option | Recreate its definition | Row or issue values are lost; IDs may change |
| Deleted template | Recreate its structure | New IDs and manual view work may be required |
| Deleted copied project | Recreate it from its template and ownership mapping | Rows, membership and Schedule, Scenario, Step, Beat and Iteration values are lost |
| Damaged backup file | Recover an earlier Git revision, or back up valid live state | A checkpoint contains only its recorded model |

Blocked-by links live on issues and survive deletion of a project. The model backup does not export issues, their parents, field assignments or project rows. Recovery of that work data requires a separate export or backup design.

Use diff to inspect the selected backup against live state before restoration. Pruning determines whether definitions added after the checkpoint are retained or removed. Record newly allocated IDs in a later backup.

<a id="access"></a>
<a id="participation-a-user-accounts-repositories"></a>

## 8. Access and secret handling

Every GitHub operation checks its sign-in before its first read or write. It makes sure of two things: that the sign-in holds every scope or permission the work needs, and that it can reach everything the work reads or changes ([ACCESS-011](4-storage-and-reach.decisions.md#access-011)). It stops when either is missing, or when the check can't be completed. It does not sign in, refresh credentials or add scopes on the user's behalf.

| Failure | Required explanation |
| --- | --- |
| No login | Identify the host and the login command for the user's terminal |
| GitHub not reached | Name the connection failure, DNS, a timeout, a refused or reset connection, or TLS, quoting gh's error line; advise checking the network, a proxy or a VPN, and no change to any credential (#621) |
| Rejected token | Only a 401 or `Bad credentials` in gh's error line, not gh's own "invalid" line, which it prints for a login it couldn't check; distinguish stored login from `GH_TOKEN` or `GITHUB_TOKEN`; identify renewal or replacement |
| Any other failure | Quote gh's error line, or the status line of an answer GitHub gave, a server error among them, scrubbed of anything shaped like a token wherever it starts, and claim no fix |
| Missing scopes or permissions | Name every one that is missing at once, and how to add it: `gh auth refresh` for a login; the token's page for a token in `GH_TOKEN` or `GITHUB_TOKEN`; for an app, its permissions page, then the organization's acceptance on the installation's page. `project` includes `read:project`, and `admin:org` includes `read:org` (#741) |
| Not the account's owner, for work on a whole account | Say that GitHub would leave out part of the account without an error, and who can run the command or make them an owner; in a user account, how to sign in as it. A fine-grained token is refused too, since GitHub shows nobody what one can reach (#745) |
| Less than Write on a repository or a project the command is about to change | Name each one, once, among the command's other refusals, before its first write, with the team to join, or in a user account who gives access (#745) |
| An app without every repository of its organization | Say that GitHub would leave out the others without an error, and name the installation's page, which gives it all of them (#745) |
| Account unavailable despite scopes | Every command that names an account checks it: one GitHub doesn't have is named, and an organization that refuses the login, as one enforcing single sign-on does, is named with who must grant access (#626) |
| Rate limit exhausted | Report the reset time in local time; a rate limit reading an organization, a 429 or a rate-limited 403, is named as one, with how long to wait or until when, as GitHub says, never as access to grant (#626) |

What each kind of work needs is one list, `NEEDS` in the extension's `commands/access.star`, and each command names its kind ([ACCESS-010](4-storage-and-reach.decisions.md#access-010)). A login and a classic token hold scopes; an organization's app holds permissions.

| Work | Commands | Scopes | An app's permissions | Has to reach |
| --- | --- | --- | --- | --- |
| Read | `schedule` and `scenario` `get` and `list`, and `schedule report` | `repo`, `read:project`, and `read:org` in an organization | Issues, Metadata, Issue Fields, Issue Types, Members and Projects, read-only | What it shows, which is what the sign-in can see |
| Write | The commands that write issues, schedules and scenarios, and `git deliver-pr finish` | `repo`, `project`, and `read:org` in an organization | As for reading, with Issues and Projects read and write | Write on each repository and project it changes |
| Sweep | `triage sweep` | As for writing | As for writing. In an account that isn't Noble Factor's own, Variables as well, read-only, for the record of the repositories that take part ([SETUP-015](11-setting-up-an-account.decisions.md#setup-015)) | The whole account |
| Link plans | `plan link` | As for reading | As for reading, with Contents read-only, and Issues read and write | Write on each repository whose issues it writes. An error on one issue stops no other, so it reports a refused write and goes on |
| Read the model | `model get`, `diff` and `backup` | `repo`, `read:project`, and `admin:org` in an organization, the only scope GitHub lists its secrets to | None: it takes a person's sign-in | The whole account |
| Configure | `model apply` and `restore` | `repo`, `project`, `workflow`, and `admin:org` in an organization | None: it takes a person's sign-in | The whole account |
| Make a token | `token make` | `repo`, and `admin:org` in an organization | None: it takes a person's sign-in | The whole organization. A user account's token is made on GitHub's own page, signed in there as the account |

Only an account's owner sees the whole of it. GitHub refuses nobody else: it leaves out what they can't see, such as a secret team or a private repository, and gives no error. So work on a whole account takes a sign-in that owns it: an organization's owner, or the user account itself. An app has to be installed on every repository of its organization.

A login's scopes come with its status, so checking them takes a person's command no request. Work on a whole account takes one, which asks whether the sign-in owns the account; a user account's own sign-in needs none. A command that changes issues learns what it may change from the issues and projects it reads anyway. An app's token lists nothing: the check reads its permissions from the organization's installations, one more request, for which the app needs Administration, read-only, in the organization. A fine-grained token lists nothing either, and GitHub shows its permissions nowhere. Work on a whole account refuses one; any other command goes on, and GitHub refuses what the token doesn't permit. One thing can't be checked: GitHub tells people only about their own access to a project, so nobody can ask whether a team has Write on its projects. `model apply` grants it.

`star github access check <account> --for <work>` makes this check and nothing else, for a program that makes requests of its own. `git deliver-pr finish` runs it with its other checks, before it writes anything, and shows what it says.

`--token` names secret sources, never values: `<SECRET>=env:<NAME>`, `<SECRET>=file:<path>` or `<SECRET>=vault:<vault>/<name>`, comma-separated, or a bare source when the workflow uses one secret. A `vault:` source is a secret in Azure Key Vault, which `star` reads with `az`, the one other tool it calls for a secret ([MODEL-008](6-the-asset-and-its-sync.decisions.md#model-008)); before any write, `star` checks that `az` is signed in and the vault holds the secret, and refuses a source that breaks Key Vault's naming rules. Reject literal secret values, unknown secrets and unsupported sources before writes.

`--token` replaces the source the model's token record names. Diff reports a secret the token record names no source for as a `token` record, `unidentified`, beside the `secret` records for a secret missing or unreadable at a binding.

`star github token make <account> --vault <vault>` makes the account's token where GitHub allows it and stores each value in the vault as `<account>--<SECRET>` ([MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009)). Without `--vault`, it keeps the values in a folder that only the person can read, until the build has stored them in GitHub ([SETUP-006](11-setting-up-an-account.decisions.md#setup-006)). For an organization it creates the GitHub App from a manifest, its permissions in the extension's `templates/automation-app.json`; for a user account, which GitHub gives no way to make a token for from a script, it opens the new-token page with its note and scopes filled in, then checks and stores the token you make. It takes the manifest's code and a classic token from a named source, never a prompt. It adopts a working token that's already in the vault; `--replace` makes a new one as new versions of the same vault secrets. It rolls nothing back: each run reports what exists and the next command, and running again finishes what's left.

A source file must be readable only by its owner, mode 600 or stricter on Unix. Windows uses ACL inspection and requires platform qualification. Secret values pass directly from their source to the GitHub secret operation, outside Starlark records. A receipt contains only the first 12 hexadecimal digits of the value's SHA-256.

<a id="risk"></a>
<a id="where-star-githubs-proofs-run"></a>

## 9. Quality and qualification

| Scenario | Required result |
| --- | --- |
| Rename a type, field or option in the same account | Preserve its ID and existing assignments |
| Apply an unchanged model | Report no configuration differences or unintended writes |
| Apply a reference to a new account | Create the account-kind resources without importing another account's work |
| Compare a reference with omitted required data | Fail with the omitted attribute named |
| Restore a deleted project | Identify the lost row data rather than claim full recovery |
| Lose access during a write sequence | Expose the failure and known partial outcome |
| Publish a change in one of Noble Factor's accounts | Leave the pull request for the Owner to merge, and return its status as `open` |
| Publish the same change in any other account | Merge the pull request once its required checks have passed, and return its status as `merged` |
| A required check fails or never reports | Leave the pull request open and unmerged, with the cause in a comment on it |
| The model on `main` doesn't read back as the one saved | Fail, and say so on the pull request |

Live command proofs use the dedicated organization `NobleFactor-sandbox` and user account `David-Noble-at-work-sandbox`, with their own run-specific issues and collection options. Those environments qualify both account paths without treating production changes as test fixtures. Windows and host-prompt limitations need their own evidence.

Model drift, destructive deletion, text references after renames and partial remote writes remain operational risks. Source observations and completed tests are retained in the delivery records; this design does not establish a new successful deployment.

<a id="what-this-changes-in-the-task-list"></a>

## 10. Decisions and delivery references

The [decision companion](6-the-asset-and-its-sync.decisions.md) explains live authority, backups, identity preservation and reconciliation limits. The retained [delivery reference](6-the-asset-and-its-sync.status.md) links implementation plans and source records.
