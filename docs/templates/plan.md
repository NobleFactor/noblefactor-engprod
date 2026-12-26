---
title: "Plan template"
status: draft
created: 2026-10-28
updated: 2026-12-25
---

# Plan template

[Up: Templates](index.md)

Copy to `docs/plans/<type>/<issue>-<name>.md` after the issue and worktree exist. Replace frontmatter title, retain working-document status, and add issue URL(s), created and updated dates. Commit the plan under applicable approval before implementation; review the committed revision with the owner. The Owner approves every pull request, and that approval is the record: a plan records no approvals and keeps no log of reviews or audits. When the work must depart from the plan, revise the plan. This template itself is not an approved implementation plan.

For a small change, name the outcome, the edits, and how you’ll verify them. Use additional sections only when they help someone carry out or review the work.

The output plan's frontmatter records its issue, lifecycle and related documents. Replace the example values; omit a document row only when it does not apply.

```yaml
title: "Approved outcome to deliver"
issue: https://github.com/OWNER/REPOSITORY/issues/NNN
status: draft
created: YYYY-MM-DD
updated: YYYY-MM-DD
documents:
  - kind: Design
    path: docs/architecture/RELATED-DESIGN.md
  - kind: Related work
    url: https://github.com/OWNER/REPOSITORY/issues/RELATED
    text: "Related issue"
```

The plan is the authority for the issue's document table. The worktree's first script runs `star github plan link` after pushing it; inspect refused and dropped-row records as well as the exit status. [Work assets](../engineering/work-assets.md#plans-and-designs) owns link targets and stable issue headings.

<a id="role-assignments"></a>

## 1. Role assignments

[Role assignments](../engineering/process.md#roles-and-responsibilities): Owner [name]; Participants [names and scopes]; Technical Reviewers [names and review scopes]; Standards Auditors [names]; Observers [stakeholders or none]. A reference to the schedule’s assignments may supply this record.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

[The behavior, implementation and design the owner will have at the end; scope exclusions.]

## Issue NNN

[Actual issue reference and problem. Repeat a number-only heading for every issue in a shared plan.]

<a id="current-state"></a>

## 3. Current state

[Relevant implementation/design, limitations and evidence.]

<a id="design-impact"></a>

## 4. Design impact

[Explicit impact determination, affected design links or reasons no change is required.]

<a id="proposed-implementation"></a>

## 5. Proposed implementation

[Components, interfaces, algorithms, data/resource changes, file locations, error behavior and relevant rollout/recovery implications.]

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

[Assumptions challenged, alternatives, tradeoffs, disagreements and decisions.]

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

Record how each criterion is checked against its named artifacts and target environment.

| Criterion | Observable result | Evidence and method | Environment or artifact |
| --- | --- | --- | --- |
| [criterion] | [result] | [check and retained evidence] | [target] |

Apply the [completion and progression rules](../engineering/process.md#completion-and-progression) when recording these milestones; do not represent pending work as completed.

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State and result |
| --- | --- | --- | --- |
| Implementation | [yes/no with rationale] | [revision/review] | Pending |
| Merge | [yes/no with rationale] | [PR/commit] | Pending |
| Deployment | [yes/no with rationale] | [target/artifact] | Pending |
| Verification | [yes/no with rationale] | [acceptance evidence] | Pending |

<a id="9-implementation-phases"></a>

<a id="implementation-phases"></a>

<a id="commits"></a>

## 9. Commits

[The commits on the pull request's branch, in order. A squash merge turns them into one.]

<a id="91-phase-1-name"></a>

<a id="phase-1-name"></a>

<a id="commit-1-name"></a>

### 9.1 Commit 1: [name]

- [ ] [Deliverable and verification step.]

<a id="before-the-pull-request-merges"></a>

### 9.2 Before the pull request merges

- [ ] [The issues, schedule, plan, designs, decision and status records, and user documentation agree with the implementation and with one another.]

<a id="files-and-related-assets"></a>

## 10. Files and related assets

[Create/modify/remove paths; linked issue, designs, status companions and user docs.]

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

[Dependency, current state, owner decision, preserved work location.]
