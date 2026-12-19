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

On 2026-12-16 the Owner ruled that the five agent roles become three under the Owner: Developer, Technical Reviewer and Standards Auditor. A Developer wears the designer hat or the implementer hat, as its schedule's class sets. Planning is a Developer activity, so the Planner retires. The Reviewer becomes the Technical Reviewer.

On 2026-12-18 the Owner added the designs and roadmaps that name or count the old roles. He also decided three questions that the technical review of this plan raised:

- A schedule has one Developer. The Developer can run helpers, such as subagents, under its own session. A helper has no role or session name of its own.
- The design schedule's Developer opens the implementation schedules as the last step of its design, for the Owner's approval. Each implementation schedule's Developer then plans its own issues.
- The open-implementation-schedule skill is added now, beside open-design-schedule.

Merging closes [#698](https://github.com/NobleFactor/noblefactor-engprod/issues/698). [The agent roles (#460)](https://github.com/NobleFactor/noblefactor-engprod/issues/460) stays open for [#561](https://github.com/NobleFactor/noblefactor-engprod/issues/561) and [#565](https://github.com/NobleFactor/noblefactor-engprod/issues/565), which plan for five roles and are revised after this merges.

## Names

| Role | In prose and session names | In role fields and role keys |
| --- | --- | --- |
| Developer | Developer | `developer` |
| Technical Reviewer | Technical Reviewer | `reviewer` |
| Standards Auditor | Standards Auditor | `auditor` |

- The two kept roles keep their keys, so the control plane's `verifier_role` values stay `auditor` and `reviewer`. Only `designer`, `planner` and `coder` become `developer`.
- A session keeps the form `<schedule> | <title> | <Role>`, with the role's prose name. The review comment's origin block names the role the same way.
- The process page's Reviewer responsibility becomes Technical Reviewer as well, there and in the plan template's role assignments, so that each role has one name.
- The workstation design calls the third role Auditor, Standards auditor and Compliance auditor. All three become Standards Auditor.

## Edits

### Handbook, templates and skills

- [ ] Fold the Designer, Planner and Coder pages under `docs/engineering/agents` into one Developer page, with a section for each hat. Rename the Reviewer page to Technical Reviewer. Remove the old pages, and point the links to them in plans and review records at permalinks of their last revision. No decision record links them.
- [ ] Update the commandments, the context contract, the skills page, both indexes, the README, process, work organization, work assets, agent operation, the worktrees procedure, the Standards Auditor page and the documentation standard.
- [ ] Update every template that names the old roles: agent-context, completion-review, design, design-schedule, issue, plan and schedule.
- [ ] Work organization gains a section on implementation schedules: who opens them and from what, who plans their issues, and how a design question found during implementation is handled.
- [ ] State the one-Developer rule in work organization and the context contract. In the get-schedule-status skill, the agents that work in parallel become the Developer's helpers.
- [ ] Name schedules among the assets the Technical Reviewer and Standards Auditor judge.
- [ ] Rename the start-design-schedule skill to open-design-schedule, with its Claude Code and Codex links, and add open-implementation-schedule beside it. Replace the old role names in both and in the request-review skill.
- [ ] Record the change in one decision record that names the decisions it replaces.

### Designs and roadmaps

- [ ] Apply the three roles to the workstation design, its control-plane and sandbox chapters, the agent-schedule design's overview, the evidence archive design, the four roadmaps, the documentation index and the workstation kit's README. The four roadmaps are the workstation, workstation sandbox, control-plane and evidence archive roadmaps. Most of the work is renaming. These edits change a design:
  - **Five roles become three.** The workstation design's requirement R3, role table, diagram of role sessions and role profiles change, and so do the control plane's persistent specialist roles. The Developer's row and profile cover both hats. The control plane's examples use `developer` where they used `coder`.
  - **Succession.** The control plane's succession scenario (Q5) replaces the Developer while the Technical Reviewer is mid-turn. Today it replaces the Coder while the Planner is mid-turn.
  - **Design questions during implementation.** The workstation design passes work among the designer, planner and coder in one environment. A Developer now wears only its schedule's hat. An implementer who finds the design wrong takes the question to the Owner, and a change to the design is made with the designer hat, on a design schedule.
  - **Handoff.** The roadmaps' Planner handoff and Planner inputs sections now describe how the design schedule's Developer opens the implementation schedules. Their headings change but keep their anchors. The one heading without an anchor gets one with its old target, so the three links to these headings still resolve.
  - **Qualification.** The workstation's qualification had five roles use the four hosts in one environment. With three roles, the hosts are qualified in turns: a second run moves one role to the fourth host, since the host is a setting in the role's binding. The workstation roadmap's first-wave gate and the control-plane roadmap's demonstration need three role bindings, not five.

## Kept as they are

- History: plans, review records, sources and decision records, including the designs' decision companions. No companion decided the five-role set. The source manifest of the 2026-11-19 rewrite names the removed pages and stays as a record.
- Dated statements of who designed or reviewed a document under the old roles, such as a design's role assignments.
- Explicit anchors that carry the old names, because links target them.
- "Coder code-server", the name of a product.
- The issue data model's chapters, which no longer name the old roles outside their decision records.

## Small fixes left open by the reviews of #616

Keep or strike each:

- [ ] The findings skill's evidence step asks for what the review comment template asks for: the reviewed revision and what was checked, the source of a broken rule, and, for a recheck, the disposition and the evidence on the corrected revision.
- [ ] The comment on the CI workflow's job names also names the PR script template, which lists them, so that renaming a job updates both. The control plane lists the test checks too.
- [ ] The get-schedule-status skill links its handbook pages on GitHub, as the other skills do. Its relative links work only inside the repository.

## Verification

- [ ] `make check` passes. The PR records its reviewed head, the passing CI on that head, and the Technical Reviewer's and Standards Auditor's verdicts on it.
- [ ] A search of `docs` outside plans, review records and decision records, of the README, the shared skills and the workstation kit, finds none of the following, apart from what this plan keeps:
  - the names Designer, Planner and Coder, other than in "designer hat", and Reviewer without Technical before it;
  - counts of the roles, such as "five roles", "five-role", "five-agent" and "four sibling roles";
  - the role values `designer`, `planner` and `coder`;
  - the name start-design-schedule.
- [ ] Following each link to a removed page or a changed heading reaches its target. No check follows links, so this is done by hand.
- [ ] After merge and deploy, open-design-schedule and open-implementation-schedule open in a fresh session on each of the four hosts, start-design-schedule loads on none of them, and the results go on the PR.
- [ ] After merge, #561 and #565 are revised for three roles.
