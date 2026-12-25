---
title: "Each issue form asks for what its own type delivers"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/572
status: complete
created: 2026-11-15
updated: 2026-12-24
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

All six issue forms change, the same way in both accounts. A Task or a Bug asks for its problem, a Feature for what it delivers, and an Epic for what it owns. The Schedule form's prompts say more, and every form's documents table starts with Kind and Document.

Three pull requests deliver this: one in each account's `.github` repository, then one here, which closes #572. The one here brings along what the new forms call for in this repository: star's help for opening a schedule, a sentence of the issue standards with its decision record, the issue guide, and a test of the optional sections. No command works differently, and no workflow changes.

## Issue 572

[#572](https://github.com/NobleFactor/noblefactor-engprod/issues/572) says that the forms don't ask what each type delivers. The Owner ruled on 2026-11-06 that features deliver features, and that tasks and bugs don't. Yet the Task form asked for `The work, and the feature it delivers.` The Owner also ruled that a Task or a Bug requires three sections: Problem, Evidence of completion, and Plan and design documents. #572 records both rulings.

The Owner is David Noble. The Developer is Claude Code (claude-opus-5-6), on [Schedule: engineering handbook (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551). That schedule's Technical Reviewer and Standards Auditor check the three pull requests together. This work meets the schedule's exit criterion for the issue forms: both accounts' forms with their required and optional fields, the handbook template and the filing tool's expectations reconciled with them, and a recorded readback of the live forms.

## 1. What each form asks

This table gives every section of the six forms after the Area. Each prompt is the text that the form shows.

| Form | Section | Required | Prompt |
| --- | --- | --- | --- |
| Task | Problem | Yes | `What is wrong or missing, said plainly.` |
| Bug | Problem | Yes | `What goes wrong, how to make it happen, and what should happen instead.` |
| Task, Bug | Solution, if known | No | `A summary. Say where it is unproven.` |
| Task, Bug | Outstanding questions | No | `What still has to be answered.` |
| Task, Bug | Evidence of completion | Yes | `What will be true when this is done, shown in a comment before it closes. For work that changes code, name the run that will show it working and the test that will fail if it breaks.` |
| Feature | What it delivers | Yes | `The capability, and the epic it belongs to.` |
| Feature | Evidence of completion | Yes | `What a comment on this issue will show before it closes.` |
| Epic | What it owns | Yes | `The body of work, who owns it, and the features it breaks into.` |
| Epic | Evidence of completion | Yes | `An epic closes when its features do. Say what will show that they are done.` |
| Schedule | Deliverable | Yes | `What the schedule delivers. Say what the Owner has today, and what they will have when the last step closes.` |
| Schedule | Exit criteria | Yes | `How we'll know it's finished. Give each criterion a checkbox, since the schedule closes only when every box is ticked.` |
| Schedule | Evidence of completion | Yes | `What a comment on this issue will show before it closes, as proof that each criterion is met.` |
| Scenario | What the person wants to do | Yes | `Say it the way they would.` |
| Scenario | How to walk through it | Yes | `The steps, and what you should see. Use it for a demo or a quick test.` |
| Scenario | The features it uses | Yes | `List each one by its issue.` |
| Task, Bug, Feature, Epic, Schedule, Scenario | Plan and design documents | Yes | `The plan, if one is opened, and the design documents this bears on.` |

Four things complete the picture:

- **The Area.** Each form still starts with the required Area dropdown, Product or Engineering.
- **The documents table.** In all six forms it starts `| Kind | Document |`, as [work assets](../../engineering/work-assets.md#document-formats-and-links) asks. It started `| Document | Link |`.
- **The two accounts.** Their forms differ only in how they set the type: `type:` in NobleFactor, and `labels:` in David-Noble-at-work.
- **The Scenario form.** Its sections and prompts stay as the Owner ruled them on #453. Only its documents table changes.

## 2. Requirements and their tests

Each requirement has a test. Tests A to E, J, K and L ran on the Owner's workstation before the last merge with `develop`. That merge changed two of the files again, and two sentences about the Owner's ruling changed with it. Test L's prose checks then ran again on both sentences. [CI's run](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/51684288737) on the last revision, `c5d707fd`, is the proof for the merged files: star's six test programs passed there on Linux and macOS. Tests F, G and H ran in the third script, after both forms pull requests merged and before it committed this plan. The programs are in `~/Workspace/NobleFactor/scratch/2026-12-23-572-forms` on that workstation, and `checks/` there keeps what they printed, with the dates.

| Number | Requirement | Test | Result |
| --- | --- | --- | --- |
| 1 | Each form has the sections and prompts of section 1, and both accounts ask the same | A: a program compares the table in section 1 with the twelve files | Passes |
| 2 | GitHub accepts each form | B: a program applies GitHub's [written rules](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/common-validation-errors-when-creating-issue-forms), and PowerShell's `Test-Json` applies the [public schema](https://www.schemastore.org/github-issue-forms.json) | Passes, and the schema refuses a form with a stray key |
| 3 | `star github issue open` opens an issue from each form's body, with the optional sections filled, empty or left out | C: 24 cases of star's own commands, against its tests' stand-in for GitHub holding these forms | Passes |
| 4 | star refuses a body that lacks a required section, names the section, and writes nothing | D: 28 cases in the same run, 4 of them bodies written to the old forms | Passes |
| 5 | `star github schedule open` and `star github scenario open` file their issues from the forms, with the new documents table | E: 8 cases in the same run | Passes |
| 6 | GitHub serves the reviewed forms on `main` | F: the third script compares all twelve files with the reviewed ones | Passes |
| 7 | GitHub's own page finds nothing wrong with a live form, apart from one message about the type key | G: the third script reads that page for each form, and stops on any other message | Passes |
| 8 | #572 shows each form's fields before it closes | H: the third script posts them, as GitHub reads them | Posted on #572 |
| 9 | star's own tests cover an optional section | J: case 290 of `tests/Test-StarGitHub-4` files a task with the optional sections answered, empty and absent. The suite's stand-in forms have the real forms' sections | The suite's six parts pass, in CI on the merged files too, and case 290 fails against a star that requires every section |
| 10 | star's help for `schedule open` and `schedule create` says what the Schedule form asks | K: read the help as star prints it | Reads as the form does |
| 11 | The [issue standards](../../issue-standards.md#evidence-of-completion) and the [issue guide](../../templates/issue.md) say what the forms and star do | L: C and D show the behavior that the guide describes. This repository's frontmatter and spelling checks read both files, and Vale and markdownlint their changed lines | Passes |

**Test G allows one message,** and only for a form that sets its type with the `type` key: `type is not a permitted key`. GitHub's [documentation](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms#top-level-syntax) permits the key. On 2026-12-23 the page said the same of [another organization's form](https://github.com/KittyCAD/modeling-app/blob/928b6af34cd81f57f195d0ac7518f77443d50144/.github/ISSUE_TEMPLATE/bug_report.yml), and of each of NobleFactor's six on the branch. It said nothing of David-Noble-at-work's six.

## 3. What star refuses after the merges

`star github issue open` reads the form from the account's `.github` repository each time it runs. So the change took effect in each account when that account's pull request merged, with nothing to deploy. Since then, star refuses a body that lacks one of these sections, or that leaves one without text, and files nothing. It finds a section by its heading, at level 2 or 3.

| Type | Sections the body must have |
| --- | --- |
| Task or Bug | Problem; Evidence of completion; Plan and design documents, with its table |
| Feature | What it delivers; Evidence of completion; Plan and design documents, with its table |
| Epic | What it owns; Evidence of completion; Plan and design documents, with its table |

For a Task written to the old form, with `### What`, star answers `the body lacks its section Problem, which the Task form asks for`. The same goes for a Bug with `### What happens`. A body can leave out Solution, if known, and Outstanding questions.

star refuses nothing else that it accepted before. `star github schedule open` takes the same flags, and `star github scenario open` reads a form whose sections didn't change. The commands that move, close and reopen issues read no form, so an issue that was already open keeps its body. `star github model apply` copies an account's forms when it sets up a new account, so a new account gets these.

This affects one piece of planned work. [NobleFactor/devlore-cli#1212](https://github.com/NobleFactor/devlore-cli/issues/1212) plans to file the monthly update tasks from templates, and those templates need the Task form's required sections.

## 4. Choices and their reasons

The Owner's rulings settle the Task and Bug sections, and what a Schedule's exit criteria and evidence each say (choice 7). This plan proposed the other wording, and the merged forms carry it.

1. **The forms alone list each type's sections.** The standards and the issue guide link to them. A second list, which the 2026-11-15 draft proposed for the issue standards, could fall out of step.
2. **Every label and ID that a program looks for by name stays.** The Triage workflow looks for Area, the daily sweep for Evidence of completion, `schedule close` for Exit criteria, and `plan link` for Plan and design documents. `schedule open` fills the Schedule form's `what`, `exit` and `evidence`.
3. **The Area stays a dropdown.** GitHub's forms have no key that sets an issue field, and Triage copies the Area from the body to the field or the label.
4. **A Feature's evidence prompt doesn't change.** It fits both a capability and an [enabler Feature](../../issue-standards.md#enabler-features).
5. **An Epic's evidence prompt says when an Epic closes,** as the [issue standards](../../issue-standards.md#what-an-empty-level-means) do.
6. **The Schedule form keeps three sections.** The draft merged Exit criteria with Evidence of completion. `schedule open` has a flag for each, and refuses a flag that fills no section. The prompt asks for checkboxes because `schedule close` checks nothing else. The help of those three flags carries the same prompts, because a schedule opened with the command never shows its form.
7. **The issue standards change with the Schedule form.** They said that a Schedule's exit criteria are its evidence, as ruled on 2026-11-02. The form and the [Schedule template](../../templates/schedule.md#exit-criteria) give each its own section. On 2026-12-24 the Owner ruled that a Schedule's criteria say when it's finished, and that its evidence shows that it meets each one. [COLLECTION-006](../../architecture/issue-data-model/3-collections.decisions.md#collection-006) records that ruling and its reasons.
8. **The Scenario form changes only its documents table.** The Owner ruled on #453 what the form asks for. That ruling doesn't mention the table, and work assets asks for Kind and Document in every issue.
9. **David-Noble-at-work gets no tracking issue.** Its pull request names #572, as its pull requests for #712 and #738 named those issues.

## 5. Files

The three pull requests change these 20 files and no other. `ISSUE_TEMPLATE` is `.github/ISSUE_TEMPLATE`, and `GitHub` is the extension's folder, `Home/common/.local/share/devlore/star/extensions/com.noblefactor.ops.GitHub`.

| Repository | File | Change |
| --- | --- | --- |
| NobleFactor/.github | `ISSUE_TEMPLATE/task.yml` | Modify |
| NobleFactor/.github | `ISSUE_TEMPLATE/bug.yml` | Modify |
| NobleFactor/.github | `ISSUE_TEMPLATE/feature.yml` | Modify |
| NobleFactor/.github | `ISSUE_TEMPLATE/epic.yml` | Modify |
| NobleFactor/.github | `ISSUE_TEMPLATE/schedule.yml` | Modify |
| NobleFactor/.github | `ISSUE_TEMPLATE/scenario.yml` | Modify: the documents table |
| David-Noble-at-work/.github | `ISSUE_TEMPLATE/task.yml` | Modify |
| David-Noble-at-work/.github | `ISSUE_TEMPLATE/bug.yml` | Modify |
| David-Noble-at-work/.github | `ISSUE_TEMPLATE/feature.yml` | Modify |
| David-Noble-at-work/.github | `ISSUE_TEMPLATE/epic.yml` | Modify |
| David-Noble-at-work/.github | `ISSUE_TEMPLATE/schedule.yml` | Modify |
| David-Noble-at-work/.github | `ISSUE_TEMPLATE/scenario.yml` | Modify: the documents table |
| noblefactor-engprod | `docs/plans/feature/572-issue-forms.md` | Create |
| noblefactor-engprod | `docs/templates/issue.md` | Modify: section 1's last paragraph, which called #572 pending |
| noblefactor-engprod | `docs/issue-standards.md` | Modify: the sentence in section 6 about a Schedule's exit criteria |
| noblefactor-engprod | `docs/architecture/issue-data-model/3-collections.decisions.md` | Modify: COLLECTION-006, the decision record of that sentence |
| noblefactor-engprod | `GitHub/extension.yaml` | Modify: the help of `--deliverable`, `--exit-criteria` and `--evidence`, in `schedule open` and `schedule create` |
| noblefactor-engprod | `GitHub/commands/ending.star` | Modify: a comment that gave the standard's old sentence as its reason |
| noblefactor-engprod | `tests/lib/StarGitHub.bash` | Modify: the stand-in forms |
| noblefactor-engprod | `tests/Test-StarGitHub-4` | Modify: case 290, and the bodies that fill the stand-in forms |

**Design impact:** one sentence of the issue standards, and its decision record. The [issue data model](../../architecture/issue-data-model/1-hierarchy.md) itself doesn't change: it already says that each account's forms define the body for each type.

## 6. Phases

The worktree is `~/Workspace/NobleFactor/noblefactor-engprod.572-issue-forms`, and the script beside it, `noblefactor-engprod.572-issue-forms.bash`, runs three times, with different content each time. In all three repositories the branch is `feature/572-issue-forms`.

### 6.1. Phase 1: write and test the forms

- [x] Write the forms, and run tests A to E on them.

### 6.2. Phase 2: the first script

- [x] Publish this plan on the branch, and write #572's documents table from it.
- [x] Open NobleFactor/.github#33 with the Task, Bug, Feature, Epic and Schedule forms.
- [x] Open David-Noble-at-work/.github#28 with the same five forms.

### 6.3. Phase 3: the second script, after the technical review

- [x] Add the Scenario form's documents table to both pull requests, and take the word `again` out of the Task and Bug evidence prompt.
- [x] Bring this plan into step.
- [x] The Owner merges both pull requests after the audit.

### 6.4. Phase 4: the third script, after both merge

- [x] Run tests F and G, and post each form's fields on #572, which is test H.
- [x] Commit this repository's other seven files and this plan.
- [x] Open this repository's pull request, #767, which closes #572 when it merges.

### 6.5. Phase 5: after this repository's pull request merges

After the last step here, the Developer ticks every box that's still open and sets this plan's status to `complete`, in a documentation-only pull request that records results. The [process](../../engineering/process.md#completion-and-progression) asks for that follow-up.

- [x] The Owner merges this repository's pull request. It's on `develop` as `3d56c43b`.
- [x] The Developer records the merge on #572 the same day.
- [x] `git deliver-pr finish` runs for each of the three pull requests. The Developer ran it on the Owner's word.
- [x] The Developer reads the new help of `star github schedule open` on the Owner's workstation, once the layer there has the merge, and records it on #572.

## 7. Order and recovery

- **Order.** The two forms pull requests were open at the same time, which the Owner allowed on 2026-12-24, as [#551](https://github.com/NobleFactor/noblefactor-engprod/issues/551) says. They could merge in either order, since neither depends on the other. This repository's merges last, because #572 needs its comment before it closes.
- **A run that stops.** Each script skips what an earlier run finished, so running it again completes the rest. If the third script stops before its commit, its next run saves what that one left as a dated patch in the handover folder, undoes it, and makes the change again from the handover files. So a corrected patch or plan needs a new pin in the script, and nothing done by hand in the worktree.
- **When develop moves.** The third script changes seven files by one patch, so it keeps whatever else develop changes in them. It makes that change in the worktree before it writes to GitHub, and stops there when develop has changed the same lines.
- **The comment before the commit.** The third script posts the evidence comment on #572 first, and commits this plan after it, because the plan says that the comment is there.
- **Going back.** Reverting an account's pull request restores its old forms, and with them star's old checks, at once.
