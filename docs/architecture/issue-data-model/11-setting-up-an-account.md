---
title: "Setting up an account"
status: draft
updated: 2026-12-23
---

<a id="11-setting-up-an-account"></a>

# Setting up an account

[Up: Issue data model](index.md) · [Decisions](11-setting-up-an-account.decisions.md) · [Roadmap](../../roadmaps/issue-tracking-setup.md)

Give `Install-IssueTracking` a target account, an organization or a user account that you own, and it sets up this issue tracking system there. Each kind of account has a process of its own. The script asks its questions, shows everything that will change, and takes you through the manual steps, checking each with GitHub. Then it creates the projects, the issue types or labels, the forms and the workflows, and asks nothing more.

From then on, the target account depends on none of ours. Everything that runs in it is its own copy, and nothing we do in our accounts reaches it.

## 1. Goals

The system is for somebody outside Noble Factor who owns a GitHub account and wants to track work the way we do. It ships with the [agentic workstation](../agentic-developer-workstation.md).

| # | Goal | What it means for the person |
| --- | --- | --- |
| 1 | No surprises | They see every change before they agree to it, and the build makes those and no others |
| 2 | Nothing starts half ready | The build begins only when everything it needs is there |
| 3 | Safe to stop | They can stop at any point. Running the script again carries on, and makes nothing twice |
| 4 | Their work stays theirs | The issues they already have stay as they are, unless they choose to bring them in |
| 5 | Independent | Their account runs its own copies, which change only when they run the script again |
| 6 | Little to trust | The app or the token gets the least that GitHub allows for issue tracking, and only the repositories that take part can use it |
| 7 | Free to leave | They can take the system out and keep their issues |

