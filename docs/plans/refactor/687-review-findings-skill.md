---
title: "Rename the findings skill, add a skill for scripts the Owner runs, and three small fixes"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/687
status: active
created: 2026-12-10
updated: 2026-12-11
documents:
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

# Rename the findings skill, add a skill for scripts the Owner runs, and three small fixes

<a id="role-assignments"></a>

## 1. Role assignments

- Owner: David Noble.
- Participant: Claude Code, which renames the findings skill, writes the new skill, makes the three fixes and the two records, and writes this plan.
- Reviewer and Standards Auditor: as the Owner directs before the merge.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Two shared skills and three small fixes go out in one pull request, as the Owner directed on 2026-12-10. The skill that agents use to report findings is named `show-review-findings`, the word we use in chat, instead of `show-inspection-report`, and every live document that sends agents to it uses the new name. A new skill, `submit-owner-script`, puts the checks for a script or command the Owner runs in front of an agent when it writes one. `git-open-branch` stops linking each new worktree to git-crypt's key folder, the Go standard states the test entry point exemption, and four unticked plan boxes say `writ deploy` instead of the form writ refuses. Two records owed since pull request `#685` merged ride along: its audit's lessons, in agent rules, and the completion of its plan. On 2026-12-11 the Owner added the last item of step 5 (`#599`): a catalog of the shared skills, linked from the handbook, with the writing skill's entry, so this pull request also closes `#599`.

Out of scope:

- The old name in the plans for the sandbox roadmap (`docs/plans/doc/651-sandbox-roadmap.md`) and the documentation guidance (`docs/plans/doc/599-documentation-guidance.md`), which record what that work did.
- The skill standard and the reshaped schedule skills, which are `#560`'s work.
- The workflow deprecation warnings (`#688`) and the issues the Owner put at the end of the schedule on 2026-12-10: `#334`, `#337`, `#399` and `#434`.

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

<a id="current-state"></a>

## 3. Current state

Read at develop's `43a8b03`, the merge of `#685`:

- The findings skill is `Home/common/.config/agents/skills/show-inspection-report/SKILL.md`. Claude Code and Codex reach it through the links `Home/common/.claude/skills/show-inspection-report` and `Home/common/.codex/skills/show-inspection-report`, each pointing at `../../.config/agents/skills/show-inspection-report`. Antigravity and OpenCode read the whole shared skills folder.
- Seven documents send agents to it by name: `Home/common/.config/agents/AGENTS.md`, `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, `docs/engineering/agent-operation.md` (twice), `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, `docs/templates/review-comment.md`, and `docs/architecture/agentic-developer-workstation.md`. No other layer on the Owner's Mac names it, and neither does devlore-cli.
- The rules for a script the Owner runs are in the PR script template (`docs/guides/pr-script-template.md`), the pull request and worktree procedures, the Owner's instructions to each host, and the agents' own notes. No skill gathers them.
- Two audits found five slips in scripts and handovers. On 2026-12-07, the audit of the sandbox design's dispositions (`#650`) found a script handed over with a stale header. On 2026-12-10, the audit of `#685` found a script overwritten without being read first, a handover that left out an edit to a pull request's description, a plan committed together with its work, and a command that would have moved the Owner's files to test a theory nobody had checked. The Owner accepted on 2026-12-10 that the lessons go into agent rules (`docs/guides/agent-rules.md`) once `#685` merged.
- After the merge, two more slips came in the first script for `#687`: it named a branch type that the branch rules refuse, and its header said `star github plan link` writes the issue's table, when it rewrites the whole section, which deleted the issue's design-impact statement.
- The workstation design lists the shared skills as `get-schedule-assignment`, `get-schedule-status`, and `show-inspection-report`. It leaves out `write-engineering-document`, which `#685` added.
- `Home/common/.local/bin/git-open-branch` links a new worktree to git-crypt's key folder at lines 277 to 291, and its man page, `Home/common/.local/share/man/man1/git-open-branch.1`, cites `git-crypt(1)` at line 205. No test mentions git-crypt.
- The Go standard, `docs/standards/coding/go.md`, which replaced the go style guide, says nothing of the test entry point exemption: section 4 asks for full doc comments with `Parameters:` and `Returns:` sections when applicable, and section 9 says nothing about a test's doc comment.
- Four unticked boxes still say `writ deploy common`: `docs/plans/chore/237-base-layer-ships-a-star-gh.md` line 121, `docs/plans/fix/241-blank-linktype-hides-dead-links.md` line 127, and `docs/plans/fix/247-open-branch-no-track.md` lines 114 and 126. The README sentence that `#252` names is already gone.
- The plan of `#685` reads active, with its merge, deployment and verification milestones pending and its delivery phase unticked.

<a id="design-impact"></a>

## 4. Design impact

The workstation design's sentence that lists the shared skills changes: the findings skill takes its new name, and the list gains `submit-owner-script` and `write-engineering-document`. Nothing else in the design changes, and the three fixes change no design, so no separate design is needed.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

