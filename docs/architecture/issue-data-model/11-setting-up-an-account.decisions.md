---
title: "Setting up an account: decisions"
status: approved
updated: 2026-12-24
---

<a id="11-setting-up-an-account-decisions"></a>

# Setting up an account: decisions

[Architecture](11-setting-up-an-account.md)

These architecture decision records (ADRs) explain the choices behind [setting up an account](11-setting-up-an-account.md). The index gives the status of each. A record's footer says who proposed it, and who approved it and when.

## 1. Decision index

| # | ID | Decision | Status |
| --- | --- | --- | --- |
| 1 | [SETUP-001](#setup-001) | Ask and check everything first, then build without asking | Accepted |
| 2 | [SETUP-002](#setup-002) | Use one git command, written in bash, that runs `star` commands | Accepted |
| 3 | [SETUP-003](#setup-003) | Show every change first, ask once, and build exactly that | Accepted |
| 4 | [SETUP-004](#setup-004) | Keep only the credential on the machine, and read GitHub for the rest | Accepted |
| 5 | [SETUP-005](#setup-005) | On GitHub Free, only an organization's public repositories take part | Accepted |
| 6 | [SETUP-006](#setup-006) | Keep the credential in GitHub alone, for the repositories that take part | Accepted |
| 7 | [SETUP-007](#setup-007) | Give the app only what issue tracking uses | Accepted |
| 8 | [SETUP-008](#setup-008) | Create project views through the REST API | Accepted |
| 9 | [SETUP-009](#setup-009) | Give an account its own copies of a named list of files | Accepted |
| 10 | [SETUP-010](#setup-010) | Keep every target account independent of Noble Factor's | Accepted |
| 11 | [SETUP-011](#setup-011) | Assign alerts to somebody in the account | Accepted |
| 12 | [SETUP-012](#setup-012) | Name everything the setup adds for issue tracking, not for Noble Factor | Accepted |
| 13 | [SETUP-013](#setup-013) | Empty the test accounts with a tool that refuses any other | Accepted |
| 14 | [SETUP-014](#setup-014) | Take a target account, and follow its kind's process | Accepted |
| 15 | [SETUP-015](#setup-015) | Keep one record of the repositories that take part | Accepted |
| 16 | [SETUP-016](#setup-016) | Rely on GitHub's own pins, and ask for one only where it's gone | Accepted |
| 17 | [SETUP-017](#setup-017) | Leave existing issues alone unless the person brings them in | Accepted |
| 18 | [SETUP-018](#setup-018) | Put no private name in public | Accepted |
| 19 | [SETUP-019](#setup-019) | Let the next activity report a daily job that stopped | Accepted |
| 20 | [SETUP-020](#setup-020) | Delete the old key or token after the build | Accepted |

## 2. Decision records

<a id="setup-001"></a>

### 2.1. SETUP-001: Ask and check everything first, then build without asking

One interactive script takes a person through every question and every manual step before it builds anything. It pauses at each manual step, says what to do, and checks the result. Then it builds the account and asks nothing more. The Owner tests it on the two GitHub test accounts, and does the manual steps.

**Context and reasons:** GitHub leaves some steps to a person in a browser. When a build stops partway for one, the person doesn't know what else is coming, and the account is half made. With every manual step first, the build starts only when it has what it needs.

**Alternatives:** A script that pauses between build steps was the starting idea. The Owner asked for the manual steps to come first instead.

**Consequences:** The script has to know everything the build needs, and be able to check it, before the build starts.

**Evidence:** The Owner ruled on 2026-12-23 that an interactive script gives instructions for each manual step, and that all of those steps come before the build, so that it starts with everything it needs. The Owner tests the work with the Developer, on the two GitHub test accounts that Noble Factor already has.

```yaml
id: SETUP-001
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-23'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-002"></a>

### 2.2. SETUP-002: Use one git command, written in bash, that runs star commands

`git install-issue-tracking` is a bash script in the base layer's `.local/bin`, as `git open-branch` is, and the same file runs on macOS, Linux and Windows. It uses `Declare-BashScript`, and has a manual page in mdoc(7), completions, and an exit status with a name for every ending. It asks, waits and checks. `star` commands make every change to the account that a `star` command can make.

**Context and reasons:** Setting up an account is a conversation, and an extension's `star` commands get no standard input until [devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136). A script can ask today. Windows has no bash of its own, but Git for Windows brings one, and git runs its commands with it. The rules for changing an account stay in one place, the commands.

**Alternatives:**

1. A script with a name of its own, such as `Install-IssueTracking`. On Windows, it would start only from Git Bash. PowerShell starts a git command too.
2. A second script for Windows, in PowerShell. Somebody would have to keep the two the same, and in PowerShell the `star` commands find no `sh`, unless the person has put one on the `PATH`.
3. A `star` command. It would match the other commands, but can't ask a question until that issue closes.
4. A Go program, as `git deliver-pr` is. It takes a build for each system, and the `star` commands that it runs need an `sh` all the same.
5. A guide alone. It leaves every check to the person.

**Consequences:**

1. On Windows, the person needs Git for Windows 2.54 or later, the first with bash 5.3, and runs the command from PowerShell. The guide's other commands are for Git Bash, which comes with it.
2. The `star` commands find the `sh` that they need there, because git gives it to everything it runs. There's no record of them running on Windows, so the roadmap's first increment runs them there.
3. Three things in `star`'s commands change for Windows. `star github token make` opens a page with `open` or `xdg-open`, and Windows has neither. It keeps its folder private with a file mode, which does nothing there. And the check of a file's access list passes when it gets no answer, and doesn't ask whether the file belongs to the person ([SETUP-004](#setup-004)).
4. Git on Windows can have another home folder than DevLore. So the script goes by `XDG_DATA_HOME` for the base layer, and by `XDG_STATE_HOME` for the credential. Where the person hasn't set one, the script sets it from its own folder, for every command that it runs.
5. Git for Windows can give the base layer's files other line endings. Its bash reads a script with either kind, and the script gives what it publishes the same bytes on every system ([section 6.1](11-setting-up-an-account.md#61-the-files)).
6. `Declare-BashScript` stops with status 78 when bash is older than 5.3 or GNU `getopt` is missing, before the script can explain anything, so the guide names both first.
7. When `star` can ask, the script can become a `star` command.

**Evidence:** The Owner pointed out on 2026-12-24 that Windows has no bash, except where git runs a command written in it. [Git for Windows' source](https://github.com/git-for-windows/git/blob/v2.56.1.windows.2/compat/mingw.c#L3957-L3985) adds the folder that holds its bash, `getopt` and `sh` to the `PATH` of whatever git runs. Its [release notes](https://github.com/git-for-windows/build-extra/blob/4393889d6dc5efc9f377d8cc608027fb3237e206/ReleaseNotes.md) name the bash in each version, and the [list of what it installs](https://github.com/git-for-windows/build-extra/blob/4393889d6dc5efc9f377d8cc608027fb3237e206/make-file-list.sh#L465) has `getopt`. [Its bash](https://github.com/git-for-windows/MSYS2-packages/blob/b2405d2cc02d218f93275b18c5ab6b53ebfc435d/bash/0005-bash-4.3-msys2-fix-lineendings.patch) skips carriage returns. Consequence 3 is about `_open` and `_state` in `github-token-make.star`, and about `problem` and `_windows_readers` in `tokens.star`. On Windows, CI tests nothing of the extension ([#474](https://github.com/NobleFactor/noblefactor-engprod/issues/474)). [MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009) records why `star github token make` never prompts. devlore-cli#1136 was open on 2026-12-24.

```yaml
id: SETUP-002
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-003"></a>

### 2.3. SETUP-003: Show every change first, ask once, and build exactly that

The preview lists every change, the manual ones included, before anything on GitHub changes. The person agrees once. Then come the manual steps, and then the build, which makes the changes on the list and no others. It stops if the account no longer reads as the preview showed.

**Context and reasons:** An account in use has its own labels, fields, secrets and settings. `star github model diff` compares only the repositories that already take part, and `star github model apply` compares again just before it writes. So adding a repository can bring changes that nobody saw: four projects for its team, another value in a variable, or a secret replaced under a workflow that uses it.

**Alternatives:**

1. Have the script describe what an added repository gets, beside what `model diff` finds. That leaves out whatever the addition changes elsewhere in the account.
2. Have the person change settings before the preview. Somebody who then says no has already changed their account.
3. Ask at each change. That interrupts the build, against [SETUP-001](#setup-001).
4. Refuse an account that's in use. That shuts out most people.

**Consequences:** `model diff` takes the repositories that take part or join, and their teams, and lists projects, secrets, variables and settings with the rest. It also counts an organization's types, fields and pins against GitHub's limits, and names what would stop the build, such as a daily job that somebody turned off. `model apply` takes that list and checks each item before it writes. An organization's client ID is on the list as pending, because it isn't known until the app exists.

**Evidence:** `apply_model` compares again before its first write, and `token_records` adds a change for each secret that the account already has. On NobleFactor-sandbox, on 2026-12-23, a comparison said that a build would replace the README of its `.github` repository.

```yaml
id: SETUP-003
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-004"></a>

### 2.4. SETUP-004: Keep only the credential on the machine, and read GitHub for the rest

The script keeps the app's ID and key, or the token, in a folder that only the person can read, until the build ends. It saves nothing else. Each run reads GitHub and shows what's left.

**Context and reasons:** A saved record of progress can be wrong: the account may change between runs, or the person may use another machine. GitHub always knows. But GitHub gives an app's key once, within an hour, and never shows a stored secret, so a run that stops before every repository has the credential needs its own copy to finish.

**Alternatives:** A state file would save the person's answers, at the price of trusting a file over the account. Keeping nothing at all would lose the key whenever a run stops.

**Consequences:** Each thing that the build makes in more than one call has to be recognizable from the first of them.

1. A project's title ends in `(being set up)` in the call that creates or copies it, until the build has finished the project and given it its team. The preview names any project it finds with such a title, so the person can tell which one the build is going to finish.
2. A branch's name comes from the content of its change, so the same change finds the same branch. The build takes over a pull request only when it comes from that branch of that repository, holds exactly those changes, and goes into the branch in the preview.
3. Without its own copy of the credential, the script can't tell which one a repository holds. So a new one goes everywhere, to the repositories already done as well. The person retires the old one once every repository's check has passed with the new one.
4. What the person agreed to for each repository is in the setup's record on GitHub ([SETUP-015](#setup-015)), stored in one write. The build makes nothing before that but a missing `.github` repository. So a run that goes on has all of it, on any machine, and one that stopped earlier had built nothing, so the next one asks again.
5. The record also says which run is building. A second one stops, unless the person has it take over.
6. The copy is only as private as its folder and its own file. Before the person makes a credential, the script checks who owns the folder and an empty file that it makes there, and who has access to them. Before a run uses a copy, it checks the folder and that copy. When that isn't the person alone, or it can't tell, it stops. On Windows, the system and its administrators don't count as somebody else. Every file that holds a secret is in that folder, a temporary one too.

**Evidence:** `apply` marks a project as a template only after filling it in, and `templates_of` recognizes only marked ones, so a run stopped between the two makes a second. It moves the branches `doc/issue-model-files` and `feature/triage-workflow` by force, whoever made them, and takes the first open pull request from one, whatever branch that goes into. GitHub's calls that create and copy a project take a title, and no short description. `token make` already keeps a new key in a folder of this kind ([MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009)).

```yaml
id: SETUP-004
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:41:09Z'
```

<a id="setup-005"></a>

### 2.5. SETUP-005: On GitHub Free, only an organization's public repositories take part

In an organization on GitHub Free, the script offers only the public repositories, and says why. On GitHub Team and on GitHub Enterprise, and in a user account, private repositories take part too.

**Context and reasons:** The Triage workflow signs in with organization secrets and reads an organization variable. GitHub's documentation says that private repositories can't read either on GitHub Free. The workflow would then fail on every new issue.

**Alternatives:** The build could set the secrets and the variable on each repository instead. `star` already accepts a repository's own secret when it checks, but `model apply` writes an organization's secrets only to the organization. Each new key would then have to go to every repository. This can come later, if people ask for it.

**Consequences:** Somebody with private repositories on GitHub Free has to change plan, or leave those repositories out.

**Evidence:** GitHub Docs, read on 2026-12-24, say that private repositories on GitHub Free have no access to organization-level secrets and variables. NobleFactor-sandbox is on GitHub Free with one public repository, so the proof covers this case.

```yaml
id: SETUP-005
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-006"></a>

### 2.6. SETUP-006: Keep the credential in GitHub alone, for the repositories that take part

Once the build ends, the app's private key or the user account's token is a GitHub secret and nothing else. Only the repositories that take part can read it. Renewing it stores the new one everywhere, proves it with each repository's daily check, and only then retires the old one.

**Context and reasons:** `star github token make` requires an Azure Key Vault, and most people have none. A second copy is one more place to protect. It isn't needed for recovery, because the person replaces a lost key or token by making a new one. An organization can share a secret with every repository, or with chosen ones. A workflow in a repository that takes no part has no use for a key that can write issues across the organization.

**Alternatives:** Requiring a vault shuts most people out. Sharing the key with every repository is what `star` does for Noble Factor's own accounts, and gives it to workflows that never need it. Offering a vault as an option in the script isn't needed, because `star github token make --vault` still makes that copy.

**Consequences:**

1. This changes [MODEL-009](6-the-asset-and-its-sync.decisions.md#model-009) in part: `--vault` becomes optional.
2. When a repository joins an organization's set later, the build shares the secrets and variables with it too.
3. In a user account, each repository holds a copy of the token, and nobody can read one back. So a repository that joins later takes a new token, and that goes to every other one as well.
4. An archived repository can't take a new copy, and would come back with a token that no longer works. So in a user account, the person has to unarchive it before they make the new token.
5. A renewal starts only when every daily check and the sweep are on, because nothing else proves the new credential.
6. The person deletes the old key or token after the build ([SETUP-020](#setup-020)).
7. A repository's own secret of the same name would win over the organization's, so the preview names one.
8. When the person takes out the last repository, they delete the setup's secrets and variables from the organization too.

**Evidence:** `github-token-make.star` stops when `--vault` is missing or `az` isn't signed in. `set_secret` in `tokens.star` shares an organization's secret with all repositories, and GitHub also takes a list of chosen ones ([Using secrets in GitHub Actions](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets)).

```yaml
id: SETUP-006
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-007"></a>

### 2.7. SETUP-007: Give the app only what issue tracking uses

A target organization's app may write issues and projects. It may read metadata, issue fields, issue types, members, repository variables and the organization's administration. It gets no access to contents or pull requests.

**Context and reasons:** The app that `star github token make` creates may also write contents and pull requests, and the daily check demands both. No issue tracking workflow uses them. Somebody else's key shouldn't be able to change their code.

**Alternatives:** One list for every app is simpler, but lets the key that tracks issues change other people's code for no use.

**Consequences:** The app's template loses the two permissions, and so does the list that a target account's daily check holds. The template and that list gain the reading of variables, because the sweep reads the record of the repositories that take part ([SETUP-015](#setup-015)). NobleFactor's own app and daily check keep the two permissions, for its release workflows, in the profile that the extension has for Noble Factor's own accounts. The script offers a name for the app, and the person can give another, so everything goes by the app that GitHub gives back.

**Evidence:** `access.star` lists what the commands and workflows need. `automation-app.json` and `credentials-check.json` each list two permissions more: `contents: write` and `pull_requests: write`. An app reads a repository's variables with the permission Variables ([Permissions required for GitHub Apps](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps)). An app's name can have 34 characters, and no two apps can have the same one ([Registering a GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/registering-a-github-app)).

```yaml
id: SETUP-007
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-008"></a>

### 2.8. SETUP-008: Create project views through the REST API

`star github model apply` creates each project view through GitHub's REST API, with its grouping and sorting. That leaves no step to do by hand after the build. The build leaves alone a view that already exists with another grouping or sorting, and the preview says how to change it.

**Context and reasons:** `apply` creates views through GraphQL, which takes neither a grouping nor a sorting, and leaves both for the person. That would put a manual step after the build, against SETUP-001. The REST call takes `group_by`, `vertical_group_by` and `sort_by`.

**Alternatives:**

1. Copy the projects from public templates of Noble Factor's. On 2026-12-23, copies made from one organization to another kept their grouping and sorting. But the Backlog's Priority column became a plain column of the project, no longer the organization's own Priority field, so its By priority view would sort by the wrong thing.
2. Have the person set the views by hand, before the build. An organization would need one view made early for it.

**Consequences:** The REST call works only when it creates a view. The projects for each team are copies of the account's own templates, and a copy keeps its views.

**Evidence:** Proved on 2026-12-24 in NobleFactor-sandbox, on a project made for it and then deleted. One call made a view grouped by Schedule and sorted by Step. Another made a view sorted by the organization's own Priority field. GraphQL read both back as asked. A user account has a REST call of its own, with the same inputs, which wasn't tried. If it fails there, the Owner decides before a manual step takes its place.

```yaml
id: SETUP-008
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-009"></a>

### 2.9. SETUP-009: Give an account its own copies of a named list of files

An account receives six issue forms, the Triage workflow, the daily check and the daily sweep, with what they run. [The design lists each file](11-setting-up-an-account.md#61-the-files), where it goes and when it runs. The `star` extension carries them all, and `token make`, `model diff` and `model apply` read that one list. The build leaves the account's other files and its merge settings alone.

**Context and reasons:** `model apply` copies every file in the `.github` repository of Noble Factor's own account except the model and its Triage workflow, with that account's name replaced by the target account's. That takes in Noble Factor's license, security page, quality gate and one of its plans. It also sets each repository's squash merges to use the pull request's title and description, which serves Noble Factor's sign-off lines. The workflows it installs fetch Noble Factor's scripts each time they run, which [SETUP-010](#setup-010) rules out. They also learn the kind of account from their caller, so a copy that runs on its own schedule would take a user account for an organization.

**Alternatives:**

1. Copy everything, and let the person delete what they don't want. That puts Noble Factor's license and policies in their name.
2. Put the forms in the account's `.github` repository alone, as Noble Factor's own accounts do. GitHub hides them in a repository that has a form of its own, and shows them in every repository that has none, whether it takes part or not.
3. Put the scripts in every repository. That's how Noble Factor's own copies drifted ([ACCESS-009](4-storage-and-reach.decisions.md#access-009)).
4. Keep a copy of `star` in the account too, as a release of its `.github` repository. That would remove the last download from Noble Factor, at the price of a program of 110 MB to keep for each version.

**Consequences:**

1. The Triage workflow and a daily check go in each repository that takes part, and the forms in each but `.github`. There's one copy of the shared check, the sweep and what they run, in `.github`, which has to be public.
2. The script writes the account's kind into each file, and names each of GitHub's own actions by its full commit SHA, which satisfies an organization that requires one.
3. The sweep downloads the `star` archive itself, at a fixed version, and checks it against a SHA-256 in the account's own copy. Noble Factor can't change what runs there, but the sweep would stop if Noble Factor withdrew the release.
4. The scripts keep their license notices, and the license comes with them, in the same folder. The account's own license isn't touched.
5. NobleFactor and David-Noble-at-work keep their files. The extension has a profile for them, and a test fills it in and compares it with the files those accounts run, so that the two can't drift apart.
6. The short descriptions of a user account's four project copies call them copies of NobleFactor's templates, and stop saying so.
7. A repository that shows the account's default forms gets copies of them and of their configuration, in the same pull request as the setup's, because forms of its own hide them. The copies don't follow later changes to the defaults. GitHub wants every form in a repository to have a name of its own. So the script compares the names of all of them, the copied ones too, and where a name of the setup's is in use already, it gets `(issue tracking)` after it, or the first number with that which is free.
8. The `star` commands that open issues read the form in the repository where the issue opens. For `.github`, which has none, they use the extension's copy.
9. Each repository holds a list of the files that the setup added there, copied forms among them, with the SHA-256 of each. So an update or a removal knows which ones are the setup's, and which somebody has changed.
10. The build never replaces a file that isn't on that list. The preview names one that's in the place of one of the setup's, and the person moves it.
11. A repository's variable `ISSUE_TRACKING_TRIAGE_PROJECT` turns on that repository's own workflows. The build sets it to `off` before it adds the files, over any value that's there, and to the Triage project's link when everything is ready. While it's `off`, the Triage workflow does nothing, and the daily check and the sweep raise no alert. A workflow reads its own repository's variables without any permission, and they win over the organization's.
12. Somebody can also run the Triage workflow by hand, for one issue. The build does that for each issue after the last one that was there at the preview, so that the workflow handles its scenario, Area and Severity as for any other. Run that way, the workflow does only what's still missing: it places an open issue that's on none of the projects, finishes a row that lacks its scenario or its status, and fills in a blank Area or Severity. It changes nothing that somebody has moved, edited or closed since. So a run that goes on can start it for all of them again.

**Evidence:** On 2026-12-23, comparing the organization reference with NobleFactor-sandbox listed `LICENSE`, `NOTICE`, `README.md` and `docs/plans/feature/27-workflow-deprecations.md` among the files to add or replace. `credentials-check.yml` and `triage-sweep.yml` take `organization` as the kind unless a caller says otherwise. GitHub's rule for default forms is in [Creating a default community health file](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file), and the one for a form's name in [Syntax for issue forms](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms#top-level-syntax). `issue open`, `schedule open` and `scenario open` read the forms from the account's `.github` repository. The Linux archive of the `star` release that Noble Factor's own sweep installs is 110,098,152 bytes.

```yaml
id: SETUP-009
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-010"></a>

### 2.10. SETUP-010: Keep every target account independent of Noble Factor's

Once it's set up, a target account depends on none of Noble Factor's. Everything that runs in it belongs to it, and nothing that Noble Factor does in its own accounts reaches it. Setting one up changes nothing in Noble Factor's.

**Context and reasons:** Each account already owns its model and its work ([ACCESS-001](4-storage-and-reach.decisions.md#1-keep-accounts-independent)). The workflows are the exception: every repository that takes part runs the daily check from noblefactor-engprod, at `develop` ([ACCESS-009](4-storage-and-reach.decisions.md#access-009)). The Owner directed that for the repositories of NobleFactor and David-Noble-at-work ([#712](https://github.com/NobleFactor/noblefactor-engprod/issues/712)). In somebody else's account, it would run, with that account's credential, whatever Noble Factor merges, and it would stop if Noble Factor moved or closed its repository.

**Alternatives:** Calling Noble Factor's workflows at one fixed commit would keep Noble Factor's changes out. The account would still depend on Noble Factor's repository, and its owner would have to allow those workflows in the account's Actions settings.

**Consequences:** This replaces ACCESS-009 for every account but NobleFactor and David-Noble-at-work, which run the check as they do. A fix reaches a target account only when its owner updates the base layer and runs the script again. [SETUP-009](#setup-009) says how an account gets its own copies, and names the one thing it still downloads.

**Evidence:** The Owner ruled on 2026-12-23 that Noble Factor's accounts are independent of every other account that adopts the issue tracking system, as the model already intends.

```yaml
id: SETUP-010
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-23'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-011"></a>

### 2.11. SETUP-011: Assign alerts to somebody in the account

In a user account, each job assigns its alerts to the account. In an organization, it assigns them to the person whose login is in the variable `ISSUE_TRACKING_ALERTS_TO`. The script takes only somebody whom GitHub can assign an issue to in every repository that takes part. Until the account has a `.github` repository, that's an owner of the organization, and the build asks GitHub once the repository is there.

**Context and reasons:** The daily check and the daily sweep assign every alert to David-Noble-at-work, whichever account raises it. GitHub assigns only people with access to the repository, so another account's alert would have no owner, or fail. Being a member of the organization isn't enough, because a member may have no access to a private repository. GitHub can't answer for a repository that isn't there yet, but an owner can write to every repository, and that's enough for an assignment.

**Alternatives:** GitHub can't assign an issue to an organization, so the organization has to name somebody. Mentioning a team instead would reach everybody in it. Writing the login into the account's copy of the check would make each account's files different, and every comparison would have to allow for that.

**Consequences:** The script asks an organization who gets the alerts, and offers the person who runs it. It asks again when a repository joins where GitHub can't assign that person. NobleFactor and David-Noble-at-work keep the login that their own files name.

**Evidence:** `credentials-check.json` holds the login, `credentials-check.sh` passes it to `gh issue create`, and `triage-sweep.yml` has it as a default. GitHub's REST API says for each repository whether GitHub can assign somebody, with `GET /repos/{owner}/{repo}/assignees/{assignee}`. GitHub can assign anyone with write permission ([Assigning issues and pull requests to other GitHub users](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/assigning-issues-and-pull-requests-to-other-github-users)).

```yaml
id: SETUP-011
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-012"></a>

### 2.12. SETUP-012: Name everything the setup adds for issue tracking, not for Noble Factor

Each of the setup's files has a name that begins with `issue-tracking`, and every secret and variable one that begins with `ISSUE_TRACKING`. An organization's secrets are `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, and a user account's is `ISSUE_TRACKING_TOKEN`. The record of the repositories is the variable `ISSUE_TRACKING_REPOSITORIES`.

**Context and reasons:** The names that Noble Factor's own accounts use either say who owns them, as `NOBLEFACTOR_AUTOMATION_APP_ID` does, or are ones that somebody else may have already. `ADD_TO_PROJECT_PAT` is the name in the documentation of the action that adds issues to projects, and `bug.yml` and `triage.yml` are what anybody would call such files. A setup that used them could replace a working secret, form or workflow.

**Alternatives:** Using Noble Factor's own names costs nothing, and risks what the account already has. Letting each account choose its names means passing them through every workflow.

**Consequences:** Almost nothing that the setup adds can collide with what's there, and what it added is easy to find. Taking it out still goes by each repository's list of files and by exact names, because an account can have something of its own whose name begins the same way. Labels, issue types, fields and projects can't have such names, so the preview shows where the build replaces one of those. NobleFactor and David-Noble-at-work keep their names, in their own profile. `star` and the daily check take every name from the profile.

**Evidence:** `star` takes the names of the secrets from the Triage workflow's template, except in `client_id.star`, which names the app ID's secret itself. `credentials-check.sh` names both in two of its messages.

```yaml
id: SETUP-012
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-013"></a>

### 2.13. SETUP-013: Empty the test accounts with a tool that refuses any other

`Clear-TestAccount`, in this repository's `bin/`, brings a GitHub test account back to what GitHub gives a new one. Its source names the two test accounts, and it refuses any other. It lists what it's about to delete, and asks the person to type the account's name.

**Context and reasons:** The proof has to start from an empty account, and both test accounts hold November's setup. GitHub can't make a new account from a script, and nobody can use a deleted organization's name again for 90 days. So the tool empties the accounts instead of replacing them. An account that kept its app, its topics or its teams' roles would skip parts of a first setup.

**Alternatives:** Emptying them by hand takes long and misses things. A general tool that takes any account's name could empty a real one.

**Consequences:**

1. The tool deletes the projects, templates, labels, files, secrets, variables, topics and team roles that a setup made, and the types and fields that GitHub doesn't give a new organization. It sets GitHub's own types and fields back as they come, and keeps their pins, which no call can make ([SETUP-016](#setup-016)).
2. The person deletes the app or the token in the browser, and the tool checks that it's gone.
3. The tool renames the `.github` repository, because deleting one takes a permission that the sign-ins for these accounts don't have. Without its topic and files, the renamed one takes no part.
4. The other repositories and their issues stay, as an account in use would have them.
5. The tool prints what the account holds when it's done, which is the starting point of the proof.

**Evidence:** GitHub Docs give the 90 days. The Owner keeps both accounts for this proof ([SETUP-001](#setup-001)). Renaming a `.github` repository wasn't tried.

```yaml
id: SETUP-013
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-014"></a>

### 2.14. SETUP-014: Take a target account, and follow its kind's process

The script's one input is the name of the target account. GitHub says whether it's an organization or a user account, and the script follows the process for that kind.

**Context and reasons:** The issue data model represents the two kinds differently ([Storage and access, § 2](4-storage-and-reach.md#an-organizations-account)). An organization has issue types, issue fields, teams and project templates, and an app signs in to its projects. A user account has labels, the account itself, four project copies and a classic token instead. GitHub's API also describes issue types and fields for a user account. The labels stay, because David-Noble-at-work and every command use them.

**Alternatives:** A script for each kind would repeat what the two share: the checks, the preview, the projects, the forms and the workflows. Asking the person for the kind would ask for something GitHub already knows.

**Consequences:** One run sets up one account. Somebody with two runs the script twice, because each account has its own sign-in and its own manual steps.

**Evidence:** The Owner ruled on 2026-12-23 that the setup takes a target account and creates the projects, the issue types and the rest in it, and that an organization and an individual account each have a process of their own.

```yaml
id: SETUP-014
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-23'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-015"></a>

### 2.15. SETUP-015: Keep one record of the repositories that take part

The variable `ISSUE_TRACKING_REPOSITORIES` of the account's `.github` repository has an entry for each repository: its link, the number of the last issue to leave alone and of the last one there at the preview ([SETUP-017](#setup-017)), and whether it's joining or takes part. The sweep goes by that record alone. The setup writes it, and so does the guide's command for taking a repository out. An organization's repository also needs exactly one team with the Maintain role, whose projects its issues go to. The script adds repositories, and never takes one out.

**Context and reasons:** In NobleFactor, every repository that a team maintains takes part. Somebody else's teams were there first. On GitHub Free, that rule would take in private repositories whose workflows can't sign in, and on any plan it would take in ones that the person didn't choose. Where two teams maintain a repository, `star` sends its issues to whichever comes first.

**Alternatives:**

1. Keep the rule, and refuse an account that it doesn't suit. That shuts out many organizations for a reason that they can't see.
2. Go by a topic on each repository, as David-Noble-at-work does. A repository's admins may have given it that topic for something else, and then the sweep would write in a repository that the person didn't choose.
3. Put a mark in each repository, as a variable or a file. The build can't change several marks together, so a run that stops between two of them loses part of what the person agreed to. And the app has no access to files.
4. Have the script take out a repository that isn't chosen again. That would remove things because of an answer, and can't work on an archived one.

**Consequences:**

1. The build stores everything that the person agreed to about the repositories in one write, before it makes anything but a missing `.github` repository.
2. The build turns a repository on when its team, projects, credential and files are there and its daily check has passed. Its own workflows come first, and handle the issues that somebody opened in the meantime. Then its entry says that it takes part, and the sweep looks at it. Until its workflows are on, nothing of the setup's writes there.
3. The topic `issue-model` is for the commands that people run, because everybody who can see a repository can read its topics, and a variable takes a collaborator's access. It decides nothing for the sweep. Those commands would count in a repository that has the topic for a purpose of its own, so the preview names one that isn't chosen, and the build waits until its topic is off. It takes the topic off one that joins, and puts it back when it turns the repository on.
4. A repository stays in until the person takes it out by the guide's steps. They turn off the jobs that could still write there, wait until none is running or in the queue, and take the entry out with a command. The other entries stay, those that are joining as well.
5. Nothing in an archived repository can change, so the build and the sweep pass over it. Once it's unarchived, it takes part as before, and running the script brings it up to date.
6. A variable holds 48 KB, which is room for about 1,500 entries, because an entry needs only the number of its link. The script measures the record before the person agrees, and names the repositories that don't fit.
7. A repository is what its link leads to. The setup and the sweep follow it to GitHub, and need nothing else to identify the repository. The link is the one with the repository's number, `https://api.github.com/repositories/<number>`. A rename doesn't change it, and it shows no private name to somebody who can read `.github`'s variables and not that repository. The sweep passes over a link that leads to no repository of the account, and the next run drops it. A sweep that finds no record, or can't read it, raises an alert.
8. The script stops at a repository that more than one team maintains, until only one does or the person leaves the repository out.
9. The record needs no guard of its own. Whoever can change it can already change the workflows that go by it, so it's as safe as the repository that it's in.
10. NobleFactor keeps its own rule, in the profile that the extension has for Noble Factor's own accounts.

**Evidence:** `read_organization` in `model.star` takes every repository that a team maintains, `read_user` every one with the topic, and `_owner_of` in `participation.star` the first team it finds. None of them checks for an archived repository. GitHub makes an archived one read-only ([Archiving repositories](https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories)). Reading a repository's variable takes a collaborator's access ([Get a repository variable](https://docs.github.com/en/rest/actions/variables#get-a-repository-variable)), changing one takes write access, and one holds up to 48 KB ([Variables reference](https://docs.github.com/en/actions/reference/workflows-and-actions/variables#limits-for-configuration-variables)). The sweep chooses its issues before it writes anything, and fails when an issue's team has no Triage project (`_sweep` in `github-triage-sweep.star`). On 2026-12-24, `https://api.github.com/repositories/1135463241` led to `NobleFactor/noblefactor-engprod`, and the same kind of link to a private repository gave somebody who wasn't signed in a 404. The Owner ruled on 2026-12-24 that a repository's link is enough to identify it. Whoever has access to the repository can follow the link and see, so the setup is as safe as git itself.

```yaml
id: SETUP-015
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:41:09Z'
```

<a id="setup-016"></a>

### 2.16. SETUP-016: Rely on GitHub's own pins, and ask for one only where it's gone

The reference model pins fields to three issue types: Priority and Effort to Bug and Task, and those with the start date and the target date to Feature. A new organization has exactly these pins, because GitHub makes them. Where one of those types, fields or pins is missing, the person puts it back on GitHub's page, after they agree to the preview and before the build. The script says what it has to be, and checks it.

**Context and reasons:** No call pins a field, in REST or GraphQL, so a missing pin takes a person. Nobody can pin a field to a type that isn't there, so a missing type or field has to come back first. If the script made those itself, the account would be partly built while the person still had manual steps to do, against [SETUP-001](#setup-001).

**Alternatives:** Asking for the pins after the build would leave a manual step at the end. Making a missing type or field before the pins would leave a changed account behind when the person stops at the credential. Leaving the pins out would hide the fields when somebody opens an issue.

**Consequences:** Most organizations never see this step. The comparison reads the pins themselves, so it finds one that's missing even where its type and its field are there. An organization keeps the pins and fields of its own, and the preview lists those that the reference model adds. When there's no room for them, the preview says so, and the person decides what to give up.

**Evidence:** GitHub Docs list the four default fields and their pins, which are the ones in `organization.yaml`, and the limits of 25 fields and of 10 pins for each type ([Managing issue fields](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/managing-issue-fields)). They allow 25 types ([Managing issue types](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/managing-issue-types)). NobleFactor-sandbox, made on 2026-11-12, has those fields and pins. On 2026-12-24, neither the GraphQL inputs for issue types and fields nor GitHub's REST API description had one for a pin. `read_organization` in `model.star` already reads each type's pins.

```yaml
id: SETUP-016
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-017"></a>

### 2.17. SETUP-017: Leave existing issues alone unless the person brings them in

For each repository that joins, the script offers to leave alone every issue up to the last one there. The person can give an earlier number instead, or 0 to bring them all in. The sweep passes over every issue up to that number, and each repository has its own.

**Context and reasons:** The daily sweep adds every open issue that breaks a rule to Triage, and comments on it. In an account in use, that's nearly all of them, because none has the reference model's types and fields yet. Hundreds of comments on the first day is nothing that anybody would agree to unseen. One date for the whole account wouldn't prevent it: that would take in an issue opened earlier the same day, and every older issue of a repository added a month later. A time for each repository would still be unclear about an issue opened in the same second. GitHub numbers a repository's issues in the order they're opened, so a number is never unclear.

**Alternatives:** Always bringing them in surprises people. Never bringing them in leaves somebody who wants it with work to do by hand. A trial run of the sweep that writes nothing would prove less, and `star` can't make one until [devlore-cli#1170](https://github.com/NobleFactor/devlore-cli/issues/1170).

**Consequences:**

1. The number is in the repository's entry in the record ([SETUP-015](#setup-015)), from the moment the build starts. The entry also has the number of the last issue that was there at the preview. Later runs keep both.
2. The two numbers sort every issue. Up to the first, it doesn't change. Between the two, it's one that the person brings in, and the sweep puts it in Triage with a comment. After the second, it's new, whether somebody opened it there or moved it in from another repository, which gives it a new number.
3. A new issue goes through the Triage workflow. For one that somebody opened while the build was adding the repository, the build runs that workflow before the sweep looks at the repository.
4. A run that goes on offers the first number again, and keeps the second. The preview shows the first, and how many issues get a Triage row and a comment.
5. The person can change their mind later. The script offers to change the number of a repository that takes part.

**Evidence:** `github-triage-sweep.star` adds a project row and a comment for each issue with a fault. GitHub gives an issue's opening time to the second. On 2026-12-24, the newest 100 issues and pull requests of `NobleFactor/noblefactor-engprod`, and of `cli/cli`, had their numbers in the order of their opening times.

```yaml
id: SETUP-017
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-018"></a>

### 2.18. SETUP-018: Put no private name in public

The logs, summaries and alerts of the sweep and the check give counts and the kind of failure. They never name a private repository, its issues or its projects, and no step has such a name in its environment. A comment on an issue says which rule it breaks, and names no project, schedule, scenario or other issue.

**Context and reasons:** The sweep reads the whole account, private repositories included, and runs in the public `.github` repository. Anybody signed in to GitHub can read a public repository's run logs, and a log shows the environment of each step. A link to a private issue doesn't open for them, but the text beside it gives the repository, the issue's number, its project and what's wrong with it. Who can see a project is a setting of its own, so a comment on a public issue can name a private project, or a private issue that it waits on.

**Alternatives:** Running the sweep in a private repository would hide its log, but a public repository can't call a workflow there, and on GitHub Free a private one can't read the organization's secrets. Hiding only what's private depends on asking correctly about each repository, project and issue.

**Consequences:** Noble Factor's own accounts have the same rule for their sweep's log, summary and alert ([ACCESS-012](4-storage-and-reach.decisions.md#access-012)). Whoever sorts an issue out finds the project and the other issue on GitHub, if they have access. The owner gets a failure's details by running the same command on their own machine.

**Evidence:** [Using workflow run logs](https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs) says who can read a public repository's runs. A log prints each step's environment, as [one of this repository's checks](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/51523797117/job/159237843212) does with `RESULT`. `faults` in `github-triage-sweep.star` names projects, a schedule and a waiting issue in its messages, which the comment repeats, and both Triage templates print the scenario's project and option. A project's visibility is its own ([Managing visibility of your projects](https://docs.github.com/en/issues/planning-and-tracking-with-projects/managing-your-project/managing-visibility-of-your-projects)).

```yaml
id: SETUP-018
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-019"></a>

### 2.19. SETUP-019: Let the next activity report a daily job that stopped

Every Triage run looks at when the sweep and its own repository's daily check last passed on schedule, and every daily check looks at the sweep. When that's more than two days ago, it raises an alert in its own repository. A job that somebody turned off by hand raises none, but the script stops until it's on again, before it changes anything.

**Context and reasons:** GitHub turns off a public repository's scheduled workflows after 60 days without activity there. An account's `.github` repository can easily be quiet for that long, and nothing says that GitHub lets anybody know. A sweep that stopped would then look like a sweep with nothing to do. And a repository whose own check stopped would get no more warnings about its credential, while the sweep went on elsewhere.

**Alternatives:** A timer outside GitHub, on the person's machine, would notice sooner, and is one more thing to install and keep. A daily change to the repository, only to keep it active, fills its history with nothing.

**Consequences:** While any repository that takes part is active, or private, its daily check reports a stopped sweep within days. The next new issue in a repository reports that repository's own stopped check. Until then there was no issue for the sweep to miss, or for the credential to serve. Until a new job has run once, the two days count from when the build added it. Running the setup script again turns on a job that GitHub turned off. One that a person turned off is theirs to turn on, because running it proves the setup and a renewal. Both looks take only the run's own token. The Triage workflow gives that token `actions: read`, without which it can't see the runs of a private repository. When it can't read them, the alert says that, and not that the job stopped.

**Evidence:** [Events that trigger workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) gives the 60 days. `check_watched` in `credentials-check.sh` already looks at the age of another repository's last run. GitHub's API gives a workflow's state, with `disabled_inactivity` for one that GitHub turned off and `disabled_manually` for one that a person did. Nobody can start a workflow that's off ([Disabling and enabling a workflow](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows)). `triage.organization.yml` and `triage.user.yml` give their run's token `contents: read` and `issues: write` alone, and GitHub withholds what a workflow doesn't list ([Workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions)).

```yaml
id: SETUP-019
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```

<a id="setup-020"></a>

### 2.20. SETUP-020: Delete the old key or token after the build

When a new key or token has replaced an old one, the person deletes the old one on GitHub's page, after the build. That's the one manual step that doesn't come before it, and so the one exception to [SETUP-001](#setup-001). The setup is complete without it.

**Context and reasons:** The old one has to work until every repository's daily check has passed with the new one. No script can delete it. GitHub has no call that deletes an app's key, and one that revokes a token takes the token itself, which nobody can read back.

**Alternatives:**

1. Delete the old one before the build. Issue tracking then stops in the account until the build ends, and stays stopped if the build does.
2. Leave it, and say nothing. The old one still gives access to whoever has it.

**Consequences:** The script says which day the old one dates from, opens GitHub's page for it, and asks the person to say when it's deleted. The record keeps a note until then, and every run asks again.

**Evidence:** The Owner ruled on 2026-12-24 that deleting the old key or token may be the one manual step after the build. GitHub's REST API has no call for an app's private keys, and [Revoke a list of credentials](https://docs.github.com/en/rest/credentials/revoke) takes the credentials themselves.

```yaml
id: SETUP-020
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-24'
recorded_at: '2026-12-24T21:34:46Z'
```
