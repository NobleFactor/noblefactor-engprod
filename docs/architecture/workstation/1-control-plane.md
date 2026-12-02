---
title: "Workstation control plane"
type: RFC
status: Draft
created: 2026-11-29
updated: 2026-12-01
---

<a id="workstation-control-plane"></a>

# Workstation control plane

[Index](index.md) · [Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Decision records](1-control-plane.decisions.md)

This RFC specifies the control-plane resource model, service contracts, privilege tiers, wire facade, Git recovery boundary, verification snapshot contract, and SBX integration boundaries for the [agentic developer workstation](../agentic-developer-workstation.md). It defines a declarative, Protobuf-first control plane hosted on the always-awake sandbox host via DevLore's local HTTP/2 broker listener (`h2c` dual gRPC and REST/SSE facade), paired with a hypervisor-bound guest role-launcher gateway so running sandboxes remain usable from an iPad while the developer laptop sleeps, while keeping DevLore's SSH remote execution leg, OpenTelemetry eventing, and accepted workstation boundaries W1 through W3 intact.

This is a draft architecture proposal under formal review in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644) on [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642). All new architectural choices remain `proposed` in the [decision companion](1-control-plane.decisions.md) until explicitly approved or dispositioned by the Owner.

## 1. Problem and goals

The [agentic developer workstation](../agentic-developer-workstation.md) defines what the system must do—five persistent specialist roles (`Designer`, `Planner`, `Coder`, `Compliance auditor`, and `Reviewer`) running inside a schedule-scoped Docker Sandboxes (`sbx`) microVM, reached from desktop and iPad editors across PR cycles, device sleep, disconnects, and disaster recovery—while intentionally leaving concrete resource schemas, wire interfaces, host-side recovery boundaries, SBX policy/credential enforcement, and DevLore lifecycle adoption open under [D6](../agentic-developer-workstation.decisions.md#d6). Without a single control-plane contract, local prototypes (`Start-AgentSession`, `Start-CodeTunnel`, `New-CodeWorkspace`, and per-repository `sbxenv.yaml` files on `feature/sandboxed-workstation`) risk diverging from DevLore's broker architecture and creating competing lifecycle managers, duplicated native sessions, unreachable bindings when the laptop sleeps, recoverable-Git data loss after agent errors, or incompatible transport stacks at Wave 5.

### 1.1 Role assignments

Per [Engineering process: roles and responsibilities](../../engineering/process.md#roles-and-responsibilities): Owner is David Noble (final decision authority across design, roadmap, and approvals); Participant (Designer) is Antigravity (authoring and revising the RFC, decision companion, and Step 3 roadmap inputs under [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643)); Independent Reviewer is Codex (conducting formal design reviews for [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644)); Observers: none.

### 1.2 Goals and traceability

| ID | Control-plane goal | Observable result | Parent requirement |
| --- | --- | --- | --- |
| CP1 | Separate durable environment identity from disposable microVM runtimes | Replacing or stopping an SBX microVM preserves schedule identity, role bindings, independent fencing epochs, and durable work | R2, W4 |
| CP2 | Enforce fail-closed single-session role bindings even when the laptop sleeps | Running sandboxes reach the sandbox-host control-plane service via a hypervisor-bound guest gateway; concurrent opens, restarts, and lost replies never create duplicate native sessions | R1, R3, R4, I2, W2 |
| CP3 | Preserve editor access and shared-guest authority boundaries | Interactive human views enter through authenticated editor backends inside SBX (W1) with no control-plane PTY; human approvals and closing-review verdicts require authority verified outside guest agent write reach | R1, R4, R7, W1 |
| CP4 | Protect Git history at write time and bind verification to immutable inputs | Host-owned Git recovery retains every acknowledged stage, commit, stash, and push outside agent deletion authority; pre-commit audits bind to immutable staged trees and post-commit reviews bind to immutable commits | R2, R7, A2 (`#518`), A3 (`#519`), `#458` |
| CP5 | Separate host-proxy secret injection from guest subscription logins | Raw API keys never enter guest environment variables; egress policy uses one canonical seven-level decision table across preview and enforcement with explicit boot-immutable kit rules | R1, R9, A4 (`#520`) |
| CP6 | Enforce per-host native durability, scoped fencing, and shared-VM recovery scope | Planned VM replacement verifies native conversation preservation per host and accounts for every sibling role, pending approval, workspace, and unknown operation; single-role succession fences only the replaced role | R1, R2, W3, I6, S8 |
| CP7 | Align with DevLore's broker and resource model for environments and shared services | One transport-agnostic Go core serves Protobuf-defined gRPC and curl-native REST/SSE over local HTTP/2 with transaction-safe collection watch cursors, distinct SSH operations, OTLP telemetry, and D6 shared-service lifecycle contracts | R8, D6 |

## 2. Constraints

The control plane operates within settled architectural, platform, and organizational boundaries:

- **Accepted workstation boundaries (W1–W3):** Human views reach role sessions through editor backends inside SBX rather than direct client-to-agent connections ([W1](../agentic-developer-workstation.decisions.md#w1)); native host servers (`agy`, `claude`, `codex`, `opencode`) own their assigned 1:N sessions and delegated children while the control plane owns server lifecycle and durable bindings ([W2](../agentic-developer-workstation.decisions.md#w2)); and original native sessions are restored before Owner-approved succession, which requires fencing the prior authority before a successor acts ([W3](../agentic-developer-workstation.decisions.md#w3)).
- **Proposed workstation boundaries (W4–W5):** One durable schedule-scoped environment binds to at most one active SBX runtime across PR and device lifetimes ([W4](../agentic-developer-workstation.decisions.md#w4)); evidence capture, provenance catalog, and scoped retrieval live outside schedule sandboxes with a protected local capture spool inside the durable workspace ([W5](../agentic-developer-workstation.decisions.md#w5)).
- **Shared guest trust reality:** Per [agentic-developer-workstation.md §2](../agentic-developer-workstation.md#2-constraints-and-scope), all five role hosts share one schedule microVM where agents may hold guest `sudo`. Different role names or prompts inside one sandbox do not create a filesystem or identity security boundary; authorization for human approvals, Git recovery retention, and binding compliance verdicts must therefore be enforced outside guest agent write reach.
- **DevLore broker rulings (2026-10-21 through 2026-10-24):** Per [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) and [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md), the local app-to-broker leg uses HTTP/2 cleartext (`h2c`) over a Unix domain socket or Windows named pipe authenticated by OS peer credentials; the remote HTTP/2-over-TLS leg was withdrawn in favor of SSH using `~/.ssh/config`; operational events emit via OTLP (`:4317` gRPC or `:4318` HTTP) orthogonal to console streams; and the broker holds no passwords, keys, or tokens of its own.
- **Docker Sandboxes (`sbx`) and VS Code tunnel limits:** Each `sbx` instance wraps a microVM (Apple Virtualization Framework on Apple Silicon macOS; KVM on Linux) with its own kernel, private Docker daemon, host-side daemon (`sandboxd`), and host-side egress proxy (`gateway.docker.internal:3128`) enforcing deny-by-default networking. `sbx stop` retains the VM filesystem while `sbx rm` destroys all VM-local state except host files and persistent kit volumes. Kit descriptors use `schemaVersion: "3"` (`com.docker.sandbox/sbx@1`, `network-policy@1`, `lifecycle@1`); Docker supports host-level `deny` rules in `network-policy@1`, and adding or modifying a kit carrying those rules is boot-immutable (requiring sandbox creation). `sbx` sandbox names allow 2 to 63 ASCII letters, digits, hyphens, or periods (no periods with `--cloud`, `default` reserved), whereas the VS Code CLI (`code tunnel --name`, per `microsoft/vscode` `cli/src/tunnels/dev_tunnels.rs`) enforces a hard **20-character maximum** on tunnel instance names.
- **Authority and platform limits:** GitHub remains the sole source of truth for issues, schedules, scenarios, source code, and PRs. Initial physical deployment targets existing Mac mini and Minisforum hardware (the Minisforum sharing capacity with centralized logging) using hosted models; local inference remains separate under [Local inference and capacity qualification (`NobleFactor/noblefactor-engprod#515`)](https://github.com/NobleFactor/noblefactor-engprod/issues/515).

## 3. Context and scope

The authoritative workstation control-plane service (`service://workstation-cp`) runs on the always-awake sandbox host alongside `sandboxd`, the Host Git Recovery Service (`service://git-recovery`), and the host-local DevLore Broker. It owns lifecycle orchestration, durable runtime and role bindings, dual-epoch fencing, single-slot approval coordination, host-captured Git recovery orchestration, immutable verification snapshot governance, network/credential policy projection, and operation reconciliation. It does not replace GitHub planning, does not proxy interactive editor terminals, and does not embed native agent conversation databases.

| Neighboring system or owner | Responsibility boundary | Interface with workstation control plane |
| --- | --- | --- |
| Developer CLI, `star`, `writ`, and local scripts (laptop or sandbox host) | Invoke Operator-tier lifecycle, inspection, policy, approval, and recovery RPCs | Local HTTP/2 dual facade (`h2c` UDS) on the sandbox host, reached directly on host or over SSH Operator-tier UDS forwarding from an awake laptop |
| Desktop VS Code and iPad browser editors | Render workspace files, source diffs, and role terminal views | Connect to `EditorBackend` inside SBX via outbound dev tunnels (W1); invoke guest `Start-AgentSession`, which reaches `service://workstation-cp` over the host-mediated guest gateway even when the laptop sleeps |
| Off-box Human Approval and Access Router (`service://access-router`) | Authenticate human operators from devices without SSH/UDS (such as iPad) for approvals and waking stopped sandboxes (D2 / `WCP-007`) | Calls Operator-tier `ResolveApproval`, `CreateEnvironment`, and `UpdateRuntime` with human-authenticated principal outside guest reach |
| Host `sandboxd` and SBX microVMs | Provision microVMs, virtiofs mounts, virtio-vsock guest gateway channels, private Docker daemon, and host-side egress/secret proxy | Driven locally on the sandbox host by `service://workstation-cp` and DevLore executors |
| Host Git Recovery Service and Trusted Publisher (`service://git-recovery`) | Own dedicated read-only host sandbox clones, protected recovery refs, authoritative worktree indexes, immutable verification snapshots, and GitHub publishing credentials | Invoked synchronously before acknowledging guest stage, commit, stash, or push; supplies `PreservationReceipt` and `VerificationSnapshot` mounts |
| Native host servers (`agy`, `claude`, `codex`, `opencode`) | Own conversation history, turns, pending approvals, and delegated children inside the guest | Driven through common host drivers (`NobleFactor/noblefactor-engprod#459`) strictly on guest-local loopback or Unix sockets |
| Host-isolated Verifier Runner (`Auditor` / `Reviewer` gates) | Execute closing compliance audits and reviews against read-only immutable `VerificationSnapshot`s outside the `Coder` microVM write boundary | Authenticates with host-attested verifier credentials to record `HOST_ISOLATED_VERIFIER` `VerificationReceipt`s |
| Shared Evidence Archive (`NobleFactor/noblefactor-engprod#490`) | Own durable evidence catalog (`PostgreSQL`), originals, scoped retrieval, and checkpoints outside SBX | Receives incremental spool flush; control plane surfaces spool lag and blocks evidence-gated transitions on outage |
| OpenTelemetry Collector (`service://otel-collector`) | Collect operational spans, logs, egress audits, and diagnostics | Receives OTLP (`:4317` / `:4318`) orthogonal to control-plane console streams |
| DevLore (`NobleFactor/devlore-cli`) | Owns the broker, `authz`, `op.Resource` catalog, SSH graph-executor dispatch (`plan.logon`), and D6 lifecycle provider for environments and shared services | Hosts the local HTTP/2 broker listener, executes remote `plan.logon` subgraphs, and manages shared-service upgrades and rollbacks (D6) |

```mermaid
flowchart TB
    Laptop["Awake Developer Laptop: CLI, star, Desktop VS Code"]
    iPad["iPad Pro Browser: works while laptop sleeps"]
    GitHub["GitHub: schedules, issues, repos, PRs"]
    Archive["Shared Evidence Archive: PostgreSQL + originals"]
    Collector["OpenTelemetry Collector"]

    subgraph SandboxHost["Always-Awake Sandbox Host: Mac mini or Minisforum"]
        Access["Access Router: off-box human auth for approvals and wake"]
        subgraph CP["service://workstation-cp on Host DevLore Broker"]
            OpFacade["Operator-Tier HTTP/2 Facade: gRPC + REST/JSON + SSE on Host UDS"]
            GuestGW["Guest Role-Launcher Gateway: hypervisor-bound virtio-vsock"]
            Authz["Principal and Authority Verifier: OS peer, human token, verifier cred, VM epoch"]
            Core["Transport-Agnostic Go Core: locks, dual fencing, approval slots, reconciler"]
            Store[("Durable Host Store: store_revision, bindings, receipts, approvals")]
            OpFacade --> Authz
            GuestGW --> Authz
            Authz --> Core
            Core --> Store
        end
        GitRec["service://git-recovery: Host Clones, Recovery Store, Trusted Publisher, Snapshots"]
        Verifier["Host-Isolated Verifier Runner: closing audit/review gates"]
        SbxD["Host sandboxd and Egress/Secret Proxy"]
        Exec["DevLore Executor: local or SSH plan.logon"]

        subgraph Guest["SBX MicroVM: shared runtime identity"]
            Ed["EditorBackend: Start-CodeTunnel"]
            Launcher["Guest Launcher: Start-AgentSession + Git client"]
            Hosts["Native Host Servers: agy, claude, codex, opencode"]
            Work["Editable Schedule Workspace + Capture Spool"]
            SnapRO["Read-Only Snapshots: /home/agent/Snapshots"]
            Ed --> Launcher
            Launcher --> Hosts
            Hosts --> Work
        end

        Core --> SbxD
        Core --> GitRec
        Verifier -->|"Read-only snapshot"| GitRec
        Verifier -->|"Host verifier cred"| OpFacade
        SbxD --> Guest
        GitRec -.->|"RO host clone + RO snapshots"| SnapRO
        Launcher -->|"Hypervisor virtio-vsock"| GuestGW
        Exec --> SbxD
    end

    Laptop -->|"SSH Op A: plan.logon executor bundle"| Exec
    Laptop -->|"SSH Op B: Operator UDS forward"| OpFacade
    Laptop -->|"Outbound Dev Tunnel (W1)"| Ed
    iPad -->|"Outbound Dev Tunnel (W1)"| Ed
    iPad -->|"Human-authenticated HTTPS (D2)"| Access
    Access --> OpFacade
    GitRec -->|"Trusted Publisher"| GitHub
    Core <--> GitHub
    Core -->|"OTLP"| Collector
    Work -->|"Incremental Capture"| Archive
```

## 4. Solution strategy

Eight architectural decisions define the steady-state control plane:

1. **Colocate the authoritative workstation control plane on the always-awake sandbox host with split privilege tiers.** Running `service://workstation-cp` beside `sandboxd` keeps durable bindings, locks, approval slots, and fencing authoritative even while the developer laptop sleeps. Operator RPCs enter through host UDS, SSH Operator-tier forwarding (distinct from DevLore's `plan.logon` SSH executor dispatch), or the off-box human Access Router, while running guests reach only least-privilege role-launcher and host-captured Git RPCs through a hypervisor-bound virtio-vsock channel authenticated by `(environment_id, runtime_id, runtime_fencing_epoch)` ([WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers)).
2. **Split durable `Environment` identity from replaceable `SandboxRuntime` instances and separate runtime fencing from role fencing.** `EnvironmentStatus.runtime_fencing_epoch` increments only on whole-runtime replacement (`ReplaceRuntime`), whereas `RoleBindingStatus.role_fencing_epoch` (paired with `binding_revision`) increments only on that role during S8 succession (`RecordSuccession`). Replacing a lost `Coder` session therefore revokes the old `Coder` authority without interrupting healthy sibling roles ([WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances)).
3. **Protect Git history at write time via host-owned recovery capture and bind verification to immutable snapshots.** Adopt the three-repository layout (personal dev clone, dedicated read-only host sandbox clone holding protected recovery refs outside sandbox-writable parents, and private schedule workspace/PR worktrees) backed by `service://git-recovery` and a Trusted Publisher that persist immutable recovery points before acknowledging stage, commit, stash, or push. Bind pre-commit compliance audits to host-captured staged `candidate_tree_oid` + `base_commit_oid` before the commit exists, and require verified `PreservationReceipt` and per-host native durability checks before any destructive VM teardown ([WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host)).
4. **Use a transport-agnostic Go core behind a Protobuf-first dual HTTP/2 facade with transaction-safe collection cursors.** Canonical `.proto` schemas drive typed gRPC and curl-native REST/JSON + `Last-Event-ID` SSE over DevLore's local HTTP/2 broker listener. Collection watches use a control-plane-store monotonic 64-bit `store_revision` paired with a per-transaction `event_ordinal` (`<collection>:<store_revision>:<event_ordinal>`) and matching `List*Response.list_revision`, distinct from DevLore's per-run console `seq` ([WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener)).
5. **Enforce single-slot approval coordination and out-of-guest authority verification.** Because all five roles share one microVM runtime identity, human approvals (`ResolveApproval`) and succession (`RecordSuccession`) require human-authenticated Operator/Access-Router authority outside guest write reach, and closing-review gates require `HOST_ISOLATED_VERIFIER` provenance. Each pending native approval request gets one lockable decision slot keyed without `scope_hash`; `expected_scope_hash` is stored on that slot and verified inside the lock so competing views can never race on separate locks or authorize a changed scope.
6. **Exclude direct client-to-agent PTY streaming and separate sandbox vs. tunnel naming bounds.** Honoring [W1](../agentic-developer-workstation.decisions.md#w1) and [W2](../agentic-developer-workstation.decisions.md#w2), no raw `AttachPty` rides the control plane ([WCP-004](1-control-plane.decisions.md#4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries)). `SandboxRuntimeSpec.sandbox_name` enforces `sbx`'s 2–63-character slug rules, whereas `EditorBackendSpec.instance_name` enforces the VS Code CLI's hard 20-character limit with space reserved inside 20 characters for a deterministic hash and stable backend discriminator derived from `(schedule_key, backend_id)` ([WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules)).
7. **Unify egress policy evaluation and credential boundaries outside the guest.** Both `CheckPolicy` and host-proxy enforcement evaluate one canonical seven-level decision table (`global DENY` → `kit DENY` → `runtime DENY` → `runtime ALLOW` → `kit ALLOW` → `global ALLOW` → `BaseStance`), treating kit `network-policy@1` rules as boot-immutable (requiring sandbox creation / replacement) and qualifying behavior on the workstation's pinned `sbx` version, while keeping raw API secrets strictly in host proxy injection ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability), [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability)).
8. **Own both per-schedule environments and shared engineering services through DevLore D6 contracts.** Model `service://workstation-cp`, `service://git-recovery`, `service://evidence-archive`, `service://otel-collector`, and `service://access-router` alongside environments as versioned DevLore `op.Resource` units with pre-upgrade snapshots, fail-closed drains, and compensable rollback.

## 5. Components and interfaces

### 5.1 Control-plane topology, privilege tiers, and distinct SSH paths

The control plane separates local/remote Operator access, DevLore's stateless remote graph execution, hypervisor-bound guest role-launcher calls, OTLP telemetry, and W1 human editor connections into distinct, non-overlapping hops:

| Hop | Endpoints | Transport and protocol | Authentication and authorization | What travels on this hop |
| --- | --- | --- | --- | --- |
| Hop 1 (Host-local Operator dual facade) | Host CLI, `star`, `Access Router`, `Verifier Runner` ⇄ `service://workstation-cp` on Sandbox-Host DevLore Broker | HTTP/2 cleartext (`h2c`) over host Unix domain socket (`0600`) or Windows named pipe | OS peer identity (`SO_PEERCRED` / `getpeereid` / named-pipe token) + human-authority / host-verifier claims verified by Broker `authz` | Operator-tier gRPC unary/stream RPCs; REST/JSON requests; `Last-Event-ID` SSE collection watch and run console streams |
| Hop 2a (Host-local execution) | Sandbox-Host Broker ⇄ local account Executor | Local Unix socket, named pipe, or socketpair | Account runner lease granted by `authz` | Signed `plan.logon` subgraphs and local `sbx` / shared-service lifecycle operations |
| Hop 2b-exec (SSH Operation A: DevLore remote graph executor) | Awake laptop DevLore Broker ⇄ remote host Executor ([2.7-control-plane.md § The remote leg](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md#L465-L466)) | SSH (`~/.ssh/config`) shipping a self-contained executor bundle; requires no remote broker on generic hosts | User SSH keys/agent; remote elevation by account policy; graph signature verified before execution | Executor bundle + signed `op.Graph` on stdin; stderr `narration` frames; stdout JSON stack result; exit status |
| Hop 2b-cp (SSH Operation B: Operator control-plane access) | Awake laptop CLI / `star` / TUI ⇄ Sandbox-Host `service://workstation-cp` UDS | SSH `direct-streamlocal@openssh.com` UDS forward (`~/.ssh/config`) carrying `h2c` HTTP/2 to the persistent sandbox-host Broker UDS; no remote TLS PKI | Developer SSH key authenticates host operator account; host UDS peer credentials grant Operator + Human approval tier | Operator-tier Workstation Control-Plane gRPC, REST/JSON, and SSE collection watch streams |
| Hop 2g (Hypervisor guest gateway) | Running SBX microVM (`Start-AgentSession`, guest Git client) ⇄ Sandbox-Host `service://workstation-cp` & `service://git-recovery` | Host-mediated virtio-vsock (or host-bound guest-only UDS) established by hypervisor at VM boot; never depends on the developer laptop | Hypervisor binds host-side listener strictly to `(environment_id, runtime_id, runtime_fencing_epoch)`; `service://workstation-cp` verifies active `runtime_fencing_epoch` and restricts RPCs to the Guest Role-Launcher tier | Least-privilege guest RPCs (`EnsureHostServer`, `ResolveOrCreateRole`, `ReconcileRoleCreation`, turn-scoped `StopScopedTarget`, `GitStage`, `GitCommit`, `GitStash`, `GitPush`, `CreateVerificationSnapshot`, read-only status/approval reads) |
| Hop 3 (Telemetry) | Any component ⇄ `service://otel-collector` | OTLP over gRPC (`:4317`) or HTTP (`:4318`) | Collector perimeter policy | Operational spans, structured logs, egress `NetworkEvent` audits, and diagnostics |
| Human editing path (W1) | Desktop VS Code / iPad Pro browser ⇄ `EditorBackend` (`Start-CodeTunnel`) inside SBX | Outbound VS Code Remote Tunnel (or qualified D2 backend) | GitHub / editor tunnel authentication (independent of laptop state) | Workspace files, source diffs, editor terminal views launching `Start-AgentSession`; native agent endpoints stay guest-local |

#### Concrete flow: laptop asleep, sandbox running, iPad opens an existing role

When the developer laptop is asleep and the SBX microVM is already running on the sandbox host, opening an existing role from an iPad executes entirely between the iPad, the running guest `EditorBackend`, and the sandbox-host `service://workstation-cp` with zero laptop involvement:

```mermaid
sequenceDiagram
    participant iPad as iPad Pro Browser
    participant Ed as Guest EditorBackend (Start-CodeTunnel)
    participant Launch as Guest Start-AgentSession
    participant HostS as Guest Native Host Server (loopback)
    participant GW as Sandbox-Host Guest Gateway (virtio-vsock)
    participant CP as Sandbox-Host service://workstation-cp
    participant Store as Durable Host Control-Plane Store

    Note over iPad,Store: Developer laptop is asleep (completely outside this path)
    iPad->>Ed: Open existing role profile task over outbound Dev Tunnel (W1)
    Ed->>Launch: Spawn terminal running Start-AgentSession(role=coder)
    Launch->>HostS: Probe guest-local native session inventory
    HostS-->>Launch: Inventory snapshot (native_session_id observed)
    Launch->>GW: EnsureHostServer + ResolveOrCreateRole(env, coder, inventory)
    GW->>CP: Deliver RPC tagged with hypervisor-bound (env_id, runtime_id, runtime_fencing_epoch)
    CP->>CP: Authenticate hypervisor tuple, verify runtime_fencing_epoch active and Guest-tier ACL
    CP->>Store: Acquire per-role lock; read RoleBinding (BOUND, rev=4, role_fencing_epoch=2)
    CP->>Store: Verify native_session_id matches inventory; commit view attach metadata at store_revision+1
    Store-->>CP: Committed RoleBinding(BOUND, rev=4, role_fencing_epoch=2)
    CP-->>GW: Attach coordinates (native_session_id, working_directory, rev=4, role_fencing_epoch=2)
    GW-->>Launch: Return attach coordinates
    Launch->>HostS: Attach guest-local viewer to native_session_id
    HostS-->>Ed: Render live session stream inside editor terminal
    Ed-->>iPad: Display existing Coder session
```

**Authenticating and committing component:** The sandbox-host **`service://workstation-cp`** authenticates the request from the hypervisor-bound virtio-vsock connection metadata `(environment_id, runtime_id, runtime_fencing_epoch)` (not a guest-forged string), checks that the RPC is allowed in the Guest Role-Launcher tier, acquires the durable host lock, and commits the reconciled binding/view state to the host store. Disconnecting the iPad and reconnecting later repeats the exact same path and reattaches to the original `native_session_id`. Waking a **stopped** sandbox from an iPad while the laptop sleeps is a separate Operator-tier action routed through the off-box human-authenticated `service://access-router` (tracked under D2 / `WCP-007`).

#### Privilege-tier and shared-guest authority enforcement

Because all five specialist roles share one microVM runtime identity, `service://workstation-cp` classifies every caller into four explicit principal tiers and rejects calls lacking the required tier with `PERMISSION_DENIED` (`AuthorityRequiredDetail`):

| Principal tier | How authenticated by `service://workstation-cp` | Authorized operations | Explicitly forbidden |
| --- | --- | --- | --- |
| `OPERATOR_HUMAN` | Sandbox-host UDS OS peer identity of the Owner's account, SSH Operation B (`Hop 2b-cp`) UDS forward, or `service://access-router` verified human session token minted outside guest reach | Full lifecycle (`Create`/`Replace`/`DeleteRuntime`, `RetireEnvironment`), `ResolveApproval`, `RecordSuccession`, `UpsertPolicyRule`, `UpsertCredentialBinding`, `RestoreRecoveryPoint`, `ExpireRecoveryPoint`, all read/watch RPCs | None within policy bounds |
| `GUEST_RUNTIME` | Hypervisor-bound virtio-vsock channel pinned to active `(environment_id, runtime_id, runtime_fencing_epoch)` | Scoped reads (`GetEnvironment`, `GetRoleBinding`, `ListRoleBindings`, `GetApproval`, `GetVerificationSnapshot`, `InspectDirtyState`), `EnsureHostServer`, `ResolveOrCreateRole`, `ReconcileRoleCreation`, `StopScopedTarget(VIEW\|TURN)`, `GitStage`, `GitCommit`, `GitStash`, `GitPush`, `CreateVerificationSnapshot`, advisory `RecordVerificationReceipt(SHARED_GUEST_ADVISORY)` | `ResolveApproval`, `RecordSuccession`, `ReplaceRuntime`, `DeleteRuntime`, `StopScopedTarget(HOST_SERVER\|RUNTIME\|ENVIRONMENT)`, policy/credential writes, `HOST_ISOLATED_VERIFIER` receipts, `RestoreRecoveryPoint`, `ExpireRecoveryPoint` |
| `HOST_ISOLATED_VERIFIER` | Host-attested OS/runner credential presented by the isolated host Verifier Runner outside the schedule microVM write boundary | `GetVerificationSnapshot`, `RecordVerificationReceipt(HOST_ISOLATED_VERIFIER)`, read-only inspection of pinned candidate snapshots | Workspace mutation, runtime lifecycle mutation, `ResolveApproval`, `RecordSuccession` |
| `SERVICE_INTERNAL` | Host-local loopback/UDS mutual service identity (`service://git-recovery`, DevLore reconciler) | Internal reconciliation, `PreservationReceipt` issuance, idle-reaper `desired_state=STOPPED` transitions, archive spool status updates | Bypassing Owner approval for S8 succession or runtime destruction |

### 5.2 Resource and identity model

Every declarative resource carries `ResourceMeta` (`id`, immutable `uid`, `etag` for optimistic concurrency, `generation` vs. `observed_generation` for reconciliation visibility, `labels`, `annotations`, and timestamps) and separates desired `spec` from observed `status`.

| Resource | URI scheme (DevLore D6) | Lifetime | Authoritative owner | Key responsibility |
| --- | --- | --- | --- | --- |
| `Environment` | `workstation://env/<owner>/<repo>/<num>` | Schedule (or pre-schedule context) | `service://workstation-cp` | Durable logical identity, active runtime binding, `runtime_fencing_epoch`, and schedule reference |
| `SandboxRuntime` | `sbx://runtime/<host>/<sandbox_name>` | MicroVM instance (replaceable) | `service://workstation-cp` + `sandboxd` | Kit v3 + mixins, compute/private-Docker quotas, connectivity, lifecycle policy, VM phase and usage |
| `Workspace` | `workstation://workspace/<id>` | Independent (survives `sbx rm`) | `service://workstation-cp` + `service://git-recovery` | Four SBX workspace modes, host-clone layout, `.git` isolation policy, `PreservationReceipt`, and diagnostic `DirtyState` |
| `GitRecoveryPoint` | `workstation://recovery/<ws_id>/<point_id>` | Independent host retention lifetime | `service://git-recovery` | Immutable host-captured recovery point for acknowledged `STAGE`, `COMMIT`, `STASH`, or `PUSH` operations |
| `VerificationSnapshot` | `workstation://snapshot/<snap_id>` | Immutable audit retention lifetime | `service://git-recovery` + `service://workstation-cp` | Read-only candidate input pinned to `candidate_tree_oid` + `base_commit_oid` (pre-commit) or `candidate_commit_oid` (post-commit) |
| `VerificationReceipt` | `workstation://receipt/<receipt_id>` | Retained compliance audit record | `service://workstation-cp` | Verdict bound to a `VerificationSnapshot` with explicit `verifier_trust_tier` (`HOST_ISOLATED_VERIFIER` vs. `SHARED_GUEST_ADVISORY`) |
| `EditorBackend` | `workstation://editor/<env_id>/<id>` | Device/editor backend lifetime | `service://workstation-cp` + editor service | Independent desktop/iPad tunnel/server instances with `<= 20`-char tunnel names and `.code-workspace` generation |
| `HostServer` | `workstation://host/<env_id>/<host>` | Runtime daemon lifetime | `service://workstation-cp` + host driver | Shared `agy`, `claude`, `codex`, or `opencode` server health, version, capability matrix, and `NativeStateContract` |
| `RoleBinding` | `workstation://role/<env_id>/<role>` | Environment lifetime (across succession) | `service://workstation-cp` + native host | One authoritative native session per role with `binding_revision`, independent `role_fencing_epoch`, and `SuccessionRecord` |
| `ApprovalReceipt` | `workstation://approval/<env_id>/<role>/<slot_id>` | Retained audit/reconciliation window | `service://workstation-cp` | Single lockable decision slot per pending native approval request storing `expected_scope_hash`, verdict, and human authority citation |
| `OperationReceipt` | `workstation://op/<op_id>` | Retained audit/reconciliation window | `service://workstation-cp` | Intent-before-action record, `idempotency_key`, expected revision, and observed outcome (`PENDING`/`SUCCEEDED`/`FAILED`/`UNKNOWN`) |
| `PolicyRule` | `sbx://policy/<scope>/<rule_id>` | Global, kit (boot-immutable), or runtime-scoped | `service://workstation-cp` + `sandboxd` proxy | Canonical seven-level allow/deny egress rules, dry-run evaluation, and egress audit stream |
| `CredentialBinding` | `sbx://secret/<scope>/<name>` | Global or sandbox-scoped | Host secret store + proxy | Host-side secret reference mapped to placeholder/header injection on allow-listed hosts only |

#### Canonical Protobuf schema (resources and services)

```protobuf
syntax = "proto3";
package noblefactor.workstation.v1;

import "google/protobuf/duration.proto";
import "google/protobuf/empty.proto";
import "google/protobuf/field_mask.proto";
import "google/protobuf/struct.proto";
import "google/protobuf/timestamp.proto";

// --- Common metadata, watch cursors, and conditions ---

message ResourceMeta {
  string id = 1;                       // Human slug (unique among active peers)
  string uid = 2;                      // Server-assigned immutable UUID (prevents delete/recreate aliasing)
  string etag = 3;                     // Optimistic concurrency token required for guarded writes
  int64 generation = 4;                // Incremented on every Spec change
  int64 observed_generation = 5;       // Latest Spec generation observed by the reconciler
  map<string, string> labels = 6;
  map<string, string> annotations = 7;
  google.protobuf.Timestamp create_time = 8;
  google.protobuf.Timestamp update_time = 9;
  google.protobuf.Timestamp delete_time = 10;
}

message Condition {
  string type = 1;                     // e.g., "VmReady", "ProxyReady", "DockerdReady", "SpoolHealthy"
  enum Status {
    STATUS_UNSPECIFIED = 0;
    TRUE = 1;
    FALSE = 2;
    UNKNOWN = 3;
  }
  Status status = 2;
  string reason = 3;
  string message = 4;
  google.protobuf.Timestamp last_transition_time = 5;
}

// Collection watch cursor format:
//   WatchEvent.resume_token: "<collection>:<store_revision>:<event_ordinal>" (1-based within store_revision)
//   List*Response.list_revision: "<collection>:<store_revision>:max"
// A disconnect after event (R, 1) of a multi-resource transaction resumes at (R, 2) without loss.
message WatchRequest {
  string filter = 1;
  string resume_token = 2;             // Maps 1:1 to HTTP SSE Last-Event-ID
  bool send_initial_state = 3;
}

message WatchEvent {
  enum Type {
    TYPE_UNSPECIFIED = 0;
    ADDED = 1;
    MODIFIED = 2;
    DELETED = 3;
    BOOKMARK = 4;                      // Advances cursor to "<collection>:<store_revision>:max"
    RESET = 5;                         // Cursor compacted; client must re-List and resume from list_revision
  }
  Type type = 1;
  uint64 store_revision = 2;           // Monotonic 64-bit control-plane store transaction revision
  uint32 event_ordinal = 3;            // Monotonic 1-based ordinal for multi-resource atomic commits
  string resume_token = 4;             // Canonical "<collection>:<store_revision>:<event_ordinal>"
  oneof resource {
    Environment environment = 5;
    SandboxRuntime runtime = 6;
    Workspace workspace = 7;
    EditorBackend editor_backend = 8;
    HostServer host_server = 9;
    RoleBinding role_binding = 10;
    ApprovalReceipt approval_receipt = 11;
  }
}

// --- Environment and SandboxRuntime ---

message Environment {
  ResourceMeta meta = 1;
  EnvironmentSpec spec = 2;
  EnvironmentStatus status = 3;
}

message EnvironmentSpec {
  string schedule_key = 1;             // e.g., "NobleFactor/noblefactor-engprod#642" (empty for pre-schedule D1)
  string epic_or_feature_key = 2;      // Authoritative parent context when schedule_key is empty (D1)
  string schedule_title = 3;           // Exact GitHub title used in "<schedule> | <title> | <Role>"
  enum DesiredState {
    DESIRED_STATE_UNSPECIFIED = 0;
    ACTIVE = 1;
    STOPPED = 2;
    RETIRED = 3;                       // Requires authorized reactivation; preserves audit history
  }
  DesiredState desired_state = 4;
  string target_host = 5;              // Sandbox host identity (always-awake host running service://workstation-cp)
  repeated string workspace_ids = 6;   // Durable schedule workspace and read-only reference workspaces
  map<string, string> role_hosts = 7;  // Role key -> native host ("agy", "claude", "codex", "opencode")
  string handbook_rel_path = 8;        // Relative to /home/agent/Workspace
}

message EnvironmentStatus {
  enum Phase {
    PHASE_UNSPECIFIED = 0;
    STOPPED = 1;
    STARTING = 2;
    READY = 3;
    DEGRADED = 4;
    UNAVAILABLE = 5;
    RETIRED = 6;
  }
  Phase phase = 1;
  string active_runtime_id = 2;        // At most one active SandboxRuntime per Environment (W4)
  uint64 runtime_fencing_epoch = 3;    // Incremented ONLY on whole-runtime replacement (ReplaceRuntime)
  string state_change_reason = 4;      // e.g., "OWNER_REQUEST", "IDLE_TIMEOUT", "HOST_REBOOT"
  repeated Condition conditions = 5;
}

message SandboxRuntime {
  ResourceMeta meta = 1;
  SandboxRuntimeSpec spec = 2;
  SandboxRuntimeStatus status = 3;
}

message SandboxRuntimeSpec {
  string environment_id = 1;
  uint64 runtime_fencing_epoch = 2;    // Must match EnvironmentStatus.runtime_fencing_epoch to retain VM authority
  string sandbox_name = 3;             // 2..63 char SBX slug derived from schedule_key (WCP-005)
  enum DesiredState {
    DESIRED_STATE_UNSPECIFIED = 0;
    RUNNING = 1;
    STOPPED = 2;
  }
  DesiredState desired_state = 4;

  // Boot-immutable fields (changing kit/network-policy@1, mixins, compute, or boot_workspaces requires ReplaceRuntime)
  string target_host = 5;
  string base_agent = 6;               // e.g., "shell" or workload kit agent ref
  KitRef kit = 7;                      // Pinned OCI kit v3 digest; kit network-policy@1 deny/allow rules are boot-immutable
  repeated MixinRef mixins = 8;
  ComputeSpec compute = 9;
  repeated WorkspaceBinding boot_workspaces = 10;

  // Live-reconcilable fields (hot-applied via UpdateRuntime + FieldMask)
  NetworkPolicyOverride network_policy = 11; // Runtime-scoped rules; cannot override global DENY or kit DENY
  repeated CredentialBinding credential_bindings = 12;
  map<string, string> env = 13;        // Strictly non-secret environment variables
  ConnectivitySpec connectivity = 14;
  LifecyclePolicy lifecycle = 15;
}

message KitRef {
  string ref = 1;                      // Digest-pinned ref, e.g., "ghcr.io/noblefactor/workstation@sha256:..."
  map<string, string> args = 2;
}

message MixinRef {
  string ref = 1;
  google.protobuf.Struct config = 2;
}

message ComputeSpec {
  uint32 vcpus = 1;
  uint64 memory_mib = 2;
  uint64 rootfs_mib = 3;
  bool enable_private_dockerd = 4;
  uint64 docker_storage_mib = 5;
}

message ConnectivitySpec {
  bool enable_ssh = 1;
  repeated PortForward port_forwards = 2; // Loopback-only host previews; editor tunnels are EditorBackend
}

message PortForward {
  uint32 guest_port = 1;
  uint32 host_port = 2;
  string protocol = 3;                 // "tcp" | "http"
}

message LifecyclePolicy {
  google.protobuf.Duration idle_timeout = 1; // Mutates desired_state=STOPPED with reason IDLE_TIMEOUT
  google.protobuf.Duration max_lifetime = 2;
  bool wake_on_connect = 3;
}

message SandboxRuntimeStatus {
  enum Phase {
    PHASE_UNSPECIFIED = 0;
    PROVISIONING = 1;
    READY = 2;
    DEGRADED = 3;
    STOPPING = 4;
    STOPPED = 5;
    FENCED = 6;                        // runtime_fencing_epoch revoked; awaiting teardown
    TERMINATING = 7;
    FAILED = 8;
  }
  Phase phase = 1;
  string guest_hostname = 2;
  string vm_ip = 3;
  string ssh_endpoint = 4;
  string guest_gateway_channel_id = 5; // Hypervisor-bound virtio-vsock identifier
  string pinned_sbx_version = 6;       // Observed sandboxd/sbx version used for policy qualification
  repeated Condition conditions = 7;
  ResourceUsage usage = 8;
  google.protobuf.Timestamp last_heartbeat = 9;
}

message ResourceUsage {
  double cpu_cores_used = 1;
  uint64 memory_mib_used = 2;
  uint64 rootfs_mib_used = 3;
  uint64 docker_storage_mib_used = 4;
}

// --- Workspace, Host Git Recovery, and Verification Snapshots ---

message Workspace {
  ResourceMeta meta = 1;
  WorkspaceSpec spec = 2;
  WorkspaceStatus status = 3;
}

message WorkspaceSpec {
  enum Mode {
    MODE_UNSPECIFIED = 0;
    DIRECT = 1;                        // Direct host directory mount via virtiofs
    HOST_WORKTREE = 2;                 // Host-managed secondary Git worktree on an isolated branch
    CLONE = 3;                         // Isolated schedule workspace seeded from dedicated read-only host clone
    MOUNTLESS = 4;                     // In-guest clone from remote Git URL; no host checkout mounted
  }
  Mode mode = 1;
  string repository = 2;               // "<owner>/<name>"
  string host_sandbox_clone_path = 3;  // Dedicated host sandbox clone (distinct from personal dev clone)
  string repo_url = 4;
  string base_ref = 5;
  string branch = 6;
  GitIsolationPolicy git_isolation = 7;
  bool durable_across_rm = 8;          // True for schedule workspaces; false only for explicit scratch
}

message GitIsolationPolicy {
  bool protect_personal_dev_clone = 1; // Personal checkout stays unmounted and untouched by sbx remotes
  bool require_host_git_recovery = 2;  // Stage, commit, stash, and push must persist host recovery points before ack
  bool block_host_git_hooks = 3;       // Guest has no writable path to host .git/hooks or recovery refs
  bool read_only_main_git_config = 4;  // Prevents core.fsmonitor or core.sshCommand host escape
  bool trusted_publisher_only = 5;     // Agent has no direct push credential; remote writes use Trusted Publisher
  bool no_tags_on_host_fetch = 6;      // Host fetches from sandbox remotes use explicit branch refspecs + --no-tags
}

message WorkspaceBinding {
  string workspace_id = 1;
  string guest_mount_path = 2;         // e.g., "/home/agent/Workspace/NobleFactor/noblefactor-engprod"
  bool read_only = 3;
}

message WorkspaceStatus {
  string attached_runtime_id = 1;
  string guest_mount_path = 2;
  string head_commit = 3;
  DirtyState dirty = 4;
  PreservationReceipt latest_preservation = 5;
  google.protobuf.Timestamp last_sync_time = 6;
}

message DirtyState {
  bool is_dirty = 1;                   // True when modified, untracked, unpushed, or unpreserved ops > 0
  uint32 modified_files = 2;
  uint32 untracked_files = 3;
  uint32 unpushed_commits = 4;
  uint32 stash_count = 5;              // Diagnostic only; stash safety is proved by host GitRecoveryPoint restoration
  uint32 unknown_git_operations = 6;   // Non-zero blocks teardown until reconciled or Owner-dispositioned
  string diff_summary = 7;
}

message GitRecoveryPoint {
  string point_id = 1;
  string workspace_id = 2;
  string environment_id = 3;
  enum OperationKind {
    OPERATION_KIND_UNSPECIFIED = 0;
    STAGE = 1;                         // Captures staged blobs, conflict stages 1/2/3, and split-index dependencies
    COMMIT = 2;                        // Captures exact commit and ancestry before amend/reset/delete
    STASH = 3;                         // Captures base, staged, working, and untracked/ignored files before drop/clear
    PUSH = 4;                          // Captures proposed + prior OIDs, destination ref, and expected_old_oid
  }
  OperationKind kind = 4;
  string recovery_ref = 5;             // Protected ref inside host recovery store (unreachable to guest writes)
  string object_oid = 6;               // Commit, stash, or staged tree OID retained in host recovery store
  string index_snapshot_ref = 7;       // Retained index + shared-index bundle for STAGE/STASH fidelity
  string destination_ref = 8;          // Populated for PUSH
  string expected_old_oid = 9;         // CAS guard recorded prior to PUSH
  enum PushOutcome {
    PUSH_OUTCOME_UNSPECIFIED = 0;
    ACCEPTED = 1;
    REJECTED = 2;
    UNKNOWN = 3;                       // Reply lost; recovery objects retained until reconciled
  }
  PushOutcome push_outcome = 10;
  string operation_id = 11;
  google.protobuf.Timestamp capture_time = 12;
}

message PreservationReceipt {
  string receipt_id = 1;
  string workspace_id = 2;
  bool verified_outside_vm = 3;        // True only when host confirms objects/refs reside outside outgoing VM disk
  repeated string verified_recovery_point_ids = 4;
  bool zero_unknown_operations = 5;
  google.protobuf.Timestamp verified_at = 6;
}

message VerificationSnapshot {
  string snapshot_id = 1;
  string workspace_id = 2;
  string environment_id = 3;
  enum Stage {
    STAGE_UNSPECIFIED = 0;
    PRE_COMMIT = 1;                    // Hook runs before commit exists: binds candidate_tree_oid + base_commit_oid
    POST_COMMIT = 2;                   // Commit exists: binds candidate_commit_oid + candidate_tree_oid + base_commit_oid
    PR_REVIEW = 3;                     // Closing review over immutable candidate commit and base
  }
  Stage stage = 4;
  string candidate_tree_oid = 5;       // Immutable git write-tree OID from host-captured staged index or commit^{tree}
  string base_commit_oid = 6;          // HEAD/parent commit OID at snapshot creation (empty for root commit)
  string candidate_commit_oid = 7;     // Empty for PRE_COMMIT; populated for POST_COMMIT / PR_REVIEW
  string recovery_point_id = 8;        // Host GitRecoveryPoint backing this immutable snapshot
  string guest_ro_mount_path = 9;      // e.g., "/home/agent/Snapshots/<snapshot_id>" (read-only)
  string host_verifier_path = 10;      // Path exposed to Host-Isolated Verifier Runner outside schedule VM
  string policy_digest = 11;
  string check_env_digest = 12;
  map<string, string> dependency_digests = 13;
  google.protobuf.Timestamp create_time = 14;
}

message VerificationReceipt {
  string receipt_id = 1;
  string snapshot_id = 2;
  string verifier_role = 3;            // "auditor" | "reviewer"
  enum VerifierTrustTier {
    VERIFIER_TRUST_TIER_UNSPECIFIED = 0;
    HOST_ISOLATED_VERIFIER = 1;        // Required for binding pre-commit/integration/closing-review gates
    SHARED_GUEST_ADVISORY = 2;         // Emitted from inside shared schedule microVM; advisory only
  }
  VerifierTrustTier trust_tier = 4;
  string verifier_principal = 5;       // Host-authenticated verifier identity
  string candidate_tree_oid = 6;       // Copied from VerificationSnapshot; verified by GitCommit / integration gate
  string base_commit_oid = 7;
  string candidate_commit_oid = 8;
  string policy_digest = 9;
  string check_env_digest = 10;
  enum Verdict {
    VERDICT_UNSPECIFIED = 0;
    PASS = 1;
    FAIL = 2;
    INCONCLUSIVE = 3;
  }
  Verdict verdict = 11;
  string coverage_summary = 12;
  repeated string finding_refs = 13;
  string override_approval_ref = 14;   // Explicit Owner override citation if gating failure is overridden
  google.protobuf.Timestamp create_time = 15;
}

// --- EditorBackend, HostServer, RoleBinding, ApprovalReceipt ---

message EditorBackend {
  ResourceMeta meta = 1;
  EditorBackendSpec spec = 2;
  EditorBackendStatus status = 3;
}

message EditorBackendSpec {
  string environment_id = 1;
  string runtime_id = 2;
  string backend_id = 3;               // Stable compact discriminator, e.g., "d1" (desktop), "i1" (iPad)
  string provider = 4;                 // e.g., "vscode-tunnel", "code-server" (D2)
  string instance_name = 5;            // <= 20 chars derived from (schedule_key, backend_id) (WCP-005)
  string workspace_file_path = 6;      // Generated by New-CodeWorkspace under /home/agent/Workspace/
  bool desired_running = 7;
}

message EditorBackendStatus {
  enum State {
    STATE_UNSPECIFIED = 0;
    ABSENT = 1;
    STARTING = 2;
    AWAITING_LOGIN = 3;
    READY = 4;
    FAILED = 5;
  }
  State state = 1;
  string tunnel_uri = 2;
  string browser_uri = 3;
  uint32 connected_clients = 4;
}

message HostServer {
  ResourceMeta meta = 1;
  HostServerSpec spec = 2;
  HostServerStatus status = 3;
}

message NativeStateContract {
  enum DurabilityMode {
    DURABILITY_MODE_UNSPECIFIED = 0;
    DURABLE_VERIFIED = 1;              // Native conversation store resides on durable host/persistent storage
    EXPORTABLE = 2;                    // Host driver exports/imports verified bundle before VM destruction
    EPHEMERAL_ONLY = 3;                // Native state dies with VM disk; blocks planned destruction of BOUND roles
    UNVERIFIED = 4;                    // Default until D3 qualification proves restoration for pinned host release
  }
  DurabilityMode mode = 1;
  string storage_locator = 2;          // Guest/host volume path or export adapter identifier
  bool supports_pending_approval_resume = 3;
  string qualified_host_version = 4;
}

message HostServerSpec {
  string environment_id = 1;
  string runtime_id = 2;
  string host_name = 3;                // "agy", "claude", "codex", "opencode"
  string pinned_version = 4;
  bool desired_running = 5;
  NativeStateContract native_state_contract = 6;
}

message HostServerStatus {
  enum State {
    STATE_UNSPECIFIED = 0;
    STOPPED = 1;
    STARTING = 2;
    READY = 3;
    UNREACHABLE = 4;                   // Never assumed absent without confirmation (I6)
    FAILED = 5;
  }
  State state = 1;
  string observed_version = 2;
  repeated string assigned_role_ids = 3;
  map<string, string> capability_evidence = 4; // "demonstrated" | "documented_untested" | "unsupported" | "inconclusive"
  NativeStateContract observed_durability = 5;
}

message RoleBinding {
  ResourceMeta meta = 1;
  RoleBindingSpec spec = 2;
  RoleBindingStatus status = 3;
}

message RoleBindingSpec {
  string environment_id = 1;
  string role = 2;                     // "designer", "planner", "coder", "auditor", "reviewer"
  string host_name = 3;                // "agy", "claude", "codex", "opencode"
  string working_directory = 4;
  string model = 5;                    // Optional pinned model; no silent billable fallback
  repeated ResourceDigest reading_sources = 6; // SHA-256 digests of commandments and role page
}

message ResourceDigest {
  string path = 1;
  string sha256 = 2;
}

message RoleBindingStatus {
  enum State {
    STATE_UNSPECIFIED = 0;
    NEVER_CREATED = 1;                 // Only state authorizing first native creation (I2)
    CREATION_PENDING = 2;              // Intent persisted; lost reply requires discovery, never duplicate create
    BOUND = 3;                         // Authoritative native_session_id confirmed
    RECOVERY_BLOCKED = 4;              // Missing/unresumable native session; requires I6/S8
    FENCED = 5;                        // Superseded after Owner-approved single-role succession (W3)
  }
  State state = 1;
  int64 binding_revision = 2;          // Validated on every attach, submit, approval, and succession
  uint64 role_fencing_epoch = 3;       // Scoped strictly to THIS role; incremented ONLY on RecordSuccession (S8)
  string host_server_id = 4;
  string native_session_id = 5;
  string session_title = 6;            // Exact "<owner>/<repo>#<num> | <title> | <Role>"
  string pending_operation_id = 7;
  uint32 active_views = 8;
  SuccessionRecord succession = 9;
}

message SuccessionRecord {
  string prior_native_session_id = 1;
  int64 prior_binding_revision = 2;
  uint64 fenced_role_epoch = 3;        // Prior role_fencing_epoch revoked without disrupting sibling roles
  string owner_approval_ref = 4;       // Explicit Owner approval citation scoped strictly to this role (S8)
  string incident_summary = 5;
  repeated string context_gaps = 6;
  google.protobuf.Timestamp cutover_time = 7;
}

// Single decision slot per pending native approval request.
// Lock key: (environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)
// expected_scope_hash is stored ON the slot (NEVER in the lock key) and checked inside the lock.
message ApprovalSlotKey {
  string environment_id = 1;
  string role = 2;
  int64 binding_revision = 3;
  string native_session_id = 4;
  string native_turn_id = 5;
  string native_request_id = 6;
}

message ApprovalReceipt {
  ApprovalSlotKey slot = 1;
  uint64 role_fencing_epoch = 2;
  string expected_scope_hash = 3;      // Canonical digest of exact requested action/scope recorded on slot creation
  string action_summary = 4;
  enum State {
    STATE_UNSPECIFIED = 0;
    APPROVAL_PENDING = 1;
    SUBMITTING = 2;                    // Verdict durably persisted before forwarding to native host driver
    RESOLVED = 3;
    UNKNOWN = 4;                       // Native reply lost; readback required before retry or new permission
    EXPIRED = 5;
  }
  State state = 5;
  enum Decision {
    DECISION_UNSPECIFIED = 0;
    APPROVED = 1;
    DENIED = 2;
  }
  Decision decision = 6;
  string decided_by_principal = 7;     // Human-authenticated OPERATOR_HUMAN principal (never guest runtime alone)
  string authority_ref = 8;
  string operation_id = 9;
  google.protobuf.Timestamp create_time = 10;
  google.protobuf.Timestamp decide_time = 11;
}

// --- OperationReceipt, PolicyRule, CredentialBinding, NetworkEvent ---

message OperationReceipt {
  string operation_id = 1;
  string idempotency_key = 2;
  string target_uri = 3;
  string action = 4;
  string actor = 5;
  string authority_ref = 6;
  int64 expected_binding_revision = 7;
  enum State {
    STATE_UNSPECIFIED = 0;
    PENDING = 1;
    SUCCEEDED = 2;
    FAILED = 3;
    UNKNOWN = 4;                       // Reply lost; reconciliation required before any retry
  }
  State state = 8;
  string error_code = 9;
  string error_message = 10;
  google.protobuf.Struct observed_outcome = 11;
  google.protobuf.Timestamp create_time = 12;
  google.protobuf.Timestamp update_time = 13;
}

message NetworkPolicyOverride {
  enum BaseStance {
    BASE_STANCE_UNSPECIFIED = 0;       // Inherits global daemon stance (DENY_ALL default)
    DENY_ALL = 1;
    BALANCED = 2;
    ALLOW_ALL = 3;
  }
  BaseStance base_stance = 1;
  repeated PolicyRule rules = 2;
}

message PolicyRule {
  string id = 1;
  string scope = 2;                    // "global", "kit/<ref>", or "runtime/<id>"
  enum Effect {
    EFFECT_UNSPECIFIED = 0;
    ALLOW = 1;
    DENY = 2;                          // Precedence: global DENY > kit DENY > runtime DENY > runtime ALLOW > kit ALLOW > global ALLOW > BaseStance
  }
  Effect effect = 3;
  string target = 4;                   // Hostname, wildcard, or CIDR
  string protocol = 5;                 // "https", "http", "tcp", "udp"
  repeated uint32 ports = 6;
  bool boot_immutable = 7;             // True for kit network-policy@1 rules (requires ReplaceRuntime to change)
  google.protobuf.Timestamp expires_at = 8;
}

message CredentialBinding {
  string name = 1;
  string secret_ref = 2;               // Host-resolved ref: "sbx://...", "op://...", keychain ref
  repeated string allowed_hosts = 3;   // Proxy injects secret ONLY for requests matching these hosts
  oneof injection {
    string env_placeholder = 4;
    string http_header = 5;
  }
}

message NetworkEvent {
  google.protobuf.Timestamp timestamp = 1;
  string runtime_id = 2;
  string target_host = 3;
  uint32 target_port = 4;
  string protocol = 5;
  enum Decision {
    DECISION_UNSPECIFIED = 0;
    ALLOWED = 1;
    DENIED = 2;
  }
  Decision decision = 6;
  string winning_rule_id = 7;          // Identical across CheckPolicy preview and host-proxy enforcement
  string winning_scope = 8;            // "global" | "kit/<ref>" | "runtime/<id>" | "base_stance"
  bool secret_injected = 9;            // Audit boolean; secret value is never logged
}

// --- Shared-VM Destruction Inventory ---

message RuntimeDestructionInventory {
  string runtime_id = 1;
  repeated RoleBinding affected_roles = 2;
  repeated ApprovalReceipt unresolved_approvals = 3;
  repeated WorkspaceStatus protected_workspaces = 4;
  repeated OperationReceipt unknown_operations = 5;
  repeated NativeStateVerificationResult host_durability_checks = 6;
}

message NativeStateVerificationResult {
  string host_server_id = 1;
  string host_name = 2;
  NativeStateContract.DurabilityMode observed_mode = 3;
  bool preserved_outside_vm = 4;
  repeated string verified_native_session_ids = 5;
  string failure_reason = 6;
}

// --- Complete Service Contracts ---

service EnvironmentService {
  rpc CreateEnvironment(CreateEnvironmentRequest) returns (OperationReceipt);
  rpc GetEnvironment(GetEnvironmentRequest) returns (Environment);
  rpc ListEnvironments(ListEnvironmentsRequest) returns (ListEnvironmentsResponse);
  rpc UpdateEnvironment(UpdateEnvironmentRequest) returns (Environment);
  rpc RetireEnvironment(RetireEnvironmentRequest) returns (OperationReceipt);
  rpc WatchEnvironments(WatchRequest) returns (stream WatchEvent);
}

service RuntimeService {
  rpc CreateRuntime(CreateRuntimeRequest) returns (OperationReceipt);
  rpc GetRuntime(GetRuntimeRequest) returns (SandboxRuntime);
  rpc ListRuntimes(ListRuntimesRequest) returns (ListRuntimesResponse);
  rpc UpdateRuntime(UpdateRuntimeRequest) returns (SandboxRuntime);
  rpc VerifyNativeStatePreserved(VerifyNativeStatePreservedRequest) returns (VerifyNativeStatePreservedResponse);
  rpc ReplaceRuntime(ReplaceRuntimeRequest) returns (OperationReceipt);
  rpc DeleteRuntime(DeleteRuntimeRequest) returns (OperationReceipt);
  rpc WatchRuntimes(WatchRequest) returns (stream WatchEvent);
}

service WorkspaceService {
  rpc CreateWorkspace(CreateWorkspaceRequest) returns (Workspace);
  rpc GetWorkspace(GetWorkspaceRequest) returns (Workspace);
  rpc ListWorkspaces(ListWorkspacesRequest) returns (ListWorkspacesResponse);
  rpc AttachWorkspace(AttachWorkspaceRequest) returns (OperationReceipt);
  rpc SyncWorkspace(SyncWorkspaceRequest) returns (OperationReceipt);
  rpc InspectDirtyState(InspectDirtyStateRequest) returns (InspectDirtyStateResponse);
  rpc ExportDiff(ExportDiffRequest) returns (ExportDiffResponse);
  rpc DetachWorkspace(DetachWorkspaceRequest) returns (OperationReceipt);
  rpc DeleteWorkspace(DeleteWorkspaceRequest) returns (OperationReceipt);
  rpc WatchWorkspaces(WatchRequest) returns (stream WatchEvent);

  // Host-captured Git recovery operations (persist GitRecoveryPoint BEFORE returning success)
  rpc GitStage(GitStageRequest) returns (GitRecoveryPoint);
  rpc GitCommit(GitCommitRequest) returns (GitRecoveryPoint);
  rpc GitStash(GitStashRequest) returns (GitRecoveryPoint);
  rpc GitPush(GitPushRequest) returns (GitRecoveryPoint);
  rpc ListRecoveryPoints(ListRecoveryPointsRequest) returns (ListRecoveryPointsResponse);
  rpc RestoreRecoveryPoint(RestoreRecoveryPointRequest) returns (OperationReceipt);
}

service VerificationService {
  rpc CreateVerificationSnapshot(CreateVerificationSnapshotRequest) returns (VerificationSnapshot);
  rpc GetVerificationSnapshot(GetVerificationSnapshotRequest) returns (VerificationSnapshot);
  rpc RecordVerificationReceipt(RecordVerificationReceiptRequest) returns (VerificationReceipt);
  rpc GetVerificationReceipt(GetVerificationReceiptRequest) returns (VerificationReceipt);
  rpc ListVerificationReceipts(ListVerificationReceiptsRequest) returns (ListVerificationReceiptsResponse);
}

service RoleBindingService {
  rpc EnsureEditorBackend(EnsureEditorBackendRequest) returns (EditorBackend);
  rpc EnsureHostServer(EnsureHostServerRequest) returns (HostServer);
  rpc StopScopedTarget(StopScopedTargetRequest) returns (OperationReceipt);
  rpc ResolveOrCreateRole(ResolveOrCreateRoleRequest) returns (ResolveOrCreateRoleResponse);
  rpc ReconcileRoleCreation(ReconcileRoleCreationRequest) returns (RoleBinding);
  rpc RecordSuccession(RecordSuccessionRequest) returns (RoleBinding);
  rpc GetRoleBinding(GetRoleBindingRequest) returns (RoleBinding);
  rpc ListRoleBindings(ListRoleBindingsRequest) returns (ListRoleBindingsResponse);
  rpc WatchRoleBindings(WatchRequest) returns (stream WatchEvent);
  rpc GetApproval(GetApprovalRequest) returns (ApprovalReceipt);
  rpc ResolveApproval(ResolveApprovalRequest) returns (ResolveApprovalResponse);
  rpc WatchApprovals(WatchRequest) returns (stream WatchEvent);
}

service PolicyService {
  rpc GetEffectivePolicy(GetEffectivePolicyRequest) returns (GetEffectivePolicyResponse);
  rpc UpsertPolicyRule(UpsertPolicyRuleRequest) returns (PolicyRule);
  rpc DeletePolicyRule(DeletePolicyRuleRequest) returns (google.protobuf.Empty);
  rpc UpsertCredentialBinding(UpsertCredentialBindingRequest) returns (CredentialBinding);
  rpc DeleteCredentialBinding(DeleteCredentialBindingRequest) returns (google.protobuf.Empty);
  rpc CheckPolicy(CheckPolicyRequest) returns (CheckPolicyResponse);
  rpc StreamNetworkEvents(StreamNetworkEventsRequest) returns (stream NetworkEvent);
}

service OperationsService {
  rpc GetOperation(GetOperationRequest) returns (OperationReceipt);
  rpc WaitOperation(WaitOperationRequest) returns (OperationReceipt);
  rpc ListOperations(ListOperationsRequest) returns (ListOperationsResponse);
  rpc CancelOperation(CancelOperationRequest) returns (OperationReceipt);
}

// --- Key Request and Response Envelopes ---

message CreateEnvironmentRequest { EnvironmentSpec spec = 1; string idempotency_key = 2; }
message GetEnvironmentRequest { string environment_id = 1; }
message ListEnvironmentsRequest { string filter = 1; int32 page_size = 2; string page_token = 3; }
message ListEnvironmentsResponse { repeated Environment environments = 1; string next_page_token = 2; string list_revision = 3; }
message UpdateEnvironmentRequest { Environment environment = 1; google.protobuf.FieldMask update_mask = 2; string etag = 3; string idempotency_key = 4; }
message RetireEnvironmentRequest { string environment_id = 1; string etag = 2; string owner_approval_ref = 3; string idempotency_key = 4; }

message CreateRuntimeRequest { SandboxRuntimeSpec spec = 1; string idempotency_key = 2; }
message GetRuntimeRequest { string runtime_id = 1; }
message ListRuntimesRequest { string environment_id = 1; int32 page_size = 2; string page_token = 3; }
message ListRuntimesResponse { repeated SandboxRuntime runtimes = 1; string next_page_token = 2; string list_revision = 3; }
message UpdateRuntimeRequest { SandboxRuntime runtime = 1; google.protobuf.FieldMask update_mask = 2; string etag = 3; string idempotency_key = 4; }
message VerifyNativeStatePreservedRequest { string runtime_id = 1; }
message VerifyNativeStatePreservedResponse { bool all_verified = 1; RuntimeDestructionInventory inventory = 2; }
message ReplaceRuntimeRequest {
  string environment_id = 1;
  string outgoing_runtime_id = 2;
  SandboxRuntimeSpec replacement_spec = 3;
  string runtime_owner_approval_ref = 4; // Must cover full RuntimeDestructionInventory (single-role approval is insufficient)
  bool acknowledge_unverified_ephemeral_loss = 5;
  string idempotency_key = 6;
}
message DeleteRuntimeRequest {
  string runtime_id = 1;
  enum OnDirty { ON_DIRTY_UNSPECIFIED = 0; FAIL_IF_DIRTY = 1; PRESERVE_WORKSPACES = 2; FORCE_DISCARD = 3; }
  OnDirty on_dirty = 2;
  bool force_stop_servers = 3;
  string runtime_owner_approval_ref = 4;
  string idempotency_key = 5;
}

message CreateWorkspaceRequest { WorkspaceSpec spec = 1; string idempotency_key = 2; }
message GetWorkspaceRequest { string workspace_id = 1; }
message ListWorkspacesRequest { string environment_id = 1; int32 page_size = 2; string page_token = 3; }
message ListWorkspacesResponse { repeated Workspace workspaces = 1; string next_page_token = 2; string list_revision = 3; }
message AttachWorkspaceRequest { string workspace_id = 1; string runtime_id = 2; string guest_mount_path = 3; bool read_only = 4; string idempotency_key = 5; }
message SyncWorkspaceRequest { string workspace_id = 1; string target_ref = 2; string idempotency_key = 3; }
message InspectDirtyStateRequest { string workspace_id = 1; }
message InspectDirtyStateResponse { DirtyState dirty = 1; PreservationReceipt latest_preservation = 2; }
message ExportDiffRequest { string workspace_id = 1; string base_ref = 2; }
message ExportDiffResponse { string diff_artifact_ref = 1; string sha256 = 2; }
message DetachWorkspaceRequest { string workspace_id = 1; string runtime_id = 2; bool force = 3; string idempotency_key = 4; }
message DeleteWorkspaceRequest { string workspace_id = 1; bool force = 2; string owner_approval_ref = 3; string idempotency_key = 4; }

message GitStageRequest { string workspace_id = 1; repeated string pathspecs = 2; bytes patch_bytes = 3; bool include_conflict_stages = 4; string idempotency_key = 5; }
message GitCommitRequest { string workspace_id = 1; string message = 2; repeated string trailers = 3; string pre_commit_receipt_id = 4; string idempotency_key = 5; }
message GitStashRequest { string workspace_id = 1; string message = 2; bool include_untracked = 3; bool include_ignored = 4; bool keep_index = 5; string idempotency_key = 6; }
message GitPushRequest { string workspace_id = 1; string remote = 2; string source_ref = 3; string destination_ref = 4; string expected_old_oid = 5; bool atomic = 6; string idempotency_key = 7; }
message ListRecoveryPointsRequest { string workspace_id = 1; int32 page_size = 2; string page_token = 3; }
message ListRecoveryPointsResponse { repeated GitRecoveryPoint points = 1; string next_page_token = 2; string list_revision = 3; }
message RestoreRecoveryPointRequest { string workspace_id = 1; string point_id = 2; string target_worktree_or_ref = 3; string idempotency_key = 4; }

message CreateVerificationSnapshotRequest { string workspace_id = 1; VerificationSnapshot.Stage stage = 2; string candidate_commit_oid = 3; string policy_digest = 4; string check_env_digest = 5; string idempotency_key = 6; }
message GetVerificationSnapshotRequest { string snapshot_id = 1; }
message RecordVerificationReceiptRequest { string snapshot_id = 1; string verifier_role = 2; VerificationReceipt.Verdict verdict = 3; string coverage_summary = 4; repeated string finding_refs = 5; string override_approval_ref = 6; string idempotency_key = 7; }
message GetVerificationReceiptRequest { string receipt_id = 1; }
message ListVerificationReceiptsRequest { string snapshot_id = 1; string workspace_id = 2; int32 page_size = 3; string page_token = 4; }
message ListVerificationReceiptsResponse { repeated VerificationReceipt receipts = 1; string next_page_token = 2; string list_revision = 3; }

message EnsureEditorBackendRequest { EditorBackendSpec spec = 1; string idempotency_key = 2; }
message EnsureHostServerRequest { HostServerSpec spec = 1; string idempotency_key = 2; }
message StopScopedTargetRequest {
  string environment_id = 1;
  enum Scope { SCOPE_UNSPECIFIED = 0; VIEW = 1; EDITOR_BACKEND = 2; TURN = 3; HOST_SERVER = 4; RUNTIME = 5; ENVIRONMENT = 6; }
  Scope scope = 2;
  string target_id = 3;                // view_id, editor_backend_id, role, host_server_id, runtime_id, or environment_id
  int64 expected_binding_revision = 4;
  uint64 expected_role_fencing_epoch = 5;
  string reason = 6;
  string idempotency_key = 7;
}
message ResolveOrCreateRoleRequest { string environment_id = 1; string role = 2; RoleBindingSpec requested_spec = 3; repeated string observed_native_session_ids = 4; string idempotency_key = 5; }
message ResolveOrCreateRoleResponse { RoleBinding binding = 1; string attach_native_session_id = 2; string working_directory = 3; }
message ReconcileRoleCreationRequest { string environment_id = 1; string role = 2; string operation_id = 3; repeated string observed_native_session_ids = 4; string idempotency_key = 5; }
message RecordSuccessionRequest { string environment_id = 1; string role = 2; int64 expected_binding_revision = 3; RoleBindingSpec successor_spec = 4; string owner_approval_ref = 5; string incident_summary = 6; repeated string context_gaps = 7; string idempotency_key = 8; }
message GetRoleBindingRequest { string environment_id = 1; string role = 2; }
message ListRoleBindingsRequest { string environment_id = 1; }
message ListRoleBindingsResponse { repeated RoleBinding bindings = 1; string list_revision = 2; }
message GetApprovalRequest { ApprovalSlotKey slot = 1; }
message ResolveApprovalRequest {
  ApprovalSlotKey slot = 1;            // Lock key EXCLUDES scope_hash so each native request has one decision slot
  uint64 expected_role_fencing_epoch = 2;
  string presented_scope_hash = 3;     // Verified inside the lock against slot.expected_scope_hash
  ApprovalReceipt.Decision decision = 4;
  string authority_ref = 5;
  string idempotency_key = 6;
}
message ResolveApprovalResponse { ApprovalReceipt receipt = 1; bool already_resolved = 2; }

message GetEffectivePolicyRequest { string runtime_id = 1; }
message GetEffectivePolicyResponse { NetworkPolicyOverride.BaseStance effective_stance = 1; repeated PolicyRule ordered_rules = 2; string pinned_sbx_version = 3; }
message UpsertPolicyRuleRequest { PolicyRule rule = 1; string idempotency_key = 2; }
message DeletePolicyRuleRequest { string scope = 1; string rule_id = 2; string idempotency_key = 3; }
message UpsertCredentialBindingRequest { string scope = 1; CredentialBinding binding = 2; string idempotency_key = 3; }
message DeleteCredentialBindingRequest { string scope = 1; string name = 2; string idempotency_key = 3; }
message CheckPolicyRequest { string runtime_id = 1; string target_host = 2; uint32 target_port = 3; string protocol = 4; }
message CheckPolicyResponse { NetworkEvent.Decision decision = 1; string winning_rule_id = 2; string winning_scope = 3; }
message StreamNetworkEventsRequest { string runtime_id = 1; string resume_token = 2; }

message GetOperationRequest { string operation_id = 1; }
message WaitOperationRequest { string operation_id = 1; google.protobuf.Duration timeout = 2; }
message ListOperationsRequest { string target_uri = 1; int32 page_size = 2; string page_token = 3; }
message ListOperationsResponse { repeated OperationReceipt operations = 1; string next_page_token = 2; string list_revision = 3; }
message CancelOperationRequest { string operation_id = 1; string idempotency_key = 2; }
```

#### Mutability and state-survival matrices

| `SandboxRuntimeSpec` field group | Mutability | Reconciliation behavior |
| --- | --- | --- |
| `labels`, `annotations`, `desired_state`, `network_policy` (runtime scope only), `credential_bindings`, `connectivity.port_forwards`, `lifecycle` | Live-mutable | Reconciled in place via host `sandboxd` proxy reload or VM state transition without destroying VM disk state |
| `target_host`, `base_agent`, `kit` (including kit `network-policy@1` `DENY` and `ALLOW` rules), `mixins`, `compute`, `boot_workspaces` | Boot-immutable | `UpdateRuntime` returns `FAILED_PRECONDITION` (`ImmutableFieldDetail`); changing a kit or adding kit `network-policy@1` deny rules requires `ReplaceRuntime` (sandbox creation + prior `runtime_fencing_epoch` revocation) |

| Guest and host state category | After `sbx stop` + start | After `sbx rm` (`ReplaceRuntime`) | Durability owner and verification prerequisite |
| --- | --- | --- | --- |
| `Environment`, `RoleBinding`, `ApprovalReceipt`, `OperationReceipt`, `VerificationReceipt`, dual fencing epochs | Preserved | Preserved | Sandbox-host control-plane store (`service://workstation-cp`) |
| Acknowledged Git stages, commits, stashes, and pushes | Preserved | Preserved outside VM | Host Git Recovery Service (`service://git-recovery`) dedicated host clone + recovery refs; verified by `PreservationReceipt` |
| Unstaged working edits not yet staged, committed, or stashed | Preserved | Preserved only on durable host mount or exported diff; lost if strictly ephemeral VM disk | `Workspace` (`durable_across_rm=true`) + `InspectDirtyState` / `ExportDiff` guard |
| Native host conversations (`agy`, `claude`, `codex`, `opencode`) | Preserved on VM disk | Preserved ONLY if `NativeStateContract` is `DURABLE_VERIFIED` or `EXPORTABLE` and `VerifyNativeStatePreserved` passes; otherwise `ReplaceRuntime` fails closed | Per-host durability matrix below (`Agent hosts #459` / D3) |
| Kit binaries (`Start-AgentSession`, `Start-CodeTunnel`, `New-CodeWorkspace`, CLIs, DevLore) | Preserved | Rebuilt from pinned OCI kit v3 digest | OCI registry + `kits/workstation` |
| VS Code tunnel registration and agent subscription sign-ins (`/home/agent/.vscode/cli`, agent config dirs) | Preserved | Lost unless mapped to scoped persistent kit volumes ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability)) | Kit persistent volume or manual re-login |
| Running processes (tunnel, VS Code Server, native agent daemons) | Stopped; restarted on start/attach | Stopped; recreated in replacement runtime | Reconciler + `lifecycle@1` + `Start-AgentSession` |

#### Per-host native conversation durability contract (D3 qualification matrix)

| Native host | Current `NativeStateContract` status | Prerequisite to promote to `DURABLE_VERIFIED` or `EXPORTABLE` | Planned `ReplaceRuntime` behavior while `UNVERIFIED` or `EPHEMERAL_ONLY` |
| --- | --- | --- | --- |
| `agy` | `UNVERIFIED` | Qualify native state storage path or export/import bundle, resume original `native_session_id`, and preserve pending approval across `ReplaceRuntime` on pinned release | Fails closed (`FAILED_PRECONDITION: NativeStatePreservationDetail`); source VM retained |
| `claude` | `UNVERIFIED` | Qualify `~/.claude` / host-mounted persistent volume or verified session export/import restoring original conversation UUID and pending approval across `ReplaceRuntime` | Fails closed (`FAILED_PRECONDITION: NativeStatePreservationDetail`); source VM retained |
| `codex` | `UNVERIFIED` | Qualify Codex app-server thread store persistence plus last-subscriber idle-unload recovery restoring original thread ID and pending approval across `ReplaceRuntime` | Fails closed (`FAILED_PRECONDITION: NativeStatePreservationDetail`); source VM retained |
| `opencode` | `UNVERIFIED` | Qualify OpenCode background service session store persistence or export/import restoring original session ID and pending approval across `ReplaceRuntime` | Fails closed (`FAILED_PRECONDITION: NativeStatePreservationDetail`); source VM retained |

### 5.3 Complete 1:1 RPC-to-REST/SSE and privilege-tier mapping

Every mutating RPC accepts an `idempotency_key` (scoped to `(caller, method, key)` for 24 hours; identical key + differing request payload returns `INVALID_ARGUMENT`) and `etag` or `expected_binding_revision` / `expected_role_fencing_epoch` for optimistic concurrency. Every public RPC has an exact HTTP/2 REST or SSE projection and explicit caller privilege tier:

| Service | RPC | HTTP/2 REST or SSE projection | Allowed caller tier | Notes |
| --- | --- | --- | --- | --- |
| `EnvironmentService` | `CreateEnvironment` | `POST /v1/environments` | `OPERATOR_HUMAN` | Returns `OperationReceipt` |
| `EnvironmentService` | `GetEnvironment` | `GET /v1/environments/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only environment state |
| `EnvironmentService` | `ListEnvironments` | `GET /v1/environments` | `OPERATOR_HUMAN` | Returns `list_revision` watermark |
| `EnvironmentService` | `UpdateEnvironment` | `PATCH /v1/environments/{id}` | `OPERATOR_HUMAN` | Requires `etag` + `update_mask` |
| `EnvironmentService` | `RetireEnvironment` | `POST /v1/environments/{id}:retire` | `OPERATOR_HUMAN` | Verifies workspaces, spool, and zero active runtimes |
| `EnvironmentService` | `WatchEnvironments` | `GET /v1/environments:watch` (SSE) | `OPERATOR_HUMAN` | Resumes via `Last-Event-ID` (`<collection>:<rev>:<ord>`) |
| `RuntimeService` | `CreateRuntime` | `POST /v1/runtimes` | `OPERATOR_HUMAN` | Provisions SBX VM + virtio-vsock gateway |
| `RuntimeService` | `GetRuntime` | `GET /v1/runtimes/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own runtime) | Returns VM status and pinned `sbx` version |
| `RuntimeService` | `ListRuntimes` | `GET /v1/runtimes` | `OPERATOR_HUMAN` | Returns `list_revision` watermark |
| `RuntimeService` | `UpdateRuntime` | `PATCH /v1/runtimes/{id}` | `OPERATOR_HUMAN` | Rejects boot-immutable fields (`kit`, `compute`, `boot_workspaces`) |
| `RuntimeService` | `VerifyNativeStatePreserved` | `POST /v1/runtimes/{id}:verify-native-state` | `OPERATOR_HUMAN` | Produces full `RuntimeDestructionInventory` |
| `RuntimeService` | `ReplaceRuntime` | `POST /v1/runtimes/{id}:replace` | `OPERATOR_HUMAN` | Requires full inventory accounting + runtime approval; increments `runtime_fencing_epoch` |
| `RuntimeService` | `DeleteRuntime` | `DELETE /v1/runtimes/{id}` | `OPERATOR_HUMAN` | Checks `PreservationReceipt`, native durability, and `on_dirty` |
| `RuntimeService` | `WatchRuntimes` | `GET /v1/runtimes:watch` (SSE) | `OPERATOR_HUMAN` | Resumes via `Last-Event-ID` |
| `WorkspaceService` | `CreateWorkspace` | `POST /v1/workspaces` | `OPERATOR_HUMAN` | Registers host clone/worktree and recovery store |
| `WorkspaceService` | `GetWorkspace` | `GET /v1/workspaces/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Includes `latest_preservation` |
| `WorkspaceService` | `ListWorkspaces` | `GET /v1/workspaces` | `OPERATOR_HUMAN` | Returns `list_revision` watermark |
| `WorkspaceService` | `AttachWorkspace` | `POST /v1/workspaces/{id}:attach` | `OPERATOR_HUMAN` | Rejects boot-immutable virtiofs attach on running VM |
| `WorkspaceService` | `SyncWorkspace` | `POST /v1/workspaces/{id}:sync` | `OPERATOR_HUMAN` | Uses explicit branch refspec + `--no-tags` |
| `WorkspaceService` | `InspectDirtyState` | `GET /v1/workspaces/{id}:dirty-state` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Returns diagnostic `DirtyState` + `PreservationReceipt` |
| `WorkspaceService` | `ExportDiff` | `POST /v1/workspaces/{id}:export-diff` | `OPERATOR_HUMAN` | Exports host-archived diff artifact |
| `WorkspaceService` | `DetachWorkspace` | `POST /v1/workspaces/{id}:detach` | `OPERATOR_HUMAN` | Fails closed on unpreserved dirty state or unknown ops |
| `WorkspaceService` | `DeleteWorkspace` | `DELETE /v1/workspaces/{id}` | `OPERATOR_HUMAN` | Retains host recovery points per retention policy |
| `WorkspaceService` | `WatchWorkspaces` | `GET /v1/workspaces:watch` (SSE) | `OPERATOR_HUMAN` | Resumes via `Last-Event-ID` |
| `WorkspaceService` | `GitStage` | `POST /v1/workspaces/{id}/git:stage` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Host captures blobs/conflict stages/split-index before ack |
| `WorkspaceService` | `GitCommit` | `POST /v1/workspaces/{id}/git:commit` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Verifies pre-commit `candidate_tree_oid` receipt; retains commit ref |
| `WorkspaceService` | `GitStash` | `POST /v1/workspaces/{id}/git:stash` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Retains base/staged/working/untracked/ignored before cleaning |
| `WorkspaceService` | `GitPush` | `POST /v1/workspaces/{id}/git:push` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Trusted Publisher checks `expected_old_oid`; retains on `UNKNOWN` |
| `WorkspaceService` | `ListRecoveryPoints` | `GET /v1/workspaces/{id}/recovery-points` | `OPERATOR_HUMAN` | Returns `list_revision` watermark |
| `WorkspaceService` | `RestoreRecoveryPoint` | `POST /v1/workspaces/{id}/recovery-points/{pid}:restore` | `OPERATOR_HUMAN` | Restores into separate host worktree/ref; guest cannot expire |
| `VerificationService` | `CreateVerificationSnapshot` | `POST /v1/verification/snapshots` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Materializes read-only host snapshot from recovery store |
| `VerificationService` | `GetVerificationSnapshot` | `GET /v1/verification/snapshots/{sid}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME`, `HOST_ISOLATED_VERIFIER` | Returns immutable OIDs and mount paths |
| `VerificationService` | `RecordVerificationReceipt` | `POST /v1/verification/receipts` | `HOST_ISOLATED_VERIFIER` (binding), `GUEST_RUNTIME` (advisory only), `OPERATOR_HUMAN` | Server stamps `trust_tier` strictly from caller auth (never request body) |
| `VerificationService` | `GetVerificationReceipt` | `GET /v1/verification/receipts/{rid}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME`, `HOST_ISOLATED_VERIFIER` | Read-only receipt lookup |
| `VerificationService` | `ListVerificationReceipts` | `GET /v1/verification/receipts` | `OPERATOR_HUMAN`, `HOST_ISOLATED_VERIFIER` | Returns `list_revision` watermark |
| `RoleBindingService` | `EnsureEditorBackend` | `POST /v1/environments/{id}/editors:ensure` | `OPERATOR_HUMAN` | Enforces `<= 20`-char tunnel name from `(schedule_key, backend_id)` |
| `RoleBindingService` | `EnsureHostServer` | `POST /v1/environments/{id}/hosts/{host}:ensure` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Serialized per `(environment_id, host_name)` |
| `RoleBindingService` | `StopScopedTarget` | `POST /v1/environments/{id}:stop-target` | `OPERATOR_HUMAN` (all scopes); `GUEST_RUNTIME` (`VIEW` and `TURN` only) | Scoped stop without unintended cascades |
| `RoleBindingService` | `ResolveOrCreateRole` | `POST /v1/environments/{id}/roles/{role}:resolve` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Fail-closed I2 single-session creation/resume |
| `RoleBindingService` | `ReconcileRoleCreation` | `POST /v1/environments/{id}/roles/{role}:reconcile` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Public trigger for lost creation reply recovery |
| `RoleBindingService` | `RecordSuccession` | `POST /v1/environments/{id}/roles/{role}:succeed` | `OPERATOR_HUMAN` | Increments ONLY `role_fencing_epoch`; requires `owner_approval_ref` |
| `RoleBindingService` | `GetRoleBinding` | `GET /v1/environments/{id}/roles/{role}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Returns binding, `binding_revision`, `role_fencing_epoch` |
| `RoleBindingService` | `ListRoleBindings` | `GET /v1/environments/{id}/roles` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Returns `list_revision` watermark |
| `RoleBindingService` | `WatchRoleBindings` | `GET /v1/environments/{id}/roles:watch` (SSE) | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Resumes via `Last-Event-ID` |
| `RoleBindingService` | `GetApproval` | `GET /v1/environments/{id}/roles/{role}/approvals/{req_id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Reads single decision slot state and `expected_scope_hash` |
| `RoleBindingService` | `ResolveApproval` | `POST /v1/environments/{id}/roles/{role}/approvals/{req_id}:resolve` | `OPERATOR_HUMAN` only | Rejects `GUEST_RUNTIME`; locks slot without `scope_hash` |
| `RoleBindingService` | `WatchApprovals` | `GET /v1/environments/{id}/approvals:watch` (SSE) | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Streams pending/resolved approval state to all views |
| `PolicyService` | `GetEffectivePolicy` | `GET /v1/policy/effective` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own runtime) | Returns ordered seven-level rule set + `pinned_sbx_version` |
| `PolicyService` | `UpsertPolicyRule` | `PUT /v1/policy/rules/{scope}/{id}` | `OPERATOR_HUMAN` | Rejects live edit of `kit/*` rules (`ImmutableFieldDetail`) |
| `PolicyService` | `DeletePolicyRule` | `DELETE /v1/policy/rules/{scope}/{id}` | `OPERATOR_HUMAN` | Rejects live delete of `kit/*` rules (`ImmutableFieldDetail`) |
| `PolicyService` | `UpsertCredentialBinding` | `PUT /v1/policy/credentials/{scope}/{name}` | `OPERATOR_HUMAN` | Host-proxy secret binding only |
| `PolicyService` | `DeleteCredentialBinding` | `DELETE /v1/policy/credentials/{scope}/{name}` | `OPERATOR_HUMAN` | Removes host-proxy binding |
| `PolicyService` | `CheckPolicy` | `POST /v1/policy:check` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own runtime) | Dry-run using canonical seven-level table |
| `PolicyService` | `StreamNetworkEvents` | `GET /v1/policy/events` (SSE) | `OPERATOR_HUMAN` | Streams live `NetworkEvent` records |
| `OperationsService` | `GetOperation` | `GET /v1/operations/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own op) | Inspects `PENDING`/`SUCCEEDED`/`FAILED`/`UNKNOWN` |
| `OperationsService` | `WaitOperation` | `POST /v1/operations/{id}:wait` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own op) | Long-poll wait up to `timeout` |
| `OperationsService` | `ListOperations` | `GET /v1/operations` | `OPERATOR_HUMAN` | Returns `list_revision` watermark |
| `OperationsService` | `CancelOperation` | `POST /v1/operations/{id}:cancel` | `OPERATOR_HUMAN` | Requests safe cancellation; never hides `UNKNOWN` side effects |

**Internal reconciler helpers vs. public triggers:** Internal helpers are never exposed as raw RPCs—inventory matching (`chooseSession` logic inside `service://workstation-cp`), host-proxy rule compilation, idle-timeout reaper ticks, and archive spool flushes run inside the core reconciler and are triggered either asynchronously by timers/watchers or synchronously by public RPCs (`ResolveOrCreateRole`, `ReconcileRoleCreation`, `UpdateRuntime`, `StopScopedTarget`).

**Dual-facade trace examples:**
- **Lost creation reply recovery:** `ResolveOrCreateRole` returns `FAILED_PRECONDITION` (`RecoveryBlockedDetail{operation_id: "op-91"}`) because the prior creation reply dropped after writing `CREATION_PENDING`. An operator or guest launcher resolves it identically via gRPC `RoleBindingService.ReconcileRoleCreation(env, coder, "op-91", observed_ids)` or REST `POST /v1/environments/{id}/roles/coder:reconcile` with JSON body `{"operation_id":"op-91","observed_native_session_ids":[...],"idempotency_key":"..."}`. Both paths enter the exact same Go core lock and transition the binding from `CREATION_PENDING` to `BOUND` once inventory confirms the unique assignment marker.
- **Single-turn stop:** Stopping only the Coder's active turn without disturbing sibling roles executes identically via gRPC `RoleBindingService.StopScopedTarget(scope=TURN, target_id="coder", expected_binding_revision=4, expected_role_fencing_epoch=2)` or REST `POST /v1/environments/{id}:stop-target` with `{"scope":"TURN","target_id":"coder","expected_binding_revision":4,"expected_role_fencing_epoch":2,"idempotency_key":"..."}`. Both facades validate `role_fencing_epoch`, forward the native turn interruption through the host driver, and return an `OperationReceipt`.

#### Error semantics (AIP-193 aligned with DevLore Broker)

Errors carry structured `google.rpc.Status` details in gRPC trailers and an equivalent JSON error envelope on REST so callers never parse free-text error strings:

| gRPC code | HTTP status | When returned | Typed detail payload |
| --- | --- | --- | --- |
| `INVALID_ARGUMENT` | 400 | Invalid schedule key, invalid SBX or `> 20`-char tunnel name, shell string instead of argv, or `idempotency_key` reused with a different request fingerprint | `BadRequest` |
| `FAILED_PRECONDITION` | 400 | Missing `PreservationReceipt`, unpreserved dirty state or unknown Git ops on teardown, patching boot-immutable fields (including kit `network-policy@1`), unverified/ephemeral native host durability on `ReplaceRuntime`, incomplete `RuntimeDestructionInventory`, changed `presented_scope_hash` on `ResolveApproval`, stale/missing `candidate_tree_oid` pre-commit receipt, missing fencing before succession, or interrupted role creation blocking duplicate creation | `DirtyWorkspaceDetail`, `PreservationRequiredDetail`, `ImmutableFieldDetail`, `NativeStatePreservationDetail`, `RuntimeInventoryBlockedDetail`, `ApprovalScopeMismatchDetail`, `StaleVerificationReceiptDetail`, `RecoveryBlockedDetail`, `FencingRequiredDetail` |
| `PERMISSION_DENIED` | 403 | Guest runtime calling `OPERATOR_HUMAN` RPCs (`ResolveApproval`, `RecordSuccession`, policy writes, VM destruction), shared-guest caller attempting `HOST_ISOLATED_VERIFIER` receipt, or egress blocked by `global DENY` / `kit DENY` | `AuthorityRequiredDetail`, `PolicyDeniedDetail` |
| `NOT_FOUND` | 404 | Unknown environment, runtime, workspace, recovery point, snapshot, role binding, approval slot, or operation ID | `ResourceInfo` |
| `ALREADY_EXISTS` | 409 | Active resource already owns `id` without a matching `idempotency_key` | `ResourceInfo` |
| `ABORTED` | 409 | `etag`, `expected_binding_revision`, `runtime_fencing_epoch`, or `role_fencing_epoch` optimistic-concurrency mismatch or fenced authority | `ConcurrencyConflictDetail` |
| `RESOURCE_EXHAUSTED` | 429 | Host hypervisor CPU, RAM, disk, recovery-store quota, or VM-count budget exhausted (prevents acknowledging uncaptured Git writes) | `QuotaFailure` |
| `UNAVAILABLE` | 503 | `sandboxd` restarting, `service://git-recovery` draining, sandbox host unreachable, or native host server unreachable (never treated as proof of absence) | `RetryInfo` |

### 5.4 Wire protocol, collection watch replay, and DevLore broker alignment

The workstation control plane reuses DevLore Broker's listener model from [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) while separating collection-watch cursors from per-run console streams:

- **One transport-agnostic Go core, two facades on one HTTP/2 listener:** All state transitions, locking, dual fencing, approval slots, and reconciliation execute in an in-process Go core on the sandbox host. On Hop 1 (local `h2c` over Unix domain socket or Windows named pipe), the HTTP/2 listener demultiplexes gRPC (`Content-Type: application/grpc`) and REST/JSON + SSE over the exact same core.
- **Transaction-safe collection watch replay (`store_revision` + `event_ordinal`):** DevLore assigns `seq` independently per run stream (`2.7-control-plane.md`), so two concurrent runs can each emit `seq = 17`. Collection watches (`WatchEnvironments`, `WatchRuntimes`, `WatchWorkspaces`, `WatchRoleBindings`, `WatchApprovals`) therefore do NOT reuse per-run `seq`. Instead, `service://workstation-cp` assigns a single strictly monotonic 64-bit `store_revision` per committed atomic store transaction across the entire collection, paired with a 1-based `event_ordinal` for each resource mutated within that transaction. Every `List*Response` returns `list_revision = "<collection>:<store_revision>:max"` representing an exact snapshot point; every `WatchEvent` (and SSE `id:`) carries `resume_token = "<collection>:<store_revision>:<event_ordinal>"`. When one transaction mutates two watched resources (emitting `(R, 1)` and `(R, 2)`), a client that disconnects after `(R, 1)` and reconnects with `<collection>:R:1` resumes strictly after `(R, 1)` and receives `(R, 2)` without loss. Implementations may alternatively frame multi-resource commits as an indivisible transaction batch advancing the cursor only after the full batch delivers. Periodic `BOOKMARK` events carry `<collection>:<R>:max`; compacted cursors emit `RESET`, prompting the client to call `List*` and resume from the returned `list_revision`.
- **Console, events, and results stay orthogonal:** Long-running SBX or DevLore subgraphs stream stderr narration and stdout results on DevLore's per-run console stream (`GET /v1/runs/{id}/console`, keyed by per-run `seq`), while operational events, spans, and egress audit records emit natively to OTLP ([Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md)).
- **Why direct `AttachPty` is excluded:** Because W1 routes interactive terminals through `EditorBackend` inside SBX and DevLore keeps stdout/stderr separate, the control plane exposes no `AttachPty` RPC. Programmatic commands use structured argv execution (`6.3-command-execution.md`), never shell strings.

### 5.5 Steady-state DevLore lifecycle interface (D6) for environments and shared services

In steady state, DevLore owns lifecycle execution for **both** per-schedule environments and the shared engineering services outside schedule sandboxes ([D6](../agentic-developer-workstation.decisions.md#d6), [Resource Management](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/4-resource-management.md)):

| DevLore `op.Resource` family | URI scheme | Product-side owner and dependencies | Lifecycle contract |
| --- | --- | --- | --- |
| Schedule environments and sandboxes | `workstation://env/...`, `sbx://runtime/...`, `workstation://workspace/...`, `sbx://policy/...` | DevLore `sbx` provider (`NobleFactor/devlore-cli`) + A1 (`#517`) / A2 (`#518`) | Declarative `Discover`, `GetOrCreate`, `Resolve`, `Shadow`, and compensable trace receipts; never auto-destroys unpreserved workspaces |
| Workstation Control-Plane Service | `service://workstation-cp/<host>` | DevLore lifecycle owner (`NobleFactor/devlore-cli`) + A1 (`#517`) / A4 (`#520`) | Versioned service unit managing the persistent HTTP/2 UDS listener, guest virtio-vsock gateway, and durable store snapshots/migrations |
| Host Git Recovery Service & Trusted Publisher | `service://git-recovery/<host>` | A2 (`#518`) + `#458` + DevLore lifecycle owner | Manages dedicated host clones, independent recovery store lifetime (immune to `writ` unregister/repoint), and Trusted Publisher credentials |
| Shared Evidence Archive | `service://evidence-archive/<host>` | Archive operations (`#490`, `#496`) + A4 (`#520`) | Manages PostgreSQL catalog, original-artifact store, backup/restore manifests, and spool ingestion readiness |
| OpenTelemetry Collector | `service://otel-collector/<host>` | A4 (`#520`) + DevLore broker owner | Manages OTLP `:4317`/`:4318` ingestion and centralized logging headroom on shared hardware (D5) |
| Authenticated Access Router | `service://access-router/<host>` | A4 (`#520`) + A1 (`#517`) under D2 / `WCP-007` | Manages off-box human authentication for iPad wake and out-of-guest `ResolveApproval` calls |

#### Common shared-service lifecycle contract and failed-upgrade rollback walkthrough

Every shared `service://<name>/<host>` `op.Resource` implements five ordered lifecycle hooks executed by DevLore: `PreFlight` (verify version compatibility, disk headroom, and active drain policy), `Snapshot` (persist pre-upgrade durable state checkpoint and watermark), `Cutover` (swap pinned binary/configuration and start new process), `HealthCheck` (verify schema compatibility, listening sockets, and store-revision continuity within a bounded deadline), and `Rollback` (compensating action restoring the prior pinned release and pre-upgrade snapshot).

**Walkthrough — failed upgrade and rollback of `service://workstation-cp` (with running sandboxes):**

1. Operator invokes a DevLore upgrade graph targeting `service://workstation-cp/<host>` to move from release `vN` to `vN+1` while an active schedule microVM is running mid-turn.
2. `PreFlight` and `Snapshot` quiesce new control-plane mutations (existing in-guest agent processes and VS Code tunnels keep running undisturbed; any guest Git write returns `UNAVAILABLE` fail-closed rather than acknowledging an uncaptured operation), record an `OperationReceipt(PENDING)` in DevLore's trace log, and write an immutable pre-upgrade snapshot of the durable control-plane store at `store_revision = R`.
3. `Cutover` stops `vN`, starts `vN+1`, and attempts forward schema migration on a staged copy before atomic pointer swap.
4. `HealthCheck` detects a migration checksum failure (or failed readiness probe on the host UDS / guest gateway listener) before timeout.
5. DevLore automatically invokes `Rollback`: it terminates `vN+1`, discards the unswapped migration copy, restarts pinned `vN` against the intact `store_revision = R` store, and verifies that all `Environment`, `RoleBinding`, `ApprovalReceipt`, `GitRecoveryPoint`, and `VerificationReceipt` records match their pre-upgrade checksums without incrementing `runtime_fencing_epoch` or `role_fencing_epoch`.
6. Running sandboxes reconnect over the hypervisor virtio-vsock gateway and resume normal operations; DevLore records a `FAILED` upgrade receipt with `rolled_back = true` and emits structured failure spans via OTLP.

## 6. Runtime and development workflow

### 6.1 Startup and attachment (I1, I2, and eight startup combinations)

Opening a role from an editor follows [I1](../agentic-developer-workstation.md#i1-prepare-the-environment-and-editor) and [I2](../agentic-developer-workstation.md#i2-create-or-resume-a-role-including-concurrent-opens) against `service://workstation-cp` on the sandbox host:

1. **Prepare environment and editor (I1):** An `OPERATOR_HUMAN` caller invokes `CreateEnvironment` and `EnsureEditorBackend` (with a stable `backend_id` such as `d1` for desktop or `i1` for iPad, producing distinct `<= 20`-character `instance_name` values). The control plane reuses a `READY` runtime, joins an in-flight `PROVISIONING` operation, or starts a confirmed `STOPPED` runtime. It ensures the dedicated host sandbox clone and private schedule workspace are mounted, starts `Start-CodeTunnel`, and generates `.code-workspace` without starting any role server yet.
2. **Ensure native host server (serialized per `(environment_id, host_name)`):** When an editor profile opens (whether from desktop or from an iPad while the laptop sleeps), guest `Start-AgentSession` reaches `service://workstation-cp` over the hypervisor guest gateway (`Hop 2g`) and calls `EnsureHostServer` under the host-side per-host lock, probing live daemon state before starting a server across all eight `(Editor, Daemon, Binding)` startup combinations ([agentic-developer-workstation.md §6.3](../agentic-developer-workstation.md#eight-stable-startup-combinations)).
3. **Resolve or create role binding (serialized per `(environment_id, role)`):** Guest `Start-AgentSession` calls `ResolveOrCreateRole` with the host's live session inventory:
   - If `RoleBindingStatus.state == NEVER_CREATED` and inventory has zero matching sessions, `service://workstation-cp` writes `OperationReceipt(PENDING)` and transitions `RoleBinding` to `CREATION_PENDING` **before** authorizing native session creation with the approved initialization prompt (assignment marker + SHA-256 reading digests). After native confirmation and inventory readback, it commits `BOUND` at `binding_revision + 1`.
   - If `RoleBindingStatus.state == BOUND`, it verifies the recorded `native_session_id` exists in inventory and returns attach coordinates (`native_session_id`, `working_directory`, `binding_revision`, `role_fencing_epoch`).
   - If `RoleBindingStatus.state == CREATION_PENDING`, or inventory disagrees with the saved binding, it **fails closed** (`FAILED_PRECONDITION` / `RecoveryBlockedDetail`) and requires `ReconcileRoleCreation` rather than creating a duplicate conversation.

### 6.2 Views, work, and single-slot cross-view approvals (I3 and I4)

- **Multi-device views (I3):** Desktop VS Code and iPad browser clients connect to independent `EditorBackend` instances inside the same `SandboxRuntime` (`backend_id` disambiguating their `<= 20`-character tunnel names per `WCP-005`). Each terminal attaches through guest `Start-AgentSession` validating `binding_revision` and `role_fencing_epoch`. Closing one terminal decrements `active_views` without disturbing sibling views or native execution.
- **Single-slot approval coordination and out-of-guest authority (I4):** When a native host raises a pending approval, `service://workstation-cp` registers **one** `ApprovalReceipt` decision slot keyed strictly by `(environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)` — **without `scope_hash` in the lock key** — and stores `expected_scope_hash` on that slot. Every authorized view sees the same slot via `GetApproval` / `WatchApprovals`. Answering the approval requires `OPERATOR_HUMAN` authority (through host UDS, SSH Operation B, or off-box `service://access-router`); a guest agent calling `ResolveApproval` with only `GUEST_RUNTIME` credentials receives `PERMISSION_DENIED`. Inside the slot lock, `service://workstation-cp` checks `presented_scope_hash == expected_scope_hash` (returning `FAILED_PRECONDITION: ApprovalScopeMismatchDetail` on mismatch) and `expected_role_fencing_epoch == role_fencing_epoch` (`ABORTED` if superseded). On the first valid answer, it persists `ApprovalReceipt(SUBMITTING)` before forwarding to the native host driver. If the native reply drops, the slot transitions to `UNKNOWN` until readback confirms the native outcome; any concurrent or late responder—even with a different `idempotency_key` and conflicting verdict—receives either the single recorded `RESOLVED` verdict (`already_resolved=true`) or the shared `SUBMITTING`/`UNKNOWN` state and never forwards a second decision.

```mermaid
sequenceDiagram
    participant ViewA as Human View A (Desktop Operator)
    participant ViewB as Human View B (iPad via Access Router)
    participant CP as service://workstation-cp (Single Approval Slot Lock)
    participant Host as Native Host Server

    Host-->>CP: Register pending native request Q with expected_scope_hash=H1
    CP-->>ViewA: WatchApprovals: Q PENDING (scope=H1)
    CP-->>ViewB: WatchApprovals: Q PENDING (scope=H1)
    par Concurrent conflicting answers with different idempotency keys
        ViewA->>CP: ResolveApproval(slot=Q, scope=H1, APPROVED, key=A1, human_auth)
        ViewB->>CP: ResolveApproval(slot=Q, scope=H1, DENIED, key=B2, human_auth)
    end
    CP->>CP: Verify OPERATOR_HUMAN auth on both; acquire SINGLE lock on slot Q (no scope_hash in key)
    CP->>CP: Validate presented_scope_hash == H1; persist ApprovalReceipt(SUBMITTING, APPROVED)
    CP->>Host: Forward APPROVED for Q
    alt Native reply lost
        CP->>CP: Persist ApprovalReceipt(UNKNOWN); release lock
        CP-->>ViewA: ApprovalReceipt(UNKNOWN)
        CP-->>ViewB: ApprovalReceipt(UNKNOWN) — no second forward
        CP->>Host: Reconcile native readback for Q
        Host-->>CP: Q resolved as APPROVED
        CP->>CP: Commit ApprovalReceipt(RESOLVED, APPROVED)
        CP-->>ViewA: WatchApprovals: Q RESOLVED (APPROVED)
        CP-->>ViewB: WatchApprovals: Q RESOLVED (APPROVED)
    else Native reply confirms APPROVED
        Host-->>CP: Confirmed APPROVED
        CP->>CP: Commit ApprovalReceipt(RESOLVED, APPROVED); release lock
        CP-->>ViewA: ApprovalReceipt(RESOLVED, APPROVED, already_resolved=false)
        CP-->>ViewB: ApprovalReceipt(RESOLVED, APPROVED, already_resolved=true)
    end
```

### 6.3 Git write-time recovery and immutable verification snapshots

- **Write-time host capture (`service://git-recovery`):** Each repository uses a personal dev clone (unmounted), one dedicated read-only host sandbox clone (outside sandbox-writable parents, holding shared history and protected `refs/recovery/...`), and a private schedule workspace/PR worktree. Supported CLI and editor paths submit `GitStage`, `GitCommit`, `GitStash`, and `GitPush` to `service://git-recovery` over `Hop 2g` (and agent sandboxes receive no direct push credential bypassing the Trusted Publisher). For every operation, `service://git-recovery` captures exact bytes (staged blobs, conflict stages 1–3, split-index shared-index files, commit ancestry, stash base/staged/working/untracked/ignored files, or push `expected_old_oid` + proposed/prior objects), pins them under a host-only recovery ref reachable from `git gc`, and persists a `GitRecoveryPoint` **before returning success**. If disk quota or capture fails, the operation fails (`RESOURCE_EXHAUSTED` / `FAILED_PRECONDITION`) before acknowledgment. If a push reply drops, `push_outcome = UNKNOWN` and recovery objects remain retained until reconciled. `DirtyState.stash_count` is diagnostic only: recovery is proved by restoring each acknowledged `GitRecoveryPoint` from the host after the agent clears the stash list, amends commits, restages files, or deletes the guest workspace.
- **Pre-commit and post-commit verification snapshots (`VerificationService`):**
  - **Pre-commit audit (before commit exists):** When a pre-commit hook triggers an audit, the caller invokes `CreateVerificationSnapshot(stage=PRE_COMMIT)`. `service://git-recovery` runs `git write-tree` against the host-captured staged index to produce an immutable **`candidate_tree_oid`** alongside **`base_commit_oid`** (`HEAD`), backs them with a host `GitRecoveryPoint`, and exposes the immutable tree read-only at `/home/agent/Snapshots/<snapshot_id>` (and to the Host-Isolated Verifier Runner at `host_verifier_path`). The auditor records a `VerificationReceipt` bound to `(candidate_tree_oid, base_commit_oid, policy_digest, check_env_digest)` with server-stamped `trust_tier`. When `GitCommit` runs, it verifies that the staged tree being committed equals `receipt.candidate_tree_oid`, `HEAD` equals `receipt.base_commit_oid`, and `trust_tier == HOST_ISOLATED_VERIFIER` for required gates. If the coder restages any file during the audit, the staged tree OID changes, automatically invalidating the pre-commit receipt (`FAILED_PRECONDITION: StaleVerificationReceiptDetail`).
  - **Post-commit and PR closing review:** `CreateVerificationSnapshot(stage=POST_COMMIT|PR_REVIEW)` pins `candidate_commit_oid`, its exact `candidate_tree_oid`, and `base_commit_oid`. Ongoing edits in the coder's live working tree never mutate the snapshot, and the integration gate verifies that the merged/integrated commit matches the exact reviewed `candidate_commit_oid` and `candidate_tree_oid`.

### 6.4 Scoped stop, resume, and lifecycle policy (I5)

`StopScopedTarget` targets one explicit scope without cascading unintended side effects:

| Scope | Allowed tier | Control-plane action | Unaffected resources |
| --- | --- | --- | --- |
| `VIEW` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` | Releases terminal attachment metadata; client closes editor terminal | Role conversation, sibling views, `EditorBackend`, `HostServer`, `SandboxRuntime` |
| `EDITOR_BACKEND` | `OPERATOR_HUMAN` | Sets `desired_running=false` on that backend instance | Native `HostServer`, conversations, durable `Workspace`, other `EditorBackend` instances |
| `TURN` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` | Validates `binding_revision` + `role_fencing_epoch`; forwards native turn interruption | `RoleBinding` identity, sibling roles on the same `HostServer` |
| `HOST_SERVER` | `OPERATOR_HUMAN` | Persists `desired_running=false` + `OperationReceipt`, stops daemon, accounts for all assigned roles | `RoleBinding` records, durable `Workspace`, other `HostServer` daemons |
| `RUNTIME` | `OPERATOR_HUMAN` | Persists `desired_state=STOPPED` (`state_change_reason=OWNER_REQUEST`), runs `sbx stop` | `Environment`, `RoleBinding` identities, durable `Workspace`, host recovery store, Archive |
| `ENVIRONMENT` (retirement) | `OPERATOR_HUMAN` | Verifies `PreservationReceipt` on all workspaces, flushes capture spool, transitions `desired_state=RETIRED` | Retained archive evidence, host recovery points, and historical bindings under retention policy |

**Preventing the reconciler-vs-idle-reaper loop:** When `LifecyclePolicy.idle_timeout` fires, the idle reaper mutates `SandboxRuntimeSpec.desired_state` to `STOPPED` with `state_change_reason = "IDLE_TIMEOUT"` (guarded by `etag`) so the reconciler never fights the reaper by rebooting the stopped VM. Stale reconnect requests carrying an earlier `etag` or `generation` fail with `ABORTED`.

### 6.5 Failure recovery, shared-VM scope, and single-role succession (I6 and S8)

Ordinary faults—viewing-device sleep, editor backend crash, native server crash, or sandbox-host reboot—preserve `Environment` and `RoleBinding` identities and reconcile through [I6](../agentic-developer-workstation.md#i6-recover-failures-while-preserving-identity). An unreachable server or host reports `UNAVAILABLE` and never triggers automatic replacement.

**Two strictly separate recovery scopes:**

1. **Single-role succession (`RecordSuccession` — S8, role-scoped fencing only):** Owner approval to replace one lost role (for example, `Coder` after accidental native session deletion) covers **only that role** and never authorizes destroying the shared microVM. `RecordSuccession` requires `OPERATOR_HUMAN` authority and enforces four gates: (a) `RoleBinding` remains `RECOVERY_BLOCKED` while diagnostics and native restoration attempts are recorded; (b) caller presents incident evidence, surviving workspace state, archive watermarks/gaps, and an explicit role-scoped `owner_approval_ref`; (c) before creating the successor native session, `service://workstation-cp` increments **`RoleBindingStatus.role_fencing_epoch`** (leaving `EnvironmentStatus.runtime_fencing_epoch` and all four sibling roles' `role_fencing_epoch` values unchanged!), marks the prior binding `FENCED`, revokes host-driver and approval grants bound to the old role epoch, and blocks cutover if fencing fails (`FencingRequiredDetail`); and (d) under the per-role lock, it creates the successor session with `OperationReceipt` tracking, records `SuccessionRecord`, increments `binding_revision`, and rejects any stale view or returning old role action with `ABORTED` while healthy sibling roles finish mid-turn work uninterrupted.
2. **Whole-runtime replacement or deletion (`ReplaceRuntime` / `DeleteRuntime` — runtime-scoped fencing + full shared-VM inventory):** Destroying a shared microVM requires `OPERATOR_HUMAN` authority, a dedicated `runtime_owner_approval_ref` (a single-role S8 approval is rejected!), and passing `VerifyNativeStatePreserved` across the complete **`RuntimeDestructionInventory`**: (a) every `RoleBinding` across all five roles and each host server's `NativeStateContract` (failing closed if any active `BOUND` role runs on an `UNVERIFIED` or `EPHEMERAL_ONLY` host or fails preservation verification); (b) every `PENDING`, `SUBMITTING`, or `UNKNOWN` `ApprovalReceipt`; (c) every attached/protected `Workspace` and its verified `PreservationReceipt` (confirming host-side preservation outside the outgoing VM disk before `PRESERVE_WORKSPACES` or replacement proceeds); and (d) every in-flight or `UNKNOWN` `OperationReceipt` (including lost push or creation replies). Only after the full inventory is verified or explicitly Owner-dispositioned does `ReplaceRuntime` increment **`EnvironmentStatus.runtime_fencing_epoch`**, revoke the outgoing VM's hypervisor guest-gateway channel and proxy leases, provision the replacement microVM, and restore preserved native conversations with their original `native_session_id` and pending approvals.

```mermaid
stateDiagram-v2
    [*] --> NEVER_CREATED
    NEVER_CREATED --> CREATION_PENDING: Persist OperationReceipt(PENDING)
    CREATION_PENDING --> BOUND: Native ID confirmed and read back
    CREATION_PENDING --> RECOVERY_BLOCKED: Lost reply unresolved or conflict
    BOUND --> RECOVERY_BLOCKED: Native session missing or unresumable
    RECOVERY_BLOCKED --> BOUND: Original native session restored (I6)
    RECOVERY_BLOCKED --> FENCED: Role-scoped Owner approval + role_fencing_epoch++ (S8)
    FENCED --> [*]: Successor RoleBinding active at rev+1 (sibling roles unaffected)
```

### 6.6 Configuration, delegation, and canonical egress policy governance (I7)

- **Configuration and native session controls:** Opening a profile compares requested `RoleBindingSpec` (host, model, reading digests) against the authoritative binding. Compatible reviewed reading reloads apply without changing identity; conflicting host or model changes fail closed rather than silently switching providers or falling back to a billable model. Managed guest attachments enforce the bound `native_session_id`.
- **Delegated children:** Native host servers own delegated sub-agents under the primary role session's permissions. The control plane observes parent/child identities and telemetry through host drivers and OTLP without promoting children into top-level `RoleBinding` records.
- **Canonical seven-level egress policy decision table (`PolicyService.CheckPolicy` and host-proxy enforcement):** Both dry-run `CheckPolicy` and `sandboxd`'s host-side proxy evaluate outbound destinations against the exact same ordered table and return identical `(decision, winning_rule_id, winning_scope)` results:

| Precedence | Scope and effect | Mutability lifecycle | Notes |
| --- | --- | --- | --- |
| 1 (highest) | `global` `DENY` | Live-mutable (`UpsertPolicyRule`) | Organization/host safety floor; cannot be overridden by kit or runtime |
| 2 | `kit` (`network-policy@1`) `DENY` | **Boot-immutable** (requires sandbox creation / `ReplaceRuntime`) | Reviewer-recommended protective floor (`WCP-007`, `proposed` for Owner disposition); qualifies on workstation's pinned `sbx` version |
| 3 | `runtime` `DENY` | Live-mutable (`UpdateRuntime` / `UpsertPolicyRule`) | Runtime-specific restriction |
| 4 | `runtime` `ALLOW` | Live-mutable (`UpdateRuntime` / `UpsertPolicyRule`, optional `expires_at`) | Cannot override `global DENY` or `kit DENY` |
| 5 | `kit` (`network-policy@1`) `ALLOW` | **Boot-immutable** (requires sandbox creation / `ReplaceRuntime`) | Kit-declared baseline endpoints (such as agent subscription sign-ins and VS Code tunnels) |
| 6 | `global` `ALLOW` | Live-mutable (`UpsertPolicyRule`) | Host-wide baseline endpoints |
| 7 (lowest) | Effective `BaseStance` | Live-mutable (`DENY_ALL` default, `BALANCED`, or `ALLOW_ALL`) | Default fallback when no explicit rule matches |

Docker's `network-policy@1` capability supports host-level `deny` rules inside a kit descriptor (the current prototype `kits/workstation/spec.yaml` uses `allow` alone as a property of that kit, not a platform restriction). Adding, modifying, or removing kit-level `network-policy@1` rules requires sandbox creation (`CreateRuntime` / `ReplaceRuntime`); `UpdateRuntime` and `UpsertPolicyRule` reject live edits to `kit/*` scope with `FAILED_PRECONDITION` (`ImmutableFieldDetail`). Actual proxy precedence enforcement—including pre-startup installation of per-sandbox deny rules introduced in `sbx` 0.55.0 vs. 0.54.1—must be qualified against the workstation's pinned `sbx` version before claiming enforcement at G2/G4.

## 7. Deployment

| Node | Components hosted | Network and trust boundary | Storage durability |
| --- | --- | --- | --- |
| Developer laptop (awake, optional during runtime) | CLI, `star`, `writ`, local DevLore Broker (for SSH Operation A `plan.logon` dispatch), SSH client (for SSH Operation B Operator UDS forwarding), Desktop VS Code, personal dev clones (never mounted into SBX) | Outbound SSH (`~/.ssh/config`) for Operations A and B; outbound HTTPS to VS Code tunnel relay; sleeping the laptop has zero impact on running sandboxes or iPad role access | Personal dev clones isolated from sandbox lifecycle writes |
| iPad Pro | Browser editor client (`https://vscode.dev/tunnel/<name>/...`) | Authenticated HTTPS to outbound tunnel relay (W1) for opening/using existing roles while laptop sleeps; off-box human auth to `service://access-router` for approvals and waking stopped sandboxes (D2 / `WCP-007`) | Stateless client |
| Always-awake sandbox host (Mac mini or Minisforum) | `service://workstation-cp` on host DevLore Broker (Hop 1 Operator UDS + Hop 2g hypervisor virtio-vsock guest gateway), `service://git-recovery` + Trusted Publisher, `service://access-router`, Host-Isolated Verifier Runner, `sandboxd` + egress/secret proxy (`gateway.docker.internal:3128`), dedicated host sandbox clones + protected recovery store, SBX microVMs | Inbound SSH from authorized developer hosts (Operations A and B); hypervisor-bound virtio-vsock to running guests; outbound HTTPS through host proxy; Minisforum shares budget with centralized logging (D5) | Durable host filesystem for control-plane store, dedicated host clones, independent recovery store, immutable snapshots, and durable schedule workspaces; backed up externally |
| Inside SBX microVM | Private Linux kernel, private Docker daemon, independent `EditorBackend` instances (`Start-CodeTunnel`), `Start-AgentSession`, guest Git client, native host servers (`agy`, `claude`, `codex`, `opencode`), editable schedule workspace, read-only `/home/agent/Snapshots`, local capture spool | All outbound HTTP/HTTPS forced through host proxy; raw TCP/UDP/ICMP denied by default; zero inbound ports opened; native agent listeners bound strictly to guest loopback/UDS; single shared guest runtime identity (`GUEST_RUNTIME` tier only) | VM rootfs survives `sbx stop` and is destroyed on `sbx rm`; acknowledged Git history survives in host recovery store; native conversation survival gated by `NativeStateContract` |
| Shared external services | `service://evidence-archive` (`PostgreSQL` catalog + originals), `service://otel-collector`, GitHub, hosted model providers | Separate service identity outside schedule sandboxes; agents use scoped APIs, never raw archive mounts; GitHub pushes travel through host Trusted Publisher | Independent backup and retention owned by Archive (`#496`) |

## 8. Shared concepts

- **Identity and distinct naming bounds:** `Environment` identity is keyed by repository-qualified schedule key (`<owner>/<repository>#<number>`) or parent Epic/Feature key (D1). `SandboxRuntimeSpec.sandbox_name` derives a deterministic lowercase hyphen slug bounded to **2–63 characters** (no periods for `--cloud`, no reserved `default`), while `EditorBackendSpec.instance_name` derives a deterministic lowercase hyphen slug from `(schedule_key, backend_id)` strictly bounded to the VS Code CLI's **20-character maximum**, reserving space inside 20 characters for a 4-character deterministic hash of `schedule_key` plus the compact `backend_id` discriminator ([WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules)).
- **Optimistic concurrency, idempotency, and dual fencing:** Every mutating RPC enforces `idempotency_key` deduplication (payload mismatch → `INVALID_ARGUMENT`) and `etag`, `expected_binding_revision`, `runtime_fencing_epoch` (whole-VM scope), or `role_fencing_epoch` (single-role scope) guards (stale write → `ABORTED`).
- **Write-time Git recovery and `.git` isolation:** Personal development clones stay unmounted; dedicated read-only host sandbox clones sit outside sandbox-writable parents and hold protected recovery refs unreachable by guest root. Host-captured `GitStage`, `GitCommit`, `GitStash`, and `GitPush` persist immutable recovery points before acknowledging success, while `DirtyState.stash_count` remains purely diagnostic ([WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host)).
- **Secret and credential custody:** Raw API keys stay on the host (`CredentialBinding`) and are injected on the wire by `sandboxd`'s proxy strictly for `allowed_hosts`. Guest subscription sign-ins (VS Code Tunnel, `star`, `agy`, `claude`, `codex`, `opencode`) are managed separately from host-proxy secrets ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability)).
- **Observability separation:** Human narration rides `stderr` / console `narration`, structured deliverables ride `stdout` / console `output`, operational telemetry and egress audit events ride OTLP, collection state changes ride `store_revision:event_ordinal` watch streams, and conversation/work artifacts ride the Evidence Archive capture spool.

## 9. Significant decisions

All architectural choices introduced or refined by this RFC are recorded as `proposed` in [Workstation control plane decisions](1-control-plane.decisions.md) for formal Owner disposition in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644):

| ID | Proposed decision | Companion link |
| --- | --- | --- |
| WCP-001 | Serve a Protobuf-first dual gRPC and REST/SSE facade on DevLore's local HTTP/2 broker listener with `store_revision:event_ordinal` collection watch cursors and distinct SSH operations | [WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener) |
| WCP-002 | Separate schedule-scoped `Environment` identity from replaceable `SandboxRuntime` instances, split `runtime_fencing_epoch` from `role_fencing_epoch`, and enforce shared-VM destruction inventories | [WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances) |
| WCP-003 | Model `Workspace` as a top-level resource covering all four SBX modes with dedicated host clones, `.git` isolation, and verified `PreservationReceipt` teardown guards | [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation) |
| WCP-004 | Exclude direct client-to-agent PTY streaming from the control plane and enforce W1/W2 boundaries | [WCP-004](1-control-plane.decisions.md#4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries) |
| WCP-005 | Define deterministic schedule-key naming rules separating 2–63-char SBX sandbox names from `<= 20`-char per-backend VS Code tunnel names | [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules) |
| WCP-006 | Separate host-proxy secret injection from guest subscription sign-in durability across `sbx rm` | [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability) |
| WCP-007 | Adopt a seven-level egress precedence table (`kit DENY` over `runtime ALLOW` with boot-immutable kit creation constraint), default to passive auditing, and define off-box wake/approval reachability | [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability) |
| WCP-008 | Colocate the authoritative control plane on the sandbox host with split Operator, hypervisor-bound Guest Role-Launcher, Human Approval, and Host-Isolated Verifier tiers | [WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers) |
| WCP-009 | Retain acknowledged Git operations (stage, commit, stash, push) and immutable pre-commit/post-commit verification snapshots on the host | [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host) |

## 10. Quality requirements

| Scenario | Stimulus | Observable acceptance result | Verification evidence |
| --- | --- | --- | --- |
| Q1 — Role open from iPad while laptop sleeps (F1) | Developer laptop is asleep, sandbox is running, and iPad opens an existing role, disconnects, and reconnects | Guest `Start-AgentSession` authenticates over the hypervisor guest gateway to sandbox-host `service://workstation-cp`, attaches to the original `native_session_id` both times, and keeps native agent endpoints strictly guest-local; laptop remains asleep throughout | End-to-end iPad + sleeping-laptop fixture |
| Q2 — Concurrent creation and lost creation reply (I2, F9) | Two editor profiles call `ResolveOrCreateRole` simultaneously, and a fault drops the native creation reply before store commit | Exactly one native session is created; `RoleBinding` stays `CREATION_PENDING`, fails closed on retry, and recovers via public `ReconcileRoleCreation` (both gRPC and REST) without duplicate creation | Concurrent fault-injection test over gRPC and REST |
| Q3 — Write-time Git recovery after agent error (F2) | Agent executes partial stage (then restages), commits locally (then amends), creates two stashes (then drops one and clears all stashes leaving `stash_count=0`), and pushes (reply dropped, then remote branch replaced/deleted) | Immediately after each acknowledged operation, host `service://git-recovery` restores exact partial staged blobs/conflicts/split-index, pre-amend commit, both separate stashes (with staged/unstaged/untracked fidelity), and both pushed revisions across both running sandbox and runtime replacement | Host-capture recovery suite (`git-recovery-host-capture`) |
| Q4 — Native conversation durability and shared-VM recovery scope (F3) | Caller requests `ReplaceRuntime` on a VM holding a `BOUND` role with a pending approval, and also tests replacing a VM on an `UNVERIFIED`/`EPHEMERAL_ONLY` host or using a single-role S8 approval | On verified durable/exportable hosts, replacement preserves the original `native_session_id` and pending approval; on unverified/failed preservation or incomplete `RuntimeDestructionInventory` (including single-role-only approval or `UNKNOWN` operations), `ReplaceRuntime` fails closed and retains the source microVM intact | Per-host replacement + fault-injection fixture |
| Q5 — Role-scoped fencing without disrupting siblings (F4) | `Coder` native session is lost and Owner approves S8 `RecordSuccession` while `Planner` is mid-turn on the same running microVM | Only `Coder`'s `role_fencing_epoch` increments; old `Coder` authority and stale `Coder` views receive `ABORTED`, while `Planner` completes its mid-turn work once uninterrupted and `EnvironmentStatus.runtime_fencing_epoch` stays unchanged | Multi-role S8 succession test |
| Q6 — Single-slot cross-view approval authority and scope check (F5) | Guest runtime attempts `ResolveApproval`; then two human views concurrently submit conflicting answers (`APPROVED` vs. `DENIED`) with different `idempotency_key`s while the first native reply drops; a third request presents a mutated `scope_hash` | Guest-runtime call receives `PERMISSION_DENIED`; mutated `scope_hash` returns `FAILED_PRECONDITION` (`ApprovalScopeMismatchDetail`) inside the single lock; both concurrent human views observe the exact same `UNKNOWN` state until readback commits one verdict and never forward a second native decision | Cross-view approval race + fault-injection test |
| Q7 — Multi-resource transaction watch replay and compaction (F6) | Two independent runs mutate watched resources and one atomic transaction updates two watched resources at `store_revision=R`; gRPC and SSE clients disconnect after `(R, 1)`, reconnect with `<collection>:R:1`, then experience compaction | Reconnecting clients receive `(R, 2)` without loss; after compaction emits `RESET`, re-calling `List*` and resuming from `list_revision` reconstructs identical current state across gRPC and SSE | Dual-facade watch replay and compaction test |
| Q8 — Canonical seven-level egress precedence and boot-immutable kit `DENY` (F7) | Destination matches both a kit `network-policy@1` `DENY` rule and a runtime `ALLOW` rule; operator also attempts live `UpdateRuntime` on a `kit/*` rule | Both `CheckPolicy` and host-proxy enforcement return `DENIED` naming the exact same `winning_rule_id` and `winning_scope` (`kit/<ref>`) on the workstation's pinned `sbx` version; live kit rule edits return `FAILED_PRECONDITION` (`ImmutableFieldDetail`) | Pinned-`sbx` policy parity test |
| Q9 — Immutable pre-commit tree binding and verifier isolation (F8) | Pre-commit hook creates a `PRE_COMMIT` snapshot (`candidate_tree_oid`, `base_commit_oid`); coder modifies and restages a file while auditor runs; guest also attempts to submit a closing-gate receipt | Restaging invalidates the pre-commit receipt at `GitCommit` (`StaleVerificationReceiptDetail`); post-commit reviewer verdict stays bound to the exact snapshot despite live coder edits; shared-guest receipts are stamped `SHARED_GUEST_ADVISORY` and refused by closing gates requiring `HOST_ISOLATED_VERIFIER` | Pre-commit restage race + verifier isolation test |
| Q10 — `<= 20`-char multi-backend tunnel naming and independent reconnect (F10) | Two schedules or two backends (`d1` desktop, `i1` iPad) whose unfiltered names share the same first 20 characters start simultaneously, disconnect, and reconnect | Both `EditorBackendSpec.instance_name` values stay `<= 20` characters, do not collide, and desktop and iPad each reconnect independently to their original backend | Tunnel slug unit test + multi-device reconnect test |
| Q11 — Shared-service failed upgrade and rollback (F11 / D6) | DevLore upgrades `service://workstation-cp` to a candidate release that fails its readiness/migration check while a schedule sandbox runs | DevLore automatically rolls back to the prior release and pre-upgrade snapshot; running sandbox continues, zero `RoleBinding` / `ApprovalReceipt` / `GitRecoveryPoint` records are lost, and fencing epochs remain unchanged | DevLore D6 shared-service fault-injection test |
| Q12 — Idle reaper stability and single-turn scoped stop (I5, F9) | Idle timeout expires on a running sandbox; separately, operator and guest call `StopScopedTarget(scope=TURN)` via gRPC and REST | Idle reaper updates `desired_state=STOPPED` (`IDLE_TIMEOUT`) without reconciler fight; single-turn stop interrupts only the target turn while sibling roles continue | Lifecycle controller + dual-facade stop test |
| Q13 — `.git` host-escape and secret boundary enforcement (CP4, CP5) | Guest root attempts to modify dedicated host clone `.git/hooks`, `core.fsmonitor`, recovery refs, or send a placeholder secret to a non-allow-listed host | Host clone and recovery refs remain bit-for-bit unchanged; host proxy denies egress (`DENIED` `NetworkEvent`), injects no real secret, and emits no secret values to logs or OTLP | Host isolation and secret redaction security test |

## 11. Risks and open choices

| Risk or open item | Related decision | Impact if unresolved | Owner and required qualification |
| --- | --- | --- | --- |
| Off-box iPad wake and out-of-guest human approval transport (`service://access-router`) | [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability), [WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers), D2 | Running sandboxes work from an iPad while the laptop sleeps, but waking a `STOPPED` sandbox and submitting human `ResolveApproval` verdicts from an iPad require the authenticated off-box router | A1 (`#517`) and A4 (`#520`); qualify before G2 |
| Kit `network-policy@1` `DENY` enforcement on pinned `sbx` version | [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability) | Precedence between kit `DENY` and runtime `ALLOW` (and startup deny-rule timing across `sbx` 0.54.1 vs. 0.55.0+) must match real proxy behavior before enforcement claims | A4 (`#520`); qualify on pinned `sbx` release before G2 |
| Per-host native conversation durability (`agy`, `claude`, `codex`, `opencode`) | [WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances), D3 | All four hosts start `UNVERIFIED`, causing planned `ReplaceRuntime` to fail closed until persistent volumes or export/import adapters are qualified per host | Agent hosts (`#459`) with A1 (`#517`); qualify per pinned host release |
| Enforced host/guest boundary for `service://git-recovery` and `:ro` additional mounts | [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host) | Local Git recovery tests verified storage mechanics as one OS user; live guest-root isolation against `:ro` `additionalWorkspaces`, host recovery refs, and unsupported Git clients requires pinned-`sbx` qualification | A2 (`#518`) with `#458`; qualify host/guest boundary before G2/G4 |
| Subscription sign-in persistence across `sbx rm` | [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability) | Rebuilding a sandbox forces manual device-code re-login across VS Code Tunnel, GitHub, and four agent subscriptions unless scoped persistent volumes are approved | A4 (`#520`); Owner security vs. ergonomics disposition |
| Branch coordination for `kits/workstation/README.md` | Step 2 cross-reference tracking | `kits/workstation/README.md` currently resides on `feature/sandboxed-workstation` and is absent from `develop`; cross-references there must land when that branch merges | A1 (`#517`) / prototype branch owner |
| Remote OTLP transport and SSH connection multiplexing | DevLore `2.7-control-plane.md` § Open 17, 21, 22 | Unsettled SSH channel vs. `-R 4317` port forwarding affects remote observability and multi-subgraph latency | DevLore broker owner (`NobleFactor/devlore-cli`) with A4 (`#520`) |

## 12. Glossary

| Term | Meaning |
| --- | --- |
| Approval decision slot | Single lockable control-plane record keyed by `(environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)` (excluding `scope_hash`) that stores `expected_scope_hash` and ensures at most one decision reaches the native host |
| Binding revision | Monotonic integer on a `RoleBinding` validated before every attachment, submission, approval, or succession |
| Candidate tree OID | Immutable Git tree OID (`git write-tree`) captured from the host staged index during a pre-commit audit before the commit object exists |
| Dual facade | Serving Protobuf-defined gRPC and curl-native REST/JSON + SSE over one local HTTP/2 broker listener backed by one Go core |
| Environment | Durable schedule-scoped logical identity owning at most one active `SandboxRuntime`, a `runtime_fencing_epoch`, and five role bindings |
| Guest role-launcher gateway | Hypervisor-bound virtio-vsock channel authenticating running guest calls strictly by `(environment_id, runtime_id, runtime_fencing_epoch)` without involving the developer laptop |
| Preservation receipt | Host-verified record proving that acknowledged Git recovery points reside outside an outgoing microVM disk with zero unacknowledged unknown operations |
| Role fencing epoch | Per-role monotonic authority counter (`RoleBindingStatus.role_fencing_epoch`) incremented only on S8 single-role succession so healthy sibling roles continue uninterrupted |
| Runtime fencing epoch | Environment-wide monotonic authority counter (`EnvironmentStatus.runtime_fencing_epoch`) incremented only on whole-runtime replacement (`ReplaceRuntime`) |
| Store revision and event ordinal | Monotonic 64-bit control-plane transaction counter paired with a 1-based intra-transaction event ordinal for gap-free multi-resource collection watch resume |

## 13. Delivery references

- Workstation subfolder index: [Workstation architecture](index.md).
- Parent design and roadmap: [Agentic developer workstation](../agentic-developer-workstation.md), [Agentic developer workstation decisions](../agentic-developer-workstation.decisions.md), and [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md).
- Companion decision records: [Workstation control plane decisions](1-control-plane.decisions.md).
- DevLore broker and resource specifications: [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md), [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md), and [Resource Management](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/4-resource-management.md).
- Owning Epic, Feature, Schedule, and Tasks: [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514), [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643), [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642), Step 1 [Draft the workstation control-plane architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#646`)](https://github.com/NobleFactor/noblefactor-engprod/issues/646), Step 2 [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644), and Step 3 [Produce the workstation control-plane implementation roadmap (`NobleFactor/noblefactor-engprod#645`)](https://github.com/NobleFactor/noblefactor-engprod/issues/645).
- Execution plans: [Plan: Draft the workstation control-plane architecture RFC and decision companion](../../plans/doc/646-draft-control-plane-rfc.md) (complete at `9c30195`) and [Plan: Revise workstation control-plane design for Codex review findings and align cross-references](../../plans/doc/644-design-control-plane.md).
- Prototype branch coordination: `kits/workstation/README.md` (currently on `feature/sandboxed-workstation`, e.g., at `be8d8cfbc114`, and absent from `develop`; cross-references tracked as a merge-coordination dependency).
- Cooperating implementation Features: [Developer control and schedule continuity (`NobleFactor/noblefactor-engprod#517`)](https://github.com/NobleFactor/noblefactor-engprod/issues/517), [Protected workspaces and cross-platform execution (`NobleFactor/noblefactor-engprod#518`)](https://github.com/NobleFactor/noblefactor-engprod/issues/518), [Continuous compliance and exact-snapshot commit gate (`NobleFactor/noblefactor-engprod#519`)](https://github.com/NobleFactor/noblefactor-engprod/issues/519), [Engineering-service operations and recovery (`NobleFactor/noblefactor-engprod#520`)](https://github.com/NobleFactor/noblefactor-engprod/issues/520), [SBX requirements (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458), and [Agent hosts (`NobleFactor/noblefactor-engprod#459`)](https://github.com/NobleFactor/noblefactor-engprod/issues/459).
