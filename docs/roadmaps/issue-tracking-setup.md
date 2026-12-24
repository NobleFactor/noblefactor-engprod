---
title: "Issue tracking setup roadmap"
type: Roadmap
status: Draft
created: 2026-12-23
updated: 2026-12-24
---

<a id="issue-tracking-setup-roadmap"></a>

# Issue tracking setup roadmap

[Up: Agentic developer workstation roadmap](agentic-developer-workstation.md) · [Design](../architecture/issue-data-model/11-setting-up-an-account.md) · [Decisions](../architecture/issue-data-model/11-setting-up-an-account.decisions.md)

This roadmap says how the design for [setting up an account](../architecture/issue-data-model/11-setting-up-an-account.md) gets built, in five increments. **The first is a script that the Owner can run on both GitHub test accounts, and that changes nothing:** it asks its questions, shows the preview and stops. Nobody outside Noble Factor uses the setup until all five are done.

It proposes one implementation schedule and opens none. The design schedule's Developer opens it once the Owner approves.

## 1. Increments

Each increment leaves something the Owner can see working. Each brings its own part of the guide, the manual page and the tests.

| # | Increment | What the Owner sees | Decisions |
| --- | --- | --- | --- |
| 1 | **Everything up to the preview.** The script takes the target account, checks the tools and the sign-in, asks its questions, and shows every change that the build would make, for both kinds of account | They run it on both test accounts. It lists what each would get, names nothing of ours, and changes nothing | [SETUP-001](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-001) to [003](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-003), [005](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-005), [009](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-009), [012](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-012), [014](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-014), [015](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-015), [017](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-017) |
| 2 | **A user account, built.** The manual steps and the token, then the labels, projects with their views, forms, Triage workflow and daily check, all the account's own | `Clear-TestAccount` empties David-Noble-at-work-sandbox. They run the script, make the token when it asks, and it builds without another question. Stopped partway and run again from another machine, it finishes with a new token. An issue opened from a form reaches Triage | [SETUP-004](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-004), [006](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-006), [008](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-008), [010](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-010), [013](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-013) |
| 3 | **An organization, built.** The types and fields, the teams, and the app with its smaller permissions, whose key only the chosen repositories can read | The same on NobleFactor-sandbox, where they confirm and install the app when the script asks, and put back a default field and a pin that were taken away first | [SETUP-007](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-007), [011](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-011), [016](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-016) |
| 4 | **It looks after itself.** The daily sweep, logs that name nothing private, alerts when the daily jobs stop, a renewed key or token, updates, and repositories that join on a later run | On both test accounts, the sweep finds an issue that missed Triage and passes over the ones left alone, a wrong credential raises an alert, and a renewal closes it. A repository added by a second run keeps its older issues out of the sweep, and is left alone until it's finished | [SETUP-018](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-018), [019](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-019), [020](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-020) |
| 5 | **Proved from nothing, twice.** Each test account is emptied, set up from the guide alone, stopped partway and finished, used, and then taken out of the system | The evidence that [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) asks for, from the [runs in the design](../architecture/issue-data-model/11-setting-up-an-account.md#9-quality-and-proof). The guide is merged, and the issue data model links it | All |

## 2. Dependencies

| # | This | Waits for | Why |
| --- | --- | --- | --- |
| 1 | Increments 2 and 3 | Increment 1 | The build makes what the preview shows |
| 2 | Increment 3 | Increment 2 | It extends the same build, which is simpler to prove without an app and teams |
| 3 | Increment 4 | Increments 2 and 3 | The daily jobs run in an account that's set up |
| 4 | Increment 5 | All the others, and [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614) | The proof has to be of what other people get. #614 has the build's pull requests name who ran the script, and merge only the commit whose checks passed |

## 3. The first increment

It changes nothing on GitHub, so the Owner can run it on any account they own, and see what a setup would do there.

It's done when the Owner has run it on NobleFactor-sandbox and David-Noble-at-work-sandbox, and:

1. a run with no sign-in, and one with a sign-in that isn't the owner's, each stop with the step to take
2. the preview lists each change that a build would make, with what it replaces first
3. a repository that the Owner leaves out isn't in the preview, although a team maintains it. One that has the topic already is named, with what to do about it
4. an account with more repositories than GitHub gives in one answer is read whole
5. it reads nothing from NobleFactor or David-Noble-at-work, and refuses both
6. nothing on either account has changed
7. the tests show what it says about an archived repository, an empty one, a missing pin, no room for something that the setup needs, a file of the account's own in the place of one of ours, two forms of the same name, and a daily job that somebody turned off

## 4. Left out of the first version

| # | What | Why | Where it goes |
| --- | --- | --- | --- |
| 1 | A copy of the credential in a Key Vault | Most people have none | `star github token make --vault` still makes one |
| 2 | A backup of the account's model | The command clones into `~/Workspace` and expects a branch named `main`. The reference model rebuilds what the setup made | The guide names the command |
| 3 | Private repositories of an organization on GitHub Free | Each would need secrets of its own | A later version, if people ask |
| 4 | A repository that two teams share | Its issues go to one team's projects | A later version, if people ask |
| 5 | A script that takes out one repository, or the whole system | It's rarely done, and takes a few steps for each repository | The guide has the steps. A later version, if people ask |
| 6 | Windows | The script is bash | When `star` can ask questions, the script can become a command ([devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136)) |

## 5. Risks

| # | Risk | What we do about it |
| --- | --- | --- |
| 1 | GitHub treats a user account's views differently from an organization's | Increment 2 tries the call before anything else. If it fails, the Owner decides what to do instead |
| 2 | The files that an account receives drift from the ones our own accounts run | From increment 1, a test fills them in with our accounts' profile and compares the two |
| 3 | A change to the shared `star` commands breaks our own accounts | Each command keeps our accounts' profile, and the tests run with both |
| 4 | A test account's leftovers hide a fault | `Clear-TestAccount` comes with increment 2, before the first build |

## 6. The Owner's rulings

The Owner has ruled on what shapes the work. The input is a target account, and each kind follows its own process ([SETUP-014](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-014)). Every question and manual step comes before the build ([SETUP-001](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-001)), except deleting an old key or token, which comes last ([SETUP-020](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-020)). A target account is independent of ours ([SETUP-010](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-010)).

Approving the design accepts the other decisions. Rows 3 and 4 of [section 4](#4-left-out-of-the-first-version) are the ones that limit who can use the first version.

## 7. Proposed schedule

**Name:** issue tracking setup.

**Before:** Our issue tracking system can be set up only by people who know how it works inside, and an account set up with it runs our workflows from our repository.

**After:** Anyone can set it up on a GitHub account they own by running one script, and the account depends on none of ours. The Owner has shown it on both GitHub test accounts, each emptied first.

Its steps are the five increments, one Task each, in order. Every Task has [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) as its parent. #614 stays where it is, and blocks increment 5.
