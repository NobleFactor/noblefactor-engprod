---
title: "The writing-and-review skill, arc42's small-design rule, and the agent context contract"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/599
status: complete
created: 2026-12-10
updated: 2026-12-11
documents:
  - kind: Standard
    path: docs/standards/documentation.md
    text: "Documentation standards"
  - kind: Skill
    path: Home/common/.config/agents/skills/write-engineering-document/SKILL.md
    text: "write-engineering-document skill"
  - kind: Template
    path: docs/templates/design.md
    text: "Design template"
  - kind: Handbook
    path: docs/engineering/agents/context.md
    text: "Shared agent context contract"
  - kind: Handbook
    path: docs/engineering/agents/commandments.md
    text: "Common commandments"
  - kind: Definition
    path: docs/engineering/work-assets.md
    text: "Work assets"
  - kind: Guidance
    url: https://developers.google.com/style
    text: "Google developer documentation style guide"
  - kind: Guidance
    url: https://arc42.org/overview/
    text: "arc42 overview"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/551
    text: "Schedule: engineering handbook (NobleFactor/noblefactor-engprod#551)"
---

# The writing-and-review skill, arc42's small-design rule, and the agent context contract

<a id="role-assignments"></a>

## 1. Role assignments

- Owner: David Noble.
- Participant: Claude Code, which writes the skill, the rule, the contract, and this plan.
- Reviewer and Standards Auditor: as the Owner directs before the merge.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Agents get one shared skill, `write-engineering-document`, for writing, revising, and reviewing engineering documents with Google's writing guidance, and the documentation standard links to it. The standard also lets a small design leave out the arc42 sections that do not apply to it. The handbook gains the shared agent context contract: what every role receives, what an assignment names, how an agent's identities relate, and what an agent records about what it read; and the Designer's role page names the architecture decisions it hands on. PR #685 closed steps 2 and 6 of the engineering handbook schedule (#551). Step 5 remained open at that merge for its catalog entry.

Out of scope:

- At the merge of PR #685, catalog work was deferred to the skills standard (#560). On December 11 the Owner assigned the writing-skill entry to PR #689.
- Checking that each host loads the skill and the context. Section 4 of the [context contract](../../engineering/agents/context.md) says which tasks cover it: Claude (`#562`) and Codex (`#563`) check it on the running host, OpenCode (`#564`) gets only a compatibility review, and no task names Antigravity.
- The other work on draft pull request `#616`.

## Issue 599

