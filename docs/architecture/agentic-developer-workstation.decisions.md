---
title: "Agentic developer workstation architecture decisions"
status: draft
created: 2026-11-19
updated: 2026-12-24
---

<a id="agentic-developer-workstation-decisions"></a>

# Agentic developer workstation architecture decisions

[System design](agentic-developer-workstation.md) · [Roadmap](../roadmaps/agentic-developer-workstation.md) · [Control-plane RFC](workstation/1-control-plane.md) · [Control-plane decisions](workstation/1-control-plane.decisions.md)

These architecture decision records (ADRs) use the [shared decision format](../standards/documentation.md#decision-records). WORKSTATION-001 to WORKSTATION-003 record the approved boundaries from the source plan. WORKSTATION-006 records shared agent assets, WORKSTATION-007 the one-off independent audit, WORKSTATION-008 the withdrawal of the storage-uniformity preference, WORKSTATION-009 environment role configuration, WORKSTATION-010 the telemetry collector's placement, WORKSTATION-011 language servers in the sandbox, WORKSTATION-012 the three role bindings in each environment, WORKSTATION-013 the opening of implementation schedules, WORKSTATION-014 design questions during implementation, WORKSTATION-015 the qualification of the four hosts in two environments, and WORKSTATION-016 the host that serves two roles in the second. The overall design remains Draft. WORKSTATION-004 and WORKSTATION-005 are proposals. D1–D8 remain open. These records keep the approval of a choice separate from its implementation and qualification.

Until 2026-12-24, these records had the IDs W1 to W16. Their numbers are the same, and links to the old IDs still work.

<a id="w1"></a>

<a id="workstation-001"></a>

## 1. Reach role sessions through editors

Developer devices connect to an editor backend inside SBX. A shell profile invokes the common guest-side launcher, which resolves the role binding and attaches to the native host.

Direct developer-device connections to agent hosts are outside this access contract. The editor path gives desktop and browser clients the same role entry point while keeping native endpoints private. Additional editor backends support independent connections where product limits require them.

The Owner explicitly set this access boundary on 2026-11-13, recorded in the [source plan's approval record](../plans/doc/521-workstation-design.md#owner-approval). The [host-driver boundary](agentic-developer-workstation.md#53-common-host-driver-contract) and [profile contract](agentic-developer-workstation.md#54-editor-instances-and-attachment-views) retain per-host qualification.

```yaml
id: WORKSTATION-001
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: '2026-11-13'
recorded_at: '2026-11-20T02:02:55Z'
```

<a id="w2"></a>

<a id="workstation-002"></a>

## 2. Let native servers manage their sessions

A selected Claude, Codex or OpenCode server can serve several assigned role sessions. Each session has a primary agent and optional delegated children. The native host owns its execution processes; the control plane owns server lifecycle and role bindings, while editors own attachment clients.

Starting a daemon for every view would tie presentation to execution and duplicate supervision. Reusing a native server keeps its internal process management with its provider. A shared-server fault can affect several roles, so stop/recovery controls must account for every assigned session.

The Owner approved showing this ownership during PR #544 review on 2026-11-13, as recorded in the [source plan](../plans/doc/521-workstation-design.md#owner-approval). [Host-driver qualification](agentic-developer-workstation.md#53-common-host-driver-contract) establishes actual capabilities for a pinned deployment.

```yaml
id: WORKSTATION-002
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: '2026-11-13'
recorded_at: '2026-11-20T02:02:55Z'
```

<a id="w3"></a>

<a id="workstation-003"></a>

## 3. Restore the original session before approving a successor

Routine recovery retains a role's native conversation identity. After a disaster exhausts restoration, an explicitly Owner-approved successor can become authoritative only after the original runtime and binding can no longer authorize actions.

Silently replacing a failed session would discard identity and can duplicate pending work. Restoring retained native state is the first path; evidence-based reconstruction is a separate path with explicit context gaps. Concurrent opens, lost replies and a returning old runtime must preserve one authoritative role.

The Owner approved replacement after exhausted restoration and identified accidental deletion as its driving scenario on 2026-11-13. The [source approval](../plans/doc/521-workstation-design.md#owner-approval), [recovery contract](agentic-developer-workstation.md#disaster-recovery-and-session-succession) and [S8 walkthrough](../roadmaps/agentic-developer-workstation.md#s8--disaster-recovery-after-loss-of-a-native-session) supply scope and acceptance evidence.

```yaml
id: WORKSTATION-003
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: '2026-11-13'
recorded_at: '2026-11-20T02:02:55Z'
```

<a id="w4"></a>

<a id="workstation-004"></a>

## 4. Keep the environment across PR and device lifetimes

Use one durable logical environment and one active SBX sandbox for each committed schedule. Give PR worktrees, assignments, editor connections and terminal views independent shorter lifetimes.

The proposal implements the Owner's schedule-centered continuity requirement. Per-PR or per-device sandboxes would discard useful contexts or create competing writable environments. A replacement runtime restores the same environment binding after the old runtime is reconciled or fenced.

The [source plan's goals and requirements](../plans/doc/521-workstation-design.md#goals) preserve the constraint. The [identity model](agentic-developer-workstation.md#52-identity-authority-and-lifetime) describes the proposed bindings. The design remains Draft; continuity from design to implementation schedules is [D1](#d1).

```yaml
id: WORKSTATION-004
status: proposed
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: '2026-11-22T06:33:18Z'
```

<a id="w5"></a>

<a id="workstation-005"></a>

## 5. Share the evidence archive outside schedule sandboxes

Place capture/retrieval services, provenance/catalog and retained originals outside individual schedule sandboxes. Roles use scoped APIs; a protected local spool retains evidence awaiting delivery.

Keeping the only evidence copy inside a disposable runtime would couple retention and cross-schedule retrieval to that runtime's lifetime. A shared service preserves an independent storage and authorization boundary. Its outage still requires bounded spooling, visible gaps and blocked evidence-dependent transitions.

The [source plan](../plans/doc/521-workstation-design.md#current-state) records shared placement and preferred PostgreSQL catalog and provenance. The [archive contract](agentic-developer-workstation.md#55-shared-evidence-archive-and-policy) preserves the proposal. The [archive design](engineering-evidence-archive.md) and its [decision records](engineering-evidence-archive.decisions.md) provide concrete proposals. Original-artifact layout and spool implementation remain [D4](#d4) until accepted.

```yaml
id: WORKSTATION-005
status: proposed
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: '2026-11-22T03:53:46Z'
```

<a id="d1"></a>

<a id="6-resolve-the-pre-schedule-runtime"></a>

<a id="6-resolve-continuity-from-design-to-implementation-schedules"></a>

## 6. Resolve continuity from design to implementation schedules

[Open question D1: Continuity between design and implementation schedules](agentic-developer-workstation.md#d1).

<a id="d2"></a>

<a id="7-select-the-editor-backend-and-connection-path"></a>

## 7. Select the editor backend and connection path

[Open question D2: Editor backend and connection path](agentic-developer-workstation.md#d2).

<a id="d3"></a>

<a id="8-qualify-host-behavior-and-identity-enforcement"></a>

## 8. Qualify host behavior and identity enforcement

[Open question D3: Host capabilities and identity enforcement](agentic-developer-workstation.md#d3).

<a id="d4"></a>

<a id="9-resolve-archive-storage-and-recovery-acknowledgments"></a>

## 9. Resolve archive storage and recovery acknowledgments

[Open question D4: Archive storage and recovery acknowledgments](agentic-developer-workstation.md#d4).

<a id="d5"></a>

<a id="10-qualify-placement-and-resource-budgets"></a>

## 10. Qualify placement and resource budgets

[Open question D5: Placement and resource budgets](agentic-developer-workstation.md#d5).

<a id="d6"></a>

<a id="11-define-the-devlore-lifecycle-interface"></a>

## 11. Define the DevLore lifecycle interface

[Open question D6: DevLore lifecycle interface](agentic-developer-workstation.md#d6).

<a id="w6"></a>

<a id="workstation-006"></a>

## 12. Share agent rules and skills through one folder

Every supported host, Antigravity (`agy`), Claude Code, Codex, and OpenCode, loads the shared rules and skills from `$HOME/.config/agents`, which writ deploys from noblefactor-engprod's `Home/common/.config/agents`. Links from each host's own rules and skills locations lead to it, as [Shared agent assets](agentic-developer-workstation.md#shared-agent-assets) lists.

The four hosts look for rules and skills in different folders, and no single folder is read by all four. Before this decision, the layer put its skills only in Claude Code's skills folder, which OpenCode also reads, and gave no host a rules file. Claude Code and Codex got their rules from the personal layer, and OpenCode borrowed Claude Code's. Antigravity, where the Reviewer and the Auditor run, got neither rules nor skills. The Owner named the four supported hosts on 2026-12-09: Antigravity (`agy`), Claude Code, Codex, and OpenCode. That adds Antigravity to the hosts that [WORKSTATION-002](#workstation-002) and the design's requirement R3 name.

The alternatives and why they were not chosen:

- A copy for each host. Four copies of every file drift apart.
- `$HOME/.agents/skills`, which Antigravity and OpenCode read for skills. Claude Code does not read it, it holds no rules, and the Owner wants one place for every shared asset.
- A setting that moves a host's whole folder, such as `CLAUDE_CONFIG_DIR` or `OPENCODE_CONFIG_DIR`. It moves the host's login and settings with it.
- A setting that adds a folder, such as Antigravity's `skills.json` or OpenCode's `skills` setting. Each host has a different setting, or none we confirmed, while links work for all four.

The layer carries one link for each host location, and each new skill adds a link in Claude Code's and Codex's skills folders. A hand-built test on 2026-12-09 showed all four hosts loading the shared skill, and three of them loading the shared rules. Codex's user rules file, `$HOME/.codex/AGENTS.md`, came from the personal layer on 2026-12-09, so Codex gets the shared rules only once one layer owns that file. [PR #709](https://github.com/NobleFactor/noblefactor-engprod/pull/709), of 2026-12-19, gives the base layer that file, as a link to the shared rules, which meets the condition. writ deploys each link as a link to the layer's own copy, so the hosts read the base layer's folder: a rule or skill that another layer adds reaches `$HOME/.config/agents` but not the hosts, until writ deploys a layer's link as the link itself. On Windows the links work only in a checkout with `core.symlinks` on. No `writ deploy` of this layout had run on 2026-12-09; the test's links led to `$HOME/.config/agents` directly.

```yaml
id: WORKSTATION-006
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-09'
recorded_at: '2026-12-20T04:27:14Z'
```

<a id="w7"></a>

<a id="workstation-007"></a>

## 13. Allow an approved one-off audit without replacing the assigned auditor

When the assigned auditor helped build a candidate or its independence is unknown, the Owner can authorize one audit by an eligible third model family independent of every builder. The assignment covers the identified candidate and does not create a second persistent environment and role binding. Preserve the assigned auditor's conversation and binding.

Several model families can contribute to one candidate, leaving its assigned auditor ineligible. A different model in the retained session was considered, but host support and observed model evidence still govern whether that works. Leaving every such request unresolved preserves independence but provides no assessment. The approved one-off path obtains an independent assessment without switching the retained session.

Record the Owner's request-specific approval, candidate and base, original binding reference, actual auditor and model, and result with the audit and introducing PR. If no eligible auditor is available, the audit remains unresolved. This decision does not waive independence, qualify a host, or authorize automatic agent creation.

[Audit flow](agentic-developer-workstation.md#compliance-audit-flow) defines the system interaction. The [handbook policy](../engineering/agent-operation.md#compliance-auditing) owns auditor authority. The [retained messages 19 and 20](../engineering/review/sources/role-context-2026-11-20/owner-direction.txt) preserve David Noble's acceptance of this proposal. This extends [environment role configuration](#environment-role-configuration-decision) and its audit routing while retaining its one-binding rule.

```yaml
id: WORKSTATION-007
status: accepted
supersedes: []
proposed_by: Codex
approved_by: David Noble
recorded_by: Codex
decided_at: '2026-11-20T19:40:10.105-08:00'
recorded_at: "2026-11-22T02:17:54.778689+00:00"
```

<a id="w8"></a>

<a id="workstation-008"></a>

## 14. Evaluate each evidence store by its requirements

The capture/outbox and central archive may use different storage engines. Choose according to integrity, performance, reliability, security and maintenance cost. Storage-engine uniformity has no independent priority in that evaluation. Technical suitability comes first: the Designer must challenge a preference that would compromise requirements and explain the evidence. Owner preferences guide choices among suitable alternatives when their tradeoffs are otherwise balanced.

The Owner explicitly withdrew the earlier preference on 2026-11-20 in the design conversation. His later clarification at 2026-11-22T03:47:34.884Z (2026-11-21 locally) establishes technical suitability before preferences; [retained message 38](../engineering/review/sources/role-context-2026-11-20/owner-direction.txt) gives its exact words, timestamp, and source. The acceptance date below records the original withdrawal; the clarification has its own dated source. This changes only that evaluation constraint. D4's storage, retention, authorization, receipt and recovery decisions remain unresolved; this record approves no engine, deployment or implementation. Retaining the former preference as a requirement would contradict the Owner's correction.

The [completed workstation plan](../plans/doc/521-workstation-design.md#open-questions) preserves the earlier direction as historical evidence. The [moved D4](agentic-developer-workstation.md#d4) and this record govern the current evaluation. Under the consolidation order at 2026-11-22T03:48:21.220Z in [retained message 39](../engineering/review/sources/role-context-2026-11-20/owner-direction.txt), this record was renamed from W6 to W8 to preserve the environment-role and one-off-audit records as numbered on that branch. In the integrated handbook, [shared assets](#workstation-006) retain their published W6 identifier and [environment role configuration](#environment-role-configuration-decision) is WORKSTATION-009. This changes only the former preference; it does not supersede the rest of D4's unresolved contract.

```yaml
id: WORKSTATION-008
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Codex
decided_at: '2026-11-20'
recorded_at: '2026-11-22T06:33:18Z'
```

<a id="w9"></a>

<a id="environment-role-configuration-decision"></a>

<a id="12-configure-environment-roles-under-shared-policy"></a>

<a id="workstation-009"></a>

## 15. Configure environment roles under shared policy

The [PR branch](https://github.com/NobleFactor/noblefactor-engprod/blob/ad37e0eef16b640c22a28c8986aaa2d1f6c1ebe6/docs/architecture/agentic-developer-workstation.decisions.md#w6) recorded this decision as W6 on November 20. The published handbook subsequently assigned [W6 to shared agent assets](#workstation-006). This merge carries the environment decision under W9, with its original approval and scope.

Give each environment a versioned role configuration: its Schedule, selected hosts and model settings, workspace, and shared resource references. The handbook owns the common requirements. The control plane retains the configuration and one authoritative native-session binding for each role within an environment, and uses DevLore for lifecycle management.

Keeping host choices in the environment configuration allows different assignments to use suitable models without changing role responsibilities. Treating a host choice as another role identity could create competing conversations. Desired settings and observed model and session state therefore remain distinct. Compatible configuration changes preserve the original session; replacement retains the existing Owner-approval requirement.

Audit requests run on demand or through an enabled trigger after successful pre-commit checks and reach the bound auditor. Shared policy governs required requests and activation of blocking checks. Independence is checked against the actual model families used to build the candidate. The check covers changed and potentially affected assets. External reviews and corrective verification are recorded on the PR introducing the change; reports produced before the PR exists stay outside Git until it is opened.

The Owner chose to record this boundary now rather than defer it, approving the focused design amendment on 2026-11-20. The [retained messages 14, 15 and 10](../engineering/review/sources/role-context-2026-11-20/owner-direction.txt) preserve the Owner's question, the proposed scope and David Noble's approval, in that order. [Environment configuration](agentic-developer-workstation.md#environment-role-configuration) and [audit flow](agentic-developer-workstation.md#compliance-audit-flow) describe the intended system. [Developer control (#517)](https://github.com/NobleFactor/noblefactor-engprod/issues/517) owns configuration planning and durable bindings, using [Agent hosts (#459)](https://github.com/NobleFactor/noblefactor-engprod/issues/459) for native-host application. [Continuous compliance (#519)](https://github.com/NobleFactor/noblefactor-engprod/issues/519) owns audit routing, trigger wiring, and the exact-candidate commit check. The [handbook policy](../engineering/agent-operation.md#compliance-auditing) defines the requirements; those open Features require separate implementation plans.

```yaml
id: WORKSTATION-009
status: accepted
supersedes: []
proposed_by: Codex
approved_by: David Noble
recorded_by: Codex
decided_at: '2026-11-20T16:35:21.678-08:00'
recorded_at: '2026-12-15T22:31:15Z'
```

<a id="w10"></a>

<a id="workstation-010"></a>

## 16. Collect agent telemetry on a logging host that the control plane names

Every agent session sends its telemetry over OTLP to one collector on `dockerhost-us-wa.local`, the Minisforum that runs the Owner's centralized logging. The control plane holds the collector's location as configuration. Grafana runs on the same device with hot and warm storage, and the device is the workstation's integration test bed.

The Owner made these choices on 2026-12-19, the day the Owner found that the four-host check of [#690](https://github.com/NobleFactor/noblefactor-engprod/issues/690) had passed although Claude Code's and Codex's rules came from the personal layer. Records of each session show what each agent loads and uses, and supply the pilot's measures, each agent's context on every turn among them.

The Owner chose the device that already runs centralized logging, and weighed no alternatives.

Because the location is configuration, the collector can move without a change to the agent hosts' setup. Antigravity has no built-in OTLP export, so its sessions need another source of the same evidence. [D7](agentic-developer-workstation.md#d7) holds the open questions, and [Workstation telemetry design (#707)](https://github.com/NobleFactor/noblefactor-engprod/issues/707) owns them.

```yaml
id: WORKSTATION-010
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-19'
recorded_at: '2026-12-19T22:03:55Z'
```

<a id="w11"></a>

<a id="workstation-011"></a>

## 17. Run language servers in the sandbox, reached through editor extensions and agent plugins

Language servers run inside the disposable sandbox, with the editor backend and the agents. The editor reaches them through its extensions, and each agent through its host's plugin interface. A logical language service doesn't mean that every client shares one process, and each pinned host and plugin path needs qualification.

The Owner added language servers to the architecture on 2026-12-17, and slide 5 of the [funder briefing](../workstation-funder-briefing.pptx) shows them inside the sandbox. This record carries that addition into the design. Language processors, language servers among them, are tools, so every agent in a role must use the same ones from the same source.

No record of the addition names an alternative.

[D8](agentic-developer-workstation.md#d8) holds the open questions, and [Workstation language processor design (#708)](https://github.com/NobleFactor/noblefactor-engprod/issues/708) owns them.

```yaml
id: WORKSTATION-011
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-17'
recorded_at: '2026-12-19T22:03:55Z'
```

<a id="d7"></a>

## 18. Design agent telemetry

[Open question D7: Agent telemetry](agentic-developer-workstation.md#d7).

<a id="d8"></a>

## 19. Specify the language processors

[Open question D8: Language processors](agentic-developer-workstation.md#d8).

<a id="w12"></a>

<a id="workstation-012"></a>

## 20. Bind three roles in each environment, with one Developer for each schedule

Each schedule's environment binds three roles: the Developer, the Technical Reviewer and the Standards Auditor. A schedule has one Developer, which wears the designer hat on a design schedule and the implementer hat on an implementation schedule. The Developer can run helpers, such as subagents, under its own session. A helper gets no role binding, so the environment keeps the one binding for each role that [WORKSTATION-009](#environment-role-configuration-decision) sets.

On 2026-12-16 the Owner ruled that the five agent roles become three, and on 2026-12-18 that a schedule has one Developer. [HANDBOOK-069](../engineering/review/decisions.md#handbook-069) records the change and the Owner's reason for retiring the Planner: a plan isn't complete until its work is complete, so the Developer who does the work keeps the plan. The control plane gives each environment the same three bindings, keyed `developer`, `reviewer` and `auditor`, in [WCP-010](workstation/1-control-plane.decisions.md#10-give-each-environment-three-role-bindings-keyed-developer-reviewer-and-auditor).

The technical review of the [plan for #698](../plans/doc/698-three-roles.md) found that this design binds one session to each role in an environment, so nothing would tell two Developers on one schedule apart. It offered two remedies: tell several Developers apart in session names, handoff addresses and bindings, or allow one Developer for each schedule. The Owner chose one Developer, which leaves the bindings of WORKSTATION-009 and the session names unchanged. The Owner's ruling names no alternative to the three roles themselves.

The design's [role table](agentic-developer-workstation.md#41-persistent-specialists), its profiles and its requirement R3 name the three roles. A helper stays under its Developer's session and adds no role.

```yaml
id: WORKSTATION-012
status: accepted
supersedes: []
proposed_by: David Noble and Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-18'
recorded_at: '2026-12-20T19:13:48Z'
```

<a id="w13"></a>

<a id="workstation-013"></a>

## 21. Have the design schedule's Developer open the implementation schedules

As the last step of a design, the design schedule's Developer proposes the implementation schedules and their issues from the roadmap. Once the Owner approves, it opens them with the `open-implementation-schedule` skill and hands each schedule to its own Developer, which plans that schedule's issues.

Before the change, the Planner turned a finished design into implementation issues, plans and schedules, and stayed on as a planning consultant. The technical review of the [plan for #698](../plans/doc/698-three-roles.md) found that retiring the Planner left no one to do that job. On 2026-12-18 the Owner gave it to the design schedule's Developer and added the skill to the change. Each implementation schedule's Developer plans its own issues, because the Developer who does the work keeps its plan ([HANDBOOK-069](../engineering/review/decisions.md#handbook-069)).

Neither the review nor the ruling names an alternative.

[Implementation schedules](../engineering/work-organization.md#implementation-schedules) in the handbook holds the rule, and the design's [design and planning workflow](agentic-developer-workstation.md#43-move-from-designer-to-planner) applies it. [D1](agentic-developer-workstation.md#d1) stays open: it asks how runtime references and evidence carry into the implementation schedules, not who opens them.

```yaml
id: WORKSTATION-013
status: accepted
supersedes: []
proposed_by: David Noble
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-18'
recorded_at: '2026-12-20T19:13:48Z'
```

<a id="w14"></a>

<a id="workstation-014"></a>

## 22. Take a design question found during implementation to the Owner

A Developer who finds the design wrong during implementation stops work on the issue and takes the question to the Owner. If the design must change, a Developer makes the change with the designer hat: on the design's own schedule while that schedule is open, otherwise on a design schedule the Owner opens. The design change's issue blocks the implementation issue until the change merges.

A schedule's class gives its Developer one hat, so an implementation schedule has no designer of its own to answer a design question. The technical review of the [plan for #698](../plans/doc/698-three-roles.md) found that this design didn't say whether such a Developer changes the design itself or sends the question back to a design schedule. Claude Code proposed this rule in the plan, and the Owner approved the plan on 2026-12-19.

The other choice the review named was for the implementation schedule's Developer to change the design itself. Claude Code rejected it because that Developer would wear the designer hat on an implementation schedule, against the class rule of [WORKSTATION-012](#workstation-012), and would change the design before the Owner had seen the question.

[Design questions during implementation](../engineering/work-organization.md#design-questions-during-implementation) in the handbook holds the rule, and the design's [scheduled work](agentic-developer-workstation.md#design-questions-during-implementation) applies it. [HANDBOOK-069](../engineering/review/decisions.md#handbook-069) records it with the three roles.

```yaml
id: WORKSTATION-014
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-19'
recorded_at: '2026-12-20T19:13:48Z'
```

<a id="w15"></a>

<a id="workstation-015"></a>

## 23. Qualify the four hosts with three roles in two schedules' environments

The workstation qualifies all four hosts with the three roles in two schedules' environments. One schedule's environment binds the three roles to three hosts, and a second schedule's environment binds a role to the fourth host.

Requirement R3 asks for three roles on four hosts, and an environment binds each role once ([WORKSTATION-012](#workstation-012)), so one environment uses at most three hosts at a time. The technical review of the [plan for #698](../plans/doc/698-three-roles.md) found that one environment could no longer meet the qualification, which asked for five roles in one environment. Claude Code proposed the two environments in the plan, and the Owner approved the plan on 2026-12-19.

The rejected alternative is moving a role to the fourth host within one environment, through session succession. The design's [environment role configuration](agentic-developer-workstation.md#environment-role-configuration) lets a role change host within an environment only that way, and [WORKSTATION-003](#workstation-003) allows a successor only after a disaster exhausts the original session's restoration and the Owner approves the successor. The review also named a second Developer on the schedule, which WORKSTATION-012 rules out.

The design's [quality requirements](agentic-developer-workstation.md#10-quality-and-acceptance) set the qualification, and the [roadmap](../roadmaps/agentic-developer-workstation.md) plans it in its first wave. [HANDBOOK-069](../engineering/review/decisions.md#handbook-069) records the three roles.

```yaml
id: WORKSTATION-015
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-19'
recorded_at: '2026-12-20T19:13:48Z'
```

<a id="w16"></a>

<a id="workstation-016"></a>

## 24. Run two of the second environment's roles on one host

The second schedule's environment of [WORKSTATION-015](#workstation-015) runs two of its roles on one host, so that qualification shows that roles sharing a host server keep separate contexts. A user picks any host and model for any role, as the environment's [role configuration](agentic-developer-workstation.md#environment-role-configuration) allows, so this record names neither the shared host nor the two roles on it.

The design's quality requirements ask qualification to demonstrate shared-server context separation, and five more passages require it: the design's host table and its open choice D3, and the roadmap's scenario S2, its host capability matrix and its D3 row. WORKSTATION-015's first environment binds its three roles to three hosts, and WORKSTATION-015 says only that the second binds a role to the fourth host, so no environment that qualification requires had to put two roles on one host. The qualification that WORKSTATION-015 replaced, five roles on four hosts in one environment, always did. Claude Code found the gap while carrying WORKSTATION-015 into the design, the technical review of pull request #715 reached the same conclusion, and the Owner ruled on 2026-12-20 that the second environment runs two of its roles on one host.

The alternative put to the Owner was to leave the environments as WORKSTATION-015 has them and take the demonstration out of those six passages. Then no environment that qualification requires would put two roles on any host, and qualification would show a shared server on no host.

One shared host shows a shared server on that host alone, as five roles on four hosts did. The design's host table asks for the demonstration on Codex, and the roadmap's capability matrix asks for it on each of the four hosts. The roadmap records each capability as demonstrated, documented but untested, unsupported or inconclusive, and open choice [D3](agentic-developer-workstation.md#d3) owns the capability matrix. The design's [quality requirements](agentic-developer-workstation.md#10-quality-and-acceptance) set the qualification, and [HANDBOOK-069](../engineering/review/decisions.md#handbook-069) records the three roles.

```yaml
id: WORKSTATION-016
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: '2026-12-20'
recorded_at: '2026-12-20T21:40:24Z'
```
