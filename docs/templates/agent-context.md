---
title: "Agent assignment context"
status: draft
created: 2026-11-21
updated: 2026-12-24
---

# Agent assignment context

[Up: Work templates](index.md)

Use the [shared context contract](../engineering/agents/context.md). Fill this record from the assignment, source revisions, and actual grants. It describes context; it is not executable host configuration or a grant.

For each handoff recipient, record the destination schedule’s full issue key and the recipient’s role in `handoff.destinations`. The receiving role can belong to a different schedule from the work. At send time, the sending agent uses the destination schedule and role to look up the current session and verifies delivery there.

## 1. Example: Handbook adoption

This example records the November assignment on Schedule #551, Task #558, Feature #460 and its role-context worktree, with the role names of [HANDBOOK-069](../engineering/review/decisions.md#handbook-069). The issue has since closed. The [retained handoff plan](../plans/doc/558-role-context-handoffs.md) covers the examples in PR #616. Existing resources reference merged baseline 55dec2b044a2972f1037996c06d887a960d6c8ef, which remains in the default branch history. That baseline is illustrative, not the current assignment revision or proof of approval. Replace it with the actual accepted source revision at handoff. Newly added resources use null revisions until a durable revision is available. Read evidence and native model and session details are deliberately unknown; neither example establishes what a running agent has loaded.

```yaml
role: developer
owner: David Noble
repository: NobleFactor/noblefactor-engprod
scope: Deliver the shared context contract and the role definitions.
parent:
  issue: NobleFactor/noblefactor-engprod#460
  type: Feature
schedule: NobleFactor/noblefactor-engprod#551
issue: NobleFactor/noblefactor-engprod#558
plan:
  source: docs/plans/doc/558-role-entry-points.md
  revision: 55dec2b044a2972f1037996c06d887a960d6c8ef
  approval: Historical example. Use the actual Owner direction for a live assignment.
worktree:
  branch: doc/558-role-context
  source: https://github.com/NobleFactor/noblefactor-engprod/tree/doc/558-role-context
  local_path: /Users/david-noble/Workspace/NobleFactor/noblefactor-engprod.558-role-context
  evidence: Recorded assignment location; not proof of effective host loading.
host:
  name: Codex
  version: null
  evidence: Not inspected for this example.
model:
  provider: null
  identifier: null
  family: null
  evidence: Unknown; this example establishes no model-family independence.
session:
  id: null
  name: null
  evidence: Obtain the native identity and exact session name from assignment metadata.
resources:
  - kind: overview
    source: docs/engineering/index.md
    revision: 55dec2b044a2972f1037996c06d887a960d6c8ef
    read_at: null
    state: published_read_evidence_unknown
  - kind: role
    source: docs/engineering/agents/developer.md
    revision: null
    read_at: null
    state: candidate_revision_required
    evidence: Added by issue 698; record its merged revision at handoff.
  - kind: skill
    source: null
    revision: null
    read_at: null
    state: Resolve the applicable skill path and revision before claiming it was read.
  - kind: common
    source: docs/engineering/agents/commandments.md
    revision: 55dec2b044a2972f1037996c06d887a960d6c8ef
    read_at: null
    state: published_read_evidence_unknown
authority:
  assignment: Owner-assigned Developer work on Handbook adoption.
  changes: Follow the scope and departures recorded in the plan.
  git: Requires the applicable named grant.
  pr_script: Owner-run unless a specific execution exception is granted.
  merge: Owner approval and execution required.
artifacts:
  inputs:
    - source: NobleFactor/noblefactor-engprod#558
      revision: null
      purpose: Requirements and evidence of completion.
      evidence: Capture the issue revision or content hash when preparing the actual handoff.
  outputs:
    - docs/engineering/agents/context.md
    - docs/templates/agent-context.md
    - docs/engineering/review/role-context-review.md
handoff:
  destinations:
    - schedule: NobleFactor/noblefactor-engprod#551
      role: reviewer
    - schedule: NobleFactor/noblefactor-engprod#551
      role: auditor
  evidence: PR revision, checks, asset coverage and unresolved findings.
```

