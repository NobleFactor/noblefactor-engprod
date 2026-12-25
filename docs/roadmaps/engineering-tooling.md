---
title: "Engineering tooling: roadmap"
type: Roadmap
status: Draft
created: 2026-12-24
updated: 2026-12-24
owner: "NobleFactor/engprod"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/232
---

# Engineering tooling: roadmap

[Schedule](https://github.com/orgs/NobleFactor/projects/26/views/2?filterQuery=schedule%3A%22lint+tooling%22) · [Schedule issue](https://github.com/NobleFactor/noblefactor-engprod/issues/232)

This schedule, lint tooling, began on 2026-09-23. On 2026-12-20 it took in the open steps of [process tooling](https://github.com/NobleFactor/noblefactor-engprod/issues/206), and its name becomes engineering tooling once `star` can rename a schedule. A schedule needed no roadmap when it began, so the steps of both supply this one, written on 2026-12-24. Section 2 is history, and section 3 is what's left.

## 1. Outcome

**Before:** Two or three programs checked the same thing by different rules, some checks reported success without having run, and nothing checked Starlark, PowerShell or a manifest. People retyped a pull request's script by hand each time.

**After:** Each check has one implementation, in `star`, which an engineer, the commit hook and CI all run the same way. Each finding has its fix. An agent opens, works, submits and closes with tools from the base layer, and each tool checks what it needs before it changes anything.

## 2. What shipped

| # | Result | Steps | When |
| --- | --- | --- | --- |
| 1 | The issue report covers all three repositories, the working rules say what "works" means, and a lane and a schedule have a definition | [#202](https://github.com/NobleFactor/noblefactor-engprod/issues/202), [#196](https://github.com/NobleFactor/noblefactor-engprod/issues/196), [#203](https://github.com/NobleFactor/noblefactor-engprod/issues/203), [#210](https://github.com/NobleFactor/noblefactor-engprod/issues/210) | September 11 to 13, [#207](https://github.com/NobleFactor/noblefactor-engprod/pull/207), [#208](https://github.com/NobleFactor/noblefactor-engprod/pull/208) and [#211](https://github.com/NobleFactor/noblefactor-engprod/pull/211) |
| 2 | `git close-branch` removes every trace of a branch in one place | [#204](https://github.com/NobleFactor/noblefactor-engprod/issues/204) | September 12, [#209](https://github.com/NobleFactor/noblefactor-engprod/pull/209) |
| 3 | A check of American spelling runs over prose | [#234](https://github.com/NobleFactor/noblefactor-engprod/issues/234) | September 23, [#235](https://github.com/NobleFactor/noblefactor-engprod/pull/235) |
| 4 | `star` finds the extensions it installed, whatever the prefix | [devlore-cli#989](https://github.com/NobleFactor/devlore-cli/issues/989) | September 30, [devlore-cli#991](https://github.com/NobleFactor/devlore-cli/pull/991) |
| 5 | devlore-cli's own files declare its license | [devlore-cli#999](https://github.com/NobleFactor/devlore-cli/issues/999) | November 7 |
| 6 | The issue report gives one record for each issue, and `star` renders it | [#190](https://github.com/NobleFactor/noblefactor-engprod/issues/190) | November 17 |
| 7 | `git deliver-pr finish` checks everything first, then finishes or changes nothing | [#725](https://github.com/NobleFactor/noblefactor-engprod/issues/725) | December 23, [#744](https://github.com/NobleFactor/noblefactor-engprod/pull/744) |
| 8 | One step in a private repository | Not named here | September 28 |

Two steps closed as overtaken: [#178](https://github.com/NobleFactor/noblefactor-engprod/issues/178), because the report can't lose an issue that way any more, and [#200](https://github.com/NobleFactor/noblefactor-engprod/issues/200), because `git open-branch` now goes by an issue's type.

## 3. What remains

| # | Result | Steps |
| --- | --- | --- |
| 1 | `star` can rename a schedule, so this one gets its name | [#727](https://github.com/NobleFactor/noblefactor-engprod/issues/727) |
| 2 | One frontmatter check and one manifest check, both in `star` | [#231](https://github.com/NobleFactor/noblefactor-engprod/issues/231), [devlore-cli#932](https://github.com/NobleFactor/devlore-cli/issues/932), [devlore-cli#838](https://github.com/NobleFactor/devlore-cli/issues/838) |
| 3 | The Go, Starlark and copyright checks find what they should, and their fixes damage nothing | [devlore-cli#938](https://github.com/NobleFactor/devlore-cli/issues/938), [devlore-cli#721](https://github.com/NobleFactor/devlore-cli/issues/721), [devlore-cli#997](https://github.com/NobleFactor/devlore-cli/issues/997), [devlore-cli#994](https://github.com/NobleFactor/devlore-cli/issues/994), [devlore-cli#998](https://github.com/NobleFactor/devlore-cli/issues/998), [devlore-cli#1000](https://github.com/NobleFactor/devlore-cli/issues/1000) |
| 4 | CI and the commit hook run every check, on every platform | [devlore-cli#964](https://github.com/NobleFactor/devlore-cli/issues/964), and a step in a private repository |
| 5 | Checks run on every document, JSON file and YAML file that changes, and the manual pages have the BSD format | [#710](https://github.com/NobleFactor/noblefactor-engprod/issues/710), [#719](https://github.com/NobleFactor/noblefactor-engprod/issues/719), [#723](https://github.com/NobleFactor/noblefactor-engprod/issues/723), [#726](https://github.com/NobleFactor/noblefactor-engprod/issues/726) |
| 6 | The process tools have their documents beside them, and nothing dead remains | [#144](https://github.com/NobleFactor/noblefactor-engprod/issues/144), [#205](https://github.com/NobleFactor/noblefactor-engprod/issues/205), [devlore-cli#886](https://github.com/NobleFactor/devlore-cli/issues/886) |

## 4. When it ends

The [Schedule issue](https://github.com/NobleFactor/noblefactor-engprod/issues/232) has the deliverable. This roadmap agrees with what the schedule delivered when it closes.
