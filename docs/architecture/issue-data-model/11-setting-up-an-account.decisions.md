---
title: "Setting up an account: decisions"
status: draft
updated: 2026-12-23
---

<a id="11-setting-up-an-account-decisions"></a>

# Setting up an account: decisions

[Architecture](11-setting-up-an-account.md)

These architecture decision records (ADRs) explain the choices behind [setting up an account](11-setting-up-an-account.md). SETUP-001 records the Owner's direction. The Owner hasn't ruled on the others, which are proposals.

## 1. Decision index

| # | ID | Decision | Status |
| --- | --- | --- | --- |
| 1 | [SETUP-001](#setup-001) | Ask and check everything first, then build without asking | Accepted |
| 2 | [SETUP-002](#setup-002) | Use one bash script that runs `star` commands | Proposed |
| 3 | [SETUP-003](#setup-003) | Show every change, and ask for agreement once | Proposed |
| 4 | [SETUP-004](#setup-004) | Keep no state, and read GitHub at each step | Proposed |
| 5 | [SETUP-005](#setup-005) | On GitHub Free, only an organization's public repositories take part | Proposed |
| 6 | [SETUP-006](#setup-006) | Keep the credential in GitHub alone | Proposed |
| 7 | [SETUP-007](#setup-007) | Give the app only what issue tracking uses | Proposed |
| 8 | [SETUP-008](#setup-008) | Create project views through the REST API | Proposed |
| 9 | [SETUP-009](#setup-009) | Give an account a named list of files | Proposed |
| 10 | [SETUP-010](#setup-010) | Run our workflows at one commit | Proposed |
| 11 | [SETUP-011](#setup-011) | Assign alerts to somebody in the account | Proposed |
| 12 | [SETUP-012](#setup-012) | Name the secrets for their purpose, not for us | Proposed |
| 13 | [SETUP-013](#setup-013) | Empty the test accounts with a tool that refuses any other | Proposed |

## 2. Decision records

<a id="setup-001"></a>

### 2.1. SETUP-001: Ask and check everything first, then build without asking

One interactive script takes a person through every question and every manual step before it builds anything. It pauses at each manual step, says what to do, and checks the result. Then it builds the account and asks nothing more. The Owner tests it on the two GitHub test accounts, and does the manual steps.

**Context and reasons:** GitHub leaves some steps to a person in a browser. When a build stops partway for one, the person doesn't know what else is coming, and the account is half made. With every manual step first, the build starts only when it has what it needs.

**Alternatives:** A script that pauses between build steps was the starting idea. The Owner asked for the manual steps to come first instead.

**Consequences:** Everything the build needs has to be known, and checkable, before it starts.

**Evidence:** The Owner, on 2026-12-23: "what i'm seeing is an interactive script with pauses between steps that instruct the user on any manual step they must complete. We should front-load those so that going into the scripts, we know we've got what we need." Then: "we'll do the work and test it with me on the accounts we've already got", and "the test accounts that we've already got."

```yaml
id: SETUP-001
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-23'
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-002"></a>

### 2.2. SETUP-002: Use one bash script that runs star commands

`Install-IssueTracking` is a bash script in the base layer's `.local/bin`. It uses `Declare-BashScript`, and has a manual page in mdoc(7), completions, and an exit status with a name for every ending. It asks, waits and checks. `star` commands make every change to the account that a `star` command can make.

**Context and reasons:** Setting up an account is a conversation, and an extension's `star` commands get no standard input until [devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136). A script can ask today. The rules for changing an account stay in one place, the commands.

**Alternatives:** A `star` command would match the other commands, but can't ask a question yet. A guide alone leaves every check to the person. A Go program would need its own releases.

**Consequences:** The script runs on macOS and Linux, not on Windows. `Declare-BashScript` stops with status 78 when bash is older than 5.3 or GNU getopt is missing, before the script can explain anything, so the guide names both first. When `star` can ask, the script can become a command.

**Evidence:** [MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009) records why `star github token make` never prompts. The issue was open on 2026-12-24.

```yaml
id: SETUP-002
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-003"></a>

### 2.3. SETUP-003: Show every change, and ask for agreement once

Before anything changes, the script shows what `star github model diff` finds, with what the build replaces first. For a repository that doesn't take part yet, the script itself lists what every repository gets, and names any workflow or label there that the build would replace. The person agrees once. The app or the token is made after that.

**Context and reasons:** An account that is in use may have its own forms, labels, fields and README. On NobleFactor-sandbox, on 2026-12-23, the comparison said that a build would replace its `.github` repository's README. Nobody should find that out afterward.

**Alternatives:** Asking at each change interrupts the build, against SETUP-001. Refusing an account that is in use would shut out most people. Teaching `model diff` to compare repositories that don't take part yet would keep the whole preview in one command, but adds an option to a command for the script's sake.

**Consequences:** The script knows what a repository receives, so it changes when that list does.

**Evidence:** `model diff` marks each difference `missing`, `different`, `renamed` or `extra`, says whether it's done by hand, and reads only repositories that already take part. The run of 2026-12-23 is kept with this design's evidence.

```yaml
id: SETUP-003
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-004"></a>

### 2.4. SETUP-004: Keep no state, and read GitHub at each step

The script saves nothing about its progress. Each step asks GitHub whether it's done.

**Context and reasons:** A saved record can be wrong: the account may change between runs, or the person may run the script on another machine. GitHub always knows. `star github model apply` already works this way, since it changes only what differs.

**Alternatives:** A state file would save the person's answers, at the price of trusting a file over the account.

**Consequences:** A run that stops before the build asks its questions again. A new app's private key is the one thing that waits on the machine, because GitHub shows it once.

**Evidence:** `star github token make` already keeps a new key in a folder only its owner can read until the key is stored ([MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009)).

```yaml
id: SETUP-004
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-005"></a>

### 2.5. SETUP-005: On GitHub Free, only an organization's public repositories take part

In an organization on GitHub Free, the script offers only the public repositories, and says why. On GitHub Team and GitHub Enterprise Cloud, and in a user account, private repositories take part too.

**Context and reasons:** The Triage workflow signs in with organization secrets and reads an organization variable. GitHub's documentation says that private repositories can't read either on GitHub Free. The workflow would then fail on every new issue.

**Alternatives:** The secrets and the variable could be set on each repository instead. `star` already accepts a repository's own secret when it checks, but `model apply` writes an organization's secrets only to the organization. Each new key would then touch every repository. This can come later, if people ask for it.

**Consequences:** Somebody with private repositories on GitHub Free has to change plan, or leave those repositories out.

**Evidence:** GitHub Docs, read on 2026-12-24: "Organization-level secrets and variables are not accessible by private repositories for GitHub Free." NobleFactor-sandbox is on GitHub Free with one public repository, so the proof covers this case.

```yaml
id: SETUP-005
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-006"></a>

### 2.6. SETUP-006: Keep the credential in GitHub alone

The app's private key or the user account's token is stored as a GitHub secret and nowhere else.

**Context and reasons:** `star github token make` requires an Azure Key Vault today, and most people have none. A second copy is one more place to protect. It isn't needed for recovery, because a lost key or token is replaced by making a new one.

**Alternatives:** Requiring a vault shuts most people out. Keeping a copy in a file on the machine leaves a credential lying there. The script could offer a vault as an option, but anybody who wants a copy there can make it with `star github token make --vault`.

**Consequences:** This changes [MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009) in part: `--vault` becomes optional. Without it, `token make` keeps the values in the folder it already uses, names them as `file:` sources, and the build deletes them once GitHub holds them. The rest of MODEL-009 stands.

**Evidence:** `github-token-make.star` stops when `--vault` is missing or `az` isn't signed in.

```yaml
id: SETUP-006
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-007"></a>

### 2.7. SETUP-007: Give the app only what issue tracking uses

A new organization's app may write issues and projects. It may read metadata, issue fields, issue types, members and the organization's administration. It gets no access to contents or pull requests.

**Context and reasons:** The app that `star github token make` creates may also write contents and pull requests, and the daily check demands both. No issue tracking workflow uses them. Somebody else's key shouldn't be able to change their code.

**Alternatives:** One list for everybody is simpler, but gives our workflows write access to other people's code for no use.

**Consequences:** The app's template and the daily check's list lose two permissions. NobleFactor's own app keeps both for its release workflows. If it ever lost one, the workflow that needs it would fail and say so, though the daily check no longer would.

**Evidence:** `access.star` lists what the commands and workflows need. `automation-app.json` and `credentials-check.json` each list two permissions more: `contents: write` and `pull_requests: write`.

```yaml
id: SETUP-007
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-008"></a>

### 2.8. SETUP-008: Create project views through the REST API

`star github model apply` creates each project view through GitHub's REST API, with its grouping and sorting. No step is left to do by hand after the build. A view that already exists with another grouping or sorting stays as it is, and the preview says how to change it.

**Context and reasons:** `apply` creates views through GraphQL, which takes neither a grouping nor a sorting, and leaves both for the person. That would put a manual step after the build, against SETUP-001. The REST call takes `group_by`, `vertical_group_by` and `sort_by`.

**Alternatives:**

1. Copy the projects from public templates of ours. On 2026-12-23, copies made from one organization to another kept their grouping and sorting. But the Backlog's Priority column became a plain column of the project, no longer the organization's own Priority field, so its By priority view would sort by the wrong thing.
2. Have the person set the views by hand, before the build. An organization would need one view made early for it.

**Consequences:** The REST call works only when it creates a view. The projects for each team are copies of the account's own templates, and a copy keeps its views.

**Evidence:** Proved on 2026-12-24 in NobleFactor-sandbox, on a project made for it and then deleted. One call made a view grouped by Schedule and sorted by Step. Another made a view sorted by the organization's own Priority field. GraphQL read both back as asked. A user account has a REST call of its own, with the same inputs, which wasn't tried.

```yaml
id: SETUP-008
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-009"></a>

### 2.9. SETUP-009: Give an account a named list of files

An account receives the six issue forms, the Triage workflow, the daily token check and the daily sweep. The reference model names each one. Nothing else in our `.github` repository is copied, and the build leaves the account's merge settings alone.

**Context and reasons:** `model apply` copies every file in the source account's `.github` repository except the model and its own Triage workflow, with our name replaced by theirs. That takes in our license, security page, quality gate and one of our plans. It also sets each repository's squash merges to use the pull request's title and description, which serves our sign-off lines. It installs neither the daily token check on each repository nor, in an organization, the daily sweep.

**Alternatives:** Copying everything and letting the person delete what they don't want puts our license and policies in their name. Copying nothing leaves the forms and checks to be made by hand.

**Consequences:** `files_from` in the references becomes a list of files. NobleFactor and David-Noble-at-work keep their other files, which `apply` no longer compares.

**Evidence:** On 2026-12-23, comparing the organization reference with NobleFactor-sandbox listed `LICENSE`, `NOTICE`, `README.md` and `docs/plans/feature/27-workflow-deprecations.md` among the files to add or replace.

```yaml
id: SETUP-009
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-010"></a>

### 2.10. SETUP-010: Run our workflows at one commit

Every workflow of ours that an account runs names one commit of noblefactor-engprod, by its full SHA: the commit of the base layer that ran the setup. It moves when the owner updates the base layer and runs the script again. NobleFactor and David-Noble-at-work follow `develop`.

**Context and reasons:** The shared workflows run with the account's credential. They name `develop` today, so whatever we merge runs at once in every account. Another account's owner should choose when our code changes, and be able to read what runs.

**Alternatives:** A release tag reads better, but noblefactor-engprod has no releases or tags, and a tag can be moved. `develop` everywhere is simpler for us, and asks others to trust every merge. Copying the workflows into each account would leave old copies behind, which is why the copies were retired ([#712](https://github.com/NobleFactor/noblefactor-engprod/issues/712)).

**Consequences:** A fix reaches another account only when its owner takes it. The script stops when the base layer has local changes, or a commit that GitHub doesn't have. Our own accounts run each change first.

**Evidence:** On 2026-12-24 the repository had no releases and no tags. The called workflows already check themselves out at the commit they were called at, so one reference covers the script and its settings. The Triage workflow fetches the same script itself, from `develop`, so its template takes the commit too.

```yaml
id: SETUP-010
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-011"></a>

### 2.11. SETUP-011: Assign alerts to somebody in the account

In a user account, alerts are assigned to the account. In an organization, they're assigned to the person whose login is in the variable `ISSUE_TRACKING_ALERTS_TO`.

**Context and reasons:** The daily check and the daily sweep assign every alert to David-Noble-at-work, whichever account raises it. GitHub assigns only people with access to the repository, so another account's alert would have no owner, or fail.

**Alternatives:** An organization can't be assigned an issue, so it has to name somebody. Mentioning a team instead would reach everybody in it.

**Consequences:** NobleFactor sets the variable before the fixed name goes away. The script asks an organization who gets the alerts, and offers the person who runs it.

**Evidence:** `credentials-check.json` holds the login, `credentials-check.sh` passes it to `gh issue create`, and `triage-sweep.yml` has it as a default. What GitHub does with an alert assigned to somebody without access wasn't tested.

```yaml
id: SETUP-011
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-012"></a>

### 2.12. SETUP-012: Name the secrets for their purpose, not for us

An organization's secrets are `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, beside the variable `ISSUE_TRACKING_CLIENT_ID`. A user account's secret stays `ADD_TO_PROJECT_PAT`.

**Context and reasons:** Today's names, `NOBLEFACTOR_AUTOMATION_APP_ID` and `NOBLEFACTOR_AUTOMATION_APP_PRIVATE_KEY`, put our name in every organization's settings, and don't say what the secrets are for.

**Alternatives:** Keeping the names costs nothing and confuses everybody else. Letting each account choose its names means passing them through every workflow.

**Consequences:** The shared workflows take both sets of names until NobleFactor changes over. It does that when it rotates its key, due on 2027-02-04, because GitHub never shows a secret's value and a new secret needs a new key anyway. On 2026-12-24, 21 workflow files in six of its repositories used the old names, some for work other than issue tracking.

**Evidence:** `star` takes the names of the secrets from the Triage workflow's template, except in `client_id.star`, which names the app ID's secret itself.

```yaml
id: SETUP-012
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```

<a id="setup-013"></a>

### 2.13. SETUP-013: Empty the test accounts with a tool that refuses any other

`Clear-TestAccount`, in this repository's `bin/`, empties a GitHub test account before a proof. Its source names the two test accounts, and it refuses any other. It lists what it will delete, and asks the person to type the account's name.

**Context and reasons:** The proof has to start from an empty account, and both test accounts hold November's setup. GitHub can't make a new account from a script, and a deleted organization's name can't be used again for 90 days. So the accounts are emptied instead of replaced.

**Alternatives:** Emptying them by hand takes long and misses things. A general tool that takes any account's name could empty a real one.

**Consequences:** The tool deletes the projects, templates, types, fields and labels that a setup made, and its workflows, secrets and variables. It renames the `.github` repository, because deleting one takes a permission our sign-ins don't have. The app or the token, the repositories and their issues stay, so an emptied account isn't quite a new one.

**Evidence:** GitHub Docs give the 90 days. The Owner keeps both accounts for this proof, in the words quoted in SETUP-001. Renaming a `.github` repository wasn't tried.

```yaml
id: SETUP-013
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T04:06:00Z'
```
