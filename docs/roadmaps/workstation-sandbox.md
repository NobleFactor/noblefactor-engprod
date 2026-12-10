---
title: "Workstation sandbox implementation roadmap"
type: Roadmap
status: Draft
created: 2026-12-07
updated: 2026-12-09
---

<a id="workstation-sandbox-implementation-roadmap"></a>

# Workstation sandbox implementation roadmap

[Up: Agentic developer workstation roadmap](agentic-developer-workstation.md) · [Accepted design](../architecture/workstation/2-sandbox.md) · [Accepted decisions](../architecture/workstation/2-sandbox.decisions.md) · [Kit](../../kits/workstation/README.md)

The Owner accepted the design of the [workstation sandbox](../architecture/workstation/2-sandbox.md) and its ten decision records, as this roadmap's pull request leaves them. This roadmap says how it gets built:

- **How.** In twelve pieces, K1 to K12, each of which can be shown working, and eight tests, T1 to T8, that settle open points early ([section 1](#1-how-we-build-it)).
- **Schedules.** Two. Schedule 1 is the sandbox on its own: it needs nothing from the control plane to be built and accepted, and it can start now. Schedule 2 is protected work: the pieces that can be accepted only with the control plane's services in place ([section 2](#2-two-schedules)).
- **In parallel.** The two Schedules run at the same time, all eight tests can start now, and inside each Schedule most pieces have no order between them ([section 3](#3-what-runs-in-parallel)).
- **Handoff with the control plane.** The kit, its start-up, the `git` shim, and the layout of the mounts are the sandbox's. The launch, the names, the gateway, the recovery service, the clones, the credentials, and the replacement procedure are the control plane's ([section 4](#4-handoffs)).
- **Dependencies on the control plane.** Schedule 1 needs none to be built and accepted. Schedule 2 needs the control plane's gateway (A2g), recovery service (B1), and protected repositories (B2), and later its pre-commit receipts (B4), the Owner's grants (A2, A2r), its publisher (B5), and its replacement procedure (A7). Schedule 2 also accepts three of Schedule 1's pieces again, against the control plane's launch, names, idle timeout, and handling of the agents' token (A1, A4, A5, B3). Five of the Owner's rulings must also reach the control plane's records ([section 4.1](#41-with-the-control-plane), [section 5](#5-dependencies)).

**The first useful increment is K1: a sandbox that deploys its own tools when it starts**, which the prototype leaves to a person.

This roadmap proposes the Schedules and commits none of them. The Planner writes the Schedule issues and their order, and the Owner approves them. It creates no implementation plan, selects no open choice, and claims no delivery. The [workstation roadmap](agentic-developer-workstation.md) owns the waves and their gates G0 to G6, and this roadmap places the sandbox's pieces against them. David Noble is the Owner. Claude Code, the Designer, wrote it under [Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651).

Task names such as A2g and B1 are the control plane's. They come from its roadmap, which pull request [`#678`](https://github.com/NobleFactor/noblefactor-engprod/pull/678) carries at `4e0fcf1` for its Schedules [A (`#657`)](https://github.com/NobleFactor/noblefactor-engprod/issues/657) and [B (`#659`)](https://github.com/NobleFactor/noblefactor-engprod/issues/659). Its roadmap, design, and decision records are the same there as at `180697f`, where this roadmap was first written.

## 1. How we build it

Each piece leaves something that can be shown working. K names a piece of the kit or of the sandbox's layout. T names a test that other pieces wait on, kept apart so that it can be placed early. The numbers are names, not an order.

Two of the eight capabilities that the issue names moved to the host when the design was accepted. The host-side run command is the control plane's launch ([WSB-005](../architecture/workstation/2-sandbox.decisions.md#wsb-005)), and sync is the host's work on independent clones ([WSB-008](../architecture/workstation/2-sandbox.decisions.md#wsb-008)). Section 4 gives the sandbox's side of each, and T3 tests the second.

### 1.1 The pieces

| ID | What can be shown | Capability | Design | Wave and gate |
| --- | --- | --- | --- | --- |
| K1 | **A clean image, with the tools deployed at start-up.** The image takes no file from the layer, so the prototype's `staging/` goes. Start-up checks DevLore against its pin, registers the base mount as writ's `base` layer, and runs `writ deploy` under the `stop` policy. The kit is named by version, its agent is `workstation`, and the image has the `en_US.UTF-8` locale | The kit and its start-up; the `base` layer's deployment | [5.1](../architecture/workstation/2-sandbox.md#51-the-kit), [5.3](../architecture/workstation/2-sandbox.md#53-the-base-layer), [6.1](../architecture/workstation/2-sandbox.md#61-start-up); [WSB-002](../architecture/workstation/2-sandbox.decisions.md#wsb-002), [WSB-004](../architecture/workstation/2-sandbox.decisions.md#wsb-004) | 1, G1 |
| K2 | **Start-up finishes the sandbox.** The sandbox keeps running after its last session. Start-up takes the schedule key and the tunnel's name from the values passed at launch, starts the tunnel under that name, and writes the workspace file `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace` with `New-CodeWorkspace` | The kit and its start-up; the editor tunnel | [5.4](../architecture/workstation/2-sandbox.md#54-names), [5.6](../architecture/workstation/2-sandbox.md#56-editor-access-and-vs-code-integration), [6.1](../architecture/workstation/2-sandbox.md#61-start-up); [WSB-001](../architecture/workstation/2-sandbox.decisions.md#wsb-001), [WSB-002](../architecture/workstation/2-sandbox.decisions.md#wsb-002), [WSB-005](../architecture/workstation/2-sandbox.decisions.md#wsb-005), [WSB-007](../architecture/workstation/2-sandbox.decisions.md#wsb-007) | 1, G1 |
| K3 | **Readiness.** Start-up is safe to repeat and ends with a report: ready, with the base layer's commit and the tool versions, or the step that failed. A role's terminal that opens early is told to wait | The kit and its start-up | [6.1](../architecture/workstation/2-sandbox.md#61-start-up); [WSB-005](../architecture/workstation/2-sandbox.decisions.md#wsb-005) | 1, G1; holding a role's open until ready is G2 |
| K4 | **Editor integration.** Start-up installs each agent's companion extension into the VS Code Server, the allow list carries the hosts they need, and each agent pairs with its extension | The editor tunnel and VS Code integration | [5.6](../architecture/workstation/2-sandbox.md#56-editor-access-and-vs-code-integration); [WSB-007](../architecture/workstation/2-sandbox.decisions.md#wsb-007) | 2, G2 |
| K5 | **Agent hosts without prompts.** Each of the four is started with its permission prompts off, in a sandbox and nowhere else | Added by the Owner's ruling of 2026-12-06 | [5.1](../architecture/workstation/2-sandbox.md#51-the-kit); [WSB-009](../architecture/workstation/2-sandbox.decisions.md#wsb-009) | 1, G1 |
| K6 | **Repositories where the design puts them.** The base repository is mounted read-only. Each protected worktree's working files are under `/home/agent/Workspace/<github-account>/` with no `.git` beside them, and the workspace file links only those | Repository provisioning | [5.2](../architecture/workstation/2-sandbox.md#52-repositories-and-files); [WSB-003](../architecture/workstation/2-sandbox.decisions.md#wsb-003), [WSB-008](../architecture/workstation/2-sandbox.decisions.md#wsb-008) | 1, G1 |
| K7 | **GitHub as the agents' identity.** With no sign-in of their own, unmodified `star` and `gh` work through the token the proxy injects. A direct push and an approval are refused, and none of the Owner's access is in the sandbox | GitHub identity and credential handling | [5.5](../architecture/workstation/2-sandbox.md#55-credentials); [WSB-006](../architecture/workstation/2-sandbox.decisions.md#wsb-006) | 2, G2 |
| K8 | **The gateway's client.** Start-up and the shim reach `workstation-gateway` with the VM's token. Start-up reads its configuration there and sends its readiness report | Added: the gateway | [5.7](../architecture/workstation/2-sandbox.md#57-the-gateway), [6.1](../architecture/workstation/2-sandbox.md#61-start-up); [WSB-010](../architecture/workstation/2-sandbox.decisions.md#wsb-010), [WSB-005](../architecture/workstation/2-sandbox.decisions.md#wsb-005) | 1, G1 |
| K9 | **`git` through the host.** The kit's shim is first on the path, and the editor's `git.path` points at it. It has three parts: (a) read-only commands answer from the host with the sandbox's paths; (b) stage, stash, commit, amend, and push go to the recovery service and the publisher; (c) a destructive command runs only after the host's snapshot. A command on no list is refused | Recovery of staged, committed, stashed, and pushed work; added: snapshots and read-only commands | [6.2](../architecture/workstation/2-sandbox.md#62-work-and-delivery), [6.4](../architecture/workstation/2-sandbox.md#64-recovery); [WSB-009](../architecture/workstation/2-sandbox.decisions.md#wsb-009), [WSB-003](../architecture/workstation/2-sandbox.decisions.md#wsb-003) | 1, G1; commit and push under the Owner's grants, G4 |
| K10 | **Designated drafts.** The paths a schedule designates are on the mount whose writes the host captures, and a write the host cannot keep is refused in the sandbox | Added: designated permanent drafts | [5.2](../architecture/workstation/2-sandbox.md#52-repositories-and-files), [6.4](../architecture/workstation/2-sandbox.md#64-recovery); [WSB-009](../architecture/workstation/2-sandbox.decisions.md#wsb-009) | 1, G1 |
| K11 | **Stop and restart.** After a stop and a start, start-up runs again and reports readiness, the tunnel comes back with its sign-in, and opening the workspace reattaches the roles | Added: stop and restart | [6.5](../architecture/workstation/2-sandbox.md#65-stop-restart-removal-and-replacement); [WSB-002](../architecture/workstation/2-sandbox.decisions.md#wsb-002), [WSB-005](../architecture/workstation/2-sandbox.decisions.md#wsb-005) | 1, G1 |
| K12 | **Replacement.** The kit drains activity, stops the tunnel and its VS Code Server, and helps the host secure each agent host's state, by a staged export or by flushing qualified storage mounted from the host | Added: removal and replacement | [6.5](../architecture/workstation/2-sandbox.md#65-stop-restart-removal-and-replacement); [WSB-009](../architecture/workstation/2-sandbox.decisions.md#wsb-009) | 3, G3 |

### 1.2 The tests

Each runs on the pinned `sbx` release, or on the release the host has and again on the pin (O28). T3 and T7 need no sandbox. The others take a sandbox from the prototype kit or from K1, launched by hand. A launch by hand is scaffolding for a test: the delivered run command is the control plane's.

| ID | Test | What it decides | Open item |
| --- | --- | --- | --- |
| T1 | Root in the sandbox writes under a workspace mounted `:ro` | Whether the base repository is a read-only mount or falls back to clone mode | O2; the first case of Q2 |
| T2 | Start-up prints what reached it of the values passed at launch, the token excepted | How the four values reach start-up | O15 |
| T3 | On the host, a clone made with `git clone --local` and one made with `cp -c`: the disk each adds, then the source pruned, repacked, and deleted | Which way the host makes a schedule's clones, and what a schedule costs | O7; Q3 and Q4 |
| T4 | Each candidate transport reached from a sandbox: a TCP listener at `host.docker.internal:<port>` under a rule scoped to that sandbox, and a direct link such as `virtio-vsock` | The evidence of each route, for the one choice both designs make | O4; Q10 |
| T5 | A writable mount whose writes the host intercepts, with root in the sandbox trying to write around it | Whether a designated draft can be captured as designed | O3, O27 |
| T6 | A worktree attached to a running sandbox | A mount for each worktree, or one workspace root that holds them all | O6 |
| T7 | An inventory of the Git commands that the engineering process, `make check`, and VS Code's source control run | The shim's lists, and what its first version cannot leave out | O10, O11 |
| T8 | The scope of the tunnel sign-in's token, read from a signed-in sandbox | Whether that sign-in gives an agent more of the Owner's account than the tunnel needs | O18 |

T3 runs on the host, and the control plane's B2 uses its result. T4 and T5 are joint: the control plane's design owns the host's end, and the sandbox's work supplies the sandbox and the attempts from inside it.

## 2. Two Schedules

| Schedule | Pieces | Starts | Done when |
| --- | --- | --- | --- |
| **1. The sandbox on its own** | K1, K2, K3, K4, K5, K7, K11; tests T2 and T8 | Now. It needs nothing from the control plane to be built and accepted | One launch command, typed by a person, gives a sandbox that deploys its tools, starts its tunnel, writes its workspace file, and reports ready, and does it again after a stop and a start. The agents' extensions pair, the agent hosts run without prompts, and `star` and `gh` act as `noblefactor-agents`. Gates: Q1 with the launch by hand, Q5 with the token stored by hand, Q8, Q9 without a timeout, and V1 to V8 |
| **2. Protected work** | Tests T1, T3, T4, T5, T6, T7; K6, K8, K9, K10, K12 | Its tests, now. Its pieces, as the control plane's A2g, B1, and B2 arrive | The control plane's run command launches the sandbox under reserved names, and an agent's work is on the host. Gates: Q1 from the run command, Q2, Q3, Q4, Q5 with the token the control plane stores, Q6, Q7, Q9 with a timeout, Q10, and Q11 |

The rule behind the split: Schedule 1 holds each piece that can be built, shown, and accepted with no service of the control plane in place. Schedule 2 holds each piece whose acceptance needs a service of the control plane. Each test goes with the pieces it informs: T2, on the launch's values, and T8, on the tunnel's sign-in, with Schedule 1, and the other six with Schedule 2. Inside one Schedule, two pieces run in parallel when neither waits on the other, directly or through another piece.

The two Schedules are worked at the same time, by different workers. Dependencies between them run one way, from 1 to 2, and there are five, all in section 5: K6 follows K2, K8 follows T2 and K3, and K12 follows K2 and K3. One condition runs the other way: agents run without prompts on real work only once K6 and K9 are in place, because the Owner's ruling rests on protected work being on the host. K2, K3, and K7 are accepted in Schedule 1 with what the control plane will supply put in place by hand: the launch's values and the agents' token. Schedule 2's gates accept them again against the control plane's side: K2 and K3 in Q1 and Q7, against its launch and names (A1, A4); K2 in Q9, against its idle timeout (A5); and K7 in Q5, against its handling of the token (B3).

Both Schedules change the same kit, so their pull requests touch the same files. That is an overlap to schedule around and not a dependency.

A third Schedule is not needed. If a second worker is free once K2 is shown, K4 can be split out, because nothing else waits on it.

## 3. What runs in parallel

These follow from section 5 by the rule in section 2.

- **The two Schedules,** from the first day: Schedule 1's pieces beside Schedule 2's tests.
- **At once:** K1, K5, all eight tests, and the Owner's creation of the `noblefactor-agents` account and its token. T8 needs a sandbox whose tunnel is signed in, which the prototype gives.
- **In Schedule 1:** K7 once K1 is shown, and K2 once K1 and T2 are shown; the two run side by side. Once K2 is shown, K3 beside K4. Once K3 is shown, K11. K5 runs beside all of them, as each agent host's setting is found. Inside K4, the checks for the four agent hosts, V3, V4, V5, and V6, run beside each other.
- **In Schedule 2:** K6 beside K8. Once K6 is shown, K10 beside K8 and K9. Once K6 and K8 are shown, K9's three parts beside each other, each as its side on the host arrives. K12 beside all of them, once its own prerequisites arrive.
- **With the control plane:** K8 and K9 can be written against the control plane's contract while A2g and B1 are built, and are shown working as those arrive.

What must follow, and why:

- K2 follows K1 and T2: its commands come from the layer that K1 deploys, and T2 shows how the schedule key and the tunnel's name reach start-up.
- K3 follows K1 and K2: it reports their steps.
- K4 follows K2: the extensions install into the VS Code Server that the tunnel starts. It also needs each agent host's way to pair with a session that outlives its window (`#459`).
- K5 follows no other piece. It needs each agent host's setting for its prompts (`#459`), and O24 is settled only when the control plane's Designer also says what remains of its qualification of native approval.
- K7 follows K1: the layer supplies `star`'s GitHub extension. It also needs the Owner's account and its token.
- K11 follows K2 and K3: a restart runs the same start-up again and reports readiness.
- K6 follows T1, T6, and K2: T1 and T6 fix how the base repository and the worktrees are mounted, and K2's start-up writes the workspace file that links only the protected worktrees. It also needs the host's clones and protected worktrees (B2), and the control plane's records carrying independent clones (O23).
- K8 follows T2, T4, and K3: T2 shows how the gateway's address and the VM's token reach start-up, T4 settles the transport the client speaks, and K3 produces the report the client sends. It also needs the gateway and the identity it gives each VM (A2g), and the read of the sandbox's configuration in the control plane's contract (O15).
- K9 follows K6, K8, and T7: it needs files to act on, a route to the host, and its command lists. Each part also follows its side on the host: parts (a) and (b), the recovery service (B1) and its list of operations (O11); a commit, the pre-commit receipt or its override (B4, with `#519`'s check) and the Owner's single-use grant, which he gives through the control plane's access router (A2r) and its core records (A2); a push, the publisher (B5); part (c), B1's snapshots and the control plane's records carrying them (O23).
- K10 follows T5 and K6: T5 decides whether the mount can capture a draft, and the designated paths are among K6's working files. It also needs the host's capture of drafts (B1).
- K12 follows K2 and K3: the drain stops K2's tunnel, and the new VM's start-up reports readiness. It also needs the replacement procedure (A7), WCP-006's choice for sign-ins (O17), and each agent host's qualification (O12, `#459`).
- Using K5 on real work follows K6 and K9: the Owner's ruling rests on protected work being on the host.
- The joint scenarios follow their pieces, each with the control plane's side in place: Q6 follows K9 and K10, Q10 follows K8, K9, and K10, and Q11 follows K10 and K12. Q1 from the run command and Q7 follow the control plane's launch and names (A1, A4), Q9's case with a timeout follows its idle timeout (A5), and Q5 with the token the control plane stores follows its handling of the token (B3).

Two of these hold only if a test goes one way. K10 is independent of K8 and K9 only if T5 shows that the mount captures a draft; if no means is found, drafts go back to the Owner (O3). A new task can start in a running sandbox only if T6 shows an attach, or one workspace root is used (O6).

## 4. Handoffs

### 4.1 With the control plane

Each row has one owner on each side. Five of the Owner's rulings are not yet in the control plane's records at `4e0fcf1`: one tunnel for a sandbox, independent clones, and snapshots with read-only commands passed through (O23), the read of a sandbox's configuration over the gateway (O15), and tools without prompts (O24). Where a row names one, this roadmap is written from the accepted sandbox design, and the other side waits on the control plane's revision under [`#644`](https://github.com/NobleFactor/noblefactor-engprod/issues/644), also if pull request `#678` merges before that revision.

| Interface | The sandbox hands over, or owns | The control plane hands over, or owns | Not settled |
| --- | --- | --- | --- |
| Launch, the host-side run command | The kit's versioned reference, the mounts the kit expects, and the four values that start-up reads (K1, K2, K8). No launch file is delivered with the kit | It resolves the repositories and launches `sbx` from configuration it keeps on the host ([WSB-005](../architecture/workstation/2-sandbox.decisions.md#wsb-005); Schedule A). The clones are B2's, in the row for clones and sync | The read of the configuration (O15) |
| Names | Start-up uses the tunnel name it is given and never the hostname (K2) | The local name `<github-account>.<repository>.<schedule>`, a cloud name without periods, and a tunnel name of at most 20 characters that it reserves (WCP-005; A1, A4) | One tunnel for a sandbox (O23) |
| Gateway | The client: one name, the VM's token, the configuration read, and the readiness report (K8) | The listener or channel, and the identity bound to each VM and its withdrawal (WCP-008; A2g) | The transport (O4) |
| Readiness | The report, and a role's terminal told to wait (K3) | Holding protected work and a role's open until the report arrives (A4) | Nothing |
| Protected Git | The shim, the editor's `git.path`, the command lists, and the translation of paths (K9) | The recovery service, with the index, refs, recovery records, and snapshots (WCP-003, WCP-009; B1, B2); the pre-commit receipts and their overrides (B4); the Owner's single-use grants, which he gives through its access router (A2r) and its core records (A2); the Trusted Publisher (B5) | Snapshots and read-only commands (O23); the list of operations (O11) |
| Designated drafts | The designated paths on the captured mount, and a refused write reported as refused (K10) | The capture of every version (WCP-003, WCP-009; B1) | The mount (O3, O27) |
| Clones and sync | Nothing runs in the sandbox for either. The layout of the mounts (K6), and the base layer's commit in the readiness report (K3) | The source clones, each schedule's clones, their `origin`, the fetches, and the revision of the base clone ([WSB-008](../architecture/workstation/2-sandbox.decisions.md#wsb-008); B2) | Independent clones (O23) |
| Credentials | No credential that can push, none of the Owner's for GitHub's repositories, and no raw API key (K7) | The token stored for the proxy (WCP-006; B3), and the push credential in the publisher (B5) | Whether sign-ins persist (O17) |
| Egress policy | The kit's allow list, as an input (K1, K4) | The policy and the order of its rules, and separate retention for recovery records, telemetry, and proxy logs (WCP-007; B3) | Nothing |
| Replacement and idle | A sandbox that keeps running until it is stopped (K2), start-up again after a restart (K11), and the kit's part in draining activity and in securing each agent host's state (K12) | The procedure, its verification, the Owner's approval (WCP-002; A7), and the idle timeout (A5) | Each agent host's qualification (O12) |
| Prompts | Agent hosts started with their prompts off (K5) | Its Designer says what remains of its qualification of native approval (WCP-008) | The setting for each agent host (O24) |

### 4.2 With the others

| Owner | What the sandbox uses or needs | Not settled |
| --- | --- | --- |
| Agent hosts ([`#459`](https://github.com/NobleFactor/noblefactor-engprod/issues/459)), the common driver for `agy`, `claude`, `codex`, and `opencode` | Each host's setting for prompts (K5), its pairing with a session that outlives its window (K4), its drain and its export or flush in a replacement (K12), and its sign-in directories and `Start-AgentSession`'s attachment | O12, O17, O19, O24 |
| The commit gate ([`#519`](https://github.com/NobleFactor/noblefactor-engprod/issues/519)) | The pre-commit receipt that a commit through the shim needs (K9) | Nothing here |
| The Owner, on GitHub | The `noblefactor-agents` account, its push credential for the publisher, its token that cannot push for the proxy, and the branch rules that keep its approval from counting (K7) | The token's permissions (O5) |
| DevLore (`NobleFactor/devlore-cli`) | Its installer, a pinned release, `writ repo set`, `writ deploy` under `stop`, and `star` with the GitHub extension the layer supplies (K1). Lifecycle through DevLore, for gate G5, is tracked in [`NobleFactor/devlore-cli#1246`](https://github.com/NobleFactor/devlore-cli/issues/1246). Nothing here changes DevLore | O13, O14, O16 |
| Docker `sbx` ([`#458`](https://github.com/NobleFactor/noblefactor-engprod/issues/458)) | A workload kit with `network-policy@1`, `lifecycle@1`, and `long-running@1`, read-only and extra workspaces, secrets the proxy injects, and a sandbox reaching a service on its host. The control plane's A1 qualifies the host and pins the release | The departures (O20, O21, O26, O27) and the release (O28) |

## 5. Dependencies

A piece waits on what its row names, and through those on what their rows name. It waits on nothing else, so two pieces that no chain of rows connects can be worked at the same time.

| Piece | Waits on, in the sandbox's work | Waits on, from the control plane | Waits on, from others | Note |
| --- | --- | --- | --- | --- |
| K1 | Nothing | Nothing | DevLore's installer and a pinned release | It needs a path to the base repository at launch, which the prototype's clone-mode mount already gives. T1 changes only the path it is given |
| K2 | K1, T2 | Nothing to accept it, because the values are passed by hand. In use, its launch and the reserved tunnel name (A1, A4), and the idle timeout that stops it (A5) | Nothing | |
| K3 | K1, K2 | Nothing to accept it. In use, the control plane holds a role's open until the report reaches it (A4) | Nothing | The report and the local notice to wait need no gateway. K8 delivers the report |
| K4 | K2 | Nothing | Each agent host's way to pair with a session that outlives its window (`#459`) | The editor's `git.path` is part of K9 |
| K5 | Nothing | Nothing | Each agent host's setting for its prompts (`#459`, O24) | O24 is settled when the control plane's Designer also says what remains of its qualification of native approval |
| K6 | T1, T6, K2 | The schedule's clones and protected worktrees, made and mounted by the host (B2), and its records carrying independent clones (O23) | Nothing | For a first showing, a person makes the clones on the host with the commands the design names |
| K7 | K1 | Nothing to accept it, because the token is stored by hand with `sbx secret`. In use, its handling of the token and the policy (B3) | The Owner, for the account and its token | |
| K8 | T2, T4, K3 | Its gateway and the identity it gives each VM (A2g), and its contract carrying the read of the configuration (O15) | Nothing | The choice of transport (O4) follows T4 and Q10 |
| K9 | K6, K8, T7 | The recovery service (B1) and its list of operations (O11). For a commit, the pre-commit receipt or its override (B4) and the Owner's grant (A2, A2r). For a push, the publisher (B5). For part (c), B1's snapshots and its records carrying them (O23) | The commit gate's check (`#519`) | |
| K10 | T5, K6 | Its capture of drafts at the mount (B1) | Nothing | Independent of K8 and K9 only if T5 shows that the mount captures a draft |
| K11 | K2, K3 | Nothing | Nothing | |
| K12 | K2, K3 | Its replacement procedure (A7), and WCP-006's choice for sign-ins (O17) | Each agent host's qualification (`#459`, O12) | |
| T1 to T8 | A sandbox, except for T3 and T7. T8 needs one whose tunnel is signed in | Nothing | Nothing | The prototype's sandbox serves until K1 is shown. The whole of Q10 waits on K8 and A2g; T4 is only its routes |

## 6. Before and after

Today there is a prototype: the kit on the branch `feature/sandboxed-workstation`, which [its README](../../kits/workstation/README.md) describes. `develop` holds the README and none of the kit's other files, so landing the kit's source is part of the first work on it. The table gives each of the design's [goals](../architecture/workstation/2-sandbox.md#12-goals-and-traceability) before and after.

| Goal | Today, with the prototype | When the design is built |
| --- | --- | --- |
| SB1: keep captured work recoverable | Work is in a clone inside the VM. Removing the sandbox loses every commit that was not fetched or pushed, and nothing keeps a dropped stash or an overwritten draft | Whatever was staged, committed, stashed, or pushed, every version of a designated draft, and the whole worktree before a destructive command or a worktree's removal can be restored from the host |
| SB2: protect the host's repositories | Under clone mode the source is read-only at `/run/sandbox/source`. Whether a workspace mounted `:ro` refuses root is untested | No agent can change a host repository's files, refs, configuration, hooks, or recovery records |
| SB3: come up with no manual steps | A person registers the tools, names the tunnel, and writes the workspace file, and the sandbox stops when idle | One command brings up the tools, the repositories, the tunnel, and the workspace file, and the sandbox reports that it is ready. Signing in is the one manual step |
| SB4: take every name from the schedule | The sandbox's name is typed at launch. The tunnel's name is given by hand, because the hostname is not a valid one | Every name follows from the schedule key, and the control plane derives and reserves the tunnel's |
| SB5: use little disk | `sbx` clones the repository into each sandbox. The test of 2026-11-30 showed that a clone borrowing through alternates breaks when its source is pruned | Each schedule's clone shares disk with its source when it is made and depends on it for nothing afterwards |
| SB6: one GitHub identity that cannot approve | `star` needs a GitHub sign-in of its own inside the sandbox | Agents act as `noblefactor-agents`. Its push credential is only on the host, and `star` and `gh` use a token that the proxy injects and that cannot push |
| SB7: reach one sandbox from every device | One tunnel served two desktop windows and a `vscode.dev` client at once, all on one Mac, in the live test of 2026-12-05. A second machine, an iPad, and the agents' extensions are unverified | Any of the Owner's machines opens the workspace through the one tunnel, several at once, with each agent's editor integration working |
| SB8: stay within Docker's documented use | The departures are listed in the design's section 11 | Each mechanism is one Docker documents or a listed departure, rechecked on every pinned release |
| SB9: reach the control plane from inside | There is no gateway, and nothing in the sandbox reaches a service on its host | The sandbox calls the control plane at one address on its own host, and saving work succeeds when everything beyond that host is out of reach |

## 7. Gates and evidence

Each gate is a scenario of the design's [quality requirements](../architecture/workstation/2-sandbox.md#10-quality-requirements) or one of its editor checks. The first five are the ones the issue names. Every piece of evidence names the `sbx` release, the VS Code release, and the commit of the base layer it was taken on.

| Gate | Observable result | Evidence | Pieces |
| --- | --- | --- | --- |
| **Start-up of a new sandbox with no manual steps** (SB3) | One command gives a ready sandbox. A delayed hook holds protected work, a failed hook is reported, a file in the deployment's way stops the start, and a start with DevLore's release host out of reach continues. Without a timeout an idle sandbox keeps running | Q1, all five cases; Q9 | K1, K2, K3; K8 for the report's delivery; K2 for idle, with the control plane's timeout (A5) |
| **Repository provisioning** (SB2) | Root's write under the base mount fails, no `.git` is beside a protected worktree's files, and the host's data is unchanged | Q2 | K6, T1, T6 |
| **Credential handling** (SB6) | `star` and `gh` work as `noblefactor-agents` with no token in the sandbox. An approval does not count, and a direct push and a write of contents are refused | Q5, with the token's permissions listed: once with the token stored by hand, and once with the token the control plane stores (B3) | K7 |
| **Sync at minimal size** (SB5) | A schedule's clone adds almost nothing when it is made, and it survives its source being pruned, repacked, and deleted | Q3 and Q4 | T3; the host's work is B2 |
| **Recovery** (SB1) | The host's records alone restore dropped stashes, a staged index, an amended commit, draft versions, and the worktree before each destructive command. A replaced sandbox gets its roles' sessions and its draft back | Q6 and Q11. Both are joint: the control plane's scenarios Q3 and Q4 state the tests, and the sandbox design adds the cases of the ruling of 2026-12-05 to Q6 | K9, K10, K12 |
| Names (SB4) | The local name repeats, the tunnel's name is at most 20 characters, the cloud name has no period, and a tunnel that something else registered is not adopted | Q7 | K2, with the control plane's names |
| Devices and editor integration (SB7) | Several clients share the one tunnel, a second machine and an iPad included, and each agent pairs with its extension | Q8. V1 for the four extensions, V2 for the hosts on the allow list, V3, V4, V5, and V6 for the pairing of Claude Code, opencode, Codex, and agy, V7 for a session that outlives its window, and V8 for the sign-in after a restart | K2, K4; K11 for V8 |
| Gateway (SB9) | A second sandbox and a retired VM are refused. While everything beyond the host is out of reach, staging, stashing, the snapshot before a destructive command, and saving a designated draft complete on the host, and a change to a role's binding is refused while a remote control plane is out of reach | Q10. It is joint with the control plane's Q1 and Q8: the sandbox design states it, and the control plane states the same cases from the host's side | K8, K9, K10, T4 |
| Docker's documented use (SB8) | Every departure still holds on the pinned release | The open items O20, O21, O26, and O27, run again on each pin (O28) | K1, K2, K4, K10 |

## 8. Open items

These are the thirty rows of the design's [section 11](../architecture/workstation/2-sandbox.md#11-risks-and-open-choices), in its order. The ten records are accepted, so nothing here is a proposal, and this roadmap selects none of them.

| Item | What is open | Settled by | What waits on it | What a result changes |
| --- | --- | --- | --- | --- |
| O1 | An unsupported Git client must be unable to report a protected change | Q2 and Q6 on the pinned release | The acceptance of K6 and K9 | If one can, the protection fails, and the design returns to the Owner |
| O2 | Whether a workspace mounted `:ro` refuses a write from root | T1 | How K6 mounts the base. K1 does not wait | Refused: a read-only mount, and no clone in the sandbox. Not refused: the clone-mode fallback, with an unused scratch clone in every sandbox |
| O3 | The host must see every write to a designated draft | T5 | K10 | If no means is found, drafts cannot be promised, and that part of SB1 returns to the Owner |
| O4 | The gateway's transport | T4, then Q10 with each candidate, then one choice for both designs | K8, and through it K9 and the delivery of K3's report | The client's transport, and whether its evidence is an allow rule with the proxy's log or the host's record of the channel |
| O5 | `star` and `gh` through the token the proxy injects | Q5, with the token's permissions listed | The acceptance of K7 | A token that allows too much is narrowed before agents use it |
| O6 | Whether a worktree can be attached to a running sandbox | T6 | The layout of K6 | Yes: a mount for each worktree. No: one workspace root that holds every worktree, or the sandbox is created again for a new task |
| O7 | The disk a hardlinked or copy-on-write clone shares, and for how long | T3 | Nothing in the sandbox. The host's choice between the two ways (B2) | What a schedule is expected to cost; the worst case is a full copy |
| O8 | The snapshot before a destructive command copies every changed and untracked file | The added cases of Q6, timed on a worktree with a large untracked tree | The acceptance of K9's part (c) | A rule for ignored files, if the cost needs one |
| O9 | The shim's read-only commands and their path translation | `make check` and the editor's source control, run in a protected worktree | The acceptance of K9's part (a) | Commands join the allow list, or the translation is corrected |
| O10 | What the first version of the shim leaves out | T7, then a live check with VS Code | K9's lists | Each workflow that needs an omitted command is listed. An interactive command or an editor's plumbing flag joins the shim once it is qualified. A tool that reads `.git` itself finds none by design, so it needs another way or the Owner's decision |
| O11 | State-changing commands on none of the shim's lists, `fetch` and `merge` among them | The control plane's list of operations, checked against the process's Git steps with T7 | K9's part (b) | An operation is added to the control plane's list under `#644`, with the Owner's approval of the record that changes, and to K9's lists |
| O12 | An agent host may acknowledge a write after its state is secured | Q11, for each of the four agent hosts | K12 | A host that fails is not qualified, and replacing its sandbox needs the Owner to name the loss |
| O13 | `writ deploy` under `stop` on a live start | A complete deployment in a sandbox built from the clean image, and a second start under `stop` with the first start's files in place | The acceptance of K1 | A file in the deployment's way is taken out of the image, or the layer is corrected |
| O14 | Whether the layer's links into each agent host's skills folder collide with the store that `sbx` links into the same folders, and whether all four hosts load the shared rules and skills | A live start with the default `--skills readonly`, then each of the four hosts asked in a fresh session | The acceptance of K1 | If they collide, or a host does not load them, the Designer proposes a correction to the Owner |
| O15 | Whether start-up sees the four values passed at launch, and can read the rest over the gateway | T2 for the values. K8 and the control plane's records for the read | K2 and K8 | How the values are passed, and the read entering the control plane's contract |
| O16 | DevLore pinned, and a start with its release host out of reach | The fifth case of Q1 | The acceptance of K1 | Nothing beyond K1 |
| O17 | Sign-ins are manual and are lost when a sandbox is removed | WCP-006's choice on persistent kit volumes, for each agent host | SB3 across removals, and K12 | Until it is made, a person signs in again after every removal |
| O18 | The Owner's tunnel sign-in is readable by every agent in the sandbox | T8 | Nothing to build | A scope wider than the tunnel needs goes to the Owner before agents run unattended |
| O19 | The VS Code specifics are unverified | V1 to V8 | K4 | The list of extensions, the allow list, and each pairing rule, as found |
| O20 | A VS Code tunnel is not a route Docker documents | The tunnel checked on each `sbx` release | Nothing to build. K2 is rechecked on each pin | A release that breaks it returns WSB-007 to the Owner |
| O21 | Several clients at once on one tunnel is more than Microsoft documents | Q8 on each VS Code release. A second machine and an iPad are still to run | The acceptance of K2 and K4 | A release that ends it returns WSB-007 to the Owner, because the design holds no second tunnel |
| O22 | The parent design's D2 proposes an instance for each device connected at the same time | The Owner's direction on the parent design | Nothing here: WSB-007 is accepted | The parent design's text, and the words of Wave 2 in the workstation roadmap |
| O23 | The control plane's records do not yet carry three rulings: one tunnel, independent clones, and snapshots with read-only commands passed through | The control plane's Designer, under `#644` | The host's side of K2's names, of K6's clones, and of K9 | The two designs agree, and A1, A4, B1, and B2 build what the sandbox expects |
| O24 | No setting is named that turns off each agent host's permission prompts | The setting for each of the four, shown in a sandbox, and the control plane's Designer saying what remains of its qualification of native approval | K5 | An agent host with no such setting stops unattended work at every prompt |
| O25 | A change to an ordinary file that was never staged, committed, or stashed is not captured | Nothing: the Owner had the limit recorded on 2026-12-06 | Nothing | Capturing every write would be the control plane's to design |
| O26 | Four agent hosts in one workload, where Docker documents one agent for a sandbox | Qualification on the pinned release | The acceptance of K1 | A kit feature that assumes one agent is listed as unusable |
| O27 | A mount whose writes the host intercepts is not something Docker documents | Q6 on each `sbx` release | K10, rechecked on each pin | A release that breaks it stops the capture of drafts |
| O28 | `sbx` changes between releases | The trial's checks and the live test, repeated on the pinned release | Every acceptance: its evidence names its release | A fact that fails on the pin reopens its item |
| O29 | The prototype names the kit by `:latest` and sets `agent: shell` beside the workload kit | K1, and a versioned kit reference in the control plane's launch configuration | K1 | Nothing beyond K1 |
| O30 | The kit's image lacks the `en_US.UTF-8` locale | K1 | K1 | Nothing beyond K1 |

## 9. Planner handoff

The Planner receives this roadmap, the design and its records as this roadmap's pull request leaves them, and the kit's README. As the [workstation roadmap](agentic-developer-workstation.md#7-planner-handoff-and-cross-epic-contracts) has it, the Planner returns classified issues, dependencies, plans, the two Schedules with their exit criteria, and the decisions that need the Owner. The implementation Features under [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514) own the sandbox's pieces, and the Planner assigns each to one of them. The cooperating work keeps its owners under [Epic: Agent-assisted engineering (`NobleFactor/noblefactor-engprod#456`)](https://github.com/NobleFactor/noblefactor-engprod/issues/456): the SBX requirements (`#458`) and the agent hosts (`#459`).

One piece of work has no owner yet. The design puts `Start-AgentSession` in the kit's image ([5.1](../architecture/workstation/2-sandbox.md#51-the-kit)) and has a role's terminal get its session's binding from the host ([5.7](../architecture/workstation/2-sandbox.md#57-the-gateway)), while the prototype keeps each role's session in a local file ([kit README](../../kits/workstation/README.md)). The Planner assigns moving `Start-AgentSession` to the host's binding, to K8 or to the agent hosts' work (`#459`).

Assumptions, each with what follows for planning if it fails:

- The `sbx` release is pinned by the control plane's A1. Until then a test runs on the release the host has, which is 0.55.0 since 2026-12-01, and is run again on the pin.
- The control plane's Tasks keep the names its roadmap gives them in pull request `#678` at `4e0fcf1`. If that roadmap changes before it merges, sections 2 to 5 are checked against it again.
- The control plane's records take up the five rulings as the Owner gave them. If its revision differs, the Owner decides, and the piece that waits on it waits until he has.
- Only the Owner can create `noblefactor-agents` and its credentials. K7 cannot be accepted before he does.
- The kit's source reaches `develop` before or with K1. The control plane's A1 pins the kit's source for the installed build, so both need it there.
