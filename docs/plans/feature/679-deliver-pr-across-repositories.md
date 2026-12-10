---
title: "git deliver-pr works across repositories, Schedules and workflows"
status: approved
created: 2026-12-09
updated: 2026-12-09
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/679
repository: NobleFactor/noblefactor-engprod
documents:
  - kind: Guide
    path: docs/guides/pr-script-template.md
    text: "PR delivery with git deliver-pr"
  - kind: Feature
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/519
    text: "Continuous compliance and exact-snapshot commit gate (NobleFactor/noblefactor-engprod#519)"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/642
    text: "Schedule: workstation control-plane architecture (NobleFactor/noblefactor-engprod#642)"
---

# git deliver-pr works across repositories, Schedules and workflows

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Claude Code is the Planner and implementer. The Reviewer and the Standards Auditor review the change before the Owner merges it. No observers.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

`git deliver-pr` delivers a pull request whose issues live in other repositories and on other Schedules, and certifies every workflow whose checks the target branch requires. devlore-cli can then adopt it: its develop branch requires 19 checks from two workflows, and its first delivery, the plans for NobleFactor/devlore-cli#1246 and #1247, advances NobleFactor/noblefactor-engprod#645, an issue in another repository on another Schedule.

## Issue 679

[Task #679](https://github.com/NobleFactor/noblefactor-engprod/issues/679) · [Schedule: workstation control-plane architecture, Step 3](https://github.com/NobleFactor/noblefactor-engprod/issues/642) · [Feature noblefactor-engprod#519](https://github.com/NobleFactor/noblefactor-engprod/issues/519).

<a id="current-state"></a>

## 3. Current state

The manifest's issues are numbers in the pull request's repository. `finish` comments, closes and records rows only there, and only on the policy's one Schedule project. It writes the `## Time` comment before it has found every row, so a missing row stops it part-way. The policy names one workflow, and `publish` certifies only that workflow's run, so a repository whose rules require checks from a second workflow could be reported Ready while those checks run or fail.

<a id="design-impact"></a>

## 4. Design impact

The change is to the tool and its guide, [PR delivery with git deliver-pr](../../guides/pr-script-template.md), which this plan updates in the same commit. No architecture document describes the tool's internals.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

The nine rules of Item 1 of the proposal the Owner accepted on 2026-12-08, `workstation-control-plane-option-b-proposal-r2-2026-12-08.md`:

1. The manifest's `issue`, `issues_advanced` and `issues_closed` accept `owner/name#N` as well as `N`.
2. `finish` comments on each issue and closes it in that issue's own repository. When the issue is in another repository, the merge comment names the pull request as `owner/name#N`.
3. The pull request body carries `Closes owner/name#N.` for a closed issue in another repository, and the closing checks accept such a reference when the manifest declares it.
4. A row is found on the policy's `schedule_project` first. Failing that, `finish` uses the issue's one row on a project titled `Schedule: …`. The row carries the project it was found on, and the write and the readback both use that project.
5. `finish` finds and checks every row before its first write. It stops if a row is missing, if there is more than one, or on `StepMoved`.
6. A policy can name several workflows, each with its own required checks; the `workflow` and `required_checks` pair still works. `publish` certifies a run of every named workflow before Ready, and the receipt records each run. `publish` refuses a policy that lacks a check the target branch's rules require.
7. Existing receipts still load, with their integer issues and their one run.
8. Every rule has a unit test.
9. `make build PLATFORM=all` rebuilds the five binaries, committed with the source.

This plan covers Item 2 too, as the proposal says, because Item 1 defines the policy's form. Item 2 is a Task in devlore-cli, filed after this one as Step 4. One pull request adds devlore-cli's `.github/delivery-policy.json`, naming `ci.yaml` with its 11 required checks and `installers.yaml` with its 8, and commits the plans for NobleFactor/devlore-cli#1246 and #1247. Its manifest closes Item 2 and advances NobleFactor/noblefactor-engprod#645. Its issue links this plan.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Issues in other repositories are kept in fields of their own in the parsed manifest and in the receipt, so that existing manifests, receipts and the code that reads them do not change. A single list of fully qualified issues would have changed every receipt's form.

The branch-rules check reads rulesets, the only source of required checks on both repositories' develop branches; classic branch protection there requires none.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Issues in another repository | `finish` comments, closes and records rows in the issue's own repository and Schedule | `TestDeliver_IssuesInAnotherRepositoryAreRecordedOnTheirOwnSchedule` | `go test ./cmd/git-deliver-pr/...` |
| Rows before writes | A missing or ambiguous row stops `finish` with zero writes | `TestFinish_RefusesBeforeAnyWriteWhenARowIsMissingOrAmbiguous` | `go test` |
| Every workflow | Ready only after every policy workflow passes; a stale policy is refused | `TestPublish_ReadyOnlyAfterEveryPolicyWorkflowPasses`, `TestPublish_RefusesAPolicyBehindTheBranchRules` | `go test` |
| Existing receipts | `pr-656.json`, `pr-677.json` and `pr-678.json` load and cover the policy | A read-only load of the Owner's three receipts with the new code | Owner's state directory |
| Binaries | Five platforms build | `make build PLATFORM=all` | Worktree |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | This commit | Done |
| Merge | Yes | Owner-merged pull request on develop | Pending |
| Deployment | Yes | The layer clone's develop reaches the merge, so `/Users/david-noble/.local/bin/git-deliver-pr` runs the new build | Pending |
| Verification | Yes | §7 and CI on the pull request | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

1. [x] Cross-repository issues in the manifest, the pull request body, the closing checks and the receipt.
2. [x] Schedule rows found on the policy's project or one `Schedule: …` project, all checked before the first write; comments, closes and rows in each issue's own repository.
3. [x] Several workflows per policy, each certified before Ready and recorded in the receipt; the branch-rules check.
4. [x] Unit and end-to-end tests; the guide updated; the binaries rebuilt.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

`cmd/git-deliver-pr/deliver/`: `ci.go`, `deliver.go`, `git.go`, `github.go`, `manifest.go`, `policy.go`, `state.go`, their tests and the new `across_repositories_test.go`. `docs/guides/pr-script-template.md`. `Home/common.<OS>.<arch>/.local/bin/git-deliver-pr` for the five platforms.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

It blocks Item 2, and through it the completion of NobleFactor/noblefactor-engprod#645. The blocked-by links the proposal gives, Item 2 by this Task and #645 by both, are set when Item 2 is filed. Pull request #678 is in flight at the same time, on the Owner's order of 2026-12-08; the two change no file in common.
