---
title: "Plan: Reconcile the workstation sandbox design with the control plane and record its decisions"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/650
status: active
created: 2026-12-01
updated: 2026-12-03
documents:
  - kind: "Enabler feature"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/648"
    text: "Feature: Workstation sandbox design (NobleFactor/noblefactor-engprod#648)"
  - kind: "Schedule"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/652"
    text: "Schedule: workstation sandbox architecture (NobleFactor/noblefactor-engprod#652)"
  - kind: "Draft RFC Task"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/649"
    text: "Draft the workstation sandbox architecture RFC and decision companion (NobleFactor/noblefactor-engprod#649)"
  - kind: "Sandbox RFC"
    path: "docs/architecture/workstation/2-sandbox.md"
    text: "Workstation sandbox (Draft RFC)"
  - kind: "Decision records"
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

# Plan: Reconcile the workstation sandbox design with the control plane and record its decisions

## 1. Role assignments

Owner: David Noble. Participant (Designer): Claude Code. Independent Reviewer: Codex, whose reconciliation review and round 6 handoff of 2026-12-01 start this revision and who rechecks its result. The control plane's Designer is Antigravity; the two Designers agree shared interfaces through the Owner and Codex's reviews. Observers: none.

## 2. Summary and promised result

Revise `docs/architecture/workstation/2-sandbox.md` and `docs/architecture/workstation/2-sandbox.decisions.md` so that the sandbox design and the control-plane design agree on every interface they share, on the drafting basis the Owner set on 2026-12-01. Align the cross-references, and publish a candidate for Codex's recheck and the Owner's disposition of the sandbox decision records.

Scope exclusions: formal acceptance of any record, which follows the Owner's review of the reconciled drafts; edits to the control-plane documents, which belong to [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644); the fix to the shared PR script template, which its Designer delivers with that Task; qualification on a live sandbox, which is a gate for implementation; the roadmap (Step 3, `NobleFactor/noblefactor-engprod#651`); and any change to the kit, scripts, or DevLore. The kit's README comes to `develop` with this Task, at the Owner's direction of 2026-12-01; the kit's other files stay on `feature/sandboxed-workstation`.

## Issue 650

[Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650) is Step 2 of [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652) under [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648). It iterates on the Step 1 draft until the design and its decision records pass independent review and the Owner's disposition.

## 3. Current state

`develop` holds the Step 1 draft from pull request `#654`: the sandbox RFC and ten proposed records, WSB-001 to WSB-010. That draft cites the control-plane documents as they stood at `9c30195`, and its section 11 lists six rows, each beginning "Reconcile", where the two designs differ.

The control-plane design has moved since. Its revision under `#644` adds WCP-008, which puts the authoritative control plane on the sandbox host and gives each sandbox a route to it bound to that sandbox's identity, and WCP-009, which has the host retain every stage, commit, stash, push, and designated draft before the operation reports success. It changes WCP-002, WCP-003, WCP-005, WCP-006, and WCP-007, and it carries a crosswalk from its records to the sandbox's and a set of joint acceptance tests. That revision was uncommitted and still under review when this plan was written.

Codex compared the two designs twice on 2026-12-01. Its round 6 handoff to the sandbox's Designer lists the changes this revision carries.

The Owner set the drafting basis on 2026-12-01, as direction for drafting and not as approval of any record:

- Git: keep the read-only source and its rule against pruning. For the primary repository and every other writable task repository, the sandbox host owns the index, the refs, and the recovery records. The kit's `git` shim and VS Code's `git.path` are the supported paths, and an unsupported client must be unable to report a successful protected change.
- Draft files: protect designated permanent drafts when they are written, including an editor that saves by renaming a temporary file over the target. Writable workspaces stay isolated by schedule.
- Publishing: agents still push authorized topic branches and open pull requests as `noblefactor-agents`. Only the Trusted Publisher on the host holds the push credential. `star` and `gh` in the sandbox get a narrow path for authorized metadata operations, and the choice of its transport stays open.
- Names: keep dotted sandbox names locally, and use the portable hyphenated name with `sbx --cloud`. The run command uses the tunnel name the host reserves.
- Removal: cover the interval between the native export and the pause of the VM. Removing a whole VM needs the Owner's approval.
- Gateway: stage, stash, and draft capture stay available when the remote part is out of reach, and an operation is refused when local capture fails.
- Start-up: protected work waits for readiness after each start.

