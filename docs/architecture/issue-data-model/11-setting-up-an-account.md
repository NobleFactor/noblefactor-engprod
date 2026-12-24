---
title: "Setting up an account"
status: draft
updated: 2026-12-23
---

<a id="11-setting-up-an-account"></a>

# Setting up an account

[Up: Issue data model](index.md) · [Decisions](11-setting-up-an-account.decisions.md) · [Roadmap](../../roadmaps/issue-tracking-setup.md)

Anyone can set up this issue tracking system on a GitHub account they own, an organization or a user account, by running one script: `Install-IssueTracking`. The script asks every question and has every manual step done first, and checks each with GitHub. Then it builds the account and asks nothing more.

## 1. Goals

The system is for somebody outside Noble Factor who owns a GitHub account and wants to track work the way we do. It ships with the [agentic workstation](../agentic-developer-workstation.md).

| # | Goal | What it means for the person |
| --- | --- | --- |
| 1 | Nothing starts half ready | The build begins only when everything it needs is there |
| 2 | No surprises | They see what the build adds and replaces before they agree to it |
| 3 | Safe to stop | They can stop at any point, and running the script again carries on |
| 4 | Little to trust | Our code gets only the permissions it uses, and changes only when they say so |
| 5 | Free to leave | They can take the system out and keep their issues |

