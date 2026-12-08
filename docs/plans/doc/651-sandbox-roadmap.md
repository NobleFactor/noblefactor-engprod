---
title: "Plan: Produce the workstation sandbox implementation roadmap"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/651
status: active
created: 2026-12-07
updated: 2026-12-07
documents:
  - kind: "Sandbox roadmap"
    path: "docs/roadmaps/workstation-sandbox.md"
    text: "Workstation sandbox implementation roadmap"
  - kind: "Enabler feature"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/648"
    text: "Feature: Workstation sandbox design (NobleFactor/noblefactor-engprod#648)"
  - kind: "Design-and-decisions Task"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/650"
    text: "Design the workstation sandbox and record its decisions (NobleFactor/noblefactor-engprod#650)"
  - kind: "Schedule"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/652"
    text: "Schedule: Workstation sandbox architecture (NobleFactor/noblefactor-engprod#652)"
  - kind: "Source design"
    path: "docs/architecture/workstation/2-sandbox.md"
    text: "Workstation sandbox (RFC)"
  - kind: "Source decisions"
    path: "docs/architecture/workstation/2-sandbox.decisions.md"
    text: "Workstation sandbox decisions"
  - kind: "Workstation roadmap"
    path: "docs/roadmaps/agentic-developer-workstation.md"
    text: "Agentic developer workstation roadmap"
  - kind: "Control-plane roadmap Task"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/645"
    text: "Produce the workstation control-plane implementation roadmap (NobleFactor/noblefactor-engprod#645)"
  - kind: "SBX requirements"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/458"
    text: "The SBX environment: agents work in Docker SBX sandboxes, the main clones read-only (NobleFactor/noblefactor-engprod#458)"
  - kind: "Epic"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/514"
    text: "Epic: Agentic workstation integration (NobleFactor/noblefactor-engprod#514)"
---

# Plan: Produce the workstation sandbox implementation roadmap

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Participant (Designer): Claude Code. Reviewer: the Sandbox Architecture Reviewer, who reviews the roadmap when it is done. Compliance Auditor: the Antigravity session that audited Step 2, which audits after each review. Planner: not named on the issue. Observers: none.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

We have an accepted design. Publish `docs/roadmaps/workstation-sandbox.md`, which says how the sandbox gets built, how many Schedules that takes, what can run in parallel, what is handed between the sandbox's work and the control plane's, and what the sandbox depends on from the control plane. It also carries what the issue lists as evidence: outcomes before and after, acceptance gates, and the open choices. The Task adds the roadmap's links to `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`.

Out of scope: implementation plans, a committed order of work, any choice the Owner has not made, and any change to the design.

## Issue 651

[Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651) is Step 3 of [Schedule: Workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652). It follows Step 2, [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), which closed on 2026-12-07.

<a id="current-state"></a>

## 3. Current state

The design and its ten decision records are accepted and on `develop` at `5fa65e9`. The prototype kit is on the branch `feature/sandboxed-workstation`. The control plane's roadmap is in pull request `#678`, open at `180697f`, for its Schedules `#657` and `#659`. No sandbox roadmap exists.

<a id="design-impact"></a>

## 4. Design impact

None. A finding against the design goes to the Owner and is not fixed in the roadmap.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Write the roadmap directly in the worktree, in the order of the Owner's five questions, then the outcomes, the gates, and the open items. It cites the design by identifier and does not restate it. Coverage is checked by identifier: SB1 to SB9, Q1 to Q11, V1 to V8, WSB-001 to WSB-010, and the thirty rows of the design's section 11. The result of that check goes to the Reviewer with the roadmap.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- Review comes before publication, by the Owner's ruling. The Reviewer and the Auditor read the roadmap in the worktree at a revision named by SHA-256, and one pull request follows.
- The control plane's roadmap is not on `develop`. Its Task names are taken from pull request `#678` at `180697f`, and the roadmap is checked against it again if it changes before this Task publishes.
- Step 2's plan was marked complete in this branch's first commit, because `git open-branch` opens no branch for a closed issue.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| The Owner's questions are answered | The roadmap says how the sandbox is built, how many Schedules it takes, what runs in parallel, what is handed to and from the control plane, and what the sandbox needs from it | Direct review of its sections 1 to 5 | The roadmap |
| Dependencies are explicit | Every piece states what it waits on and what it does not, and the Schedules and the parallel work follow from those statements by the rule the roadmap states | The Reviewer derives them from the dependency table and compares | The roadmap |
| Gates are observable | Each gate traces to the design's scenarios Q1 to Q11 and checks V1 to V8, with the five the issue names | Identifier coverage | The roadmap and the design |
| Consistent with the design | Each goal, scenario, check, record, and row of section 11 is cited where it applies; nothing contradicts the design; no open choice is selected | The coverage table, and side-by-side reading | The roadmap, and the design at `5fa65e9` |
| Each boundary has one owner on each side | Each interface names the sandbox's side and the other side, and each ruling the control plane's records do not carry | Direct review against `develop` and pull request `#678` at `180697f` | The roadmap |
| Document integrity | `type: Roadmap`, `status: Draft`, the two link updates, no broken relative link or anchor, and one line for each paragraph | The Designer's checks, repeated by the Reviewer | The three changed documents |
| Repository quality gate | `make check` passes, and CI's four jobs pass on the published head | The publication's output and GitHub Actions | The pull request |
| Review, audit, and acceptance | The Reviewer's findings are closed, the Auditor has audited after each review, and the Owner accepts the roadmap as the Planner handoff | Their records, and a completion comment on `#651` | `NobleFactor/noblefactor-engprod#651` |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the roadmap and the two link updates | A committed revision that passes `make check` | Committed on `doc/651-sandbox-roadmap` by the Owner's direction of 2026-12-07, after `make frontmatter spelling`; the full `make check` runs at publication |
| Merge | Yes | The Owner's squash merge after the review and the audit | Pending |
| Deployment | No: every file this Task changes is a document | N/A | N/A |
| Verification | Yes: `make check`, CI, the review, the audit, and the Owner's acceptance | Recorded on `#651` | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

