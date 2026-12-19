---
title: "Replace the five agent roles with Developer, Technical Reviewer and Standards Auditor"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/698
status: draft
created: 2026-12-17
updated: 2026-12-18
documents:
  - kind: Role pages
    url: https://github.com/NobleFactor/noblefactor-engprod/tree/develop/docs/engineering/agents
    text: "docs/engineering/agents"
  - kind: Work organization
    path: docs/engineering/work-organization.md
  - kind: Workstation design
    path: docs/architecture/agentic-developer-workstation.md
  - kind: Evidence archive design
    path: docs/architecture/engineering-evidence-archive.md
---

# Replace the five agent roles with Developer, Technical Reviewer and Standards Auditor

The [engineering handbook schedule (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551) assigns the roles for this work.

## Issue 698

On 2026-12-16 the Owner ruled that the handbook's five agent roles become three under the Owner: Developer, Technical Reviewer and Standards Auditor. A Developer wears the designer hat or the implementer hat, as its schedule's class sets. Planning is a Developer activity, so the Planner retires. The Reviewer becomes the Technical Reviewer. On 2026-12-18 the Owner added the designs and roadmaps that name the old roles, so the change reaches every live document, not only the handbook. Merging closes [#698](https://github.com/NobleFactor/noblefactor-engprod/issues/698). [The agent roles (#460)](https://github.com/NobleFactor/noblefactor-engprod/issues/460) stays open for [#561](https://github.com/NobleFactor/noblefactor-engprod/issues/561) and [#565](https://github.com/NobleFactor/noblefactor-engprod/issues/565), which plan for five roles and are revised after this merges.

## Edits

- [ ] Fold the Designer, Planner and Coder pages under `docs/engineering/agents` into one Developer page, with a section for each hat, and rename the Reviewer page to Technical Reviewer. Remove the old pages, and point the links to them in plans and review records at permalinks of their last revision.
- [ ] Update the commandments, the context contract, the skills page, both indexes, the README, the RACI table, the role deliverables, work organization, and the assignment and design-schedule templates. Work organization gains a section on implementation schedules.
- [ ] Name schedules among the assets the Technical Reviewer and Standards Auditor judge.
- [ ] When several Developers share a schedule, the assignment names the one who keeps its order and dependencies and proposes changes to them.
- [ ] Rename the start-design-schedule skill to open-design-schedule, with its Claude Code and Codex links. Replace the old role names in it and in the request-review skill, the two skills that use them.
- [ ] Apply the three roles to the workstation design, its control-plane and sandbox chapters, the evidence archive design, and the workstation, workstation sandbox and evidence archive roadmaps. Most of it is renaming: Designer, Planner and Coder become the Developer, and the Reviewer becomes the Technical Reviewer. "Coder code-server" names a product and stays. Three edits change a design:
  - The workstation design's requirement R3, its role table, its diagram of role sessions and its role profiles go from five roles to three. The Developer's row and profile cover both hats.
  - The control plane's five persistent specialist roles become three. Its succession scenario (Q5) loses the Developer while the Technical Reviewer is mid-turn, where it lost the Coder while the Planner was.
  - The roadmaps' Planner handoff and Planner inputs sections become handoffs from the design schedule's Developer to the implementation schedules' Developers. Their headings change, and the three links to them, all in the workstation sandbox roadmap, follow.
- [ ] Record the change in one decision record that names the decisions it replaces.

Three small fixes that the reviews of #616 left open. Keep or strike each:

- [ ] The findings skill's evidence step asks for what the review comment template asks for: the reviewed revision and what was checked, the source of a broken rule, and, for a recheck, the disposition and the evidence on the corrected revision.
- [ ] The comment on the CI workflow's job names also names the PR script template, which lists them, so that renaming a job updates both.
- [ ] The get-schedule-status skill links its handbook pages on GitHub, as the other skills do. Its relative links work only inside the repository.

## Not in this change

History: plans, review records, sources and decision records, including the designs' decision companions. The open-implementation-schedule skill, unless the Owner adds it. The issue data model's chapters need nothing: outside their decision records, they no longer name the old roles.

## Verification

- [ ] `make check` passes. The PR records its reviewed head, the passing CI on that head, and the Technical Reviewer's and Standards Auditor's verdicts on it.
- [ ] A search of the live handbook pages, templates, skills, designs and roadmaps finds no Designer, Planner or Coder role and no Reviewer under its old name. Every link to a removed page or a renamed heading resolves.
- [ ] After merge and deploy, open-design-schedule opens in a fresh session on each of the four hosts, and the result goes on the PR.
- [ ] After merge, #561 and #565 are revised for three roles.
