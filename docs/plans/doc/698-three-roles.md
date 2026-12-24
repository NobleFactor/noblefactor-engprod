---
title: "Replace the five agent roles with Developer, Technical Reviewer and Standards Auditor"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/698
status: active
created: 2026-12-17
updated: 2026-12-20
documents:
  - kind: Role pages
    url: https://github.com/NobleFactor/noblefactor-engprod/tree/develop/docs/engineering/agents
    text: "docs/engineering/agents"
  - kind: Work organization
    path: docs/engineering/work-organization.md
  - kind: Workstation design
    path: docs/architecture/agentic-developer-workstation.md
  - kind: Control-plane design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Sandbox design
    path: docs/architecture/workstation/2-sandbox.md
  - kind: Agent schedule design
    path: docs/architecture/agent-schedule/index.md
  - kind: Evidence archive design
    path: docs/architecture/engineering-evidence-archive.md
  - kind: Workstation roadmap
    path: docs/roadmaps/agentic-developer-workstation.md
  - kind: Workstation sandbox roadmap
    path: docs/roadmaps/workstation-sandbox.md
  - kind: Control-plane roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Evidence archive roadmap
    path: docs/roadmaps/engineering-evidence-archive.md
---

# Replace the five agent roles with Developer, Technical Reviewer and Standards Auditor

This plan replaces the five agent roles with Developer, Technical Reviewer and Standards Auditor throughout the handbook, its templates and skills, and the designs and roadmaps that name or count the old roles. It gives the Developer a short map to the standards for its work, makes strict enforcement of every style guide the Standards Auditor's first job, and widens the writing skill to arc42 and issues. It also makes three small fixes, listed in section 7. The [engineering handbook schedule (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551) names the Developer, Technical Reviewer and Standards Auditor for this work. This branch also completes the [plan of the role-context pull request (#616)](558-role-context-handoffs.md): its last box links the records it reports.

## Issue 698

On 2026-12-16 the Owner ruled that the five agent roles become three under the Owner: Developer, Technical Reviewer and Standards Auditor. A Developer wears the designer hat or the implementer hat, as its schedule's class sets. Planning is a Developer activity, so the Planner retires. The Reviewer becomes the Technical Reviewer.

On 2026-12-18 the Owner added the designs and roadmaps that name or count the old roles to the change. He also answered three questions from the technical review of this plan: a schedule has one Developer, the design schedule's Developer opens the implementation schedules, and the open-implementation-schedule skill joins this change.

On 2026-12-19 the Owner directed that the Developer have a map from each kind of work to its standard. The map stays small: a role keeps the context it spends on tools, techniques and standards small, and the Standards Auditor carries the depth.