- `#687`: move the skill's folder to `Home/common/.config/agents/skills/show-review-findings/`, and replace the Claude Code and Codex links with links of the new name. In its `SKILL.md`, set `name: show-review-findings`, and reword the description and heading to speak of findings; its rules for a report stay as they are. Each of the seven documents takes the new name and link, and a frontmatter `updated:` date, where there is one, becomes the commit's date. This plan's `documents:` entry for the skill moves to the new path in the same commit.
- `#686`: add `Home/common/.config/agents/skills/submit-owner-script/SKILL.md`, linked from the Claude Code and Codex folders as the other shared skills are. It holds the six checks listed on `#686`, and the check that names every GitHub write also says what each write replaces. It links the PR script template for the script's layout instead of restating it. The shared rules file gets one line that sends agents to it, as it does for the findings skill, the workstation design's list gains it, and this plan's `documents:` gains it in the same commit.
- Agent rules: one recorded incident for the five slips the two audits found and the two after the merge, in the form of the page's last two incidents, pointing at the new skill.
- `#248`: remove the git-crypt block from `git-open-branch`, and the man page's section on encrypted repositories, which cites `git-crypt(1)`.
- `#251`: section 4 of the Go standard states the exemption and its boundary: in a `_test.go` file, a function whose name begins `Test`, `Benchmark`, `Fuzz` or `Example` needs no `Parameters:` section, and a helper in a test file keeps the full rule. Section 9 states that a test entry point still needs a doc comment, and the standard names `star lint go-style` as what enforces both.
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
| The findings skill has its new name | Its folder, its `name:`, and the Claude Code and Codex links are `show-review-findings`, and its description speaks of findings | Read the merged tree | develop at the merge commit |
| No live document sends agents to the old name | No file outside `docs/plans` names `show-inspection-report` | Search the repository | develop at the merge commit |
| The new skill is published | The skill holds the six checks on `#686`, and its two links and the line in the shared rules file are on develop | Read them against `#686` | develop at the merge commit |
| Both skill headers parse | Strict YAML parsing returns each header's fields | Ruby's YAML parser | The branch |
| git-crypt is gone from `git-open-branch` | Neither the script nor its man page names git-crypt, and the script's tests pass | Search the two files, and `tests/Test-GitOpenBranch` | The pull request's head |
| The Go standard states the exemption | Sections 4 and 9 say what `#251` asks, and name `star lint go-style` | Read them against `#251` | develop at the merge commit |
| No unticked box says `writ deploy common` | A search finds it only in the records `#252` lists as out of scope | Search the repository | develop at the merge commit |
| Every changed link resolves | The changed documents' links and anchors resolve | Local link check before the hand-over | The pull request's head |
| The checks pass | `make check` and CI's checks | The pull request's checks | The pull request |
| Each host finds both skills | Antigravity, Claude Code, Codex and OpenCode list `show-review-findings` and `submit-owner-script` in a fresh session | Ask each host after `writ deploy` | The Owner's Mac |
| The skill prevents the slips | The next script written with it passes the Standards Auditor's audit with none of the slips in section 3 | That audit | The next pull request |
| The plan of `#685` is complete | Its milestones are recorded, its delivery phase is ticked, and it reads complete | Read it | develop at the merge commit |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the skills, the fixes and the records are the work | The branch's commits | Done: one commit for each of the first four phases, and two for the fifth |
| Merge | Yes: the hosts get the skills, and the Owner's Mac gets `git-open-branch`, from develop through writ | The pull request and its merge commit | Pending |
| Deployment | Yes: the hosts reach the skills, and the Owner reaches `git-open-branch`, through writ's links | On the Owner's Mac, `writ deploy` converges, the links of both skills resolve to the layer's copies, and the old links are gone | Pending |
| Verification | Yes | Each host lists both skills in a fresh session, the next first script opens its worktree with the deployed `git-open-branch`, and the next audit finds none of the slips | Pending |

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

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Move: `Home/common/.config/agents/skills/show-inspection-report/` to `Home/common/.config/agents/skills/show-review-findings/`.
- Replace: the links `Home/common/.claude/skills/show-inspection-report` and `Home/common/.codex/skills/show-inspection-report` with `show-review-findings` links.
- Create: `Home/common/.config/agents/skills/submit-owner-script/SKILL.md`, and links to it in `Home/common/.claude/skills/` and `Home/common/.codex/skills/`.
- Modify, for the skills and the records: `Home/common/.config/agents/skills/show-review-findings/SKILL.md`, `Home/common/.config/agents/AGENTS.md`, `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, `docs/engineering/agent-operation.md`, `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, `docs/templates/review-comment.md`, `docs/architecture/agentic-developer-workstation.md`, `docs/guides/agent-rules.md`, and `docs/plans/doc/599-documentation-guidance.md`.
- Modify, for the fixes: `Home/common/.local/bin/git-open-branch`, `Home/common/.local/share/man/man1/git-open-branch.1`, `docs/standards/coding/go.md`, `docs/plans/chore/237-base-layer-ships-a-star-gh.md`, `docs/plans/fix/241-blank-linktype-hides-dead-links.md`, and `docs/plans/fix/247-open-branch-no-track.md`.
- Create, for `#599`: `docs/engineering/agents/skills.md`, linked from `docs/engineering/index.md`.
- Modify: this plan.
- Unchanged: `docs/plans/doc/651-sandbox-roadmap.md`.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

- The work starts from develop at `43a8b03`, the merge of `#685`.
- Phase 4 followed the Owner's `writ deploy` on 2026-12-11 and the comments on `#558`, `#599` and `#600`.
- Draft pull request `#616` changes agent pages too; whichever merges second merges develop first.
- The skill catalog that phase 5 adds lists both skills, and `#560` reshapes it.