[Schedule: issue tracking setup design (#752)](https://github.com/NobleFactor/noblefactor-engprod/issues/752) names the Owner, the Developer, the Technical Reviewer and the Standards Auditor.

## 2. Constraints

| # | Constraint | Source |
| --- | --- | --- |
| 1 | Approving a sign-in, confirming and installing a GitHub App, and making a classic token each take a person in a browser | GitHub's API has no call for them |
| 2 | On GitHub Free, an organization's private repositories can't read its secrets or variables | [Using secrets in GitHub Actions](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets) |
| 3 | GitHub sets a project view's grouping and sorting only when its REST API creates the view. No call changes them afterward | [GitHub's REST API description](https://github.com/github/rest-api-description), and the proof in [SETUP-008](11-setting-up-an-account.decisions.md#setup-008) |
| 4 | In an organization, a repository takes part when a team has the Maintain role on it, and each such team has projects of its own | [Storage and access, § 1](4-storage-and-reach.md#accounts-organizations-and-individuals) |
| 5 | A repository can call a workflow in our public repository only where its own and its organization's Actions settings allow it | [Reusing workflow configurations](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations) |
| 6 | A `star` command can't ask a question | [devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136) |
| 7 | The base layer's scripts need bash 5.3 or later and GNU getopt | [Declare-BashScript](../../../Home/common/.local/bin/Declare-BashScript) |

## 3. Scope

One run sets up issue tracking on one account. The script needs the base layer, which brings `star`'s GitHub commands. The base layer's [own instructions](../../../README.md#deploying-it) say how to install it. The script never creates an account, changes an issue, or touches a repository's files outside `.github/`.

The person who runs it owns the account, as every command that works on a whole account requires ([ACCESS-011](4-storage-and-reach.decisions.md#access-011)).

| # | Account on github.com | Repositories that can take part |
| --- | --- | --- |
| 1 | Organization on GitHub Team or Enterprise Cloud | Public and private |
| 2 | Organization on GitHub Free | Public |
| 3 | User account, on any plan | Public and private |

GitHub Enterprise Server isn't supported.

## 4. Components

The script does the asking, and `star` commands do the work, so the rules for changing an account have one home.

```mermaid
flowchart LR
    before["Before you start<br/>what it will need"] --> ready["Get ready<br/>questions, manual steps, preview"]
    ready --> agree{"The person agrees?"}
    agree -->|no| stop["Nothing on GitHub has changed"]
    agree -->|yes| token["The app or the token<br/>made and checked"]
    token --> build["Build<br/>asks nothing"]
```

| # | Component | What it does |
| --- | --- | --- |
| 1 | `Install-IssueTracking` | Asks, instructs, waits, checks, and runs the commands below in order |
| 2 | `star github access check` | Says whether the sign-in can do the work |
| 3 | `star github model diff` | Compares the account with the reference model for its kind |
| 4 | `star github token make` | Makes and checks an organization's app or a user account's token |
| 5 | `star github model apply` | Makes the changes |
| 6 | The shared workflows | Check the token every day, and add issues that missed Triage |
| 7 | The setup guide, `docs/guides/issue-tracking-setup.md` | Says what to prepare, what each manual step means, and how to take the system out |
| 8 | `Clear-TestAccount` | Empties a GitHub test account before a proof. It's a tool of this repository, not part of the base layer |

### 4.1 The script's interface

```text
Install-IssueTracking [-h | --help] account
```

The script needs a terminal, because it asks. It takes no other option.

| # | Exit status | When |
| --- | --- | --- |
| 1 | 0 EX_OK (successful termination) | The account is set up |
| 2 | 64 EX_USAGE (command line usage error) | The account's name is missing or wrong, or there is no terminal to ask in |
| 3 | 69 EX_UNAVAILABLE (service unavailable) | A tool is missing |
| 4 | 70 EX_SOFTWARE (internal software error) | The account reads back different from what the build made |
| 5 | 75 EX_TEMPFAIL (temporary failure) | The person stopped, or GitHub didn't answer. Running it again carries on |
| 6 | 77 EX_NOPERM (permission denied) | The sign-in isn't the owner's, or lacks a permission |
| 7 | 78 EX_CONFIG (configuration error) | The account, its plan or its settings can't be supported |
| 8 | 130 (interrupted by SIGINT) | Somebody pressed Control-C |

## 5. How it runs

### 5.1 Before you start

The script prints what it will need and asks whether to go on:

1. An account the person owns.
2. The repositories that will take part.
3. In an organization, somebody to get the alerts.
4. A few minutes in a browser, to approve a sign-in and to make the app or the token.

### 5.2 Get ready

The script takes these steps in order. At each, it first checks whether the step is already done. If not, it says exactly what to do, waits for the person, and checks again.

| # | Step | Who does it | How the script checks it |
| --- | --- | --- | --- |
| 1 | Have `star` with its GitHub commands, `gh`, `git` and `jq` | The person installs what's missing | Each runs |
| 2 | Sign `gh` in as the account's owner | The person, in a browser | `star github access check <account> --for configure` |
| 3 | Choose the repositories and, in an organization, who gets the alerts | The person | Each repository and login exists |
| 4 | Fix each setting that would stop the build: issues turned off on a repository, projects turned off for the organization, or Actions that can't use our public workflows | The person, on the page the script names | Reads the setting again |
| 5 | Read the preview, do whatever it marks as done by hand, and agree | The person | Compares the account again |
| 6 | Make the organization's app, or the user account's token | The person, in a browser | Its account, its permissions or scopes, and that an app reaches every repository |

**Repositories.** In an organization, every repository that a team maintains takes part, and each of those teams gets projects of its own. The script lists them, then asks which others to add and which team maintains them. It makes that team if there isn't one. On GitHub Free, it offers only public repositories, and says why. In a user account, it asks which repositories take part.

**The preview** comes from `star github model diff`. It puts first what the build replaces: a file, field, view or setting that the account already has and that differs. For a repository that doesn't take part yet, the script adds what every repository gets, and names any workflow or label there that the build would replace.

The person agrees once, after the preview. Making the app or the token comes after that, because it's the first step that changes anything on GitHub.

### 5.3 Build

The build asks nothing. It does these in order:

1. Gives each added repository its team, or the topic `issue-model` in a user account.
2. Runs `star github model apply`, which makes the types and fields or the labels, the projects and their views, the files and workflows, the variables and the secrets.
3. Deletes the app's key from this machine once GitHub holds it.
4. Runs the daily token check on each repository and the daily sweep, and waits for each to pass.
5. Compares the account with the reference model again, and finds nothing left.

It ends by saying where to open the first issue, and when a user account's token expires.

### 5.4 Stopping and running again

The script keeps no state of its own. Each step asks GitHub whether it's already done, so a second run skips what's finished and carries on. A run that stops before the build asks its questions again.

One thing waits on the machine: a new app's private key, in a folder that only the person can read, until GitHub holds it. When GitHub refuses a change partway through, the script says what it made and what it didn't. It never takes anything back.

### 5.5 Taking an update

The person updates the base layer and runs the script again. The preview shows what changed, and the build makes only those changes. Files and workflows change through pull requests that the build merges, as [Model commands](6-the-asset-and-its-sync.md#61-merging) has it.

### 5.6 Taking the system out

The guide lists what to remove, and nothing else has to go:

1. The Triage workflow and the daily token check on each repository, and the daily sweep.
2. The secrets and variables in section 6.
3. The organization's app, or the user account's token.

The issues, projects, types, fields, labels and forms stay, and work as plain GitHub features.

## 6. What an account receives

| # | What | Where |
| --- | --- | --- |
| 1 | Issue types and fields | An organization |
| 2 | Labels for types and attributes | Each repository that takes part, in a user account |
| 3 | The Triage, Backlog, Schedule and Scenario projects: a template of each, and one of each for every team or for the user account | The account |
| 4 | The six issue forms | The account's public `.github` repository, made if it's missing |
| 5 | The Triage workflow and the daily token check | Each repository that takes part |
| 6 | The daily Triage sweep | The account's `.github` repository, which takes part like any other |
| 7 | The secrets `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, and the variables `ISSUE_TRACKING_CLIENT_ID` and `ISSUE_TRACKING_ALERTS_TO` | An organization |
| 8 | The secret `ADD_TO_PROJECT_PAT` | Each repository that takes part, in a user account |
| 9 | The variable `TRIAGE_PROJECT_URL` | Each repository that takes part |

An account receives nothing else of ours. Our license, contributing, security and support pages, pull request template, quality gate and plans stay with us, and so does the way we merge pull requests.

## 7. Credentials and trust

**The app** belongs to the organization and is installed on all its repositories. It may write issues and projects, and may read metadata, issue fields, issue types, members and the organization's administration. It has no access to code.

**The token** belongs to the user account. It has the `repo` and `project` scopes, because GitHub gives a user account's projects to nothing narrower ([credentials guide, § 10](../../reference/issue-tracking-credentials.md#why)).

GitHub alone holds the app's key or the token. The person types a token at a prompt that doesn't show it. No value appears in a command's arguments, the output or a log.

**Our workflows run with that credential,** so each names one commit of noblefactor-engprod, by its full SHA, which the person can read. It's the commit of the base layer that ran the setup. It moves only when they run the script again. NobleFactor and David-Noble-at-work follow `develop` instead, so that a change reaches our own accounts first.

**Alerts** are issues in the repository they concern. In a user account, they're assigned to the account. In an organization, they're assigned to the person it names in `ISSUE_TRACKING_ALERTS_TO`.

## 8. Architecture decisions

Each architecture decision record (ADR) is in the [decisions companion](11-setting-up-an-account.decisions.md).

| # | Decision | Status |
| --- | --- | --- |
| 1 | [SETUP-001](11-setting-up-an-account.decisions.md#setup-001): Ask and check everything first, then build without asking | Accepted |
| 2 | [SETUP-002](11-setting-up-an-account.decisions.md#setup-002): Use one bash script that runs `star` commands | Proposed |
| 3 | [SETUP-003](11-setting-up-an-account.decisions.md#setup-003): Show every change, and ask for agreement once | Proposed |
| 4 | [SETUP-004](11-setting-up-an-account.decisions.md#setup-004): Keep no state, and read GitHub at each step | Proposed |
| 5 | [SETUP-005](11-setting-up-an-account.decisions.md#setup-005): On GitHub Free, only an organization's public repositories take part | Proposed |
| 6 | [SETUP-006](11-setting-up-an-account.decisions.md#setup-006): Keep the credential in GitHub alone | Proposed |
| 7 | [SETUP-007](11-setting-up-an-account.decisions.md#setup-007): Give the app only what issue tracking uses | Proposed |
| 8 | [SETUP-008](11-setting-up-an-account.decisions.md#setup-008): Create project views through the REST API | Proposed |
| 9 | [SETUP-009](11-setting-up-an-account.decisions.md#setup-009): Give an account a named list of files | Proposed |
| 10 | [SETUP-010](11-setting-up-an-account.decisions.md#setup-010): Run our workflows at one commit | Proposed |
| 11 | [SETUP-011](11-setting-up-an-account.decisions.md#setup-011): Assign alerts to somebody in the account | Proposed |
| 12 | [SETUP-012](11-setting-up-an-account.decisions.md#setup-012): Name the secrets for their purpose, not for us | Proposed |
| 13 | [SETUP-013](11-setting-up-an-account.decisions.md#setup-013): Empty the test accounts with a tool that refuses any other | Proposed |

## 9. Quality and proof

| # | Situation | Required result |
| --- | --- | --- |
| 1 | Something the build needs is missing | The script names it and waits. It builds nothing |
| 2 | The person doesn't agree to the preview | Nothing on GitHub has changed |
| 3 | The account already has a form, field, view or workflow of the same name | The preview names it, and says whether the build replaces it or the person changes it |
| 4 | A run stops at any point | Running it again finishes, and makes nothing twice |
| 5 | The build ends | A comparison finds nothing left, and an issue opened from a form reaches Triage |
| 6 | The app or the token lacks a permission | The script names each one before the build |
| 7 | We merge a change to a shared workflow | No other account runs it until its owner runs the script again |
| 8 | Somebody searches a new account for our name | They find it only in the address of our repository, which the workflows call and their comments cite |

The tests run the script against the stand-in for GitHub, for both kinds of account. They can't show what GitHub itself does, so the proof runs on two GitHub test accounts: the organization NobleFactor-sandbox and the user account David-Noble-at-work-sandbox. They hold no other work, and are there to prove that the system can be built on an empty account of each kind.

1. `Clear-TestAccount` empties the account. It refuses any other.
2. The Owner runs the script and does the manual steps.
3. An issue opened from its form reaches Triage, moves to the Backlog and onto a schedule, and closes with its evidence.

## 10. Risks and open choices

| # | Risk or open choice | What settles it |
| --- | --- | --- |
| 1 | GitHub made a grouped and sorted view through its REST API in an organization. A user account has a call of its own, which nobody has tried | The roadmap's third increment, on David-Noble-at-work-sandbox |
| 2 | An organization can't leave out a repository that a team maintains, or keep such a team from getting projects | The Owner's ruling. A mark on each repository, as user accounts have, would allow it |
| 3 | The build's pull requests say `Assisted-by: Claude Code`, whoever runs it | [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614), before anybody outside Noble Factor runs the script |
| 4 | A repository's rules can stop even an owner from merging | The build stops with its pull request open, and says so |
| 5 | The oldest `gh` that works isn't known, and accounts that an enterprise manages for its users aren't tested | The tests settle the first before the guide names a version. The guide names the second as untested |

## 11. Delivery references

[Anyone can set up our issue tracking system on a GitHub account they own (#748)](https://github.com/NobleFactor/noblefactor-engprod/issues/748) delivers this design. The [roadmap](../../roadmaps/issue-tracking-setup.md) orders the work, and says what the first version leaves out.