## 4. Design impact

The Task revises the two sandbox documents and marks no record accepted. Records keep their identifiers; a revised record says what it replaces and keeps the Owner's earlier direction among its alternatives, with its date. The repositories, recovery, identity, naming, and channel records change the most. The design gains designated permanent drafts, a readiness gate, and a removal procedure that matches the control plane's. The trial's evidence, the sizing results, the base layer's deployment, and the editor checks V1 to V8 carry forward unchanged.

## 5. Proposed implementation

Each item names the records and sections it changes and the acceptance case the two designs share.

1. **Protected repositories** (WSB-003, WSB-008, WSB-009; sections 5.2 and 6.2 to 6.4; scenario Q6). Keep the read-only source at `/run/sandbox/source`, the host clone's `gc.pruneExpire never`, and the sync procedure with its evidence. Tell three things apart: the read-only source, the sandbox's own object store that borrows from it, and a protected task's working files, whose index, refs, and recovery records the sandbox host owns. Apply that to the primary repository and to every other writable task repository. Name the kit's `git` shim and VS Code's `git.path` as the supported paths, and state that an unsupported client cannot report a successful protected change, which is to be qualified on the pinned `sbx` release. Acceptance: amend a commit, drop two stashes, and restage part of the index through the shim; remove the guest's access; restore both stashes and the restaged index from the host's records alone. Repeat with local capture unavailable, and require that no unretained change reports success.
2. **Designated permanent drafts** (WSB-009; the storage table in section 5.2, section 6.4; scenario Q6). Add the files a schedule designates as permanent drafts. Each is protected when written: the first version, and the earlier contents before an overwrite, a rename over it, or a deletion. A capture that fails refuses the change. Only the Owner, outside the sandbox, can discard the last copy. Writable workspaces stay isolated by schedule, and the number of mounts is left to implementation. Acceptance: in both kinds of repository, save a draft the way an editor does, by renaming a temporary file over the target; change it; delete it while the sandbox runs; and restore each earlier version from the host with its own digest.
3. **Publishing and identity** (WSB-006; sections 5.5, 6.2, and 11). Keep one identity that is not the Owner, `noblefactor-agents`. Agents push authorized topic branches and open pull requests under it, and only the Trusted Publisher on the host holds the push credential: no key in the sandbox, and no push through a credential the proxy injects. `star` and `gh` get a narrow path for authorized metadata operations; record its two candidate transports without choosing. Keep the separate checks on the scope of the tunnel's sign-in and on whether each subscription sign-in persists. Acceptance: a push without a grant is refused; an authorized push stays recoverable after its branch is gone; and GitHub records the intended identity for a push and for a metadata change.
4. **Names** (WSB-001, WSB-007; section 5.4; scenarios Q7 and Q8). Keep the dotted sandbox name locally and add the portable hyphenated name for `sbx --cloud`. The run command sends the environment's identity and the editor backend's inputs, and it uses the tunnel name the host reserves, in place of the rule in the Step 1 draft. Acceptance: schedule 1000; two devices sharing one backend, and two independent backends; and a tunnel name already registered with the relay.
5. **Removal and replacement** (section 6.5, WSB-009). Replace "push or fetch first, then create again". The kit helps drain activity and export native state; the host holds writes, verifies the export after the pause with nothing running in the guest, and removes a whole VM only with the Owner's approval. Cover the interval between the native export and the pause: a native write acknowledged in that interval survives the replacement, or the replacement stops with the original VM intact. A sandbox or tunnel created again under the same name carries no authority to resume a role. Acceptance: a pending approval restored under its original identity; a canceled removal that returns the original VM to service and invalidates the old approval; and a write attempted between export and pause.
6. **Gateway** (WSB-010; section 5.7; scenario Q10). Name the sandbox's one address `workstation-gateway`. Record the two candidate transports, a listener on the host authenticated for each sandbox with a credential bound to its current VM, or a direct link between VM and host, and leave the choice to qualification on the pinned `sbx` release. The host identifies the caller and refuses a VM that has been replaced. Stage, stash, and draft capture complete on the sandbox's own host without a commit grant, also when the remote part is out of reach, and are refused when local capture fails. An authorized topic push works while the Owner's device is disconnected, if GitHub and the local publisher are reachable. Acceptance: a second sandbox, a retired credential, an unreachable remote authority, and a sleeping laptop, with the allow rule, the caller's identity, and the observed result each checked separately.
7. **Start-up and readiness** (WSB-002, WSB-004, WSB-005; sections 5.1 and 6.1; scenarios Q1 and Q9). State where the base layer comes from, and have start-up report the commit it deployed and the versions of its tools. Protected work waits for a readiness signal after each start, including when Docker's start-up hooks are slow or fail. Scenario Q9 tells apart a sandbox that stays up after its last viewer leaves from the Owner's idle timeout, which the control plane applies.
8. **Policy and retention** (WSB-002, WSB-010; sections 5.1 and 8). The kit's allow list and the gateway's rule become inputs to the control plane's egress policy, which keeps the order of precedence. Recovery records, telemetry, and Docker's proxy logs have separate retention.
9. **Records and cross-references** (section 9 and the decision companion). Each revised record names the control-plane records it meets, by identifier and with links that survive a renamed heading: WSB-001 and WSB-007 with WCP-005; WSB-002 with WCP-007; WSB-003 and WSB-008 with WCP-003 and WCP-009; WSB-004 and WSB-005 with WCP-005; WSB-006 with WCP-006 and WCP-009; WSB-009 and removal with WCP-002, WCP-003, and WCP-009; and WSB-010 with WCP-007 and WCP-008. Add the sandbox documents to the workstation folder's index and to `docs/index.md`, add the cross-reference in `docs/architecture/agentic-developer-workstation.md`, and mark the Step 1 plan complete with its merge evidence.