[Adopt Google's writing guidance as the basis of the shared writing-and-review skill (`NobleFactor/noblefactor-engprod#599`)](https://github.com/NobleFactor/noblefactor-engprod/issues/599): the documentation standard adopts the guidance, but no skill applies it.

## Issue 600

[Adopt arc42 as the basis of our architecture content (`NobleFactor/noblefactor-engprod#600`)](https://github.com/NobleFactor/noblefactor-engprod/issues/600): the guidance, the templates, the review criteria, and a reviewed design are on develop, but no rule keeps a small design proportionate.

## Issue 558

[Define the shared context contract and five specialist agent roles (`NobleFactor/noblefactor-engprod#558`)](https://github.com/NobleFactor/noblefactor-engprod/issues/558): the common commandments and the five role pages are on develop, but the contract that says what every role receives is only on draft pull request `#616`.

<a id="current-state"></a>

## 3. Current state

Read at develop's `7a87968`:

- Section 1.3 of the documentation standard adopts Google's style guide and arc42. The design template has arc42's sections and says to cover them across a set of architecture documents. The auditor's page checks documents against both.
- The handbook rewrite (`#596`) delivered most of what `#600` asks for, and its plan left `#599` and `#600` open as separate work (`docs/plans/doc/581-schedule-command-consumers.md`, line 173).
- No skill applies the writing guidance. The November drafts named on `#599` no longer exist.
- The header of the `show-inspection-report` skill is not valid YAML: the colon after "act on" in its description stops a strict parser, so a host that parses strictly does not load the skill.
- The common commandments and the five role pages merged in `#601` on 2026-11-18 (`967764a`), each with an owner and a change process in its frontmatter. Their plan, `docs/plans/doc/558-role-entry-points.md`, still reads active, with its last two phases unticked.
- The context contract is on draft pull request `#616`, which also changes 46 other files, among them the workstation design, a new evidence archive design, and the templates. Its branch is 15 commits behind develop.

<a id="design-impact"></a>

## 4. Design impact

No design changes. The documentation standard, the design template, and the handbook's agent pages change.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

- `#599`: add `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, linked from `Home/common/.claude/skills/` and `Home/common/.codex/skills/` as the other shared skills are, and link it from section 1.3 of the documentation standard. Quote the description of `show-inspection-report`.
- `#600`: add the small-design rule to the documentation standard and point the design template at it, both written with the new skill. Reviewing them against the skill is the trial `#599` asks for.
- `#558`: add `docs/engineering/agents/context.md`, rewritten with the new skill from the contract on `#616`, and point the common commandments and the handbook index at it. Name architecture decisions among the Designer's outputs. Mark the first delivery's plan complete, and bring its status up to date.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- A larger document for the trial: not taken. The standard and the design template are documents in daily use, and a larger trial can come when a larger document is next revised.
- The rule in the design template alone: not taken. Standards hold requirements, and templates demonstrate them (documentation standard, section 2).
- Merging all of `#616`: not taken. Its other changes belong to other issues, and its workstation changes predate the control-plane and sandbox designs.
- The assignment example from `#616`, a 173-line template: not taken. The contract's list of what an assignment names is enough until a host needs a file format.
- PR #685 left the writing-skill issue (#599) open because it delivered the skill and its trial while the catalog entry was still outstanding.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| The skill is published | The skill, its two links, and the line in section 1.3 are on develop | Reading them | The merged pull request |
| Both skill headers parse | Strict YAML parsing returns each header's fields | Ruby's YAML parser | The branch |
| A small design stays small | The standard states the rule, and the design template points to it | Reading them | The merged pull request |
| The skill works on a real document | The rule and the template are reviewed against the skill, and what the review found and changed is recorded | The progress comment on `#599` after the merge, which records what the trial found and what changed | `#599` |
| The context contract is published | It says what every role receives, what an assignment names, how the role, host server, session, assignment, and view relate, what an agent records about its identity and what it read, and what a handoff holds; the Designer's page names the architecture decisions it hands on | Reading them against the evidence of completion on `#558` | The merged pull request |
| The checks pass | `make check` and CI's four checks | The pull request's checks | The pull request |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes | The branch's commits | Done in pull request `#685` |
| Merge | Yes | The pull request | Done: pull request `#685` merged as `43a8b03` at 20:53 PST on 2026-12-10 |
| Deployment | Yes: the Owner's `writ deploy` installs the skill for each host | On the Owner's Mac, `writ deploy` converges, and the skill's three installed links resolve to the layer's copy: `$HOME/.config/agents/skills/write-engineering-document/SKILL.md`, `$HOME/.claude/skills/write-engineering-document`, and `$HOME/.codex/skills/write-engineering-document` | Done: after the Owner's `writ deploy` on 2026-12-11, all three resolve to the layer's copy |
| Verification | Yes | The closing comments on `#558` and `#600`, and a progress comment on `#599` | Done: the three comments, posted on 2026-12-11, give each issue's evidence; the comment on `#599` records the trial |

<a id="implementation-phases"></a>

## 9. Implementation phases

<a id="phase-1-the-skill"></a>

### 9.1 Phase 1: The skill

- [x] The skill, its two links, the line in section 1.3, and the quoted description of `show-inspection-report`, in one commit with this plan.

<a id="phase-2-the-small-design-rule"></a>

### 9.2 Phase 2: The small-design rule

- [x] The rule in the documentation standard and the design template's pointer to it, written with the skill and reviewed against it, after the Owner reviews the draft.

<a id="phase-3-the-context-contract"></a>

### 9.3 Phase 3: The context contract

- [x] The contract, the pointers to it from the common commandments and the handbook index, and the first delivery's plan marked complete.

<a id="phase-4-delivery"></a>

### 9.4 Phase 4: Delivery

- [x] The pull request, the review and audit the Owner directs, the merge, the closing comments on `#558` and `#600`, and a progress comment on `#599`, which stays open for its catalog entry.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Create: `Home/common/.config/agents/skills/write-engineering-document/SKILL.md`, and links to it in `Home/common/.claude/skills/` and `Home/common/.codex/skills/`.
- Create: `docs/engineering/agents/context.md`.
- Modify: `docs/standards/documentation.md`, `docs/templates/design.md`, and `Home/common/.config/agents/skills/show-inspection-report/SKILL.md`.
- Modify: `docs/engineering/agents/commandments.md`, `docs/engineering/agents/designer.md`, `docs/engineering/index.md`, and `docs/plans/doc/558-role-entry-points.md`.
- Create: this plan.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

The work starts from develop at `7a87968`. Draft pull request `#616` (`#558`, Step 2) also changes the documentation standard, the design template, the common commandments, and the five role pages, so whichever merges second merges develop first. Once this branch merges, its contract replaces the one on `#616`, and the Owner decides what becomes of the rest of `#616`.

[PR #689](https://github.com/NobleFactor/noblefactor-engprod/pull/689) publishes the [writing-skill catalog entry](../../engineering/agents/skills.md) and closes the writing-skill issue (#599), as the Owner directed on December 11, 2026.
