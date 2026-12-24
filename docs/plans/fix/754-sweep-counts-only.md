---
title: "The daily Triage sweep names no private issue in public"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/754
status: complete
created: 2026-12-24
updated: 2026-12-24
documents:
  - kind: "Design: where the sweep runs"
    path: docs/architecture/issue-data-model/4-storage-and-reach.md
  - kind: Related work
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/738
    text: "The daily sweep (#738)"
---

# The daily Triage sweep names no private issue in public

## 1. Promised result

Nobody learns about a private issue or repository from the daily Triage sweep's run. Its log and summary say how many issues it added. When it fails, the log and the alert say what to do about it, and name no issue, repository or project.

The comment that the sweep leaves on each issue stays as it is.

## Issue 754

The sweep's log and summary listed every issue it added, private ones included. When it failed, its log and its alert showed star's error, which can name a private repository. Both accounts run it in a public repository.

## 2. Changes

One pull request, with one commit.

### 2.1. The workflow and its test

In `.github/workflows/triage-sweep.yml`, which both accounts run from `develop`:

- **A step of its own checks the token's permissions,** with `star github access check --for sweep`. It names only the account, the app and its permissions, so the log and the alert show what it says.
- **The sweep's step prints one line,** `Added to Triage: <count>`, to the log and the summary. When the sweep stops on an error, it prints two fixed lines in place of the error: that it stopped, and the command that shows an owner why.
- **The alert's step** adds what the step that failed was allowed to show.

`tests/Test-TriageSweep` is new. It takes the three scripts from the workflow and runs them as GitHub does, the first two with star itself against the stand-in for GitHub. Two pieces it shares with other tests move to where both can use them: `step_script`, from `tests/Test-TriageTemplates` to `tests/lib/Workflow.bash`, and `run_program`, split from `run_star` in `tests/lib/StarGitHub.bash`.

### 2.2. The design

[Section 4](../../architecture/issue-data-model/4-storage-and-reach.md#what-github-does-not-enforce), § 7, says what the log, the summary and the alert may hold. ACCESS-012 records the decision and the alternatives.

## 3. Verification

| Criterion | How it's checked |
| --- | --- |
| The log and the summary say how many issues a sweep added, and nothing else | `tests/Test-TriageSweep`: the output is that one line, and the count is the number of issues star added |
| An error that names a repository isn't shown in the log or the alert | The same test: star's own error names the repository, and the step's output and the alert's text are the fixed lines alone |
| A missing permission is still named, with how to add it | The same test, with an app that lacks one |
| The test catches the old behavior | Run with the old list and the old error text put back, it fails on both |
| The daily sweep still passes, with the sign-ins it uses | A sweep from this branch in both accounts, before the merge |
