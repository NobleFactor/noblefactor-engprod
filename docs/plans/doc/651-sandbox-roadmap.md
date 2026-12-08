---
title: "Plan: Produce the workstation sandbox implementation roadmap"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/651
status: draft
created: 2026-12-07
updated: 2026-12-07
documents:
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

Owner: David Noble. Participant (Designer): Claude Code. Reviewer: the Sandbox Architecture Reviewer, the Antigravity session the Owner named on 2026-12-05, which rechecked Step 2's last round. The issue leaves the Independent Reviewer for the Owner to assign; that this Reviewer takes Step 3 as well is the Designer's reading, for the Owner to confirm at the plan review. Compliance Auditor: the Antigravity session on a Google Gemini model that audited Step 2's last round on 2026-12-07; whether it audits this round before the merge is the Owner's to say at the plan review. The control plane's Designer is an Antigravity session independent of the Reviewer's. Its roadmap, under [Produce the workstation control-plane implementation roadmap (`NobleFactor/noblefactor-engprod#645`)](https://github.com/NobleFactor/noblefactor-engprod/issues/645), covers the host's side of the interfaces the two designs share, and the two Designers agree those boundaries through the Owner. The Planner who receives the roadmap is not named on the issue. Observers: none.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Publish `docs/roadmaps/workstation-sandbox.md`, the implementation roadmap for the workstation sandbox. With the accepted design, it is what the Planner needs to produce the development Schedule: ordered implementation issues, their dependencies and completion criteria, and links to implementation plans. For each part of the sandbox the design describes, the roadmap gives the outcome before and after, the capability, the useful delivery increments, the owner of each side of an interface, what the part depends on, the gate that shows it works, and the evidence that gate needs. It lists the choices that are still open and what each one holds up. The Task also adds the roadmap's links to `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`.

The Owner asked for it on 2026-12-03: "we need to get all of this in. i need a roadmap so that we can get on with development ASAP." So the roadmap covers the whole of the accepted design and leaves no part of it for a later roadmap, and it says which parts can start at once: those that wait on nothing outside themselves.

The roadmap must make clear which parts are independent and which can run in parallel. The Owner directed this the same day: "the roadmap should be clear on what parts can be done independently (in different schedules) or in parallel (within a schedule)." So for every capability and delivery increment it names, the roadmap says what that part depends on and what it does not. The Planner can then read off four things without inferring them: the parts that can start at once; the parts that share no dependency with each other, each of which can be a Schedule of its own, worked at the same time by different workers; the parts inside one Schedule that can be worked in parallel; and the parts that must follow another part, each with the reason. This is dependency information for the Planner. It is not a committed implementation order, and it does not define the Schedules.

Scope exclusions, in the issue's terms: the roadmap supplies planning inputs. It assigns no committed implementation order, creates no implementation plans, selects no architecture choice the Owner has not approved, and claims no software delivery. It changes neither sandbox design document: a finding against the design is recorded in section 12 and taken to the Owner. The control plane's roadmap, DevLore's own work, and the development Schedule belong to the control plane's Designer, DevLore's owner, and the Planner. This worktree carries one thing that is not the roadmap's: the completion record of Step 2, a change to that Step's plan and nothing else, which section 6 explains.

## Issue 651

[Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651) is Step 3 of [Schedule: Workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652) under [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648), an enabler feature. It is the second of the Schedule's two Designer deliverables: the design from Step 2 and this roadmap together are the Planner's input. It follows Step 2, [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), which closed on 2026-12-07. Closing this Task approves no implementation Schedule, and it closes neither [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514) nor its implementation Features.

<a id="current-state"></a>

## 3. Current state

No sandbox roadmap exists. On `develop`, `docs/roadmaps/` holds one document, `docs/roadmaps/agentic-developer-workstation.md`, the roadmap for the whole workstation. It owns the delivery waves, their gates G0 to G6, the scenario walkthroughs, and the Planner handoff. It names the Features whose work the sandbox serves, among them developer control and schedule continuity (`#517`), protected workspaces and cross-platform execution (`#518`), and engineering-service operations and recovery (`#520`), with the SBX requirements under `#458`. Its first build increment is Wave 1, "Prove agents in SBX".

The design is on `develop`, and it is accepted. Pull request `#654` merged the Step 1 draft, pull request `#655` the reconciled revision on 2026-12-05 as `9b1ec2f`, and pull request `#677` the Owner's dispositions on 2026-12-07 as `5fa65e9`. The RFC's status is `Accepted`. It holds the goals SB1 to SB9, the qualification scenarios Q1 to Q11, the editor checks V1 to V8, and thirty rows of risks and open choices in its section 11. The decision records WSB-001 to WSB-010 are `accepted`, decided on 2026-12-05, and WSB-003, WSB-005, and WSB-009 carry the Owner's three rulings of 2026-12-06. The Sandbox Architecture Reviewer cleared that revision on 2026-12-06, and Step 2 closed with the merge.

What the accepted design leaves open is in its section 11. Most rows wait on a test on a live sandbox with the pinned `sbx` release: whether a workspace mounted read-only refuses a write from root, the gateway's transport, the mount that captures drafts, the token the proxy injects for `star` and `gh`, the shim's read-only commands, `writ deploy` on a live start, and the editor checks among them.

The control plane's side is not on `develop`. Its accepted records WCP-001 to WCP-009, its design, and its roadmap, `docs/roadmaps/workstation-control-plane.md`, are in pull request `#678`, open at `180697f` on 2026-12-07. That pull request also changes `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`. Five of the Owner's rulings on the sandbox change what the control plane's records describe: one tunnel for a sandbox, independent clones with a base that is only read, snapshots before destructive commands with read-only commands passed through, start-up's read of its sandbox's configuration over the gateway, and tools that act without prompting. Section 11 of the sandbox design lists them as the control plane's Designer's to carry under `#644`, and the Designer wrote them up for that Designer on 2026-12-07, for the Owner to relay.

The prototype is the starting point. On `develop` the kit has one file, `kits/workstation/README.md`, which tells what the prototype does today from what the design requires. The kit's other files are on the branch `feature/sandboxed-workstation`, at `be8d8cf` on GitHub on 2026-12-07: the image's specification and the kit's `bin` and `src` folders. The design carries the evidence of the sandbox trial, which ran under `#551`.

<a id="design-impact"></a>

## 4. Design impact

None is intended. The roadmap describes the delivery of the design as accepted and links to it; it restates no interface and settles no open choice. Where drafting finds the design unclear, inconsistent, or missing something the Planner needs, the finding is recorded in section 12 and taken to the Owner. It is not fixed in the roadmap, and an accepted record is not changed here. The Task adds the roadmap's links to `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md` and, apart from their `updated` dates, changes nothing else in them.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

The roadmap is a catalog document of type `Roadmap` and status `Draft`, in the form of the workstation's roadmap. It cites the design's sections, goals, scenarios, checks, and records by identifier and link, and it does not restate them. Its parts:

1. **Outcomes.** What exists today and what the design promises, goal by goal, SB1 to SB9: the prototype kit and the trial's evidence before, and the design's observable result after.
2. **Capabilities.** The eight the issue names, each tied to the design's sections and records: the workstation kit and its run-time start-up; the host-side run command; repository provisioning; the `base` layer's deployment; GitHub identity and credential handling; the editor tunnel and VS Code integration; sync at minimal size; and recovery of staged, committed, stashed, and pushed work. The accepted design moved two of them, and the roadmap describes them as accepted. The control plane starts `sbx` from its own configuration and passes four values at launch (WSB-005), so the host-side run command is an interface with the control plane. Each schedule has independent clones on the host, which the host keeps up to date (WSB-008), so sync is the host's work. Whatever else the design specifies gets an entry too, under one of the eight or as a capability of its own: the gateway, designated permanent drafts, the snapshots before destructive Git commands and the read-only commands the shim passes through, agent hosts started with their prompts off, and stop, removal, and replacement are the known cases.
3. **Useful delivery increments.** For each capability, the smallest pieces that each leave something that can be shown working: what the piece delivers, which side owns it, and where it sits against the workstation roadmap's waves and gates, which this roadmap elaborates for the sandbox and does not redefine. A test on a live sandbox that other parts wait on is an increment of its own, so that the Planner can put it first.
4. **Dependencies.** For every capability and increment, what it depends on and what it does not: another increment, a control-plane interface, something DevLore or `sbx` must provide, the result of a live test, or a choice the Owner has not made. From those statements the roadmap sets out four lists: the parts that can start at once, because they wait on nothing outside themselves; the parts that share no dependency and can each be a Schedule of their own, worked at the same time by different workers; the parts within one Schedule that can be worked in parallel; and the parts that must follow another, each with the reason. Where two parts are independent only if a live test or an open choice goes one way, the roadmap says so. The lists inform the Planner; they are not an order of work, and they are not the Schedules.
5. **Ownership boundaries and cross-repository dependencies.** For each interface the sandbox shares, the side the sandbox owns and the side it does not. With the control plane, the division is the one the workstation folder's index states, linked to the control plane's roadmap once pull request `#678` puts it on `develop`. Where one of the Owner's five rulings is not yet in the control plane's records, the roadmap names the capability, the ruling, and the record, and marks the increments that wait on the control plane's revision. With DevLore (`NobleFactor/devlore-cli`), it is what the sandbox needs from `writ`, `star`, and the lifecycle interface, the pinned release and a `writ deploy` that stops on an existing file among them (WSB-004, WSB-005). With the SBX requirements under `#458`, it is what the design relies on Docker's `sbx` to do, including each departure from Docker's documented use that the design lists.
6. **Acceptance gates and qualification evidence.** For each capability, the observable gate and the evidence it needs, taken from the design's scenarios Q1 to Q11 and its checks V1 to V8. The five the issue names are covered by name: start-up of a new sandbox with no manual steps, repository provisioning, credential handling, sync at minimal size, and recovery. A scenario the design shares with the control plane is marked joint, and the roadmap says which design states the test.
7. **Open choices.** The ten records are accepted, so the roadmap rests on decisions and not on proposals. What stays open is the design's section 11. For each of its rows, the roadmap names the capabilities and increments that wait on it and those that can proceed without it, and, where the row turns on a live test, what each result changes; the base repository's fall back to clone mode in WSB-003 is the known case. It selects none of them.
8. **Planner handoff.** What the Planner receives and what the Planner returns, in the terms of the workstation roadmap's section 7, with the statement that GitHub Schedules own the committed order.

The roadmap is drafted against the design on `develop` at `5fa65e9`, which this Task's worktree holds, and it names that revision. Coverage is checked by identifier: each of SB1 to SB9, Q1 to Q11, V1 to V8, and WSB-001 to WSB-010, and each row of the design's section 11, is cited where it applies, and the result of that check goes to the Reviewer with the roadmap. The Designer writes the roadmap directly in the worktree, after the Owner directs the start, and builds no generator for it.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- Independence depends on settled interfaces. Two parts can be worked apart only when the interface between them is fixed. Where that interface waits on the control plane's revision to a ruling, on a live test, or on an open choice, the roadmap states the independence as conditional and names what it waits on. It does not assume an answer.
- Showing dependencies without committing an order. The workstation roadmap already uses waves to express dependencies and exit evidence. This roadmap places the sandbox's increments against those waves and gives the reason for every part that must follow another. It gives no dates, estimates, or assignments, which are the Planner's.
- The control plane's roadmap is in an open pull request. The boundaries are written from the accepted sandbox design, the workstation folder's index, and the control plane's documents as `develop` holds them when the roadmap is drafted. If pull request `#678` merges before this Task publishes, the roadmap links the control plane's roadmap and is checked against it first. If the two roadmaps disagree on a boundary, the Owner decides, and the roadmap that is wrong is corrected under its own Task.
- Publication before the review. Phase 3 publishes the roadmap as a pull request before the Reviewer reads it, so that the Owner can read it on GitHub while the Reviewer and the Auditor work; the merge waits on all of them and on CI. The audit of Step 2, in its finding F-07, reads the handbook as review before publication unless the Owner chooses otherwise. The choice is his at the plan review, and Phases 3 and 4 change places if he prefers the review first.
- Step 2's completion record rides in this worktree. After a merge the handbook asks for the results on the issue and then a documentation-only follow-up that brings the plan to `complete`. `git open-branch` opens no branch for a closed issue, so a pull request of its own would need `#650` reopened or a new issue. This worktree changes documents only, so its first commit carries the record, and it reaches `develop` with the roadmap. The alternative, a pull request of its own ahead of this one, is the Owner's to choose.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| The Planner's inputs are complete | For each of the eight areas the issue names, and for each other capability of the accepted design, the roadmap gives the outcome before and after, the capability, useful delivery increments, ownership boundaries, and dependencies | Direct review against the issue's list and the design's sections | `doc/651-sandbox-roadmap` branch |
| Independent, parallel, and sequential work is explicit | Every capability and increment states what it depends on and what it does not. The roadmap lists the parts that can start at once, the parts that can each be a Schedule of their own, the parts within one Schedule that can be worked in parallel, and the parts that must follow another, each with its reason. None of the four is left to inference | The Reviewer derives the four lists from the dependency statements alone and compares them with the roadmap's own lists | `doc/651-sandbox-roadmap` branch |
| Gates are observable | Each capability has an acceptance gate and the evidence it needs, including start-up of a new sandbox with no manual steps, repository provisioning, credential handling, sync at minimal size, and recovery | Traceability to the design's scenarios Q1 to Q11 and checks V1 to V8 | The roadmap and the design |
| Consistent with the design | Each of SB1 to SB9, Q1 to Q11, V1 to V8, and WSB-001 to WSB-010, and each row of the design's section 11, is cited where it applies; nothing contradicts the design; no open choice is selected | Identifier coverage check and side-by-side reading | The roadmap, and the design at `5fa65e9` |
| Each boundary has one owner | Each interface shared with the control plane, DevLore, or the SBX requirements names the side the sandbox owns and the side it does not, agrees with the workstation folder's index, and names each ruling the control plane's records do not yet carry | Direct review; the Owner settles a disagreement | The roadmap, the index, and the control plane's documents on `develop` at publication |
| The roadmap stays within its limits | It holds no committed implementation order, no implementation plan, no selected open choice, and no claim of delivery | Direct review | The roadmap |
| Repository quality gate | `make check` passes as the gate of each publication, and CI's `quality-gate`, `test-macos`, and both `test-windows` jobs pass on the published head | The publication's output and GitHub Actions checks | The worktree and the pull request |
| Review, audit, and acceptance | The Reviewer's findings are closed on recheck, the Auditor's report is in the Owner's hands before the merge if he orders one, and the Owner accepts the roadmap as the Planner handoff | The review and audit records, and a completion comment on `#651` | `NobleFactor/noblefactor-engprod#651` |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the roadmap and the two link updates | A committed revision that passes `make check` | Pending |
| Merge | Yes: the reviewed roadmap merged to `develop` | The Owner's squash merge after the review | Pending |
| Deployment | No: every file this Task changes is a document. If a fix for the gate adds any other file, this row and section 10 change in the same commit | N/A | N/A |
| Verification | Yes: `make check`, CI on the published head, the review and its rechecks, and the Owner's acceptance | Recorded on `#651` | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

<a id="phase-1-review-this-plan"></a>

### 9.1 Phase 1: Review this plan

- [x] The worktree's first script, which the Owner runs, commits this plan and Step 2's completion record on the branch.
- [ ] The Owner reviews this plan at its committed revision and directs the start. Section 12 records his approval, his answers to the four questions it lists, and any change to scope.

<a id="phase-2-draft-the-roadmap"></a>

### 9.2 Phase 2: Draft the roadmap

- [ ] Draft `docs/roadmaps/workstation-sandbox.md` against the design at `5fa65e9`: outcomes, capabilities, delivery increments, ownership boundaries, cross-repository dependencies, gates, evidence, and open choices.
- [ ] For every capability and increment, state what it depends on and what it does not, and set out the four lists of section 5, each part that must follow another with its reason.
- [ ] Add the roadmap to this plan's `documents`, and add its links to `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md`.
- [ ] Check identifier coverage, links and anchors, the one-line prose layout, and spelling.

<a id="phase-3-publish"></a>

### 9.3 Phase 3: Publish

- [ ] Merge `origin/develop` into this branch if it has moved. If pull request `#678` has merged, link the control plane's roadmap and check the boundaries against it.
- [ ] The Owner runs the worktree's script, which stages each file by name and runs `git deliver-pr publish` with the manifest beside the worktree, as the handbook's [PR procedure](../../engineering/procedures/pull-request.md) sets out. Its gate, `make check`, passes, and CI's four jobs pass on the published head. The script then runs `star github plan link`, which gives `#651` its row for the roadmap.
- [ ] Update this plan's phase boxes in the commit that completes each phase.

<a id="phase-4-review-audit-and-rechecks"></a>

### 9.4 Phase 4: Review, audit, and rechecks

- [ ] The Reviewer reviews the published head against section 7. Each finding is corrected, or dispositioned with the Owner, then published and rechecked.
- [ ] The Reviewer derives the four lists from the roadmap's dependency statements alone and compares them with the roadmap's own lists. Every difference is a finding.
- [ ] If the Owner orders an audit, the Compliance Auditor audits the round, and the Owner has its report before the merge.

<a id="phase-5-merge-and-acceptance"></a>

### 9.5 Phase 5: Merge and acceptance

- [ ] The Owner merges in GitHub and runs `git deliver-pr finish`, which records the merge on `#651` and on its Schedule row and closes the branch.
- [ ] The Owner accepts the roadmap as the Planner handoff, and a completion comment on `#651` links the published roadmap and the design revision it was written against, with the evidence the issue lists.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Create: `docs/plans/doc/651-sandbox-roadmap.md` (this plan).
- Modify, in this plan's first commit: `docs/plans/doc/650-design-sandbox.md`, for Step 2's completion record: its status, its milestones, the last two boxes of its Phase 6, the files of its pin commit, and the record of the review, the audit, and the merge.
- Create: `docs/roadmaps/workstation-sandbox.md`.
- Modify: `docs/roadmaps/agentic-developer-workstation.md` and `docs/index.md` (the roadmap's links).
- Modify: this plan's `documents`, which gain the roadmap in the commit that creates it. `star github plan link` refuses a document that is neither on `develop` nor in the worktree, so until that commit `#651`'s table has no row for the roadmap.
- Read and not changed: `docs/architecture/workstation/2-sandbox.md`, `docs/architecture/workstation/2-sandbox.decisions.md`, `docs/architecture/workstation/1-control-plane.md`, `docs/architecture/workstation/1-control-plane.decisions.md`, `docs/architecture/workstation/index.md`, and `kits/workstation/README.md`.
- Not planned: a line for this roadmap in `docs/architecture/workstation/index.md`, which the issue does not list and which pull request `#678` changes.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Nothing on the Schedule blocks this Task: Step 2 closed on 2026-12-07.

The roadmap depends on three things outside this Task. The first is the design, which is accepted and on `develop` at `5fa65e9`. The second is the control plane's side, in pull request `#678`: its roadmap is not on `develop`, and its records do not yet carry five of the Owner's rulings on the sandbox, so the roadmap writes each boundary from the accepted sandbox design and marks what waits on the control plane's revision under `#644`. The third is the workstation roadmap's waves and gates, which this roadmap elaborates for the sandbox and does not redefine.

Two files overlap pull request `#678`: `docs/index.md` and `docs/roadmaps/agentic-developer-workstation.md`. Whichever pull request lands second merges the other's lines.

The roadmap names what the sandbox needs from DevLore (`NobleFactor/devlore-cli`) and from the SBX requirements under [The SBX environment: agents work in Docker SBX sandboxes, the main clones read-only (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458) as dependencies. It changes neither. DevLore's work is its owner's to plan, and nothing in this Task touches `star`, `writ`, or `lore`.

Step 2 left obligations with the Owner, which section 13 of its plan lists. None is this Task's unless he puts it here.

<a id="approval-and-departures"></a>

## 12. Approval and departures

- 2026-12-03: The Owner asked for this roadmap while Step 2 was open: "we need to get all of this in. i need a roadmap so that we can get on with development ASAP." The same day he directed what it must make clear: "the roadmap should be clear on what parts can be done independently (in different schedules) or in parallel (within a schedule)." Section 2 states both as requirements on the roadmap, section 7 as acceptance criteria, and Phases 2 and 4 as items to check.
- 2026-12-03 to 2026-12-05: The Designer drafted this plan and the worktree's first script. Neither was committed or run. The Owner's dispositions of 2026-12-05, as the Reviewer's summary gives them, held this Step: "Do not close `#650` or start `#651` until the Independent Reviewer rechecks the revised PR and the Owner merges it."
- 2026-12-05: The Owner assigned the reviewer of the sandbox's architecture: "you have a new reviewer: agy is now Sandbox Architecture Reviewer."
- 2026-12-07: Both conditions are met. The Reviewer cleared Step 2's last round on 2026-12-06, and the Owner merged pull request `#677` as `5fa65e9`, which closed `#650`. Before this plan's first commit, the Designer revised it to the accepted design: the records are accepted and no longer proposed; the roadmap is written against `5fa65e9`; the control plane's roadmap is in pull request `#678`; the five rulings its records do not yet carry are named; the Compliance Auditor is in section 1; and Step 2's completion record rides in this worktree.

Four questions wait for the Owner at the plan review. Does the Sandbox Architecture Reviewer review this Step? Does the Compliance Auditor audit it before the merge? Is the roadmap published before the review, as Phase 3 has it, or after? And does Step 2's completion record stay in this worktree?

This plan is not yet approved. The Owner's review of its committed revision, and the approval or changes that follow, are recorded here. Until he directs the start, the Designer drafts nothing of the roadmap.

<a id="completion-review"></a>

## 13. Completion review

Pending: the plan review, the roadmap, its publication, the review and its rechecks, the audit if the Owner orders one, the merge to `develop`, and the Owner's acceptance of the roadmap as the Planner handoff. The boxes of Phase 5 can be ticked only after the merge, in the completion record the handbook then asks for.
