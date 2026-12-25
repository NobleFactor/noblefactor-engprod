---
title: "Issue attribute decisions"
status: approved
updated: 2026-12-24
---

# Issue attribute decisions

[Design](2-attributes.md) · [Preserved source](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-2-attributes.md.txt)

The [decision-record standard](../../standards/documentation.md#decision-records) governs these footers. Unknown attribution and dates remain null; combined approval dates stay in their source evidence. Recording time identifies this revision.

<a id="attribute-001"></a>

## 1. Store attributes on issues

Use native issue fields in organizations and per-repository labels for the user-account representation. Collection coordinates stay in project fields.

**Reason:** Priority, Area and Severity must survive a move between projects. Step and Beat have meaning only within their collection.

**Alternative:** Represent all metadata as project fields.

**Consequence:** Model application must preserve native field and option identities. The label fallback needs explicit single-value validation and has no equivalent date value.

```yaml
id: "ATTRIBUTE-001"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="attribute-002"></a>

## 2. Distinguish harm from ordering

Severity measures Bug impact. Other typed issues have N/A. Priority determines when to act, and triage sets it.

**Reason:** A planned Task has no defect impact of its own. A Scenario can reveal work without changing that work's Priority automatically.

**Alternative:** Use Severity as a general importance score.

**Consequence:** Filing and workflows supply a Bug's Medium default; triage corrects it to match the harm. Untyped intake gets no Severity until classification.

```yaml
id: "ATTRIBUTE-002"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="attribute-003"></a>

## 3. Classify each issue's own Area

Require Product or Engineering on every issue and assess its own work rather than inherit its parent's Area.

**Reason:** Engineering work, such as a CI fix, can support a Product Feature.

**Consequence:** Filing, triage and the sweep need explicit missing-Area handling. The product/engineering definitions and containment constraints remain authoritative in the issue standard.

```yaml
id: "ATTRIBUTE-003"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="attribute-004"></a>

## 4. Explain closure explicitly

Use Resolution Declined, Duplicate or Invalid for closed work that was not done, with GitHub's completed state reason.

**Alternative:** Use GitHub's `not_planned` reason or unrelated duplicate, invalid and wontfix labels.

**Reason:** One shared representation supports both account models and distinguishes delivery from non-delivery.

**Consequence:** Open issues must have no Resolution, and normal completion has none. Reopening and validation must maintain that invariant.

```yaml
id: "ATTRIBUTE-004"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="attribute-005"></a>

## 5. Diagnose without silently repairing policy

The sweep reports violations and returns affected work to Triage, with the Scenario exceptions in the design.

**Reason:** Triage owns the disposition and correction. Automation must not silently decide classification or remove a commitment.

**Consequence:** Diagnostic, routing and corrective behavior need separate evidence; documentation of the contract is not implementation evidence.

```yaml
id: "ATTRIBUTE-005"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="attribute-006"></a>

## 6. Require a Priority on a Backlog, and nowhere else

Every issue on a Backlog has a Priority. On a Schedule, a Priority is optional.

**Reason:** A Backlog sorts by Priority, and the team takes the highest first. On a Schedule, the step order already says what comes next.

**Alternatives:** Requiring one everywhere asks for a value that nothing uses on a Schedule. Requiring none leaves a Backlog without an order.

**Consequence:** Triage sets a Priority on what it sends to a Backlog. The commands that place an issue there and the daily sweep have to check for one.

**Evidence:** The Owner ruled on 2026-12-24, on row 13 of the list in [#746's plan](../../plans/feature/746-lock-step.md#row-13). That day, 4 of the 44 open issues on the two accounts' Backlogs had no Priority, and 88 of 168 on NobleFactor's Schedules.

```yaml
id: "ATTRIBUTE-006"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-24T23:51:20Z"
```

<a id="attribute-007"></a>

## 7. Let the daily sweep take closed issues off Triage

The daily sweep takes each closed issue off its team's Triage project. It leaves every open issue there, even one whose fault somebody has fixed.

**Reason:** Triage holds what waits for a decision, and a closed issue waits for none. `star github issue close` takes it off, but GitHub's own page and a merged pull request close an issue and leave its row.

**Alternatives:** Leaving it to people, as before, had left 97 closed issues among the 198 in `Triage: engprod`. A project's built-in workflow could do it, but these projects have none, so that only `star` changes them.

**Consequence:** An issue that somebody reopens on GitHub's page has no row until the next sweep, which adds it to Triage again. The public log also says how many the sweep took off ([ACCESS-012](4-storage-and-reach.decisions.md#access-012)).

**Evidence:** The Owner ruled on 2026-12-24, on row 18 of the list in [#746's plan](../../plans/feature/746-lock-step.md#row-18). `tests/Test-StarGitHub-1` and `tests/Test-TriageSweep` check it.

```yaml
id: "ATTRIBUTE-007"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-25T01:06:23Z"
```

<a id="attribute-008"></a>

## 8. Make a Priority and an evidence section optional on epics and features

An epic or a feature on a Backlog needs no Priority, and its body needs no Evidence of completion section. A task or a bug still needs both. This narrows [ATTRIBUTE-006](#attribute-006), which asked for a Priority on everything on a Backlog. It also narrows the ruling of 2026-11-04 that every issue except a Scenario states its evidence, which [COLLECTION-006](3-collections.decisions.md#collection-006) repeats.

**Reason:** An epic or a feature groups work, and nobody works on it directly. The Backlog's priority view shows tasks and bugs alone, so a Priority on the others orders nothing. An epic or a feature is ready to close once all its children have closed ([ISSUE-004](10-the-issue-commands.decisions.md#issue-004)), and the same [completion gates](1-hierarchy.md#4-completion) apply to each. So a section that says when this one is complete adds little.

**Alternatives:** Writing both for every epic and feature takes 186 Priorities and 139 sections that nothing uses. Taking them off every project, as [#591](https://github.com/NobleFactor/noblefactor-engprod/issues/591) asked, hides what the team plans, and the daily sweep would bring them back.

**Consequence:** Once triage has classified an epic or a feature, it goes to the Backlog. It still closes with evidence of its own ([ISSUE-010](10-the-issue-commands.decisions.md#issue-010)). When one has a section with boxes, somebody ticks each box before it closes.

**Evidence:** The Owner ruled on 2026-12-24, on row 19 of the list in [#746's plan](../../plans/feature/746-lock-step.md#row-19). That day, 192 of NobleFactor's 199 open epics and features were only in Triage. Of the 192, 186 had no Priority and 139 had no such section.

```yaml
id: "ATTRIBUTE-008"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-25T01:34:32Z"
```
