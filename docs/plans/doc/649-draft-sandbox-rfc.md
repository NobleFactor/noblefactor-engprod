---
title: "Plan: Draft the workstation sandbox architecture RFC and decision companion"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/649
status: complete
created: 2026-12-01
updated: 2026-12-01
documents:
  - kind: "Enabler feature"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/648"
    text: "Feature: Workstation sandbox design (NobleFactor/noblefactor-engprod#648)"
  - kind: "Schedule"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/652"
    text: "Schedule: workstation sandbox architecture (NobleFactor/noblefactor-engprod#652)"
  - kind: "Draft sandbox RFC"
    path: "docs/architecture/workstation/2-sandbox.md"
    text: "Workstation sandbox (Draft RFC)"
  - kind: "Draft decision records"
    path: "docs/architecture/workstation/2-sandbox.decisions.md"
    text: "Workstation sandbox decisions"
  - kind: "Control-plane RFC"
    path: "docs/architecture/workstation/1-control-plane.md"
    text: "Workstation control plane (Draft RFC)"
  - kind: "Control-plane decisions"
    path: "docs/architecture/workstation/1-control-plane.decisions.md"
    text: "Workstation control plane decisions"
  - kind: "Workstation architecture"
    path: "docs/architecture/agentic-developer-workstation.md"
    text: "Agentic developer workstation"
---

# Plan: Draft the workstation sandbox architecture RFC and decision companion

## 1. Role assignments

Owner: David Noble. Participant (Designer): Claude Code. Reviewers: formal design review happens in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650) after this draft merges to `develop`, with an Independent Reviewer the Owner assigns. Observers: none.

## 2. Summary and promised result

Publish the initial draft of the workstation sandbox architecture RFC at `docs/architecture/workstation/2-sandbox.md` and its companion decision records at `docs/architecture/workstation/2-sandbox.decisions.md`, passing `make check`, and merge them to `develop` as the baseline for formal review in Step 2 (`NobleFactor/noblefactor-engprod#650`) and the implementation roadmap in Step 3 (`NobleFactor/noblefactor-engprod#651`).

Scope exclusions: Owner approval of the decisions; the reconciling edits to `docs/architecture/workstation/1-control-plane.decisions.md` and the other cross-references (Step 2, `NobleFactor/noblefactor-engprod#650`); the roadmap (Step 3, `NobleFactor/noblefactor-engprod#651`); running the VS Code checks in a sandbox; and any change to the kit, `sbxenv.yaml`, scripts, DevLore, or the trial's sandboxes.

## Issue 649