Merging closes [#698](https://github.com/NobleFactor/noblefactor-engprod/issues/698). Its parent, [the agent roles (#460)](https://github.com/NobleFactor/noblefactor-engprod/issues/460), stays open: before it closes, a comment on it links each role's definition on `develop` and the closing review that used them, and that review is the work of [#565](https://github.com/NobleFactor/noblefactor-engprod/issues/565). Section 8 lists the open issues that describe five roles, which the Developer revises after this merges.

## 1. Names

Each role has one name in prose and session names, and one key in role fields and the control plane's role keys:

| Role | In prose and session names | In role fields and role keys |
| --- | --- | --- |
| Developer | Developer | `developer` |
| Technical Reviewer | Technical Reviewer | `reviewer` |
| Standards Auditor | Standards Auditor | `auditor` |

The names follow these rules:

- The Technical Reviewer and the Standards Auditor keep the keys `reviewer` and `auditor`, so the control plane's `verifier_role` values don't change. The keys `designer`, `planner` and `coder` become `developer`.
- The Technical Reviewer's page keeps its filename, [docs/engineering/agents/reviewer.md](../../engineering/agents/reviewer.md), to match its key.
- A session keeps the form `<schedule> | <title> | <Role>`, with the role's prose name. The review comment's origin block names the role the same way.
- The Reviewer responsibility in [process](../../engineering/process.md) becomes Technical Reviewer, there and in the plan template's role assignments, so that each role has one name.
- The workstation design calls the Standards Auditor by three names: Auditor, Standards auditor and Compliance auditor. It uses Standards Auditor throughout.
- In the process's responsibilities, the Developer is a Participant, as the persistent workers were.

## 2. How the roles work

The edits write five rules into the handbook and the designs. The Owner decided the first two on 2026-12-18. The technical review raised the next two, and the Owner approved them with this plan on 2026-12-19. The Owner ruled the fifth on 2026-12-20, after the edits showed that no environment the qualification required would put two roles on one host.

- **One Developer per schedule.** A schedule has one Developer. The Developer can run helpers, such as subagents, under its own session. A helper has no role or session name of its own.
- **Opening implementation schedules.** As the last step of a design, the design schedule's Developer proposes the implementation schedules and their issues from the roadmap. Once the Owner approves, it opens them with open-implementation-schedule. Each implementation schedule's Developer plans its own issues.
- **Design questions during implementation.** An implementer who finds the design wrong stops work on the issue and takes the question to the Owner. If the design must change, a Developer makes the change with the designer hat: on the design's own schedule while that schedule is open, otherwise on a design schedule the Owner opens. The design change's issue blocks the implementation issue until the change merges.
- **Qualifying four hosts with three roles.** Each schedule has one environment. One schedule's environment binds the three roles to three hosts, and a second schedule's environment binds a role to the fourth host. Qualification needs the second environment because [section 5.6 of the workstation design](../../architecture/agentic-developer-workstation.md#56-environment-role-configuration) lets a role change host within an environment only through session succession.
- **A shared host in the second environment.** The second schedule's environment runs two of its roles on one host, so that qualification shows that roles sharing a host server keep separate contexts.

## 3. Edits to the handbook, templates and skills

Each item names the files it changes:

- [x] Fold `docs/engineering/agents/designer.md`, `planner.md` and `coder.md` into one page, `docs/engineering/agents/developer.md`, with a section for each hat, and remove the three. Retitle [reviewer.md](../../engineering/agents/reviewer.md) as Technical Reviewer.
- [x] Give the Developer's page a map from each kind of work to its standard. The map links the standards and holds none of their content, and the Developer opens the one for the work in hand when that work starts:
  - Go, Bash, PowerShell and Starlark: [`go.md`](../../standards/coding/go.md), [`bash.md`](../../standards/coding/bash.md), [`powershell.md`](../../standards/coding/powershell.md) and [`starlark.md`](../../standards/coding/starlark.md) in `docs/standards/coding`.
  - Designs, plans, roadmaps, decision records, issues and other documents: the [documentation standard](../../standards/documentation.md), applied with the [write-engineering-document skill](../../../Home/common/.config/agents/skills/write-engineering-document/SKILL.md).
- [x] In plans and review records, point each link to a removed page at a permalink of its last revision. Turn a frontmatter `path:` entry for a removed page into a `url:` entry, with its `text:`, for that permalink. A search on 2026-12-18 found no decision record that links the removed pages.
- [x] Rename the roles in [commandments.md](../../engineering/agents/commandments.md), [context.md](../../engineering/agents/context.md), [skills.md](../../engineering/agents/skills.md) and [auditor.md](../../engineering/agents/auditor.md) in `docs/engineering/agents`.
- [x] Rename the roles in the [handbook index](../../engineering/index.md), the [documentation index](../../index.md), the [README](../../../README.md), [process](../../engineering/process.md), [work organization](../../engineering/work-organization.md), [work assets](../../engineering/work-assets.md), [agent operation](../../engineering/agent-operation.md), the [worktrees procedure](../../engineering/procedures/worktrees.md) and the [documentation standard](../../standards/documentation.md).
- [x] Rename the roles in the templates under `docs/templates`: [agent-context](../../templates/agent-context.md), [completion-review](../../templates/completion-review.md), [design](../../templates/design.md), [design-schedule](../../templates/design-schedule.md), [issue](../../templates/issue.md), [plan](../../templates/plan.md) and [schedule](../../templates/schedule.md).
- [x] State the one-Developer rule of section 2 in [work organization](../../engineering/work-organization.md) and the [context contract](../../engineering/agents/context.md). In the [get-schedule-status skill](../../../Home/common/.config/agents/skills/get-schedule-status/SKILL.md), make the separate agents that take independent issues the Developer's helpers.
- [x] Add a section on implementation schedules to [work organization](../../engineering/work-organization.md), with the rules of section 2 for opening them and for design questions.
- [x] Name schedules among the assets that the Technical Reviewer and the Standards Auditor judge, in their two pages.
- [x] Rename the skill `Home/common/.config/agents/skills/start-design-schedule` to `open-design-schedule`, with its two links, `Home/common/.claude/skills/start-design-schedule` and `Home/common/.codex/skills/start-design-schedule`.
- [x] Add the skill `Home/common/.config/agents/skills/open-implementation-schedule`, with links of the same two kinds. Its input is an approved design and its roadmap's handoff section. Its steps:
  1. Propose each implementation schedule and its issues from the roadmap's handoff section.
  2. Once the Owner approves, open each schedule with `star github schedule open`, and place its issues in order with their dependencies.
  3. Hand each schedule to its Developer.
- [x] Name both skills in the [procedures index](../../engineering/procedures/index.md), which named the starter skill.
- [x] Replace the old role names in both schedule skills and in the [request-review skill](../../../Home/common/.config/agents/skills/request-review/SKILL.md).
- [x] In the [write-engineering-document skill](../../../Home/common/.config/agents/skills/write-engineering-document/SKILL.md), name arc42 beside Google's guidance: a design follows arc42's sections, and a plan, roadmap or issue that changes a design names the arc42 section of each change. Add issues to the kinds of document it covers, with the [issue template](../../templates/issue.md).
- [x] Add a recorded incident to the [agent rules](../../guides/agent-rules.md): the Developer wrote this plan without the writing skill, and the technical review and the standards audit each held it. Its rule: load the writing skill before writing a document or an issue, and review the draft with it before asking for a technical review.
- [x] Record the change in one decision in the [handbook's decision log](../../engineering/review/decisions.md). It replaces three decisions in part:
  - [Decision 24](../../engineering/review/decisions.md#decision-24): the Reviewer responsibility becomes Technical Reviewer.
  - [Decision 64](../../engineering/review/decisions.md#decision-64): the Designer's and the Coder's deliverables become the Developer's, by hat. The design schedule's Developer opens the implementation schedules, which the Planner delivered, and no one stays on as planning consultant. Every design still runs on a design schedule.
  - [Decision 65](../../engineering/review/decisions.md#decision-65): the architecture decisions become the designer hat's deliverable.
- [x] Make strict enforcement of every style guide, in every language, the Standards Auditor's first job, as the Owner directed on 2026-12-20. State it in the [common commandments](../../engineering/agents/commandments.md), [agent operation](../../engineering/agent-operation.md#role-assignments), the Developer's and the Technical Reviewer's pages, and the [coding standards](../../standards/coding/index.md#style-guides), which name the style guide for each language and gain rules for JSON and YAML. Record it in a second decision in the handbook's decision log.

## 4. Edits to the designs

Each change goes in the arc42 section that holds its topic. Each design states the three roles as its system and leaves the account of the change to this plan and the decision records. Decision records already written don't change, and each record added links the handbook decision of section 3.

- [x] In the [workstation design](../../architecture/agentic-developer-workstation.md):
  - Section 1: rewrite the Friday-handoff example, which puts a designer, a coder and a reviewer on one schedule, for one Developer per schedule.
  - Requirement R3 in section 1.2, the diagram in section 5, the role table in section 5.1, the profiles in section 5.3, and the sequence diagrams in sections 5.3, 6.4 and 6.5: change five roles to three. Make the Developer's row and profile cover both hats.
  - Sections 4 and 6.1: give the opening of implementation schedules to the design schedule's Developer, and remove the Planner's consulting role.
  - Section 6.1.2, and the other passages that pass work between hats: apply the design-question rule of section 2.
  - Section 9: summarize and link the decision records added to the companion.
  - Section 10: qualify the four hosts with three roles in two schedules' environments, as section 2 sets out.
  - Section 11, open choice D1: assign continuity between design and implementation schedules to the Developers of the two schedules, under #517.
  - Section 12: redefine Role, and define Schedule class, Implementation schedule, Hat and Helper.
- [x] In the workstation design's [decision companion](../../architecture/agentic-developer-workstation.decisions.md), add decision records for the three role bindings, the opening of implementation schedules, design questions during implementation, qualification in two environments, and the shared host in the second. The record on qualification gives the alternative it rejects: moving a role to the fourth host within one environment, through session succession. The record on the shared host gives the alternative put to the Owner: taking the demonstration of a shared server out of the design and the roadmap.
- [x] In the [control-plane design](../../architecture/workstation/1-control-plane.md):
  - Change each count of the roles to three, such as the five persistent specialist roles in the introduction.
  - Section 3: place the verifier runner outside the Developer's microVM write boundary.
  - Sections 6.5 and 10: make the succession walkthrough S8 and the scenario Q5 replace the Developer while the Technical Reviewer is mid-turn, not the Coder while the Planner is mid-turn.
  - Section 9: summarize and link the decision record added to the companion.
  - Section 12: give an environment three role bindings. Define Developer, and separate the role from the developer's laptop, command-line tools and SSH key, which the design also names.
  - Role keys and examples throughout: change `coder` to `developer`.
- [x] In the control-plane design's [decision companion](../../architecture/workstation/1-control-plane.decisions.md), add a decision record for three role bindings per environment and the role keys of section 1.
- [x] List that record, WCP-010, with the control plane's accepted records wherever a document lists them: the [workstation architecture index](../../architecture/workstation/index.md), the workstation design's open choice D6, the control-plane roadmap's design baseline and the sandbox roadmap's table of short names.
- [x] In the [sandbox design](../../architecture/workstation/2-sandbox.md) and the [agent schedule design](../../architecture/agent-schedule/index.md) with its [page on the agent sandbox](../../architecture/agent-schedule/3-agent-sandbox.md), rename the roles, and change their counts to three.
- [x] In the [evidence archive design](../../architecture/engineering-evidence-archive.md):
  - Section 1.1: keep the attribution of who designed and reviewed it, and give the handoff rule beside it to the Developer who opens the implementation schedules.
  - Sections 3.1, 6.6, 11 (Q7) and 13: rename the roles, and route the design to that Developer.
- [x] In the issue data model's [page on the workflow before and after](../../architecture/issue-data-model/7-the-workflow-before-and-after.md), name the Developer where its prose names the planner.

## 5. Edits to the roadmaps and the workstation kit

Each roadmap renames the roles, and changes these passages:

- [x] In the [workstation roadmap](../../roadmaps/agentic-developer-workstation.md):
  - Change the goal of five persistent roles, the first-wave gate, and scenario S2 with its walkthrough to three role bindings, with the fourth host and the shared host qualified as section 2 sets out.
  - Rewrite section 7, "Planner handoff and cross-epic contracts," to say how the design schedule's Developer opens the implementation schedules. The section has no explicit anchor: give it one with its old target, `7-planner-handoff-and-cross-epic-contracts`, which the workstation sandbox roadmap and a review record link.
- [x] In the [workstation sandbox roadmap](../../roadmaps/workstation-sandbox.md), rewrite section 9, "Planner handoff," the same way, and keep its anchor `planner-handoff`, which two of its own links use.
- [x] In the [control-plane roadmap](../../roadmaps/workstation-control-plane.md), make the first wave's demonstration and work item B1 need three role bindings, not five. In the row for scenario Q5, change four sibling roles to two.
- [x] In the [evidence archive roadmap](../../roadmaps/engineering-evidence-archive.md), rewrite section 4, "Planner inputs and Owner choices," for the design schedule's Developer, and keep its anchor `planner-inputs-and-owner-choices`.
- [x] In the [workstation kit's README](../../../kits/workstation/README.md), rename the roles, and change the count of five roles that the workspace's tasks attach. The README also says New-CodeWorkspace writes the workspace file from the schedule's role hosts. Check on the branch `feature/sandboxed-workstation` whether the prototype's code fixes its roles or takes them from that input, and make the README match the code.

## 6. What keeps the old names

The search in section 8 skips these:

- History: plans, review records, sources, the incidents recorded in the [agent rules](../../guides/agent-rules.md), and the decision records already written, including those in the designs' decision companions. An index entry that says what such a record holds stays with it, such as the documentation index's entry for the role-context review. A reading of the companions on 2026-12-18 found only dated attributions of the old roles, and no decision on the five-role set. The source manifest of the 2026-11-19 rewrite names the removed pages and stays as a record.
- Statements of who designed or reviewed a document under the old roles, such as the role assignments of a design or a roadmap. Renaming them would restate assignments that the Owner made under the old roles.
- Explicit anchors that carry the old names, because links target them.
- "Coder code-server," the name of a product.
- Reviewer and auditor as common nouns, or as short forms after a role's full name, such as "Reviewers" in the Go standard's rule on doc comments and "the auditor" in agent operation. The `reviewer` field of a review comment's origin block names the host, and keeps its name.
- The workstation kit's README where it describes the prototype's code, which names five roles. The README lists that code among the prototype's corrections.

## 7. Small fixes left open by the reviews of #616

The Owner kept all three when approving this plan on 2026-12-19:

- [x] In the [show-review-findings skill](../../../Home/common/.config/agents/skills/show-review-findings/SKILL.md), make the evidence step ask for what the review comment template asks for: the reviewed revision and what the review checked, the source of a broken rule, and, for a recheck, the disposition and the evidence on the corrected revision.
- [x] In the [CI workflow](../../../.github/workflows/ci.yaml), make the comment on the job names also name the [PR script template](../../guides/pr-script-template.md) and the control-plane design, which list the checks, so that renaming a job updates all three.
- [x] In the [get-schedule-status skill](../../../Home/common/.config/agents/skills/get-schedule-status/SKILL.md), link the handbook pages on GitHub, as the other skills do. Its relative links work only inside the repository.

## 8. Verification

The change is complete when each of these holds:

- [ ] `make check` passes. The PR records its reviewed head, the passing CI on that head, and the Technical Reviewer's and the Standards Auditor's verdicts on it.
- [x] A search of `docs` outside plans, review records and decision records, and of the README, the shared skills and the workstation kit, finds nothing that section 6 doesn't keep. Search for these terms and judge each hit:
  - Designer, Planner and Coder, and the role values `designer`, `planner` and `coder`, apart from `designer hat`;
  - Reviewer, apart from Technical Reviewer and the role key `reviewer`;
  - Auditor, Standards auditor and Compliance auditor, apart from Standards Auditor and the role key `auditor`;
  - Every `five`, and `four sibling`;
  - `start-design-schedule`.
- [x] Following each link to a removed page or a changed heading reaches its target. No check follows links, so the Developer follows them by hand.
- [ ] After merge and deploy, open-design-schedule and open-implementation-schedule open in a fresh session on each of the four hosts, start-design-schedule loads on none of them, and the results go on the PR.
- [ ] After merge, the Developer revises each open issue that describes five roles, to describe three. A search of open issues on 2026-12-18 found #517, #519, #526, #551, #560, #561, #562, #563, #564, #565, #617, #645, #657 and #665.
