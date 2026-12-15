---
title: "Plan: Produce the workstation sandbox implementation roadmap"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/651
status: active
created: 2026-12-07
updated: 2026-12-10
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

Owner: David Noble. Participant (Designer): Claude Code. Reviewer: the Sandbox Architecture Reviewer, who reviews the roadmap when it is done. Standards Auditor: the Antigravity session that audited Step 2, which audits after each review. Planner: not named on the issue. Observers: none.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

We have an accepted design. Publish `docs/roadmaps/workstation-sandbox.md`, which says how the sandbox gets built, how many Schedules that takes, what can run in parallel, what is handed between the sandbox's work and the control plane's, and what the sandbox depends on from the control plane. It also carries what the issue lists as evidence: outcomes before and after, acceptance gates, and the open choices. The Task adds the roadmap's links to `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`. By the Owner's direction, it also carries the handbook files, templates, shared agent folder with its three renamed skills, and design changes of section 10.

Out of scope: implementation plans, a committed order of work, any choice the Owner has not made, and any change to the design that the Owner did not direct (section 4).

## Issue 651

[Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651) is Step 3 of [Schedule: Workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652). It follows Step 2, [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), which closed on 2026-12-07.

<a id="current-state"></a>

## 3. Current state

The design and its ten decision records are accepted and on `develop`. The prototype kit is on the branch `feature/sandboxed-workstation`. Pull request `#678` merged the roadmap, design, and decision records of the control plane on 2026-12-09 as `c700b07` and closed `#644`. All three are the same as at `180697f`, against which this roadmap was written. No sandbox roadmap exists.

<a id="design-impact"></a>

## 4. Design impact

One change, by the direction of the Owner on 2026-12-09: every agent host loads the shared rules and skills from `$HOME/.config/agents`. The workstation design gains section 5.5 and decision W6. The sandbox design deploys the folder through its base layer, recorded as the new decision WSB-011, and WSB-004 stays as the Owner accepted it. The Reviewer's recheck of that day completes the same change: how writ deploys the links, what Windows needs, Antigravity as the fourth host in the requirement R3, the glossary, and W6, and the checks WSB-011 leaves open. The open item of the design on `sbx` releases no longer names a release; a release is named only by the evidence that ran on it. Any other finding against the design goes to the Owner and is not fixed in the roadmap.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Write the roadmap directly in the worktree, in the order of the Owner's five questions, then the outcomes, the gates, and the open items. It cites the design by identifier and does not restate it. Coverage is checked by identifier: SB1 to SB9, Q1 to Q11, V1 to V8, WSB-001 to WSB-011, and the thirty rows of the design's section 11. The result of that check goes to the Reviewer with the roadmap.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- Review comes before publication, by the Owner's ruling. The Reviewer and the Auditor read the roadmap in the worktree at a revision named by SHA-256, and one pull request follows.
- The Task names of the control plane are taken from pull request `#678` at `180697f`. It merged on 2026-12-09 as `c700b07`, with the roadmap, design, and decision records of the control plane unchanged from `180697f`. The roadmap is checked against them again if they change before this Task publishes.
- Step 2's plan was marked complete in this branch's first commit, because `git open-branch` opens no branch for a closed issue.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| The Owner's questions are answered | The roadmap says how the sandbox is built, how many Schedules it takes, what runs in parallel, what is handed to and from the control plane, and what the sandbox needs from it | Direct review of its sections 1 to 5 | The roadmap |
| Dependencies are explicit | Every piece states what it waits on, and the roadmap states that it waits on nothing else, so the Schedules and the parallel work follow from that table by the rule the roadmap states | The Reviewer derives them from the dependency table and compares | The roadmap |
| Gates are observable | Each gate traces to the design's scenarios Q1 to Q11 and checks V1 to V8, with the five the issue names | Identifier coverage | The roadmap and the design |
| Consistent with the design | Each goal, scenario, check, record, and row of section 11 is cited where it applies; nothing contradicts the design; no open choice is selected | The coverage table, and side-by-side reading | The roadmap, and the design as this pull request leaves it |
| Each boundary has one owner on each side | Each interface names the sandbox's side and the other side, and each ruling the control plane's records do not carry | Direct review against `develop` at `c700b07` | The roadmap |
| Document integrity | `type: Roadmap`, `status: Draft`, the two link updates, no broken relative link or anchor, and one line for each paragraph | The Designer's checks, repeated by the Reviewer | Every file of section 10: the roadmap, the two files that link it, this plan, the handbook pages, the templates, the shared agent folder, and the designs |
| Repository quality gate | `make check` passes, and CI's four jobs pass on the published head | The publication's output and GitHub Actions | The pull request |
| Review, audit, and acceptance | The Reviewer's findings are closed, the Auditor has audited after each review, and the Owner accepts the roadmap as the Planner handoff | Their records, and a completion comment on `#651` | `NobleFactor/noblefactor-engprod#651` |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the roadmap and the two link updates, with the handbook files, templates, and skills of section 10 | A committed revision that passes `make check` | `8977334` holds the first roadmap. Six runs on 2026-12-09, each after `make frontmatter spelling`, commit the rest of section 10 and the corrections for each review and audit: `48339ea`, `b65dc2c`, `fbed20c`, `fef3256`, `a378df1`, and `21202bd`. A seventh, on 2026-12-10, commits the corrections for the recheck of the Standards Auditor, then merges `develop` and `fix/681-deliver-pr-links` |
| Merge | Yes | The Owner's squash merge after the review and the audit | Pending |
| Deployment | Yes: the shared agent folder, its three skills, and the eleven host links are files of the layer | After the merge: the hand-built copies on the Mac of the Owner removed, with the folders `$HOME/.claude/skills/star-github-schedule-assignment` and `$HOME/.claude/skills/star-github-schedule-progress` if `writ deploy` leaves them; `writ deploy` run by the Owner; and each of the four hosts asked in a fresh session | Pending |
| Verification | Yes: `make check`, CI, the review, the audit, and the Owner's acceptance | Recorded on `#651` | `48657ee` passed `make check` in the first script. The Reviewer cleared the Schedule at `fef3256` on 2026-12-09; `a378df1`, `21202bd`, and the seventh run change files after that, and the Reviewer rechecks those changes on the pull request before the merge. The Standards Auditor held its audit of `a378df1` and its recheck of `21202bd`; the seventh run corrects the four findings of the recheck, and the Auditor rechecks them on the pull request. On 2026-12-10 the Owner ordered publication before those rechecks: "I want a PR NOW that includes all of your changes." `make check` and CI on the published head, and the acceptance of the Owner, are recorded on `#651` and in the documentation-only follow-up that brings this plan to `complete` |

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

