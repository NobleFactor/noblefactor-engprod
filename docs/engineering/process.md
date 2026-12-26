---
title: "Engineering process"
status: draft
created: 2026-10-28
updated: 2026-12-25
---

# Engineering process

[Up: Engineering handbook](index.md)

<a id="work-philosophy"></a>

## 1. Work philosophy

> The shape of a job changes. It always changes. The process and tooling we put in place must support the inevitable churn. We will have succeeded, when we hear from devs that the engineering systems support the work and its evolution.
>
> — David Noble

Changes to scope, design and implementation are expected. Explain the change and its consequences so the Owner can review it and the affected records stay current. Approval keeps the Owner informed and in control while allowing the work to evolve.

<a id="roles-and-responsibilities"></a>

## 2. Roles and responsibilities

RACI means responsible, accountable, consulted, and informed.

| Role | RACI responsibility | Work |
| --- | --- | --- |
| Owner | Accountable | Owns the outcome and retains final decision authority |
| Technical Reviewer | Consulted | Challenges proposals and evaluates the substance of results, progress and risks |
| Standards Auditor | Consulted | Audits adherence to the plan, to our standards and to the authority granted |
| Participant | Responsible | Performs the work and provides evidence of its quality and completion |
| Observer | Informed | Receives updates as a stakeholder affected by the outcome |

The engineer is the Owner. Agents can be Technical Reviewers, Standards Auditors, Participants or Observers, and a Developer is a Participant. Evaluating the substance of Participants' work is review work; checking it against the plan, the engineering standards and their authority is audit work. Both [grade every language](agents/auditor.md#grades) that a pull request touches. Observer assignments are optional; the Owner already receives updates through accountability.

Controllers can support the Owner as Technical Reviewers or Standards Auditors, with design, planning, code review or audit assigned separately. Persistent workers are Participants with schedules. These execution arrangements don't transfer the Owner's authority.

Participants exercise judgment, challenge proposals from the Owner or other agents, identify risks and propose alternatives. They develop review judgment while working; review authority is explicitly assigned.

<a id="define-the-promised-outcome"></a>

## 3. Define the promised outcome

Start with an issue describing the problem and intended result. Place it within the applicable Feature/Epic and an approved Schedule when executing scheduled work. [Work organization](work-organization.md) defines those relationships.

Before implementation, the Owner must understand the design and implementation that will result. State observable outcomes and evidence, not only activities.

<a id="prepare-and-review"></a>

## 4. Prepare and review

A plan covers one or more issues in a schedule and targets one or more pull requests. Before proposing a worktree or revising a plan, use `get-schedule-status` to examine the whole schedule. Identify which issues each pull request will deliver, which agents can work in parallel, and which work must happen in sequence.

For implementation, follow this order: issue → issue-bound branch and worktree → committed plan → Owner review → explicit direction to implement.

