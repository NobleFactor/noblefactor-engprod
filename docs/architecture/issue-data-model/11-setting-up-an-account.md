---
title: "Setting up an account"
status: approved
updated: 2026-12-24
---

<a id="11-setting-up-an-account"></a>

# Setting up an account

[Up: Issue data model](index.md) · [Decisions](11-setting-up-an-account.decisions.md) · [Roadmap](../../roadmaps/issue-tracking-setup.md)

Give `git install-issue-tracking` a target account, an organization or a user account that you own, and it sets up this issue tracking system there. Each kind of account has a process of its own. The script asks its questions, shows every change to come, and takes you through the manual steps, checking each with GitHub. Then it creates the projects, the issue types or labels, the forms and the workflows, and asks nothing more.

From then on, the target account depends on none of Noble Factor's. Everything that runs in it comes from its own copies, and nothing that Noble Factor does in its own accounts reaches it.

## 1. Goals

The system is for somebody outside Noble Factor who owns a GitHub account and wants to track work the way Noble Factor does. It ships with the [agentic workstation](../agentic-developer-workstation.md).

| # | Goal | What it means for the person |
| --- | --- | --- |
| 1 | No surprises | They see every change before they agree to it, and the build makes those and no others |
| 2 | Nothing starts half ready | The build begins only when everything it needs is there |
| 3 | Safe to stop | They can stop at any point. Running the script again carries on, and makes nothing twice |
| 4 | Their work stays theirs | The issues they already have don't change, unless they choose to bring them in |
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
| 4 | No call pins a field to an issue type. A new organization has the pins that the reference model asks for, because GitHub makes them | [Managing issue fields](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/managing-issue-fields), and [SETUP-016](11-setting-up-an-account.decisions.md#setup-016) |
| 5 | An organization can keep its workflows from using GitHub's own actions, and can require workflows to name each action by its full commit SHA | [Disabling or limiting GitHub Actions for your organization](https://docs.github.com/en/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization) |
| 6 | Where a repository and its organization each have a secret of the same name, a workflow gets the repository's | [Secrets reference](https://docs.github.com/en/actions/reference/security/secrets) |
| 7 | Anybody signed in to GitHub can read the run logs of a public repository | [Using workflow run logs](https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs) |
| 8 | A repository with issue forms of its own shows none of the account's default forms, and a repository without any shows them all | [Creating a default community health file](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file) |
| 9 | GitHub turns off a public repository's scheduled workflows after 60 days without activity in it | [Events that trigger workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) |
| 10 | A `star` command can't ask a question | [devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136) |
| 11 | The base layer's scripts need bash 5.3 or later and GNU `getopt`. On Windows, Git for Windows brings both, for Git Bash and for the commands that git runs | [Declare-BashScript](../../../Home/common/.local/bin/Declare-BashScript), and [Git for Windows' source](https://github.com/git-for-windows/git/blob/v2.56.1.windows.2/compat/mingw.c#L3957-L3985) |
| 12 | An organization can have 25 issue types and 25 issue fields, and a type 10 pins. Deleting a field deletes its values | [Managing issue types](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/managing-issue-types), and [Managing issue fields](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/managing-issue-fields#limits) |
| 13 | GitHub counts each job in a private repository as at least one minute of the plan's Actions time. Public repositories use none | [Actions runner pricing](https://docs.github.com/en/billing/reference/actions-runner-pricing), and [GitHub Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions) |
| 14 | Git for Windows ends each line of a text file with a carriage return and a line feed when it checks the file out, unless the person chose otherwise | [Its installer](https://github.com/git-for-windows/build-extra/blob/4393889d6dc5efc9f377d8cc608027fb3237e206/installer/install.iss#L2351-L2371) |
| 15 | On Windows, git can have its home folder on another drive than the person's profile, which is where DevLore installs | [Git for Windows' source](https://github.com/git-for-windows/git/blob/v2.56.1.windows.2/compat/mingw.c#L4040-L4064), and [DevLore's](https://github.com/NobleFactor/devlore-cli/blob/v0.1.0-dev.20261224165134/pkg/xdg/xdg.go#L187) |

## 3. Scope

One run sets up issue tracking on one target account. The script needs the base layer, which brings `star`'s GitHub commands. The base layer's [own instructions](../../../README.md#deploying-it) say how to install it. The script runs on macOS, Linux and Windows. On Windows, it needs Git for Windows 2.54 or later, the first with bash 5.3. It never creates an account, and never touches a repository's files outside `.github/`.

The person who runs it owns the account, as every command that works on a whole account requires ([ACCESS-011](4-storage-and-reach.decisions.md#access-011)).

| # | Account on github.com | Repositories that can take part |
| --- | --- | --- |
| 1 | Organization on GitHub Team or GitHub Enterprise | Public and private |
| 2 | Organization on GitHub Free | Public |
| 3 | User account, on any plan | Public and private |

An account can have any number of repositories and projects. About 1,500 of its repositories can take part, because that's what the setup's record of them holds ([section 5.1](#51-the-questions)). Four kinds aren't supported:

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
| 1 | `git install-issue-tracking` | Asks, instructs, waits, checks, and runs the commands below in order |
| 2 | `star github access check` | Says whether the sign-in can do the work |
| 3 | `star github model diff` | Makes the preview: compares the account, including each repository that takes part or joins, with the reference model for its kind |
| 4 | `star github token make` | Makes and checks an organization's app or a user account's token |
| 5 | `star github model apply` | Makes the changes in the preview, and no others |
| 6 | The `star` extension's files | Hold the reference models, and the forms, workflows and scripts that an account receives |
| 7 | The account's own workflows | Put new issues in Triage, check the token every day, and add issues that missed Triage |
| 8 | The setup guide, `docs/guides/issue-tracking-setup.md` | Says what to prepare, what each manual step means, and how to take the system out |
| 9 | `Clear-TestAccount` | Empties a GitHub test account before a proof. It's a tool of this repository, not part of the base layer |

### 4.1 The script's interface

```text
git install-issue-tracking [-h | --help] account
```

The account is the target. GitHub says whether it's an organization or a user account, so the person doesn't have to. The script needs a terminal, because it asks. It takes no other option. Git answers `--help` itself, by opening the manual page. Windows can't show that, and `-h` prints the usage on every system.

| # | Exit status | When |
| --- | --- | --- |
| 1 | 0 EX_OK (successful termination) | The setup is complete |
| 2 | 64 EX_USAGE (command line usage error) | The account's name is missing or wrong, or there is no terminal to ask in |
| 3 | 69 EX_UNAVAILABLE (service unavailable) | A tool is missing |
| 4 | 70 EX_SOFTWARE (internal software error) | The account reads back different from the preview |
| 5 | 75 EX_TEMPFAIL (temporary failure) | The person stopped, GitHub didn't answer, or the account isn't as the preview showed it. Running it again carries on |
| 6 | 77 EX_NOPERM (permission denied) | The sign-in isn't the owner's, or lacks a permission |
| 7 | 78 EX_CONFIG (configuration error) | The setup can't support the account, its plan or its settings, or the machine can't keep the credential private |
| 8 | 130 (interrupted by SIGINT) | Somebody pressed Control-C |

## 5. How it runs

The first two parts only read. Nothing on GitHub changes until the person agrees to the preview.

### 5.1 The questions

The script says what it needs: an account the person owns, a few minutes in a browser, and the answers below. It finds the base layer by its own folder, unless the person has set another place for it, and so does every command that it runs. It checks that `star` with its GitHub commands, `gh`, `git` and `jq` each run. It has the person sign `gh` in as the account's owner, and checks that with `star github access check <account> --for configure`. Then it asks:

| # | Question | Organization | User account |
| --- | --- | --- | --- |
| 1 | Which repositories join? | Each needs one team with the Maintain role. Where there is none, the person names the team, and the build makes it if it isn't there | Any that the account owns |
| 2 | Who gets the alerts? | Somebody GitHub can assign an issue to in every repository that takes part. Until the account has a `.github` repository, an owner of the organization, because GitHub can assign an owner in any | Nobody to name, because the account gets them |
| 3 | Which issues already there stay unchanged? | In each repository that joins, every issue up to a number. The script offers the last one there, or the answer from a run that stopped. An earlier number brings in the later issues, and 0 brings in all of them | The same |

The script lists every repository, and says why one can't join:

1. It's archived, so nobody can change it.
2. It's empty, so a pull request has nothing to go into. It can join once the person makes a first commit.
3. It's private, and its organization is on GitHub Free.

**The script adds repositories, and never takes one out.** It shows which ones take part already, and those stay in. While one stays archived, the build and the sweep pass over it. The guide says [how to take one out](#58-taking-the-system-out).

**One record says which repositories take part.** It's a variable of the account's `.github` repository, `ISSUE_TRACKING_REPOSITORIES`. It has an entry for each: the repository's link, the number of the last issue to leave alone, the number of the last issue there at the preview, and whether the repository is joining or takes part. The setup writes the record, and so does the guide's command for taking a repository out. The sweep goes by the record alone.

A repository is what its link leads to, so the setup and the sweep follow the link to GitHub, and need nothing else to identify it. The link is the one that GitHub gives a repository by its number, `https://api.github.com/repositories/<number>`. It leads to the same repository after a rename, and gives no name away to somebody who can read the record and not that repository.

A repository that takes part also gets the topic `issue-model`. That's for the commands people run, because everybody who can see a repository can read its topics, and few can read the record.

### 5.2 The preview

The preview comes from `star github model diff`. It lists every change, in this order:

1. **What the build replaces.** Each label, field, view, project, secret, variable or setting that the account already has and the build changes, and each of the setup's files that somebody has changed. A repository that joins and has the topic `issue-model` already loses it until it's ready.
2. **What the person does by hand,** from [section 5.3](#53-the-manual-steps).
3. **What the build makes.** The projects of a new team, and the account's `.github` repository if it's missing, are in this list too. For each repository that joins, it gives the number of the last issue that the sweep leaves alone, or how many issues get a Triage row and a comment. For a private repository it also gives the least Actions time that the daily check uses, a minute a day. A longer check adds to that, and so does the Triage run of each new issue.
4. **What stays, although the reference model doesn't have it.** A view or a label of the account's own, for example.

It also names what would stop the build. The person takes on the fix as a manual step, which comes after they agree, or leaves out the repository if it isn't in yet:

1. A rule that keeps an owner from merging, such as a review by somebody else.
2. A repository that more than one team maintains, because its issues go to one team.
3. A repository's own secret or variable that a workflow would get instead of the organization's.
4. A file of the account's own in the place of one of the setup's. The person moves it, because the build never replaces a file that it didn't add.
5. A daily check, or the sweep, that somebody turned off by hand. The build proves the setup with both.
6. In a user account, an archived repository that takes part, when the run needs a new token. Each repository holds a copy of the token, and an archived one can't take the new one.
7. A repository that has the topic `issue-model` for a purpose of its own and isn't chosen. People's commands would count it in, so the person takes the topic off, or chooses it.
8. A `.github` repository that's private or archived.
9. No room for what the setup needs: a type, a field or a pin in an organization, a field in a project, a topic, a secret or a variable on a repository, or an entry in the record. The preview names the place and says how many it's over by, and the person decides what to give up or leave out.

The person agrees once. That covers the list and nothing else. Before each change, the build makes sure that what it's about to change still reads as the preview showed. If it doesn't, the build stops there, and the next run shows a new preview. When there's nothing to change, the script says so and ends. It writes nothing then, and starts no job.

<a id="53-the-manual-steps"></a>

### 5.3 The manual steps

The script takes the person through each step that the preview named. It says exactly what to do, waits, and checks the result with GitHub before it goes on.

| # | Step | Organization | User account | How the script checks it |
| --- | --- | --- | --- | --- |
| 1 | Change what would stop the build | Issues or projects turned off, Actions settings that would stop the workflows, and whatever the preview named | Issues or Actions turned off, and whatever the preview named | Reads it again |
| 2 | Put back GitHub's default types, fields and pins | Only where one is missing. The script says what each has to be | None | Reads the types, the fields and the pins |
| 3 | Group or sort an existing view | Only where a view of the same name has another grouping or sorting. If its project lacks the field for that, the person adds the field first | The same | Reads the view |
| 4 | Make the credential, in a browser | Only where there's none: a GitHub App. The script offers a name, and the person can change it on GitHub's page, which takes only one that no other app has. They confirm it, then install it on all the organization's repositories | A classic token, typed at a prompt that doesn't show it. A repository that joins later takes a new one, because nobody can read back the one that's there | Its account, its permissions or scopes, its expiry, and that an app reaches every repository |

### 5.4 The build

The build asks nothing. It does these in order:

1. Makes the account's public `.github` repository, if it's missing. Where it has no commit, the build gives it one, with nothing in it but the list of files from [section 6.1](#61-the-files), still empty. Then it checks that GitHub can assign the alerts there.
2. Writes the record, in one go: an entry for each repository that joins, with what the person agreed to. A run that goes on starts from that.
3. Takes the topic `issue-model` off a repository that joins and has it already, so that people's commands don't count it in before it's ready.
4. Makes the types and fields or the labels, and in an organization the teams and their roles. Then it makes the projects and their views.
5. Stores the secrets and the variables. On a repository that joins, `ISSUE_TRACKING_TRIAGE_PROJECT` is `off` for now, which keeps its own workflows idle ([section 6.1](#61-the-files)).
6. Adds the files to each repository through a pull request, merges it and deletes its branch. The `.github` repository goes first, because the others run what's in it.
7. Runs the daily check in each repository, and waits for it to pass.
8. Turns on each repository that joins. It gives it the topic, and sets `ISSUE_TRACKING_TRIAGE_PROJECT` to its Triage project's link. Then it runs the Triage workflow for every issue after the last one that was there at the preview, which does only what's still missing on each ([section 6.1](#61-the-files)), and waits for those runs. Only then does it mark the repository in the record as taking part, so that no sweep gets to such an issue first.
9. Runs the daily sweep, and waits for it to pass.
10. Reads everything back, and deletes the credential from this machine.

The setup is complete when everything in the preview reads back as shown, and every check has passed with the new credential. What the account kept of its own doesn't count against it. The script ends by saying where to open the first issue, and when a user account's token expires. Where a new credential took the place of an old one, one thing remains ([section 5.6](#56-renewing-the-key-or-the-token)).

### 5.5 Stopping and running again

The script keeps one thing on the machine: the app's ID and key, or the token. They're in a folder that only the person can read, next to the base layer's own, until the build ends. For everything else it reads GitHub, so the next run shows a preview of what's left.

**Nobody else may have access to that copy,** not even for a moment. Every file that holds a secret is in that folder, a temporary one too. Before the person makes a credential, the script makes an empty file there, the way it makes those, and checks the folder and that file. On Windows, a folder can give somebody access to each new file in it, and none to itself. A later run checks the folder and the copy that's there before it uses it.

The folder and the file have to belong to the person, and neither their modes nor their access lists may let in anybody else. On Windows, which has no modes, the system and its administrators may own them and have access too. When somebody else does, or the machine doesn't say, the script stops. The person deletes a copy that others could read, and the next run has them make a new credential.

| # | A run stopped | What the next run does |
| --- | --- | --- |
| 1 | Before the build wrote the record | Starts over with a new preview. Nothing has changed but what the person did by hand, and a missing `.github` repository may be there now, with or without its first commit |
| 2 | After GitHub made the app and before its key arrived, which GitHub allows an hour for | Opens the organization's list of apps, and has the person generate a key on the app's page |
| 3 | After GitHub made the credential | Carries on with the copy on this machine. Where there's no copy, as on another machine, the person makes a new credential. That one goes everywhere, to the repositories already done as well, and the person retires the old one last |
| 4 | After GitHub made a project and before it's finished | Finds it by its title, which ends in `(being set up)` from the call that makes or copies it, and finishes that one |
| 5 | With a pull request open | Finds it by its branch, whose name comes from the content of the change. Finishes it only if it comes from this repository, holds exactly the changes in the preview, and goes into the branch in the preview. Otherwise it stops |
| 6 | With some repositories done | Does the others. The record has what the person agreed to for each, so the script offers that again. It finishes a repository that was only begun, unless the person takes it out by the guide's steps |
| 7 | After the checks passed with the new credential, and before the person deleted the old one | Asks the person to delete the old one, as every run does until they say that they have |

The build names its branches `issue-tracking/` and the first 12 digits of the change's SHA-256. It touches no other branch, and stops if one of these holds anything else. When GitHub refuses a change partway through, the script says what it made and what it didn't. It never takes anything back.

Only one run builds at a time, and the record says which. Another one stops, unless the person has it take over. After that, the first one writes nothing more.

### 5.6 Renewing the key or the token

On an account that's set up, the script offers to renew the app's key or the token. Two things have to be so before anybody makes the new one:

1. Every daily check and the sweep are on, because they prove it.
2. In a user account, no repository that takes part is still archived, because each holds a copy of the token.

The script has the person make the new one, stores it everywhere, and runs the daily check with it in each repository. The daily check raises an alert 14 days before a token expires.

**Deleting the old one comes after that,** because it has to work until the checks have passed with the new one. It's the one thing that a person does after the build ([SETUP-020](11-setting-up-an-account.decisions.md#setup-020)). The setup is complete without it. The script says which day the old key or token dates from and opens GitHub's page for it, and the person deletes it there and says so. The record keeps a note until then, and every run reminds them.

### 5.7 Taking an update

The person updates the base layer and runs the script again. The preview shows what changed, a file of the setup's that somebody edited among it, and the build makes only those changes. Files change through pull requests in their account that the build merges, as [Model commands](6-the-asset-and-its-sync.md#61-merging) has it. Nothing updates itself.

### 5.8 Taking the system out

The guide has the steps, for one repository or for all of them. An archived repository needs unarchiving first, and `.github` goes last, because the others run what's in it.

First, the person stops what could still write there. They turn off the sweep on the Actions page of `.github`, and the Triage workflow and the daily check on the repository's own. Then they wait until none of the three has a run in progress or in the queue, or cancel it. After that, for each repository, in this order, they:

1. Take its entry out of the record, with a command from the guide, which stops while a build is under way. Nothing of the setup's writes there from then on, and a stopped run that goes on doesn't bring the repository back.
2. Close the build's pull request, if a run left one open, and delete its branch, but only when it holds nothing except what the build put there. If somebody has added to it, that's for the person to settle. Then delete the files on the repository's list, and the list itself ([section 6.1](#61-the-files)). The guide's command says which of them somebody has changed since the setup added them, and the person decides about those. It goes by what GitHub holds, because a checkout can have other line endings.
3. Take away the secrets and variables in [section 6](#6-what-an-account-receives), by their exact names, each once no workflow of the account's own uses it. In an organization, that's the repository's access to the ones that it shares.
4. Take off the topic.

When the record still has an entry, for a repository that takes part or is joining, the person turns the sweep on again, unless it was off before. Only when it has none left, they delete the setup's secrets and variables from `.github` and the organization, the record among them, and then the organization's app or the user account's token, each once nothing else uses it.

Everything else stays. The issues, projects, types, fields and labels work as plain GitHub features, and a repository that showed the account's default forms shows them again.

<a id="6-what-an-account-receives"></a>

## 6. What an account receives

| # | What | Organization | User account |
| --- | --- | --- | --- |
| 1 | Types: Epic, Feature, Task, Bug, Schedule and Scenario | Issue types | Labels on each repository that takes part |
| 2 | Attributes: Priority, Severity, Effort, Area and Resolution | Issue fields, with a start date and a target date as well | Labels on each repository that takes part |
| 3 | The Triage, Backlog, Schedule and Scenario projects | A template of each, and one of each for every team whose repositories take part | A copy of each to make others from, and one of each for the account |
| 4 | Secrets | `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, which only the repositories that take part can read | `ISSUE_TRACKING_TOKEN`, on each repository that takes part |
| 5 | Variables for the account | `ISSUE_TRACKING_CLIENT_ID` and `ISSUE_TRACKING_ALERTS_TO`, for the same repositories | None |
| 6 | Variable for a repository | `ISSUE_TRACKING_TRIAGE_PROJECT`: the link of its Triage project, or `off` until the build turns the repository on | The same |
| 7 | The record, a variable of `.github` | `ISSUE_TRACKING_REPOSITORIES`. Each entry has a repository's link, the number of the last issue that the sweep leaves alone, or 0 for none, the number of the last issue there at the preview, and whether the repository is joining or takes part | The same |
| 8 | Topic | `issue-model`, on each repository that takes part | The same |

### 6.1 The files

Each of the setup's files is under `.github/` in a repository of the account, and its name begins with `issue-tracking`, so it hardly ever meets one of the account's own. The script fills in the account's name and kind, and names each of GitHub's own actions by its full commit SHA.

| # | File | In which repositories | When it runs | What it does |
| --- | --- | --- | --- | --- |
| 1 | `ISSUE_TEMPLATE/issue-tracking-<type>.yml`, six forms | Each that takes part, except `.github` | Somebody opens an issue | Asks for what triage needs, and sets the issue's type, or its label in a user account |
| 2 | `workflows/issue-tracking-triage.yml` | Each that takes part | Somebody opens or transfers an issue, and by hand for one issue | Puts the issue in Triage, and fills in its Area and Severity. When it can't, it raises an alert |
| 3 | `workflows/issue-tracking-check.yml` | Each that takes part | Every day, and by hand | Calls file 4, and passes it this account's credential by name and nothing else |
| 4 | `workflows/issue-tracking-shared-check.yml` | `.github` | Only when file 3 calls it | Proves the credential, and raises or closes alerts in the repository that called it |
| 5 | `workflows/issue-tracking-sweep.yml` | `.github` | Every day, and by hand | Adds each issue that missed Triage, and comments on it to say why. Takes closed issues off Triage |
| 6 | `issue-tracking/`, a folder | `.github` | Files 2, 4 and 5 use it | Holds the check's script and settings, the `star` commands and reference data that the sweep runs, the SHA-256 of the `star` release, and Noble Factor's license |
| 7 | `issue-tracking.sha256` | Each that takes part | Somebody updates the setup or takes it out | Lists each file that the setup added to that repository, with the SHA-256 of what GitHub holds, so that anybody can tell the setup's files from the account's, and see which have changed |

**Each file has the same bytes, whichever system the script runs on.** The script takes its files from the base layer with a line feed alone at the end of each line, whatever the checkout has, and fills in, compares and publishes those. So the same change has the same branch, and an unchanged file the same SHA-256, on macOS, Linux and Windows.

**The forms go only where the person chose.** GitHub would show forms in the `.github` repository in every repository that has none of its own, so the setup puts none there. A chosen repository that shows the account's default forms would lose them once it has the setup's, so the same pull request copies those in too, with their own names and configuration, and puts them on the list. GitHub wants every form in a repository to have a name of its own. Where one there has the name `Bug` already, for example, the setup's gets `Bug (issue tracking)`. Where that's taken too, it gets the first number that's free, as in `Bug (issue tracking 2)`. The preview gives the names.

**Run by hand, the Triage workflow does only what's still missing.** It places an open issue that's on none of the projects, finishes a row that lacks its scenario or its status, and fills in an Area or a Severity that's blank. An issue that somebody has moved or edited stays as they left it, and a closed one doesn't change. So the build can run it again for the same issue, wherever the last run stopped.

**The setup's workflows write nothing before the build turns a repository on.** While its `ISSUE_TRACKING_TRIAGE_PROJECT` is `off`, a repository's Triage workflow does nothing, and its daily check raises no alert. Nor does the sweep, while `.github` has it `off`. The check and the sweep still pass or fail, which is what the build goes by. The build sets it to `off` before it adds the files, over any value that's there already. A repository's own value wins over one of the organization's, and the preview names each value that the build replaces.

The `.github` repository takes part like any other, so it has files 2, 3 and 7 as well. An organization's workflows sign in with the app, and a user account's with the token. The script writes that into each file, so no scheduled run has to ask which kind it's for.

An account receives nothing else of Noble Factor's. The license page, contributing, security and support pages, pull request template, quality gate and plans stay in Noble Factor's own accounts, and so does its way of merging pull requests.

<a id="7-credentials-and-independence"></a>

## 7. Credentials and independence

**The app** belongs to the organization, and its installation covers all the organization's repositories. The script offers the name `<account>-issue-tracking`, cut to the 34 characters that GitHub allows, and goes on with whatever app GitHub gives back. It may write issues and projects, and may read metadata, issue fields, issue types, members, repository variables and the organization's administration. It has no access to code. Only workflows in the repositories that take part can sign in as it, because GitHub gives its key to no others.

**The token** belongs to the user account. It has the `repo` and `project` scopes, because GitHub gives a user account's projects to nothing narrower ([credentials guide, § 10](../../reference/issue-tracking-credentials.md#why)).

Once the build ends, GitHub alone holds the app's key or the token. No value appears in a command's arguments, the output or a log.

**The account runs its own copies.** Its workflows run with that credential, so every workflow and script is in a repository of the account, where its owner can read it. No workflow calls a repository of Noble Factor's, so nothing that Noble Factor merges, moves or closes changes or stops one. The setup reads nothing from Noble Factor's own accounts either, because the base layer brings every file.

**One download remains:** the daily sweep downloads the `star` program from its public release, at a fixed version. It checks the archive against a SHA-256 that the account's own copy holds, so Noble Factor can't change what runs. The sweep would stop only if Noble Factor withdrew that release.

**Noble Factor's own accounts take no part in this.** NobleFactor and David-Noble-at-work go on running their checks from noblefactor-engprod ([ACCESS-009](4-storage-and-reach.decisions.md#access-009)). The extension keeps a profile for them, with their names, permissions and workflows, so that `model diff` and `model apply` leave those unchanged.

**Nothing public names anything private.** Logs, summaries and alerts show counts and the kind of failure. No step has a private name in its environment, the record included, because a log shows that too. A comment on an issue says which rule the issue breaks. It names no project, schedule, scenario or other issue, because somebody who can read the issue may not be able to see those. To see more, the owner runs the same command on their own machine.

**Alerts** are issues in the repository whose job raises them. In a user account, they're assigned to the account. In an organization, they're assigned to the person it names in `ISSUE_TRACKING_ALERTS_TO`.

**Daily jobs that stop.** Each Triage run looks at when the sweep and its own repository's daily check last passed on schedule, and each daily check looks at the sweep. More than two days ago raises an alert. So when GitHub turns a job off after 60 quiet days, the person hears of it with the next issue in that repository. For the sweep, that's the next daily check or issue anywhere in the account. A job that somebody turned off by hand raises none. A run that can't read when a job last passed raises an alert that says so. So does a sweep that finds the record missing or can't read it.

## 8. Architecture decisions

Each architecture decision record (ADR) is in the [decisions companion](11-setting-up-an-account.decisions.md).

| # | Decision | Status |
| --- | --- | --- |
| 1 | [SETUP-001](11-setting-up-an-account.decisions.md#setup-001): Ask and check everything first, then build without asking | Accepted |
| 2 | [SETUP-002](11-setting-up-an-account.decisions.md#setup-002): Use one git command, written in bash, that runs `star` commands | Accepted |
| 3 | [SETUP-003](11-setting-up-an-account.decisions.md#setup-003): Show every change first, ask once, and build exactly that | Accepted |
| 4 | [SETUP-004](11-setting-up-an-account.decisions.md#setup-004): Keep only the credential on the machine, and read GitHub for the rest | Accepted |
| 5 | [SETUP-005](11-setting-up-an-account.decisions.md#setup-005): On GitHub Free, only an organization's public repositories take part | Accepted |
| 6 | [SETUP-006](11-setting-up-an-account.decisions.md#setup-006): Keep the credential in GitHub alone, for the repositories that take part | Accepted |
| 7 | [SETUP-007](11-setting-up-an-account.decisions.md#setup-007): Give the app only what issue tracking uses | Accepted |
| 8 | [SETUP-008](11-setting-up-an-account.decisions.md#setup-008): Create project views through the REST API | Accepted |
| 9 | [SETUP-009](11-setting-up-an-account.decisions.md#setup-009): Give an account its own copies of a named list of files | Accepted |
| 10 | [SETUP-010](11-setting-up-an-account.decisions.md#setup-010): Keep every target account independent of Noble Factor's | Accepted |
| 11 | [SETUP-011](11-setting-up-an-account.decisions.md#setup-011): Assign alerts to somebody in the account | Accepted |
| 12 | [SETUP-012](11-setting-up-an-account.decisions.md#setup-012): Name everything the setup adds for issue tracking, not for Noble Factor | Accepted |
| 13 | [SETUP-013](11-setting-up-an-account.decisions.md#setup-013): Empty the test accounts with a tool that refuses any other | Accepted |
| 14 | [SETUP-014](11-setting-up-an-account.decisions.md#setup-014): Take a target account, and follow its kind's process | Accepted |
| 15 | [SETUP-015](11-setting-up-an-account.decisions.md#setup-015): Keep one record of the repositories that take part | Accepted |
| 16 | [SETUP-016](11-setting-up-an-account.decisions.md#setup-016): Rely on GitHub's own pins, and ask for one only where it's gone | Accepted |
| 17 | [SETUP-017](11-setting-up-an-account.decisions.md#setup-017): Leave existing issues alone unless the person brings them in | Accepted |
| 18 | [SETUP-018](11-setting-up-an-account.decisions.md#setup-018): Put no private name in public | Accepted |
| 19 | [SETUP-019](11-setting-up-an-account.decisions.md#setup-019): Let the next activity report a daily job that stopped | Accepted |
| 20 | [SETUP-020](11-setting-up-an-account.decisions.md#setup-020): Delete the old key or token after the build | Accepted |

## 9. Quality and proof

| # | Situation | Required result |
| --- | --- | --- |
| 1 | Something the build needs is missing, such as a default field, a pin alone, or a first commit | The script names it and waits. It builds nothing |
| 2 | The person doesn't agree to the preview | Nothing on GitHub has changed |
| 3 | The account already has a label, field, view, project or secret of the same name | The preview says whether it's replaced or kept. Nothing else of the account's changes |
| 4 | The account changes between the preview and the build | The build stops before the change that would overwrite it, and says what differs |
| 5 | A run stops at any point in [section 5.5](#55-stopping-and-running-again), even just after GitHub makes the `.github` repository, or makes or copies a project. Two projects may have the title that the build looks for | The next run finishes. The projects keep their IDs and have their teams' access, and the build makes nothing twice. Where the script can't tell which of two projects is the one, it stops before it changes either, whatever order GitHub lists them in |
| 6 | The build ends | Everything in the preview reads back as shown, and an issue opened from a form reaches Triage with its type or label |
| 7 | The app or the token lacks a permission | The script names each one before the build |
| 8 | The person leaves a repository's existing issues alone | None of them changes, even one opened a moment before the preview. The setup's workflows handle one opened after it. A repository added later has a number of its own |
| 9 | The sweep moves an issue of a private repository | The public log shows a count, and no name |
| 10 | Noble Factor merges a change, or moves or closes a repository of its own | The account's workflows run as before. None of them names a repository of Noble Factor's, except where the sweep downloads `star` |
| 11 | The setup runs while nobody can reach NobleFactor and David-Noble-at-work | It works the same |
| 12 | Somebody searches a new account for Noble Factor's name | They find it only in links to its published guides, in license notices, and in the address of the `star` release |
| 13 | Somebody gives the script NobleFactor or David-Noble-at-work | It refuses, and changes nothing |
| 14 | The account has more repositories or projects than GitHub gives in one answer | The script reads them all |
| 15 | A repository has the topic `issue-model` for a purpose of its own, in a new account or in one that's running | No sweep and no workflow of the setup's touches it. If it joins, its topic is off until it's ready, so people's commands show nothing of it before that. If it isn't chosen, the preview names it, and the build doesn't start until the topic is off |
| 16 | A pull request from the build's branch goes into another branch than the preview's | The build stops, and leaves it unchanged |
| 17 | A run needs a new credential when some repositories hold the old one, because no copy remains or a repository joins a user account | Every repository gets the new one, and its daily check passes with it, before the person deletes the old one |
| 18 | A chosen repository shows the account's default forms, or has forms with the names that the setup's would take, such as `Bug` and `Bug (issue tracking)` | It shows all of those and the setup's, each under a name of its own. A repository that takes no part shows what it did before |
| 19 | The account has no `.github` repository, or a repository that only some people can read takes part | An alert raised in either reaches the person chosen |
| 20 | A repository is empty or archived. Or there's no room for something that [section 5.2](#52-the-preview) names. Or GitHub would keep a value from a workflow, because it gives one only the first 100 of an organization's secrets, and 256 KB of variables together | The script names the repository, the project or the setting before the person agrees |
| 21 | A repository's daily check stops while the sweep still runs | The next issue there raises an alert, in a private repository too. A check turned off by hand raises none, and a run that can't read when a job last passed raises an alert of its own |
| 22 | The person takes out a repository, finished or only begun, while one sweep is running and another is in the queue, and a Triage run there is going. Others are still joining. Or they take out the whole system | Once those runs have ended, nothing of the setup's writes there. A stopped run that goes on leaves it out, and still has every other entry. The account's own files, secrets and variables stay, even one whose name begins as the setup's do, and so does a pull request of the build's that somebody has added to. After the whole system, none of the setup's secrets or variables remains |
| 23 | Somebody archives a repository that takes part, and undoes that later | It's passed over while it's archived. After that it takes part as before, with the same number and a credential that works. In a user account, a renewal waits until it's unarchived |
| 24 | The account has a file of its own in the place of one of the setup's | The preview names it, even when the two read the same. The build doesn't start until the person has moved it, and never replaces it |
| 25 | Somebody turned off a daily check or the sweep by hand | The script says so before it changes anything, and before it has the person make a new credential. It goes on once the job is on again |
| 26 | The daily sweep runs, or somebody opens an issue, while the build is adding a repository, at any step, and even between turning it on and marking it. The repository or its organization has a value for `ISSUE_TRACKING_TRIAGE_PROJECT` already | The sweep passes, and leaves that repository alone. Nothing changes there before the build turns it on. After that, each issue goes where it would have gone, once: an ordinary one to Triage, and one found while walking a scenario to that scenario, and no sweep adds a second row |
| 27 | Somebody who can only read lists an account's schedules | They see what they can read, and need no access to Actions variables |
| 28 | A run stops at any point after the build wrote the record, somebody opens an issue, and the next run goes on from another machine | It offers the number that the person agreed to for every repository, those that weren't begun as well. If they keep it, the new issue goes through the Triage workflow. The older ones that they bring in go to Triage with a comment, and the rest don't change. Of the new issues, one that somebody has moved from its scenario to the Backlog is still only there. One that somebody has closed stays closed, and off its scenario. One whose Triage run stopped partway keeps its one row, and gets whatever that still lacks, its Area and its Severity |
| 29 | Two runs are on the same account at once, or a run goes on from another machine while the first still runs. A write gets no answer, and the run tries it again | One builds, or takes over when the person says so. The other writes nothing more, takes nothing out of the record, and asks nobody to delete a credential |
| 30 | A sweep stops after it has added an issue to Triage, and before it has set the status or commented. Or GitHub takes the comment, and its answer never arrives | The next sweep leaves the issue with one row, its status and one comment. It doesn't comment on an issue that the Triage workflow added |
| 31 | The sweep comments on a public issue that's in a private project, or waits on a private issue | The comment says which rule the issue breaks, and names no project, schedule, scenario or other issue. Nor does the log of a Triage run |
| 32 | An organization's name makes the app's name too long, or another app has the name already | The person gives another on GitHub's page, and everything after that works with the app that GitHub gives back |
| 33 | The checks have passed with a new key or token, and the person stops before deleting the old one | The setup is complete. Every run asks the person to delete the old one, until they say that they have |
| 34 | The sweep finds no record, or can't read it, in an account that's set up. Or that happens before the build turns `.github` on | The sweep fails, raises an alert that names no repository, and changes no issue and no project. The entries that are there stay. Before `.github` is on, it fails for the build to see, and raises no alert |
| 35 | The person runs the script on Windows, from PowerShell. Git's home folder is on another drive than their profile, and the environment has no `XDG_DATA_HOME` or `XDG_STATE_HOME` | It finds the base layer, asks, opens each page, builds and stops as it does on macOS and Linux. The next run finds the credential that the stopped one left |
| 36 | A run stops with a pull request open. The next one goes on from a machine with another system, whose checkout of the base layer has other line endings | It finds the same branch, and finishes that pull request. Every file has the same SHA-256 from either machine. Once the build ends, the preview is empty on both |
| 37 | Somebody else has access to the credential's folder, to a copy that a stopped run left there, or only to new files in an empty folder. Or the copy belongs to somebody else, or the machine doesn't say | The script stops before the person makes a credential, and before it uses the copy. It goes on with a copy that only the person has access to |

The tests run the script against the stand-in for GitHub, for both kinds of account and every row of this table, and refuse it any read of Noble Factor's own accounts. On macOS and Linux, they run every row but 35. On Windows, they run rows 35 to 37, and a setup of each kind of account that stops partway and finishes. The tests can't show what GitHub itself does, so the proof runs on two GitHub test accounts: the organization NobleFactor-sandbox and the user account David-Noble-at-work-sandbox. They hold no other work, and are there to prove that the setup can build the system on an empty account of each kind.

First, the Owner and the Developer empty each with `Clear-TestAccount`, and give it things of its own:

1. Both get open issues, a label, a workflow, a repository that has the topic for a purpose of its own, and a file and a secret whose names begin as the setup's do.
2. The user account gets default forms, two of them named `Bug` and `Bug (issue tracking)`.
3. The organization gets a repository with a form of its own named `Bug`. It has no `.github` repository, one of its default fields is missing, and another lacks a pin.

Then they do these on each:

| # | Run | What it proves |
| --- | --- | --- |
| 1 | A setup with a new app or token, stopped right after GitHub makes the `.github` repository, right after the build writes the record, right after GitHub makes the first project, right after it copies one, between two repositories, and with a pull request open. Somebody opens two issues in a repository that has its files and doesn't take part yet, one of them found while walking a scenario. The run finishes on another machine, one that has Windows and the line endings that Git for Windows sets there | A first setup, with and without a `.github` repository, putting back a field and a pin. Stopping and running again without the credential, with the answers that the person gave first, and with both issues where they belong. Making a credential and building on Windows, which takes over the open pull request. And that nothing of the account's changes but what the preview showed |
| 2 | The script again, on the first machine, with nothing left to do and an issue waiting for the sweep. Then again, with one repository added, in the organization under a new team. That run stops before the end, the sweep runs, and the script finishes. Then a newer version of the setup, after somebody has edited one of the setup's files: the person says no to the preview once, and then yes | The first preview is empty: the script writes nothing, and no job starts. The sweep passes and leaves alone a repository that's only begun. Once it's finished, the sweep leaves alone the issues up to its number. The update's preview names the edited file, and nothing changes after the no. After the yes, the files and their list are the newer version's, and each job passes with them |
| 3 | An issue from its form to Triage, the Backlog, a schedule and its closing. While the credential is wrong, somebody opens another issue and the sweep runs. The forms that a chosen repository offers, and one left out | The workflows, that their alerts reach the person, in `.github` too, and that the forms show only where they should, each under a name of its own |
| 4 | The daily check and the daily sweep, each by schedule and by hand. In the user account, the sweep has an issue of a private repository to move, and a Triage run there says when its daily check last passed. In both, the sweep comments on a public issue that's in a private project | The daily jobs, that their logs and comments name nothing private, and that a private repository can tell when its check stops |
| 5 | A renewal, first with a daily check turned off by hand, and in the user account with a repository archived. A repository archived, left for a sweep, unarchived, and given an issue. That repository taken out, begun while a sweep and a Triage run are going, and then the whole system | The renewal waits until the check is on and the repository is no longer archived, and then the old credential stops working. The unarchived repository's workflows can sign in. The setup writes nothing more in a repository that's out. At the end, none of the setup's secrets and variables remains. The issues stay, and so do the file and the secret whose names begin as the setup's do |

The test accounts can't show two things at all, so only the tests cover them: an alert for somebody who isn't an owner, in a repository that not everybody can read, and a job that GitHub turns off after 60 quiet days.

NobleFactor-sandbox is on GitHub Free, so this proves an organization with public repositories. NobleFactor is on GitHub Team, and runs the same workflows with private ones every day. The guide says which kinds of account the proof built from nothing.

## 10. Risks and open choices

| # | Risk or open choice | What settles it |
| --- | --- | --- |
| 1 | GitHub made a grouped and sorted view through its REST API in an organization. A user account has a call of its own, which nobody has tried | The roadmap's second increment, on David-Noble-at-work-sandbox. If the call fails, the Owner decides before anybody has to do it by hand |
| 2 | The build's pull requests say `Assisted-by: Claude Code`, whoever runs it | [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614), before anybody outside Noble Factor runs the script |
| 3 | The oldest `gh` that works isn't known | The tests settle it before the guide names a version |
| 4 | An organization on a paid plan, with private repositories, isn't built from nothing in the proof | The guide says so. A test organization on a paid plan would settle it |
| 5 | GitHub doesn't say what it counts as activity in a quiet repository | Nothing here depends on it: an alert comes from when a job last passed |
| 6 | There's no record of `star`'s GitHub commands running on Windows | The roadmap's first increment, for the ones that read. Its second and third, for the ones that make a credential and build |
| 7 | DevLore hasn't settled what runs on Windows itself, and what needs the Windows Subsystem for Linux (WSL) | [devlore-cli#1190](https://github.com/NobleFactor/devlore-cli/issues/1190). The same command runs either way, because WSL is Linux |

## 11. Delivery references

[Feature #748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) delivers this design, so that anyone can set up the issue tracking system on a GitHub account they own. The [roadmap](../../roadmaps/issue-tracking-setup.md) orders the work, and says what the first version leaves out.