[Schedule: issue tracking setup design (#752)](https://github.com/NobleFactor/noblefactor-engprod/issues/752) names the Owner, the Developer, the Technical Reviewer and the Standards Auditor.

## 2. Constraints

| # | Constraint | Source |
| --- | --- | --- |
| 1 | Approving a sign-in, confirming and installing a GitHub App, and making a classic token each take a person in a browser | GitHub's API has no call for them |
| 2 | On GitHub Free, an organization's private repositories can't read its secrets or variables | [Using secrets in GitHub Actions](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets) |
| 3 | GitHub sets a project view's grouping and sorting only when its REST API creates the view. No call changes them afterward | [GitHub's REST API description](https://github.com/github/rest-api-description), and the proof in [SETUP-008](11-setting-up-an-account.decisions.md#setup-008) |
| 4 | No call pins a field to an issue type. A new organization has the pins that our model asks for, because GitHub makes them | [Managing issue fields](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/managing-issue-fields), and [SETUP-016](11-setting-up-an-account.decisions.md#setup-016) |
| 5 | An organization can keep its workflows from using GitHub's own actions, and can require each action to be named by its full commit SHA | [Disabling or limiting GitHub Actions for your organization](https://docs.github.com/en/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization) |
| 6 | Where a repository and its organization each have a secret of the same name, a workflow gets the repository's | [Secrets reference](https://docs.github.com/en/actions/reference/security/secrets) |
| 7 | Anybody signed in to GitHub can read the run logs of a public repository | [Using workflow run logs](https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs) |
| 8 | A repository with issue forms of its own shows none of the account's default forms, and a repository without any shows them all | [Creating a default community health file](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file) |
| 9 | GitHub turns off a public repository's scheduled workflows after 60 days without activity in it | [Events that trigger workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) |
| 10 | A `star` command can't ask a question | [devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136) |
| 11 | The base layer's scripts need bash 5.3 or later and GNU getopt | [Declare-BashScript](../../../Home/common/.local/bin/Declare-BashScript) |

## 3. Scope

One run sets up issue tracking on one target account. The script needs the base layer, which brings `star`'s GitHub commands. The base layer's [own instructions](../../../README.md#deploying-it) say how to install it. The script never creates an account, and never touches a repository's files outside `.github/`.

The person who runs it owns the account, as every command that works on a whole account requires ([ACCESS-011](4-storage-and-reach.decisions.md#access-011)).

| # | Account on github.com | Repositories that can take part |
| --- | --- | --- |
| 1 | Organization on GitHub Team or Enterprise Cloud | Public and private |
| 2 | Organization on GitHub Free | Public |
| 3 | User account, on any plan | Public and private |

An account can have any number of repositories and projects. Four kinds aren't supported:

1. GitHub Enterprise Server.
2. An account of an enterprise that manages its users, because it can't have a public repository.
3. An account whose `.github` repository has to stay private, because the other repositories call workflows in it.
4. NobleFactor and David-Noble-at-work, which run their workflows from noblefactor-engprod. The script refuses both.

## 4. Components

The script does the asking, and `star` commands do the work, so the rules for changing an account have one home.

```mermaid
flowchart LR
    target["Target account"] --> questions["Questions"]
    questions --> preview["Preview<br/>every change"]
    preview --> agree{"The person agrees?"}
    agree -->|no| stop["Nothing on GitHub has changed"]
    agree -->|yes| hand["Manual steps<br/>each one checked"]
    hand --> build["Build<br/>asks nothing"]
```

| # | Component | What it does |
| --- | --- | --- |
| 1 | `Install-IssueTracking` | Asks, instructs, waits, checks, and runs the commands below in order |
| 2 | `star github access check` | Says whether the sign-in can do the work |
| 3 | `star github model diff` | Makes the preview: compares the account, including the repositories that will take part, with the reference model for its kind |
| 4 | `star github token make` | Makes and checks an organization's app or a user account's token |
| 5 | `star github model apply` | Makes the changes in the preview, and no others |
| 6 | The `star` extension's files | Hold the reference models, and the forms, workflows and scripts that an account receives |
| 7 | The account's own workflows | Put new issues in Triage, check the token every day, and add issues that missed Triage |
| 8 | The setup guide, `docs/guides/issue-tracking-setup.md` | Says what to prepare, what each manual step means, and how to take the system out |
| 9 | `Clear-TestAccount` | Empties a GitHub test account before a proof. It's a tool of this repository, not part of the base layer |

### 4.1 The script's interface

```text
Install-IssueTracking [-h | --help] account
```

The account is the target. GitHub says whether it's an organization or a user account, so the person doesn't have to. The script needs a terminal, because it asks. It takes no other option.

| # | Exit status | When |
| --- | --- | --- |
| 1 | 0 EX_OK (successful termination) | The account is set up |
| 2 | 64 EX_USAGE (command line usage error) | The account's name is missing or wrong, or there is no terminal to ask in |
| 3 | 69 EX_UNAVAILABLE (service unavailable) | A tool is missing |
| 4 | 70 EX_SOFTWARE (internal software error) | The account reads back different from the preview |
| 5 | 75 EX_TEMPFAIL (temporary failure) | The person stopped, GitHub didn't answer, or the account changed after the preview. Running it again carries on |
| 6 | 77 EX_NOPERM (permission denied) | The sign-in isn't the owner's, or lacks a permission |
| 7 | 78 EX_CONFIG (configuration error) | The account, its plan or its settings can't be supported |
| 8 | 130 (interrupted by SIGINT) | Somebody pressed Control-C |

## 5. How it runs

The first two parts only read. Nothing on GitHub changes until the person agrees to the preview.

### 5.1 The questions

The script says what it will need: an account the person owns, a few minutes in a browser, and the answers below. It checks that `star` with its GitHub commands, `gh`, `git` and `jq` each run. It has the person sign `gh` in as the account's owner, and checks that with `star github access check <account> --for configure`. Then it asks:

| # | Question | Organization | User account |
| --- | --- | --- | --- |
| 1 | Which repositories take part? | Each needs one team with the Maintain role. Where there is none, the person names the team, and the build makes it if it isn't there | Any that the account owns |
| 2 | Who gets the alerts? | Somebody GitHub can assign an issue to in every one of those repositories | Nobody to name, because the account gets them |
| 3 | What about the open issues already there? | Leave them alone, or bring them in. The script says how many there are | The same |

On GitHub Free, the script offers an organization's public repositories only, and says why.

### 5.2 The preview

The preview comes from `star github model diff`. It lists every change, in this order:

1. **What the build replaces.** Each label, field, view, project, secret, variable, file or setting that the account already has and that will differ.
2. **What the person does by hand,** from [section 5.3](#53-the-manual-steps).
3. **What the build makes.** The projects of a new team, and the account's `.github` repository if it's missing, are in this list too. So is the number of open issues that will get a Triage row and a comment, if the person chose to bring them in.
4. **What stays, although our model doesn't have it.** A view or a label of the account's own, for example.

It also names what would stop the build. For each of these, the person leaves that repository out, or takes on the fix as a manual step, which comes after they agree:

1. A rule that keeps an owner from merging, such as a review by somebody else.
2. A repository that more than one team maintains, because its issues go to one team.
3. A repository's own secret or variable that a workflow would get instead of the organization's.
4. A `.github` repository that is private. This one can't be left out.

The person agrees once. That covers the list and nothing else. Before each change, the build makes sure that the account still reads as the preview showed. If it doesn't, the build stops there, and the next run shows a new preview.

<a id="53-the-manual-steps"></a>

### 5.3 The manual steps

The script takes the person through each step that the preview named. It says exactly what to do, waits, and checks the result with GitHub before it goes on.

| # | Step | Organization | User account | How the script checks it |
| --- | --- | --- | --- | --- |
| 1 | Change what would stop the build | Issues or projects that are turned off, Actions settings that would stop the workflows, and whatever the preview named | Issues or Actions that are turned off, and whatever the preview named | Reads it again |
| 2 | Pin fields to issue types | Only where somebody has removed GitHub's default types or fields. The script makes those first, because a field can't be pinned to a type that isn't there | None | Reads the pins |
| 3 | Group or sort an existing view | Only where a view of the same name has another grouping or sorting | The same | Reads the view |
| 4 | Make the credential, in a browser | A GitHub App: confirm it, then install it on all the organization's repositories | A classic token, typed at a prompt that doesn't show it | Its account, its permissions or scopes, its expiry, and that an app reaches every repository |

### 5.4 The build

The build asks nothing. It does these in order:

1. Makes the account's public `.github` repository, if it's missing.
2. Marks each repository that takes part with the topic `issue-model`, and in an organization gives it its team.
3. Makes the types and fields or the labels, then the projects and their views.
4. Stores the secrets and variables.
5. Adds the files to each repository through a pull request, and merges it.
6. Runs the daily check in each repository and the daily sweep, and waits for each to pass.
7. Reads everything back, and deletes the credential from this machine.

The setup is done when everything in the preview reads back as shown, and every check has passed with the new credential. What the account kept of its own doesn't count against it. The script ends by saying where to open the first issue, and when a user account's token expires.

### 5.5 Stopping and running again

The script keeps one thing on the machine: the app's ID and key, or the token. They're in a folder that only the person can read, until the build ends. For everything else it reads GitHub, so the next run shows a preview of what's left.

| # | A run stopped | What the next run does |
| --- | --- | --- |
| 1 | Before the person agreed | Starts over. Nothing has changed |
| 2 | After GitHub made the app and before its key arrived, which GitHub allows an hour for | Opens the organization's list of apps, and has the person generate a key on the app's page |
| 3 | With the key or the token on this machine | Carries on with it. On another machine, the person generates another key, or types the token again |
| 4 | After making a project and before finishing it | Finds it by its name and by its short description, which says that it's being set up, and finishes it |
| 5 | With a pull request open | Finds it by its branch, whose name comes from the content of the change, and finishes it |
| 6 | With some repositories done | Does the others |

The build's branches are named `issue-tracking/` and the first 12 digits of the change's SHA-256. It touches no other branch, and stops if one of these holds anything else. When GitHub refuses a change partway through, the script says what it made and what it didn't. It never takes anything back.

### 5.6 Renewing the key or the token

On an account that's set up, the script offers to renew the app's key or the token. It makes the new one, stores it everywhere, and runs the daily check with it. Only then does it have the person delete the old one, on GitHub's page. The daily check raises an alert 14 days before a token expires.

### 5.7 Taking an update

The person updates the base layer and runs the script again. The preview shows what changed, and the build makes only those changes. Files change through pull requests in their account that the build merges, as [Model commands](6-the-asset-and-its-sync.md#61-merging) has it. Nothing updates itself.

### 5.8 Taking the system out

Everything that the setup adds is named for issue tracking, so it's easy to find. The guide lists what to remove, and nothing else has to go:

1. In each repository, the files whose names begin with `issue-tracking`, and in the `.github` repository, the folder `.github/issue-tracking`.
2. The secrets and variables whose names begin with `ISSUE_TRACKING`.
3. The organization's app, or the user account's token, once nothing else uses it.

The issues, projects, types, fields and labels stay, and work as plain GitHub features.

<a id="6-what-an-account-receives"></a>

## 6. What an account receives

| # | What | Organization | User account |
| --- | --- | --- | --- |
| 1 | Types: Epic, Feature, Task, Bug, Schedule and Scenario | Issue types | Labels on each repository that takes part |
| 2 | Attributes: Priority, Severity, Effort, Area and Resolution | Issue fields, with a start date and a target date as well | Labels on each repository that takes part |
| 3 | The Triage, Backlog, Schedule and Scenario projects | A template of each, and one of each for every team whose repositories take part | A copy of each to make others from, and one of each for the account |
| 4 | Secrets | `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, which only the repositories that take part can read | `ISSUE_TRACKING_TOKEN`, on each repository that takes part |
| 5 | Variables for the account | `ISSUE_TRACKING_CLIENT_ID` and `ISSUE_TRACKING_ALERTS_TO`, for the same repositories | None |
| 6 | Variables for a repository | `ISSUE_TRACKING_TRIAGE_PROJECT` on each that takes part, and `ISSUE_TRACKING_SINCE` on `.github`, the date from which the sweep looks at issues | The same |

### 6.1 The files

Every file is under `.github/` in a repository of the account, and its name begins with `issue-tracking`, so none replaces a file that the account has. The script fills in the account's name and kind, and names each of GitHub's own actions by its full commit SHA.

| # | File | In which repositories | When it runs | What it does |
| --- | --- | --- | --- | --- |
| 1 | `ISSUE_TEMPLATE/issue-tracking-<type>.yml`, six forms | Each that takes part | Somebody opens an issue | Asks for what triage needs, and sets the issue's type, or its label in a user account |
| 2 | `workflows/issue-tracking-triage.yml` | Each that takes part | An issue is opened or transferred | Puts the issue in Triage, and fills in its Area and Severity. When it can't, it raises an alert |
| 3 | `workflows/issue-tracking-check.yml` | Each that takes part | Every day, and by hand | Calls file 4, and passes it this account's credential by name and nothing else |
| 4 | `workflows/issue-tracking-shared-check.yml` | `.github` | Only when file 3 calls it | Proves the credential, and raises or closes alerts in the repository that called it |
| 5 | `workflows/issue-tracking-sweep.yml` | `.github` | Every day, and by hand | Adds each issue that missed Triage, and comments on it to say why |
| 6 | `issue-tracking/`, a folder | `.github` | Files 2, 4 and 5 use it | Holds the check's script and settings, the `star` commands and reference data that the sweep runs, the SHA-256 of the `star` release, and our license |

The `.github` repository takes part like any other, so it has files 1 to 3 as well. An organization's workflows sign in with the app, and a user account's with the token. The script writes that into each file, so no scheduled run has to be told which kind it's for.

An account receives nothing else of ours. Our own license page, contributing, security and support pages, pull request template, quality gate and plans stay with us, and so does the way we merge pull requests.

<a id="7-credentials-and-independence"></a>

## 7. Credentials and independence

**The app,** `<account>-issue-tracking`, belongs to the organization and is installed on all its repositories. It may write issues and projects, and may read metadata, issue fields, issue types, members and the organization's administration. It has no access to code. Only workflows in the repositories that take part can sign in as it, because GitHub gives its key to no others.

**The token** belongs to the user account. It has the `repo` and `project` scopes, because GitHub gives a user account's projects to nothing narrower ([credentials guide, § 10](../../reference/issue-tracking-credentials.md#why)).

Once the build ends, GitHub alone holds the app's key or the token. No value appears in a command's arguments, the output or a log.

**The account runs its own copies.** Its workflows run with that credential, so every workflow and script is in a repository of the account, where its owner can read it. No workflow calls a repository of ours, so nothing we merge, move or close changes or stops one. The setup reads nothing from our accounts either, because the base layer brings every file.

**One download remains:** the daily sweep downloads the `star` program from its public release, at a fixed version. It checks the archive against a SHA-256 that the account's own copy holds, so we can't change what runs. The sweep would stop only if we withdrew that release.

**Our own accounts take no part in this.** NobleFactor and David-Noble-at-work go on running their checks from noblefactor-engprod ([ACCESS-009](4-storage-and-reach.decisions.md#access-009)). The extension keeps a profile for them, with their names, permissions and workflows, so that `model diff` and `model apply` leave those as they are.

**Public logs name nothing private.** The logs of the sweep and the check show counts and the kind of failure. They never name a private repository, its issues or its projects. The comment on each issue says why the sweep moved it. To see more, the owner runs the same command on their own machine.

**Alerts** are issues in the repository they concern. In a user account, they're assigned to the account. In an organization, they're assigned to the person it names in `ISSUE_TRACKING_ALERTS_TO`.

**Quiet accounts.** Each Triage run and each daily check also looks at when the sweep last ran, and raises an alert when that's more than two days ago. So when GitHub turns the sweep off after 60 quiet days, the next daily check or new issue anywhere in the account tells the person.

## 8. Architecture decisions

Each architecture decision record (ADR) is in the [decisions companion](11-setting-up-an-account.decisions.md).

| # | Decision | Status |
| --- | --- | --- |
| 1 | [SETUP-001](11-setting-up-an-account.decisions.md#setup-001): Ask and check everything first, then build without asking | Accepted |
| 2 | [SETUP-002](11-setting-up-an-account.decisions.md#setup-002): Use one bash script that runs `star` commands | Proposed |
| 3 | [SETUP-003](11-setting-up-an-account.decisions.md#setup-003): Show every change first, ask once, and build exactly that | Proposed |
| 4 | [SETUP-004](11-setting-up-an-account.decisions.md#setup-004): Keep only the credential on the machine, and read GitHub for the rest | Proposed |
| 5 | [SETUP-005](11-setting-up-an-account.decisions.md#setup-005): On GitHub Free, only an organization's public repositories take part | Proposed |
| 6 | [SETUP-006](11-setting-up-an-account.decisions.md#setup-006): Keep the credential in GitHub alone, for the repositories that take part | Proposed |
| 7 | [SETUP-007](11-setting-up-an-account.decisions.md#setup-007): Give the app only what issue tracking uses | Proposed |
| 8 | [SETUP-008](11-setting-up-an-account.decisions.md#setup-008): Create project views through the REST API | Proposed |
| 9 | [SETUP-009](11-setting-up-an-account.decisions.md#setup-009): Give an account its own copies of a named list of files | Proposed |
| 10 | [SETUP-010](11-setting-up-an-account.decisions.md#setup-010): Keep every target account independent of ours | Accepted |
| 11 | [SETUP-011](11-setting-up-an-account.decisions.md#setup-011): Assign alerts to somebody in the account | Proposed |
| 12 | [SETUP-012](11-setting-up-an-account.decisions.md#setup-012): Name everything the setup adds for issue tracking, not for us | Proposed |
| 13 | [SETUP-013](11-setting-up-an-account.decisions.md#setup-013): Empty the test accounts with a tool that refuses any other | Proposed |
| 14 | [SETUP-014](11-setting-up-an-account.decisions.md#setup-014): Take a target account, and follow its kind's process | Accepted |
| 15 | [SETUP-015](11-setting-up-an-account.decisions.md#setup-015): Mark the repositories that take part with a topic | Proposed |
| 16 | [SETUP-016](11-setting-up-an-account.decisions.md#setup-016): Rely on GitHub's own pins, and ask for one only where it's gone | Proposed |
| 17 | [SETUP-017](11-setting-up-an-account.decisions.md#setup-017): Leave existing issues alone unless the person brings them in | Proposed |
| 18 | [SETUP-018](11-setting-up-an-account.decisions.md#setup-018): Put no private name in a public log | Proposed |
| 19 | [SETUP-019](11-setting-up-an-account.decisions.md#setup-019): Let the next activity report a sweep that stopped | Proposed |

## 9. Quality and proof

| # | Situation | Required result |
| --- | --- | --- |
| 1 | Something the build needs is missing | The script names it and waits. It builds nothing |
| 2 | The person doesn't agree to the preview | Nothing on GitHub has changed |
| 3 | The account already has a label, field, view, project or secret of the same name | The preview says whether it's replaced or kept. Nothing else of the account's changes |
| 4 | The account changes between the preview and the build | The build stops before the change that would overwrite it, and says what differs |
| 5 | A run stops at any point in [section 5.5](#55-stopping-and-running-again) | The next run finishes. The projects keep their IDs, and nothing is made twice |
| 6 | The build ends | Everything in the preview reads back as shown, and an issue opened from a form reaches Triage with its type or label |
| 7 | The app or the token lacks a permission | The script names each one before the build |
| 8 | The person leaves their existing issues alone | None of those issues changes |
| 9 | The sweep moves an issue of a private repository | The public log shows a count, and no name |
| 10 | We merge a change, or move or close a repository of ours | The account's workflows run as before. None of them names a repository of ours, except where the sweep downloads `star` |
| 11 | The setup runs while NobleFactor and David-Noble-at-work can't be reached | It works the same |
| 12 | Somebody searches a new account for our name | They find it only in links to our published guides, in license notices, and in the address of the `star` release |
| 13 | Somebody gives the script NobleFactor or David-Noble-at-work | It refuses, and changes nothing |
| 14 | The account has more repositories or projects than GitHub gives in one answer | The script reads them all |

The tests run the script against the stand-in for GitHub, for both kinds of account, and refuse it any read of our two accounts. They can't show what GitHub itself does, so the proof runs on two GitHub test accounts: the organization NobleFactor-sandbox and the user account David-Noble-at-work-sandbox. They hold no other work, and are there to prove that the system can be built on an empty account of each kind. The Owner and the Developer do these on each:

| # | Run | What it proves |
| --- | --- | --- |
| 1 | `Clear-TestAccount`, then a form, a label, a workflow and open issues for the account to call its own. A setup with a new app or token, stopped once after the credential is made and once after the first project, then finished | A first setup, stopping and running again, and that nothing of the account's changes but what the preview showed |
| 2 | The script again, with nothing left to do | It keeps the credential that's there, the preview is empty, and nothing changes |
| 3 | An issue from its form to Triage, the Backlog, a schedule and its closing, and one opened while the credential is wrong | The workflows, and their alert |
| 4 | The daily check and the daily sweep, each by schedule and by hand. In the user account, the sweep has an issue of a private repository to move | The daily jobs, and that their logs name nothing private |
| 5 | A renewed credential, and then the system taken out | The old credential stops working, and the issues stay |

NobleFactor-sandbox is on GitHub Free, so this proves an organization with public repositories. NobleFactor is on GitHub Team, and runs the same workflows with private ones every day. The guide says which kinds of account were proved from nothing.

## 10. Risks and open choices

| # | Risk or open choice | What settles it |
| --- | --- | --- |
| 1 | GitHub made a grouped and sorted view through its REST API in an organization. A user account has a call of its own, which nobody has tried | The roadmap's second increment, on David-Noble-at-work-sandbox. If the call fails, the Owner decides before anybody has to do it by hand |
| 2 | The build's pull requests say `Assisted-by: Claude Code`, whoever runs it | [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614), before anybody outside Noble Factor runs the script |
| 3 | The oldest `gh` that works isn't known | The tests settle it before the guide names a version |
| 4 | An organization on a paid plan, with private repositories, isn't built from nothing in the proof | The guide says so. A test organization on a paid plan would settle it |
| 5 | GitHub doesn't say what it counts as activity in a quiet repository | Nothing here depends on it: an alert comes from the date of the last run |

## 11. Delivery references

[Anyone can set up our issue tracking system on a GitHub account they own (#748)](https://github.com/NobleFactor/noblefactor-engprod/issues/748) delivers this design. The [roadmap](../../roadmaps/issue-tracking-setup.md) orders the work, and says what the first version leaves out.
