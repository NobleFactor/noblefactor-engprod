---
title: "Issue tracking setup roadmap"
type: Roadmap
status: Draft
created: 2026-12-23
updated: 2026-12-23
---

<a id="issue-tracking-setup-roadmap"></a>

# Issue tracking setup roadmap

[Up: Agentic developer workstation roadmap](agentic-developer-workstation.md) · [Design](../architecture/issue-data-model/11-setting-up-an-account.md) · [Decisions](../architecture/issue-data-model/11-setting-up-an-account.decisions.md)

This roadmap says how the design for [setting up an account](../architecture/issue-data-model/11-setting-up-an-account.md) gets built, in five increments. **The first is a script that the Owner can run on David-Noble-at-work-sandbox,** because a user account needs no app and no teams. Nobody outside Noble Factor uses the setup until all five are done.

It proposes one implementation schedule and opens none. The design schedule's Developer opens it once the Owner approves.

## 1. Increments

Each increment leaves something the Owner can see working. Each brings its own part of the guide, the manual page and the tests.

| # | Increment | What the Owner sees | Decisions |
| --- | --- | --- | --- |
| 1 | **A user account, start to finish.** The script lists what it needs, checks the tools and the sign-in, asks which repositories take part, shows the preview, takes the token at a hidden prompt, and builds with `model apply` as it is | They run it on David-Noble-at-work-sandbox. It pauses at the sign-in and the token, then builds without a question. It ends by naming the project views still to group and sort by hand | [SETUP-001](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-001) to [004](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-004) |
| 2 | **An organization, start to finish.** The script adds the app, the teams, and the checks of the plan and of the Actions settings. `token make` works without a Key Vault | They run it on NobleFactor-sandbox. It pauses to confirm and install the app | [SETUP-005](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-005), [006](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-006) |
| 3 | **No step left after the build.** `model apply` creates project views through the REST API, with their grouping and sorting. `Clear-TestAccount` empties a test account, since GitHub sets a view's grouping only when it creates the view | They empty each test account and run the script again, and a comparison finds nothing left | [SETUP-008](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-008), [013](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-013) |
| 4 | **Only what they need, and nothing of ours.** The named list of files, with the daily check and the daily sweep; one commit for our workflows; alerts to somebody in the account; secrets named for their purpose; and an app without access to code | Both daily checks pass on both test accounts. A search of each finds our name only in the address of our repository | [SETUP-007](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-007), [009](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-009) to [012](../architecture/issue-data-model/11-setting-up-an-account.decisions.md#setup-012) |
| 5 | **Built from nothing, twice.** The Owner empties both test accounts, sets each up from the guide alone, and then takes the system out of one as the guide says | The evidence that [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) asks for | All |

## 2. Dependencies

| # | This | Waits for | Why |
| --- | --- | --- | --- |
| 1 | Increment 2 | Increment 1 | It extends the same script |
| 2 | Increment 3's proof | Increments 1 and 2 | It runs the script on both accounts |
| 3 | Increment 5 | All the others, and [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614) | The proof has to be of what other people get. #614 stops the build's pull requests from saying that an agent wrote them when a person ran the script |

Work on increments 1, 3 and 4 can start at once, because they change different files: the script, the way `apply` makes views, and the workflows with the files an account receives.

## 3. The first increment

It's the smallest thing the Owner can run on a test account, because it needs no change to `star`. The script passes the token to `model apply` through an environment variable, which `--token` already takes.

It's done when the Owner has run it on David-Noble-at-work-sandbox, and:

1. a run with no sign-in, and one with a token that lacks a scope, each stop with the step to take, and nothing on GitHub has changed
2. a run that they stop after the token, and start again, carries on
3. a complete run leaves only the grouping and sorting of project views to do by hand
4. an issue opened from a form in that account reaches Triage

By our records the account still holds November's setup, so this shows an account being brought up to date. Increment 3 empties it first, and shows one built from nothing.

## 4. Left out of the first version

| # | What | Why | Where it goes |
| --- | --- | --- | --- |
| 1 | A copy of the credential in a Key Vault | Most people have none | `star github token make --vault` still makes one |
| 2 | A backup of the account's model | The command clones into `~/Workspace` and expects a branch named `main`. The reference model rebuilds what the setup made | The guide names the command |
| 3 | A date for changing the app's key | The key doesn't expire, and the daily check works without the date | The guide says how to change the key |
| 4 | Leaving out a repository that a team maintains, in an organization | It takes a change to the model | A later version, if people ask |
| 5 | Private repositories of an organization on GitHub Free | Each would need secrets of its own | A later version, if people ask |
| 6 | A script that takes the system out | It's rarely done, and takes a few clicks for each repository | A later version, if people ask |
| 7 | Windows | The script is bash | When `star` can ask questions, the script can become a command ([devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136)) |
| 8 | The new names of the secrets, in NobleFactor itself | Its key is due to change on 2027-02-04, and a new secret needs a new key anyway | A Task of its own at that date. The shared workflows take both names until then |

## 5. Risks

| # | Risk | What we do about it |
| --- | --- | --- |
| 1 | GitHub treats a user account's views differently from an organization's | Increment 3 tries it on David-Noble-at-work-sandbox. If it fails, the Schedule and Scenario projects can be copied from public templates |
| 2 | Changing the shared workflows breaks our own daily checks | They take both sets of names, and our accounts follow `develop`, so a break shows on us first |
| 3 | A test account's leftovers hide a fault | From increment 3, each is emptied before a proof |

## 6. Decisions the Owner has to make

| # | Decision | Needed before | Recommendation |
| --- | --- | --- | --- |
| 1 | Which files and settings an account receives | Increment 4 | The six forms, the Triage workflow, the daily check and the daily sweep, and nothing else |
| 2 | Whether private repositories of an organization on GitHub Free take part | Increment 2 | No, not in the first version |
| 3 | Whether an organization can leave out a repository that a team maintains | Increment 2 | No, not in the first version. The preview shows them all |
| 4 | How our workflows are pinned, since noblefactor-engprod has no releases | Increment 4 | By commit |
| 5 | Whether our own two accounts stay on `develop` | Increment 4 | Yes |
| 6 | Whether a new app loses access to contents and pull requests | Increment 4 | Yes |
| 7 | The new names of the secrets, and when NobleFactor takes them | Increment 4 | `ISSUE_TRACKING_APP_ID` and `ISSUE_TRACKING_APP_PRIVATE_KEY`, with the key change due on 2027-02-04 |

## 7. Proposed schedule

**Name:** issue tracking setup.

**Before:** Our issue tracking system can be set up only by people who know how it works inside, and parts of it name Noble Factor or its Owner.

**After:** Anyone can set it up on a GitHub account they own by running one script, as the Owner has shown on both GitHub test accounts, each emptied first.

Its steps are the five increments, one Task each, in order. Every Task has [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) as its parent. #614 stays where it is, and blocks increment 5.
