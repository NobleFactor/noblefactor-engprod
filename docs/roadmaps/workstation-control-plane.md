---
title: Workstation control-plane implementation roadmap
type: Roadmap
status: Approved
created: 2026-12-05
updated: 2026-12-20
task: NobleFactor/noblefactor-engprod#645
---

# Workstation control-plane implementation roadmap

[Workstation design](../architecture/workstation/index.md) · [Accepted RFC](../architecture/workstation/1-control-plane.md) · [Accepted decisions](../architecture/workstation/1-control-plane.decisions.md)

David Noble is the Owner. This roadmap guides [Schedule A](https://github.com/NobleFactor/noblefactor-engprod/issues/657) and [Schedule B](https://github.com/NobleFactor/noblefactor-engprod/issues/659). **The first useful increment is a recoverable role session on a pinned SBX host.** A developer can disconnect, return to the same conversation, and recover work already acknowledged by the host.

## 1. Starting point and destination

The accepted design specifies the wire contract, role and runtime lifetimes, authority, and recovery. The implementation must demonstrate those contracts on installed hosts. The end state is an always-awake control plane serving one or more sandbox hosts, each with a local service and recovery writer. A developer can control work from desktop or iPad, move between short-lived PRs within a durable Schedule, recover unfinished work, and use DevLore to operate and upgrade the installation.

This is Step 3 of the control-plane architecture Schedule. The parent workstation roadmap owns waves G0–G6. The sandbox roadmap owns kit, mount, and sandbox-platform delivery. Its linked deliverables and the archive and DevLore dependencies below retain their existing owners. [Roadmap Task #645](https://github.com/NobleFactor/noblefactor-engprod/issues/645) · [Design Task #644](https://github.com/NobleFactor/noblefactor-engprod/issues/644) · [Architecture Schedule #642](https://github.com/NobleFactor/noblefactor-engprod/issues/642) · [Parent roadmap](agentic-developer-workstation.md) · [Sandbox roadmap Task #651](https://github.com/NobleFactor/noblefactor-engprod/issues/651)

**Design baseline.** David Noble accepted WCP-001 through WCP-009 on December 5, 2026, and WCP-010 on December 19, 2026. The [control-plane decisions](../architecture/workstation/1-control-plane.decisions.md) record the disposition of the first nine under [#644](https://github.com/NobleFactor/noblefactor-engprod/issues/644), and of WCP-010 under [#698](https://github.com/NobleFactor/noblefactor-engprod/issues/698). The [qualification requirements](../architecture/workstation/1-control-plane.md#10-quality-requirements) define the evidence for implementation.

## 2. Delivery increments and acceptance

| Wave | Deliverable and prerequisites | Evidence the Owner can inspect |
| --- | --- | --- |
| 0 · Planning | Reconcile the accepted design, ownership and gate evidence with the two Schedule proposals. | Independent review of [#645](https://github.com/NobleFactor/noblefactor-engprod/issues/645) and separate Owner disposition of the roadmap and proposed Schedules. |
| 1 · Roles in SBX | A1 qualifies a host and kit, A2 builds the Go core, B1 builds local protected Git and draft recovery. Those three can start independently. A2g joins host and service. A3 then uses A2g and B1 for the first three-role demonstration. | Run the same operation, retry and collection watch over typed gRPC and REST/SSE on a standalone, host-local HTTP/2 cleartext Unix socket. On installed SBX, record three separate role bindings, bounded work, initial creation, restart and reattachment to the original native ID. Recover a staged change, dropped stash and overwritten draft. Record version, evidence and gaps by host. |
| 2 · Multi-device control | A2r builds human access against contract stubs. A5, A7, A8, B4 and B5 exercise the corresponding live handlers during integration. A3n builds native inventory and fencing. A4 consumes A3n’s native inventory and creation-outcome reconciliation. A4 and A5 qualify startup, views, approvals and scoped control with B2/B3 protections where declared. | Desktop and iPad pass the eight startup rows below. Demonstrate concurrent opens, lost replies, cross-view approvals, browser suspension, resize/clipboard and scoped stop. iPad opens an existing role while the laptop sleeps; waking a stopped sandbox is a separate authenticated operation. |
| 3 · Evidence and continuity | A6 consumes delivered archive capabilities. A7 qualifies whole-runtime replacement. A8 qualifies single-role succession. Wave 3 evidence work can overlap Wave 2 after its own inputs arrive. | Retrieve an original source and rejected approach, correct a checkpoint, restore unfinished work and retain citations and gaps. On runtime replacement verify host artifacts after pause. On single-role succession fence only the lost role while siblings continue. |
| 4 · Real delivery | A9 consumes multi-device control, succession and B5's trusted publication. | Complete a real assignment across multiple protected PRs and a Schedule amendment. Preserve role and evidence identity across merges. Recheck a stale receipt and record repair effort, independent review and Owner disposition. |
| 5 · DevLore adoption | A10 owns lifecycle resources, A11 the workstation-service upgrade graph, and A12 the integrated cutover. Each DevLore build Task has the four external prerequisites listed below. | Mount the Wave 1 service in the broker. Verify all 70 RFC methods across seven services and both façades. Create, attach, stop, resume, replace and recover through DevLore. After a failed upgrade restore the prior service to a fresh writable store and prove the next write succeeds. |
| 6 · Installed operation | A12 repeats delivery and recovery on the chosen installation using the G4/G5 evidence. | Report measured headroom alongside existing services, backup/restore, outage and upgrade outcomes. Give each remaining limitation an owner. Record David's decision on the installation and methodology. |

## 3. Two Schedules and their interfaces

**A · Workstation control-plane development.** Owns the durable core, host service, authenticated guest gateway, human access router, native host integration, multi-device controls, archive consumption, recovery coordination and DevLore adoption.

**B · Protected workstation work and publication.** Owns the local Git/draft recovery writer, protected repositories, SBX policy and credential integration, independent verification, and trusted publication. It can build and exercise the recovery writer before the guest service exists.

The first three ready Tasks are A1, A2 and B1. A useful single-worker order is A1, A2, B1, A2g, A3. With approved parallel assignments, the first three may overlap. The committed Schedule continues to govern execution order. A2r can start after A2. A6 can proceed after A3 when its archive dependencies are delivered. A10 and A11 can overlap once their respective prerequisites are met. The numbered Schedule proposals fix presentation order for review. Each Task's prerequisites determine eligibility.

| Producer | Consumer | Artifact or behavior crossing the Schedule boundary |
| --- | --- | --- |
| B1 | A3 | Protected work, local Git acknowledgments and draft version recovery for the first three-role demonstration |
| A2g | B2 | Per-host gateway, runtime identity and local writer routing for both protected repository types |
| A2g | B3 | Authenticated runtime channel and per-sandbox scope for policy and credentials |
| B2 | A4 | Protected workspace readiness and recovery evidence for startup from either device |
| B3 | A4 | Effective policy and credential boundaries for remote startup and admission |
| B2 | A7 | Verifiable preservation inventory for primary and secondary repositories |
| A2 | B4 | Durable operations, candidate identity, receipts and preconditions for isolated verification |
| B5 | A9 | Preauthorized host topic publication before review, followed by an independent check of integrated PR content |

## 4. G2 qualification matrix

All rows begin after SBX and permanent storage are ready. “Bound” means a recorded native conversation ID. An empty lookup or timed-out reply requires reconciliation. Only an authoritative never-created role permits creation. Run the matrix for each claimed host path, record desktop and iPad observations, and compare returned IDs and revisions.

| Editor ready | Native server ready | Bound | Expected result when opened |
| --- | --- | --- | --- |
| No | No | No | Start editor and server, create once, persist binding, attach. |
| No | No | Yes | Start editor and server, resume the recorded conversation, attach. |
| No | Yes | No | Start editor, reuse server, create once, persist binding, attach. |
| No | Yes | Yes | Start editor, reuse server, attach to the recorded conversation. |
| Yes | No | No | Reuse editor, start server, create once, persist binding, attach. |
| Yes | No | Yes | Reuse editor, restart server, resume the recorded conversation, attach. |
| Yes | Yes | No | Reuse editor and server, create once, persist binding, attach. |
| Yes | Yes | Yes | Reuse both and attach to the recorded conversation. Conversation count stays constant. |

Exercise I1 environment readiness, I2 creation and resume, I3 detach and reconnect, I4 work and approvals, I5 scoped stop, I6 recovery, and I7 configuration and delegation. Show that two simultaneous first opens yield one binding. After a lost response reconcile before retrying. A stale view cannot answer a new approval or regain a fenced successor session. [Startup matrix and interaction contract](https://github.com/NobleFactor/noblefactor-engprod/blob/9b1ec2f02e6c977688b29857fa03653919d2240a/docs/architecture/agentic-developer-workstation.md#eight-stable-startup-combinations)

## 5. Ownership and failure evidence

| Boundary | Required behavior and evidence |
| --- | --- |
| Host and access | Always-awake authority can coordinate multiple sandbox hosts. Each host retains its own service and recovery writer. Stage, stash and protected-draft capture complete locally during a coordinator outage if local retention is available. New human approvals require live Operator authority. Route off-box human actions through A2r; authenticate the guest gateway per runtime and fencing epoch. |
| Workspace | Use `HOST_MANAGED_WORKTREE` for protected work and `SCRATCH` for explicitly disposable work. Read/write host repositories are never shared with sandboxes. The host owns authoritative Git metadata for primary and secondary protected repositories. Verify write-time recovery of staged, committed, stashed and pushed work, and versioned recovery of designated drafts on create, overwrite, rename-over and delete. Acknowledgment requires durable capture. |
| Policy and secrets | Docker `sandboxd` supplies policy enforcement and proxy secret injection. Check preview/enforcement parity in the order global, kit, runtime DENY; runtime, kit, global ALLOW; base stance. Qualify unsupported selectors explicitly. Kit digests are boot-immutable. Use native `sbx secret` for the scoped, non-push `noblefactor-agents` GitHub metadata token consumed by unmodified guest `gh` and `star`. See [Docker SBX proxy capabilities](../reference/sbx-proxy-capabilities.md). Topic-push authority stays in the host publisher; Owner credentials stay outside the guest. |
| Evidence and approvals | Bind verifier receipts to immutable input and base. Preserve failure and any separately authorized override. Keep durable recovery, operational telemetry, and Docker proxy logs distinct. Native attachment enforcement and session durability start `UNVERIFIED` for Agy, Claude, Codex and OpenCode. Record pinned live tests per capability. |
| Implementation owners | [#517](https://github.com/NobleFactor/noblefactor-engprod/issues/517) owns developer control, [#518](https://github.com/NobleFactor/noblefactor-engprod/issues/518) protected workspace and execution, [#519](https://github.com/NobleFactor/noblefactor-engprod/issues/519) exact-candidate compliance, [#520](https://github.com/NobleFactor/noblefactor-engprod/issues/520) operations, [#459](https://github.com/NobleFactor/noblefactor-engprod/issues/459) host drivers, and [#458](https://github.com/NobleFactor/noblefactor-engprod/issues/458) SBX. Build the router in A2r before the Tasks needing off-box human authority. B4 consumes the shared after-pre-commit integration tracked in [#617](https://github.com/NobleFactor/noblefactor-engprod/issues/617); modifying the personal-repository hook requires its own issue, plan and PR. |

### 5.1 Qualification by design requirement

| RFC requirement | Task and gate | Evidence |
| --- | --- | --- |
| Q1 · WCP-008 | A2g, A4 · G1/G2 | An iPad opens and reconnects to the correct role with the laptop asleep. Two runtimes remain isolated. An unavailable coordinator preserves eligible local operations. |
| Q2 · WCP-002 | A3n, A4 · G2 | Concurrent opens and a lost native creation reply reconcile to one binding and one native conversation. |
| Q3 · WCP-003, WCP-009 | B1, B2, B4, B5 · G1/G4 | Recover partial indices, pre-amend commits, dropped stashes and three atomically saved draft versions in both repository layouts. A stale or out-of-scope single-use grant is refused. |
| Q4 · WCP-002, WCP-009 | A7 · G3 | Fence native writers before export. After pause verify host generations and approvals. Resume after refusal and reject the stale destruction request. |
| Q5 · WCP-002, WCP-008 | A8 · G3, S8 | With original restoration exhausted, the Owner authorizes one successor. Revoke old grants, require fresh admission and preserve the two sibling roles. |
| Q6 · WCP-004, WCP-008 | A3n, A5 · G2 | Two views race on one human approval slot. Native or guest-origin answers cannot exercise Operator authority. |
| Q7 · WCP-001 | A2, A5 · G1/G2 | Resume within a multi-event transaction and, after compaction, recover the full scope of similar approvals by list and watch over both facades. |
| Q8 · WCP-007 | B3 · G2 | Compare native enforcement with preview for exact paths, same-rank ties, concurrent edits and immutable kit rules. |
| Q9 · WCP-006, WCP-009 | B4, B5, A9 · G4 | Preserve failed pre-commit receipts and overrides. Preauthorized topic push works with the Owner offline. Verify target freshness, exact-head CI and the integration tree separately. |
| Q10 · WCP-005 | A1, A4 · G2 | Test local and portable names, pre-Schedule identity, relay ownership and 20-character reservations on a four-digit Schedule. Readiness gates the role open. |
| Q11 · WCP-001 | A11, A12 · G5 | After a failed service upgrade use a fresh writable rollback store. Verify a new durable write and the sealed snapshot. |
| Q12 · WCP-001, WCP-002 | A5 · G2 | Idle timeout changes desired state. Delayed turn stops and stale lifecycle requests preserve newer work. |
| Q13 · WCP-003, WCP-006 | B2, B3 · G2 | Guest root cannot mutate host Git metadata or recovery refs. Denied destinations receive no injected secret and logs contain no secret values. |

## 6. External prerequisites and open choices

- **Existing platform and CLI work.** [#671](https://github.com/NobleFactor/devlore-cli/issues/671) owns real-machine cross-platform test execution. [#374](https://github.com/NobleFactor/noblefactor-engprod/issues/374) tracks unattended Windows Git/SSH. Keep both with their current owners and qualify platform-specific claims when the corresponding target is available. [#1245](https://github.com/NobleFactor/devlore-cli/issues/1245) owns reusable CLI and XDG helpers. Review the delivered surface when packaging the CLI. These issues do not gate the standalone first-host proof. GitHub enforcement of an additional `devlore-verification-gate` remains a separate Owner decision.

- **DevLore.** A10 and A11 each require delivered product-side contracts for [#1149 broker transport](https://github.com/NobleFactor/devlore-cli/issues/1149), [#1150 account runner](https://github.com/NobleFactor/devlore-cli/issues/1150), [#1157 plan.logon and compensation](https://github.com/NobleFactor/devlore-cli/issues/1157), and [#1160 SSH execution](https://github.com/NobleFactor/devlore-cli/issues/1160). Wave 1 uses standalone h2c over UDS and the same public schema. DevLore owns remote graph execution; Operator SSH forwarding is a separate transport.
- **Archive.** A6 requires the [archive design #623](https://github.com/NobleFactor/noblefactor-engprod/issues/623), [roadmap #624](https://github.com/NobleFactor/noblefactor-engprod/issues/624), and the delivered Task evidence for capture, provenance, retrieval, checkpoints, decision traceability and restore under Features [#491](https://github.com/NobleFactor/noblefactor-engprod/issues/491), [#492](https://github.com/NobleFactor/noblefactor-engprod/issues/492), [#493](https://github.com/NobleFactor/noblefactor-engprod/issues/493), [#494](https://github.com/NobleFactor/noblefactor-engprod/issues/494), [#495](https://github.com/NobleFactor/noblefactor-engprod/issues/495), [#496](https://github.com/NobleFactor/noblefactor-engprod/issues/496). Before A6 starts, identify the producing Tasks and verify their interfaces and restore evidence. Minimal original capture in A3 can proceed earlier.
- **Kit and handbook.** A1 compares the launcher and README already on the default branch with the fuller `feature/sandboxed-workstation` kit, pins the source for the installed build, and records which components still need delivery. A3 records the exact revisions and consumption of the approved or provisional reading sets. Track [#561](https://github.com/NobleFactor/noblefactor-engprod/issues/561), [#562](https://github.com/NobleFactor/noblefactor-engprod/issues/562), [#563](https://github.com/NobleFactor/noblefactor-engprod/issues/563), [#564](https://github.com/NobleFactor/noblefactor-engprod/issues/564), [#627](https://github.com/NobleFactor/noblefactor-engprod/issues/627) and [#628](https://github.com/NobleFactor/noblefactor-engprod/issues/628) under handbook Schedule [#551](https://github.com/NobleFactor/noblefactor-engprod/issues/551). Requalify changed reading sets. B4 and A9 consume [#628](https://github.com/NobleFactor/noblefactor-engprod/issues/628)'s report contract when available and record the revision used. [Kit branch](https://github.com/NobleFactor/noblefactor-engprod/tree/feature/sandboxed-workstation/kits/workstation) · [Handbook Schedule](https://github.com/NobleFactor/noblefactor-engprod/issues/551) · [Commit-hook integration](https://github.com/NobleFactor/noblefactor-engprod/issues/617)
- **D1–D6.** D1 records pre-Schedule identity and adoption. D2 pins editor, authenticated transport, routing and resource budget before G2. D3 qualifies native capabilities per host and keeps unsupported or unverified paths visible. D4 requires minimal durability at G1 and archive restore at G3. D5 records host placement, headroom and backups at G1 and rechecks at G6. D6 discovers lifecycle interfaces early and gates adoption on shipped DevLore capabilities at G5. [Parent decision record](../architecture/agentic-developer-workstation.decisions.md)
- **Roadmap publication.** The [#645](https://github.com/NobleFactor/noblefactor-engprod/issues/645) delivery includes reciprocal links from the parent roadmap and `docs/index.md`, repository checks, independent re-review and the Owner's acceptance. David approved both development Schedules on December 6, 2026.