- [x] The Reviewer reviews the roadmap in the worktree, at a revision named by SHA-256, with the coverage table. Each finding is corrected, or taken to the Owner, and rechecked.
- [x] The Standards Auditor audits after each review of the roadmap.
- [x] The Reviewer reviews the whole Schedule `#652` again with every file of section 10 as `fef3256` left them, and rechecks its findings once they are corrected.
- [ ] The Standards Auditor audits after that review, and rechecks the corrections of its findings.
- [ ] The Reviewer rechecks the changes made after `fef3256`, on the pull request.

<a id="phase-4-publish-once"></a>

### 9.4 Phase 4: Publish once

- [x] The branch merges `develop`, then `fix/681-deliver-pr-links`, which holds the plan of `#681` and the removal of `.github/delivery-policy.json` for `#682`, by the Owner's order of 2026-12-10 that the pull request include all of the changes of the Designer. `docs/architecture/workstation/1-control-plane.md` then takes 2026-12-09 in `updated`, for its rename; the branch leaves that line alone so that the merge is clean.
- [ ] The Owner publishes one pull request with `git` and `gh`, since he ruled `git deliver-pr` off-limits until its fix merges. It changes every path named in section 10, and it closes `#651` and no other issue. `make check` and CI pass. `star github plan link` gives `#651` its row for the roadmap, and the Designer reads the issue's table back.

<a id="phase-5-merge-and-acceptance"></a>

### 9.5 Phase 5: Merge and acceptance