<a id="phase-1-review-this-plan"></a>

### 9.1 Phase 1: Review this plan

- [x] The worktree's first script commits this plan.
- [x] The Owner reviews it and directs the start.

<a id="phase-2-write-the-roadmap"></a>

### 9.2 Phase 2: Write the roadmap

- [x] Write `docs/roadmaps/workstation-sandbox.md`, add it to this plan's `documents`, and add its links to `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`.
- [x] Check identifier coverage, links and anchors, one line for each paragraph, and spelling.

<a id="phase-3-review-and-audit"></a>

### 9.3 Phase 3: Review and audit

- [ ] The Reviewer reviews the roadmap in the worktree, at a revision named by SHA-256, with the coverage table. Each finding is corrected, or taken to the Owner, and rechecked.
- [ ] The Compliance Auditor audits after each review.

<a id="phase-4-publish-once"></a>

### 9.4 Phase 4: Publish once

- [ ] When the Owner, the Reviewer, and the Auditor are satisfied, the Owner publishes one pull request with `git deliver-pr publish`. `make check` and CI pass. `star github plan link` gives `#651` its row for the roadmap, and the Designer reads the issue's table back.

<a id="phase-5-merge-and-acceptance"></a>

### 9.5 Phase 5: Merge and acceptance

- [ ] The Owner merges and runs `git deliver-pr finish`. A completion comment on `#651` links the roadmap and the design revision it was written against.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Create: `docs/plans/doc/651-sandbox-roadmap.md` (this plan) and `docs/roadmaps/workstation-sandbox.md`.
- Modify: `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`, for the roadmap's links.
- Modify, in this plan's first commit: `docs/plans/doc/650-design-sandbox.md`, to mark Step 2 complete.
- Read and not changed: the two sandbox design documents, the control plane's documents, and `kits/workstation/README.md`.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Nothing blocks this Task. Pull request `#678` changes the same two index files, in other lines. Whichever pull request lands second merges the other's lines.

<a id="approval-and-departures"></a>

## 12. Approval and departures

- 2026-12-03: The Owner asked for the roadmap: "we need to get all of this in. i need a roadmap so that we can get on with development ASAP." and "the roadmap should be clear on what parts can be done independently (in different schedules) or in parallel (within a schedule)."
- 2026-12-07: Step 2 closed with the merge of pull request `#677`. The Owner ran this worktree's first script, which committed this plan at `48657ee`.
- 2026-12-07: The Sandbox Architecture Reviewer reviewed the plan as first committed and held it on five findings. Those that outlive the shortening below are taken up: the rule that separates Schedules from parallel work, and the boundary with Agent hosts (`#459`), in the roadmap; document integrity, the coverage table, and the comparison basis, in section 7.
- 2026-12-07: The Owner read the plan and ruled: "the reviewer will review the roadmap when it's done. the auditor will review the roadmap after each review. We will PR once when I, the reviewer, and the auditor are good with what you've got." He found the plan too long and restated it: "The plan is simple: we have a design. tell me how we're going to build this thing, how many schedules do we need, and what can be done in parallel. What's the handoff between it and the Sandbox Control Plane? What are you dependencies on the Control Plane." This plan was cut to that, and the roadmap is organized by those five questions. He also ruled that not every issue needs a plan of its own: "a plan--just like a PR--can cover 1 or more issues."

<a id="completion-review"></a>

## 13. Completion review

Pending: the review, the audit after each review, the one publication, the merge, and the Owner's acceptance.
