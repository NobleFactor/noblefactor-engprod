---
title: "Each issue form asks for what its own type delivers"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/572
status: active
created: 2026-11-15
updated: 2026-12-23
documents:
  - kind: "Design: issue standards"
    path: "docs/issue-standards.md"
  - kind: "Design: the issue commands"
    path: "docs/architecture/issue-data-model/10-the-issue-commands.md"
    text: "section 10, § 3, open an issue"
  - kind: "Design: the schedule commands"
    path: "docs/architecture/issue-data-model/8-the-schedule-commands.md"
    text: "section 8, § 3, open a Schedule"
  - kind: "Design: where the forms live"
    path: "docs/architecture/issue-data-model/4-storage-and-reach.md"
    text: "section 4, storage and access"
---

# Each issue form asks for what its own type delivers

Five of the six issue forms change, the same way in both accounts: Task, Bug, Feature, Epic and Schedule. A Task or a Bug asks for its problem, a Feature for what it delivers, and an Epic for what it owns. Three pull requests deliver this: one in each account's `.github` repository, then one here, which closes #572. No program, workflow or design changes.

## Issue 572

[#572](https://github.com/NobleFactor/noblefactor-engprod/issues/572) says that the forms don't ask what each type delivers. The Owner ruled on 2026-11-06 that features deliver features, and that tasks and bugs don't. Yet the Task form asks for `The work, and the feature it delivers.` The Owner also ruled that a Task or a Bug requires three sections: Problem, Evidence of completion, and Plan and design documents. #572 records both rulings.

The Owner is David Noble. The Developer is Claude Code (claude-opus-5-6), on [Schedule: engineering handbook (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551). That schedule's Technical Reviewer and Standards Auditor check the three pull requests together. This work meets the schedule's exit criterion for the issue forms: both accounts' forms with their required and optional fields, the handbook template and the filing tool's expectations reconciled with them, and a recorded readback of the live forms.

## 1. What each form asks

This table gives every section of the five forms after the Area. Each prompt is the text that the form shows.

| Form | Section | Required | Prompt |
| --- | --- | --- | --- |
| Task | Problem | Yes | `What is wrong or missing, said plainly.` |
| Bug | Problem | Yes | `What goes wrong, how to make it happen, and what should happen instead.` |
| Task, Bug | Solution, if known | No | `A summary. Say where it is unproven.` |
| Task, Bug | Outstanding questions | No | `What still has to be answered.` |
| Task, Bug | Evidence of completion | Yes | `What will be true when this is done, shown in a comment before it closes. For work that changes code, name the run that will show it working and the test that will fail if it breaks again.` |
| Feature | What it delivers | Yes | `The capability, and the epic it belongs to.` |
| Feature | Evidence of completion | Yes | `What a comment on this issue will show before it closes.` |
| Epic | What it owns | Yes | `The body of work, who owns it, and the features it breaks into.` |
| Epic | Evidence of completion | Yes | `An epic closes when its features do. Say what will show that they are done.` |
| Schedule | Deliverable | Yes | `What the schedule delivers. Say what the Owner has today, and what they will have when the last step closes.` |
| Schedule | Exit criteria | Yes | `How we'll know it's finished. Give each criterion a checkbox, since the schedule closes only when every box is ticked.` |
| Schedule | Evidence of completion | Yes | `What a comment on this issue will show before it closes, as proof that each criterion is met.` |
| Task, Bug, Feature, Epic, Schedule | Plan and design documents | Yes | `The plan, if one is opened, and the design documents this bears on.` |

Four things complete the picture:

- **The Area.** Each form still starts with the required Area dropdown, Product or Engineering.
- **The documents table.** In these five forms it starts `| Kind | Document |`, as [work assets](../../engineering/work-assets.md#document-formats-and-links) asks. It started `| Document | Link |`.
- **The two accounts.** Their forms differ only in how they set the type: `type:` in NobleFactor, and `labels:` in David-Noble-at-work.
- **The Scenario form.** It doesn't change.

## 2. Requirements and their tests

Each requirement has a test. Tests A to E ran on 2026-12-23 on the Owner's workstation, against the exact files that the first script commits. Tests F to H run in the second script, once both forms pull requests merge. The programs are in `~/Workspace/NobleFactor/scratch/2026-12-23-572-forms` on that workstation, and `checks/results.txt` there keeps what they printed.

| Number | Requirement | Test | Result |
| --- | --- | --- | --- |
| 1 | Each form has the sections and prompts of section 1, and both accounts ask the same | A: a program compares the table in section 1 with the ten files | Passes |
| 2 | GitHub accepts each form | B: a program applies GitHub's [written rules](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/common-validation-errors-when-creating-issue-forms), and PowerShell's `Test-Json` applies the [public schema](https://www.schemastore.org/github-issue-forms.json) | Passes, and the schema refuses a form with a stray key |
| 3 | `star github issue open` opens an issue from each form's body, with the optional sections filled, empty or left out | C: 24 cases of star's own commands, against its tests' stand-in for GitHub holding these forms | Passes |
| 4 | star refuses a body that lacks a required section, names the section, and writes nothing | D: 28 cases in the same run, 4 of them bodies written to the old forms | Passes |
| 5 | `star github schedule open` and `star github scenario open` still file their issues from the forms | E: 6 cases in the same run | Passes |
| 6 | GitHub serves the reviewed forms on `main`, and both Scenario forms are as they were | F: the second script compares all twelve files with the reviewed ones | Waits for the merges |
| 7 | GitHub's own page finds nothing wrong with a live form | G: the second script reads that page for each form | Waits for the merges |
| 8 | #572 shows each form's fields before it closes | H: the second script posts them, as GitHub reads them | Waits for the merges |
| 9 | The [issue guide](../../templates/issue.md) describes what the forms and star do | C and D show the behavior that it describes. This repository's frontmatter and spelling checks, Vale and markdownlint check the file | C, D, Vale and markdownlint pass. The other two run on its commit |

Two limits:

- **Test G allows one message.** For any form that sets an issue type, another organization's included, GitHub's page says `type is not a permitted key`. GitHub's [documentation](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms#top-level-syntax) permits the key.
- **No permanent test covers an optional section.** The stand-in forms in `tests/lib/StarGitHub.bash` require every section, so only tests C and D cover the optional ones.

## 3. What star refuses after the merges

`star github issue open` reads the form from the account's `.github` repository each time it runs. So the change takes effect in an account when that account's pull request merges, with nothing to deploy. From then on, star refuses a body that lacks one of these sections, or that leaves one without text, and files nothing. It finds a section by its heading, at level 2 or 3.

| Type | Sections the body must have |
| --- | --- |
| Task or Bug | Problem; Evidence of completion; Plan and design documents, with its table |
| Feature | What it delivers; Evidence of completion; Plan and design documents, with its table |
| Epic | What it owns; Evidence of completion; Plan and design documents, with its table |

For a Task written to the old form, with `### What`, star answers `the body lacks its section Problem, which the Task form asks for`. The same goes for a Bug with `### What happens`. A body can leave out Solution, if known, and Outstanding questions.

star refuses nothing else that it accepts today. `star github schedule open` takes the same flags, and `star github scenario open` reads a form that doesn't change. The commands that move, close and reopen issues read no form, so an issue that's already open keeps its body. `star github model apply` copies an account's forms when it sets up a new account, so a new account gets these.

This affects one piece of planned work. [NobleFactor/devlore-cli#1212](https://github.com/NobleFactor/devlore-cli/issues/1212) plans to file the monthly update tasks from templates, and those templates need the Task form's required sections.

## 4. Choices and their reasons

The Owner's rulings settle the Task and Bug sections. The Owner hasn't ruled on the other wording, so this plan proposes it, and merging the forms approves it.

1. **The forms alone list each type's sections.** The standards and the issue guide link to them. A second list, which the 2026-11-15 draft proposed for the issue standards, could fall out of step.
2. **Every label and ID that a program looks for by name stays.** The Triage workflow looks for Area, the daily sweep for Evidence of completion, `schedule close` for Exit criteria, and `plan link` for Plan and design documents. `schedule open` fills the Schedule form's `what`, `exit` and `evidence`.
3. **The Area stays a dropdown.** GitHub's forms have no key that sets an issue field, and Triage copies the Area from the body to the field or the label.
4. **A Feature's evidence prompt doesn't change.** It fits both a capability and an [enabler Feature](../../issue-standards.md#enabler-features).
5. **An Epic's evidence prompt says when an Epic closes,** as the [issue standards](../../issue-standards.md#what-an-empty-level-means) do.
6. **The Schedule form keeps three sections.** The draft merged Exit criteria with Evidence of completion. `schedule open` has a flag for each, and refuses a flag that fills no section. The prompt asks for checkboxes because `schedule close` checks nothing else.
7. **The Scenario form isn't touched.** The Owner ruled its shape on #453. Its documents table still starts `| Document | Link |`, and `star github plan link` replaces it with `| Kind | Document |` when a plan serves the issue.
8. **David-Noble-at-work gets no tracking issue.** Its pull request names #572, as its pull requests for #712 and #738 named those issues.

## 5. Files

The three pull requests change these 12 files and no other.

| Repository | File | Change |
| --- | --- | --- |
| NobleFactor/.github | `.github/ISSUE_TEMPLATE/task.yml` | Modify |
| NobleFactor/.github | `.github/ISSUE_TEMPLATE/bug.yml` | Modify |
| NobleFactor/.github | `.github/ISSUE_TEMPLATE/feature.yml` | Modify |
| NobleFactor/.github | `.github/ISSUE_TEMPLATE/epic.yml` | Modify |
| NobleFactor/.github | `.github/ISSUE_TEMPLATE/schedule.yml` | Modify |
| David-Noble-at-work/.github | `.github/ISSUE_TEMPLATE/task.yml` | Modify |
| David-Noble-at-work/.github | `.github/ISSUE_TEMPLATE/bug.yml` | Modify |
| David-Noble-at-work/.github | `.github/ISSUE_TEMPLATE/feature.yml` | Modify |
| David-Noble-at-work/.github | `.github/ISSUE_TEMPLATE/epic.yml` | Modify |
| David-Noble-at-work/.github | `.github/ISSUE_TEMPLATE/schedule.yml` | Modify |
| noblefactor-engprod | `docs/plans/feature/572-issue-forms.md` | Create |
| noblefactor-engprod | `docs/templates/issue.md` | Modify: section 1's last paragraph, which calls #572 pending |

**Design impact:** none. The [issue data model](../../architecture/issue-data-model/1-hierarchy.md) already says that each account's forms define the body for each type.

## 6. Phases

The worktree is `~/Workspace/NobleFactor/noblefactor-engprod.572-issue-forms`, and the script beside it, `noblefactor-engprod.572-issue-forms.bash`, runs twice, with different content each time. In all three repositories the branch is `feature/572-issue-forms`.

### 6.1. Phase 1: write and test the forms

- [x] Write the ten forms, and run tests A to E on them.

### 6.2. Phase 2: the first script

- [ ] Publish this plan on the branch, and write #572's documents table from it.
- [ ] Open NobleFactor/.github's pull request with its five forms. The Owner merges it after the review and the audit.
- [ ] Open David-Noble-at-work/.github's pull request with its five forms. The Owner merges it after the review and the audit.

### 6.3. Phase 3: the second script, after both merge

- [ ] Run tests F and G, and post each form's fields on #572, which is test H.
- [ ] Commit the issue guide's paragraph and this plan, completed. The pull request that follows closes #572 when it merges.

## 7. Order and recovery

- **Order.** The two forms pull requests are open at the same time and can merge in either order, since neither depends on the other. This repository's merges last, because #572 needs its comment before it closes.
- **A run that stops.** Each script skips what an earlier run finished, so running it again completes the rest.
- **Going back.** Reverting an account's pull request restores its old forms, and with them star's old checks, at once.