## 2. Example: Developer on a design schedule

This filled example uses [Evidence Archive design Schedule #619](https://github.com/NobleFactor/noblefactor-engprod/issues/619), read through `schedule get` and native-parent queries on 2026-11-22 UTC. Epic #490 contains enabler Feature #622; both Tasks have #622 as native parent. Step 1, design Task #623, is In progress on the recorded branch. Step 2, roadmap Task #624, is Open and blocked by #623. The example records an observed assignment, not a grant for its author to work on it.

```yaml
role: developer
owner: David Noble
repository: NobleFactor/noblefactor-engprod
scope: Design the Engineering Evidence Archive and supply its planning roadmap.
parent:
  issue: NobleFactor/noblefactor-engprod#622
  type: Feature
  epic: NobleFactor/noblefactor-engprod#490
schedule: NobleFactor/noblefactor-engprod#619
issue: NobleFactor/noblefactor-engprod#623
roadmap_issue: NobleFactor/noblefactor-engprod#624
plan:
  state: not_applicable
  reason: >-
    Under the designer hat, the Developer delivers the design,
    architecture decisions, and roadmap directly.
worktree:
  branch: doc/490-evidence-archive-design
  source: https://github.com/NobleFactor/noblefactor-engprod/tree/doc/490-evidence-archive-design
  local_path: null
  evidence: Branch recorded in the Schedule; no local checkout inspection.
host:
  name: null
  version: null
  evidence: Not established by the Schedule and parent-link reads.
model:
  provider: null
  identifier: null
  family: null
  evidence: No inference from the role or branch name.
session:
  id: null
  name: null
  evidence: Obtain actual native identity from the assigned Developer.
resources:
  - kind: overview
    source: docs/engineering/index.md
    revision: 55dec2b044a2972f1037996c06d887a960d6c8ef
    read_at: null
    state: published_read_evidence_unknown
  - kind: common
    source: docs/engineering/agents/commandments.md
    revision: 55dec2b044a2972f1037996c06d887a960d6c8ef
    read_at: null
    state: published_read_evidence_unknown
  - kind: role
    source: docs/engineering/agents/developer.md
    revision: null
    read_at: null
    state: candidate_revision_required
    evidence: Added by issue 698; record its merged revision at handoff.
  - kind: skill
    source: Home/common/.config/agents/skills/open-design-schedule/SKILL.md
    revision: null
    read_at: null
    state: candidate_revision_required
    evidence: Renamed by issue 698; record its merged revision at handoff.
authority:
  assignment: Existing design Schedule and native Task relationships observed.
  changes: No grant to this example's author to change the archive or tracker.
  git: Requires the actual worker's applicable grant.
  acceptance: Independent review, compliance assessment, and Owner approval.
artifacts:
  inputs:
    - source: NobleFactor/noblefactor-engprod#619
      revision: null
      purpose: Design assignment and native Task relationships.
      evidence: Observed on 2026-11-22 UTC; read receipt retained outside Git with the author verification.
  outputs:
    - docs/architecture/engineering-evidence-archive.md
    - docs/architecture/engineering-evidence-archive.decisions.md
    - docs/roadmaps/engineering-evidence-archive.md
handoff:
  destinations:
    - schedule: NobleFactor/noblefactor-engprod#619
      role: reviewer
    - schedule: NobleFactor/noblefactor-engprod#619
      role: auditor
  evidence: >-
    Design, decision and roadmap revisions, dependencies, increments,
    and open choices.
```

The shared worktree and artifact-input mappings have the same shape in both examples. The optional `parent.epic` field records verified ancestry; `roadmap_issue` applies to a design schedule's companion roadmap Task. This example hands the design to the schedule's Technical Reviewer and Standards Auditor. After the Owner accepts it, the same Developer opens the implementation schedules. Newly added resources get no intermediate branch revisions, which could disappear after squash merge and branch cleanup.

A missing Schedule or Feature is an assignment gap, not an inapplicable field. The plan field is inapplicable for producing these design assets. Unknown native identity and loading evidence remain unknown. This example doesn't qualify a running host or establish that another agent has read the resources.