Under the designer hat, a Developer begins from an Owner-approved problem and scope on a [design schedule](work-organization.md#design-schedules), then produces the [design, architecture decisions, and roadmap](work-assets.md#role-deliverables) for review. Don't require an implementation plan for writing those assets. Owner review of the design and roadmap precedes planning their implementation. Git, publication, and acceptance still require their applicable authority.

For implementation, prepare the [required assets](work-assets.md). Review the committed proposal, resolve the Owner's questions one at a time, and explain alternatives and disagreements. Obtain the Owner's direction to begin after approval. Approval of a structure alone does not approve unspecified implementation choices. The Owner approves every pull request, and that approval is the record; a plan records no approvals.

Follow [Git authority](agent-operation.md#owner-supervised-agents-authority-and-progression) for the plan commit and subsequent commands. Planning or reviewing a proposal does not grant command authority.

<a id="5-implement-the-approved-work"></a>

<a id="implement-the-approved-work"></a>

## 5. Implement approved work

Make routine choices within the approved behavior, architecture, scope and verification commitments without seeking approval for each choice.

When a finding requires departure, pause affected work. Explain the discrepancy, alternatives, proposed change and effect on the promised result. Obtain approval and revise the plan before taking that departure.

Develop in worktrees; canonical clones remain read-only for development. Follow [coding standards](../standards/coding/index.md), check changes as made, correct failures and update affected plans, designs/status records and user documentation in the [pull request that changes their facts](work-assets.md#lifecycle-and-freshness).

<a id="verify-and-review-results"></a>

## 6. Verify and review results

Evaluate the agreed criteria with evidence naming the revision/artifact, environment, method, time and result. Report failures and limits. Build success, tests, merge, deployment and operation on the user's actual path establish different facts.

The plan identifies required implementation, merge, deployment and verification milestones. Deployed-layer verification includes convergence, resolved installed links, authorized obsolete-artifact removal and exercise of the installed command. A scratch-copy test or dry run does not establish live behavior.

<a id="pull-request-and-integration"></a>

## 7. Pull request and integration

One worktree serves one PR and can resolve several approved issues. PR readiness requires implementation, documentation and tests for all included work, and a finished [review and audit cycle](#review-and-audit-cycle). CI/lint must pass; the Owner visually checks code for clear, coherent implementation and style. Participants, Technical Reviewers and the Owner agree on additional tests and report their results in the PR.

The shared limit is one active PR per worktree. Independent workers can proceed in their own worktrees. During integration, only review/CI corrections belong there. Never change another worker's worktree. Apply any [effective host override](index.md#temporary-live-entrypoint-overrides) for the affected session.

The [PR procedure](procedures/pull-request.md) defines the pull request script, `git deliver-pr finish`, disclosure and reporting. Writing a pull request script does not grant permission to run it.

<a id="review-and-audit-cycle"></a>

### 7.1 Review and audit cycle

Every pull request needs a review and an audit before it merges. No pull request is exempt: not a small change, a change to this handbook, one that a command opens, a completion-only follow-up, a release or a hotfix.

1. **Review:** The [Technical Reviewer](agents/reviewer.md) reviews the pull request's exact head.
2. **Audit:** Once the review clears that head, the [Standards Auditor](agents/auditor.md) audits it.
3. **Repeat:** When either one holds the pull request, the Developer fixes every finding and pushes. The cycle starts again with the review of the new head.

The cycle ends at 100%: the Technical Reviewer and the Standards Auditor have both cleared the same head, and [every language passes](agents/auditor.md#grades) in both reports. Only the Owner grants an exception to a standard, and each report names the ones that stand. No exception skips the review or the audit.

The Owner merges a head that has come through the cycle, and no other. Any later push, an update from the target branch included, makes a new head, and the cycle starts again.

<a id="completion-and-progression"></a>

## 8. Completion and progression

Completion requires the agreed milestones and Owner approval, or an explicit unattended-progression grant covering the issue. An applicable implementation plan remains `active` until those milestones are met.

A PR uses closing keywords for the issues it completes. GitHub links the PR and closes those issues when the Owner merges it. A PR that only advances an issue references it without a closing keyword. If deployment or verification then fails, reopen the issue with `star github issue reopen` and record the reason.

Record post-merge results immediately on the issue, then tick the plan's remaining boxes and set its status to `complete` through a documentation-only follow-up PR. Validate documentation-only scope, formatting, metadata and links rather than repeat builds, code linting or functional tests. Keep that obligation visible until the follow-up merges. The lightweight CI path remains separately deferred; existing checks still apply.

A completion-only follow-up records established results and creates no further delivery milestone or recursive follow-up. It still requires documentation validation, the [review and audit cycle](#review-and-audit-cycle) and merge authority. Changes to behavior, scope or outcome remain substantive work.

Obtain completion approval before advancing unless an explicit grant permits unattended progression through a defined schedule portion. Other approval boundaries remain in force. Stop on a blocker, a required departure or insufficient evidence; record the state and bring the decision to the Owner.

<a id="preserve-and-clean-up"></a>

## 9. Preserve and clean up

Preserve blocked work and its state. Abandonment or deletion requires an explicit decision.

After approved merge or abandonment, promptly finish delivery with `git deliver-pr finish --pr <number>` (or close an abandoned branch with `git close-branch`), removing the worktree and any lingering delivery files through the supported procedure. Identify lingering assets when found. Keep post-merge obligations and evidence outside a worktree before removing it; cleanup does not establish deployment or completion.
