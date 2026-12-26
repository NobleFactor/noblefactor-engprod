---
title: "Model command delivery references"
type: Reference
status: Draft
updated: 2026-12-25
---

<a id="6-the-asset-and-its-sync--status"></a>

# Model command delivery references

[Architecture](6-the-asset-and-its-sync.md) · [Decision companion](6-the-asset-and-its-sync.decisions.md)

## 1. Preserved delivery evidence

The [original status record](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-6-the-asset-and-its-sync.status.md.txt) retains its dates, completed marks, pending items and earlier observations unchanged. The [original chapter](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-6-the-asset-and-its-sync.md.txt) retains the original requirements, examples and migration history.

[Model reads and backups](../../plans/feature/426-model-pull-to-dot-github.md) and [Model reconciliation](../../plans/feature/437-model-diff-apply-restore.md) own implementation history. [Issue-model migration](../../plans/chore/303-issue-data-model.md) owns the transition. Recorded outcomes establish only their stated revisions and environments.

<a id="publication-gaps"></a>

## 2. Publication implementation gaps

`star github model backup`, `apply` and `restore` merge the pull requests they open in every account, and backup's status is then `merged`. In Noble Factor's accounts they have to stop at the open pull request instead, as [section 6.1](6-the-asset-and-its-sync.md#61-merging) and [decision 79](../../engineering/review/decisions.md#decision-79) have it. Until they do, nobody runs one of them on NobleFactor or David-Noble-at-work.

Two points about this difference wait for the Owner:

1. No approved issue covers the change to the commands. [#614](https://github.com/NobleFactor/noblefactor-engprod/issues/614) leaves it out, and the proposal to put it there needs the Owner's approval.
2. It's an open question who or what does the work that follows the Owner's merge, and leaves the [delivery evidence](6-the-asset-and-its-sync.md#62-delivery-evidence).

Three more differences remain in the shared helper, [pull.star](../../../Home/common/.local/share/devlore/star/extensions/com.noblefactor.ops.GitHub/commands/pull.star), and #614 covers them:

- It ends each description with `Assisted-by: Claude Code`, whoever runs the command. The [disclosure requirements](../../engineering/procedures/pull-request.md#review-boundary) ask for the actual host and model.
- It takes a 403 on the rules of any private repository to mean that no check is required. GitHub's free plan gives that answer, but so could a sign-in that may not read the rules.
- It merges the pull request's current head, without checking that this is still the commit whose checks it read.

<a id="reference-files"></a>

## 3. Setting up another account

Noble Factor built the commands for its own accounts. [Setting up an account](11-setting-up-an-account.md) asks more of them, and [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748) tracks these differences:

- `model apply` with a reference copies the files of the account that the reference's `files_from` names, NobleFactor or David-Noble-at-work, and sets the squash-merge setting. The design has the extension carry the files, and leaves that setting alone.
- `model diff` compares only the repositories that already take part, and `model apply` compares again before it writes, instead of making what a preview showed.
- `model apply` shares an organization's secrets with all its repositories. It publishes from fixed branches that it moves by force, and takes over whatever pull request is open from one.
- A run that stops after making a project, and before marking it as a template, makes another on the next run.
- `token make` needs `--vault`.
- The commands refuse an account with more repositories or projects than GitHub gives in one answer.
- `issue open`, `schedule open` and `scenario open` read the forms from the account's `.github` repository. The design keeps the forms where the issues open.
- `triage sweep` takes in every repository that a team maintains, or in a user account every one with the topic, archived ones among them, and every open issue there. In every account that isn't Noble Factor's own, the design goes by one record of the repositories, and passes over the issues up to each one's number. A comment of the sweep's names projects, a schedule or a waiting issue, and a Triage run's log names a scenario's project. The design names none of them.

<a id="completion"></a>

## 4. Review and follow-up

The [rewrite review](../../engineering/review/rewrite-review.md) tracks M01/M02 and the check-configuration finding, source hashes and proposed corrections. The [active plan](../../plans/doc/581-schedule-command-consumers.md) records the approval and documentation work. Runtime changes and their tests need their own approved scope.

[Model prompts (#470)](https://github.com/NobleFactor/noblefactor-engprod/issues/470), [Trailer delivery (#536)](https://github.com/NobleFactor/noblefactor-engprod/issues/536) and [Private rules (#538)](https://github.com/NobleFactor/noblefactor-engprod/issues/538) are supporting source references, not proof that this revision meets the new boundary.

The source's pending hierarchy-derivation work and Windows/prompt limitations remain in the preserved record. A rewrite of their reference is not completion of those obligations.
