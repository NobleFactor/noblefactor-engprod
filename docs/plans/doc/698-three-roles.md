---
title: "Replace the five agent roles with Developer, Technical Reviewer and Standards Auditor"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/698
status: draft
created: 2026-12-17
updated: 2026-12-17
documents:
  - kind: Role pages
    url: https://github.com/NobleFactor/noblefactor-engprod/tree/develop/docs/engineering/agents
    text: "docs/engineering/agents"
  - kind: Work organization
    path: docs/engineering/work-organization.md
---

# Replace the five agent roles with Developer, Technical Reviewer and Standards Auditor

The [engineering handbook schedule (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551) assigns the roles for this work.

## Issue 698

On 2026-12-16 the Owner ruled that the handbook's five agent roles become three under the Owner: Developer, Technical Reviewer and Standards Auditor. A Developer wears the designer hat or the implementer hat, as its schedule's class sets. Planning is a Developer activity, so the Planner retires. The Reviewer becomes the Technical Reviewer. Merging closes [#698](https://github.com/NobleFactor/noblefactor-engprod/issues/698). [The agent roles (#460)](https://github.com/NobleFactor/noblefactor-engprod/issues/460) stays open for [#561](https://github.com/NobleFactor/noblefactor-engprod/issues/561) and [#565](https://github.com/NobleFactor/noblefactor-engprod/issues/565), which plan for five roles and are revised after this merges.

## Edits

- [ ] Fold the Designer, Planner and Coder pages under `docs/engineering/agents` into one Developer page, with a section for each hat, and rename the Reviewer page to Technical Reviewer. Remove the old pages, and point the links to them in plans and review records at permalinks of their last revision.
- [ ] Update the commandments, the context contract, the skills page, both indexes, the README, the RACI table, the role deliverables, work organization, and the assignment and design-schedule templates. Work organization gains a section on implementation schedules.
- [ ] Name schedules among the assets the Technical Reviewer and Standards Auditor judge.
- [ ] When several Developers share a schedule, the assignment names the one who keeps its order and dependencies and proposes changes to them.
- [ ] Rename the start-design-schedule skill to open-design-schedule, with its Claude Code and Codex links. Replace the old role names in it and in the request-review skill, the two skills that use them.
- [ ] Record the change in one decision record that names the decisions it replaces.

Three small fixes that the reviews of #616 left open. Keep or strike each:

- [ ] The findings skill's evidence step asks for what the review comment template asks for: the reviewed revision and what was checked, the source of a broken rule, and, for a recheck, the disposition and the evidence on the corrected revision.
- [ ] The comment on the CI workflow's job names also names the PR script template, which lists them, so that renaming a job updates both.
- [ ] The get-schedule-status skill links its handbook pages on GitHub, as the other skills do. Its relative links work only inside the repository.

## Not in this change

Other schedules' designs and roadmaps that name the old roles: the workstation design and its control-plane chapter, the evidence archive design, the issue data model's workflow chapter and three roadmaps. History: plans, review records, sources and earlier decisions. The open-implementation-schedule skill, unless the Owner adds it.

## Verification

- [ ] `make check` passes. The PR records its reviewed head, the passing CI on that head, and the Technical Reviewer's and Standards Auditor's verdicts on it.
- [ ] A search of the live handbook pages, templates and skills finds no Designer, Planner or Coder role and no Reviewer under its old name. Every link to a removed page resolves.
- [ ] After merge and deploy, open-design-schedule opens in a fresh session on each of the four hosts, and the result goes on the PR.
- [ ] After merge, #561 and #565 are revised for three roles.
