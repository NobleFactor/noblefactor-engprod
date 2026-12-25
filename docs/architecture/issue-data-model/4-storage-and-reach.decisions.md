---
title: "Issue storage and access decisions"
status: approved
updated: 2026-12-24
---

# Issue storage and access decisions

[Design](4-storage-and-reach.md) · [Preserved source](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-4-storage-and-reach.md.txt)

The [decision-record standard](../../standards/documentation.md#decision-records) governs these footers. Unknown attribution and dates remain null; combined approval dates stay in their source evidence. Recording time identifies this revision.

<a id="access-001"></a>

## 1. Keep accounts independent

Each account owns its model and work. Managed project rows, parents and blocked-by links stay within that account. Use a local stand-in for work in another account.

**Alternative:** Mix personal issues into organization projects and parent relationships.

**Reason:** Account ownership, access and private work remain clear even when GitHub permits broader linking.

**Consequence:** A shared definition can be applied to another account without copying its live issues or repository label assignments.

```yaml
id: "ACCESS-001"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="access-002"></a>

## 2. Share files through the account repository

The public `.github` repository owns forms, workflow templates, PR templates and the model backup. Participating repositories run their own installed Triage workflow.

**Reason:** Account defaults and explicit workflow copies give each resource one authoritative source.

**Consequence:** Local overrides and deployed workflow copies need consistency checks. The backup does not become a runtime configuration cache.

```yaml
id: "ACCESS-002"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="access-003"></a>

## 3. Use equivalent account representations

Use native organization issue types and fields. Use lowercase labels and template copies for the user-account model.

**Alternative:** Move personal work into the organization or use project fields as issue attributes.

**Reason:** The workflow should work within each account while retaining issue-level metadata through moves.

**Consequence:** Label exclusivity needs validation; a user-account label does not gain native single-select enforcement.

```yaml
id: "ACCESS-003"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="access-004"></a>

## 4. Grant access through responsibility

The responsible team has Maintain on owned repositories and Write on its four projects. User-account participants need repository collaboration and project Write access.

**Reason:** Participants need to classify and move work across the resources for which they are accountable.

**Consequence:** Cross-repository parenting still needs access on both repositories. Project settings and access control remain with the account's administration. Tool access does not waive engineering approval.

```yaml
id: "ACCESS-004"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="access-005"></a>

## 5. Route intake explicitly

Repository Actions workflows handle issue intake. Managed projects have no built-in workflows. Collection issues and Scenario findings follow their distinct routing rules.

**Reason:** Shared, inspectable workflow definitions provide consistent intake and credential handling.

**Consequence:** Routing needs repository workflow installation, the destination variable and the correct account credentials. A missing or invalid Scenario destination must remain visible.

```yaml
id: "ACCESS-005"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="access-006"></a>

## 6. Require every account to identify its issue-tracking token

Every account that takes part in triage identifies the token its Triage workflow signs in with, and `star github model apply`, and `restore`, refuse an account that doesn't, or whose token isn't held where its record says, before they write anything. Which token an account has, and what it's used for and permits, are free to change; that it has one is not. Where `star` can't make the token, its refusal and its help say exactly what to do.

Scope: every organization and user account that apply or restore reaches, the sandboxes included.

**Reason:** Both sandboxes ran for days with no Triage token, every Triage run failing, and nothing reported it: apply set up each account and listed the missing secrets as steps by hand. A refusal before any write makes a missing token impossible to set up past.

**Alternatives:** Listing a missing token as a step by hand was the earlier behavior, and is how the sandboxes broke unnoticed. Recording the token's uses and permissions in the rule was rejected: they change as the work does.

**Consequence:** Applying a reference takes each secret's source from `--token`; applying an account's own model takes it from the model's token record ([MODEL-007](6-the-asset-and-its-sync.decisions.md#model-007)). An account whose token is missing can't be applied until the token is made and named. Alerts for a token that expires or disappears later are [#613](https://github.com/NobleFactor/noblefactor-engprod/issues/613)'s.

Evidence: the Owner's direction on 2026-11-20, in the session `NobleFactor/noblefactor-engprod#588 | Schedule: issue tracking, iteration 2 | Coder`, recorded in [#451's plan, § 12](../../plans/feature/451-credentials.md#approval-and-departures).

```yaml
id: "ACCESS-006"
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-11-20"
recorded_at: "2026-11-21T06:42:51Z"
```

<a id="access-007"></a>

## 7. Check each token where it is read, and raise its incident there

Each participating repository runs a daily credentials check that proves its token through the same secret its workflows read, and raises, repeats and clears that repository's incidents itself, with the run's own token. An incident is one issue per repository and condition, assigned to the owner; it closes only when the condition's own test passes through the same secret.

Scope: every repository that takes part in triage, and its Triage workflow.

**Reason:** A healthy copy of a token elsewhere, in Key Vault or another repository, proves nothing about the secret a workflow reads, so the check runs where the workflow does. A workflow's own token can write issues only in its own repository, and is the one credential that never depends on the token being checked, so the incident lives there. Both sandboxes ran broken for days because nothing checked their tokens at all.

**Alternatives:** One central monitor writing every incident in a single repository was rejected: it would need a credential of its own, which could itself fail, and it couldn't read a private repository's secrets. Alerting from the Triage workflow alone was rejected: it runs only when an issue opens, so it can't repeat or warn ahead of expiry.

**Consequence:** Every participating repository carries the check and its configuration, landed from its account's `.github` like the Triage workflow. Incidents are spread across repositories, each assigned to the owner, so GitHub notifies him of each. A check that stops is caught only for public repositories, by noblefactor-engprod's watch. The workflow, its script and its configuration are written and tested in noblefactor-engprod's `workflow-templates/`, with the Triage template beside them; each account's `.github` publishes them, as [ACCESS-002](#access-002) has it, and each participating repository's copy is landed from there. [ACCESS-009](#access-009) replaces the copies of the script and its configuration.

Evidence: [#613's plan, §§ 5 and 12](../../plans/feature/613-token-alerts.md#approval-and-departures), approved on 2026-11-21 in the session `NobleFactor/noblefactor-engprod#588 | Schedule: issue tracking, iteration 2 | Coder`, and `tests/Test-CredentialsCheck`.

```yaml
id: "ACCESS-007"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-11-21"
recorded_at: "2026-11-22T00:19:40Z"
```

<a id="access-008"></a>

## 8. Check a site's Azure credentials where it deploys, and have every job that signs in report its own failure

Where a repository's variable `AZURE_STATIC_SITE` names a static site, its daily check also proves the Azure credentials the site's deployment signs in with: the service principal signs in, its secret's expiry is outside the margin, and the stored deployment token is the site's current one. The expiry is the date in the repository variable `AZURE_CREDENTIALS_EXPIRES`, set when the secret is made. Every job that signs in, with the app or to Azure, ends with two steps that check its credentials the moment it fails, and a bad one raises its alert, naming the workflow and its run. Every check of the app also proves it reaches each repository the workflows write to, from the repository variable `TOKEN_CHECK_TARGETS`, by a token GitHub mints for that repository alone.

Scope: devlore.noblefactor.com's deployment, and the workflows in devlore-cli and devlore-registry that sign in with the app.

**Reason:** #613 asks that every process depending on a token report when it can't sign in, and the daily check alone reported a workflow's failure up to a day late. The site's deployment signs in to Azure, not GitHub, so its credentials are checked where it deploys, like every other binding ([ACCESS-007](#access-007)).

**Alternatives:** Proving the app's health alone was rejected: an installation that loses one repository still mints a token for the rest, so a workflow writing there fails with nothing raised. Reading the secret's expiry from Azure was rejected: it takes a directory permission the service principal needs for nothing else. A check only daily was rejected: a workflow that fails on its credential would go unreported until the next day.

**Consequence:** The variable has to be set again whenever the secret is renewed, or the check warns of an expiry that isn't. Its alerts follow that date even while Azure can't be reached; only the sign-in's and the deployment token's wait for Azure to answer. Each signing-in job carries the two steps, landed with the check, and its own token needs `issues: write`. The steps skip a run that gets no Actions secrets, Dependabot's on any event and a fork's pull request, whose failure would otherwise look like the secrets missing. A process outside GitHub Actions isn't checked.

Evidence: [#613's plan, §§ 5.11 to 5.14 and 12](../../plans/feature/613-token-alerts.md#azure-credentials), decided on 2026-11-23 in the session `NobleFactor/noblefactor-engprod#588 | Schedule: issue tracking, iteration 2 | Coder`, and `tests/Test-CredentialsCheck`.

```yaml
id: "ACCESS-008"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-11-23"
recorded_at: "2026-11-24T14:16:37Z"
```

<a id="access-009"></a>

## 9. Run the credentials check from noblefactor-engprod, and keep no copy of it elsewhere

Every participating repository runs the credentials check's script and configuration from noblefactor-engprod's `workflow-templates/`, at `develop`. Its daily check calls noblefactor-engprod's `credentials-check.yml`, which runs with the caller's variables and the secrets the caller passes by name. Its Triage workflow, and the steps a job that signs in ends with, check `workflow-templates/` out into a folder of their own and run the script there. The repository holds those workflows, and no copy of the script or its configuration.

Scope: every repository that takes part in triage. This replaces one part of [ACCESS-007](#access-007), the copies its consequence gives each repository. The check still runs in each repository, proves the secret that repository's workflows read, and raises its incidents there.

**Reason:** The copies drifted. Each change to the check needed a pull request in every repository, and when David-Noble-at-work/.github's copy was deleted, it was still the version of 2026-11-23, though the script had changed three times since.

**Alternatives:** Landing each version in every repository was the earlier arrangement, and is how the copies drifted. Calling a workflow everywhere, as the daily check does, was rejected for the rest: a called workflow runs as a whole job, never as steps in one, and Triage and the signing-in jobs run the check as steps.

**Consequence:** A change to the check merged into `develop` reaches every repository at its next run, with no pull request there, and a mistake in it does too, so `tests/Test-CredentialsCheck` has to pass here first. The repositories of a user account can call the workflow because noblefactor-engprod is public. Each account's `.github` still publishes the Triage and daily check workflows, as [ACCESS-002](#access-002) has it. [SETUP-010](11-setting-up-an-account.decisions.md#setup-010) keeps this to NobleFactor and David-Noble-at-work.

Evidence: the Owner's direction on 2026-12-19, recorded in [#712](https://github.com/NobleFactor/noblefactor-engprod/issues/712), which also lists each repository's change, and `tests/Test-CredentialsCheck`.

```yaml
id: "ACCESS-009"
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-19"
recorded_at: "2026-12-23T03:56:52Z"
```

<a id="access-010"></a>

## 10. Check everything an operation needs before it starts, from one list

Every `star github` command, the daily Triage sweep among them, checks before its first read or write that its sign-in has every scope or permission its kind of work needs. It names all that is missing at once, with the steps that add it. What each kind of work needs is one list, `NEEDS` in the extension's `commands/access.star`. The daily credentials check proves the same scopes and permissions ahead of the work, and a new app is made with them. The tests fail when either falls short of the list, or when a command is registered without the check.

Scope: the `star github` commands, the daily sweep, the daily credentials check, the app `star github token make` creates, and `git deliver-pr finish`, which runs the same check with `star github access check` ([#742](https://github.com/NobleFactor/noblefactor-engprod/issues/742)).

**Reason:** The daily sweep failed on its first run in each account, each time for a permission nothing had checked. The app couldn't read issue types, and a user account's token met a query that needs `read:org`. Each command had named its own scopes and left out those a `gh` login always has, which a token may lack, and nothing looked at an app's permissions.

**Alternatives:** Giving a user account's token `read:org` was rejected: a user account has no teams, so star no longer asks for them. Reporting GitHub's first refusal was rejected: it finds one gap at a time, and some only after a write. Leaving each command its own list was rejected: two commands had none.

**Consequence:** An app needs Administration, read-only, in its organization, to show what it was granted, and its check takes one more request. A command that makes a new kind of request needs its permission added to the list. No check can tell that a permission is missing from the list itself, so a change to it is run with each account's own sign-in before it merges.

Evidence: the Owner's direction on 2026-12-23, recorded in [#741](https://github.com/NobleFactor/noblefactor-engprod/issues/741) with both failed runs, and `tests/Test-StarGitHub-6`, cases 262 to 277.

```yaml
id: "ACCESS-010"
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-23"
recorded_at: "2026-12-23T20:01:24Z"
```

<a id="access-011"></a>

## 11. Check that a sign-in can reach what its work needs, not only that it holds the scopes

Before a command reads or writes anything, its check makes sure that the sign-in can reach everything the work needs. Work on a whole account takes its owner: `model get`, `diff`, `backup`, `apply` and `restore`, `token make` for an organization, and a Triage sweep. A command that changes issues takes Write on each repository and project it's about to change, and refuses before its first write. An app takes every repository of its organization. Whatever is missing is named at once, with who gives it.

Scope: every `star github` command, and the kinds of work in `NEEDS` ([ACCESS-010](#access-010)), which each say whether the work takes an account's owner.

**Reason:** GitHub refuses nobody who can see part of an account. It leaves the rest out and gives no error. On 2026-12-23, a sign-in that doesn't own the organization `cli` asked for its teams and its projects, and GitHub answered that it has none. So a backup made by anyone but an owner would be short, and nothing would say so. The scopes in the list were short too: GitHub lists an organization's secrets to `admin:org` alone, a backup asked for `read:org`, and `model get` left out the secrets it wasn't shown.

**Alternatives:** Comparing a backup with the reference before saving it was rejected by the Owner: a backup saves whatever GitHub holds. Checking every repository and project of the account at the start of every command was rejected: it costs a request each time, and it refuses people for things the command doesn't touch. Leaving it to GitHub's own refusals was rejected: they come after the first write, or not at all.

**Consequence:** Work on a whole account takes one more request, about a third of a second, except for the account's own sign-in and for an app. A command that changes issues takes none, since GitHub says what may be changed with each issue and project read. `plan link` is the exception to refusing first: an error on one issue stops no other, so it reports a refused write and goes on. A fine-grained token can't do work on a whole account, because GitHub shows nobody what one can reach. A team's Write on its projects can't be checked, for the same reason.

Evidence: the Owner's direction on 2026-12-23, "the model should save whatever GitHub holds. the permissions check should ensure that the identities that matter have the permissions they need to access the model elements they need", recorded in [#745](https://github.com/NobleFactor/noblefactor-engprod/issues/745); `tests/Test-StarGitHub-6`, cases 279 to 284, and `tests/Test-StarGitHub-5`, cases 285 to 289.

```yaml
id: "ACCESS-011"
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-23"
recorded_at: "2026-12-23T23:42:51Z"
```

<a id="access-012"></a>

## 12. Name no issue, repository or project where anyone can read the daily sweep's run

The daily sweep's log and summary say how many issues it added to Triage and how many closed ones it took off ([ATTRIBUTE-007](2-attributes.decisions.md#attribute-007)), and nothing else about them. When its token lacks a permission, the log and the alert say which, and how to add it. When anything else stops it, they say that it stopped, and which command shows an owner of the account why.

Scope: `.github/workflows/triage-sweep.yml`, for each account that calls it. The comment that the sweep leaves on each issue it adds still says why it added that one.

**Reason:** The sweep reads every participating repository of an account, private ones included. It runs in noblefactor-engprod and in David-Noble-at-work's `.github`, which are public, and anyone signed in to GitHub can read a public repository's logs and issues. An error can name a repository too: when GitHub doesn't answer the request for one repository's labels, the error is that request.

**Alternatives:** Listing the public repositories' issues alone was rejected. It takes a correct answer from GitHub about every repository, every day, and it does nothing for an error's text. Running the sweep from a private repository was rejected as well: its log could then be whole, but the run and its alerts would move into a repository that holds other work.

**Consequence:** A run doesn't show which issues it added. The Triage project does, and the comment on each issue says why. To see why a sweep stopped, an owner of the account runs `star github triage sweep <account>`, which does the same work and shows its error to them alone.

Evidence: the Owner's direction on 2026-12-24 to make the public log show only counts, recorded in [#754](https://github.com/NobleFactor/noblefactor-engprod/issues/754); `tests/Test-TriageSweep`; and [Using workflow run logs](https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs), which says who can read a public repository's runs.

```yaml
id: "ACCESS-012"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-24T17:45:44Z"
```