## 6. Alternatives and challenges

- The shim cannot be the protection. Root in the sandbox can run any Git binary, so what protects a stage or a stash is that the host owns the index and the refs. The design has to say what an unsupported client sees, and nobody has shown that on `sbx` yet.
- Borrowing objects and host-owned metadata have to fit together. The sizing results in WSB-008 came from a clone whose metadata lived in the sandbox. The revision states which of them still hold and which need a new measurement.
- The control-plane revision is still moving. This revision works against the control-plane documents on `develop` when the repository work starts. If that revision has not merged by then, records are cited by identifier, shared files are left alone, and the links are checked again at the recheck.
- The Owner's earlier directions that this basis replaces are kept as dated alternatives: agents' Git working directly in writable clones, agents holding the push credential, and a tunnel name computed by the run command.
- Protecting draft files needs a writable filesystem that the host controls. It belongs to one schedule, so it fits the rule that schedules share nothing writable.

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Every handoff item is carried | Each row of Codex's round 6 handoff maps to a revised section and record | Traceability review against the handoff | `doc/650-design-sandbox` branch |
| The joint acceptance cases match | The sandbox design states the three joint cases as the control plane does: two dropped stashes and a restaged index restored without the guest; an overwritten draft restored before removal; and pending work kept across a replacement, or the original VM resumed | Side-by-side reading of both designs' scenarios | Both designs' RFCs |
| No competing definitions | Each shared interface has one home, and the other design links to it; every link resolves | Link and anchor check, and direct review | `doc/650-design-sandbox` branch |
| Decision records to standard | Every record keeps its identifier, stays `proposed`, names the control-plane records it meets, and keeps replaced directions as dated alternatives | Direct inspection and `make check` | `doc/650-design-sandbox` branch |
| Repository quality gate | `make check` passes, and CI's `quality-gate`, `test-macos`, and both `test-windows` jobs pass on the pushed commit | Command output and GitHub Actions checks | Local worktree and the pull request |
| Independent review and disposition | Codex rechecks the candidate, and the Owner accepts or dispositions each WSB record | Review record and a comment on `#650` | `NobleFactor/noblefactor-engprod#650` |

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes: the revised RFC, decision records, and cross-references | Committed revision passing `make check` | Revised and independently reviewed; the edits to the three shared files are complete in the candidate for pull request `#655` |
| Merge | Yes: the reviewed design merged to `develop` | Owner squash-merge after the recheck | Pending |
| Deployment | No: documentation only | N/A | N/A |
| Verification | Yes: `make check`, CI on the pushed commit, Codex's recheck, and the Owner's disposition | Recorded on `#650` | Pending |

