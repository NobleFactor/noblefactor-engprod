---
title: "Project and collection decisions"
status: approved
updated: 2026-12-24
---

# Project and collection decisions

[Design](3-collections.md) · [Preserved source](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-3-collections.md.txt)

The [decision-record standard](../../standards/documentation.md#decision-records) governs these footers. Unknown attribution and dates remain null; combined approval dates stay in their source evidence. Recording time identifies this revision.

<a id="collection-001"></a>

## 1. Use four project kinds

Each team or user account has Triage, Backlog, Schedule and Scenario projects. A Schedule or Scenario is an option and associated issue within its project.

**Alternative:** Create one project per Schedule or Scenario.

**Reason:** Shared project structure provides consistent views and fields without giving every collection separate configuration.

**Consequence:** Collection identity and membership must be represented explicitly by the issue and option.

```yaml
id: "COLLECTION-001"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="collection-002"></a>

## 2. Give each collection its own issue

The Schedule issue owns its outcome, completion criteria, amendments and accountable assignee. The Scenario issue owns its end-user goal and walkthrough.

**Alternative:** Put those records in a project README or use the collection issue as a product parent.

**Reason:** A project serves several collections. A collection needs stable identity and its own reviewable record without changing the product hierarchy.

**Consequence:** The collection issue has no parent or Step/Beat. Its work joins through the collection field rather than sub-issue links.

```yaml
id: "COLLECTION-002"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="collection-003"></a>

## 3. Preserve order without confusing identity

Schedule Steps are consecutive, including closed work. Insertion, removal or movement renumbers later steps. Dependencies are issue links, not references to changing Step numbers.

Scenario Beat identifies the walkthrough step that found a gap; several findings can share it.

**Reason:** Execution order changes while issue identity and the discovery point remain meaningful.

**Consequence:** Commands must update order and position consistently. View row numbers are never stable Step or Beat identifiers.

```yaml
id: "COLLECTION-003"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="collection-004"></a>

## 4. Keep project access distinct from commitment authority

Team members can edit the team's projects, but a committed Schedule takes new work only through its Owner's recorded amendment.

**Reason:** GitHub write access supports routine work; it does not express agreement to change a promised outcome.

**Consequence:** Tooling must preserve both the project-row change and the amendment record. Row status alone does not establish completion.

```yaml
id: "COLLECTION-004"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="collection-005"></a>

## 5. Keep templates consistent without replacing execution data

Reconcile shared fields, views, README and copy descriptions while retaining each project's rows, collection options and iterations.

**Reason:** Teams need consistent tools without losing their own work.

**Consequence:** Configuration changes preserve resource IDs and report unsupported manual view changes. The [model command design](6-the-asset-and-its-sync.md) owns reconciliation details.

```yaml
id: "COLLECTION-005"
status: accepted
supersedes: []
proposed_by: null
approved_by: null
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="collection-006"></a>

## 6. Keep a Schedule's exit criteria apart from its evidence

A Schedule's exit criteria say when it's finished, and its evidence shows that it meets each one. Its issue keeps the two apart, in the sections Exit criteria and Evidence of completion.

Scope: the Schedule issues of both accounts. Section 6 of the [issue standards](../../issue-standards.md#evidence-of-completion) holds the rule, and the Schedule form and star's help ask for each section by it. This replaces one part of a ruling of 2026-11-02: that a Schedule's exit criteria are its evidence of completion. The rest of that ruling stands: every issue states its evidence of completion, except a Scenario, as the Owner ruled on 2026-11-04.

**Reason:** The Schedule form and the [Schedule template](../../templates/schedule.md#exit-criteria) give each its own section. Someone who followed the earlier ruling would copy the criteria into the evidence section and offer no proof. `star github schedule close` looks at the boxes of the criteria, and at no proof.

**Alternatives:** Keeping the earlier ruling leaves two sections that ask for the same thing. The draft plan of 2026-11-15 for #572 merged the sections. star opens a Schedule with a flag for each section and refuses a flag that fills none, so a merged section needs a change to the command.

**Consequence:** Whoever opens a Schedule says ahead of time what proves each criterion. The comment that `close` writes lists the steps by the pull requests that merged, so the proof of any other criterion comes from a person, for the Owner's completion review. An open Schedule keeps its body. `close` still reads the boxes from Evidence of completion when a Schedule has no Exit criteria section ([section 8](8-the-schedule-commands.md#closing-a-schedule-close)).

Evidence: on 2026-12-24, in the Technical Reviewer's session, the Owner approved this change to the issue standards. A comment on [#572](https://github.com/NobleFactor/noblefactor-engprod/issues/572) says so. On 2026-11-17 the [plan for #581](../../plans/doc/581-schedule-command-consumers.md), question 4, already had the Schedule template keep the two sections apart, because the forms own their sections. The earlier ruling has no decision record. [#454](https://github.com/NobleFactor/noblefactor-engprod/pull/454) wrote its part on Schedules into the issue standards, `for a Schedule issue that is its exit criteria`, and the [preserved standards](../../engineering/review/sources/rewrite-2026-11-19/issue-standards.md.txt) keep that on line 284. The [preserved section 3](../../engineering/review/sources/rewrite-2026-11-19/issue-data-model-3-collections.md.txt) has the same rule on line 136.

```yaml
id: "COLLECTION-006"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24T16:59:37Z"
recorded_at: "2026-12-24T23:06:28Z"
```
