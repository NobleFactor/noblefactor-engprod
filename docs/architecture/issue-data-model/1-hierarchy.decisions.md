---
title: "Issue hierarchy decisions"
status: approved
updated: 2026-12-24
---

# Issue hierarchy decisions

[Design](1-hierarchy.md) · [Preserved source](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-1-hierarchy.md.txt)

The [decision-record standard](../../standards/documentation.md#decision-records) governs these footers. Unknown attribution and dates remain null; combined approval dates stay in their source evidence. Recording time identifies this revision.

<a id="hierarchy-001"></a>

## 1. Separate work breakdown from collections

Use Epic → Feature → Task or Bug for product and engineering work. Keep Schedule and Scenario as parentless collection types.

**Reason:** Parent links explain what work belongs together; collection rows explain execution order or a testing walk. A Scenario can exercise several Features without changing their parents.

**Alternative:** Make Schedules or Scenarios parents in the product tree.

**Consequence:** Collection membership and Scenario origin need their own records. A work item's Feature parent remains meaningful after the item changes projects.

```yaml
id: "HIERARCHY-001"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="hierarchy-002"></a>

## 2. Classify at intake without losing discoveries

Allow unclassified work in Triage and findings in their originating Scenario. Require full classification before committing a finding to a Schedule.

**Reason:** Defects and gaps can be recorded before their correct Feature is known. The team still needs a clear boundary for executable work.

**Alternative:** Require every external report or exploratory finding to arrive fully classified.

**Consequence:** Validation must distinguish the intake exception from completed classification and apply the Scenario sweep exceptions explicitly.

```yaml
id: "HIERARCHY-002"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="hierarchy-003"></a>

## 3. Keep one managed project membership

This earlier rule is superseded by [HIERARCHY-006](#6-allow-triage-beside-one-home).

An issue belongs to at most one managed project across its account and one Schedule or Scenario. A move transfers membership and records the destination's fields.

**Reason:** The same issue must not appear committed in two places.

**Alternative:** Retain active rows in both discovery and delivery projects.

**Consequence:** Preserve Scenario origin outside active membership. Partial GitHub writes require explicit command failure handling; one user operation is not an atomic API transaction.

```yaml
id: "HIERARCHY-003"
status: superseded
supersedes: []
superseded_by: ["HIERARCHY-006"]
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T16:19:16Z"
```

<a id="hierarchy-004"></a>

## 4. Close Features after independent checks

This earlier gate is superseded by [HIERARCHY-007](#7-review-the-features-actual-deliverables).

Finishing child Tasks and Bugs is necessary but insufficient for Feature closure. Require an agent compliance audit, agent code review and team-lead sign-off.

**Reason:** Child closure alone does not establish the Feature's quality or compliance.

**Alternative:** Close a Feature automatically when its last child closes.

**Consequence:** Tooling must not be assumed to enforce the extra gate without evidence. The rewrite's later methodology/tooling scan must check that relationship.

```yaml
id: "HIERARCHY-004"
status: superseded
supersedes: []
superseded_by: ["HIERARCHY-007"]
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-22T02:17:54.778689+00:00"
```

<a id="5-preserve-conflicting-collection-evidence"></a>

<a id="hierarchy-005"></a>

## 5. Report an issue with more than one home, and let triage choose

When an issue has more than one home among Backlog, Schedule and Scenario, the daily sweep adds it to its team's Triage project, and names each home in a comment on the issue. An issue in Triage already gets that comment too, once for the same homes. The sweep takes the issue off none of them. Triage decides which one the issue keeps.

**Reason:** Each home can hold what no other record does. A Schedule row is work that the Owner committed to, and a Scenario row says at which step of a walk somebody found the issue. Nothing on GitHub says which of them is the mistake, so a command that chose could drop a commitment without a word.

**Alternative:** The sweep could keep the Schedule row and take the issue off the rest. That's wrong when the Schedule row is the mistake, and nobody would have decided it.

**Consequence:** The issue stays in each home until triage decides. Then a [move](10-the-issue-commands.md#moving-an-issue-move) to the home that it keeps takes it off the others. The command leaves out one case, an issue that stays on its Schedule, and row 83 of [#746's plan](../../plans/feature/746-lock-step.md#4-the-design-is-right-the-code-changes) covers it.

**Evidence:** The Owner accepted this on 2026-12-24. The sweep already worked this way, except that an issue in Triage already got no comment. `tests/Test-StarGitHub-1` checks it. That day, no open issue in either account had more than one home.

```yaml
id: "HIERARCHY-005"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-25T04:48:08Z"
```

<a id="hierarchy-006"></a>

## 6. Allow Triage beside one home

An issue has one home at most among Backlog, Schedule and Scenario, and may also have a temporary Triage row while a fault needs a decision. The [issue standard](../../issue-standards.md#placement) owns the rule.

**Context and reasons:** A fault discovered after scheduling should remain visible to triage without erasing the issue's placement or approved commitment. The sweep can flag it while preserving work already underway.

**Alternative:** Count Triage in the one-project limit and require removing the home when a fault is found. That disrupts the commitment before triage has decided the correction.

**Consequences:** Multiple homes remain invalid. The sweep adds a Triage row and reports the fault without removing rows or choosing the repair. Triage removes its temporary row after deciding the correction. An explicit move changes placement under the issue-command contract. [HIERARCHY-005](#hierarchy-005) says who decides when an issue has more than one home.

**Evidence:** David Noble approved this disposition on 2026-11-20 after review finding R01. The [execution plan](../../plans/doc/581-schedule-command-consumers.md#722-approved-review-dispositions) records the approval and implementation scope; the [review register](../../engineering/review/rewrite-review.md#18-approved-dispositions-and-corrections) links the finding.

```yaml
id: "HIERARCHY-006"
status: accepted
supersedes: ["HIERARCHY-003"]
proposed_by: Codex
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-20"
recorded_at: "2026-11-20T16:19:16Z"
```

<a id="hierarchy-007"></a>

## 7. Review the Feature's actual deliverables

A Feature closes after its child Tasks and Bugs finish, an agent compliance audit and independent technical review cover its deliverables, and the team lead signs off. Review code when the Feature delivers code. A design enabler instead supplies design, architecture decisions, and a roadmap; its closure does not require implementation of the future subsystem.

The former code-only wording excluded legitimate design work from the closure gate. Generalizing the reviewed assets preserves the independent checks and sign-off required by HIERARCHY-004. Closing children automatically remains insufficient. Tool enforcement must be verified separately.

David Noble required audited, reviewed, approved, and merged deliverables and adopted enabler-feature vocabulary. [Messages 27 and 35](../../engineering/review/sources/role-context-2026-11-20/owner-direction.txt) preserve those directions. The [issue standard](../../issue-standards.md#the-types) owns the current gate; [HANDBOOK-066](../../engineering/review/decisions.md#handbook-066) records the vocabulary.

```yaml
id: "HIERARCHY-007"
status: accepted
supersedes: ["HIERARCHY-004"]
proposed_by: David Noble
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-21T00:00:38.496-08:00"
recorded_at: "2026-11-22T02:17:54.778689+00:00"
```
