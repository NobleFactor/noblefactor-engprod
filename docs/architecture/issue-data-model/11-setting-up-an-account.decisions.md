---
title: "Setting up an account: decisions"
status: draft
updated: 2026-12-23
---

<a id="11-setting-up-an-account-decisions"></a>

# Setting up an account: decisions

[Architecture](11-setting-up-an-account.md)

These architecture decision records (ADRs) explain the choices behind [setting up an account](11-setting-up-an-account.md). SETUP-001, SETUP-010 and SETUP-014 record the Owner's direction. The Owner hasn't ruled on the others, which are proposals.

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
| 9 | [SETUP-009](#setup-009) | Give an account its own copies of a named list of files | Proposed |
| 10 | [SETUP-010](#setup-010) | Keep every target account independent of ours | Accepted |
| 11 | [SETUP-011](#setup-011) | Assign alerts to somebody in the account | Proposed |
| 12 | [SETUP-012](#setup-012) | Name the secrets for their purpose, not for us | Proposed |
| 13 | [SETUP-013](#setup-013) | Empty the test accounts with a tool that refuses any other | Proposed |
| 14 | [SETUP-014](#setup-014) | Take a target account, and follow its kind's process | Accepted |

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

**Context and reasons:** `star github token make` requires an Azure Key Vault, and most people have none. A second copy is one more place to protect. It isn't needed for recovery, because a lost key or token is replaced by making a new one.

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

A target organization's app may write issues and projects. It may read metadata, issue fields, issue types, members and the organization's administration. It gets no access to contents or pull requests.

**Context and reasons:** The app that `star github token make` creates may also write contents and pull requests, and the daily check demands both. No issue tracking workflow uses them. Somebody else's key shouldn't be able to change their code.

**Alternatives:** One list for every app is simpler, but lets the key that tracks issues change other people's code for no use.

**Consequences:** The app's template loses the two permissions, and so does the list that a target account's daily check holds. NobleFactor's own app and daily check keep both, for its release workflows. If NobleFactor ever makes a new app with `token make`, it adds the two by hand.

**Evidence:** `access.star` lists what the commands and workflows need. `automation-app.json` and `credentials-check.json` each list two permissions more: `contents: write` and `pull_requests: write`.

```yaml
id: SETUP-007
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T05:31:00Z'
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

### 2.9. SETUP-009: Give an account its own copies of a named list of files

An account receives the six issue forms, the Triage workflow, the daily token check and the daily sweep, with the scripts they run. The `star` extension carries them, so nothing is read from an account of ours. The daily check, the daily sweep and the scripts are kept once, in the account's `.github` repository, and its other repositories call the check there. The build leaves the account's other files and its merge settings alone.

**Context and reasons:** `model apply` copies every file in our own account's `.github` repository except the model and its Triage workflow, with our name replaced by theirs. That takes in our license, security page, quality gate and one of our plans. It also sets each repository's squash merges to use the pull request's title and description, which serves our sign-off lines. It installs neither the daily token check on each repository nor, in an organization, the daily sweep. The workflows it does install fetch our scripts each time they run, which [SETUP-010](#setup-010) rules out.

**Alternatives:**

1. Copy everything, and let the person delete what they don't want. That puts our license and policies in their name.
2. Copy nothing. That leaves the forms and checks to be made by hand.
3. Put the scripts in every repository. That's how our own copies drifted ([ACCESS-009](4-storage-and-reach.decisions.md#access-009)).
4. Keep a copy of `star` in the account too, as a release of its `.github` repository. That would remove the last download from us, at the price of a program of 110 MB to keep for each version.

**Consequences:**

1. The daily sweep installs `star` from its public release, at a fixed version, and checks it against a SHA-256 that the account's own copy holds. We can't change what runs there, but the sweep would stop if we withdrew the release.
2. The scripts keep their license notices, and the license comes with them in the same folder, `.github/issue-tracking`. The account's own license isn't touched.
3. NobleFactor and David-Noble-at-work keep their files as they are. A test fills in the extension's files with our own accounts' values and compares them with the files our accounts run, so that the two can't drift apart.
4. The short descriptions of a user account's four project copies call them copies of NobleFactor's templates, and stop saying so.

**Evidence:** On 2026-12-23, comparing the organization reference with NobleFactor-sandbox listed `LICENSE`, `NOTICE`, `README.md` and `docs/plans/feature/27-workflow-deprecations.md` among the files to add or replace. The daily check fetches its script from whichever repository and commit its own workflow is in, so it can run from an account's own repository. The Linux archive of the `star` release that our own sweep installs is 110,098,152 bytes.

```yaml
id: SETUP-009
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T05:31:00Z'
```

<a id="setup-010"></a>

### 2.10. SETUP-010: Keep every target account independent of ours

Once it's set up, a target account depends on none of ours. Everything that runs in it belongs to it, and nothing we do in our accounts reaches it. Setting one up changes nothing in ours.

**Context and reasons:** Each account already owns its model and its work ([ACCESS-001](4-storage-and-reach.decisions.md#1-keep-accounts-independent)). The workflows are the exception: every repository that takes part runs the daily check from noblefactor-engprod, at `develop` ([ACCESS-009](4-storage-and-reach.decisions.md#access-009)). The Owner directed that for the repositories of NobleFactor and David-Noble-at-work ([#712](https://github.com/NobleFactor/noblefactor-engprod/issues/712)). In somebody else's account, it would run whatever we merge with that account's credential, and it would stop if we moved or closed our repository.

**Alternatives:** Calling our workflows at one fixed commit would keep our changes out. The account would still depend on our repository, and its owner would have to allow our workflows in the account's Actions settings.

**Consequences:** This replaces ACCESS-009 for every account but NobleFactor and David-Noble-at-work, which run the check as they do. A fix reaches a target account only when its owner updates the base layer and runs the script again. [SETUP-009](#setup-009) says how an account gets its own copies, and names the one thing it still downloads.

**Evidence:** The Owner, on 2026-12-23: "Our accounts are completely decoupled from any other accounts that may adopt our issue tracking system. This, I think, is as spec'd".

```yaml
id: SETUP-010
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-23'
recorded_at: '2026-12-24T05:31:00Z'
```

<a id="setup-011"></a>

### 2.11. SETUP-011: Assign alerts to somebody in the account

In a user account, alerts are assigned to the account. In an organization, they're assigned to the person whose login is in the variable `ISSUE_TRACKING_ALERTS_TO`.

**Context and reasons:** The daily check and the daily sweep assign every alert to David-Noble-at-work, whichever account raises it. GitHub assigns only people with access to the repository, so another account's alert would have no owner, or fail.

**Alternatives:** An organization can't be assigned an issue, so it has to name somebody. Mentioning a team instead would reach everybody in it. Writing the login into the account's copy of the check would make each account's files different, and every comparison would have to allow for that.

**Consequences:** The script asks an organization who gets the alerts, and offers the person who runs it. NobleFactor and David-Noble-at-work keep the login that their own files name.

**Evidence:** `credentials-check.json` holds the login, `credentials-check.sh` passes it to `gh issue create`, and `triage-sweep.yml` has it as a default. What GitHub does with an alert assigned to somebody without access wasn't tested.

```yaml
id: SETUP-011
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T05:31:00Z'
```

<a id="setup-012"></a>

### 2.12. SETUP-012: Name the secrets for their purpose, not for us

A target organization's secrets are `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, beside the variable `ISSUE_TRACKING_CLIENT_ID`. A user account's secret stays `ADD_TO_PROJECT_PAT`.

**Context and reasons:** The names that NobleFactor uses, `NOBLEFACTOR_AUTOMATION_APP_ID` and `NOBLEFACTOR_AUTOMATION_APP_PRIVATE_KEY`, would put our name in every organization's settings, and don't say what the secrets are for.

**Alternatives:** Using NobleFactor's names costs nothing and confuses everybody else. Letting each account choose its names means passing them through every workflow.

**Consequences:** NobleFactor keeps its names. `star` and the daily check take the names from the account's own files, so both sets work.

**Evidence:** `star` takes the names from the Triage workflow's template, except in `client_id.star`, which names the app ID's secret itself. `credentials-check.sh` names both in two of its messages.

```yaml
id: SETUP-012
status: proposed
supersedes: []
proposed_by: Claude Code
approved_by: null
recorded_by: Claude Code
decided_at: null
recorded_at: '2026-12-24T05:31:00Z'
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

<a id="setup-014"></a>

### 2.14. SETUP-014: Take a target account, and follow its kind's process

The script's one input is the name of the target account. GitHub says whether it's an organization or a user account, and the script follows the process for that kind.

**Context and reasons:** GitHub gives the two kinds different things. An organization has issue types, issue fields, teams and project templates, and an app can reach its projects. In a user account, labels, the account itself, four project copies and a classic token stand in for them ([Storage and access, § 2](4-storage-and-reach.md#an-organizations-account)).

**Alternatives:** A script for each kind would repeat what the two share: the checks, the preview, the projects, the forms and the workflows. Asking the person which kind it is would ask for something GitHub already knows.

**Consequences:** One run sets up one account. Somebody with two runs the script twice, because each account has its own sign-in and its own manual steps.

**Evidence:** The Owner, on 2026-12-23: "what we want are target accounts as input. We then create projects, issue types, etc. we have a different process for individual vs organization accounts."

```yaml
id: SETUP-014
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-23'
recorded_at: '2026-12-24T05:31:00Z'
```
