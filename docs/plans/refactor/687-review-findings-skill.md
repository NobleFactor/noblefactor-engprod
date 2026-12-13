---
title: "Publish the shared skills catalog, rename the findings skill, add the Owner-script skill, and correct three engineering instructions"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/687
status: active
created: 2026-12-10
updated: 2026-12-13
documents:
  - kind: Handbook
    path: docs/engineering/work-assets.md
    text: "Work assets and workspace locations"
  - kind: Procedure
    path: docs/engineering/procedures/pull-request.md
    text: "Pull request procedure"
  - kind: Handbook
    path: docs/engineering/agents/coder.md
    text: "Coder"
  - kind: Handbook
    path: docs/engineering/agents/commandments.md
    text: "Common commandments"
  - kind: Catalog
    path: docs/engineering/agents/skills.md
    text: "Shared skills catalog"
  - kind: Skill
    path: Home/common/.config/agents/skills/show-review-findings/SKILL.md
    text: "show-review-findings skill"
  - kind: Skill
    path: Home/common/.config/agents/skills/submit-owner-script/SKILL.md
    text: "submit-owner-script skill"
  - kind: Guide
    path: docs/guides/pr-script-template.md
    text: "Pull request scripts and git deliver-pr"
  - kind: Standard
    path: docs/standards/coding/go.md
    text: "Go standards"
  - kind: Design
    path: docs/architecture/agentic-developer-workstation.md
    text: "Agentic developer workstation"
  - kind: Ruling
    url: https://github.com/NobleFactor/devlore-cli/issues/964
    text: "The test entry point exemption (NobleFactor/devlore-cli#964)"
  - kind: Ruling
    url: https://github.com/NobleFactor/devlore-cli/blob/develop/docs/plans/feature/944-one-selector-api-writ-and-lore.md
    text: "writ deploy names no implicit project (NobleFactor/devlore-cli#944, Q27)"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/551
    text: "Schedule: engineering handbook (NobleFactor/noblefactor-engprod#551)"
---

# Publish the shared skills catalog, rename the findings skill, add the Owner-script skill, and correct three engineering instructions

<a id="role-assignments"></a>

## 1. Role assignments

- Owner: David Noble.
- Participant: Claude Code, which renames the findings skill, writes the new skill, makes the three fixes and the two records, and writes this plan.
- Codex handles the review corrections and prepares the Owner’s update to PR #689.
- The Reviewer checks the result. The Standards Auditor audits when the Owner directs.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Two shared skills and three small fixes go out in one pull request, as the Owner directed on 2026-12-10. The skill that agents use to report findings is named `show-review-findings`, the word we use in chat, instead of `show-inspection-report`, and every live document that sends agents to it uses the new name. A new skill, `submit-owner-script`, puts the checks for a script or command the Owner runs in front of an agent when it writes one. `git-open-branch` stops linking each new worktree to git-crypt's key folder, the Go standard states the test entry point exemption, and four unticked plan boxes say `writ deploy` instead of the form writ refuses. Two records owed since pull request `#685` merged ride along: its audit's lessons, in agent rules, and the completion of its plan. On 2026-12-11 the Owner added the last item of step 5 (`#599`): a catalog of the shared skills, linked from the handbook, with the writing skill's entry, so this pull request also closes `#599`.

Out of scope:

- The old name in the plans for the sandbox roadmap (`docs/plans/doc/651-sandbox-roadmap.md`) and the documentation guidance (`docs/plans/doc/599-documentation-guidance.md`), which record what that work did.
- The skill standard and the reshaped schedule skills, which are `#560`'s work.
- The workflow deprecation warnings (`#688`) and the issues the Owner put at the end of the schedule on 2026-12-10: `#334`, `#337`, `#399` and `#434`.

## Issue 599

