---
title: "Issue tracking in lock-step"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/746
status: active
created: 2026-12-23
updated: 2026-12-24
documents:
  - kind: Design
    path: docs/architecture/issue-data-model/index.md
  - kind: Standard
    path: docs/issue-standards.md
  - kind: Related work
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/745
    text: "Rows 1, 2, 3 and 5 (#745)"
---

# Issue tracking in lock-step

## 1. Promised result

The design, documents, issues, schedules, plans and code of issue tracking agree. A dated certificate on [#746](https://github.com/NobleFactor/noblefactor-engprod/issues/746) names the commit of the comparison, what the comparison covers, and what it leaves out.

On 2026-12-23 the Owner asked for a certificate that the design, the issues, the schedules, the plans and the implementation agree everywhere, with no gap, ambiguity or inconsistency.

The certificate says that the comparison covers every rule and finds no disagreement. It can't say that prose has no ambiguity, which nobody can prove. It doesn't cover `writ` or the rest of devlore-cli, the handbook's other designs, or anything on Windows.

## Issue 746

An audit on 2026-12-23 found 73 places where the parts of issue tracking disagree, at `f7731ba`. [#745](https://github.com/NobleFactor/noblefactor-engprod/issues/745) settles rows 1, 2, 3 and 5, and the Owner granted an exception for row 4. This plan settles rows 6 to 73, and rows 74 to 83, which came up on the way.

## 2. How the work goes

1. **Rows 6 to 20:** the Owner rules on one row at a time, and each change follows its ruling at once. One pull request delivers them.
2. **Rows 21 to 45:** the design is right, and the code changes, with a test for each. The pull requests group rows that change the same command.
3. **Rows 46 to 60:** the code is right, and the documents and forms change. The forms need a pull request in each `.github` repository.
4. **Rows 61 to 73:** the plans change in a pull request, and the issues and schedules on GitHub.
5. **A second audit** compares everything again, at a named commit, and the certificate goes on #746.

Paths in the evidence: `M/` is `docs/architecture/issue-data-model/`, `X/` is `Home/common/.local/share/devlore/star/extensions/com.noblefactor.ops.GitHub/`, `C/` is its `commands/`, and `STD` is `docs/issue-standards.md`. Line numbers are those of `f7731ba`. A finding marked † comes from one reader of the audit. Each of the others has had two checks.

## 3. Rows that needed a ruling

<a id="row-6"></a>

### Row 6

- **What disagrees:** Three decisions on account tokens shipped in November and are still marked "proposed": where a token's value may come from, the model's record of it, and `token make`.
- **What it causes:** Nothing shows that the Owner approved what's in use.
- **Recommended:** Approve them, and I'll mark them accepted.
- **Evidence:** `M/6-the-asset-and-its-sync.decisions.md`, MODEL-007 to 009: `proposed`, `approved_by: null`. Plan `feature/451-credentials.md:377` says that it authorizes no implementation. Shipped in PR #620.
- **Ruling:** The Owner approved all three on 2026-12-23.
- **Done:** MODEL-007 to MODEL-009 are `accepted`, with this approval as their evidence. The plan that proposed them no longer says that it authorizes nothing.

<a id="row-7"></a>

### Row 7

- **What disagrees:** All ten design pages have the status `draft`, though the system is in use.
- **What it causes:** On paper, there is no approved design to certify against.
- **Recommended:** Mark them approved as the last act on this list.
- **Evidence:** Frontmatter of `M/index.md` and `M/1` to `M/10`.
- **Ruling:** The Owner ruled on 2026-12-23 that marking them approved is the last step, after row 20. On 2026-12-24 the Owner also approved their nine decision pages, and the setup design in section 11 with its decisions and its roadmap.
- **Done:** The index, pages 1 to 4 and 6 to 11, their ten decision pages and the [setup roadmap](../../roadmaps/issue-tracking-setup.md) have the status `approved`. Page 5 is long superseded. That roadmap names the schedule that opened from it.
- **The last open decision:** [HIERARCHY-005](../../architecture/issue-data-model/1-hierarchy.decisions.md#hierarchy-005) was still proposed, and the Owner accepted it on 2026-12-24. When an issue has more than one home, the sweep names them on the issue, and triage decides which one it keeps. Sections 1, 2 and 10 follow it.
- **Left:** [row 83](#4-the-design-is-right-the-code-changes), so that `issue move` can keep an issue on its schedule alone.

<a id="row-8"></a>

### Row 8

- **What disagrees:** Two pages have live checks run in two sandbox accounts. A third says those accounts are no longer used.
- **What it causes:** Nobody can tell where to prove a change. Four open issues ask for proof in accounts that hold no credentials.
- **Recommended:** Design: live checks run in the real accounts, and the two accounts stay for the one proof that takes an empty account.
- **Evidence:** `M/6-the-asset-and-its-sync.md:234` and `M/index.md:84`, against `M/4-storage-and-reach.md:112`. The ruling of 2026-11-21 is in `docs/plans/feature/613-token-alerts.md`, § 12. The issues are #603, #614, devlore-cli#1238 and devlore-cli#1239.
- **Ruling:** The Owner ruled on 2026-12-23 that the setup gets its test with them present, on the two GitHub test accounts that already exist. It followed the Owner's question whether the tests show that anybody could set the system up on any account. They don't, since they run against a stand-in for GitHub.
- **Done:** MODEL-010 replaces MODEL-006, and section 6 § 9, the index, section 4's inventory and the credentials guide agree with it. #603, devlore-cli#1238 and devlore-cli#1239 ask for proof in the real accounts. #614 covers only the three differences that HANDBOOK-071 leaves. The setup itself is Feature [#748](https://github.com/NobleFactor/noblefactor-engprod/issues/748), outside this plan.

<a id="row-9"></a>

### Row 9

- **What disagrees:** The handbook calls the Owner's approval of a pull request the record of it. None of the 35 merged from 1 to 24 December has one, because an agent opens them with the Owner's account, and GitHub doesn't let an account approve its own pull request.
- **What it causes:** Nothing on GitHub matches what the handbook calls the record.
- **Recommended:** Handbook: the Owner's merge is the approval.
- **Evidence:** `docs/engineering/process.md:60`, `docs/engineering/work-assets.md:96`. GitHub: 35 merged, 0 approving reviews.
- **Ruling:** The Owner ruled on 2026-12-24 that the rule stands. The Owner approves every pull request, and that approval is the record. The handbook is ahead of how people use the agent hosts here. Once agents have credentials of their own, the Owner approves each pull request on GitHub.
- **Done:** No page changes. [WCP-006](../../architecture/workstation/1-control-plane.decisions.md#wcp-006) already has agents use GitHub as the `noblefactor-agents` app, and [#670](https://github.com/NobleFactor/noblefactor-engprod/issues/670) builds the part that publishes their branches. Until then no approval can be on GitHub, and the certificate says so.

<a id="row-10"></a>

### Row 10

- **What disagrees:** The Owner grants exceptions to the plan and schedule rules, but no page says that the Owner can.
- **What it causes:** A later reader finds a broken rule.
- **Recommended:** Handbook: the Owner can, and the issue records the exception.
- **Evidence:** `docs/engineering/agents/commandments.md:19` and `process.md:56` state the rule with no exception. #712 and #716 each record one in the Plan row of their documents table.
- **Ruling:** The Owner ruled on 2026-12-24 that the handbook says so in one sentence, and that the Owner must grant an exception before the action it covers.
- **Done:** One sentence in `docs/engineering/process.md`, under Prepare and review, and HANDBOOK-073. #712, #718, #741 and #742 record the exception of row 4, which the Owner granted on 2026-12-23, after their work.

<a id="row-11"></a>

### Row 11

- **What disagrees:** No page says whether a schedule needs a plan of its own. The issue-tracking schedule has closed 24 steps without one.
- **What it causes:** Nobody can say whether that's a fault.
- **Recommended:** No: each step's issue has its plan. Drop the row from the schedule template.
- **Evidence:** `docs/templates/schedule.md:80,84`; #588's documents table.
- **Ruling:** The Owner ruled on 2026-12-24 that a schedule needs a roadmap, deliverables, and exit criteria. A plan is for one or more pull requests that close one or more of a schedule's issues. All of these change while the schedule is under way, and agree when it ends.
- **Done:** `docs/engineering/work-organization.md` § 2 has the rule. The work assets page, the issue standard, the schedule template and the skill that opens schedules follow it, and HANDBOOK-074 records it. Schedule #761 follows it.
- **The form:** in both `.github` repositories, the Schedule form starts its documents with a roadmap's row, and its exit criteria with the agreement (NobleFactor/.github#34 and David-Noble-at-work/.github#29). `schedule open` keeps that criterion.
- **Left:** The nine open schedules without a roadmap get one with [row 20](#row-20). Design schedule #756 isn't one of them, because it writes its own.

<a id="row-12"></a>

### Row 12

- **What disagrees:** No page says whether the boxes under "Evidence of completion" get ticked. Of 31 closed issues with boxes, 23 have none ticked.
- **What it causes:** An empty box means nothing.
- **Recommended:** Tick them when posting the evidence, from now on.
- **Evidence:** `STD:213`; children of #332.
- **Ruling:** The Owner ruled on 2026-12-24 that every box gets ticked. That takes care: a tick means that the work delivered what it promised, and that somebody verified the result.
- **Done:** `docs/issue-standards.md` § 6 has the rule. The closure procedure and the `confirm-issue-closure` skill follow it, and HANDBOOK-075 records it. #738, #741, #745, #754 and #759 have every box ticked.
- **Left:** [row 74](#4-the-design-is-right-the-code-changes), so that the commands check it, and [row 75](#6-corrections-to-the-records), the older issue-tracking issues.

<a id="row-13"></a>

### Row 13

- **What disagrees:** One page says that triage sets a Priority, and another says an issue has at most one. Of 155 scheduled tasks and bugs, 89 have none.
- **What it causes:** Nobody can say whether a missing Priority is a fault.
- **Recommended:** Required on the Backlog, which sorts by it. Not on a schedule, where the step order decides.
- **Evidence:** `STD:163`, against `M/2-attributes.md:22`. † for the counts.
- **Ruling:** The Owner ruled on 2026-12-24 that the Backlog requires a Priority and a schedule doesn't. [Row 19](#row-19) later narrowed that to tasks and bugs.
- **Done:** ATTRIBUTE-006, and sections 1 and 2 of the design and `docs/issue-standards.md` follow it. The four issues on a Backlog without a Priority have Medium, the default for a new issue: devlore-cli#798, #333, #526 and an epic in David-Noble-at-work.
- **Left:** [row 76](#4-the-design-is-right-the-code-changes), so that the commands check it.

<a id="row-14"></a>

### Row 14

- **What disagrees:** The standard says that a Scenario's Area is always Engineering. The form and the command offer Product too.
- **What it causes:** A Product scenario would show up in release notes.
- **Recommended:** Code and form: always Engineering.
- **Evidence:** `STD:86`, against `.github/ISSUE_TEMPLATE/scenario.yml` and `scenario open --area`. devlore-cli#1239 is Product.
- **Ruling:** The Owner ruled on 2026-12-24 that the form and the command stop asking and always set Engineering. A scenario is engineering work by definition, because somebody steps through it to confirm that the product under test supports it.
- **Done:** `scenario open` and `create` have no `--area`, with a check for it in `tests/Test-StarGitHub-4`. Section 9, its decisions and `docs/issue-standards.md` say so. devlore-cli#1239 is Engineering.
- **The form:** in both `.github` repositories, the Scenario form shows the Area with its one value filled in, because each repository's Triage workflow reads it there (NobleFactor/.github#34 and David-Noble-at-work/.github#29).

<a id="row-15"></a>

### Row 15

- **What disagrees:** `issue move` demands a reason, but a move between Triage and the Backlog records it nowhere.
- **What it causes:** Somebody writes a reason, and the command throws it away.
- **Recommended:** Code: put it in a comment on the issue.
- **Evidence:** `M/10-the-issue-commands.md:92`, against `C/github-issue-move.star:845-862`.
- **Ruling:** The Owner ruled on 2026-12-24 that these moves work the way all the others do.
- **Done:** a comment on the issue says where from, where to, when, who and why, before any row changes. A schedule and a scenario hold that on their own issue, and Triage and the Backlog have none. ISSUE-015 records it, and `tests/Test-StarGitHub-4` checks it.

<a id="row-16"></a>

### Row 16

- **What disagrees:** The design doesn't say what happens when a feature or epic closes with open children. The command closes it without a word.
- **What it causes:** Work can lose its parent unnoticed.
- **Recommended:** Code: refuse, and name the open children.
- **Evidence:** `M/10-the-issue-commands.decisions.md:135`; `C/github-issue-close.star:230-262`.
- **Ruling:** The Owner ruled on 2026-12-24 that the command refuses while any issue under the feature or epic is open.
- **Done:** `issue close` refuses and names each one, unless the same run closes them first. ISSUE-016 records it, and `tests/Test-StarGitHub-4` checks it.
- **Left:** [row 74](#4-the-design-is-right-the-code-changes) covers a feature that a merge closes.

<a id="row-17"></a>

### Row 17

- **What disagrees:** The Owner's saved filter on `Schedule: engprod` breaks the rule that projects of one kind share their configuration, and `model apply` would clear it.
- **What it causes:** `model diff` always reports a difference, and applying a model removes the Owner's filter.
- **Recommended:** Design and code: a saved filter belongs to its project, and `diff` and `apply` leave it alone.
- **Evidence:** `STD:149`; `model diff` on 2026-12-23, and again that day against the model that NobleFactor/.github#32 saved: the filter, `schedule:"engineering handbook"`, is the one difference.
- **Ruling:** The Owner ruled on 2026-12-24 that the filter goes. A link to a schedule opens its filtered view, and nothing needs saving for that.
- **Done:** The view has no filter, and `model diff` finds no difference from the saved model. The rule, the design and the code don't change.
- **Then:** A session asked for its schedule's link still answered with the issue's. The Owner directed on 2026-12-24 that this branch fix it, as an exception that #746 records. `get-schedule-assignment` retired. A rule in the common commandments took its place, and `star github schedule get` and `list` give the link ([HANDBOOK-077](../../engineering/review/decisions.md#handbook-077)). [#434](https://github.com/NobleFactor/noblefactor-engprod/issues/434) asked the same of Start-Claude. The Owner declined it, because Start-Claude retires ([row 79](#6-corrections-to-the-records)).

<a id="row-18"></a>

### Row 18

- **What disagrees:** Nothing takes an issue off Triage when it closes or somebody fixes its fault. The design leaves that to people.
- **What it causes:** `Triage: engprod` still holds 94 closed issues, so nobody can see what waits for a decision.
- **Recommended:** Both: the daily sweep removes those rows.
- **Evidence:** `STD:147,244`; `C/github-triage-sweep.star:266-270`; live count.
- **Ruling:** The Owner ruled on 2026-12-24 that the daily sweep takes closed issues off Triage. An open issue stays there until somebody moves it, even after somebody fixes its fault.
- **Done:** `triage sweep` takes each closed issue off its Triage project and reports it, and the daily workflow shows how many. The standard and the design say so ([ATTRIBUTE-007](../../architecture/issue-data-model/2-attributes.decisions.md#attribute-007)). This settles row 42 too.
- **Left:** The first daily sweep after the merge clears the closed issues that are there. On 2026-12-24 there were 97 in `Triage: engprod` and 5 in `Triage: devlore`.

<a id="row-19"></a>

### Row 19

- **What disagrees:** Classified epics and features belong on the Backlog. Of NobleFactor's 198 open ones, 192 are only in Triage, and #591 says to take them off every project.
- **What it causes:** The Backlog doesn't show what the team plans, and following #591 would bring the same rows back a day later.
- **Recommended:** Records: move the 46 that have nothing left to fix to the Backlog, the others as triage classifies them, and correct #591.
- **Evidence:** `STD:145,163`; `C/github-triage-sweep.star:81-82`; live count. † for the 46.
- **Ruling:** The Owner ruled on 2026-12-24 that a Priority and an Evidence of completion section are optional on epics and features, and that each goes to the Backlog. Of the 192 in NobleFactor, 186 had no Priority and 139 had no such section.
- **Done:** The sweep no longer asks an epic or a feature for the section, and the standard and the design say so ([ATTRIBUTE-008](../../architecture/issue-data-model/2-attributes.decisions.md#attribute-008)). The four blank Areas and eleven blank Severities have values. The 55 with a section are on their Backlogs, two of them in David-Noble-at-work's account. [#591](https://github.com/NobleFactor/noblefactor-engprod/issues/591) says what the design says.
- **Left:** The other 143 move after the merge, because until then the daily sweep runs the old rule and would send each back. Then the Triage rows of seven Schedule issues go, which completes #591. The Epic and Feature forms still require the section (row 80).

<a id="row-20"></a>

### Row 20

- **What disagrees:** The issue-tracking schedule, #588, isn't worked in step order. Of its 52 steps, 25 have finished, and each of the 27 open ones comes before a finished one. Three bugs that it promises to fix are only in Triage, #603, #611 and #722, and so is this work, #746.
- **What it causes:** The steps don't show what's next, and the schedule could close with its promise unmet.
- **Recommended:** Records: put the finished steps first, then #746, which is under way, then the three bugs, then the other open steps in their present order. Close #171 as overtaken instead of giving it a roadmap, because its four items are epics and features, which a schedule can't hold, and `star` can't read it. Check whether devlore-cli#887 and David-Noble-at-work's schedule can close, because neither has an open step.
- **Evidence:** `docs/engineering/work-organization.md:36`, `STD:201`; #588's rows and deliverable. On 2026-12-24, seven of the 16 open schedules had open steps ahead of finished ones. The other six belong to other sessions, and by the ruling on [row 11](#row-11) a schedule's parts agree when it ends.
- **From row 11:** nine open schedules have no roadmap: #171, #232 and #588 here, devlore-cli#887, devlore-cli#894, devlore-cli#916, devlore-cli#949 and devlore-cli#1127, and David-Noble-at-work's issue tracking schedule. The Owner ruled on 2026-12-24 that each gets one with this row. Each is short, and reconstructed from what the schedule has done. A deeper look can come later.
- **Ruling:** The Owner ruled on 2026-12-24 that #588 gets the new order, that the ten issues #171 left in Triage go to `Backlog: devlore`, and that #171 then closes. The Owner also ruled that the four below close.
- **Done:** #588 has its 25 finished steps first, then #746, the three bugs and the other open steps in the order they had. [Its roadmap](../../roadmaps/issue-tracking-iteration-2.md) and [#232's](../../roadmaps/engineering-tooling.md) are in this branch. The five for devlore-cli merged with [its pull request](https://github.com/NobleFactor/devlore-cli/pull/1278), and each Schedule issue there links its own. The one for David-Noble-at-work's schedule merged in that account's own repository, and its Schedule issue links it. #171 has closed, with a comment that says where each lane went. Six of its ten issues are on `Backlog: devlore`, each checked against that day's code: devlore-cli#335, devlore-cli#336, devlore-cli#385, devlore-cli#673, devlore-cli#854 and devlore-cli#873.
- **Closed instead:** Four of the ten weren't open work any more. devlore-cli#746 got its fix in September, and closed with that evidence. devlore-cli#763 repeats devlore-cli#927. devlore-cli#765 is half fixed, and its other half is devlore-cli#926. Both closed as Duplicate. Since a ruling of 2026-09-02, the design says the opposite of devlore-cli#337, which closed as Declined.
- **Not closed:** The Owner approved closing devlore-cli#887 on 2026-12-24, and the last check before that found promises that nobody has kept. Its 19 steps have closed. It also promised to settle [the list of an audit](https://github.com/NobleFactor/devlore-cli/issues/740#issuecomment-5630028207), and at least rows 2, 4, 6, 30, 37, 38, 40, 41 and 42 of that list still hold. No test runs `writ`, `lore` and `star` to check their exit codes (devlore-cli#884), and the test for direct writes to stdout doesn't cover `OutOrStdout` (devlore-cli#794). On 2026-12-24 the Owner approved settling them in [one pull request](https://github.com/NobleFactor/devlore-cli/pull/1281), and closing the schedule once that merges.
- **Left:** The links on #588 and #232 once this branch merges, what devlore-cli#887 still owes, and whether David-Noble-at-work's schedule can close.

<a id="row-77"></a>

### Row 77

- **What disagrees:** Decision records use five forms of ID. Three pages use the same one, so `D-004` means three different decisions.
- **What it causes:** A reader can't tell which decision a number means.
- **Recommended:** Give the three pages words of their own: SCHEDULE, SCENARIO and ISSUE.
- **Evidence:** the footers of the 19 decision pages: 100 records in the form `WORD-NNN`, 3 with two words before the number, 23 as a letter and a number, 28 as `D-NNN`, and 75 as a bare number.
- **Ruling:** The Owner ruled on 2026-12-24 that all decisions use one numbering scheme, and that IDs change as that needs. The Owner granted an exception to the rule that an ID never changes, recorded on [#746](https://github.com/NobleFactor/noblefactor-engprod/issues/746) before the change.
- **Done:** `docs/standards/documentation.md` § 4.1 has the form, and HANDBOOK-076 records it. 129 records have new IDs, all 229 have an anchor, and the maintained pages, the code and the tests cite the new ones. Old plans and review evidence keep the old ones.
- **Left:** [row 78](#4-the-design-is-right-the-code-changes), so that a check holds every record to the form.

<a id="the-technical-review"></a>

### The technical review

On 2026-12-24 the Technical Reviewer held [the pull request](https://github.com/NobleFactor/noblefactor-engprod/pull/771) at `24454f2`, with eight findings. The branch fixes each one. Each change to the code has a test that fails without it.

| # | What was wrong | What changed |
| --- | --- | --- |
| 1 | A step that moved to another team's schedule stayed on its own when the two schedules had the same name. | `issue move` compares the project too. |
| 2 | An issue in Triage that got a second home had no comment that named both. | The sweep names them there, once for the same homes. |
| 3 | When `scenario open` finished an earlier run, the issue kept whatever Area it had. | It gets Engineering. A schedule gets the Area of the run that finishes it. |
| 4 | Each link opened a view by a fixed number. | The commands find the view by its name, and say so when there's none. |
| 5 | The skill that opens schedules left the form's own words in the row for the roadmap. | The skill fills in that table and reads it back. |
| 6 | Headings changed with the decision IDs, which took away 30 older anchors. | Each old anchor is back, before its heading. |
| 7 | The guide promised a comment on the issue for every move that leaves no schedule or scenario. | It says that only moves into Triage or the Backlog leave one. |
| 8 | Three decision IDs had two words before their number. | They start with LAUNCHER. |

## 4. The design is right: the code changes

| # | What disagrees | What it causes | Evidence |
| --- | --- | --- | --- |
| 21 | Pruning a model doesn't say how many issues or rows lose a value when it deletes a field, an option or a view. | Somebody can erase values on every issue without knowing it. | `M/6-the-asset-and-its-sync.md:119`, against `C/apply.star:183,212,359,405,439`, which record `touches: None`. |
| 22 | Applying or restoring a model with an unknown format version isn't refused. | The command would apply a backup in a later format as if it were today's. | `M/6-the-asset-and-its-sync.md:32,163`, against `C/reconcile.star:90-98` and `C/github-model-restore.star:36-38`. |
| 23 | A team that loses its access to one of its projects never gets it back, and nothing shows it. | The team can't move its own rows. | `M/6-the-asset-and-its-sync.md:115`, against `C/apply.star:536-558`, which grants it only to a project it has just made. |
| 24 | A user account's type label whose description loses its prefix drops out of the model, where the design has the read stop. | A backup can lose a type without a word. | `M/6-the-asset-and-its-sync.md:45`, against `C/model.star:505-510`. |
| 25 | `model apply` and `model diff` pass over the daily credentials check, which every repository must carry. | A new repository gets Triage without token alerts, and nothing says so. | `M/4-storage-and-reach.decisions.md:153`; `C/participation.star` handles only the Triage workflow. |
| 26 | `model diff` doesn't mark every change it can't make as work by hand. | The reader expects `apply` to make a change that it can't. | `M/6-the-asset-and-its-sync.md:94`, against `C/reconcile.star:57,326`. |
| 27 | `token make` accepts an app's key from the vault without trying it. | A revoked key passes for a working one. | `M/6-the-asset-and-its-sync.md:214`, against `C/github-token-make.star:210-219`. |
| 28 | A job that fails on its sign-in doesn't report a wrong client ID. | The Owner hears of it a day later, from the daily check. | `M/4-storage-and-reach.decisions.md:172`, against `workflow-templates/credentials-check.app-failure-steps.yml:22-33`. |
| 29 | `--token` names only the first source it can't read, where the design names every one. | Whoever runs it fixes them one run at a time. | `M/6-the-asset-and-its-sync.md:100`, against `C/tokens.star:168-173`. |
| 30 | When a step leaves a schedule for another schedule or a scenario, the command writes the amendment last. The design puts it first. | A run that stops partway loses the record of the move. | `M/8-the-schedule-commands.md:73`, against `C/github-issue-move.star:359-389`. |
| 31 | Not every command finishes a run that stopped partway. Reopening a schedule or scenario says "unchanged" on a half-done one, a second run can post a schedule's evidence again, and nobody can close a closed collection again. | Work stays half done, or has two records. | `M/10-the-issue-commands.decisions.md:417`, against `M/8-the-schedule-commands.md:93,103`, `M/9-the-scenario-commands.md:82` and `C/steps.star:156`. |
| 32 | Repeating a finished move onto a schedule fails, where the design says it changes nothing. | A safe retry looks like an error. | `M/10-the-issue-commands.md:95`, against `C/github-issue-move.star:236,458`. |
| 33 | `issue move` doesn't read back blocked-by links, the assignee, removed rows, or the new step numbers of the schedule an issue left. | A write that GitHub drops goes unnoticed. | `M/8-the-schedule-commands.md:30`, against `C/github-issue-move.star:121-136,508-520`. |
| 34 | An issue with no Area, Severity or parent can go on a schedule. | Unclassified work gets scheduled, and a missing parent is never reported. | `M/1-hierarchy.md:92`, against `C/github-issue-move.star:223-246`. |
| 35 | A schedule row with no step, or a scenario row with no option, stays when its issue moves to Triage or the Backlog. | The issue has two homes. | `M/3-collections.md:97`, against `C/github-issue-move.star:765-767`. No NobleFactor issue is in that state today †. |
| 36 | A finding that comes in through the issue form gets no Status on its scenario. | Someone has to set it by hand. | `M/9-the-scenario-commands.md:62`, against `.github/workflows/triage.yml:66-88`. |
| 37 | An issue can join another team's scenario with nobody there answering for it. | A team gets findings that nobody owns. | `M/1-hierarchy.md:84`, against `C/github-issue-move.star:562-572`. |
| 38 | Closing with evidence an issue that already closed as Declined posts nothing, and says `unchanged`. | It looks as if the evidence is on the issue, and it isn't. | `M/10-the-issue-commands.md:120`, against `C/github-issue-close.star:88-98`. |
| 39 | The sweep skips two rules on its own list: a parent one level up, and links that stay in their account. | Seven links cross accounts, and nothing reports them †. | `STD:229-230`, against `C/github-triage-sweep.star:68-135`. |
| 40 | Nothing stops product work under an engineering parent. | Three open issues are like that: devlore-cli#674 and #1225, and devlore-registry#93. | `STD:84`; live Areas. |
| 41 | The sweep says that an untyped issue should have Severity N/A, before anyone knows its type. | Triage gives a bug the wrong Severity. | `STD:113`, against `C/github-triage-sweep.star:99-104`. |
| 42 | **Settled by [row 18](#row-18).** The sweep adds its own failure alert to Triage, then closes the alert and leaves the row. | Every recovery leaves a closed issue in Triage. | `.github/workflows/triage-sweep.yml:96-100`: the alert has no type, Area or evidence. |
| 43 | A schedule's amendment leaves out a new step's dependencies. | The record doesn't show why a step waits. | `M/3-collections.md:116`, against `X/templates/amendment.md.template`. |
| 44 | Every project should open on a view named Default. The Triage and Backlog projects open on others. | People miss the rows those views hide. | `M/10-the-issue-commands.decisions.md:388`; live views of the templates and all six team projects. |
| 45 | `blocked_by` means the open blockers in `schedule get`, and all of them in `schedule report`. | A finished dependency looks as if it still blocks. | `M/8-the-schedule-commands.md:38`; `C/steps.star:293-297`, against `C/records.star:243`. |
| 74 | Nothing checks that every box of an issue has its tick when it closes, or that a feature which a merge closes has no open issue under it. `issue close` closes it anyway, and `git deliver-pr finish` says nothing of an issue that a merge closed with an empty one. | A promise that nobody checked looks kept. | `STD` § 6, against `C/github-issue-close.star` and `cmd/git-deliver-pr`. `schedule close` refuses already. |
| 76 | Nothing checks that a task or a bug on a Backlog has a Priority. `issue move --backlog` takes one without it, and the daily sweep doesn't report it. | The Backlog holds work that nobody has put in order. | `M/2-attributes.md` § 1.2, against `C/github-issue-move.star` and `C/github-triage-sweep.star`. |
| 78 | Nothing checks a decision record's ID: its form, whether another record has it, its anchor, or its line in the index. | The next page can bring a scheme of its own. | `docs/standards/documentation.md` § 4.1, against `.github/scripts/Test-Frontmatter.sh`. |
| 82 | `issue move --after` asks for an assignee again when another team's step only changes place on its schedule. It then assigns that person every issue in the run. | Re-ordering a schedule assigns issues to somebody by accident, or takes one run for each team. | `C/github-issue-move.star`, `_refusals`, found while re-ordering #588 on 2026-12-24. |
| 83 | A move onto the schedule that an issue is already on leaves its rows elsewhere: on the Backlog, on a Scenario and in Triage. | When triage keeps a step on its schedule, no command takes it off the rest, and somebody deletes those rows by hand. | `M/10-the-issue-commands.md` § 4 and `STD` § 3, against `C/github-issue-move.star`, `_onto_schedule`, found while settling HIERARCHY-005 on 2026-12-24. |

## 5. The code is right: the documents and forms change

| # | What disagrees | What it causes | Evidence |
| --- | --- | --- | --- |
| 46 | The model commands need the app's client ID, and no design page mentions it. | `restore`, typed as the design shows it, fails. | No match for "client ID" in `M/`; `C/client_id.star`; `extension.yaml:476,489,511`. |
| 47 | One sentence still says that `apply` reports a missing secret as manual work. The code refuses. | A reader expects `apply` to go on. | `M/6-the-asset-and-its-sync.md:133`, against its line 100. |
| 48 | The list of credentials has old dates, and leaves out the daily sweep and the daily check. | Nobody can plan a renewal from it. | `M/4-storage-and-reach.md:112-121` †. |
| 49 | The design says that no saved file stands in for live state. The mark for unplanned work, and a user account's type names, come from files. | Renaming Bug on GitHub drops its mark. | `M/6-the-asset-and-its-sync.md:21`, against `C/model.star:234-237,469-485`. Issue #476 would end it. |
| 50 | The design doesn't say which of two Maintain teams owns a repository, when a classic token needs `repo`, or every kind of change that `diff` reports. | Two careful readers would build different things. | `M/4-storage-and-reach.md:25,108`; `M/6-the-asset-and-its-sync.md:90` †. |
| 51 | Pages disagree on five smaller points: untyped findings on a scenario, flags for selecting, whether `issue open` checks placement, where a finding can go, and who owns the Triage workflow template. | A reader of one page skips a step that another page has. | `M/10-the-issue-commands.md:45` and `M/1-hierarchy.md:92`; `M/8-the-schedule-commands.decisions.md:36` and `.md:21-22`; `M/7-the-workflow-before-and-after.md:19` and `M/1-hierarchy.md:60`; `work-organization.md:22` and `STD:185`; `STD:155` and `M/4-storage-and-reach.md:79`. |
| 52 | **Settled with [row 7](#row-7):** ISSUE-009 stands for the order of the writes, and says which two of its parts ISSUE-013 superseded. A decision that a later one replaced was still marked accepted. | A reader follows the old rule. | `M/10-the-issue-commands.decisions.md:295`: ISSUE-009, against ISSUE-013. |
| 53 | `plan link` reports a refused issue and exits 0, unlike every other command, and the design doesn't say so. | A script that checks the exit code misses a refusal. | `M/8-the-schedule-commands.md:127`; `C/github-plan-link.star:29-30`. |
| 54 | The design says nothing about the right behavior in four open bugs. | Each fix would have to invent it. | #594, #603, #611, #722 †. |
| 55 | **Settled by [#572](https://github.com/NobleFactor/noblefactor-engprod/issues/572)** ([COLLECTION-006](../../architecture/issue-data-model/3-collections.decisions.md#collection-006)). The standard said that a schedule's exit criteria are its evidence. The form and the sweep want both. | A schedule written to the standard fails the sweep. | `STD:213`, against `.github/ISSUE_TEMPLATE/schedule.yml:20-35`. |
| 56 | **Settled by [#572](https://github.com/NobleFactor/noblefactor-engprod/issues/572).** The standard's documents table has the columns Kind and Document. Every issue form had Document and Link. | New issues start out of standard. | `docs/engineering/work-assets.md:106`; the six forms in each `.github` repository. |
| 57 | The pull request template and the contributing guide ask for a tool's name. The rule asks for the host and the model, below a horizontal rule. | A contributor who follows the template breaks the rule. | `docs/engineering/procedures/pull-request.md:30`, against `.github/pull_request_template.md` and `CONTRIBUTING.md:29` in NobleFactor/.github. |
| 58 | Both `.github` READMEs name a command that doesn't exist, `model pull`, and say that `star` reads the saved model. | Someone edits the file and expects something to change. | `README.md:9` in NobleFactor/.github, and line 13 in David-Noble-at-work's. |
| 59 | Old names remain: an error message says `schedule new`, and comments, a skill, the extension's description and the models that new accounts start from have others. | You look for a command that isn't there. | `C/making.star:90`; `X/extension.yaml:5`; `X/reference/organization.yaml:111-112,241-243`; `X/reference/user.yaml:64-67,86-90`. |
| 60 | The standard says that the sweep's dry run reads nothing. The command refuses one. | The reader tries a preview that doesn't exist. | `STD:244`; `C/github-triage-sweep.star:284`; devlore-cli#1170. |
| 80 | The Epic and Feature forms require an Evidence of completion section, which is optional on both. | Someone who files one must write a section that the standard doesn't ask for. | `epic.yml` and `feature.yml` in each `.github` repository, against ATTRIBUTE-008. |

## 6. Corrections to the records

| # | What disagrees | What it causes | Evidence |
| --- | --- | --- | --- |
| 61 | 34 plans don't match their closed issues: 29 aren't marked complete, and five are complete with steps left open. The Owner's ruling on row 5 covers them. | Finished work looks unfinished. | Not complete: #133, #135, #183, #193, #218, #228, #237, #241, #247, #253, #257, #260, #268, #294, #323, #326, #376, #379, #384, #411, #451, #478, #480, #651, #679, #681, #687, #698 and #718, which the pull request for #745 completes. Open steps: #148, #195, #204, #452 and #589. |
| 62 | One of them, for #681, describes a feature that the team removed instead of building it. | A reader expects `git deliver-pr` to publish links. | `docs/plans/fix/681-deliver-pr-links.md:37,121`; there is no `links_test.go`; #684 removed `publish`. |
| 63 | Issue #725 has closed, and its schedule row says Open. | Finished work shows as next. | `Schedule: engprod`, schedule `lint tooling`. |
| 64 | **Settled by [row 20](#row-20).** The open schedule issue #171 has a row in Triage and none on its own schedule. | `schedule get` would refuse it. | Live rows of #171. |
| 65 | The rows and amendments of two other schedules, #642 and #551, disagree. | The amendments don't explain the order. | #682 is step 4 in #642's amendments, and step 5 of #652 †. devlore-cli#1250 is out of place on #551 †. |
| 66 | Issue #598, the first open step of the issue-tracking schedule, looks finished. | The schedule's next step is work that has finished. | Its test is that eight pages hold none of the words `Ruled`, `Revised` and `Superseded`. None does. |
| 67 | The evidence that #613 waited for has arrived, and isn't recorded. | It looks less complete than its evidence shows. | The daily check passed on December 21, 22 and 23 in every repository that the audit read. |
| 68 | Five issues closed without evidence. | Nothing on them shows that anybody checked the work. | #376, #377, #378, #395 and #716. |
| 69 | Six closed issues say `Not yet opened` for their plan, though it exists. | A reader can't find the plan. | #484, #485, #531, #606, #607 and #608. |
| 70 | Four open issues describe commands whose names have changed, or that exist by now. #332, the parent of all this work, is one. | Nobody can judge them against their own text. | #332, #140, #145 and #409. |
| 71 | A closed issue should link its plan at the merge commit. Of the 23 closed since 1 December, 21 link the branch, and eight other issues have dead links. | A later edit changes what they cite. | `docs/engineering/work-assets.md:108` †. |
| 72 | Eight open findings lack the line that says which walk found them, and five have no beat. | They have no place in the walk. | devlore-cli#468, #469, #471, #473, #758, #802, #844 and #1033. † for the beats. |
| 73 | David-Noble-at-work's saved model dates from November 19, and a restore would refuse it. | That account has no backup to restore from. | Its `model.yaml` has no token record. [NobleFactor's backup pull request](https://github.com/NobleFactor/.github/pull/32) fixed its own. |
| 75 | Thirteen closed issue-tracking issues have empty boxes. | Nobody can tell whether anybody checked what they promise. | #338, #360, #361, #362, #376, #377, #378, #379, #408, #425, #427, #436 and #441: verify each criterion and tick it, or reopen the issue. |
| 79 | The Owner is retiring Start-Claude, and no issue removes it. | Its programs, their tests and its design outlive the decision. | The Owner's decision of 2026-12-24. The programs for macOS and Linux and for Windows, with their manual page, completions, helpers and tests; parts of `docs/architecture/agent-schedule/`; and `M/8-the-schedule-commands.md` § 7. |
| 81 | Two schedules skip step numbers. | Their steps don't run from 1 to the last, as the standard says. | `STD:201`. devlore-cli#949 has 50 steps, numbered up to 60, and #642 has five, numbered up to 6. |