[Draft the workstation sandbox architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#649`)](https://github.com/NobleFactor/noblefactor-engprod/issues/649) is Step 1 of [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652) under [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648). It puts a committed draft on `develop`, so that formal review and iteration in Step 2 work against a versioned baseline.

## 3. Current state

`docs/architecture/agentic-developer-workstation.md` states the workstation's goals, boundaries, and interactions without choosing mechanisms. `docs/architecture/workstation/1-control-plane.md` and its decision companion, drafts on `develop` under review in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644), propose three records the sandbox design meets: WCP-003 models a workspace as a top-level resource with four SBX modes and `.git` isolation; WCP-005 derives sandbox and tunnel names from the schedule key as lowercase letters, digits, and hyphens, with no periods, at most 63 characters, and a hash suffix when truncated; and WCP-006 keeps API keys and machine tokens on the host, injected by the sandbox proxy.

The prototype is on the pushed, unmerged branch `feature/sandboxed-workstation` of Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`), not on `develop`. Its `kits/workstation/` declares a workload kit with a network allow list and `Start-CodeTunnel` at startup. Its `sbxenv.yaml` pairs `agent: shell` with that workload kit, although Docker documents one workload per sandbox, plus mixins.

The sandbox trial for `NobleFactor/noblefactor-engprod#551` and a throwaway clone-mode sandbox, both on 2026-11-30, verified these facts with sbx 0.54.1:

- Clone mode mounts the host repository read-only at `/run/sandbox/source` and clones it inside the sandbox at the source's own path. The clone starts as a full copy (18,712 KiB for noblefactor-engprod) and borrows what it later fetches from the host's objects. A `git gc` inside the sandbox drops its copies: a 7,848 KiB test clone fell to 24 KiB with its history intact.
- With git's defaults on the host, a plain `git gc` deleted a commit the sandbox had borrowed, once the host's branch was gone and the objects were more than two weeks old. That broke the sandbox's branch and every later fetch there until the branch was deleted. `gc.pruneExpire never` on the host clone prevented it; a hand-run `git gc --prune=now` still deletes.
- sbx adds a `sandbox-<name>` remote to the host clone while the sandbox runs, and keeps the `refs/sandboxes/<name>/*` refs it fetched.
- `uname -n` inside the sandbox is the sandbox's name, so the kit's startup needs the tunnel name passed in. The tunnel `551-8555f83c3d199326` connected once the Owner signed in.
- A sandbox stops when no session keeps it running. Docker documents the kit capability `long-running@1` for this.
- SSH to `ssh.github.com` on port 443 passes through sbx to GitHub untouched.
- star's GitHub commands come from the `base` layer and need a GitHub token; with none stored for the sandbox, GitHub refused them (401).

The research report on Git data protection in Docker Sandboxes (revised 2026-11-30, held outside this repository) states the Owner's recovery requirement: anything an agent stages, commits, stashes, or pushes stays recoverable, even if the agent later overwrites or deletes it.

## 4. Design impact

The Task creates two draft architecture documents that elaborate `docs/architecture/agentic-developer-workstation.md`, and it changes no existing document. Every choice is recorded with `status: proposed` and `approved_by: null`. Where a sandbox record differs from WCP-003, WCP-005, or WCP-006, it names the record it would supersede or amend; the matching edits to `docs/architecture/workstation/1-control-plane.decisions.md` belong to Step 2.

## 5. Proposed implementation

Author two documents that conform to `docs/standards/documentation.md`: US English, Google style, arc42 sections per `docs/templates/design.md`, one physical source line per prose paragraph, hierarchical numbering, frontmatter, and ordered YAML decision footers per `docs/templates/decision.md`.

`docs/architecture/workstation/2-sandbox.md` (`type: RFC`, `status: Draft`), with the section structure of `docs/architecture/workstation/1-control-plane.md`, describes what a schedule's sandbox holds and how it comes up at run time:

- The kit: one workload with mixins, its startup, `long-running@1`, and its network allow list.
- The repositories: one through `sbx` clone mode, and the rest cloned inside the sandbox from their origins, a local path standing for its origin's URL.
- noblefactor-engprod as the `base` writ layer: always present without being named on the run command line, and deployed by `writ deploy` at every start.
- The names, every one derived from the schedule key: the sandbox; the tunnel, `<number>-<the first 16 hex digits of the SHA-256 of "<key>@<the host's uname -n>">`; and the workspace file, `/home/agent/Workspace/<account>/<repository>-<number>.code-workspace`.
- Start-up: everything done when the sandbox runs, with no manual steps.
- The agents' GitHub identity and credentials: one identity for every agent, without pull-request approval rights.
- The editor tunnel and VS Code integration: the Owner reaches one sandbox from any of their machines, and each agent's companion extension (Claude Code, Codex, opencode, and agy) runs in the sandbox's VS Code Server and pairs with its agent inside the sandbox.
- Minimal-size sync: pull on the host from GitHub, then in each sandbox pull the branch from `/run/sandbox/source` and run `git gc`, with `gc.pruneExpire never` on the host clone.
- Recovery of staged, committed, stashed, and pushed work.

`docs/architecture/workstation/2-sandbox.decisions.md` (`status: draft`) records each choice as `WSB-001` onward, all `proposed`, with context, alternatives, consequences, and evidence. These open Owner choices are recorded with their alternatives rather than settled:

- Which repository takes clone mode: the schedule's own, or always noblefactor-engprod.
- Which host clone serves as the clone-mode source: the Owner's layer clone, or a dedicated clone the sandboxes share.
- The agents' identity: a `noblefactor-agents` machine user whose SSH key the host fetches from the vault and copies in at run time, used over port 443; or a GitHub App used over HTTPS, whose hour-long installation tokens the host mints and refreshes with cron or launchd.
- The sandbox name's form, against WCP-005.
- How recovery points are retained, starting from the research report's recommendation.

The VS Code specifics in the Owner's elaboration, such as extension identifiers, the Marketplace and VS Code Server hosts the allow list needs, and how each extension pairs with its agent, appear as checks to run in a sandbox, not as decisions.

## 6. Alternatives and challenges

- Docker documents VS Code through Remote-SSH to `<name>.sbx`, which reaches a sandbox only from the host that runs it. The Owner keeps the tunnel because they work on one sandbox from at least three machines.
- sbx gives clone mode to the primary workspace only; extra workspaces are direct mounts. The Owner chose one clone-mode repository and clones from origins for the rest (2026-11-30).
- Clone mode's first step copies the whole repository. The sandbox borrows from the host only after a `git gc`, and a borrowed object pruned on the host breaks the sandbox's clone. The design states the minimal-size sync procedure and the host clone's `gc.pruneExpire never` for this.
- SSH agent forwarding would give every agent the Owner's identity; the Owner ruled it out. A key or token copied into the sandbox is readable by every agent there, while WCP-006 keeps machine tokens on the host. The identity record states which alternative fits WCP-006 and which amends it.
- WCP-005's lowercase names without periods differ from the trial's sandbox name, `NobleFactor.noblefactor-engprod.551`, which sbx accepted. The tunnel rule's lowercase hex digits and hyphen fit WCP-005's characters but add the host's name to the hash.
- WCP-003's four workspace modes narrow to one clone-mode repository plus clones from origins.
- The VS Code specifics are unverified, and the Owner has questioned some of them. Recording them as checks keeps them out of the decisions until a sandbox confirms them.

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Complete arc42 draft RFC | `docs/architecture/workstation/2-sandbox.md` covers the kit, repositories, the `base` layer and its deployment, naming, start-up, credentials, editor access and VS Code integration, sync, and recovery | Direct review of the committed file | `doc/649-draft-sandbox-rfc` branch |
| Decision companion to standard | `docs/architecture/workstation/2-sandbox.decisions.md` uses ordered YAML footers; every record is `proposed` and names any WCP record it would supersede or amend | Direct inspection and `make check` | `doc/649-draft-sandbox-rfc` branch |
| Trial facts carried with their evidence | Each fact verified in the trial is stated with how and when it was observed, and the VS Code specifics are listed as checks | Direct review of the committed files | `doc/649-draft-sandbox-rfc` branch |
| Repository quality gate | `make check` passes, and CI's `quality-gate`, `test-macos`, and `test-windows` jobs pass | Command output and GitHub Actions checks | Local worktree and PR against `develop` |
| Published to `develop` | PR squash-merged to `develop` with the required `Signed-off-by:` and `Assisted-by:` trailers | Merged PR URL and `mergeCommit.oid` | `NobleFactor/noblefactor-engprod` `develop` |

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the draft RFC and decision companion | Committed revision passing `make check` | Done: `25dec0b` and `60141c0` |
| Merge | Yes: the Task publishes the draft to `develop` | Owner squash-merge of the PR closing `#649` | Done: pull request `#654` merged as `e60dae1` on 2026-12-02 (UTC) |
| Deployment | No: documentation only, with no layer or binary change | N/A | N/A |
| Verification | Yes: `make check` and CI on the merged revision | Local and CI results recorded on `#649` | Done: all four CI checks passed on the pull request head `60141c0` and on the landed commit `e60dae1` |

## 9. Implementation phases

### 9.1 Phase 1: Draft the RFC and decision companion

- [x] Author `docs/architecture/workstation/2-sandbox.md` (`type: RFC`, `status: Draft`).
- [x] Author `docs/architecture/workstation/2-sandbox.decisions.md` (`status: draft`).
- [x] Update this plan's phase boxes and document list in the commit that completes Phase 1.

### 9.2 Phase 2: Verify and publish the PR to `develop`

- [x] Run `make check` and verify frontmatter, spelling, one-line prose layout, links and anchors, and the YAML decision footers.
- [x] Publish the PR targeting `develop` (closing `#649`) through the Owner-run PR script, and verify CI passes on the published head.

## 10. Files and related assets

- Create: `docs/plans/doc/649-draft-sandbox-rfc.md` (this plan).
- Create: `docs/architecture/workstation/2-sandbox.md` (draft RFC).
- Create: `docs/architecture/workstation/2-sandbox.decisions.md` (draft decision companion).
- Modify: `docs/guides/pr-script-template.md` (the Bash PR script runs its gate only when something is staged; an emergency fix the Owner directed on 2026-12-01, outside this Task's first scope).

## 11. Dependencies, overlaps and blockers

No upstream blockers. This Task is Step 1 of Schedule `#652` and unblocks Step 2 (`NobleFactor/noblefactor-engprod#650`) and Step 3 (`NobleFactor/noblefactor-engprod#651`). It overlaps [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644), which is revising WCP-003, WCP-005, and WCP-006 in another worktree: the draft cites those records as they stand on `develop`, and Step 2 reconciles them with whatever `#644` merges. The prototype is not on `develop`, so the draft links it by absolute URL on `feature/sandboxed-workstation`.

## 12. Approval and departures

- 2026-11-30: The Owner agreed the paths `docs/architecture/workstation/2-sandbox.md` and `docs/architecture/workstation/2-sandbox.decisions.md`, directed Schedule `#652` in the form of `#642`, added the VS Code integration requirement, and directed a draft for review ("add the requirements and let's prepare a draft for review").
- 2026-12-01: The Owner asked for this worktree's first script ("give me a script to run") and ran it. It committed this plan at `c7f428a` and set `#649` In progress. `star github plan link` refused `#649`, because the two draft documents did not exist yet; it runs again once they are committed.
- 2026-12-01: The Owner directed the draft to start ("go").
- 2026-12-01, departures in the draft, for the Owner's review:
  - It names the key's parts `<github-account>`, `<repository>`, and `<schedule>`, as the Owner directed for the kit's README on 2026-11-29, where this plan writes `<account>` and `<number>`.
  - WSB-001 proposes the dotted sandbox name the Owner preferred on 2026-11-29, where this plan lists the name's form as open. It still differs from WCP-005.
  - It records a finding this plan did not anticipate: the VS Code CLI allows a tunnel name of at most 20 characters, and the tunnel rule gives 21 for a four-digit schedule number.
  - It records a second way to refresh a GitHub App's token, found in Docker's documentation: `sbx` can resolve a secret from a host command and cache it, with no scheduled job.
  - It dates the trial and the Owner's statements in Pacific time, all on 2026-11-29 or 2026-11-30, where this plan's first revision gave the trial as 2026-11-30 to 2026-12-01.
- 2026-12-01, the Owner's directions while reviewing the draft:
  - The workspaces constraint says that the design uses no `sbx` extra workspaces and shares nothing writable between schedules ("It's aok to share read-only repos across schedules. I think there are problems with sharing read-write repos across schedules").
  - A tenth record, WSB-010, gives each sandbox one channel to the control plane through its own host ("The host-side proxy is logically the control plane. It should be true that a sandbox can reach the control plane wherever the control plane runs"). The design gains goal SB9, section 5.7, and scenario Q10 for it.
- 2026-12-01: Codex reviewed the draft against the control plane's revision in progress under `#644`. It found the draft publishable as an initial draft and listed what Step 2 must reconcile. On the Owner's direction ("yes"), the draft now says that it cites the control-plane documents on `develop`, drops a link that the revision would break, and lists six differences between the two designs in section 11, four of which need the Owner's choice.
- 2026-12-01: The Owner directed that WSB-003 record the rule on sharing repositories between schedules, that the trial's dates in the text of `#649` be corrected to 2026-11-30, and that the PR script be prepared ("Prepare the PR script").
- 2026-12-01: The PR script's first run opened pull request `#654`; CI's `test-macos` failed on the timing flake tracked in `#640`, and its second run repeated `make check` with nothing new to commit. The Owner directed an emergency fix in this worktree ("update the template while you're at it. I don't want this coming up again", then "make the change. do the commit. push the change. wait for ci to complete"). The Bash PR script template now runs its gate only when something is staged, and the fix rides in this pull request. On that direction the Designer made the commit and the push for it.

## 13. Completion review

Complete. The Owner merged pull request `#654` as `e60dae1` on 2026-12-02 (UTC); `#649` closed with it. CI passed on the pull request head `60141c0` and on the landed commit. The landed commit carries both trailers. Formal review and the reconciliation with the control plane continue in Step 2 (`NobleFactor/noblefactor-engprod#650`).