## 9. Implementation phases

### 9.1 Phase 1: Revise the RFC and its decision records

- [x] Revise `docs/architecture/workstation/2-sandbox.md` for items 1 to 8.
- [x] Revise `docs/architecture/workstation/2-sandbox.decisions.md`: the records items 1 to 8 name, all still `proposed`.
- [x] Update this plan's phase boxes in the commit that completes Phase 1.

### 9.2 Phase 2: Align the records and cross-references

- [x] Carry out item 9: the mapping to the control-plane records, the indexes, and the parent design's cross-reference.
- [x] Mark `docs/plans/doc/649-draft-sandbox-rfc.md` complete with the merge evidence of pull request `#654`.

### 9.3 Phase 3: Verify and publish for the recheck

- [x] Run `make check`, and verify links and anchors against the control-plane documents, one-line prose layout, and the YAML decision footers.
- [ ] Publish the pull request through the Owner-run PR script, and verify CI on the pushed commit.

## 10. Files and related assets

- Create: `docs/plans/doc/650-design-sandbox.md` (this plan).
- Modify: `docs/architecture/workstation/2-sandbox.md`.
- Modify: `docs/architecture/workstation/2-sandbox.decisions.md`.
- Modify: `docs/plans/doc/649-draft-sandbox-rfc.md` (status and merge evidence).
- Create on `develop`: `kits/workstation/README.md`, the kit's README, brought from `feature/sandboxed-workstation` and updated to the design.
- Modify: `docs/architecture/workstation/index.md`, `docs/index.md`, and `docs/architecture/agentic-developer-workstation.md`.

## 11. Dependencies, overlaps and blockers

Step 1 (`NobleFactor/noblefactor-engprod#649`) blocks this Task until pull request `#654` merges; the repository work starts from `develop` after that. The Task depends on the control plane's revision under `#644` for the shared interfaces, and it overlaps that revision in three files: the workstation folder's index, `docs/index.md`, and the parent design. To avoid conflicting edits, this Task changes those files only after that revision is on `develop`. Pull request `#653` put the second round of that revision, and the index, on `develop` on 2026-12-01, and this Task changed the three files on 2026-12-02. The later rounds are in pull request `#656`, open on that day; it changes the parent design too, in a different paragraph. The design's section 11 holds the recheck that follows its merge. Qualification on a live sandbox stays open for implementation: the shim's refusal of unsupported clients, the gateway's transport, and the draft mount. Step 3 (`NobleFactor/noblefactor-engprod#651`) remains blocked by this Task.

## 12. Approval and departures

