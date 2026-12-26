---
title: "Issue tracking setup roadmap"
type: Roadmap
status: Approved
created: 2026-12-23
updated: 2026-12-24
---

<a id="issue-tracking-setup-roadmap"></a>

# Issue tracking setup roadmap

[Up: Agentic developer workstation roadmap](agentic-developer-workstation.md) · [Design](../architecture/issue-data-model/11-setting-up-an-account.md) · [Decisions](../architecture/issue-data-model/11-setting-up-an-account.decisions.md)

This roadmap says how the design for [setting up an account](../architecture/issue-data-model/11-setting-up-an-account.md) gets built, in five increments. **The first is a script that the Owner can run on both GitHub test accounts, and that changes nothing:** it asks its questions, shows the preview and stops. Nobody outside Noble Factor uses the setup until all five are complete.

One implementation schedule builds it, [#761](https://github.com/NobleFactor/noblefactor-engprod/issues/761), which opened on 2026-12-24.

## 1. Increments

Each increment leaves something the Owner can see working. Each brings its own part of the guide, the manual page and the tests.

| # | Increment | Visible result | Decisions |
| --- | --- | --- | --- |
| 1 | **Everything up to the preview.** The script takes the target account, checks the tools and the sign-in, asks its questions, and shows every change that the build would make, for both kinds of account | The Owner runs it on both test accounts, from Windows too. It lists what each would get, names nothing of Noble Factor's, and changes nothing | [SETUP-001](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-001) to [003](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-003), [005](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-005), [009](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-009), [012](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-012), [014](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-014), [015](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-015), [017](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-017) |
| 2 | **A user account, built.** The manual steps and the token, then the labels, projects with their views, forms, Triage workflow and daily check, all the account's own | `Clear-TestAccount` empties David-Noble-at-work-sandbox. The Owner runs the script, makes the token when it asks, and it builds without another question. Stopped partway and run again from another machine, one with Windows, it finishes with a new token. An issue opened from a form reaches Triage | [SETUP-004](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-004), [006](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-006), [008](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-008), [010](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-010), [013](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-013) |
| 3 | **An organization, built.** The types and fields, the teams, and the app with its smaller permissions, whose key only the chosen repositories can read | The same on NobleFactor-sandbox, where the Owner confirms and installs the app when the script asks, and puts back a default field and a pin, which the test starts without | [SETUP-007](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-007), [011](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-011), [016](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-016) |
| 4 | **It looks after itself.** The daily sweep, logs that name nothing private, alerts when the daily jobs stop, a renewed key or token, updates, and repositories that join on a later run | On both test accounts, the sweep finds an issue that missed Triage and passes over the ones left alone, a wrong credential raises an alert, and a renewal closes it. A repository added by a second run keeps its older issues out of the sweep, which leaves it alone until it's finished | [SETUP-018](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-018), [019](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-019), [020](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-020) |
| 5 | **Proved from nothing, twice.** The Owner and the Developer empty each test account, set it up from the guide alone, stop partway and finish, use it, and then take it out of the system | The evidence that [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) asks for, from the [runs in the design](../architecture/issue-data-model/11-setting-up-an-account.md#9-quality-and-proof). The merged guide, with a link to it in the issue data model | All |

## 2. Dependencies

| # | This | Waits for | Why |
| --- | --- | --- | --- |
| 1 | Increments 2 and 3 | Increment 1 | The build makes what the preview shows |
| 2 | Increment 3 | Increment 2 | It extends the same build, which is simpler to prove without an app and teams |
| 3 | Increment 4 | Increments 2 and 3 | The daily jobs run in an account that's set up |
| 4 | Increment 5 | All the others, and [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614) | The proof has to be of what other people get. #614 has the build's pull requests name who ran the script, and merge only the commit whose checks passed |

## 3. The first increment

It changes nothing on GitHub, so the Owner can run it on any account they own, and see what a setup would do there.

It's done when the Owner has run it on NobleFactor-sandbox and David-Noble-at-work-sandbox, and all of these are true:

1. A run with no sign-in, and one with a sign-in that isn't the owner's, each stop with the step to take.
2. The preview lists each change that a build would make, with what it replaces first.
3. A repository that the Owner leaves out isn't in the preview, although a team maintains it. The preview names one that has the topic already, with what to do about it.
4. The script reads the whole of an account that has more repositories than GitHub gives in one answer.
5. It reads nothing from NobleFactor or David-Noble-at-work, and refuses both.
6. Nothing on either account has changed.
7. The tests show what it says about an archived repository, an empty one, a missing pin, no room for something that the setup needs, a file of the account's own in the place of one of the setup's, two forms of the same name, and a daily job that somebody turned off.
8. A run on Windows, from PowerShell, shows the same preview. So does one where Git's home folder isn't in the person's profile, with `XDG_DATA_HOME` and `XDG_STATE_HOME` unset.

## 4. Left out of the first version

| # | What | Why | Where it goes |
| --- | --- | --- | --- |
| 1 | A copy of the credential in a Key Vault | Most people have none | `star github token make --vault` still makes one |
| 2 | A backup of the account's model | The command clones into `~/Workspace` and expects a branch named `main`. The reference model rebuilds what the setup made | The guide names the command |
| 3 | Private repositories of an organization on GitHub Free | Each would need secrets of its own | A later version, if people ask |
| 4 | A repository that two teams share | Its issues go to one team's projects | A later version, if people ask |
| 5 | A script that takes out one repository, or the whole system | It's rarely done, and takes a few steps for each repository | The guide has the steps. A later version, if people ask |

## 5. Risks

| # | Risk | Mitigation |
| --- | --- | --- |
| 1 | GitHub treats a user account's views differently from an organization's | Increment 2 tries the call before anything else. If it fails, the Owner decides what to do instead |
| 2 | The files that an account receives drift from the ones Noble Factor's own accounts run | From increment 1, a test fills them in with those accounts' profile and compares the two |
| 3 | A change to the shared `star` commands breaks Noble Factor's own accounts | Each command keeps those accounts' profile, and the tests run with both |
| 4 | A test account's leftovers hide a fault | `Clear-TestAccount` comes with increment 2, before the first build |
| 5 | `star`'s GitHub commands fail on Windows, where there's no record of them running | Increment 1 runs the ones that read, and increments 2 and 3 the ones that make a credential and build. From increment 1 on, CI tests the setup on Windows |

## 6. The Owner's rulings

The Owner has ruled on what shapes the work. The input is a target account, and each kind follows its own process ([SETUP-014](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-014)). Every question and manual step comes before the build ([SETUP-001](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-001)), except deleting an old key or token, which comes last ([SETUP-020](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-020)). A target account is independent of Noble Factor's ([SETUP-010](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-010)).

The Owner accepted the other 16 decisions on 2026-12-24. Rows 3 and 4 of [section 4](#4-left-out-of-the-first-version) are the ones that limit who can use the first version.

<a id="7-proposed-schedule"></a>

## 7. The schedule

**Name:** issue tracking setup, [#761](https://github.com/NobleFactor/noblefactor-engprod/issues/761).

**Before:** Only people who know how Noble Factor's issue tracking system works inside can set it up, and an account set up with it runs Noble Factor's workflows from Noble Factor's repository.

**After:** Anyone can set it up on a GitHub account they own by running one script, and the account depends on none of Noble Factor's. The Owner has shown it on both GitHub test accounts, each emptied first.

Its steps are the five increments, one Task each, in order: [#762](https://github.com/NobleFactor/noblefactor-engprod/issues/762), [#763](https://github.com/NobleFactor/noblefactor-engprod/issues/763), [#764](https://github.com/NobleFactor/noblefactor-engprod/issues/764), [#765](https://github.com/NobleFactor/noblefactor-engprod/issues/765) and [#766](https://github.com/NobleFactor/noblefactor-engprod/issues/766). Every one has [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) as its parent. [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614) keeps its own parent, and comes before increment 5, which waits for it.