- [ ] The Owner merges, and `git close-branch` removes the worktree and its script. A completion comment on `#651` links the roadmap and the design revision it was written against. Progress comments on `#558`, `#599`, `#600`, and `#628` report `auditor.md`, `reviewer.md`, and `agent-operation.md`, and the one on `#558` also reports that section 2 of `docs/engineering/process.md` gives the check against the plan to the Standards Auditor. One on `#560` reports the two schedule skills moved into the shared folder and renamed. A comment on draft pull request `#616` lists the eighteen files of section 10 that it also changes, and decision 67, which follows its decisions 63 to 66.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Create: `docs/plans/doc/651-sandbox-roadmap.md` (this plan) and `docs/roadmaps/workstation-sandbox.md`.
- Modify: `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`, for the roadmap's links.
- Modify, in this plan's first commit: `docs/plans/doc/650-design-sandbox.md`, to mark Step 2 complete. Its entry on the audit of 2026-12-07 is shortened for the Standards Auditor's audit of 2026-12-09.
- Modify, by the Owner's direction of 2026-12-08: `docs/engineering/agents/auditor.md`, `docs/engineering/agents/reviewer.md`, and `docs/engineering/agent-operation.md`. The Reviewer judges technical substance: completeness, correctness, consistency, and verification. The Standards Auditor, formerly the Compliance Auditor, enforces engineering standards: required content, content placement, structure, style, and process boundaries. `auditor.md` lists the standards it enforces. The three files advance Steps 2, 5, 6, and 17 of Schedule `#551`, which are `#558`, `#599`, `#600`, and `#628`, and close none of them.
- Modify, by the Owner's direction of 2026-12-09: `docs/templates/plan.md`, which drops its sections Approval and departures and Completion review, as this plan does.
- Create, by the Owner's direction of 2026-12-09: `Home/common/.config/agents/`, the shared folder that writ deploys to `$HOME/.config/agents` for every agent host: Antigravity (`agy`), Claude Code, Codex, and OpenCode. It holds `AGENTS.md`, the shared rules, and three skills, each named by the Owner's rulings of that day with a PowerShell verb, a domain, and a noun: `skills/show-inspection-report/SKILL.md`, which has every agent report a review, an audit, or a recheck in plain English, as a verdict and then each finding with its problem, impact, fix, and evidence, and `skills/get-schedule-assignment/` and `skills/get-schedule-status/`, moved from `Home/common/.claude/skills/star-github-schedule-assignment/` and `Home/common/.claude/skills/star-github-schedule-progress/`. Eleven links in the hosts' own folders lead to it: `Home/common/.claude/skills/<skill>` and `Home/common/.codex/skills/<skill>` for each of the three skills, `Home/common/.claude/rules/agents.md`, `Home/common/.gemini/config/skills`, `Home/common/.gemini/AGENTS.md`, `Home/common/.config/opencode/skills`, and `Home/common/.config/opencode/AGENTS.md`.
- Modify, by the Owner's direction of 2026-12-09: `docs/templates/review-comment.md`, which gives a finding that shape, and `docs/engineering/agents/reviewer.md`, `docs/engineering/agents/auditor.md`, and `docs/engineering/agent-operation.md`, which point to the skill.
- Modify, by the same direction: `docs/issue-standards.md`, `docs/plans/doc/581-schedule-command-consumers.md`, and `docs/engineering/review/rewrite-review.md`, whose links follow `get-schedule-status` to its new place.
- Modify, by the Owner's direction of 2026-12-09: `docs/architecture/agentic-developer-workstation.md`, which gains section 5.5, Shared agent assets, and names Antigravity among its hosts; `docs/architecture/agentic-developer-workstation.decisions.md`, which records the decision as W6; `docs/architecture/workstation/2-sandbox.md`, whose base layer deploys the shared folder; and `docs/architecture/workstation/2-sandbox.decisions.md`, which keeps WSB-004 as accepted and adds WSB-011 for the shared folder.
- Modify, by the ruling of the Owner on 2026-12-09 that his approval of each pull request is the record: `docs/engineering/process.md`, `docs/engineering/work-assets.md`, `docs/engineering/index.md`, `docs/standards/documentation.md`, `docs/engineering/agents/planner.md`, and `docs/templates/completion-review.md`, which no longer ask for approvals in the plan, and `docs/engineering/review/decisions.md`, which records the ruling as decision 67. Section 2 of `docs/engineering/process.md` also gives the check against the plan to the Standards Auditor, for the recheck of 2026-12-09.
- Modify, for the new name of the Standards Auditor: `docs/engineering/agents/commandments.md`, `docs/engineering/index.md`, `docs/guides/agent-rules.md`, `docs/architecture/agentic-developer-workstation.md`, and section 1 of `docs/architecture/workstation/1-control-plane.md`.
- By the Owner's order of 2026-12-10, from `fix/681-deliver-pr-links`: create `docs/plans/fix/681-deliver-pr-links.md`, the plan of the git deliver-pr fix for links (`#681`), and delete `.github/delivery-policy.json` (`#682`). Neither issue closes here.
- Read and not changed: the roadmap and decision records of the control plane, and `kits/workstation/README.md`.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

`git deliver-pr` refuses links (`#681`), and without `.github/delivery-policy.json` it refuses every pull request until the fix for `#682` merges, so this pull request is published with `git` and `gh`. Pull request `#678`, which merged on 2026-12-09 as `c700b07`, changed five files of this Task in other lines: `docs/roadmaps/agentic-developer-workstation.md`, `docs/index.md`, `docs/architecture/agentic-developer-workstation.md`, `docs/architecture/agentic-developer-workstation.decisions.md`, and `docs/architecture/workstation/1-control-plane.md`. A three-way merge of each with this branch is clean. Draft pull request `#616`, on `doc/558-role-context` at `ad37e0eef1`, changes eighteen of the files of section 10, so it must be reconciled with them before it merges: `docs/engineering/agents/auditor.md`, `docs/engineering/agents/reviewer.md`, `docs/engineering/agent-operation.md`, `docs/engineering/agents/commandments.md`, `docs/engineering/agents/planner.md`, `docs/engineering/index.md`, `docs/engineering/process.md`, `docs/engineering/work-assets.md`, `docs/engineering/review/decisions.md`, `docs/standards/documentation.md`, both templates, `docs/index.md`, `docs/issue-standards.md`, `docs/plans/doc/581-schedule-command-consumers.md`, the workstation roadmap, and the workstation design and its decisions. It adds decisions 63 to 66 to `docs/engineering/review/decisions.md`, so this Task records its decision as 67, and it rewrites the finding section of the review comment template as six technical fields, which this pull request replaces with problem, impact, fix, and evidence.
