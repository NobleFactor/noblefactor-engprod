---
title: "Rename the show-inspection-report skill to show-review-findings"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/687
status: active
created: 2026-12-10
updated: 2026-12-10
documents:
  - kind: Skill
    path: Home/common/.config/agents/skills/show-inspection-report/SKILL.md
    text: "show-inspection-report skill"
  - kind: Design
    path: docs/architecture/agentic-developer-workstation.md
    text: "Agentic developer workstation"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/551
    text: "Schedule: engineering handbook (NobleFactor/noblefactor-engprod#551)"
---

# Rename the show-inspection-report skill to show-review-findings

<a id="role-assignments"></a>

## 1. Role assignments

- Owner: David Noble.
- Participant: Claude Code, which renames the skill, updates the documents, and writes this plan.
- Reviewer and Standards Auditor: as the Owner directs before the merge.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

The shared skill that agents use to report findings is named `show-review-findings`, the word we use in chat, instead of `show-inspection-report`. Its description and heading speak of findings, and every live document that sends agents to it uses the new name. What the skill asks of a report does not change.

Out of scope:

- The plans for the sandbox roadmap (`docs/plans/doc/651-sandbox-roadmap.md`) and the documentation guidance (`docs/plans/doc/599-documentation-guidance.md`), which record what that work did under the old name.
- The skill's catalog entry, which waits for the skill catalog (`#560`).

## Issue 687

[Rename the show-inspection-report skill to show-review-findings (`NobleFactor/noblefactor-engprod#687`)](https://github.com/NobleFactor/noblefactor-engprod/issues/687): the Owner and the agents speak of findings, never of inspection reports, so the skill's name does not match what anyone says.

<a id="current-state"></a>

## 3. Current state

Read at pull request `#685`'s head, `f00a0a74`, which this work starts from once it merges:

- The skill is `Home/common/.config/agents/skills/show-inspection-report/SKILL.md`. Claude Code and Codex reach it through the links `Home/common/.claude/skills/show-inspection-report` and `Home/common/.codex/skills/show-inspection-report`, each pointing at `../../.config/agents/skills/show-inspection-report`. Antigravity and OpenCode read the whole shared skills folder.
- Seven documents send agents to it by name: `Home/common/.config/agents/AGENTS.md`, `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, `docs/engineering/agent-operation.md` (twice), `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, `docs/templates/review-comment.md`, and `docs/architecture/agentic-developer-workstation.md`.
- No other layer on the Owner's Mac names the skill, and neither does devlore-cli.

<a id="design-impact"></a>

## 4. Design impact

The workstation design names the skill once, in its list of shared skills. That name changes, and nothing else in the design does, so no separate design is needed.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

- Move the skill's folder to `Home/common/.config/agents/skills/show-review-findings/`, and replace the Claude Code and Codex links with links of the new name that point at the moved folder.
- In the skill's `SKILL.md`, set `name: show-review-findings`, and reword its description and heading to speak of findings. Its rules for a report stay as they are.
- In each of the seven documents, the skill's name and link take the new name, and a frontmatter `updated:` date, where there is one, becomes the commit's date.
- In the same commit, this plan's `documents:` entry for the skill moves to the new path.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- `show-findings`: the naming rule in the workstation design allows it, since a domain word is needed only when the name groups related skills. `show-review-findings` keeps the phrase the review comment template and the role pages use, and says whose findings they are.
- A link under the old name for a while: nothing outside this repository names the skill, and each host lists the skills it finds in its folder, so an old link would only show agents a second, retired name.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| The skill has its new name | Its folder, its `name:`, and the Claude Code and Codex links are `show-review-findings`, and its description speaks of findings | Read the merged tree | develop at the merge commit |
| No live document sends agents to the old name | Only the two plans in section 2 name `show-inspection-report` | Search the repository for the old name | develop at the merge commit |
| Every changed link resolves | The seven documents' links and anchors resolve | Local link check before the hand-over | The pull request's head |
| Each host finds the skill | Antigravity, Claude Code, Codex and OpenCode list `show-review-findings` in a fresh session | Ask each host after `writ deploy` | The Owner's Mac |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the rename is the work | The rename commit in the pull request | Pending |
| Merge | Yes: the hosts get the skill from develop through writ | The pull request and its merge commit | Pending |
| Deployment | Yes: the hosts reach the skill through writ's links | On the Owner's Mac, `writ deploy` converges, the new links resolve to the layer's skill, and the old links are gone | Pending |
| Verification | Yes | Each host lists `show-review-findings` in a fresh session | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

<a id="phase-1-rename"></a>

### 9.1 Phase 1: Rename

- [ ] Move the folder and the two links, reword the skill's header, and update the seven documents and this plan in one commit, with `make check` and a local link check passing.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Move: `Home/common/.config/agents/skills/show-inspection-report/` to `Home/common/.config/agents/skills/show-review-findings/`.
- Replace: the links `Home/common/.claude/skills/show-inspection-report` and `Home/common/.codex/skills/show-inspection-report` with `show-review-findings` links.
- Modify: `Home/common/.config/agents/skills/show-review-findings/SKILL.md`, `Home/common/.config/agents/AGENTS.md`, `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, `docs/engineering/agent-operation.md`, `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, `docs/templates/review-comment.md`, `docs/architecture/agentic-developer-workstation.md`, and this plan.
- Unchanged: `docs/plans/doc/651-sandbox-roadmap.md` and `docs/plans/doc/599-documentation-guidance.md`.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

- Pull request `#685` quotes the skill's description and adds the writing skill's link to it. This work starts from develop after it merges.
- Draft pull request `#616` changes agent pages too; whichever merges second merges develop first.
- The skill catalog (`#560`) will list the skill under its new name.