- 2026-12-01: Codex published its reconciliation review of the Step 1 draft and its round 6 handoff for this Task.
- 2026-12-01: The Owner accepted the control plane's answers on Git, draft files, publishing, and names as the basis for this revision ("Use all four as the basis for the #650 revision. This settles the direction for drafting. Formal approval of the WCP and WSB decision records comes after we review the reconciled drafts"), added the directions on removal, the gateway, and readiness recorded in section 3, and directed this plan ("Please draft the #650 plan now. Start the repo work from `develop` after #654 merges").
- 2026-12-01: The Owner merged pull request `#654` and ran this worktree's first script, which committed this plan at `c1eaf40`. The Designer started the revision on the direction above.
- 2026-12-01: The Owner directed that the kit's README, uncommitted in the main clone, be checked in and included in this revision ("check it in", then "we'll include it in the #650 revision"). The Designer committed it there as `c419d26` on `feature/sandboxed-workstation`. This revision brings the file to `develop` and updates it to the design; the kit's other files stay on that branch. That departs from this plan's first scope, which left the README for that branch.
- 2026-12-01: Item 9 is done in part. The design's section 9 and each record name the control-plane records they meet, and the Step 1 plan is marked complete. The workstation folder's index, `docs/index.md`, and the parent design are untouched, because the control plane's revision in pull request `#653` had not merged.
- 2026-12-01: Codex rechecked the revision in this worktree and found one mismatch with the control plane and two qualification edits. The revision now says that a sandbox paused for replacement stays paused after a failed verification or a cancel until the Owner explicitly resumes it; scenario Q11 has the two outcomes; scenario Q6 defers to the control plane's Q3 as the one statement of the recovery test; scenario Q5 adds a schedule read and a pull request write that must succeed as `noblefactor-agents`; and section 5.5 says that no credential of the Owner's for GitHub's repositories is stored for a sandbox. Start-up readiness, including a failed hook, is exercised by this design's scenario Q1.
- 2026-12-01: Codex published its independent review of this revision: every earlier finding closed, the revision is ready to publish, and six corrections should land before the merge. All six are made: the kit's README tells the prototype from the design on the workspace file, native sessions, and sign-ins, and names the prototype's branch for its build; the control plane is said to verify and enforce the Owner's approval of a removal; section 11 gains the environment file's location, what `writ deploy` does with an existing file, and the two remaining prototype checks; the gateway is shown for either transport; "the Step 1 draft" is defined and WSB-005 names WCP-006; and scenario Q1 adds a delayed start-up hook.
- 2026-12-01: The Owner ran the PR script. It opened pull request `#655` with five files, and all four CI checks passed on `5efe6ce`. Its merge of `develop` brought in the control-plane documents as pull request `#653` had merged them, as `e1ec587`: the second round of the control plane's revision, and the workstation folder's index with it. The later rounds, which this design relies on, were not in that merge; they are in pull request `#656`.
- 2026-12-02: With the index on `develop`, the Designer did the rest of item 9. The workstation folder's index, `docs/index.md`, and the parent design now reference the sandbox design, and the index no longer says the kit's README is absent from `develop`. The links into the control-plane documents resolve against `develop` and against pull request `#656`.
- 2026-12-02: Codex reviewed the candidate of eight files and reported three findings, and the Owner directed that they be applied with the three shared-file edits kept. All three are applied. The control plane's history is stated as it is: pull request `#653` merged only the second round, and the later revision, with the Q3 and Q4 tests that scenarios Q6 and Q11 share, is in pull request `#656`, open on 2026-12-02. Section 11 of the design keeps that dependency, and scenarios Q6 and Q11 are checked against the control plane's Q3 and Q4 on `develop` once it merges. The gateway's qualification is stated for each transport in section 5.7, scenario Q10, section 11, and WSB-010: the Docker allow rule scoped to the sandbox and the proxy's log for a TCP listener, the host's record of the authenticated channel for a direct link, and for both the caller's identity, the observed result, the refusal of a second sandbox and of a retired VM, and local capture during a remote outage. That refines item 6's acceptance, which named the allow rule for both. The index says that it links both designs and which owns each side of a shared interface. Qualification on a live sandbox stays open.
- 2026-12-02: Codex rechecked the candidate: all three findings are closed, and it is ready to publish. Three items remained, and each is done. The PR script had accepted whichever CI jobs GitHub had reported. Its first correction, the four jobs by name on the pushed commit, failed Codex's next recheck: one job passing in a new run and three in an older run of the same commit read as four passes. The script now rests readiness on one run: of the `pull_request` runs of `.github/workflows/ci.yaml` for pull request `#655` at the pushed commit, the one whose current attempt started last. It waits for that attempt to complete, requires it to have succeeded, requires each of the four jobs to have passed in that attempt's complete list, and reads the run, its attempt, and the pull request's head again before it reports readiness; each of those reads runs under the script's timeout. The Designer ran the gate's own text against canned GitHub responses, 47 cases under Bash 5.3 and under macOS's Bash 3.2, with the same results. It reported readiness only where that run's current attempt had completed with all four jobs passing, after waiting where the run was in flight, and a rerun of only the failed jobs passed on its second attempt's list. It stopped without reporting readiness in every other case: a job missing or failing; a run or a queued rerun still in flight behind check names that already pass, including the mixed runs Codex reproduced; passing jobs of the same names in another workflow; a list of jobs or of runs short of its stated count; a rerun, a second run, or a new head arriving during the last reads; and a read that stalled or failed. The earlier gate reported readiness on the same responses in the mixed-run, queued-rerun, and other-workflow cases. Against GitHub itself, read-only, the same text accepted run `46803102333` on `5efe6ce` and attempt 2 of run `46757422133`, a rerun of one failed job. These tests do not exercise CI on the eight-file head, which first runs when the Owner runs the script. Pull request `#655`'s description now says that it merges after pull request `#656` lands on `develop` and scenarios Q6 and Q11 are rechecked against the control plane's Q3 and Q4. A link to VS Code's documentation in the parent design, which predates this Task, now carries its heading's real fragment. The parent design's decision companion holds the same link; it is outside this pull request's eight files and is not changed here.
- 2026-12-03: Codex rechecked the PR script's CI gate and held part one. The four-job check stayed within one run and attempt; the false readiness that remained was in choosing the run. With two runs of pull request `#655` at the pushed commit whose current attempts had the same start time, or with a queued competitor that had none, the script broke the tie by run number, which a rerun does not change, judged the green run, and reported readiness while the other attempt was still running; its last reads repeated the choice and agreed with it. Codex also found that each phase restarted the clock, so that one sequence reported readiness 32 minutes 4 seconds in, and that the first read of the pull request's head after the push had no time limit. The Owner directed the correction, limited to part one, its tests, and this entry. The script now treats as able to judge the head every run that could hold the current attempt: each with the latest start time, each whose start time is absent or malformed, and each not yet completed, whatever its start time. It waits for all of them to complete, requires all of them to have succeeded with the four jobs passing in each attempt's own list, and before it reports readiness computes them again by the same rule and requires them to be the ones it judged. One limit of 30 minutes now starts before the first read of the pull request after the push and covers every phase, each read of GitHub runs for at most a minute or what is left of the limit, and readiness is not reported once the limit has passed. The Designer wrote 29 regression cases before the correction and ran them against the script as Codex reviewed it: 23 did not give the expected result, among them readiness reported at once in each of Codex's two fixtures, at the first selection and at the last reads, readiness at 32 minutes 5 seconds, and a first read of the pull request that nothing stopped. Against the corrected script, the 47 cases of 2026-12-02 and the 29 new ones gave the expected result under macOS's Bash 3.2 and under Bash 5.3, the same per case: readiness only where the attempt that judges the head was not in doubt and had passed, a rerun of only the failed jobs included, or where every attempt that could judge it had passed; and a wait or a stop in every other case. Codex rechecked that correction the same day and held part one on one case. Its two fixtures and the 30-minute limit were closed, and the wait for unfinished runs and the rule that a later passing run supersedes a completed, strictly earlier failure were to be kept; but a start time of the right shape that names no real date still ordered runs. A completed, failed run dated November 31 was ordered before a green run of December 2 and left out, at the first selection and when it first appeared during the last reads, and a green run dated December 32 was ordered after a failed run with a real start time; each reported readiness under both shells. The script now takes a start time as known only when jq parses it as a UTC time and writes back the very text GitHub listed, and treats any other as unknown under the rule it already had. The Designer added Codex's three fixtures as cases before that correction, and against the script Codex had rechecked each reported readiness under both shells. Against the corrected script each stops under both shells, the first and third on the failed run and the second on the changed set of runs, while the control, an earlier failure and a later green run that both have real start times, still reports readiness. All 79 cases, the 47, the 29, and these three, gave the expected result under macOS's Bash 3.2 and under Bash 5.3, run side by side, the same per case. These tests used canned GitHub responses only, as the Owner directed, and do not exercise CI on the eight-file head. Codex's rechecks also note that part two can write to GitHub before it checks that the checkout is clean and at the merged head; the Owner limited these corrections to part one, so part two is unchanged and that note is open. The script is not run until Codex rechecks it, pull request `#655` keeps its condition on pull request `#656`, and this Task stays open.

## 13. Completion review

Pending: the revision, Codex's recheck, the Owner's disposition of the sandbox records, and the merge to `develop`.
