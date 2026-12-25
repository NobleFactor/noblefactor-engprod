---
title: "Issue tracking, iteration 2: roadmap"
type: Roadmap
status: Draft
created: 2026-12-24
updated: 2026-12-24
owner: "NobleFactor/engprod"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/588
---

# Issue tracking, iteration 2: roadmap

[Schedule](https://github.com/orgs/NobleFactor/projects/26/views/2?filterQuery=schedule%3A%22issue+tracking%2C+iteration+2%22) · [Schedule issue](https://github.com/NobleFactor/noblefactor-engprod/issues/588) · [Design](../architecture/issue-data-model/index.md)

This schedule began on 2026-11-17, before a schedule needed a roadmap. Its steps supply this one, written on 2026-12-24. Section 2 is history, and section 3 is what's left.

## 1. Outcome

**Before:** Iteration 1 put the issue data model in use, and `star github` could move, read, make and end schedules and scenarios. People still reopened issues, triaged and handled pull requests by hand. Triage held epics, features and Schedule issues that somebody had classified long before.

**After:** Every open addition and fix that issue tracking needs in `star github` works and has its evidence, or closes as overtaken. Triage holds only issues that wait for a decision.

## 2. What shipped

| # | Result | Steps | When |
| --- | --- | --- | --- |
| 1 | `star` opens, moves, closes and reopens issues, schedules and scenarios with the same four verbs | [#589](https://github.com/NobleFactor/noblefactor-engprod/issues/589), [#338](https://github.com/NobleFactor/noblefactor-engprod/issues/338), [#590](https://github.com/NobleFactor/noblefactor-engprod/issues/590), [#587](https://github.com/NobleFactor/noblefactor-engprod/issues/587), [#595](https://github.com/NobleFactor/noblefactor-engprod/issues/595), [#597](https://github.com/NobleFactor/noblefactor-engprod/issues/597), [#602](https://github.com/NobleFactor/noblefactor-engprod/issues/602) | November 19 |
| 2 | A merge on GitHub carries its sign-off, and closes the issues it completes | [#605](https://github.com/NobleFactor/noblefactor-engprod/issues/605), [#608](https://github.com/NobleFactor/noblefactor-engprod/issues/608) | November 19, [#610](https://github.com/NobleFactor/noblefactor-engprod/pull/610) |
| 3 | A command that stopped partway finishes when somebody runs it again | [#606](https://github.com/NobleFactor/noblefactor-engprod/issues/606), [#607](https://github.com/NobleFactor/noblefactor-engprod/issues/607), [#609](https://github.com/NobleFactor/noblefactor-engprod/issues/609) | November 19 and 20, [#610](https://github.com/NobleFactor/noblefactor-engprod/pull/610) and [#612](https://github.com/NobleFactor/noblefactor-engprod/pull/612) |
| 4 | One page lists the credentials that issue tracking runs on, and each repository checks its own every day | [#451](https://github.com/NobleFactor/noblefactor-engprod/issues/451), [#621](https://github.com/NobleFactor/noblefactor-engprod/issues/621), [#626](https://github.com/NobleFactor/noblefactor-engprod/issues/626), [#633](https://github.com/NobleFactor/noblefactor-engprod/issues/633), [.github#25](https://github.com/NobleFactor/.github/issues/25), [devlore-cli#1243](https://github.com/NobleFactor/devlore-cli/issues/1243), [devlore-registry#105](https://github.com/NobleFactor/devlore-registry/issues/105), [devlore.noblefactor.com#552](https://github.com/NobleFactor/devlore.noblefactor.com/issues/552) | November 21 to 24 |
| 5 | A pull request script runs under the bash that macOS has, and waits for every check | [#629](https://github.com/NobleFactor/noblefactor-engprod/issues/629), [#636](https://github.com/NobleFactor/noblefactor-engprod/issues/636), [#638](https://github.com/NobleFactor/noblefactor-engprod/issues/638) | November 24 to December 11 |
| 6 | Before a model backup, `star` checks what the sign-in can reach, so the saved model is whole | [#745](https://github.com/NobleFactor/noblefactor-engprod/issues/745) | December 24, [#747](https://github.com/NobleFactor/noblefactor-engprod/pull/747) |

[#640](https://github.com/NobleFactor/noblefactor-engprod/issues/640) closed as overtaken: the gate that it tested no longer exists.

## 3. What remains

| # | Result | Steps |
| --- | --- | --- |
| 1 | The design, the documents, the records and the code agree, and Triage holds only what waits for a decision | [#746](https://github.com/NobleFactor/noblefactor-engprod/issues/746), [#598](https://github.com/NobleFactor/noblefactor-engprod/issues/598), [#591](https://github.com/NobleFactor/noblefactor-engprod/issues/591) |
| 2 | `star github` has none of its known faults | [#603](https://github.com/NobleFactor/noblefactor-engprod/issues/603), [#611](https://github.com/NobleFactor/noblefactor-engprod/issues/611), [#722](https://github.com/NobleFactor/noblefactor-engprod/issues/722), [#212](https://github.com/NobleFactor/noblefactor-engprod/issues/212), [#487](https://github.com/NobleFactor/noblefactor-engprod/issues/487), [#594](https://github.com/NobleFactor/noblefactor-engprod/issues/594), [#635](https://github.com/NobleFactor/noblefactor-engprod/issues/635) |
| 3 | Triage has commands of its own, and nothing crosses from one account to the other | [#409](https://github.com/NobleFactor/noblefactor-engprod/issues/409), [#593](https://github.com/NobleFactor/noblefactor-engprod/issues/593), [#428](https://github.com/NobleFactor/noblefactor-engprod/issues/428), [#504](https://github.com/NobleFactor/noblefactor-engprod/issues/504) |
| 4 | Every repository says when one of its tokens stops working | [#613](https://github.com/NobleFactor/noblefactor-engprod/issues/613) |
| 5 | `star github` has a generated reference, manual pages and help, as a built-in command does | [#592](https://github.com/NobleFactor/noblefactor-engprod/issues/592), [devlore-cli#1185](https://github.com/NobleFactor/devlore-cli/issues/1185), [devlore-cli#1235](https://github.com/NobleFactor/devlore-cli/issues/1235), [devlore-cli#1236](https://github.com/NobleFactor/devlore-cli/issues/1236), [devlore-cli#1237](https://github.com/NobleFactor/devlore-cli/issues/1237), [devlore-cli#841](https://github.com/NobleFactor/devlore-cli/issues/841), [#315](https://github.com/NobleFactor/noblefactor-engprod/issues/315) |
| 6 | The model commands are fast, ask before they change anything, and need no reference file | [#470](https://github.com/NobleFactor/noblefactor-engprod/issues/470), [#471](https://github.com/NobleFactor/noblefactor-engprod/issues/471), [#474](https://github.com/NobleFactor/noblefactor-engprod/issues/474), [#476](https://github.com/NobleFactor/noblefactor-engprod/issues/476) |
| 7 | `star` runs the pull request process from start to end | [#145](https://github.com/NobleFactor/noblefactor-engprod/issues/145) |
| 8 | Faults found on the way, in other repositories and rules | [#475](https://github.com/NobleFactor/noblefactor-engprod/issues/475), [devlore-cli#1241](https://github.com/NobleFactor/devlore-cli/issues/1241), [devlore.noblefactor.com#551](https://github.com/NobleFactor/devlore.noblefactor.com/issues/551), [.github#29](https://github.com/NobleFactor/.github/issues/29) |

[Issue tracking setup](issue-tracking-setup.md) builds on this one: it lets anyone set up the same system on an account of their own.

## 4. When it ends

The [Schedule issue](https://github.com/NobleFactor/noblefactor-engprod/issues/588) has the exit criteria. This roadmap agrees with what the schedule delivered when it closes.