[Writing guidance and shared writing skill (#599)](https://github.com/NobleFactor/noblefactor-engprod/issues/599) needs a catalog entry reachable from the handbook that links the skill and its three Google sources. PR #685 delivered the skill and its document trial.

## Issue 687

[Rename the show-inspection-report skill to show-review-findings (`NobleFactor/noblefactor-engprod#687`)](https://github.com/NobleFactor/noblefactor-engprod/issues/687): the Owner and the agents speak of findings, never of inspection reports, so the skill's name does not match what anyone says.

## Issue 686

[Add a shared skill for preparing and handing over Owner-run scripts (`NobleFactor/noblefactor-engprod#686`)](https://github.com/NobleFactor/noblefactor-engprod/issues/686): the rules for a script the Owner runs exist, but nothing puts them in front of an agent when it writes one, and the same slips recur.

## Issue 248

[git-open-branch still links a new worktree to git-crypt's key directory; git-crypt is retired (`NobleFactor/noblefactor-engprod#248`)](https://github.com/NobleFactor/noblefactor-engprod/issues/248): the block is dead code, and its man page still sends readers to git-crypt.

## Issue 251

[The go style guide does not state the test-entry-point exemption, so the rule lives only in code (`NobleFactor/noblefactor-engprod#251`)](https://github.com/NobleFactor/noblefactor-engprod/issues/251): a reader of the Go standard writes `Parameters:` sections that `star lint go-style` does not want, and cannot tell that a test entry point still needs a doc comment.

## Issue 252

[Open plan boxes say writ deploy common, which writ now refuses; the README's interim sentence is false (`NobleFactor/noblefactor-engprod#252`)](https://github.com/NobleFactor/noblefactor-engprod/issues/252): four unticked plan boxes tell a reader to run a command that fails.

## Issue 691

[Organization workspace (#691)](https://github.com/NobleFactor/noblefactor-engprod/issues/691) adds the working directory shared across an organization’s engineering tasks to this PR. The handbook already places clones, worktrees and delivery scripts there. Agents also need to know where to put scratch work, finished reports for the Owner and formal review records.

## Issue 692

[Issue-closure skill (#692)](https://github.com/NobleFactor/noblefactor-engprod/issues/692) adds a shared Coder checklist for PR handoff and post-merge verification. Start from the issues promised by the schedule and agreed scope so that an issue omitted from the PR description is still checked.

<a id="current-state"></a>

## 3. Current state

Read at develop's `43a8b03`, the merge of `#685`:

- The findings skill is `Home/common/.config/agents/skills/show-inspection-report/SKILL.md`. Claude Code and Codex reach it through the links `Home/common/.claude/skills/show-inspection-report` and `Home/common/.codex/skills/show-inspection-report`, each pointing at `../../.config/agents/skills/show-inspection-report`. Antigravity and OpenCode read the whole shared skills folder.
- Seven documents send agents to it by name: `Home/common/.config/agents/AGENTS.md`, `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, `docs/engineering/agent-operation.md` (twice), `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, `docs/templates/review-comment.md`, and `docs/architecture/agentic-developer-workstation.md`. No other layer on the Owner's Mac names it, and neither does devlore-cli.
- The rules for a script the Owner runs are in the PR script template (`docs/guides/pr-script-template.md`), the pull request and worktree procedures, the Owner's instructions to each host, and the agents' own notes. No skill gathers them.
- Two audits found five slips in scripts and handovers. On 2026-12-07, the audit of the sandbox design's dispositions (`#650`) found a script handed over with a stale header. On 2026-12-10, the audit of `#685` found a script overwritten without being read first, a handover that left out an edit to a pull request's description, two runs that proceeded from a committed proposal directly to implementation before the Owner could review the committed proposal and direct work to start (`9e64f802` to `56941a6e`, then `78a6b8b6` to `6cf11c85`), and a command that would have moved the Owner's files to test a theory nobody had checked. The Owner accepted on 2026-12-10 that the lessons go into agent rules (`docs/guides/agent-rules.md`) once `#685` merged.
- After the merge, two more slips came in the first script for `#687`: it named a branch type that the branch rules refuse, and its header said `star github plan link` writes the issue's table, when it rewrites the whole section, which deleted the issue's design-impact statement.
- The workstation design lists the shared skills as `get-schedule-assignment`, `get-schedule-status`, and `show-inspection-report`. It leaves out `write-engineering-document`, which `#685` added.
- `Home/common/.local/bin/git-open-branch` links a new worktree to git-crypt's key folder at lines 277 to 291, and its man page, `Home/common/.local/share/man/man1/git-open-branch.1`, cites `git-crypt(1)` at line 205. No test mentions git-crypt.
- The Go standard, `docs/standards/coding/go.md`, which replaced the go style guide, says nothing of the test entry point exemption: section 4 asks for full doc comments with `Parameters:` and `Returns:` sections when applicable, and section 9 says nothing about a test's doc comment.
- Four unticked boxes still say `writ deploy common`: `docs/plans/chore/237-base-layer-ships-a-star-gh.md` line 121, `docs/plans/fix/241-blank-linktype-hides-dead-links.md` line 127, and `docs/plans/fix/247-open-branch-no-track.md` lines 114 and 126. The README sentence that `#252` names is already gone.
- The plan of `#685` reads active, with its merge, deployment and verification milestones pending and its delivery phase unticked.

<a id="design-impact"></a>

## 4. Design impact

The workstation design lists the renamed findings skill, the Owner-script skill and the writing skill. The review correction distinguishes the base-layer skill paths, Codex’s personal rules and the earlier deployment verified on the Owner’s Mac. The three engineering fixes follow existing decisions.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

- `#687`: move the skill's folder to `Home/common/.config/agents/skills/show-review-findings/`, and replace the Claude Code and Codex links with links of the new name. In its `SKILL.md`, set `name: show-review-findings`, and reword the description and heading to speak of findings; its rules for a report stay as they are. Each of the seven documents takes the new name and link, and a frontmatter `updated:` date, where there is one, becomes the commit's date. This plan's `documents:` entry for the skill moves to the new path in the same commit.
- `#686`: add `Home/common/.config/agents/skills/submit-owner-script/SKILL.md`, linked from the Claude Code and Codex folders as the other shared skills are. It holds the six checks listed on `#686`, and the check that names every GitHub write also says what each write replaces. It links the PR script template for the script's layout instead of restating it. The shared rules file gets one line that sends agents to it, as it does for the findings skill, the workstation design's list gains it, and this plan's `documents:` gains it in the same commit.
- Agent rules: one recorded incident for the five slips the two audits found and the two after the merge, in the form of the page's last two incidents, pointing at the new skill.
- `#248`: remove the git-crypt block from `git-open-branch`, and the man page's section on encrypted repositories, which cites `git-crypt(1)`.
- `#251`: sections 4 and 9 of the Go standard describe the parameter exemption for framework entry points and the required test-purpose comment. Section 4 gives the filename and prefix test the linter uses and identifies the prose requirements reviewers check.
- `#252`: the four boxes say `writ deploy`. The records `#252` lists as out of scope stay as written.
- The completion of `#685`'s plan: after the Owner's `writ deploy` and the comments on `#558`, `#599` and `#600`, the plan records its merge, deployment and verification, ticks its delivery phase, and reads complete.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- `show-findings`: the naming rule in the workstation design allows it, since a domain word is needed only when the name groups related skills. `show-review-findings` keeps the phrase the review comment template and the role pages use, and says whose findings they are.
- A link under the old name for a while: nothing outside this repository names the skill, and each host lists the skills it finds in its folder, so an old link would only show agents a second, retired name.
- `submit-owner-script`: Submit is the PowerShell verb for handing work over for approval, which is what an agent does with a script the Owner runs. The Owner's review of this plan settles the name.
- The checks in the PR script template alone: not taken. The template says what a script does; an agent needs the checks at the moment it writes one, and a skill is what each host loads then.
- The exemption in the go style guide, as `#251` asks: not taken. That guide is now a retained entry point, and the Go standard holds the rules.
- The two records in a pull request of their own: not taken. Only one pull request is in flight at a time, and both are short.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| The handbook publishes the writing-skill entry | The handbook index reaches the catalog. Its writing row links the skill, Google’s developer style guide, technical writing courses and documentation best practices | Follow the index, skill and three source links | Merged handbook and catalog |
| The findings skill has its new name | Its folder, its `name:`, and the Claude Code and Codex links are `show-review-findings`, and its description speaks of findings | Read the merged tree | develop at the merge commit |
| No live document sends agents to the old name | No file outside `docs/plans` names `show-inspection-report` | Search the repository | develop at the merge commit |
| The new skill is published | The skill holds the six checks on `#686`, and its two links and the line in the shared rules file are on develop | Read them against `#686` | develop at the merge commit |
| Both skill headers parse | Strict YAML parsing returns each header's fields | Ruby's YAML parser | The branch |
| git-crypt is gone from `git-open-branch` | Neither the script nor its man page names git-crypt, and the script's tests pass | Search the two files, and `tests/Test-GitOpenBranch` | The pull request's head |
| The Go standard states the exemption | Sections 4 and 9 say what `#251` asks, and name `star lint go-style` | Read them against `#251` | develop at the merge commit |
| The four deployment boxes use `writ deploy` and the README points to DevLore’s installation guidance | Inspect the one box each in the plans for #237 and #241 and both boxes in the plan for #247. Check the README’s deployment section for the retired command | Search current instructions and inspect all four boxes. A repository-wide search also matches this plan’s quotations, historical plans and preserved README and agent-rules snapshots | Merged documents |
| The Coder can detect a missed closure and ask the Owner for a decision | Pass the handoff trial only if the skill independently identifies the missing catalog entry, detects that the affected issue is absent from the closing list, and drafts a chat message asking the Owner how to handle the missed closure | Give the Coder only the steps from PR #685’s description (2, 5 and 6) and GitHub’s closing list (#558 and #600). After merge, check the merge SHA, issue state and schedule row for #558 or #600 | PR #685’s records at merge for the handoff trial and the completed issue’s records for the post-merge check |
| Every changed link resolves | The changed documents' links and anchors resolve | Local link check before the hand-over | The pull request's head |
| The checks pass | `make check` and CI's checks | The pull request's checks | The pull request |
| The organization workspace rule is reachable from Common commandments | A script places its fixture directory and a verification log another agent reads under the workspace’s `scratch/` folder. All scratch work belongs there and never in the system temporary folder. A finished Owner report goes under `reports/` and an audit verdict under `reviews/` | Follow the link and check all four examples and the existing worktree and Owner-script locations | PR #689 and the merged handbook |
| The plan of `#685` is complete | Its milestones are recorded, its delivery phase is ticked, and it reads complete | Read it | develop at the merge commit |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the skills, the fixes and the records are the work | The branch's commits | Phases 1–5 implemented. The Owner pushed the review corrections in `f427e0c`. The December 12 audit held that revision and the first real Owner-script handoff. Section 9.6 tracks the corrections and rechecks. |
| Merge | Yes: the hosts get the skills, and the Owner's Mac gets `git-open-branch`, from develop through writ | The pull request and its merge commit | Pending |
| Deployment | Yes | After merge, the Owner fast-forwards develop, runs `git deliver-pr finish --pr 689` in the main clone, then runs `writ deploy`. Record the merge and deployment revision and trace | Pending merge and deployment |
| Verification of the branch-opening fix (#248) | Yes | Record the first real worktree opened with the deployed command on the issue | Pending first use |

All six original issues close when the Owner merges PR #689. [Four-host verification (#690)](https://github.com/NobleFactor/noblefactor-engprod/issues/690) owns the installed-path checks, including dangling retired links, and the fresh-session results for Antigravity, Claude Code, Codex and OpenCode. Each host must list the renamed findings skill and demonstrate use of the Owner-script checklist on a harmless draft. The follow-up specifies how to verify a surviving link’s target, obtain authorization for its removal and recheck both names. Record any failed deployment or verification on the affected issue and reopen it.

The Owner’s script exited successfully on `0dc61ba1`, all four CI jobs passed and the independent Reviewer cleared all eleven original findings on that revision. Recheck the workspace rule (#691), the issue-closure skill (#692) and their effect on the complete PR on its new head. The Standards Auditor rechecks the audit findings, the Reviewer’s verdict on the same head and the real Owner-script handoff. Record the script, revision and separate handoff verdict on the Owner-script issue (#686).

<a id="implementation-phases"></a>

## 9. Implementation phases

<a id="phase-1-rename"></a>

### 9.1 Phase 1: Rename

- [x] Move the folder and the two links, reword the skill's header, and update the seven documents and this plan in one commit, with `make check` and a local link check passing.

<a id="phase-2-the-skill-for-owner-run-scripts"></a>

### 9.2 Phase 2: The skill for Owner-run scripts

- [x] The skill, its two links, the line in the shared rules file, the workstation design's list, the incident in agent rules, and this plan, in one commit, with `make check` and a local link check passing.

<a id="phase-3-three-small-fixes"></a>

### 9.3 Phase 3: Three small fixes

- [x] The git-crypt block and its man page section gone, the exemption in the Go standard, and the four boxes corrected, with this plan, in one commit, with `make check` and `tests/Test-GitOpenBranch` passing.

<a id="phase-4-the-completion-of-the-plan-of-pull-request-685"></a>

### 9.4 Phase 4: The completion of the plan of pull request 685

- [x] After `writ deploy` and the comments on `#558`, `#599` and `#600`, the plan of `#685` records its milestones and reads complete, in one commit with this plan.

<a id="phase-5-the-catalog-entry-that-completes-step-5"></a>

### 9.5 Phase 5: The catalog entry that completes step 5

- [x] The catalog of shared skills, its link from the handbook index, and both plans.

### 9.6 Review corrections

- [x] Correct the script checklist and its triggers, the host paths and deployment history, the Go linter description, and the verification criteria. Record the missed schedule notification, identify all six issues for the plan linker, and assign the post-deployment host checks to the four-host follow-up (#690).
- Local verification of the final two earlier commits (`456b4a44` and `d9f7bb6a`) did not finish. The [CI run at `d9f7bb6a`](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/48851230563) passed all four checks. The Owner’s PR update reports the result for the corrected worktree separately.
- [x] Move the chat-notification rule to [Schedule commitment](../../engineering/work-organization.md#schedule-commitment) and retain the missed step 5 notification in incident 23. Update the findings-skill issue (#687) to identify four-host verification (#690) as the owner of installed paths, retired-link cleanup and fresh-session listings. The issue readback matched the intended edit.
- [x] The independent Reviewer cleared all eleven findings on [`0dc61ba1c3e1e64a970c6e88787581dd48894b02`](https://github.com/NobleFactor/noblefactor-engprod/commit/0dc61ba1c3e1e64a970c6e88787581dd48894b02). All four CI jobs passed on that revision.
- The Reviewer cleared correction commit `1567657c` and held plan amendment `c8cfb643`. This correction revises the closure trial and its Owner-message requirement, identifies the head for the Auditor’s recheck, specifies workspace scratch for script-created directories and shared verification logs, and adds the three affected handbook pages to the document list. The Owner’s script aligns the two issues’ evidence items and corrects the review history and remaining work in the PR description.
- [ ] The Standards Auditor rechecks the head submitted for audit, including the Owner’s schedule and trailer decisions and the separate verdict on the real Owner-script handoff (#686). Record the exact SHA the Auditor clears before ticking this box.

### 9.7 Organization workspace

- [ ] Define the organization workspace in [Workspace locations](../../engineering/work-assets.md#workspace-locations) and link it from [Common commandments](../../engineering/agents/commandments.md). Show the NobleFactor root. Place all scratch work under its `scratch/` folder, including directories a script creates. Never use the system temporary folder for scratch work. Verify that a test fixture and a verification log another agent reads belong in `scratch/`, a finished Owner report in `reports/` and an audit verdict in `reviews/`. Check the link, the Markdown frontmatter and the repository checks. The workspace rule is delivered at the merge of PR #689.

### 9.8 Issue-closure skill

- [ ] Add the Coder’s closure check to [Closure and delivery records](../../engineering/procedures/pull-request.md#issue-closure). Link the rule and the new skill from [Coder handoff](../../engineering/agents/coder.md#2-output-and-handoff). Before handoff, compare each scheduled issue’s acceptance evidence with the proposed revision and GitHub’s closing list. Tell the Owner in chat when a promised closure will be missed and record the disposition. After merge, verify the issue and schedule state, correct discrepancies within the authority granted and read them back.
- [ ] Publish `confirm-issue-closure` in the shared skills folder. Add its Claude Code and Codex links, list it in the shared catalog and workstation design, and verify those links. Add the skill to this plan’s document list when the file exists.
- [ ] Run the handoff trial with only the steps PR #685’s own description promised (2, 5 and 6) and GitHub’s list of issues it closes (#558 and #600). Withhold the scoring criteria from the Coder and use records available at that merge. Pass only if the skill finds the missing catalog entry, identifies the affected issue’s absence from the closing list, and drafts the Owner a chat message naming the missed closure and asking for a decision. For the after-merge check, verify the merge SHA, issue state and schedule row for #558 or #600. Keep both checks read-only and run the repository checks.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Move: `Home/common/.config/agents/skills/show-inspection-report/` to `Home/common/.config/agents/skills/show-review-findings/`.
- Replace: the links `Home/common/.claude/skills/show-inspection-report` and `Home/common/.codex/skills/show-inspection-report` with `show-review-findings` links.
- Create: `Home/common/.config/agents/skills/submit-owner-script/SKILL.md`, and links to it in `Home/common/.claude/skills/` and `Home/common/.codex/skills/`.
- Modify, for the skills and the records: `Home/common/.config/agents/skills/show-review-findings/SKILL.md`, `Home/common/.config/agents/AGENTS.md`, `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, `docs/engineering/agent-operation.md`, `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, `docs/templates/review-comment.md`, `docs/architecture/agentic-developer-workstation.md`, `docs/guides/agent-rules.md`, and `docs/plans/doc/599-documentation-guidance.md`.
- Modify, for the fixes: `Home/common/.local/bin/git-open-branch`, `Home/common/.local/share/man/man1/git-open-branch.1`, `docs/standards/coding/go.md`, `docs/plans/chore/237-base-layer-ships-a-star-gh.md`, `docs/plans/fix/241-blank-linktype-hides-dead-links.md`, and `docs/plans/fix/247-open-branch-no-track.md`.
- Create, for `#599`: `docs/engineering/agents/skills.md`, linked from `docs/engineering/index.md`.
- Modify the [schedule commitment](../../engineering/work-organization.md#schedule-commitment) in `docs/engineering/work-organization.md` for audit Finding 2. Incident 23 in `docs/guides/agent-rules.md` links to that rule.
- Modify [Work assets](../../engineering/work-assets.md#workspace-locations) and [Common commandments](../../engineering/agents/commandments.md) for the organization workspace rule (#691).
- For the issue-closure skill (#692), add `Home/common/.config/agents/skills/confirm-issue-closure/SKILL.md` and the matching links in `Home/common/.claude/skills/` and `Home/common/.codex/skills/`. Update the PR procedure, Coder handoff, shared skills catalog and shared-assets section of the workstation design.
- Modify: this plan.
- Unchanged: `docs/plans/doc/651-sandbox-roadmap.md`.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

- The work starts from develop at `43a8b03`, the merge of `#685`.
- Phase 4 followed the Owner's `writ deploy` on 2026-12-11 and the comments on `#558`, `#599` and `#600`.
- Draft pull request `#616` changes agent pages too; whichever merges second merges develop first.
- The skill catalog that phase 5 adds lists both skills, and `#560` reshapes it.
