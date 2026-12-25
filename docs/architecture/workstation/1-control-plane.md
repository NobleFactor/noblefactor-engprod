---
title: "Workstation control plane"
type: RFC
status: Accepted
created: 2026-11-29
updated: 2026-12-20
---

<a id="workstation-control-plane"></a>

# Workstation control plane

[Index](index.md) · [Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Decision records](1-control-plane.decisions.md)

This RFC specifies the control-plane resource model, service contracts, privilege tiers, wire facade, Git and permanent-draft recovery and authorization boundaries, verification snapshot and integration gates, and SBX integration boundaries for the [agentic developer workstation](../agentic-developer-workstation.md). It defines a declarative, Protobuf-first control plane hosted on an always-awake host via DevLore's local HTTP/2 broker listener (`h2c` dual gRPC and REST/SSE facade), paired with an always-local per-host service and one stable per-runtime authenticated guest gateway (`workstation-gateway`) so running sandboxes remain usable from an iPad while the developer laptop sleeps and local host recovery completes even during remote outages, while keeping DevLore's SSH remote execution leg, OpenTelemetry eventing, and accepted workstation boundaries WORKSTATION-001 through WORKSTATION-003 intact.

This architecture specification and its nine decision records (`WCP-001` through `WCP-009`) were accepted by Owner David Noble on 2026-12-05 in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644) on [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642); implementation-qualification choices explicitly left open for Wave 1–2 testing are tracked in §11 and the [decision companion](1-control-plane.decisions.md).

A tenth record, [WCP-010](1-control-plane.decisions.md#10-give-each-environment-three-role-bindings-keyed-developer-reviewer-and-auditor), records the role bindings and keys that the Owner approved on 2026-12-19 in the [plan for `NobleFactor/noblefactor-engprod#698`](../../plans/doc/698-three-roles.md).

## 1. Problem and goals

The [agentic developer workstation](../agentic-developer-workstation.md) defines what the system must do—three persistent specialist roles (Developer, Technical Reviewer, and Standards Auditor) running inside a schedule-scoped Docker Sandboxes (`sbx`) microVM, reached from desktop and iPad editors across PR cycles, device sleep, disconnects, and disaster recovery—while intentionally leaving concrete resource schemas, wire interfaces, host-side recovery and authorization boundaries, SBX policy/credential enforcement, and DevLore lifecycle adoption open under [D6](../agentic-developer-workstation.decisions.md#d6). Without a single control-plane contract, local prototypes (`Start-AgentSession`, `Start-CodeTunnel`, `New-CodeWorkspace`, and per-repository `sbxenv.yaml` files on `feature/sandboxed-workstation`) risk diverging from DevLore's broker architecture and creating competing lifecycle managers, duplicated native sessions, unreachable bindings when the laptop sleeps, recoverable-Git data loss after agent errors, or incompatible transport stacks at Wave 5.

### 1.1 Role assignments

Per [Engineering process: roles and responsibilities](../../engineering/process.md#roles-and-responsibilities): Owner is David Noble (final decision authority across design, roadmap, and approvals); Participant (Designer) is Antigravity (authoring and revising the RFC, decision companion, and Step 3 roadmap inputs under [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643)); Independent Reviewer is Codex (conducting formal design reviews for [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644)); Observers: none.

### 1.2 Goals and traceability

| ID | Control-plane goal | Observable result | Parent requirement |
| --- | --- | --- | --- |
| CP1 | Separate durable environment identity from disposable microVM runtimes | Replacing or stopping an SBX microVM preserves schedule identity, role bindings, independent fencing epochs, and durable work | R2, WORKSTATION-004 |
| CP2 | Enforce fail-closed single-session role bindings even when the laptop sleeps | Running sandboxes reach the sandbox-host control-plane service via `workstation-gateway` (per-runtime authenticated listener or virtio-vsock); concurrent opens, restarts, and lost replies never create duplicate native sessions | R1, R3, R4, I2, WORKSTATION-002 |
| CP3 | Preserve editor access, successor view admission, and shared-guest authority boundaries | Interactive human views enter through authenticated editor backends inside SBX (WORKSTATION-001) with no control-plane PTY; human approvals, successor view admission, and closing-review verdicts require authority verified outside guest agent write reach | R1, R4, R7, WORKSTATION-001 |
| CP4 | Enforce write-time Git and permanent-draft recovery, scoped Git grants, and distinct publication vs. integration gates | Host-owned `.git` metadata and write-time intercepting mounts across primary and secondary repositories retain every acknowledged stage, commit, stash, push, and designated permanent draft; topic-branch publication (`noblefactor-agents`), pre-commit audit, Owner override, and GitHub protected-branch merge have separate exact gates | R1, R2, R7, A2 (`#518`), A3 (`#519`), `#458` |
| CP5 | Separate host-proxy secret injection from guest subscription logins | Raw API keys never enter guest environment variables; egress policy uses one canonical seven-level decision table consuming kit allow-list and host-listener inputs with exact/glob/query coverage reporting and deterministic tie-breaking | R1, R9, A4 (`#520`) |
| CP6 | Enforce pre-pause native export, write-barriered VM destruction inventories, per-host durability, and role-scoped fencing | Planned VM replacement runs pre-pause Native State Export Adapters before holding a host write barrier verified strictly from host artifacts after pause, supports explicit `ResumeQuiescedRuntime` barrier release, separates exportable pending approvals from blocking ambiguous state, and fences only the replaced role during single-role succession | R1, R2, WORKSTATION-003, I6, S8 |
| CP7 | Align with DevLore's broker and `service.Resource` model for environments and shared services | One transport-agnostic Go core serves Protobuf-defined gRPC and curl-native REST/SSE over local HTTP/2 with transaction-safe collection cursors, distinct SSH operations, OTLP telemetry, and D6 shared-service lifecycle graphs over DevLore's `service.Resource` | R8, D6 |

## 2. Constraints

The control plane operates within settled architectural, platform, and organizational boundaries:

- **Accepted workstation boundaries (WORKSTATION-001 to WORKSTATION-003):** Human views reach role sessions through editor backends inside SBX rather than direct client-to-agent connections ([WORKSTATION-001](../agentic-developer-workstation.decisions.md#workstation-001)); native host servers (`agy`, `claude`, `codex`, `opencode`) own their assigned 1:N sessions and delegated children while the control plane owns server lifecycle and durable bindings ([WORKSTATION-002](../agentic-developer-workstation.decisions.md#workstation-002)); and original native sessions are restored before Owner-approved succession, which requires fencing the prior authority before a successor acts ([WORKSTATION-003](../agentic-developer-workstation.decisions.md#workstation-003)).
- **Proposed workstation boundaries (WORKSTATION-004 to WORKSTATION-005):** One durable schedule-scoped environment binds to at most one active SBX runtime across PR and device lifetimes ([WORKSTATION-004](../agentic-developer-workstation.decisions.md#workstation-004)); evidence capture, provenance catalog, and scoped retrieval live outside schedule sandboxes with a protected local capture spool inside the durable workspace ([WORKSTATION-005](../agentic-developer-workstation.decisions.md#workstation-005)).
- **Shared guest trust reality:** Per [agentic-developer-workstation.md §2](../agentic-developer-workstation.md#2-constraints-and-scope), all three role hosts share one schedule microVM where agents may hold guest `sudo`. Different role names or prompts inside one sandbox don't create a filesystem or identity security boundary, so the control plane must enforce authorization for human approvals, successor view admission, host-owned Git and permanent-draft recovery retention, Git commit/push grants, and binding compliance verdicts outside guest agent write reach (or explicitly report `UNVERIFIED` / `UNSUPPORTED` / `enforcement_degraded` where a host runtime can't yet enforce that boundary).
- **DevLore broker and service provider rulings:** Per [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md) and [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md), the local app-to-broker leg uses HTTP/2 cleartext (`h2c`) over a Unix domain socket or Windows named pipe authenticated by OS peer credentials; the remote HTTP/2-over-TLS leg was withdrawn in favor of SSH using `~/.ssh/config`; operational events emit via OTLP (`:4317` gRPC or `:4318` HTTP) orthogonal to console streams; and the broker holds no passwords, keys, or tokens. Per DevLore's pinned `service` provider ([`pkg/op/provider/service/resource.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/provider/service/resource.go#L233-L250), [`pkg/op/resource.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/resource.go#L508), and [`product_type_test.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/provider/service/product_type_test.go#L33-L43)), callers pass the bare OS service name (for example, `"workstation-cp"`) to `service.NewResource`, and the provider generates the canonical full URI with prefix and interface product-type fragment (`tag:devlore.noblefactor.com,2026-01-01:svc:workstation-cp#github.com/NobleFactor/devlore-cli/pkg/op/provider/service.Resource`). Target host placement belongs to DevLore's `plan.logon` execution target.
- **Docker Sandboxes (`sbx`), sandbox kit reconciliation, and VS Code tunnel limits:** Each `sbx` instance wraps a microVM (Apple Virtualization Framework on Apple Silicon macOS; KVM on Linux) with its own kernel, private Docker daemon, host-side daemon (`sandboxd`), and host-side egress proxy (`gateway.docker.internal:3128`) enforcing deny-by-default networking. `sbx stop` retains the VM filesystem while `sbx rm` destroys all VM-local state except host files and persistent kit volumes. Kit descriptors use `schemaVersion: "3"` (`com.docker.sandbox/sbx@1`, `network-policy@1`, `lifecycle@1`, `long-running@1`). Docker documents that adding an allow-only kit can be supported on a running sandbox whereas host-level `deny` rules in `network-policy@1` require sandbox creation; treating all `SandboxRuntimeSpec.kit` changes uniformly as boot-immutable is an explicit workstation control-plane design choice to prevent drift from pinned kit digests. Docker's `lifecycle@1` startup hooks run concurrently alongside agent launch, so protected work requires an explicit readiness signal (`StartupReadinessStatus`). Local `sbx` accepts dotted VM names such as `NobleFactor.noblefactor-engprod.551` (Owner preference recorded in `WSB-001`), whereas `sbx --cloud` refuses periods and reserves `default`; the VS Code CLI (`code tunnel --name`, per `microsoft/vscode` `cli/src/tunnels/dev_tunnels.rs`) enforces a hard **20-character maximum** and can adopt an inactive same-name tunnel on the relay unless bound to provider account and relay tunnel identity.
- **Authority and platform limits:** **GitHub** is the sole source of truth for issues, schedules, scenarios, source code, and PRs, and is the **merge authority** enforcing target-branch freshness on protected branches (`develop`, `main`, `release/*`) under [Branch protection §2.1](../../github-branch-protection.md#21-protected-branch-rules) (organization ruleset `12426847`: `strict_required_status_checks_policy: true` with required context `quality-gate`, squash-only merges, stale-review dismissal, last-push approval, and resolved review threads; Owner-run publication scripts additionally verify `test-macos`, `test-windows (windows-11-arm)`, and `test-windows (windows-2025)` on the exact pushed commit). All sandboxed agents act on GitHub under **one non-Owner identity (`noblefactor-agents`)** that can never satisfy code-owner PR approval (`WSB-006`), with repository ref/content push credentials kept strictly on the host behind `git-recovery`'s Trusted Publisher and never exposed to raw guest `git push`. Per [agent-operation.md §7](../../engineering/agent-operation.md#owner-supervised-agents-authority-and-progression), Git commit and push authority requires an explicit bounded Owner grant or an exact-command single-use one-run approval rather than mere assignment or credential possession. Initial physical deployment targets existing Mac mini and Minisforum hardware (the Minisforum sharing capacity with centralized logging) using hosted models; local inference remains separate under [Local inference and capacity qualification (`NobleFactor/noblefactor-engprod#515`)](https://github.com/NobleFactor/noblefactor-engprod/issues/515).

## 3. Context and scope

The authoritative workstation control-plane service (`workstation-cp` on the sandbox host) runs on the always-awake sandbox host alongside `sandboxd`, the Host Git Recovery Service and Trusted Publisher (`git-recovery`), and the host-local DevLore Broker. It owns lifecycle orchestration, durable runtime and role bindings, dual-epoch fencing, successor view admission, single-slot approval coordination, host-captured Git and permanent-draft write-time recovery, Git authorization grant enforcement, immutable verification snapshots and pre-commit/override gates, network/credential policy projection, and operation reconciliation. It interfaces cleanly with the sibling workstation sandbox kit design (`NobleFactor/noblefactor-engprod#649` / `#650`, `WSB-001`–`WSB-010`) through one stable guest logical endpoint (`workstation-gateway`), host-managed protected task worktrees, and explicit readiness and native-state export adapters. It does not replace GitHub planning or GitHub protected-branch merge authority, does not proxy interactive editor terminals, and does not embed native agent conversation databases.

| Neighboring system or owner | Responsibility boundary | Interface with workstation control plane |
| --- | --- | --- |
| Developer CLI, `star`, `writ`, and local scripts (laptop or sandbox host) | Invoke Operator-tier lifecycle, barrier release (`ResumeQuiescedRuntime`), inspection, policy, approval, override, grant, view-admission, and Git/draft recovery RPCs | Local HTTP/2 dual facade (`h2c` UDS) on the sandbox host, reached directly on host or over SSH Operator-tier UDS forwarding from an awake laptop |
| Workstation Sandbox Kit (`#649` / `#650`, `WSB-001`–`WSB-010`) | Package one runnable `workstation` workload kit, `lifecycle@1` startup (`writ deploy`, base layer, extensions, tunnel), `git` shim + VS Code `git.path` routing, Native State Export Adapter, and `network-policy@1` allow-list inputs | Calls `EnsureEditorBackend` and runtime creation on host; inside guest calls one stable `workstation-gateway` endpoint (`Hop 2g`); reports `StartupReadinessStatus` and pre-pause `NativeStateExportManifest` |
| Desktop VS Code and iPad browser editors | Render workspace files, source diffs, and role terminal views | Connect to `EditorBackend` inside SBX via outbound dev tunnels (WORKSTATION-001); invoke guest `Start-AgentSession` and configured `git.path` shim over `workstation-gateway` even when the laptop sleeps |
| Off-box Human Approval and Access Router (`access-router`) | Authenticate human operators from devices without SSH/UDS (such as iPad) for approvals, Git grants, Owner overrides, successor view admission tokens, barrier release, and waking stopped sandboxes (D2 / `WCP-007`) | Calls Operator-tier `ResolveApproval`, `MintViewAdmissionToken`, `GrantGitAuthorization`, `RecordOwnerGateOverride`, `ResumeQuiescedRuntime`, `CreateEnvironment`, and `UpdateRuntime` with human-authenticated principal outside guest reach |
| Host `sandboxd` and SBX microVMs | Provision microVMs, virtiofs/host-enforced workspace mounts, per-runtime guest gateway channels (`host.docker.internal:<sandbox_port>` or virtio-vsock), VM pause/write barriers, private Docker daemon, and host-side egress/secret proxy | Driven locally on the sandbox host by `workstation-cp` and DevLore executors |
| Host Git Recovery Service, Protected-Draft Retention, and Trusted Publisher (`git-recovery`) | Own dedicated read-only host object lenders (`gc.pruneExpire never`), authoritative worktree `.git` metadata outside guest write reach for primary and secondary repositories, protected Git recovery refs, write-time host preservation of designated permanent untracked drafts (`#458`), immutable verification snapshots, and `noblefactor-agents` topic-branch publishing | Invoked synchronously on the sandbox host before acknowledging guest stage, commit, stash, topic push, or destructive overwrite/rename/deletion of a designated permanent draft; enforces `GitAuthorizationGrant`, pre-commit audit gates, and optional `VerifyIntegrationGate` checks |
| Native host servers (`agy`, `claude`, `codex`, `opencode`) and mediating host drivers | Own conversation history, turns, pending approvals, delegated children, and pre-pause native state export inside the guest | Driven through mediating common host drivers (`NobleFactor/noblefactor-engprod#459`) enforcing `RoleAttachmentGrant` revocation, read-only approval presentation, and pre-pause `NativeStateExportManifest` export (separate D3 qualification for approval-dependent workflows; data-loss protection does not rely on native viewer prompts) |
| Host-isolated Verifier Runner (Standards Auditor and Technical Reviewer gates) | Execute pre-commit audits and closing reviews against read-only immutable `VerificationSnapshot`s outside the Developer's microVM write boundary | Authenticates with host-attested verifier credentials to record `HOST_ISOLATED_VERIFIER` `VerificationReceipt`s |
| Shared Evidence Archive (`NobleFactor/noblefactor-engprod#490`, `evidence-archive`) | Own durable evidence catalog (`PostgreSQL`), originals, scoped retrieval, and checkpoints outside SBX | Receives incremental spool flush; control plane surfaces spool lag and blocks evidence-gated transitions on outage |
| OpenTelemetry Collector (`otel-collector`) | Collect operational spans, logs, egress audits, and diagnostics | Receives OTLP (`:4317` / `:4318`) orthogonal to durable work recovery and Docker proxy logs |
| DevLore (`NobleFactor/devlore-cli`) | Owns the broker, `authz`, `op.Resource` catalog (including `service.Resource`), SSH graph-executor dispatch (`plan.logon`), and D6 lifecycle orchestration | Hosts the local HTTP/2 broker listener, executes remote `plan.logon` subgraphs, and manages shared-service upgrades and atomic post-swap rollbacks over bare-named `service.Resource` units (D6) |

```mermaid
flowchart TB
    Laptop["Awake Developer Laptop: CLI, star, Desktop VS Code"]
    iPad["iPad Pro Browser: works while laptop sleeps"]
    GitHub["GitHub: Merge Authority (Ruleset 12426847 strict quality-gate), noblefactor-agents PRs"]
    Archive["Shared Evidence Archive: evidence-archive"]
    Collector["OpenTelemetry Collector: otel-collector"]

    subgraph SandboxHost["Always-Awake Sandbox Host: Mac mini or Minisforum"]
        Access["Access Router: access-router (human auth, view admission, approvals, wake)"]
        subgraph CP["workstation-cp on Host DevLore Broker (Local Authority or Forwarder)"]
            OpFacade["Operator-Tier HTTP/2 Facade: gRPC + REST/JSON + SSE on Host UDS"]
            GuestGW["workstation-gateway: Per-Runtime Authenticated Host Listener / virtio-vsock"]
            Authz["Principal, Runtime-Epoch, Admission, and Grant Verifier"]
            Core["Transport-Agnostic Go Core: locks, dual fencing, approval slots, tunnel registry"]
            Store[("Durable Host Store: store_revision, bindings, receipts, overrides, grants")]
            OpFacade --> Authz
            GuestGW --> Authz
            Authz --> Core
            Core --> Store
        end
        GitRec["git-recovery (Always Local): Lenders, Authoritative .git, Draft Retention, Trusted Publisher"]
        Verifier["Host-Isolated Verifier Runner: pre-commit and closing gates"]
        SbxD["Host sandboxd, VM Pause/Write Barrier, and Egress/Secret Proxy"]
        Exec["DevLore Executor: local or SSH plan.logon"]

        subgraph Guest["SBX MicroVM: shared runtime identity (stable workstation-gateway)"]
            Ed["EditorBackend: Start-CodeTunnel + git.path shim"]
            Launcher["Guest Launcher: Start-AgentSession + Git shim + narrow star/gh"]
            Driver["Mediating Host Driver + Native State Export Adapter"]
            Hosts["Native Host Servers: agy, claude, codex, opencode"]
            Work["Protected Host-Backed Worktrees (Primary + Secondary; NO writable .git) + Capture Spool"]
            SnapRO["Read-Only Lender /run/sandbox/source + /home/agent/Snapshots"]
            Ed --> Launcher
            Launcher --> Driver
            Driver --> Hosts
            Hosts --> Work
        end

        Core --> SbxD
        Core --> GitRec
        Verifier -->|"Read-only snapshot"| GitRec
        Verifier -->|"Host verifier cred"| OpFacade
        SbxD --> Guest
        GitRec -.->|"RO lender + RO snapshots + host-enforced draft mount"| SnapRO
        Launcher -->|"Per-runtime authenticated Hop 2g"| GuestGW
        Exec --> SbxD
    end

    Laptop -->|"SSH Op A: plan.logon executor bundle"| Exec
    Laptop -->|"SSH Op B: Operator UDS forward"| OpFacade
    Laptop -->|"Outbound Dev Tunnel (WORKSTATION-001)"| Ed
    iPad -->|"Outbound Dev Tunnel (WORKSTATION-001)"| Ed
    iPad -->|"Human-authenticated HTTPS (D2)"| Access
    Access --> OpFacade
    GitRec -->|"Trusted Publisher: noblefactor-agents topic push"| GitHub
    Core <--> GitHub
    Core -->|"OTLP"| Collector
    Work -->|"Incremental Capture"| Archive
```

## 4. Solution strategy

Eight architectural decisions define the steady-state control plane:

1. **Run the authoritative control plane on an always-awake host with an always-local per-host service and recovery writer behind one stable authenticated guest gateway (`workstation-gateway`).** Running `workstation-cp` on an always-awake host (colocated on the sandbox host for single-host deployments and coordinating multiple sandbox hosts as capacity grows) while keeping each sandbox host's local service and `git-recovery` beside `sandboxd` keeps local Git/draft preservation and durable bindings working even while the developer laptop sleeps or any remote host is unreachable. Inside the guest, all tools call one stable logical address (`workstation-gateway` over `Hop 2g`, qualified on pinned `sbx` as either a per-runtime `host.docker.internal:<sandbox_port>` host listener with per-runtime epoch-bound token or hypervisor virtio-vsock) that authenticates `(environment_id, runtime_id, runtime_fencing_epoch)` on the host, completes recovery writes locally before acknowledging success, and forwards remote-dependent operations fail-closed. Minting a `RoleAttachmentGrant` for a successor role requires a fresh host-minted `EditorViewAdmissionToken` (`MintViewAdmissionToken`) ([WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers)).
2. **Hold a host write barrier through VM destruction, define pre-pause native export and explicit barrier release on refusal/cancel, and separate exportable pending approvals from blocking ambiguous state.** `EnvironmentStatus.runtime_fencing_epoch` increments only on `ReplaceRuntime`, while `RoleBindingStatus.role_fencing_epoch` increments only on single-role S8 `RecordSuccession`. Whole-VM destruction executes **Pre-Pause Drain & Native Export (`NativeStateExportManifest`) → Engage Host VM/Filesystem Write Barrier (`sbx stop` + RO remount) → Post-Pause Host-Only Verification (`VerifyNativeStatePreserved`) → Bind Owner Approval to `final_inventory_revision` → Re-verify & Fence While Barrier Held → Destroy**; if verification blocks destruction or the Owner cancels, **`ResumeQuiescedRuntime`** explicitly releases the barrier, permanently invalidates the old inventory revision and any approvals bound to it, and restores writable `READY` service ([WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances)).
3. **Protect Git history and designated permanent drafts at write time across both primary and secondary repositories behind host-owned storage, route `noblefactor-agents` pushes through the host Trusted Publisher, and align merge gating with GitHub branch protection.** Read/write host repositories are never shared with sandboxes; the workspace model exposes only `HOST_MANAGED_WORKTREE` (required for `PROTECTED_SCHEDULE_WORK` across **both** the primary clone-mode repository retaining read-only `/run/sandbox/source` object borrowing with `gc.pruneExpire never` per `WSB-008` and every additional repository named by origin URL per `WSB-003`) and disposable `SCRATCH` (ineligible for protected schedule work), plus write-time host preservation of designated permanent untracked drafts (`#458`) handling direct writes, truncations, unlinks, and atomic temp-file-and-rename editor saves (failing closed if preservation fails, while letting already-authorized operations with verified recovery proceed without native viewer prompts). One non-Owner GitHub identity (`noblefactor-agents`, `WSB-006`) acts on GitHub, with repository ref/content push custody kept strictly inside host `git-recovery` (never via guest SSH keys or proxy-injected `git push`) and `sandboxd`'s host proxy injecting a non-push `noblefactor-agents` token (`contents: read` + scoped issue/PR/project metadata) for guest `star`/`gh`. **GitHub** is the merge authority enforcing target-branch freshness on protected branches via [Branch protection §2.1](../../github-branch-protection.md#21-protected-branch-rules) (`strict_required_status_checks_policy: true` on `quality-gate`), while `VerifyIntegrationGate` serves local receipt verification and any future optional required GitHub status check (`devlore-verification-gate`) ([WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host)).
4. **Use a transport-agnostic Go core behind a Protobuf-first dual HTTP/2 facade with full `List*` recovery and per-method preconditions.** Collection watches use `store_revision` + 1-based `event_ordinal` with `List*Response.list_revision` watermarks—including `ListApprovals` returning the full human-inspectable `canonical_action_payload` / `immutable_scope_artifact_ref` bound to `expected_scope_hash`—and every mutating RPC carries explicit concurrency preconditions including `expected_target_etag` and `owner_approval_ref` on `StopScopedTarget` ([WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener)).
5. **Enforce single-slot approval coordination and turn-exact scoped stops.** Each pending native approval request gets one lockable decision slot keyed without `scope_hash`; `expected_scope_hash` is checked inside the lock. `StopScopedTarget(scope=TURN)` requires `expected_native_session_id` and `expected_native_turn_id` so a delayed stop for turn A never interrupts turn B.
6. **Exclude direct client-to-agent PTY streaming, reconcile local dotted vs. portable sandbox names, and bind `<= 20`-char relay tunnel reservations for default and independent backends.** Honoring [WORKSTATION-001](../agentic-developer-workstation.decisions.md#workstation-001) and [WORKSTATION-002](../agentic-developer-workstation.decisions.md#workstation-002), no raw `AttachPty` rides the control plane ([WCP-004](1-control-plane.decisions.md#4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries)). `WCP-005` reconciles `WSB-001`'s dotted local VM name preference (`<account>.<repo>.<schedule>`) with hyphen-only `portable_runtime_name` for `sbx --cloud`, dynamically shortens tunnel hashes to stay `<= 20` characters even at 4-digit schedules (`#1000+`), supports both one default shared backend (`d0`) and additional independent per-device backends (`d1`, `i1`), and binds `(provider_account_id, instance_name, relay_tunnel_id, environment_uid, backend_id)` in `TunnelNameReservation` ([WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules)).
7. **Unify egress policy evaluation (consuming kit allow-list and host-listener inputs), Docker exact/glob/query coverage reporting, credential custody, and distinct retention classes outside the guest.** Both `CheckPolicy` and host-proxy enforcement evaluate one canonical seven-level table (`global DENY` → `kit DENY` → `runtime DENY` → `runtime ALLOW` → `kit ALLOW` → `global ALLOW` → `BaseStance`) with deterministic tie-breaking, explicit incomplete-coverage reporting, and strict separation between durable work recovery, OTLP telemetry, and Docker proxy audit logs ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability), [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability)).
8. **Map workstation shared services onto DevLore's native `service.Resource` constructor and dual-slot atomic rollback graphs (D6).** Target host placement rides DevLore's `plan.logon` host/account target, OS service units pass bare names (`"workstation-cp"`, letting DevLore's `service` provider emit canonical URIs) to DevLore's `service` provider, and staged upgrade/rollback graphs preserve an immutable read-only pre-upgrade backup snapshot while restoring a fresh **writable** slot for the rolled-back service so writes resume immediately after rollback.

## 5. Components and interfaces

### 5.1 Control-plane topology, stable guest channel, outage semantics, and privilege tiers

The control plane separates local/remote Operator access, DevLore's stateless remote graph execution, the stable authenticated guest gateway (`workstation-gateway`), OTLP telemetry, and WORKSTATION-001 human editor connections into distinct, non-overlapping hops:

| Hop | Endpoints | Transport and protocol | Authentication and authorization | What travels on this hop |
| --- | --- | --- | --- | --- |
| Hop 1 (Host-local Operator dual facade) | Host CLI, `star`, `access-router`, `Verifier Runner` ⇄ `workstation-cp` on Sandbox-Host DevLore Broker | HTTP/2 cleartext (`h2c`) over host Unix domain socket (`0600`) or Windows named pipe | OS peer identity (`SO_PEERCRED` / `getpeereid` / named-pipe token) + human-authority / host-verifier claims verified by Broker `authz` | Operator-tier gRPC unary/stream RPCs; REST/JSON requests; `Last-Event-ID` SSE collection watch and run console streams |
| Hop 2a (Host-local execution) | Sandbox-Host Broker ⇄ local account Executor | Local Unix socket, named pipe, or socketpair | Account runner lease granted by `authz` | Signed `plan.logon` subgraphs and local `sbx` / `service.Resource` lifecycle operations |
| Hop 2b-exec (SSH Operation A: DevLore remote graph executor) | Awake laptop DevLore Broker ⇄ remote host Executor ([2.7-control-plane.md § The remote leg](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md#L465-L466)) | SSH (`~/.ssh/config`) shipping a self-contained executor bundle; requires no remote broker on generic hosts | User SSH keys/agent; remote elevation by account policy; graph signature verified before execution | Executor bundle + signed `op.Graph` on stdin; stderr `narration` frames; stdout JSON stack result; exit status |
| Hop 2b-cp (SSH Operation B: Operator control-plane access) | Awake laptop CLI / `star` / TUI ⇄ Sandbox-Host `workstation-cp` UDS | SSH `direct-streamlocal@openssh.com` UDS forward (`~/.ssh/config`) carrying `h2c` HTTP/2 to the persistent sandbox-host Broker UDS; no remote TLS PKI | Developer SSH key authenticates host operator account; host UDS peer credentials grant Operator + Human approval tier | Operator-tier Workstation Control-Plane gRPC, REST/JSON, and SSE collection watch streams |
| Hop 2g (`workstation-gateway` — reconciled `WSB-010` / `WCP-008`) | Running SBX microVM (`Start-AgentSession`, kit `git` shim, VS Code `git.path`, mediating host driver) ⇄ Sandbox-Host `workstation-cp` & `git-recovery` | One stable guest logical endpoint (`workstation-gateway`) implemented on the sandbox host as EITHER (a) a per-runtime host listener on `host.docker.internal:<sandbox_port>` allowed strictly via `sbx policy allow network --sandbox <name> localhost:<sandbox_port>` (per `WSB-010`), OR (b) a hypervisor-bound virtio-vsock / guest-only host UDS; transport selected and qualified on pinned `sbx` | **A reachable port or proxy allow rule alone does NOT establish runtime identity or fencing.** Each active VM boot allocates a unique per-runtime listener endpoint AND a per-runtime epoch-bound channel credential minted strictly for `(environment_id, runtime_id, runtime_fencing_epoch)`; replacing or retiring the VM tears down the listener and revokes the credential atomically so a second sandbox or retired VM fails closed | Least-privilege `GUEST_RUNTIME` RPCs (`EnsureHostServer`, `ResolveOrCreateRole`, `ReconcileRoleCreation`, turn-exact `StopScopedTarget(VIEW\|TURN)`, `GitStage`, `GitStash`, grant-checked `GitCommit`/`GitPush`, `CreateVerificationSnapshot`, read-only status/approval reads) |
| Hop 3 (Telemetry) | Any component ⇄ `otel-collector` | OTLP over gRPC (`:4317`) or HTTP (`:4318`) | Collector perimeter policy | Operational spans, structured logs, egress `NetworkEvent` audits, and diagnostics (distinct retention from durable work recovery) |
| Human editing path (WORKSTATION-001) | Desktop VS Code / iPad Pro browser ⇄ `EditorBackend` (`Start-CodeTunnel`) inside SBX | Outbound VS Code Remote Tunnel (or qualified D2 backend) | GitHub / editor tunnel authentication (independent of laptop state; kept separate from `noblefactor-agents` repo credentials) | Workspace files, source diffs, editor terminal views launching `Start-AgentSession` and kit `git` shim; native agent endpoints stay guest-local |

#### Local-mandatory vs. forwardable operations and outage behavior (reconciling `WSB-010` and `WCP-008`)

Per accepted `WCP-008`, `workstation-cp` runs on an always-awake host (colocated on the sandbox host in single-host deployments and able to manage multiple sandbox hosts as capacity grows), while every sandbox host keeps its own local host service and `git-recovery` so all local and role-binding operations stay available while the developer laptop sleeps and even when a remote control-plane host is unreachable. The host gateway enforces strict locality and fail-closed outage rules—**never acknowledging an unretained write**:

| Operation category | Execution locality | Behavior when remote control plane / laptop / external service is unavailable |
| --- | --- | --- |
| `GitStage`, `GitStash` (`PUSH`/`LIST`/`APPLY`/`POP`/`DROP`/`CLEAR`), and write-time `ProtectedFileVersion` capture | **Always local on the sandbox host** (`git-recovery` + host workspace mount; zero remote hop; requires **no** `GitAuthorizationGrant` and **no** pre-commit `VerificationReceipt`) | **Succeeds locally** when the Owner's laptop/iPad or any remote control plane is offline; if local `git-recovery` or host draft storage itself is unavailable, **fails closed (`UNAVAILABLE` / `RESOURCE_EXHAUSTED`) and NEVER reports success** for an unretained change |
| `GitCommit` (including `amend=true`) | **Always local on the sandbox host** (`git-recovery` + local control-plane store; requires active `COMMIT` `GitAuthorizationGrant` + passing `PRE_COMMIT` `VerificationReceipt` or `OwnerGateOverride`, plus `expected_head_oid` when `amend=true`) | **Succeeds locally** when a valid host-stored grant and passing receipt (or override) already exist even if the Owner's laptop/iPad is offline; fails closed (`UNAVAILABLE` / `PERMISSION_DENIED` / `FAILED_PRECONDITION`) if local `git-recovery` is down or any required grant/receipt precondition is missing |
| Preauthorized topic-branch `GitPush` (host Trusted Publisher, `noblefactor-agents`) | **Host-enforced** (`git-recovery` Trusted Publisher → GitHub; requires local Trusted Publisher, active `PUSH` `GitAuthorizationGrant`, `expected_old_oid`, and GitHub reachability; requires **no** live Owner device once authorized) | **Disconnecting the Owner's laptop/iPad alone MUST NOT disable an already-authorized topic push.** Distinguishes failure **before dispatch** (local `git-recovery` unavailable, missing grant, or pre-push GitHub connect failure → fails closed `UNAVAILABLE` / `PERMISSION_DENIED` with zero remote mutation) from a **lost reply after dispatch** (host retains exact pushed objects and records `push_outcome = UNKNOWN` until remote readback settles it) |
| Human-only authority mutations (`MintViewAdmissionToken`, `ResolveApproval`, `RecordSuccession`, `GrantGitAuthorization`, `RecordOwnerGateOverride`, `QuiesceRuntime`, `ResumeQuiescedRuntime`, `PurgeProtectedFileVersions`, `ReplaceRuntime`, `DeleteRuntime`) | **Host-enforced, requiring live `OPERATOR_HUMAN` authority** (Hop 1 local UDS, SSH Op B from awake laptop, or `access-router` from iPad) | Fails closed (`UNAVAILABLE` / `PERMISSION_DENIED`) when no authenticated human authority transport is reachable; never delegates to `GUEST_RUNTIME` |
| Role-binding reads & session attach (`EnsureHostServer`, `ResolveOrCreateRole`, `GetRoleBinding`, `ListApprovals`) | **Local on the sandbox host** in default colocated `WCP-008` deployment; forwardable only if authority is explicitly split off-host | In default colocated deployment, **works while laptop sleeps** (Q1). If authority is split off-host and unreachable, `ResolveOrCreateRole` mutations **fail closed (`UNAVAILABLE`)** rather than creating uncoordinated duplicate sessions |
| Evidence Archive spool flush (`evidence-archive`) | **Buffered locally** in durable workspace capture spool, flushed asynchronously to Archive | Ordinary editing and local Git recovery continue spooling durably on the sandbox host; evidence-gated transitions (environment retirement, closing compliance) block fail-closed until spool flush catches up |
| Operational telemetry (`otel-collector`) and Docker proxy logs | **Host-local / async OTLP** | Bounded buffer/drop per observability retention policy; OTLP collector outage never silently degrades host-owned Git/draft recovery durability |

#### Concrete flow: laptop asleep, sandbox running, iPad opens an existing role

When the developer laptop is asleep and the SBX microVM is already running on the sandbox host, opening an existing role from an iPad executes entirely between the iPad, `access-router` (for fresh human view admission when required after succession), the running guest `EditorBackend`, the mediating host driver, and the sandbox-host `workstation-cp` with zero laptop involvement:

```mermaid
sequenceDiagram
    participant iPad as iPad Pro Browser
    participant Access as Sandbox-Host access-router
    participant Ed as Guest EditorBackend (Start-CodeTunnel)
    participant Launch as Guest Start-AgentSession
    participant Driver as Mediating Host Driver
    participant HostS as Guest Native Host Server (loopback)
    participant GW as Sandbox-Host workstation-gateway (Hop 2g)
    participant CP as Sandbox-Host workstation-cp
    participant Store as Durable Host Control-Plane Store

    Note over iPad,Store: Developer laptop is asleep (completely outside this path)
    opt Role requires fresh view admission (e.g., successor role_fencing_epoch > 0)
        iPad->>Access: Authenticate human view for (env, developer, backend=i1)
        Access->>CP: MintViewAdmissionToken(env, developer, rev, role_epoch, backend=i1)
        CP-->>Access: Short-lived host-signed EditorViewAdmissionToken
        Access-->>iPad: Deliver single-view EditorViewAdmissionToken
    end
    iPad->>Ed: Open existing role profile task over outbound Dev Tunnel (WORKSTATION-001)
    Ed->>Launch: Spawn terminal with EditorViewAdmissionToken (when minted)
    Launch->>Driver: Probe guest-local native session inventory
    Driver->>HostS: Read live session inventory
    HostS-->>Launch: Inventory snapshot (native_session_id observed)
    Launch->>GW: EnsureHostServer + ResolveOrCreateRole(env, developer, inventory, admission_token)
    GW->>CP: Deliver RPC authenticated to active (env_id, runtime_id, runtime_fencing_epoch)
    CP->>CP: Verify per-runtime channel identity + active runtime_fencing_epoch + EditorViewAdmissionToken
    CP->>Store: Acquire per-role lock; read RoleBinding (BOUND, rev=4, role_fencing_epoch=2)
    CP->>Store: Verify native_session_id matches; mint RoleAttachmentGrant(rev=4, role_epoch=2, approval=READ_ONLY)
    Store-->>CP: Committed RoleBinding + RoleAttachmentGrant at store_revision+1
    CP-->>GW: Attach coordinates + signed RoleAttachmentGrant (+ enforcement_degraded flag if host UNVERIFIED)
    GW-->>Launch: Return attach coordinates and grant
    Launch->>Driver: Attach viewer presenting RoleAttachmentGrant
    Driver->>Driver: Verify grant signature, role_fencing_epoch=2, approval_mode=READ_ONLY
    Driver->>HostS: Attach guest-local viewer to native_session_id
    HostS-->>Ed: Render live session stream inside editor terminal
    Ed-->>iPad: Display existing Developer session
```

**Authenticating and committing component:** The sandbox-host **`workstation-cp`** authenticates the runtime transport from the per-runtime `workstation-gateway` binding `(environment_id, runtime_id, runtime_fencing_epoch)` (tearing down the listener and channel secret atomically on runtime replacement so a retired VM or sibling sandbox is refused) and authenticates view admission to a successor role from the independent **`EditorViewAdmissionToken`** minted outside guest write reach by `OPERATOR_HUMAN` / `access-router`. Disconnecting the iPad and reconnecting later repeats this path and reattaches to the original `native_session_id`. Waking a **stopped** sandbox from an iPad while the laptop sleeps is a separate Operator-tier action routed through `access-router` (D2 / `WCP-007`).

#### Privilege tiers, successor view admission, and native attachment enforcement

Because all three specialist roles share one microVM runtime identity, `workstation-cp` classifies every caller into four explicit principal tiers and rejects calls lacking the required tier with `PERMISSION_DENIED` (`AuthorityRequiredDetail`):

| Principal tier | How authenticated by `workstation-cp` | Authorized operations | Explicitly forbidden |
| --- | --- | --- | --- |
| `OPERATOR_HUMAN` | Sandbox-host UDS OS peer identity of the Owner's account, SSH Operation B (`Hop 2b-cp`) UDS forward, or `access-router` verified human session token minted outside guest reach | Full lifecycle (`Create`/`Quiesce`/`ResumeQuiesced`/`Replace`/`DeleteRuntime`, `RetireEnvironment`), `ResolveApproval`, `RecordSuccession`, `MintViewAdmissionToken`, `GrantGitAuthorization`, `RevokeGitAuthorizationGrant`, `RecordOwnerGateOverride`, `VerifyIntegrationGate`, `UpsertPolicyRule`, `UpsertCredentialBinding`, `ListRecoveryPoints`, `RestoreRecoveryPoint`, `ListProtectedFileVersions`, `RestoreProtectedFileVersion`, `PurgeProtectedFileVersions`, all read/list/watch RPCs | None within policy bounds |
| `GUEST_RUNTIME` | Per-runtime `workstation-gateway` listener/socket + epoch-bound credential pinned to active `(environment_id, runtime_id, runtime_fencing_epoch)` | Scoped reads (`GetEnvironment`, `GetRuntime`, `GetWorkspace`, `GetRoleBinding`, `ListRoleBindings`, `GetApproval`, `ListApprovals`, `GetVerificationSnapshot`, `InspectDirtyState`, `GetEffectivePolicy`, `CheckPolicy`), `EnsureHostServer`, `ResolveOrCreateRole` (read/reconcile; minting a `RoleAttachmentGrant` for any successor or admission-gated role additionally requires an independent `EditorViewAdmissionToken`), `ReconcileRoleCreation`, `StopScopedTarget(VIEW\|TURN)`, `GitStage`, `GitStash`, grant-checked `GitCommit`/topic-branch `GitPush`, `CreateVerificationSnapshot`, advisory `RecordVerificationReceipt(SHARED_GUEST_ADVISORY)` | `ResolveApproval`, `RecordSuccession`, `MintViewAdmissionToken`, `GrantGitAuthorization`, `RecordOwnerGateOverride`, `VerifyIntegrationGate`, `QuiesceRuntime`, `ResumeQuiescedRuntime`, `ReplaceRuntime`, `DeleteRuntime`, `StopScopedTarget(EDITOR_BACKEND\|HOST_SERVER\|RUNTIME\|ENVIRONMENT)`, policy/credential writes, `HOST_ISOLATED_VERIFIER` receipts, `RestoreRecoveryPoint`, `RestoreProtectedFileVersion`, `PurgeProtectedFileVersions` |
| `HOST_ISOLATED_VERIFIER` | Host-attested OS/runner credential presented by the isolated host Verifier Runner outside the schedule microVM write boundary | `GetVerificationSnapshot`, `RecordVerificationReceipt(HOST_ISOLATED_VERIFIER)`, `GetVerificationReceipt`, `ListVerificationReceipts` | Workspace mutation, runtime lifecycle mutation, `ResolveApproval`, `RecordSuccession`, `MintViewAdmissionToken`, `GrantGitAuthorization`, `RecordOwnerGateOverride`, `PurgeProtectedFileVersions` |
| `SERVICE_INTERNAL` | Host-local loopback/UDS mutual service identity (`git-recovery`, DevLore reconciler) | Internal reconciliation, `PreservationReceipt` issuance, `VerifyIntegrationGate` checks, idle-reaper `desired_state=STOPPED` transitions, archive spool status updates | Bypassing Owner approval for S8 succession, Git grants, Owner overrides, last-copy purge, or runtime destruction |

**Successor view admission and native attachment enforcement contract:**

- **Who admits a view to a successor role:** When `RecordSuccession` fences an old `RoleBinding` (`role_fencing_epoch` increments from $E$ to $E+1$) and activates a successor binding, `workstation-cp` marks the successor binding **`require_view_admission_token = true`** (and may enforce this for all roles under strict mode). Calling `ResolveOrCreateRole` with only the shared `GUEST_RUNTIME` channel or a stale token from epoch $E$ returns **`PERMISSION_DENIED` (`AdmissionTokenRequiredDetail`)** and mints NO `RoleAttachmentGrant`. To attach an authorized human view (desktop or iPad) to the successor role, the human operator authenticates through `OPERATOR_HUMAN` (Hop 1 / SSH Operation B / `access-router`), which calls **`MintViewAdmissionToken`** to mint a single-use, short-lived, host-signed `EditorViewAdmissionToken` bound strictly to `(human_principal, editor_backend_id, environment_id, role, expected_binding_revision, expected_role_fencing_epoch)`. Presenting that valid independent token to `ResolveOrCreateRole` consumes it atomically and mints a fresh `RoleAttachmentGrant` for the successor role—while sibling roles continue uninterrupted on their own epochs.
- **Mediating host-driver enforcement vs. host-enforced data-loss protection:** Protecting against in-sandbox destruction of the last recoverable copy of protected work is enforced **on the host** by `HOST_MANAGED_WORKTREE` write-time Git recovery plus write-time host preservation of designated permanent drafts (§6.3)—native viewer approval prompts are **not** required for data-loss protection when the host enforces retention. Separately, for workflows that explicitly depend on native viewer approval or attachment revocation, each native host (`agy`, `claude`, `codex`, `opencode`) sits behind its mediating host driver (`Agent hosts #459`), which checks `RoleAttachmentGrant` signatures and `role_fencing_epoch`, terminates active viewer streams on revocation, intercepts native approvals into `workstation-cp`'s single decision slot, and renders human-only approvals read-only in native viewers. Whenever a host's `AttachmentEnforcementContract` is **`UNVERIFIED`** or **`UNSUPPORTED`** (all four hosts start `UNVERIFIED` until live D3 qualification, and guest `sudo` inside a shared VM can bypass a guest-resident driver unless agent execution drops `sudo` or mediation runs host-side across the guest gateway): (1) `ResolveOrCreateRoleResponse` sets **`enforcement_degraded = true`** with explicit `enforcement_warning`; (2) `workstation-cp` emits a high-visibility OTLP security-boundary warning; (3) compliance gates refuse to certify automated attachment revocation or read-only viewer enforcement for that host; and (4) `RecordSuccession` requires explicit Operator awareness that guest-side isolation is unverified on that host until D3 qualification or host-side mediation is enabled.

### 5.2 Resource and identity model

Every declarative resource carries `ResourceMeta` (`id`, immutable `uid`, `etag` for optimistic concurrency, `generation` vs. `observed_generation`, `labels`, `annotations`, timestamps) and separates desired `spec` from observed `status`.

| Resource | URI scheme (DevLore D6) | Lifetime | Authoritative owner | Key responsibility |
| --- | --- | --- | --- | --- |
| `Environment` | `workstation://env/<owner>/<repo>/<num>` | Schedule (or pre-schedule D1 context) | `workstation-cp` | Durable logical identity, active runtime binding, `runtime_fencing_epoch`, and schedule reference |
| `SandboxRuntime` | `sbx://runtime/<host>/<sandbox_name>` | MicroVM instance (replaceable) | `workstation-cp` + `sandboxd` | Kit v3 + mixins, compute/private-Docker quotas, connectivity, lifecycle policy, write-barriered quiesce/VM phase |
| `Workspace` | `workstation://workspace/<id>` | Independent (survives `sbx rm`) | `workstation-cp` + `git-recovery` | Protected worktree eligibility (`HOST_MANAGED_WORKTREE`), host-owned `.git` isolation, `PreservationReceipt`, and diagnostic `DirtyState` |
| `GitAuthorizationGrant` | `workstation://git-grant/<grant_id>` | Bounded schedule window or exact one-shot | `workstation-cp` | Owner-issued Git commit/push authority (one-shot grants bind exact `pinned_source_ref`, `pinned_candidate_oid`, and `normalized_operation_spec`) |
| `GitRecoveryPoint` | `workstation://recovery/<ws_id>/<point_id>` | Independent host retention lifetime | `git-recovery` | Immutable host-captured recovery point for acknowledged `STAGE`, `COMMIT`, `STASH`, or `PUSH` operations |
| `VerificationSnapshot` | `workstation://snapshot/<snap_id>` | Immutable audit retention lifetime | `git-recovery` + `workstation-cp` | Read-only candidate input pinned to `candidate_tree_oid` + `base_commit_oid` (pre-commit) or `reviewed_pr_head_oid` + `target_base_commit_oid` + `expected_integration_tree_oid` (target integration) |
| `VerificationReceipt` | `workstation://receipt/<receipt_id>` | Retained compliance audit record | `workstation-cp` | Immutable verdict (`PASS`/`FAIL`/`INCONCLUSIVE`) bound to workspace, gate, assigned verifier, dependencies, policy, environment, and trust tier |
| `OwnerGateOverride` | `workstation://override/<override_id>` | Retained compliance audit record | `workstation-cp` | Independently recorded `OPERATOR_HUMAN` override citing an exact preserved `FAIL`/`INCONCLUSIVE` `failed_receipt_id`, candidate, scope, and reason |
| `EditorBackend` | `workstation://editor/<env_id>/<id>` | Device/editor backend lifetime | `workstation-cp` + editor service | Independent desktop/iPad tunnel instances with provider-account + relay-ID-bound `<= 20`-char `TunnelNameReservation` |
| `HostServer` | `workstation://host/<env_id>/<host>` | Runtime daemon lifetime | `workstation-cp` + host driver | Shared `agy`, `claude`, `codex`, or `opencode` server health, version, `NativeStateContract`, and `AttachmentEnforcementContract` |
| `RoleBinding` | `workstation://role/<env_id>/<role>` | Environment lifetime (across succession) | `workstation-cp` + native host | One authoritative native session per role with `binding_revision`, independent `role_fencing_epoch`, view-admission policy, and `SuccessionRecord` |
| `ApprovalReceipt` | `workstation://approval/<env_id>/<role>/<slot_id>` | Retained audit/reconciliation window | `workstation-cp` | Single lockable decision slot per pending native approval carrying `expected_scope_hash`, full `canonical_action_payload` / `immutable_scope_artifact_ref`, verdict, and human authority |
| `OperationReceipt` | `workstation://op/<op_id>` | Retained audit/reconciliation window | `workstation-cp` | Intent-before-action record, `idempotency_key`, expected revision, and observed outcome |
| `PolicyRule` | `sbx://policy/<scope>/<rule_id>` | Global, kit (boot-immutable), or runtime-scoped | `workstation-cp` + `sandboxd` proxy | Canonical seven-level egress rules with `etag`, structured exact/prefix/glob/query matchers, and deterministic tie-breaking |
| `CredentialBinding` | `sbx://secret/<scope>/<name>` | Global or sandbox-scoped | Host secret store + proxy | Host-side secret reference with `etag` mapped to placeholder/header injection on allow-listed hosts only |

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
  string etag = 3;                     // Optimistic concurrency token for guarded writes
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
    RESET = 5;                         // Cursor compacted; client must re-List (e.g., ListApprovals) and resume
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
  string target_host = 5;              // Sandbox host identity (always-awake host running workstation-cp)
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
  string active_runtime_id = 2;        // At most one active SandboxRuntime per Environment (WORKSTATION-004)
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
  string sandbox_name = 3;             // Local VM name (2..63 chars; defaults to dotted <account>.<repo>.<schedule> per WSB-001/WCP-005)
  enum DesiredState {
    DESIRED_STATE_UNSPECIFIED = 0;
    RUNNING = 1;
    STOPPED = 2;
  }
  DesiredState desired_state = 4;

  // Boot-immutable fields (workstation design choice for kit digest stability; Docker also requires creation for kit deny rules)
  string target_host = 5;
  string base_agent = 6;
  KitRef kit = 7;                      // Pinned OCI kit v3 digest; changing kit requires ReplaceRuntime
  repeated MixinRef mixins = 8;
  ComputeSpec compute = 9;
  repeated WorkspaceBinding boot_workspaces = 10;

  // Live-reconcilable fields (hot-applied via UpdateRuntime + FieldMask + etag)
  NetworkPolicyOverride network_policy = 11;
  repeated CredentialBinding credential_bindings = 12;
  map<string, string> env = 13;        // Strictly non-secret environment variables
  ConnectivitySpec connectivity = 14;
  LifecyclePolicy lifecycle = 15;
  string portable_runtime_name = 16;   // Boot-immutable hyphen-only 2..63 char slug (no periods, not "default") required for sbx --cloud (WCP-005)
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
  repeated PortForward port_forwards = 2;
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
    QUIESCING = 4;                     // Control-plane writes frozen; holding host VM/filesystem write barrier
    STOPPING = 5;
    STOPPED = 6;
    FENCED = 7;                        // runtime_fencing_epoch revoked; awaiting teardown under write barrier
    TERMINATING = 8;
    FAILED = 9;
  }
  Phase phase = 1;
  string guest_hostname = 2;
  string vm_ip = 3;
  string ssh_endpoint = 4;
  string guest_gateway_channel_id = 5; // Per-runtime workstation-gateway endpoint (host.docker.internal:<sandbox_port> + epoch cred or virtio-vsock)
  string pinned_sbx_version = 6;
  uint64 quiesced_inventory_revision = 7; // Final store_revision captured AFTER host write barrier took effect (0 when not quiesced)
  bool host_write_barrier_held = 8;    // True while VM is paused/stopped and workspace writes are blocked
  repeated uint64 revoked_inventory_revisions = 9; // Permanently invalidated revisions after ResumeQuiescedRuntime (late destruction retries rejected)
  repeated Condition conditions = 10;
  ResourceUsage usage = 11;
  google.protobuf.Timestamp last_heartbeat = 12;
  StartupReadinessStatus startup_readiness = 13; // Explicit readiness gate & provenance for concurrent Docker lifecycle@1 startup (WSB-004/005)
}

message ResourceUsage {
  double cpu_cores_used = 1;
  uint64 memory_mib_used = 2;
  uint64 rootfs_mib_used = 3;
  uint64 docker_storage_mib_used = 4;
}

// Explicit readiness gate and provenance record for concurrent Docker lifecycle@1 startup (WSB-004/005).
// Protected schedule work waits until ready_for_protected_work=true so agents never operate before
// writ deploy, git shim configuration, and workstation-gateway handshake succeed.
message StartupReadinessStatus {
  bool ready_for_protected_work = 1;
  string base_layer_commit_oid = 2;    // Effective base-layer commit OID deployed on startup (WSB-004)
  string devlore_version = 3;          // Effective DevLore/star/writ toolset version observed on start (WSB-005)
  string sbx_version = 4;              // Effective pinned sbx version observed on sandbox host
  string startup_log_ref = 5;          // Host-readable startup log reference for diagnostics
  string failed_step = 6;              // Non-empty when lifecycle@1 startup failed before protected work could start
  google.protobuf.Timestamp ready_at = 7;
}

// --- Workspace, Host Git Recovery, Protected Draft Retention, Git Grants, Verification Snapshots, Receipts, and Overrides ---

message Workspace {
  ResourceMeta meta = 1;
  WorkspaceSpec spec = 2;
  WorkspaceStatus status = 3;
}

message WorkspaceSpec {
  enum Mode {
    MODE_UNSPECIFIED = 0;
    HOST_MANAGED_WORKTREE = 1;         // Protected-work eligible: host git-recovery owns .git metadata outside guest; guest sees working files only (never shares host dev repos)
    SCRATCH = 2;                       // Disposable in-guest clone on ephemeral microVM disk (ineligible for protected schedule work; never shares host dev repos)
  }
  Mode mode = 1;
  enum ProtectionClass {
    PROTECTION_CLASS_UNSPECIFIED = 0;
    PROTECTED_SCHEDULE_WORK = 1;       // Requires HOST_MANAGED_WORKTREE (refuses SCRATCH)
    SCRATCH_OR_UNPROTECTED = 2;        // Explicit disposable scratch experiment only
  }
  ProtectionClass protection_class = 2;
  string repository = 3;               // "<owner>/<name>"
  string host_sandbox_clone_path = 4;  // Dedicated host sandbox clone (distinct from personal dev clone)
  string repo_url = 5;
  string base_ref = 6;
  string branch = 7;
  GitIsolationPolicy git_isolation = 8;
  bool durable_across_rm = 9;
  ProtectedDraftPolicy protected_drafts = 10; // Write-time host preservation for designated permanent untracked drafts (#458)
  bool is_primary_clone_mode = 11;     // True for primary repo borrowing objects from /run/sandbox/source (WSB-008); false for additional origin-cloned repos (WSB-003)
  string lender_source_path = 12;      // Dedicated read-only host object lender path (gc.pruneExpire never maintained independently of recovery refs)
}

// Governs host-enforced write-time preservation for designated permanent untracked drafts (#458).
// A file matching protected_path_globs becomes protected on its first committed non-empty write;
// the host mount captures prior bytes BEFORE any overwrite, truncation, rename-over, or unlink
// succeeds, and refuses the mutation fail-closed if host preservation fails.
message ProtectedDraftPolicy {
  bool enforce_write_time_preservation = 1; // Required true for PROTECTED_SCHEDULE_WORK
  repeated string protected_path_globs = 2; // Designated permanent draft/prototype/research/findings/checkpoint path globs
  uint64 max_single_file_bytes = 3;         // Optional host quota guard; exceeding fails closed rather than dropping retention
}

message GitIsolationPolicy {
  bool protect_personal_dev_clone = 1;
  bool require_host_git_recovery = 2;
  bool host_owned_git_metadata_only = 3;
  bool block_host_git_hooks = 4;
  bool read_only_main_git_config = 5;
  bool trusted_publisher_only = 6;
  bool require_git_authorization_grant = 7;
  bool no_tags_on_host_fetch = 8;
}

message WorkspaceBinding {
  string workspace_id = 1;
  string guest_mount_path = 2;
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
  bool is_dirty = 1;
  uint32 modified_files = 2;
  uint32 untracked_files = 3;
  uint32 unpushed_commits = 4;
  uint32 stash_count = 5;              // Diagnostic only; stash safety is proved by host GitRecoveryPoint restoration
  uint32 unknown_git_operations = 6;
  uint32 uncaptured_permanent_drafts = 7;
  string diff_summary = 8;
}

// Explicit Owner Git grant per docs/engineering/agent-operation.md Section 7.
// Bounded grants (one_shot=false) cover an assigned branch; exact-command one-run approvals
// (one_shot=true) MUST bind pinned_source_ref, pinned_candidate_oid, and normalized_operation_spec.
message GitAuthorizationGrant {
  string grant_id = 1;
  string etag = 2;
  string owner_approval_ref = 3;       // Authenticated OPERATOR_HUMAN approval reference
  string environment_id = 4;
  string workspace_id = 5;
  string repository = 6;               // Exact "<owner>/<name>"
  string allowed_branch_pattern = 7;   // Assigned topic branch or pattern; never matches protected branches
  enum Operation {
    OPERATION_UNSPECIFIED = 0;
    COMMIT = 1;
    PUSH = 2;
  }
  repeated Operation allowed_operations = 8;
  bool one_shot = 9;                   // True for single-use exact-command approval (consumed atomically)
  string pinned_source_ref = 10;       // REQUIRED when one_shot=true: exact source branch/HEAD ref
  string pinned_candidate_oid = 11;    // REQUIRED when one_shot=true: staged tree OID (COMMIT) or commit OID (PUSH)
  string normalized_operation_spec = 12; // REQUIRED when one_shot=true: canonicalized command/args digest
  bool exclude_protected_branches = 13;
  bool exclude_destructive_history = 14;
  google.protobuf.Timestamp create_time = 15;
  google.protobuf.Timestamp expires_at = 16;
  google.protobuf.Timestamp consumed_at = 17;
  google.protobuf.Timestamp revoked_at = 18;
}

message ActiveStashEntry {
  string stash_id = 1;                 // Stable host-assigned stash identifier (independent of shifting stash@{N} stack indices)
  uint32 stack_index = 2;              // Current 0-based active stash stack position (stash@{stack_index})
  string stash_oid = 3;                // Exact stash commit OID bound by expected_stash_oid on APPLY/POP/DROP
  string message = 4;
  string recovery_point_id = 5;        // Immutable host GitRecoveryPoint.point_id retained permanently even after DROP/CLEAR
}

message GitRecoveryPoint {
  string point_id = 1;
  string workspace_id = 2;
  string environment_id = 3;
  enum OperationKind {
    OPERATION_KIND_UNSPECIFIED = 0;
    STAGE = 1;
    COMMIT = 2;
    STASH = 3;
    PUSH = 4;
    COMMIT_AMEND = 5;                  // Amended HEAD; expected_old_oid records prior HEAD retained in host recovery refs
    STASH_DROP = 6;                    // Dropped/cleared active stash entry; retained_stash_point_id remains immutable on host
  }
  OperationKind kind = 4;
  string recovery_ref = 5;
  string object_oid = 6;
  string index_snapshot_ref = 7;
  string destination_ref = 8;
  string expected_old_oid = 9;
  string authorization_grant_id = 10;
  enum PushOutcome {
    PUSH_OUTCOME_UNSPECIFIED = 0;
    ACCEPTED = 1;
    REJECTED = 2;
    UNKNOWN = 3;
  }
  PushOutcome push_outcome = 11;
  string operation_id = 12;
  google.protobuf.Timestamp capture_time = 13;
  string active_stash_id = 14;         // Host-assigned stash_id created, applied, popped, or dropped
  string retained_stash_point_id = 15; // Immutable host STASH recovery point retained when kind=STASH_DROP
  repeated ActiveStashEntry active_stashes = 16; // Active stash snapshot returned by GitStash (LIST/PUSH/APPLY/POP/DROP/CLEAR)
}

// Host-retained immutable version of a designated permanent untracked file (#458), stored outside
// guest write reach before any destructive overwrite, truncation, rename-over, or unlink completes.
message ProtectedFileVersion {
  string version_id = 1;
  string workspace_id = 2;
  string environment_id = 3;
  string relative_path = 4;
  uint64 version_seq = 5;              // Monotonic per (workspace_id, relative_path)
  string content_sha256 = 6;           // Exact byte digest of preserved file contents
  uint64 byte_size = 7;
  uint32 file_mode = 8;
  enum CaptureReason {
    CAPTURE_REASON_UNSPECIFIED = 0;
    INITIAL_PROTECTED_WRITE = 1;       // First committed non-empty write establishing protected status
    PRE_OVERWRITE = 2;                 // Captured before overwrite or truncation
    PRE_DELETE = 3;                    // Captured before unlink/delete
    PRE_RENAME = 4;                    // Captured before rename-over or move out of protected scope
    TEARDOWN_BARRIER = 5;              // Final verification snapshot captured under host write barrier
  }
  CaptureReason capture_reason = 9;
  string host_blob_ref = 10;           // Immutable host recovery-store object reference outside guest mounts
  google.protobuf.Timestamp capture_time = 11;
}

message PreservationReceipt {
  string receipt_id = 1;
  string workspace_id = 2;
  uint64 captured_at_store_revision = 3;
  bool captured_under_write_barrier = 4; // Must be true for final VM destruction preservation
  bool verified_outside_vm = 5;
  repeated string verified_recovery_point_ids = 6;
  repeated string verified_protected_file_version_ids = 7; // Host-retained write-time versions of permanent drafts (#458)
  string permanent_drafts_bundle_sha256 = 8; // Final digest of protected permanent drafts under write barrier
  bool zero_unknown_operations = 9;
  google.protobuf.Timestamp verified_at = 10;
}

message VerificationSnapshot {
  string snapshot_id = 1;
  string workspace_id = 2;
  string environment_id = 3;
  string gate_name = 4;                // e.g., "pre_commit_audit", "closing_review"
  enum Stage {
    STAGE_UNSPECIFIED = 0;
    PRE_COMMIT = 1;                    // Before commit exists: binds candidate_tree_oid + base_commit_oid
    POST_COMMIT = 2;                   // Commit exists: binds candidate_commit_oid + candidate_tree_oid + base_commit_oid
    PR_REVIEW = 3;                     // Target-ref integration gate: binds reviewed_pr_head_oid + target_base_commit_oid + expected_integration_tree_oid
  }
  Stage stage = 5;
  string candidate_tree_oid = 6;       // Immutable git write-tree OID from host-captured staged index or commit^{tree}
  string base_commit_oid = 7;          // HEAD/parent commit OID at snapshot creation (empty for root commit)
  string candidate_commit_oid = 8;     // Empty for PRE_COMMIT; populated for POST_COMMIT
  string reviewed_pr_head_oid = 9;     // Populated for PR_REVIEW
  string target_base_commit_oid = 10;  // Populated for PR_REVIEW (target branch tip examined during review)
  string expected_integration_tree_oid = 11; // Exact expected landed tree (survives squash commit OID/parent change)
  string assigned_verifier_id = 12;
  string recovery_point_id = 13;
  string guest_ro_mount_path = 14;
  string host_verifier_path = 15;
  string policy_digest = 16;
  string check_env_digest = 17;
  map<string, string> dependency_digests = 18;
  google.protobuf.Timestamp create_time = 19;
}

// VerificationReceipt is immutable once recorded; an Owner override NEVER overwrites or supersedes
// a FAIL/INCONCLUSIVE receipt -- instead RecordOwnerGateOverride records a separate OwnerGateOverride
// citing failed_receipt_id so the failed verdict remains preserved in audit history.
message VerificationReceipt {
  string receipt_id = 1;
  string snapshot_id = 2;
  string workspace_id = 3;
  string gate_name = 4;
  VerificationSnapshot.Stage stage = 5;
  string verifier_role = 6;            // "auditor" | "reviewer"
  enum VerifierTrustTier {
    VERIFIER_TRUST_TIER_UNSPECIFIED = 0;
    HOST_ISOLATED_VERIFIER = 1;        // Required for binding pre-commit/integration/closing-review gates
    SHARED_GUEST_ADVISORY = 2;         // Emitted from inside shared schedule microVM; advisory only
  }
  VerifierTrustTier trust_tier = 7;
  string verifier_principal = 8;       // Must match VerificationSnapshot.assigned_verifier_id for binding gates
  string candidate_tree_oid = 9;
  string base_commit_oid = 10;
  string candidate_commit_oid = 11;
  string reviewed_pr_head_oid = 12;
  string target_base_commit_oid = 13;
  string expected_integration_tree_oid = 14;
  string policy_digest = 15;
  string check_env_digest = 16;
  map<string, string> dependency_digests = 17;
  enum Verdict {
    VERDICT_UNSPECIFIED = 0;
    PASS = 1;
    FAIL = 2;
    INCONCLUSIVE = 3;
  }
  Verdict verdict = 18;
  bool is_current = 19;
  string superseded_by_receipt_id = 20;
  string coverage_summary = 21;
  repeated string finding_refs = 22;
  google.protobuf.Timestamp create_time = 23;
}

message OwnerGateOverride {
  string override_id = 1;
  string failed_receipt_id = 2;        // Exact FAIL or INCONCLUSIVE receipt preserved immutably
  string snapshot_id = 3;
  string bound_candidate_tree_oid = 4; // Exact staged tree (PRE_COMMIT) or integration tree (PR_REVIEW)
  string scope = 5;                    // Bounded scope (repository, workspace, gate_name, candidate)
  string reason = 6;
  string owner_approval_ref = 7;       // Authenticated OPERATOR_HUMAN citation
  string approved_by_principal = 8;
  google.protobuf.Timestamp approved_at = 9;
}

// --- EditorBackend, TunnelNameReservation, HostServer, RoleBinding, ApprovalReceipt ---

message EditorBackend {
  ResourceMeta meta = 1;
  EditorBackendSpec spec = 2;
  EditorBackendStatus status = 3;
}

message EditorBackendSpec {
  string environment_id = 1;
  string runtime_id = 2;
  string backend_id = 3;               // Compact discriminator: "d0" (default multi-device shared) or independent "d1", "i1", ...
  string provider = 4;                 // e.g., "vscode-tunnel", "code-server" (D2)
  string provider_account_id = 5;      // Account owning the relay tunnel namespace (e.g., GitHub user/org ID)
  string instance_name = 6;            // <= 20 chars reserved and returned by host TunnelNameReservation (WCP-005)
  string workspace_file_path = 7;
  bool desired_running = 8;
  string host_name = 9;                // Originating device/host label supplied by the run command (e.g., laptop or iPad host)
  bool is_default_shared_backend = 10; // True for one default multi-device shared backend ("d0"); false for independent backends ("d1", "i1")
}

// Binds the <= 20-char tunnel name to BOTH local owner tuple AND provider relay identity so
// VS Code CLI never silently adopts an inactive same-name tunnel owned by a different backend.
message TunnelNameReservation {
  string provider_account_id = 1;      // Relay namespace owner account
  string instance_name = 2;            // <= 20 ASCII chars; unique within provider_account_id
  string relay_tunnel_id = 3;          // Provider-assigned opaque tunnel UUID observed on the relay
  string environment_uid = 4;          // Immutable owner environment UID (supports pre-schedule D1)
  string environment_identity_key = 5; // non_empty(schedule_key, epic_or_feature_key, environment_uid)
  string backend_id = 6;
  uint32 collision_salt = 7;           // Incremented deterministically if local or relay collision occurs
  google.protobuf.Timestamp reserved_at = 8;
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
  string relay_tunnel_id = 2;
  string tunnel_uri = 3;
  string browser_uri = 4;
  uint32 connected_clients = 5;
}

message HostServer {
  ResourceMeta meta = 1;
  HostServerSpec spec = 2;
  HostServerStatus status = 3;
}

message NativeStateContract {
  enum DurabilityMode {
    DURABILITY_MODE_UNSPECIFIED = 0;
    DURABLE_VERIFIED = 1;
    EXPORTABLE = 2;
    EPHEMERAL_ONLY = 3;
    UNVERIFIED = 4;
  }
  DurabilityMode mode = 1;
  string storage_locator = 2;
  bool supports_pending_approval_resume = 3;
  string qualified_host_version = 4;
}

message AttachmentEnforcementContract {
  enum EnforcementStatus {
    ENFORCEMENT_STATUS_UNSPECIFIED = 0;
    VERIFIED = 1;
    UNVERIFIED = 2;
    UNSUPPORTED = 3;
  }
  EnforcementStatus revocation_enforcement = 1;
  EnforcementStatus readonly_approval_enforcement = 2;
  string enforcement_point = 3;
  string qualified_host_version = 4;
}

message HostServerSpec {
  string environment_id = 1;
  string runtime_id = 2;
  string host_name = 3;                // "agy", "claude", "codex", "opencode"
  string pinned_version = 4;
  bool desired_running = 5;
  NativeStateContract native_state_contract = 6;
  AttachmentEnforcementContract attachment_enforcement = 7;
}

message HostServerStatus {
  enum State {
    STATE_UNSPECIFIED = 0;
    STOPPED = 1;
    STARTING = 2;
    READY = 3;
    UNREACHABLE = 4;
    FAILED = 5;
  }
  State state = 1;
  string observed_version = 2;
  repeated string assigned_role_ids = 3;
  map<string, string> capability_evidence = 4;
  NativeStateContract observed_durability = 5;
  AttachmentEnforcementContract observed_enforcement = 6;
}

message RoleBinding {
  ResourceMeta meta = 1;
  RoleBindingSpec spec = 2;
  RoleBindingStatus status = 3;
}

message RoleBindingSpec {
  string environment_id = 1;
  string role = 2;
  string host_name = 3;
  string working_directory = 4;
  string model = 5;
  repeated ResourceDigest reading_sources = 6;
}

message ResourceDigest {
  string path = 1;
  string sha256 = 2;
}

message RoleBindingStatus {
  enum State {
    STATE_UNSPECIFIED = 0;
    NEVER_CREATED = 1;
    CREATION_PENDING = 2;
    BOUND = 3;
    RECOVERY_BLOCKED = 4;
    FENCED = 5;
  }
  State state = 1;
  int64 binding_revision = 2;
  uint64 role_fencing_epoch = 3;       // Scoped strictly to THIS role; incremented ONLY on RecordSuccession (S8)
  bool require_view_admission_token = 4; // Always true after RecordSuccession; prevents shared-guest fresh grant abuse
  string host_server_id = 5;
  string native_session_id = 6;
  string session_title = 7;
  string pending_operation_id = 8;
  uint32 active_views = 9;
  SuccessionRecord succession = 10;
}

// Single-use short-lived token minted strictly by OPERATOR_HUMAN / access-router outside guest reach
// to admit an authorized human view to a successor (or admission-gated) role binding.
message EditorViewAdmissionToken {
  string token_id = 1;
  string environment_id = 2;
  string role = 3;
  int64 target_binding_revision = 4;
  uint64 target_role_fencing_epoch = 5;
  string editor_backend_id = 6;
  string issued_to_human_principal = 7;
  bytes host_signature = 8;
  google.protobuf.Timestamp expires_at = 9;
}

message RoleAttachmentGrant {
  string grant_id = 1;
  string environment_id = 2;
  string role = 3;
  int64 binding_revision = 4;
  uint64 role_fencing_epoch = 5;
  string native_session_id = 6;
  string view_id = 7;
  string admitted_by_token_id = 8;
  enum ApprovalMode {
    APPROVAL_MODE_UNSPECIFIED = 0;
    READ_ONLY_DISPLAY = 1;
  }
  ApprovalMode approval_mode = 9;
  bytes host_signature = 10;
  google.protobuf.Timestamp expires_at = 11;
}

message SuccessionRecord {
  string prior_native_session_id = 1;
  int64 prior_binding_revision = 2;
  uint64 fenced_role_epoch = 3;
  string owner_approval_ref = 4;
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
  string expected_scope_hash = 3;      // SHA-256 of canonical_action_payload / immutable_scope_artifact_ref
  string action_summary = 4;           // Short display title only (never sufficient alone for human decision)
  google.protobuf.Struct canonical_action_payload = 5; // Full structured action, argv, paths, URLs, and targets
  string immutable_scope_artifact_ref = 6; // Retrievable read-only host artifact ref if payload exceeds inline limit
  enum State {
    STATE_UNSPECIFIED = 0;
    APPROVAL_PENDING = 1;
    SUBMITTING = 2;
    RESOLVED = 3;
    UNKNOWN = 4;
    EXPIRED = 5;
  }
  State state = 7;
  enum Decision {
    DECISION_UNSPECIFIED = 0;
    APPROVED = 1;
    DENIED = 2;
  }
  Decision decision = 8;
  string decided_by_principal = 9;
  string authority_ref = 10;
  string operation_id = 11;
  google.protobuf.Timestamp create_time = 12;
  google.protobuf.Timestamp decide_time = 13;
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
    UNKNOWN = 4;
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
    BASE_STANCE_UNSPECIFIED = 0;
    DENY_ALL = 1;
    BALANCED = 2;
    ALLOW_ALL = 3;
  }
  BaseStance base_stance = 1;
  repeated PolicyRule rules = 2;
}

message HttpPathMatcher {
  enum MatchKind {
    MATCH_KIND_UNSPECIFIED = 0;
    EXACT = 1;                         // Matches exact path only (e.g., "/repos" does NOT match "/repos/items")
    PREFIX = 2;                        // Matches path segment prefix
    GLOB = 3;                          // Matches Docker glob syntax (e.g., "/repos/*/pulls")
  }
  MatchKind match_kind = 1;
  string pattern = 2;
  bool restrict_query_params = 3;      // Independent query restriction per Docker network-rules reference
  map<string, string> allowed_query_params = 4;
}

message PolicyRule {
  string id = 1;
  string etag = 2;                     // Optimistic concurrency token required on conditional updates/deletes
  string scope = 3;                    // "global", "kit/<ref>", or "runtime/<id>"
  enum Effect {
    EFFECT_UNSPECIFIED = 0;
    ALLOW = 1;
    DENY = 2;
  }
  Effect effect = 4;
  string target = 5;                   // Hostname, wildcard, or CIDR
  string protocol = 6;                 // "https", "http", "tcp", "udp"
  repeated uint32 ports = 7;
  repeated string http_methods = 8;
  repeated HttpPathMatcher http_path_matchers = 9;
  bool boot_immutable = 10;
  google.protobuf.Timestamp expires_at = 11;
}

message CredentialBinding {
  string name = 1;
  string etag = 2;
  string secret_ref = 3;
  repeated string allowed_hosts = 4;
  oneof injection {
    string env_placeholder = 5;
    string http_header = 6;
  }
}

message NetworkEvent {
  google.protobuf.Timestamp timestamp = 1;
  string runtime_id = 2;
  string target_host = 3;
  uint32 target_port = 4;
  string protocol = 5;
  string http_method = 6;
  string http_path = 7;
  string http_query = 8;
  enum Decision {
    DECISION_UNSPECIFIED = 0;
    ALLOWED = 1;
    DENIED = 2;
  }
  Decision decision = 9;
  string winning_rule_id = 10;
  string winning_scope = 11;
  bool secret_injected = 12;
}

// --- Write-Barriered Shared-VM Destruction Inventory ---

message RuntimeDestructionInventory {
  string runtime_id = 1;
  uint64 final_inventory_revision = 2; // Captured strictly AFTER host_write_barrier_held=true
  string inventory_digest = 3;         // SHA-256 over all roles, approvals, workspaces, drafts, and unknown ops
  bool runtime_quiesced = 4;
  bool host_write_barrier_held = 5;    // VM paused/stopped and workspace writes refused through destruction
  string write_barrier_mechanism = 6;  // e.g., "vm_paused_and_ro_host_mount"
  repeated RoleBinding affected_roles = 7;
  repeated ApprovalReceipt verified_exportable_approvals = 8; // APPROVAL_PENDING on verified resumable host; restored across ReplaceRuntime
  repeated ApprovalReceipt blocking_approvals = 9;            // SUBMITTING, UNKNOWN, or unexportable APPROVAL_PENDING; blocks destruction
  repeated WorkspaceStatus protected_workspaces = 10;
  repeated OperationReceipt unknown_operations = 11;
  repeated NativeStateVerificationResult host_durability_checks = 12;
}

message NativeStateVerificationResult {
  string host_server_id = 1;
  string host_name = 2;
  NativeStateContract.DurabilityMode observed_mode = 3;
  bool preserved_outside_vm = 4;
  bool pending_approvals_exported = 5;
  repeated string verified_native_session_ids = 6;
  string export_bundle_sha256 = 7;
  string failure_reason = 8;
  string export_adapter_id = 9;        // Mediating host driver Native State Export Adapter invoked AFTER producer fencing and BEFORE VM pause
  string host_staged_manifest_path = 10; // Host-side NativeStateExportManifest verified strictly after VM pause (zero guest reads)
  bool producer_fenced_before_export = 11; // True only when native host producer was fenced/stopped BEFORE final flush/export completed
  uint64 exported_store_generation = 12;   // Host-witnessed monotonic generation/sequence at final export completion
  uint64 host_observed_post_pause_generation = 13; // Host-side generation/digest watermark read strictly AFTER VM pause (must match exported_store_generation; mismatch fails closed as stale)
}

// Covers ephemeral VM-local native conversation state, blocking/unexportable approvals, and UNKNOWN operations.
// Workspace working-tree discard is governed separately by DeleteRuntimeRequest.on_dirty=FORCE_DISCARD.
// Separate whole-runtime Owner authorization (runtime_owner_approval_ref) remains mandatory in all cases.
message OwnerLossDisposition {
  string loss_disposition_approval_ref = 1;
  uint64 bound_inventory_revision = 2;
  repeated string accepted_ephemeral_role_ids = 3;
  repeated string accepted_unverified_host_names = 4;
  repeated string accepted_blocking_approval_ids = 5;
  repeated string accepted_unknown_operation_ids = 6;
  string reason = 7;
}

// --- Complete Service Contracts (70 RPCs across 7 services) ---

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
  rpc QuiesceRuntime(QuiesceRuntimeRequest) returns (QuiesceRuntimeResponse);
  rpc ResumeQuiescedRuntime(ResumeQuiescedRuntimeRequest) returns (ResumeQuiescedRuntimeResponse);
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

  // Explicit Owner Git grants (agent-operation.md Section 7)
  rpc GrantGitAuthorization(GrantGitAuthorizationRequest) returns (GitAuthorizationGrant);
  rpc RevokeGitAuthorizationGrant(RevokeGitAuthorizationGrantRequest) returns (GitAuthorizationGrant);
  rpc ListGitAuthorizationGrants(ListGitAuthorizationGrantsRequest) returns (ListGitAuthorizationGrantsResponse);

  // Host-captured Git recovery operations (persist GitRecoveryPoint BEFORE returning success)
  rpc GitStage(GitStageRequest) returns (GitRecoveryPoint);
  rpc GitCommit(GitCommitRequest) returns (GitRecoveryPoint);
  rpc GitStash(GitStashRequest) returns (GitRecoveryPoint);
  rpc GitPush(GitPushRequest) returns (GitRecoveryPoint);
  rpc ListRecoveryPoints(ListRecoveryPointsRequest) returns (ListRecoveryPointsResponse);
  rpc RestoreRecoveryPoint(RestoreRecoveryPointRequest) returns (OperationReceipt);

  // Host-captured write-time protected permanent draft recovery and explicit out-of-guest purge (#458)
  rpc ListProtectedFileVersions(ListProtectedFileVersionsRequest) returns (ListProtectedFileVersionsResponse);
  rpc RestoreProtectedFileVersion(RestoreProtectedFileVersionRequest) returns (OperationReceipt);
  rpc PurgeProtectedFileVersions(PurgeProtectedFileVersionsRequest) returns (PurgeProtectedFileVersionsResponse);
}

service VerificationService {
  rpc CreateVerificationSnapshot(CreateVerificationSnapshotRequest) returns (VerificationSnapshot);
  rpc GetVerificationSnapshot(GetVerificationSnapshotRequest) returns (VerificationSnapshot);
  rpc RecordVerificationReceipt(RecordVerificationReceiptRequest) returns (VerificationReceipt);
  rpc GetVerificationReceipt(GetVerificationReceiptRequest) returns (VerificationReceipt);
  rpc ListVerificationReceipts(ListVerificationReceiptsRequest) returns (ListVerificationReceiptsResponse);
  rpc RecordOwnerGateOverride(RecordOwnerGateOverrideRequest) returns (OwnerGateOverride);
  rpc VerifyIntegrationGate(VerifyIntegrationGateRequest) returns (VerifyIntegrationGateResponse);
}

service RoleBindingService {
  rpc EnsureEditorBackend(EnsureEditorBackendRequest) returns (EditorBackend);
  rpc EnsureHostServer(EnsureHostServerRequest) returns (HostServer);
  rpc StopScopedTarget(StopScopedTargetRequest) returns (OperationReceipt);
  rpc MintViewAdmissionToken(MintViewAdmissionTokenRequest) returns (EditorViewAdmissionToken);
  rpc ResolveOrCreateRole(ResolveOrCreateRoleRequest) returns (ResolveOrCreateRoleResponse);
  rpc ReconcileRoleCreation(ReconcileRoleCreationRequest) returns (RoleBinding);
  rpc RecordSuccession(RecordSuccessionRequest) returns (RoleBinding);
  rpc GetRoleBinding(GetRoleBindingRequest) returns (RoleBinding);
  rpc ListRoleBindings(ListRoleBindingsRequest) returns (ListRoleBindingsResponse);
  rpc WatchRoleBindings(WatchRequest) returns (stream WatchEvent);
  rpc GetApproval(GetApprovalRequest) returns (ApprovalReceipt);
  rpc ListApprovals(ListApprovalsRequest) returns (ListApprovalsResponse);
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

// --- Request and Response Envelopes ---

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
message QuiesceRuntimeRequest { string runtime_id = 1; string etag = 2; google.protobuf.Duration drain_timeout = 3; bool hold_write_barrier = 4; string idempotency_key = 5; }
message QuiesceRuntimeResponse { SandboxRuntime runtime = 1; RuntimeDestructionInventory inventory = 2; }
// Releases the host write barrier after destruction refusal or Owner cancellation, permanently
// invalidating expected_inventory_revision and any approvals bound to it before restoring READY.
message ResumeQuiescedRuntimeRequest {
  string runtime_id = 1;
  string etag = 2;
  uint64 expected_inventory_revision = 3;
  string reason = 4;                   // e.g., "VERIFICATION_BLOCKED", "OWNER_CANCELED"
  string idempotency_key = 5;
}
message ResumeQuiescedRuntimeResponse {
  SandboxRuntime runtime = 1;          // Restored to Phase=READY, host_write_barrier_held=false, new etag
  uint64 invalidated_inventory_revision = 2; // Recorded permanently in revoked_inventory_revisions
}
message VerifyNativeStatePreservedRequest { string runtime_id = 1; uint64 expected_inventory_revision = 2; }
message VerifyNativeStatePreservedResponse { bool all_verified = 1; RuntimeDestructionInventory inventory = 2; }
message ReplaceRuntimeRequest {
  string environment_id = 1;
  string outgoing_runtime_id = 2;
  uint64 expected_inventory_revision = 3;
  string expected_inventory_digest = 4;
  SandboxRuntimeSpec replacement_spec = 5;
  string runtime_owner_approval_ref = 6; // Mandatory whole-runtime approval bound to final_inventory_revision
  OwnerLossDisposition loss_disposition = 7;
  string idempotency_key = 8;
}
message DeleteRuntimeRequest {
  string runtime_id = 1;
  uint64 expected_inventory_revision = 2;
  string expected_inventory_digest = 3;
  enum OnDirty { ON_DIRTY_UNSPECIFIED = 0; FAIL_IF_DIRTY = 1; PRESERVE_WORKSPACES = 2; FORCE_DISCARD = 3; }
  OnDirty on_dirty = 4;                // Governs uncommitted workspace edits only (host recovery refs preserved)
  bool force_stop_servers = 5;
  string runtime_owner_approval_ref = 6; // Mandatory whole-runtime approval bound to final_inventory_revision
  OwnerLossDisposition loss_disposition = 7; // Governs ephemeral VM native state / blocking approvals / UNKNOWN ops
  string idempotency_key = 8;
}

message CreateWorkspaceRequest { WorkspaceSpec spec = 1; string idempotency_key = 2; }
message GetWorkspaceRequest { string workspace_id = 1; }
message ListWorkspacesRequest { string environment_id = 1; int32 page_size = 2; string page_token = 3; }
message ListWorkspacesResponse { repeated Workspace workspaces = 1; string next_page_token = 2; string list_revision = 3; }
message AttachWorkspaceRequest { string workspace_id = 1; string runtime_id = 2; string guest_mount_path = 3; bool read_only = 4; string expected_etag = 5; string idempotency_key = 6; }
message SyncWorkspaceRequest { string workspace_id = 1; string target_ref = 2; string expected_etag = 3; string idempotency_key = 4; }
message InspectDirtyStateRequest { string workspace_id = 1; }
message InspectDirtyStateResponse { DirtyState dirty = 1; PreservationReceipt latest_preservation = 2; }
message ExportDiffRequest { string workspace_id = 1; string base_ref = 2; bool include_permanent_drafts = 3; }
message ExportDiffResponse { string diff_artifact_ref = 1; string sha256 = 2; }
message DetachWorkspaceRequest { string workspace_id = 1; string runtime_id = 2; string expected_etag = 3; bool force = 4; string idempotency_key = 5; }
message DeleteWorkspaceRequest { string workspace_id = 1; string expected_etag = 2; bool force = 3; string owner_approval_ref = 4; string idempotency_key = 5; }

message GrantGitAuthorizationRequest { GitAuthorizationGrant grant = 1; string idempotency_key = 2; }
message RevokeGitAuthorizationGrantRequest { string grant_id = 1; string expected_etag = 2; string reason = 3; string idempotency_key = 4; }
message ListGitAuthorizationGrantsRequest { string environment_id = 1; string workspace_id = 2; bool active_only = 3; int32 page_size = 4; string page_token = 5; }
message ListGitAuthorizationGrantsResponse { repeated GitAuthorizationGrant grants = 1; string next_page_token = 2; string list_revision = 3; }

message GitStageRequest { string workspace_id = 1; repeated string pathspecs = 2; bytes patch_bytes = 3; bool include_conflict_stages = 4; string idempotency_key = 5; }
message GitCommitRequest {
  string workspace_id = 1;
  string message = 2;
  repeated string trailers = 3;
  string pre_commit_receipt_id = 4;
  string owner_override_id = 5;        // Optional OwnerGateOverride citing failed pre_commit_receipt_id (preserves failed verdict)
  string authorization_grant_id = 6;
  string idempotency_key = 7;
  bool amend = 8;                      // When true, amends HEAD after retaining prior HEAD in host recovery refs; requires expected_head_oid + active COMMIT grant + PRE_COMMIT receipt/override
  string expected_head_oid = 9;        // REQUIRED when amend=true: exact HEAD commit OID being amended (CAS under host worktree lock)
}
message GitStashRequest {
  string workspace_id = 1;
  string message = 2;
  bool include_untracked = 3;
  bool include_ignored = 4;
  bool keep_index = 5;
  string idempotency_key = 6;
  enum Action {
    ACTION_UNSPECIFIED = 0;            // Defaults to PUSH (create stash)
    PUSH = 1;                          // Create active stash and persist immutable host GitRecoveryPoint BEFORE returning success
    LIST = 2;                          // List active stash entries with stable host-assigned stash_id and stash_oid
    APPLY = 3;                         // Apply active stash identified by target_stash_id + expected_stash_oid without dropping
    POP = 4;                           // Apply and drop active stash identified by target_stash_id + expected_stash_oid (host recovery point stays immutable)
    DROP = 5;                          // Remove active stash identified by target_stash_id + expected_stash_oid under host worktree lock (records STASH_DROP; NEVER deletes host recovery point)
    CLEAR = 6;                         // Clear active stash stack (requires expected_stash_oid == current top stash OID CAS; NEVER deletes host recovery points)
  }
  Action action = 7;
  string target_stash_id = 8;          // REQUIRED for APPLY, POP, and DROP: stable host-assigned stash identifier bound under host worktree lock
  string expected_stash_oid = 9;       // REQUIRED for APPLY, POP, DROP (exact stash OID) and CLEAR (exact top stash OID) under host worktree lock
}
// Ordinary topic-branch publication: enforces GitAuthorizationGrant + expected_old_oid + host recovery capture.
// Does NOT require a closing PR review receipt; protected-branch merge freshness is enforced by GitHub ruleset 12426847.
message GitPushRequest {
  string workspace_id = 1;
  string remote = 2;
  string source_ref = 3;
  string destination_ref = 4;
  string expected_old_oid = 5;
  string authorization_grant_id = 6;
  bool atomic = 7;
  string idempotency_key = 8;
}
message ListRecoveryPointsRequest { string workspace_id = 1; int32 page_size = 2; string page_token = 3; }
message ListRecoveryPointsResponse { repeated GitRecoveryPoint points = 1; string next_page_token = 2; string list_revision = 3; }
message RestoreRecoveryPointRequest { string workspace_id = 1; string point_id = 2; string target_worktree_or_ref = 3; string idempotency_key = 4; }
message ListProtectedFileVersionsRequest { string workspace_id = 1; string relative_path_prefix = 2; int32 page_size = 3; string page_token = 4; }
message ListProtectedFileVersionsResponse { repeated ProtectedFileVersion versions = 1; string next_page_token = 2; string list_revision = 3; }
message RestoreProtectedFileVersionRequest { string workspace_id = 1; string version_id = 2; string target_relative_path = 3; string idempotency_key = 4; }
// Explicit out-of-guest OPERATOR_HUMAN disposition required before purging the last host-retained
// copy of any protected permanent file version; strictly refused from GUEST_RUNTIME.
message PurgeProtectedFileVersionsRequest {
  string workspace_id = 1;
  repeated string version_ids = 2;
  string owner_approval_ref = 3;       // Mandatory out-of-guest Owner disposition
  string reason = 4;
  string idempotency_key = 5;
}
message PurgeProtectedFileVersionsResponse { repeated string purged_version_ids = 1; }

message CreateVerificationSnapshotRequest { string workspace_id = 1; string gate_name = 2; VerificationSnapshot.Stage stage = 3; string candidate_commit_oid = 4; string reviewed_pr_head_oid = 5; string target_base_commit_oid = 6; string assigned_verifier_id = 7; string policy_digest = 8; string check_env_digest = 9; map<string, string> dependency_digests = 10; string idempotency_key = 11; }
message GetVerificationSnapshotRequest { string snapshot_id = 1; }
message RecordVerificationReceiptRequest { string snapshot_id = 1; string verifier_role = 2; VerificationReceipt.Verdict verdict = 3; string coverage_summary = 4; repeated string finding_refs = 5; string idempotency_key = 6; }
message GetVerificationReceiptRequest { string receipt_id = 1; }
message ListVerificationReceiptsRequest { string snapshot_id = 1; string workspace_id = 2; int32 page_size = 3; string page_token = 4; }
message ListVerificationReceiptsResponse { repeated VerificationReceipt receipts = 1; string next_page_token = 2; string list_revision = 3; }
message RecordOwnerGateOverrideRequest { string failed_receipt_id = 1; string scope = 2; string reason = 3; string owner_approval_ref = 4; string idempotency_key = 5; }
// Local receipt verification and optional backend for a future required GitHub status check
// ("devlore-verification-gate", not currently required by ruleset 12426847). On the normal
// protected-PR path, GitHub enforces target freshness via strict_required_status_checks_policy=true
// on quality-gate (docs/github-branch-protection.md Section 2.1).
message VerifyIntegrationGateRequest {
  string repository = 1;
  string target_ref = 2;               // e.g., "refs/heads/develop"
  string current_target_ref_oid = 3;   // Verified against receipt.target_base_commit_oid (moved base fails closed)
  string candidate_integration_commit_oid = 4; // Squash or merge commit whose parent and tree are verified
  string closing_review_receipt_id = 5;
  string owner_override_id = 6;        // Optional OwnerGateOverride citing failed closing_review_receipt_id
}
message VerifyIntegrationGateResponse { bool allowed = 1; string verified_tree_oid = 2; string failure_reason = 3; }

message EnsureEditorBackendRequest { EditorBackendSpec spec = 1; string idempotency_key = 2; }
message EnsureHostServerRequest { HostServerSpec spec = 1; string idempotency_key = 2; }
message StopScopedTargetRequest {
  string environment_id = 1;
  enum Scope { SCOPE_UNSPECIFIED = 0; VIEW = 1; EDITOR_BACKEND = 2; TURN = 3; HOST_SERVER = 4; RUNTIME = 5; ENVIRONMENT = 6; }
  Scope scope = 2;
  string target_id = 3;
  int64 expected_binding_revision = 4; // Used for VIEW and TURN
  uint64 expected_role_fencing_epoch = 5; // Used for TURN
  string expected_native_session_id = 6; // REQUIRED for TURN
  string expected_native_turn_id = 7;    // REQUIRED for TURN
  string expected_target_etag = 8;     // REQUIRED for EDITOR_BACKEND, HOST_SERVER, RUNTIME, and ENVIRONMENT
  string owner_approval_ref = 9;       // REQUIRED for ENVIRONMENT retirement (same gate as RetireEnvironment)
  string reason = 10;
  string idempotency_key = 11;
}
message MintViewAdmissionTokenRequest {
  string environment_id = 1;
  string role = 2;
  int64 expected_binding_revision = 3;
  uint64 expected_role_fencing_epoch = 4;
  string editor_backend_id = 5;
  string idempotency_key = 6;
}
message ResolveOrCreateRoleRequest {
  string environment_id = 1;
  string role = 2;
  RoleBindingSpec requested_spec = 3;
  repeated string observed_native_session_ids = 4;
  EditorViewAdmissionToken view_admission_token = 5; // REQUIRED to mint RoleAttachmentGrant when require_view_admission_token=true
  string idempotency_key = 6;
}
message ResolveOrCreateRoleResponse {
  RoleBinding binding = 1;
  string attach_native_session_id = 2;
  string working_directory = 3;
  RoleAttachmentGrant attachment_grant = 4;
  bool enforcement_degraded = 5;       // True when host AttachmentEnforcementContract is UNVERIFIED or UNSUPPORTED
  string enforcement_warning = 6;
}
message ReconcileRoleCreationRequest { string environment_id = 1; string role = 2; string operation_id = 3; repeated string observed_native_session_ids = 4; string idempotency_key = 5; }
message RecordSuccessionRequest { string environment_id = 1; string role = 2; int64 expected_binding_revision = 3; uint64 expected_role_fencing_epoch = 4; RoleBindingSpec successor_spec = 5; string owner_approval_ref = 6; string incident_summary = 7; repeated string context_gaps = 8; bool acknowledge_unverified_host_enforcement = 9; string idempotency_key = 10; }
message GetRoleBindingRequest { string environment_id = 1; string role = 2; }
message ListRoleBindingsRequest { string environment_id = 1; }
message ListRoleBindingsResponse { repeated RoleBinding bindings = 1; string list_revision = 2; }
message GetApprovalRequest { ApprovalSlotKey slot = 1; }
message ListApprovalsRequest { string environment_id = 1; string role = 2; repeated ApprovalReceipt.State states = 3; int32 page_size = 4; string page_token = 5; }
message ListApprovalsResponse { repeated ApprovalReceipt approvals = 1; string next_page_token = 2; string list_revision = 3; }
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
message UpsertPolicyRuleRequest { PolicyRule rule = 1; string expected_etag = 2; bool create_only = 3; string idempotency_key = 4; }
message DeletePolicyRuleRequest { string scope = 1; string rule_id = 2; string expected_etag = 3; string idempotency_key = 4; }
message UpsertCredentialBindingRequest { string scope = 1; CredentialBinding binding = 2; string expected_etag = 3; bool create_only = 4; string idempotency_key = 5; }
message DeleteCredentialBindingRequest { string scope = 1; string name = 2; string expected_etag = 3; string idempotency_key = 4; }
message CheckPolicyRequest { string runtime_id = 1; string target_host = 2; uint32 target_port = 3; string protocol = 4; string http_method = 5; string http_path = 6; string http_query = 7; }
message CheckPolicyResponse {
  NetworkEvent.Decision decision = 1;
  string winning_rule_id = 2;
  string winning_scope = 3;
  enum PreviewCoverage {
    PREVIEW_COVERAGE_UNSPECIFIED = 0;
    EXACT = 1;                         // Preview and pinned sbx evaluate every selector required by applicable rules
    INCOMPLETE_COVERAGE_UNSUPPORTED_RULE_FEATURE = 2; // An applicable rule uses exact/glob/query/header features not evaluated or unsupported on pinned sbx
  }
  PreviewCoverage preview_coverage = 4;
  repeated string unsupported_selectors = 5;
}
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
| `target_host`, `sandbox_name`, `portable_runtime_name`, `base_agent`, `kit`, `mixins`, `compute`, `boot_workspaces` | Boot-immutable | `UpdateRuntime` returns `FAILED_PRECONDITION` (`ImmutableFieldDetail`); while Docker documents adding an allow-only kit on a running sandbox as possible, kit `network-policy@1` deny rules require sandbox creation, and the workstation control plane treats all `kit` edits uniformly as boot-immutable (`ReplaceRuntime`) to prevent drift from pinned kit digests |

| Guest and host state category | After `sbx stop` + start | After `sbx rm` (`ReplaceRuntime`) | Durability owner and verification prerequisite |
| --- | --- | --- | --- |
| `Environment`, `RoleBinding`, `ApprovalReceipt`, `OperationReceipt`, `GitAuthorizationGrant`, `VerificationReceipt`, `OwnerGateOverride`, `TunnelNameReservation`, dual fencing epochs | Preserved | Preserved | Sandbox-host control-plane store (`workstation-cp`) |
| Acknowledged Git stages, commits, stashes, and pushes | Preserved | Preserved outside VM | Host Git Recovery Service (`git-recovery`) host-owned `.git` metadata + recovery refs (primary + additional repos); verified by `PreservationReceipt` |
| Designated permanent untracked drafts, prototypes, research, tests, findings, checkpoints (`#458`) | Preserved at write time and across stop/start | Preserved outside VM at write time (`ProtectedFileVersion` captured before overwrite/rename/delete) and re-verified under host write barrier (`QuiesceRuntime(hold_write_barrier=true)`) | `Workspace` (`durable_across_rm=true`, `ProtectedDraftPolicy`) + host-retained `ProtectedFileVersion`s + `PreservationReceipt.verified_protected_file_version_ids` / `permanent_drafts_bundle_sha256` |
| Native host conversations (`agy`, `claude`, `codex`, `opencode`) and exportable pending approvals | Preserved on VM disk | Preserved ONLY if `NativeStateContract` is `DURABLE_VERIFIED` or `EXPORTABLE` and `VerifyNativeStatePreserved` passes host-side verification under the write barrier; otherwise `ReplaceRuntime` fails closed | Per-host durability matrix below (`Agent hosts #459` / D3) + pre-pause Native State Export Adapter |
| Kit binaries (`Start-AgentSession`, `Start-CodeTunnel`, `New-CodeWorkspace`, CLIs, DevLore) | Preserved | Rebuilt from pinned OCI kit v3 digest | OCI registry + `kits/workstation` |
| VS Code tunnel registration and agent subscription sign-ins (`/home/agent/.vscode/cli`, agent config dirs; kept separate from `noblefactor-agents`) | Preserved | Lost unless mapped to scoped persistent kit volumes ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability)) | Kit persistent volume or manual re-login |
| Running processes (tunnel, VS Code Server, native agent daemons) and `StartupReadinessStatus` | Stopped; restarted on start/attach (readiness re-verified) | Stopped; recreated in replacement runtime (readiness gate re-evaluated) | Reconciler + `lifecycle@1` (`WSB-004`/`005`) + `Start-AgentSession` |

#### Per-host native durability and attachment enforcement matrix (D3 qualification)

| Native host | `NativeStateContract` status | `AttachmentEnforcementContract` (revocation + RO approvals) | Prerequisite to promote to `VERIFIED` / `DURABLE_VERIFIED` / `EXPORTABLE` |
| --- | --- | --- | --- |
| `agy` | `UNVERIFIED` | `UNVERIFIED` | Qualify native state persistence/export preserving `native_session_id` and `APPROVAL_PENDING` across `ReplaceRuntime`, AND prove revoked attachment cannot act as successor while native viewer displays human-only approvals read-only on pinned release |
| `claude` | `UNVERIFIED` | `UNVERIFIED` | Qualify `~/.claude` persistent volume or export/import preserving conversation UUID and `APPROVAL_PENDING` across `ReplaceRuntime`, AND prove mediating host driver blocks stale-epoch attachments and direct native approval decisions on pinned release |
| `codex` | `UNVERIFIED` | `UNVERIFIED` | Qualify Codex app-server thread store persistence and last-subscriber idle-unload recovery across `ReplaceRuntime`, AND prove driver enforces `RoleAttachmentGrant` revocation and read-only approval views on pinned release |
| `opencode` | `UNVERIFIED` | `UNVERIFIED` | Qualify OpenCode background service session store persistence/export across `ReplaceRuntime`, AND prove driver enforces `RoleAttachmentGrant` revocation and read-only approval views on pinned release |

### 5.3 Complete 1:1 RPC-to-REST/SSE, privilege-tier, and precondition mapping

Every mutating RPC accepts an `idempotency_key` (scoped to `(caller, method, key)` for 24 hours; identical key + differing request payload returns `INVALID_ARGUMENT`). Concurrency preconditions are specified explicitly per method. Every public RPC (70 RPCs across 7 services) has an exact HTTP/2 REST or SSE projection:

| Service | RPC | HTTP/2 REST or SSE projection | Allowed caller tier | Precondition class |
| --- | --- | --- | --- | --- |
| `EnvironmentService` | `CreateEnvironment` | `POST /v1/environments` | `OPERATOR_HUMAN` | Create-only (`idempotency_key`) |
| `EnvironmentService` | `GetEnvironment` | `GET /v1/environments/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only |
| `EnvironmentService` | `ListEnvironments` | `GET /v1/environments` | `OPERATOR_HUMAN` | Read-only (`list_revision`) |
| `EnvironmentService` | `UpdateEnvironment` | `PATCH /v1/environments/{id}` | `OPERATOR_HUMAN` | Conditional (`etag`) |
| `EnvironmentService` | `RetireEnvironment` | `POST /v1/environments/{id}:retire` | `OPERATOR_HUMAN` | Conditional (`etag` + `owner_approval_ref`) |
| `EnvironmentService` | `WatchEnvironments` | `GET /v1/environments:watch` (SSE) | `OPERATOR_HUMAN` | Stream (`Last-Event-ID`) |
| `RuntimeService` | `CreateRuntime` | `POST /v1/runtimes` | `OPERATOR_HUMAN` | Create-only (`idempotency_key`) |
| `RuntimeService` | `GetRuntime` | `GET /v1/runtimes/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own runtime) | Read-only |
| `RuntimeService` | `ListRuntimes` | `GET /v1/runtimes` | `OPERATOR_HUMAN` | Read-only (`list_revision`) |
| `RuntimeService` | `UpdateRuntime` | `PATCH /v1/runtimes/{id}` | `OPERATOR_HUMAN` | Conditional (`etag`) |
| `RuntimeService` | `QuiesceRuntime` | `POST /v1/runtimes/{id}:quiesce` | `OPERATOR_HUMAN` | Conditional (`etag`; establishes host write barrier) |
| `RuntimeService` | `ResumeQuiescedRuntime` | `POST /v1/runtimes/{id}:resume` | `OPERATOR_HUMAN` only | Conditional (`etag` + `expected_inventory_revision`; releases barrier and permanently invalidates old inventory/approval) |
| `RuntimeService` | `VerifyNativeStatePreserved` | `POST /v1/runtimes/{id}:verify-native-state` | `OPERATOR_HUMAN` | Conditional (`expected_inventory_revision` under write barrier) |
| `RuntimeService` | `ReplaceRuntime` | `POST /v1/runtimes/{id}:replace` | `OPERATOR_HUMAN` | Conditional (`expected_inventory_revision` + digest + write barrier) |
| `RuntimeService` | `DeleteRuntime` | `DELETE /v1/runtimes/{id}` | `OPERATOR_HUMAN` | Conditional (`expected_inventory_revision` + digest + write barrier) |
| `RuntimeService` | `WatchRuntimes` | `GET /v1/runtimes:watch` (SSE) | `OPERATOR_HUMAN` | Stream (`Last-Event-ID`) |
| `WorkspaceService` | `CreateWorkspace` | `POST /v1/workspaces` | `OPERATOR_HUMAN` | Create-only (`idempotency_key`) |
| `WorkspaceService` | `GetWorkspace` | `GET /v1/workspaces/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Read-only |
| `WorkspaceService` | `ListWorkspaces` | `GET /v1/workspaces` | `OPERATOR_HUMAN` | Read-only (`list_revision`) |
| `WorkspaceService` | `AttachWorkspace` | `POST /v1/workspaces/{id}:attach` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `WorkspaceService` | `SyncWorkspace` | `POST /v1/workspaces/{id}:sync` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `WorkspaceService` | `InspectDirtyState` | `GET /v1/workspaces/{id}:dirty-state` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Read-only |
| `WorkspaceService` | `ExportDiff` | `POST /v1/workspaces/{id}:export-diff` | `OPERATOR_HUMAN` | Read-only (artifact export) |
| `WorkspaceService` | `DetachWorkspace` | `POST /v1/workspaces/{id}:detach` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `WorkspaceService` | `DeleteWorkspace` | `DELETE /v1/workspaces/{id}` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `WorkspaceService` | `WatchWorkspaces` | `GET /v1/workspaces:watch` (SSE) | `OPERATOR_HUMAN` | Stream (`Last-Event-ID`) |
| `WorkspaceService` | `GrantGitAuthorization` | `POST /v1/git-grants` | `OPERATOR_HUMAN` | Create-only (`idempotency_key`; binds candidate when `one_shot=true`) |
| `WorkspaceService` | `RevokeGitAuthorizationGrant` | `POST /v1/git-grants/{gid}:revoke` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `WorkspaceService` | `ListGitAuthorizationGrants` | `GET /v1/git-grants` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only (`list_revision`) |
| `WorkspaceService` | `GitStage` | `POST /v1/workspaces/{id}/git:stage` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Explicitly unconditional (serialized by host worktree lock; no grant or pre-commit receipt required) |
| `WorkspaceService` | `GitCommit` | `POST /v1/workspaces/{id}/git:commit` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached, grant-checked) | Conditional (atomic HEAD + staged tree + passing receipt or `owner_override_id` + grant; `amend=true` additionally binds `expected_head_oid` and retains prior HEAD on host) |
| `WorkspaceService` | `GitStash` | `POST /v1/workspaces/{id}/git:stash` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Conditional for `APPLY`/`POP`/`DROP` (`target_stash_id` + `expected_stash_oid` CAS under host worktree lock) and `CLEAR` (top-stash `expected_stash_oid` CAS under host worktree lock, retaining immutable host recovery points); unconditional for `PUSH`/`LIST` (no grant or pre-commit receipt required) |
| `WorkspaceService` | `GitPush` | `POST /v1/workspaces/{id}/git:push` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached, grant-checked) | Conditional (topic branch: `expected_old_oid` + active grant; no closing PR review receipt or live Owner device required once authorized) |
| `WorkspaceService` | `ListRecoveryPoints` | `GET /v1/workspaces/{id}/recovery-points` | `OPERATOR_HUMAN` | Read-only (`list_revision`) |
| `WorkspaceService` | `RestoreRecoveryPoint` | `POST /v1/workspaces/{id}/recovery-points/{pid}:restore` | `OPERATOR_HUMAN` | Explicitly unconditional (restores into new ref/worktree) |
| `WorkspaceService` | `ListProtectedFileVersions` | `GET /v1/workspaces/{id}/protected-files` | `OPERATOR_HUMAN` | Read-only (`list_revision`) |
| `WorkspaceService` | `RestoreProtectedFileVersion` | `POST /v1/workspaces/{id}/protected-files/{vid}:restore` | `OPERATOR_HUMAN` | Explicitly unconditional (restores exact host-preserved bytes into target path) |
| `WorkspaceService` | `PurgeProtectedFileVersions` | `POST /v1/workspaces/{id}/protected-files:purge` | `OPERATOR_HUMAN` only | Conditional (`owner_approval_ref` + enumerated `version_ids`; never callable from guest) |
| `VerificationService` | `CreateVerificationSnapshot` | `POST /v1/verification/snapshots` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (attached) | Create-only (`idempotency_key`) |
| `VerificationService` | `GetVerificationSnapshot` | `GET /v1/verification/snapshots/{sid}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME`, `HOST_ISOLATED_VERIFIER` | Read-only |
| `VerificationService` | `RecordVerificationReceipt` | `POST /v1/verification/receipts` | `HOST_ISOLATED_VERIFIER` (binding), `GUEST_RUNTIME` (advisory), `OPERATOR_HUMAN` | Create-only (`idempotency_key`; immutable verdict) |
| `VerificationService` | `GetVerificationReceipt` | `GET /v1/verification/receipts/{rid}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME`, `HOST_ISOLATED_VERIFIER` | Read-only |
| `VerificationService` | `ListVerificationReceipts` | `GET /v1/verification/receipts` | `OPERATOR_HUMAN`, `HOST_ISOLATED_VERIFIER` | Read-only (`list_revision`) |
| `VerificationService` | `RecordOwnerGateOverride` | `POST /v1/verification/receipts/{rid}:override` | `OPERATOR_HUMAN` only | Create-only (`idempotency_key`; cites preserved failed `rid`) |
| `VerificationService` | `VerifyIntegrationGate` | `POST /v1/verification/integration:verify` | `OPERATOR_HUMAN`, `SERVICE_INTERNAL` | Conditional (local receipt/tree verifier or future required `devlore-verification-gate` GitHub check; GitHub ruleset `12426847` enforces target freshness on normal merges) |
| `RoleBindingService` | `EnsureEditorBackend` | `POST /v1/environments/{id}/editors:ensure` | `OPERATOR_HUMAN` | Idempotent-Ensure (atomic relay-bound `TunnelNameReservation`) |
| `RoleBindingService` | `EnsureHostServer` | `POST /v1/environments/{id}/hosts/{host}:ensure` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Idempotent-Ensure (per-host lock) |
| `RoleBindingService` | `StopScopedTarget` | `POST /v1/environments/{id}:stop-target` | `OPERATOR_HUMAN` (all); `GUEST_RUNTIME` (`VIEW` and `TURN` only) | Conditional (`expected_binding_revision` / `expected_native_session_id` + `expected_native_turn_id` for `TURN`; `expected_target_etag` for `EDITOR_BACKEND`/`HOST_SERVER`/`RUNTIME`/`ENVIRONMENT`; `owner_approval_ref` for `ENVIRONMENT`) |
| `RoleBindingService` | `MintViewAdmissionToken` | `POST /v1/environments/{id}/roles/{role}:mint-admission` | `OPERATOR_HUMAN` only | Conditional (`expected_binding_revision` + `expected_role_fencing_epoch`) |
| `RoleBindingService` | `ResolveOrCreateRole` | `POST /v1/environments/{id}/roles/{role}:resolve` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env; `view_admission_token` required for gated/successor grant issuance) | Idempotent-Ensure (per-role lock; fail-closed I2) |
| `RoleBindingService` | `ReconcileRoleCreation` | `POST /v1/environments/{id}/roles/{role}:reconcile` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Conditional (`operation_id` in `CREATION_PENDING`) |
| `RoleBindingService` | `RecordSuccession` | `POST /v1/environments/{id}/roles/{role}:succeed` | `OPERATOR_HUMAN` | Conditional (`expected_binding_revision` + `expected_role_fencing_epoch` + `owner_approval_ref`) |
| `RoleBindingService` | `GetRoleBinding` | `GET /v1/environments/{id}/roles/{role}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only |
| `RoleBindingService` | `ListRoleBindings` | `GET /v1/environments/{id}/roles` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only (`list_revision`) |
| `RoleBindingService` | `WatchRoleBindings` | `GET /v1/environments/{id}/roles:watch` (SSE) | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Stream (`Last-Event-ID`) |
| `RoleBindingService` | `GetApproval` | `GET /v1/environments/{id}/roles/{role}/approvals/{req_id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only (returns full `canonical_action_payload` / `immutable_scope_artifact_ref`) |
| `RoleBindingService` | `ListApprovals` | `GET /v1/environments/{id}/approvals` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Read-only (`list_revision`; full action/scope payload for post-compaction recovery) |
| `RoleBindingService` | `ResolveApproval` | `POST /v1/environments/{id}/roles/{role}/approvals/{req_id}:resolve` | `OPERATOR_HUMAN` only | Conditional (single slot lock + `expected_role_fencing_epoch` + `presented_scope_hash`) |
| `RoleBindingService` | `WatchApprovals` | `GET /v1/environments/{id}/approvals:watch` (SSE) | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own env) | Stream (`Last-Event-ID`; re-list via `ListApprovals` on `RESET`) |
| `PolicyService` | `GetEffectivePolicy` | `GET /v1/policy/effective` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own runtime) | Read-only |
| `PolicyService` | `UpsertPolicyRule` | `PUT /v1/policy/rules/{scope}/{id}` | `OPERATOR_HUMAN` | Conditional (`expected_etag` for updates, or `create_only=true` for inserts) |
| `PolicyService` | `DeletePolicyRule` | `DELETE /v1/policy/rules/{scope}/{id}` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `PolicyService` | `UpsertCredentialBinding` | `PUT /v1/policy/credentials/{scope}/{name}` | `OPERATOR_HUMAN` | Conditional (`expected_etag` for updates, or `create_only=true` for inserts) |
| `PolicyService` | `DeleteCredentialBinding` | `DELETE /v1/policy/credentials/{scope}/{name}` | `OPERATOR_HUMAN` | Conditional (`expected_etag`) |
| `PolicyService` | `CheckPolicy` | `POST /v1/policy:check` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own runtime) | Read-only (seven-level preview + exact/incomplete `preview_coverage`) |
| `PolicyService` | `StreamNetworkEvents` | `GET /v1/policy/events` (SSE) | `OPERATOR_HUMAN` | Stream (`Last-Event-ID`) |
| `OperationsService` | `GetOperation` | `GET /v1/operations/{id}` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own op) | Read-only |
| `OperationsService` | `WaitOperation` | `POST /v1/operations/{id}:wait` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` (own op) | Read-only (long poll) |
| `OperationsService` | `ListOperations` | `GET /v1/operations` | `OPERATOR_HUMAN` | Read-only (`list_revision`) |
| `OperationsService` | `CancelOperation` | `POST /v1/operations/{id}:cancel` | `OPERATOR_HUMAN` | Explicitly unconditional (best-effort cancel; never hides `UNKNOWN` side effects) |

**Internal reconciler helpers vs. public triggers:** Internal helpers are never exposed as raw RPCs—inventory matching (`chooseSession` logic inside `workstation-cp`), host-proxy rule compilation, idle-timeout reaper ticks, and archive spool flushes run inside the core reconciler and are triggered asynchronously by timers/watchers or synchronously by public RPCs (`ResolveOrCreateRole`, `ReconcileRoleCreation`, `UpdateRuntime`, `StopScopedTarget`).

**Dual-facade trace examples:**

- **Lost creation reply recovery:** `ResolveOrCreateRole` returns `FAILED_PRECONDITION` (`RecoveryBlockedDetail{operation_id: "op-91"}`) because the prior creation reply dropped after writing `CREATION_PENDING`. An operator or guest launcher resolves it identically via gRPC `RoleBindingService.ReconcileRoleCreation(env, developer, "op-91", observed_ids)` or REST `POST /v1/environments/{id}/roles/developer:reconcile`. Both paths enter the exact same Go core lock and transition the binding from `CREATION_PENDING` to `BOUND` once inventory confirms the unique assignment marker.
- **Turn-exact single-turn stop and guarded retirement:** Stopping turn `turn-A` executes identically via gRPC `RoleBindingService.StopScopedTarget(scope=TURN, target_id="developer", expected_binding_revision=4, expected_role_fencing_epoch=2, expected_native_session_id="sess-9", expected_native_turn_id="turn-A")` or REST `POST /v1/environments/{id}:stop-target`; if `turn-A` already ended and `turn-B` is running, both facades return `ABORTED` (`TurnObsoleteDetail`) and leave `turn-B` uninterrupted. Calling `StopScopedTarget(scope=ENVIRONMENT)` via either facade requires matching `expected_target_etag` and `owner_approval_ref` (same gate as `RetireEnvironment`), rejecting a stale `expected_target_etag` with `ABORTED` and a missing approval with `FAILED_PRECONDITION`.

#### Error semantics (AIP-193 aligned with DevLore Broker)

Errors carry structured `google.rpc.Status` details in gRPC trailers and an equivalent JSON error envelope on REST so callers never parse free-text error strings:

| gRPC code | HTTP status | When returned | Typed detail payload |
| --- | --- | --- | --- |
| `INVALID_ARGUMENT` | 400 | Invalid schedule key, invalid SBX or `> 20`-char tunnel name, missing `expected_native_turn_id` on `StopScopedTarget(TURN)`, missing `expected_head_oid` on `GitCommit(amend=true)`, missing `target_stash_id` on `GitStash(APPLY\|POP\|DROP)` or missing `expected_stash_oid` on `GitStash(APPLY\|POP\|DROP\|CLEAR)`, missing pinned candidate on `one_shot=true` `GitAuthorizationGrant`, shell string instead of argv, or `idempotency_key` reused with a different request fingerprint | `BadRequest` |
| `FAILED_PRECONDITION` | 400 | Ineligible workspace mode for `PROTECTED_SCHEDULE_WORK`, missing host write barrier (`host_write_barrier_held=false`) or `PreservationReceipt`, unpreserved dirty state/drafts or blocking approvals or unknown Git ops on teardown, patching boot-immutable fields (`kit`, `compute`, `boot_workspaces`), unverified/ephemeral/unfenced native host durability or post-export stale generation mismatch (`host_observed_post_pause_generation != exported_store_generation`) on `ReplaceRuntime`, missing `owner_approval_ref` on `StopScopedTarget(ENVIRONMENT)` / `RetireEnvironment` / `PurgeProtectedFileVersions`, changed `presented_scope_hash` on `ResolveApproval`, failing/inconclusive/stale/mismatched `VerificationReceipt` or moved target base in `VerifyIntegrationGate`, missing fencing before succession, or interrupted role creation blocking duplicate creation | `UnenforceableGitBoundaryDetail`, `WriteBarrierRequiredDetail`, `DirtyWorkspaceDetail`, `PreservationRequiredDetail`, `ImmutableFieldDetail`, `NativeStatePreservationDetail`, `RuntimeInventoryBlockedDetail`, `ApprovalScopeMismatchDetail`, `VerificationGateFailedDetail`, `StaleVerificationReceiptDetail`, `RecoveryBlockedDetail`, `FencingRequiredDetail` |
| `PERMISSION_DENIED` | 403 | Guest runtime calling `OPERATOR_HUMAN` RPCs (`ResolveApproval`, `RecordSuccession`, `MintViewAdmissionToken`, `GrantGitAuthorization`, `RecordOwnerGateOverride`, `VerifyIntegrationGate`, `ResumeQuiescedRuntime`, `PurgeProtectedFileVersions`, policy writes, VM destruction), `ResolveOrCreateRole` missing valid `EditorViewAdmissionToken` for a successor/gated role, `GitCommit`/`GitPush` lacking a matching scoped `GitAuthorizationGrant` (or spending a one-shot grant on a different source/candidate), shared-guest caller attempting `HOST_ISOLATED_VERIFIER` receipt, or egress blocked by `global DENY` / `kit DENY` | `AuthorityRequiredDetail`, `AdmissionTokenRequiredDetail`, `GitGrantDeniedDetail`, `PolicyDeniedDetail` |
| `NOT_FOUND` | 404 | Unknown environment, runtime, workspace, grant, active stash ID, recovery point, protected file version, snapshot, receipt, override, role binding, approval slot, or operation ID | `ResourceInfo` |
| `ALREADY_EXISTS` | 409 | Active resource already owns `id` without matching `idempotency_key`, `create_only=true` rule/credential already exists, or relay-bound `TunnelNameReservation` collision cannot be committed | `ResourceInfo`, `TunnelNameCollisionDetail` |
| `ABORTED` | 409 | `etag`, `expected_etag`, `expected_target_etag`, `expected_head_oid` (on `GitCommit(amend=true)`), `expected_stash_oid` (on `GitStash(APPLY\|POP\|DROP\|CLEAR)`), `expected_binding_revision`, `expected_inventory_revision` (including a revision permanently revoked by `ResumeQuiescedRuntime`, returning `StaleInventoryDetail`), `runtime_fencing_epoch`, `role_fencing_epoch`, or `expected_native_turn_id` (`TurnObsoleteDetail`) mismatch or fenced authority | `ConcurrencyConflictDetail`, `StaleInventoryDetail`, `TurnObsoleteDetail` |
| `RESOURCE_EXHAUSTED` | 429 | Host hypervisor CPU, RAM, disk, recovery-store quota, or VM-count budget exhausted (prevents acknowledging uncaptured Git writes or overwriting/deleting protected permanent drafts) | `QuotaFailure` |
| `UNAVAILABLE` | 503 | `sandboxd` restarting, `git-recovery` draining, sandbox host unreachable, or native host server unreachable (never treated as proof of absence) | `RetryInfo` |

### 5.4 Wire protocol, collection watch replay, and DevLore broker alignment

The workstation control plane reuses DevLore Broker's listener model from [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md) while separating collection-watch cursors from per-run console streams:

- **One transport-agnostic Go core, two facades on one HTTP/2 listener:** All state transitions, locking, dual fencing, approval slots, grant checks, and reconciliation execute in an in-process Go core on the sandbox host. On Hop 1 (local `h2c` over Unix domain socket or Windows named pipe), the HTTP/2 listener demultiplexes gRPC (`Content-Type: application/grpc`) and REST/JSON + SSE over the exact same core.
- **Transaction-safe collection watch replay (`store_revision` + `event_ordinal`) with full `List*` recovery:** Collection watches (`WatchEnvironments`, `WatchRuntimes`, `WatchWorkspaces`, `WatchRoleBindings`, `WatchApprovals`) assign a single strictly monotonic 64-bit `store_revision` per committed atomic store transaction paired with a 1-based `event_ordinal` for each mutated resource within that transaction. Every collection—including approvals via **`ListApprovals`**—exposes a matching `List*Response.list_revision = "<collection>:<store_revision>:max"` snapshot watermark. When a single transaction emits `(R, 1)` and `(R, 2)` and a client disconnects after `(R, 1)`, reconnecting with `resume_token = "<collection>:R:1"` delivers `(R, 2)` without loss. When watch history compacts while an operator is offline, `RESET` directs the client to call `ListApprovals` (retrieving not only the pending request's `expected_scope_hash` and `action_summary` but also its exact **`canonical_action_payload`** and/or retrievable **`immutable_scope_artifact_ref`** bound to `expected_scope_hash` so two targets sharing the same short summary remain completely distinguishable) and resume `WatchApprovals` from `list_revision`.
- **Console, events, and results stay orthogonal:** Long-running SBX or DevLore subgraphs stream stderr narration and stdout results on DevLore's per-run console stream (`GET /v1/runs/{id}/console`, keyed by per-run `seq`), while operational events, spans, and egress audit records emit natively to OTLP ([Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md)).
- **Why direct `AttachPty` is excluded:** Because WORKSTATION-001 routes interactive terminals through `EditorBackend` inside SBX and DevLore keeps stdout/stderr separate, the control plane exposes no `AttachPty` RPC. Programmatic commands use structured argv execution (`6.3-command-execution.md`), never shell strings.

### 5.5 Steady-state DevLore lifecycle interface (D6) for environments and shared services

In steady state, DevLore owns lifecycle execution for **both** per-schedule environments and the shared engineering services outside schedule sandboxes ([D6](../agentic-developer-workstation.decisions.md#d6), [Resource Management](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/4-resource-management.md)). Per DevLore's pinned `service` provider ([`pkg/op/provider/service/resource.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/provider/service/resource.go#L233-L250), [`pkg/op/resource.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/resource.go#L508), and [`product_type_test.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/provider/service/product_type_test.go#L33-L43)), callers pass the bare OS service name (for example, `"workstation-cp"`) to `service.NewResource`, and the provider generates the canonical resource URI with prefix and interface product-type fragment (`tag:devlore.noblefactor.com,2026-01-01:svc:<name>#github.com/NobleFactor/devlore-cli/pkg/op/provider/service.Resource`). Workstation shared services therefore map cleanly onto DevLore's actual three-part execution boundary:

1. **Target host placement (`plan.logon`):** The sandbox host (`<host>` + operator account) is the target of DevLore's `plan.logon` execution leg.
2. **Native OS service unit (`service.Resource`):** Every host daemon passes its bare OS service name (`"workstation-cp"`, `"git-recovery"`, `"evidence-archive"`, `"otel-collector"`, `"access-router"`) to DevLore's `service` provider (`service.NewResource`), letting the provider construct the canonical URI rather than hand-crafting partial `tag:` strings.
3. **Staged upgrade and writable post-swap rollback orchestration (proposed workstation-service provider adapter / lifecycle graph):** A proposed **DevLore workstation-service lifecycle graph/adapter** (explicit dependency owned jointly by `NobleFactor/devlore-cli` + A4 `#520`) wraps `service.Resource` with `PreFlight`, immutable read-only backup `Snapshot`, atomic symlink `Cutover`, `HealthCheck`, and post-swap `Rollback` cloning a fresh **writable** restoration slot from the retained immutable snapshot.

| Workstation component | Target execution host (`plan.logon`) | DevLore `service.Resource` bare service name | Proposed DevLore provider / graph dependency and owner |
| --- | --- | --- | --- |
| Schedule environments and sandboxes | Sandbox host (`<host>`) | N/A (proposed `sbx` provider: `workstation://env/...`, `sbx://runtime/...`, `workstation://workspace/...`, `sbx://policy/...`) | Proposed `sbx` provider in `NobleFactor/devlore-cli` + A1 (`#517`) / A2 (`#518`) |
| Workstation Control-Plane Service | Sandbox host (`<host>`) | `"workstation-cp"` | Proposed workstation-service upgrade graph (`NobleFactor/devlore-cli` + A1 `#517` / A4 `#520`) |
| Host Git Recovery Service & Trusted Publisher | Sandbox host (`<host>`) | `"git-recovery"` | Proposed workstation-service upgrade graph + independent recovery-store lifetime (A2 `#518` + `#458` + DevLore) |
| Shared Evidence Archive | Archive host / sandbox host | `"evidence-archive"` | Archive operations (`#490`, `#496`) + A4 (`#520`) + DevLore graph |
| OpenTelemetry Collector | Telemetry host / sandbox host | `"otel-collector"` | A4 (`#520`) + DevLore broker owner |
| Authenticated Access Router | Sandbox host / access host | `"access-router"` | A4 (`#520`) + A1 (`#517`) under D2 / `WCP-007` |

#### Walkthrough — failed upgrade and writable post-swap rollback of `"workstation-cp"` through DevLore

1. Operator invokes a DevLore `plan.logon` graph targeting `<sandbox_host>` running the proposed workstation-service upgrade workflow over native `service.NewResource(env, "", "workstation-cp")` (bare service name `"workstation-cp"`, from which DevLore emits canonical URI `tag:devlore.noblefactor.com,2026-01-01:svc:workstation-cp#github.com/NobleFactor/devlore-cli/pkg/op/provider/service.Resource`) from release `vN` to `vN+1` while a schedule microVM is running mid-turn.
2. `PreFlight` and `Snapshot` quiesce new control-plane mutations (in-guest agent processes and VS Code tunnels keep running undisturbed; any guest Git write returns `UNAVAILABLE` fail-closed rather than acknowledging an uncaptured write), stop `"workstation-cp"` (`vN`) cleanly, record `OperationReceipt(PENDING)` in DevLore's trace log, and copy the quiescent store (`store_revision = R`) into a permanently read-only immutable backup snapshot `snapshots/store_vN_revR` (`chmod -R a-w` / read-only filesystem snapshot verified by SHA-256 manifest) before modifying any live slot.
3. `Cutover` clones `snapshots/store_vN_revR` into a fresh **writable** sibling directory `store_vN+1`, runs schema migration against `store_vN+1`, atomically swaps the `current` symlink (`rename(2)`) to `store_vN+1`, updates the binary symlink to `vN+1`, and starts `"workstation-cp"` (`vN+1`).
4. `HealthCheck` detects a post-swap readiness failure (listening socket, schema checksum, or guest `workstation-gateway` probe fails before timeout).
5. DevLore automatically runs the graph's compensating **post-swap `Rollback`**: it stops `"workstation-cp"` (`vN+1`), clones a fresh **writable** restoration slot `store_vN_rollback_<op_id>` (with normal owner-writable permissions `0700`/`0600`) from the intact read-only immutable `snapshots/store_vN_revR` (leaving `snapshots/store_vN_revR` permanently sealed read-only as audit evidence), verifies the cloned slot's checksum matches `store_revision = R`, atomically swaps the `current` symlink from `store_vN+1` → writable `store_vN_rollback_<op_id>`, moves failed `store_vN+1` into a diagnostic quarantine path, restores the binary symlink to pinned `vN`, starts `"workstation-cp"` (`vN`), verifies checksum continuity across `Environment`, `RoleBinding`, `ApprovalReceipt`, `GitAuthorizationGrant`, `GitRecoveryPoint`, `ProtectedFileVersion`, `VerificationReceipt`, and `OwnerGateOverride` without incrementing `runtime_fencing_epoch` or `role_fencing_epoch`, and confirms one live durable write (`store_revision = R + 1`) succeeds on the restored writable store.
6. Running sandboxes reconnect over `workstation-gateway` and resume normal read/write operations; DevLore records a `FAILED` upgrade receipt with `rolled_back = true` and emits structured failure spans via OTLP.

## 6. Runtime and development workflow

### 6.1 Startup, naming handoff, readiness gate, and attachment (I1, I2, and eight startup combinations)

Opening a role from an editor follows [I1](../agentic-developer-workstation.md#i1-prepare-the-environment-and-editor) and [I2](../agentic-developer-workstation.md#i2-create-or-resume-a-role-including-concurrent-opens) against `workstation-cp` on the sandbox host, with explicit handoffs between the host run command and the sandbox kit's concurrent Docker `lifecycle@1` startup (`WSB-001`, `WSB-004`, `WSB-005`):

1. **Prepare environment, runtime name, and editor backend handoff (I1):** An `OPERATOR_HUMAN` caller invokes `CreateEnvironment`, `CreateRuntime`, and `EnsureEditorBackend`:
   - **Sandbox runtime name (`WSB-001` / `WCP-005`):** For local sandboxes, `SandboxRuntimeSpec.sandbox_name` defaults to the Owner's preferred dotted `<account>.<repo>.<schedule>` name (for example, `NobleFactor.noblefactor-engprod.551`, 2–63 chars); whenever targeting `sbx --cloud`, `workstation-cp` generates and passes the hyphen-only `portable_runtime_name` (2–63 lowercase ASCII letters/digits/hyphens, no periods, never `default`).
   - **Editor backend handoff (`EnsureEditorBackend`):** The run command supplies `EditorBackendSpec` carrying `(environment_id, runtime_id, provider, provider_account_id, host_name, backend_id, is_default_shared_backend)`—using `backend_id = "d0"` with `is_default_shared_backend = true` for one default multi-device shared backend, or distinct `backend_id`s (`"d1"`, `"i1"`, ...) with `is_default_shared_backend = false` for additional independent per-device backends (`WSB-001` / `WSB-007`). Sandbox-host `workstation-cp` looks up `Environment`, derives `environment_identity_key = non_empty(schedule_key, epic_or_feature_key, environment.meta.uid)` on the host, generates the `<= 20`-char `EditorBackendSpec.instance_name` (dynamically shortening the deterministic hash suffix when 4-digit schedule numbers `#1000+` widen the prefix so total length never exceeds 20 ASCII characters), reconciles both local reservations and the relay namespace under `provider_account_id` (refusing to adopt an inactive same-name tunnel with a different `relay_tunnel_id`), atomically commits `TunnelNameReservation` binding `relay_tunnel_id` and `environment_identity_key`, and returns the authoritative `instance_name` to the run command and `Start-CodeTunnel`.
   - **Schedule sandbox launch environment.** On creation and restart, `workstation-cp` passes the gateway address, the token issued to that VM, the schedule key, the reserved tunnel name and `TMPDIR`. It derives the absolute guest path `/home/agent/Workspace/<github-account>/scratch` from the schedule key and ensures that `agent` can write there before starting the editor, role sessions or concurrent kit hooks. Each agent host that supplies its own session environment sets the same value when it starts or resumes a role. [Sandbox start-up](2-sandbox.md#61-start-up) specifies how the launch paths receive it, and [scenario Q1](2-sandbox.md#10-quality-requirements) verifies them.
   - **Workspace attachment and concurrent `lifecycle@1` readiness gate (`WSB-004` / `WSB-005`):** `workstation-cp` attaches the primary and additional `HOST_MANAGED_WORKTREE` workspaces and starts the VM. Because Docker runs `lifecycle@1` startup hooks (`writ deploy` base layer, `star`/`writ`/`devlore` tool updates, VS Code extensions, `git` shim + `git.path` setup, and `Start-CodeTunnel`) concurrently alongside agent launch, protected schedule work MUST wait until `SandboxRuntimeStatus.startup_readiness.ready_for_protected_work == true` (recording effective `base_layer_commit_oid`, `devlore_version`, `sbx_version`, `startup_log_ref`, or `failed_step` on failure) rather than assuming synchronous boot completion.
2. **Ensure native host server (serialized per `(environment_id, host_name)`):** Once `startup_readiness.ready_for_protected_work == true`, when an editor profile opens (whether from desktop or from an iPad while the laptop sleeps), guest `Start-AgentSession` reaches `workstation-cp` over `workstation-gateway` (`Hop 2g`) and calls `EnsureHostServer` under the host-side per-host lock across all eight `(Editor, Daemon, Binding)` startup combinations ([agentic-developer-workstation.md §6.3](../agentic-developer-workstation.md#eight-stable-startup-combinations)).
3. **Resolve or create role binding and issue `RoleAttachmentGrant` (serialized per `(environment_id, role)`):** Guest `Start-AgentSession` calls `ResolveOrCreateRole` with live inventory and (when `require_view_admission_token = true`, including every post-succession role) a fresh `EditorViewAdmissionToken` minted outside guest reach by `OPERATOR_HUMAN` / `access-router`:
   - If `RoleBindingStatus.state == NEVER_CREATED` and inventory has zero matching sessions, `workstation-cp` writes `OperationReceipt(PENDING)` and transitions `RoleBinding` to `CREATION_PENDING` **before** authorizing native session creation with the approved initialization prompt. After native confirmation and inventory readback, it commits `BOUND` at `binding_revision + 1` and returns a signed `RoleAttachmentGrant` (with `enforcement_degraded` set honestly if the host's `AttachmentEnforcementContract` is `UNVERIFIED` or `UNSUPPORTED`).
   - If `RoleBindingStatus.state == BOUND`, it verifies the recorded `native_session_id` exists in inventory and validates `EditorViewAdmissionToken` when required (rejecting shared-guest-only attempts to mint a fresh grant for a successor role with `PERMISSION_DENIED: AdmissionTokenRequiredDetail`) before returning attach coordinates and `RoleAttachmentGrant`.
   - If `RoleBindingStatus.state == CREATION_PENDING`, or inventory disagrees with the saved binding, it **fails closed** (`FAILED_PRECONDITION` / `RecoveryBlockedDetail`) and requires `ReconcileRoleCreation` rather than creating a duplicate conversation.

### 6.2 Views, work, and single-slot cross-view approvals (I3 and I4)

- **Multi-device views (I3):** One default shared `EditorBackend` (`backend_id = "d0"`, `is_default_shared_backend = true`) may serve multiple devices when desired, while independent desktop VS Code and iPad browser sessions connect to dedicated `EditorBackend` instances (`backend_id = "d1"`, `"i1"`, `is_default_shared_backend = false`) inside the same `SandboxRuntime`, each with its own host-reserved relay-bound `<= 20`-char tunnel name (`WCP-005`). Each terminal presents its signed `RoleAttachmentGrant` to the mediating host driver. Closing one terminal decrements `active_views` without disturbing sibling views or native execution.
- **Single-slot approval coordination and full-scope recovery (I4):** When a native host raises a pending approval, the mediating host driver intercepts it and registers **one** `ApprovalReceipt` decision slot in `workstation-cp` keyed strictly by `(environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)` — **without `scope_hash` in the lock key** — storing `expected_scope_hash`, `canonical_action_payload` (exact command/tool/argv/targets), and (for oversized payloads) `immutable_scope_artifact_ref`. Native viewers display the prompt read-only where `AttachmentEnforcementContract` is verified. Operators discover pending approvals via `WatchApprovals` or after compaction via **`ListApprovals`**, inspecting the exact `canonical_action_payload` (distinguishing two plausible targets even when `action_summary` is identical!) before answering strictly via `OPERATOR_HUMAN` authority (`ResolveApproval` rejects `GUEST_RUNTIME` with `PERMISSION_DENIED`). Inside the single slot lock, `workstation-cp` verifies `presented_scope_hash == expected_scope_hash` (`ApprovalScopeMismatchDetail` on mismatch) and `expected_role_fencing_epoch == role_fencing_epoch` (`ABORTED` if superseded), persists `ApprovalReceipt(SUBMITTING)` before forwarding to the host driver, retains `UNKNOWN` on lost native reply until readback settles it, and returns the single recorded verdict (`already_resolved=true`) or shared `SUBMITTING`/`UNKNOWN` state to any competing view.

```mermaid
sequenceDiagram
    participant ViewA as Human View A (Desktop Operator)
    participant ViewB as Human View B (iPad via access-router)
    participant CP as workstation-cp (Single Approval Slot Lock)
    participant Driver as Mediating Host Driver
    participant Host as Native Host Server

    Host-->>Driver: Raise native pending approval Q (scope=H1, full payload P1)
    Driver->>CP: Register single slot Q with expected_scope_hash=H1 + canonical_action_payload=P1
    CP-->>ViewA: WatchApprovals: Q PENDING (scope=H1, payload=P1)
    CP-->>ViewB: WatchApprovals / ListApprovals: Q PENDING (scope=H1, payload=P1)
    par Concurrent conflicting answers with different idempotency keys
        ViewA->>CP: ResolveApproval(slot=Q, scope=H1, APPROVED, key=A1, OPERATOR_HUMAN)
        ViewB->>CP: ResolveApproval(slot=Q, scope=H1, DENIED, key=B2, OPERATOR_HUMAN)
    end
    CP->>CP: Verify OPERATOR_HUMAN auth on both; acquire SINGLE lock on slot Q (no scope_hash in key)
    CP->>CP: Validate presented_scope_hash == H1; persist ApprovalReceipt(SUBMITTING, APPROVED)
    CP->>Driver: Forward APPROVED for Q
    Driver->>Host: Deliver APPROVED for Q
    alt Native reply lost
        CP->>CP: Persist ApprovalReceipt(UNKNOWN); release lock
        CP-->>ViewA: ApprovalReceipt(UNKNOWN)
        CP-->>ViewB: ApprovalReceipt(UNKNOWN) — no second forward
        CP->>Driver: Reconcile native readback for Q
        Driver-->>CP: Q resolved as APPROVED
        CP->>CP: Commit ApprovalReceipt(RESOLVED, APPROVED)
        CP-->>ViewA: WatchApprovals: Q RESOLVED (APPROVED)
        CP-->>ViewB: WatchApprovals: Q RESOLVED (APPROVED)
    else Native reply confirms APPROVED
        Driver-->>CP: Confirmed APPROVED
        CP->>CP: Commit ApprovalReceipt(RESOLVED, APPROVED); release lock
        CP-->>ViewA: ApprovalReceipt(RESOLVED, APPROVED, already_resolved=false)
        CP-->>ViewB: ApprovalReceipt(RESOLVED, APPROVED, already_resolved=true)
    end
```

### 6.3 Protected Git worktree boundary, write-time permanent-draft preservation, `noblefactor-agents` write path, and GitHub merge authority

- **Enforceable per-mode protected worktree boundary:** Read/write host repositories are never shared between the host and sandboxes (`WCP-003`). The control plane supports only two workspace modes, and protected schedule work (`protection_class = PROTECTED_SCHEDULE_WORK`) requires `HOST_MANAGED_WORKTREE` so ordinary alternate Git clients inside the guest cannot record uncaptured local mutations:

| `WorkspaceSpec.Mode` | Authoritative `.git` metadata owner | Supported guest write path | Alternate ordinary Git client behavior | Eligible for `PROTECTED_SCHEDULE_WORK`? |
| --- | --- | --- | --- | --- |
| `HOST_MANAGED_WORKTREE` | Host `git-recovery` (dedicated host clone/object lender + private worktree index + protected recovery refs outside any guest-writable mount; never shared with host dev clones) | Kit `git` shim on `PATH`, VS Code `git.path`, and `writ` submitting `GitStage`, `GitCommit`, `GitStash`, `GitPush` over `workstation-gateway` (`Hop 2g`) | Fails cleanly (guest sees editable working files only; zero writable `.git` directory or metadata pointer inside guest) | **Yes** (only protected mode) |
| `SCRATCH` | Guest-local `.git` inside ephemeral microVM disk (never shared with host dev clones) | Direct guest `git` writes | Runs locally on disposable VM disk outside host recovery | **No** (disposable scratch experiments only; refused for protected work) |

- **How BOTH primary and additional repositories become `HOST_MANAGED_WORKTREE` protected worktrees (`WSB-003` / `WSB-008`):** To deliver disk-efficient object sharing without creating a full repository copy per schedule AND still keep every protected repository under host-owned recovery:
  1. **Primary repository (`is_primary_clone_mode = true`, `WSB-008`):** Host `git-recovery` maintains a dedicated read-only host object lender (`lender_source_path`, exposed read-only at `/run/sandbox/source` with `gc.pruneExpire never` maintained independently of recovery ref retention so borrowed objects are never pruned) and creates a host-private `git-recovery` clone/worktree metadata directory outside any guest-writable mount that borrows historical objects from that lender via alternates/reference sharing. Only the editable working tree is mounted into the guest (without a writable `.git` directory or metadata file).
  2. **Additional repositories named by origin URL (`is_primary_clone_mode = false`, `WSB-003`):** Each additional writable repository requested for the schedule is cloned by host `git-recovery` into its own host-side repository/lender cache (outside guest write reach) with its own host-private worktree index, refs, and host-only recovery refs; again, only its editable working tree is exposed inside the guest on a host-enforced workspace mount without writable `.git` metadata.
  3. **Client routing and fail-closed outage behavior:** The workstation kit installs a `git` shim on `PATH` and configures VS Code's `git.path` setting so ordinary CLI commands and editor Source Control actions (stage, partial-hunk stage, commit, **`commit --amend`**, **`stash push`/`list`/`apply`/`pop`/`drop`/`clear`**, status, diff, topic push) route over `workstation-gateway` (`Hop 2g`) to local sandbox-host `git-recovery`. Any unmodified alternate Git client running inside the guest fails cleanly because no writable `.git` metadata exists in either the primary or secondary working trees. If local `git-recovery` is unavailable, protected Git mutations (`GitStage`, `GitCommit`, `GitStash`, `GitPush`) return **`UNAVAILABLE`** and **never** report success for an unretained change.

- **Write-time host preservation of designated permanent untracked drafts (`#458` — closing in-sandbox data loss before teardown):** Teardown-time capture alone cannot recover a permanent draft deleted or overwritten earlier during ordinary work. For every `PROTECTED_SCHEDULE_WORK` workspace—covering designated `protected_path_globs` across **both** primary and additional repositories (`ProtectedDraftPolicy.enforce_write_time_preservation = true`):
  1. **Concrete host-enforced write-time intercepting workspace mount:** The kit exposes each protected workspace's editable working tree to the guest through a **host-enforced write-time intercepting mount** (a host-side FUSE/VFS write-interception layer backing the virtiofs mount; live enforcement against guest root/sudo is an explicit pinned-`sbx` qualification gate in §11). Editors open, edit, and save ordinary files normally with zero custom editor plugins.
  2. **When a file first becomes protected (direct writes AND atomic temp-file-and-rename saves):** Any untracked file matching `WorkspaceSpec.protected_drafts.protected_path_globs` (designated permanent draft, prototype, research, test, finding, or checkpoint paths) becomes protected either (a) when its first non-empty direct write commits/closes on the host mount, (b) when an editor performs an **atomic save-by-temp-file-and-rename** (`rename(temp_file, protected_target)`) creating a new file at a path matching `protected_path_globs`, or (c) immediately upon workspace attachment if already present. In every case, the host mount atomically records version 1 (`ProtectedFileVersion` with `capture_reason = INITIAL_PROTECTED_WRITE`) in host-only recovery storage outside guest write reach before returning success.
  3. **Pre-mutation host preservation on overwrite, truncation, atomic rename-over, or unlink (or fail-closed refusal):** Before any subsequent direct overwrite, truncation (`O_TRUNC`), **atomic editor rename-over** (`rename(temp_file, existing_protected_target)`), move out of protected scope, or deletion (`unlink`) of a protected file completes, the host mount / `git-recovery` preservation layer atomically persists the previous target inode's exact bytes, mode, and SHA-256 into an immutable `ProtectedFileVersion` (`PRE_OVERWRITE`, `PRE_RENAME`, or `PRE_DELETE`). If host preservation fails (`RESOURCE_EXHAUSTED`, `UNAVAILABLE`, quota exceeded, or I/O error), the host **refuses the guest write, rename, or unlink BEFORE mutating or replacing the file**, ensuring an agent can never destroy the last recoverable copy.
  4. **Authorized operations proceed without unnecessary viewer prompts:** Once host preservation succeeds, an already-authorized in-sandbox edit, atomic rename overwrite, delete, or stash drop proceeds immediately without requiring a native viewer approval prompt; native viewer approval remains a separate D3 qualification strictly for workflows that explicitly depend on native viewer approval.
  5. **Out-of-guest Owner disposition for deliberate last-copy loss:** Guest principals (`GUEST_RUNTIME`) can never delete host-retained `GitRecoveryPoint`s or `ProtectedFileVersion`s. Deliberately destroying the last recoverable copy requires an explicit out-of-guest `OPERATOR_HUMAN` call (`WorkspaceService.PurgeProtectedFileVersions` or `DeleteWorkspace`) carrying an authenticated `owner_approval_ref` enumerating the exact `version_ids`.

- **Shared `noblefactor-agents` GitHub identity write boundary (`WSB-006` / `WSB-007` / `WCP-006` / `WCP-009`):** All sandboxed agents act on GitHub under **one non-Owner identity (`noblefactor-agents`)** that can never satisfy code-owner PR approval, with strict custody separation:
  - **Host-only repository ref and content push custody:** The `noblefactor-agents` push credential (SSH deploy/account key or GitHub App installation token with `contents: write`) resides **exclusively on the sandbox host** inside `git-recovery`'s Trusted Publisher. It is **never** copied into guest memory and **never** injected by the egress proxy onto raw guest `git push` traffic—because hiding a token from guest memory still permits whatever repository mutations the proxy executes on the guest's behalf! Every topic-branch push and repository ref write therefore passes through `GitPush`, `GitAuthorizationGrant` verification, `expected_old_oid`, and host recovery capture.
  - **Proxy-injected non-push guest `star` / `gh` token (`WCP-006`):** Inside the guest, unmodified `star` and `gh` execute authorized issue, schedule, project-board, and PR metadata/comment operations using a `sandboxd` host-proxy-injected `noblefactor-agents` GitHub App token (`sbx secret` per [sbx-proxy-capabilities.md](../../reference/sbx-proxy-capabilities.md)) carrying strictly `contents: read` plus scoped `issues`, `pull_requests`, and `projects` metadata permissions—incapable of pushing branches, creating tags, or mutating repository files via Git Data/Contents APIs.
  - **Separate tunnel and subscription sign-ins:** Owner VS Code Remote Tunnel GitHub sign-ins (`WSB-007`) and agent subscription OAuth sign-ins remain completely separate from `noblefactor-agents`, and the exact OAuth scopes granted to tunnel registration are explicitly qualified (§11).

- **Four distinct Git, verification, and GitHub merge stages (never conflated):**
  1. **Write-time host capture (`GitStage`, `GitStash`, and `ProtectedFileVersion`):** Neither `GitStage`, `GitStash`, nor write-time draft capture requires a `GitAuthorizationGrant` or pre-commit `VerificationReceipt`, so all three complete locally on the sandbox host even when the Owner's devices or remote control-plane services are offline. `git-recovery` captures exact staged bytes (conflict stages 1–3, split-index shared-index files) or stash state (`GitStash(action=PUSH)`: base, staged, working, untracked/ignored files, returning a stable host-assigned `ActiveStashEntry.stash_id` and `stash_oid`) into host-only recovery refs reachable from `git gc` **before** acknowledging success. Active stash selection and removal (`GitStash(action=LIST|APPLY|POP|DROP|CLEAR)`) execute through the kit `git` shim over `workstation-gateway`: `APPLY`, `POP`, and `DROP` require exact `(target_stash_id, expected_stash_oid)` CAS under the host worktree lock (and `CLEAR` requires `expected_stash_oid == current top stash OID`, rejecting concurrent stack shifts with `ABORTED`); `DROP`/`POP`/`CLEAR` record an immutable `GitRecoveryPoint(kind=STASH_DROP, retained_stash_point_id=...)` while **never** removing the original stash's immutable host recovery ref. `DirtyState.stash_count` is diagnostic only.
  2. **Pre-commit audit gate and commit or amendment (`GitCommit` + `RecordOwnerGateOverride`):** Before the commit exists, `CreateVerificationSnapshot(stage=PRE_COMMIT)` captures immutable `candidate_tree_oid` (`git write-tree` from host staged index) + `base_commit_oid` (`HEAD`). When `GitCommit` runs—whether creating a new commit (`amend=false`) or amending the current unpushed commit (`amend=true`, requiring `expected_head_oid == current HEAD` CAS under the host worktree lock)—the host ref-update transaction atomically verifies:
     - Active `GitAuthorizationGrant` matching `(environment_id, workspace_id, repository, branch, COMMIT)`—and when `one_shot = true`, matching exact `pinned_source_ref`, `pinned_candidate_oid == staged_tree_oid`, and `normalized_operation_spec` (consumed atomically so a one-run grant for one candidate cannot be spent on another). When `amend = true`, `git-recovery` retains the prior `HEAD` commit (`expected_head_oid`) in host-only recovery refs and records `GitRecoveryPoint(kind=COMMIT_AMEND, expected_old_oid=expected_head_oid, object_oid=new_commit_oid)` **before** updating the branch ref (never rewriting pushed/protected history).
     - Required pre-commit `VerificationReceipt`: `receipt.workspace_id == workspace_id`, `receipt.gate_name == "pre_commit_audit"`, `receipt.stage == PRE_COMMIT`, `receipt.is_current == true`, `receipt.verifier_principal == snapshot.assigned_verifier_id`, `receipt.trust_tier == HOST_ISOLATED_VERIFIER`, `receipt.candidate_tree_oid == staged_tree_oid`, `receipt.base_commit_oid == current_head_oid`, matching `policy_digest`, `check_env_digest`, and `dependency_digests`, **AND** (`receipt.verdict == PASS` OR a separate `OwnerGateOverride` created via **`VerificationService.RecordOwnerGateOverride`** citing `failed_receipt_id == receipt.receipt_id` and `bound_candidate_tree_oid == staged_tree_oid` while preserving the original `FAIL`/`INCONCLUSIVE` verdict immutably). Restaging during audit changes `staged_tree_oid` and invalidates the receipt (`StaleVerificationReceiptDetail`).
  3. **Ordinary topic-branch publication (`GitPush` — before PR creation/review):** Follows [pull-request.md](../../engineering/procedures/pull-request.md) where a topic branch is pushed to GitHub before opening a PR for closing review. `GitPush` does **NOT** require a closing review receipt and does **NOT** require the Owner's laptop/iPad to be online once an active `PUSH` grant is already present on the sandbox host. Instead, the Trusted Publisher (using the host-only `noblefactor-agents` push credential) verifies:
     - Active `GitAuthorizationGrant` matching `(environment_id, workspace_id, repository, destination_ref, PUSH)` with `exclude_protected_branches = true` (blocking direct push to `main`/`develop`/`release/*`) and, when `one_shot = true`, matching exact `pinned_source_ref`, `pinned_candidate_oid == resolved_source_commit_oid`, and `normalized_operation_spec` (so a one-shot grant for commit X cannot push commit Y to the same branch).
     - `expected_old_oid` CAS check on remote + host recovery capture distinguishing pre-dispatch refusal (`UNAVAILABLE` / `PERMISSION_DENIED` before sending refs to GitHub) from a lost reply after dispatch (retaining exact pushed objects and recording `push_outcome = UNKNOWN` until remote readback settles it).
  4. **Protected-branch merge authority (GitHub ruleset `12426847`) and optional DevLore receipt check (`VerifyIntegrationGate`):** **GitHub** is the merge authority for protected target branches (`develop`, `main`, `release/*`) per [Branch protection §2.1](../../github-branch-protection.md#21-protected-branch-rules). As verified on 2026-12-01 ([Branch protection §6](../../github-branch-protection.md#6-configuration-evidence)), organization ruleset `12426847` enforces `strict_required_status_checks_policy: true` with required context `quality-gate`, squash-only PR merges, stale-review dismissal, code-owner review, last-push approval, and resolved review threads. When an ordinary PR falls behind `develop`, GitHub blocks merge until the branch integrates `develop` via merge (never rebase) and required checks pass on the updated head; additionally, the Owner-run publication script checks `test-macos`, `test-windows (windows-11-arm)`, and `test-windows (windows-2025)` on the exact pushed commit. Because GitHub's strict `quality-gate` enforces target freshness and repository quality gates—and does **not** itself validate a DevLore-specific `VerificationReceipt` or tree comparison—`VerificationService.VerifyIntegrationGate` serves as the local/advisory receipt verifier (checking `PR_REVIEW` closing-review receipts or `OwnerGateOverride`, `current_target_ref_oid == target_base_commit_oid`, `candidate_integration_commit^{tree} == expected_integration_tree_oid`, and `candidate_integration_commit^1 == target_base_commit_oid` without consulting the author's live staged working tree or local `HEAD`). If the Owner later chooses to enforce DevLore closing-review receipts at GitHub's merge button, a dedicated required GitHub status check (proposed context name **`devlore-verification-gate`**, not currently configured on ruleset `12426847`) calling `VerifyIntegrationGate` must be qualified and added per [Branch protection §3.2](../../github-branch-protection.md#only-require-checks-that-run-on-pull-requests).

### 6.4 Scoped stop, resume, and lifecycle policy (I5)

`StopScopedTarget` targets one explicit scope without cascading unintended side effects, enforcing scope-specific preconditions directly on `StopScopedTargetRequest` across both gRPC and REST:

| Scope | Allowed tier | Required fields on `StopScopedTargetRequest` | Control-plane action and unaffected resources |
| --- | --- | --- | --- |
| `VIEW` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` | `target_id` (`view_id`), `expected_binding_revision` | Releases terminal attachment metadata; conversation, sibling views, `EditorBackend`, `HostServer`, and `SandboxRuntime` continue |
| `EDITOR_BACKEND` | `OPERATOR_HUMAN` | `target_id` (`editor_backend_id`), **`expected_target_etag`** | Sets `desired_running=false` on that backend; native servers, conversations, durable workspace, and sibling `EditorBackend` continue |
| `TURN` | `OPERATOR_HUMAN`, `GUEST_RUNTIME` | `target_id` (`role`), `expected_binding_revision`, `expected_role_fencing_epoch`, **`expected_native_session_id`**, **`expected_native_turn_id`** | Mediating host driver verifies exact active `(session_id, turn_id)` at interruption time; if turn A already ended and turn B is running, returns `TurnObsoleteDetail` / `ALREADY_TERMINAL_OR_OBSOLETE` without interrupting turn B; `RoleBinding` and sibling roles continue |
| `HOST_SERVER` | `OPERATOR_HUMAN` | `target_id` (`host_server_id`), **`expected_target_etag`** | Persists `desired_running=false` + `OperationReceipt`, stops daemon, accounts for all assigned roles; bindings, durable workspace, and other daemons continue |
| `RUNTIME` | `OPERATOR_HUMAN` | `target_id` (`runtime_id`), **`expected_target_etag`** | Persists `desired_state=STOPPED` (`OWNER_REQUEST`), runs `sbx stop`; `Environment`, `RoleBinding`s, durable workspace, host recovery store, and Archive preserved |
| `ENVIRONMENT` (retirement) | `OPERATOR_HUMAN` | `target_id` (`environment_id`), **`expected_target_etag`**, **`owner_approval_ref`** | Delegates to the exact `RetireEnvironment` gate (rejecting stale etag with `ABORTED` and missing approval with `FAILED_PRECONDITION`); verifies `PreservationReceipt`, flushes capture spool, transitions `desired_state=RETIRED` |

**Preventing the reconciler-vs-idle-reaper loop:** When `LifecyclePolicy.idle_timeout` fires, the idle reaper mutates `SandboxRuntimeSpec.desired_state` to `STOPPED` with `state_change_reason = "IDLE_TIMEOUT"` (guarded by `etag`) so the reconciler never fights the reaper by rebooting the stopped VM. Stale reconnect requests carrying an earlier `etag` or `generation` fail with `ABORTED`.

### 6.5 Failure recovery, write-barriered VM destruction, safe barrier release, and single-role succession (I6 and S8)

Ordinary faults—viewing-device sleep, editor backend crash, native server crash, or sandbox-host reboot—preserve `Environment` and `RoleBinding` identities and reconcile through [I6](../agentic-developer-workstation.md#i6-recover-failures-while-preserving-identity). An unreachable server or host reports `UNAVAILABLE` and never triggers automatic replacement.

**Two strictly separate recovery scopes:**

1. **Single-role succession (`RecordSuccession`—S8, role-scoped fencing + successor view admission):** Owner approval to replace one lost role (for example, the Developer while the Technical Reviewer is mid-turn) covers **only that role** and never authorizes destroying the shared microVM. `RecordSuccession` requires `OPERATOR_HUMAN` authority and enforces four gates: (a) `RoleBinding` stays `RECOVERY_BLOCKED` while `workstation-cp` records diagnostics and native restoration attempts; (b) caller presents incident evidence, surviving workspace state, archive watermarks/gaps, an explicit role-scoped `owner_approval_ref`, and (when the target host's `AttachmentEnforcementContract` is `UNVERIFIED` or `UNSUPPORTED`) explicit `acknowledge_unverified_host_enforcement`; (c) before creating the successor native session, `workstation-cp` increments **`RoleBindingStatus.role_fencing_epoch`** (leaving `EnvironmentStatus.runtime_fencing_epoch` and both sibling roles' `role_fencing_epoch` values unchanged), marks the prior binding `FENCED`, sets `require_view_admission_token = true` on the successor binding, and revokes old `RoleAttachmentGrant`s via the mediating host driver (blocking cutover with `FencingRequiredDetail` if a verified driver fails revocation); and (d) under the per-role lock, creates the successor session with `OperationReceipt` tracking and `SuccessionRecord`, requiring a fresh host-minted `EditorViewAdmissionToken` (`MintViewAdmissionToken`) for any view attaching to the successor while sibling roles finish mid-turn uninterrupted.
2. **Whole-runtime replacement or deletion (`QuiesceRuntime(hold_write_barrier=true)` → `VerifyNativeStatePreserved` → `ReplaceRuntime` / `DeleteRuntime`, or `ResumeQuiescedRuntime` on refusal/cancel):** Destroying a shared microVM executes a five-step write-barriered protocol under `OPERATOR_HUMAN` authority:
   - **Step 1 — Stop editors, fence native producers BEFORE final export, and engage host write barrier (`QuiesceRuntime(hold_write_barrier=true)`):** Transitions runtime to `Phase = QUIESCING`, freezes new control-plane/`workstation-gateway` writes, **stops `EditorBackend`s cleanly first**, and drains in-flight turns and Git RPCs. **Before** running any final export, `workstation-cp` directs each active host's mediating driver (`export_adapter_id`, `#459`) to **fence and stop/quiesce its native host producer** (closing/locking native stores against further writes under a quiesce fence token so no native writer—including during shutdown—can acknowledge any update after fencing begins; any post-fence write attempt fails closed **before** acknowledgment). Only **after** `producer_fenced_before_export = true` is established does the Native State Export Adapter perform its final flush/export of session stores and `APPROVAL_PENDING` records into a host-staged export bundle + SHA-256 **`NativeStateExportManifest`** (`host_staged_manifest_path`, recording host-witnessed `exported_store_generation`, or flushing host-mounted persistent kit volumes for `DURABLE_VERIFIED` hosts). `workstation-cp` then seals the host staging directory and any host-mounted persistent native-state volumes plus host-backed workspaces read-only on the host side, and **pauses/stops the microVM (`sbx stop` / hypervisor vCPU pause)** setting `host_write_barrier_held = true`. From this point until destruction (or explicit Owner release via `ResumeQuiescedRuntime`), zero guest processes run and no guest write can acknowledge success—any late save attempt fails cleanly with a read-only or disconnected refusal before success is reported.
   - **Step 2 — Post-pause host-only verification under write barrier (export-to-pause freshness check + approval classification):** While `host_write_barrier_held = true`, **zero guest processes run and zero guest RPCs are issued**. `VerifyNativeStatePreserved` and `workstation-cp` inspect **strictly host-side artifacts** that remain readable after pausing the VM: (a) each host's staged export bundle and `NativeStateExportManifest` (`host_staged_manifest_path`, verified by SHA-256 against `export_bundle_sha256` with `producer_fenced_before_export == true`), (b) host-mounted persistent kit volumes (`DURABLE_VERIFIED`) and host-side monotonic write/event generation watermarks (`host_observed_post_pause_generation`) compared directly against `exported_store_generation`—if `producer_fenced_before_export == false` OR `host_observed_post_pause_generation != exported_store_generation` (proving or leaving open that a native transition was acknowledged in the export-to-pause interval, rendering the bundle stale), `VerifyNativeStatePreserved` **fails closed (`preserved_outside_vm = false`), blocking ordinary destruction and retaining the VM intact under the write barrier**, (c) host `git-recovery` refs and `GitRecoveryPoint` records for primary and secondary repositories, and (d) the host `ProtectedFileVersion` store and read-only workspace snapshot (`PreservationReceipt.permanent_drafts_bundle_sha256` + `verified_protected_file_version_ids` with `captured_under_write_barrier = true`). It then classifies pending approvals cleanly into **`verified_exportable_approvals`** (`APPROVAL_PENDING` on a `DURABLE_VERIFIED` or `EXPORTABLE` host with `supports_pending_approval_resume = true`, which **will be restored under its original identity** on the replacement runtime without blocking replacement) vs. **`blocking_approvals`** (`SUBMITTING`, `UNKNOWN`, or `APPROVAL_PENDING` on an `UNVERIFIED`/`EPHEMERAL_ONLY`/non-resumable host, which **block destruction**), and emits `RuntimeDestructionInventory` stamped with **`final_inventory_revision`** and **`inventory_digest`**.
   - **Step 3 — Bind whole-runtime approval, `on_dirty`, and `OwnerLossDisposition`:** Caller presents mandatory whole-runtime `runtime_owner_approval_ref` bound strictly to `expected_inventory_revision` + `expected_inventory_digest` (a single-role S8 approval is rejected). By default (`loss_disposition` unset, `on_dirty = FAIL_IF_DIRTY`), ANY `blocking_approvals`, unverified/ephemeral/unfenced active host, stale post-export generation mismatch (`host_observed_post_pause_generation != exported_store_generation`), missing/corrupted `NativeStateExportManifest`, failed native preservation, uncaptured draft, or `UNKNOWN` operation **fails closed** (`FAILED_PRECONDITION`) and retains the VM intact under the write barrier. The two explicit overrides have disjoint, non-overlapping scopes: `DeleteRuntimeRequest.on_dirty = FORCE_DISCARD` waives only uncommitted workspace working-tree edits (never erasing independent host `GitRecoveryPoint`s or `ProtectedFileVersion`s), whereas `OwnerLossDisposition` waives only explicitly enumerated VM-local `accepted_ephemeral_role_ids`, `accepted_unverified_host_names`, `accepted_blocking_approval_ids`, and `accepted_unknown_operation_ids` bound to the exact `final_inventory_revision`; both still require mandatory whole-runtime `runtime_owner_approval_ref`.
   - **Step 4 — Atomic re-check under barrier, fence, and destroy:** Inside the environment lock, `workstation-cp` verifies `host_write_barrier_held == true`, `expected_inventory_revision` is NOT in `revoked_inventory_revisions`, `current_inventory_revision == expected_inventory_revision`, and `current_inventory_digest == expected_inventory_digest` (aborting with `StaleInventoryDetail` or `WriteBarrierRequiredDetail` if violated). It then increments **`EnvironmentStatus.runtime_fencing_epoch`**, tears down the outgoing VM's per-runtime `workstation-gateway` listener, epoch-bound channel credential, and host-listener proxy rule atomically, destroys the paused VM, and restores preserved native conversations (`native_session_id` + `verified_exportable_approvals` under their original slot identities) from the host-staged export bundle/volumes on the replacement microVM.
   - **Step 5 — Explicit barrier release and safe resume after refusal or cancellation (`RuntimeService.ResumeQuiescedRuntime`):** When `VerifyNativeStatePreserved` blocks destruction, `ReplaceRuntime`/`DeleteRuntime` fails closed, or the Owner cancels destruction, the runtime remains safely paused under `host_write_barrier_held = true` until an **`OPERATOR_HUMAN`** explicitly invokes **`ResumeQuiescedRuntime(runtime_id, etag, expected_inventory_revision, reason)`**. Inside the environment lock, `workstation-cp`: (a) verifies `etag` and `expected_inventory_revision == quiesced_inventory_revision`; (b) appends `expected_inventory_revision` permanently to durable **`SandboxRuntimeStatus.revoked_inventory_revisions`** and clears `quiesced_inventory_revision = 0`, permanently invalidating both the old `RuntimeDestructionInventory` AND any `runtime_owner_approval_ref` or `OwnerLossDisposition` bound to it; (c) remounts host-backed workspaces and persistent native-state volumes read-write (preserving `HOST_MANAGED_WORKTREE` `.git` isolation and write-time `ProtectedDraftPolicy`), resumes/starts the microVM (`sbx start` / hypervisor resume), clears native producer quiesce fences, restarts `EditorBackend`s, and unfreezes `workstation-gateway`; and (d) clears `host_write_barrier_held = false` and commits `Phase = READY` with a new `etag` and incremented `store_revision`. Ordinary guest file saves immediately succeed again, while any late retry of the original `ReplaceRuntime` or `DeleteRuntime` request carrying the old `expected_inventory_revision` (even with the original approval reference) **fails closed** with `WriteBarrierRequiredDetail` / `StaleInventoryDetail`, requiring a fresh `QuiesceRuntime` → inventory capture → Owner approval cycle.

```mermaid
stateDiagram-v2
    [*] --> NEVER_CREATED
    NEVER_CREATED --> CREATION_PENDING: Persist OperationReceipt(PENDING)
    CREATION_PENDING --> BOUND: Native ID confirmed and read back
    CREATION_PENDING --> RECOVERY_BLOCKED: Lost reply unresolved or conflict
    BOUND --> RECOVERY_BLOCKED: Native session missing or unresumable
    RECOVERY_BLOCKED --> BOUND: Original native session restored (I6)
    RECOVERY_BLOCKED --> FENCED: Role-scoped Owner approval + role_fencing_epoch++ + require_view_admission_token=true (S8)
    FENCED --> [*]: Successor RoleBinding active at rev+1 (sibling roles unaffected)
```

### 6.6 Configuration, delegation, canonical egress policy governance, and retention classes (I7)

- **Configuration and native session controls:** Opening a profile compares requested `RoleBindingSpec` (host, model, reading digests) against the authoritative binding. Compatible reviewed reading reloads apply without changing identity; conflicting host or model changes fail closed rather than silently switching providers or falling back to a billable model.
- **Delegated children:** Native host servers own delegated sub-agents under the primary role session's permissions. The control plane observes parent/child identities and telemetry through host drivers and OTLP without promoting children into top-level `RoleBinding` records.
- **Canonical seven-level egress policy decision table (`PolicyService.CheckPolicy` and host-proxy enforcement):** Both dry-run `CheckPolicy` and `sandboxd`'s host-side proxy evaluate outbound destinations against the exact same ordered table and return identical `(decision, winning_rule_id, winning_scope)` results:

| Precedence | Scope and effect | Mutability lifecycle | Notes |
| --- | --- | --- | --- |
| 1 (highest) | `global` `DENY` | Live-mutable (`UpsertPolicyRule` + `expected_etag`) | Organization/host safety floor; cannot be overridden by kit or runtime |
| 2 | `kit` (`network-policy@1`) `DENY` | **Boot-immutable** (Docker requires sandbox creation for kit deny rules; workstation also enforces `ReplaceRuntime`) | Accepted protective floor (`WCP-007`, Owner-accepted 2026-12-05); qualifies on workstation's pinned `sbx` version (`v0.55.0+`) |
| 3 | `runtime` `DENY` | Live-mutable (`UpdateRuntime` / `UpsertPolicyRule` + `expected_etag`) | Runtime-specific restriction |
| 4 | `runtime` `ALLOW` | Live-mutable (`UpdateRuntime` / `UpsertPolicyRule` + `expected_etag`, optional `expires_at`) | Cannot override `global DENY` or `kit DENY`; includes per-sandbox `workstation-gateway` host-listener exception (`localhost:<sandbox_port>` scoped `--sandbox <name>`) when using `WSB-010` transport |
| 5 | `kit` (`network-policy@1`) `ALLOW` | **Workstation boot-immutable choice** (`ReplaceRuntime`) | Consumes kit outbound allow-list destinations (`WSB-002`) as `kit/<ref>` inputs; Docker documents adding an allow-only kit on a running sandbox as supported, while workstation treats `kit` changes uniformly as boot-immutable to prevent digest drift |
| 6 | `global` `ALLOW` | Live-mutable (`UpsertPolicyRule` + `expected_etag`) | Host-wide baseline endpoints |
| 7 (lowest) | Effective `BaseStance` | Live-mutable (`DENY_ALL` default, `BALANCED`, or `ALLOW_ALL`) | Default fallback when no explicit rule matches |

**Kit inputs, L7 preview coverage, tie-breaking, and distinct retention classes:**
- **Kit allow-list and per-sandbox host-listener inputs (`WSB-002` / `WSB-010`):** The workstation sandbox kit supplies its required outbound destinations (`WSB-002`) as `kit/<ref>` `ALLOW` inputs at precedence level 5, and when `workstation-gateway` uses the per-sandbox host-listener transport (`host.docker.internal:<sandbox_port>`, `WSB-010`), `workstation-cp` projects the per-sandbox exception (`localhost:<sandbox_port>` scoped strictly via `--sandbox <name>`) as a `runtime/<id>` `ALLOW` rule at precedence level 4 (torn down atomically on runtime retirement). `global DENY` / `kit DENY` precedence, host-proxy secret injection (`CredentialBinding`), and boot-immutable kit digest lifecycle stay strictly under host policy, and joint Q8 / `WSB-Q10` verifies the effective listener rule, per-runtime sandbox identity/fencing, and observed allow/deny outcome independently.
- **Supported subset vs. Docker rule syntax:** Per [Docker network rules reference](https://docs.docker.com/ai/governance/reference/network-rules/) and the observed workstation capability inventory in [Docker Sandboxes (`sbx`) proxy capabilities](../../reference/sbx-proxy-capabilities.md), Docker distinguishes exact paths (`/repos` matching only `/repos`, NOT `/repos/items`), globs (`/repos/*/pulls`), and independent query-parameter restrictions. `PolicyRule.http_path_matchers` models `EXACT`, `PREFIX`, and `GLOB` plus `restrict_query_params` / `allowed_query_params`, and `CheckPolicyRequest` carries `http_method`, `http_path`, and `http_query`. `CheckPolicyResponse` returns `preview_coverage = EXACT` **only** when every applicable rule in the evaluated chain relies solely on selectors supported by both the preview engine and the workstation's pinned `sbx` build; whenever ANY applicable rule requires an unevaluated or unsupported feature (for example, missing `http_query`, header rules, or L7 globs on a host-only `sbx` build), `CheckPolicyResponse` returns **`INCOMPLETE_COVERAGE_UNSUPPORTED_RULE_FEATURE`** listing the exact `unsupported_selectors`.
- **Deterministic tie-breaking within an equal precedence tier:** When two rules in the same tier (with no higher-priority rule masking them) both match a destination, both `CheckPolicy` and the host-proxy rule compiler select the winner deterministically by: (1) target specificity (exact hostname > longest wildcard suffix > longest CIDR prefix), then (2) exact port > any port, then (3) exact `http_method` > any, then (4) `EXACT` path > `PREFIX` (longest) > `GLOB` (most literal chars) > any, then (5) query restriction specificity, and finally (6) lexicographically smallest canonical `PolicyRule.id`.
- **Distinct retention classes across shared transport:** Even when some guest-to-host or host-to-collector traffic shares transport or host daemons, three evidence and diagnostic classes maintain strictly separate durability and retention governance: (1) **Durable work and host recovery evidence** (`GitRecoveryPoint`, `ProtectedFileVersion`, `PreservationReceipt`, `VerificationReceipt`, `OwnerGateOverride`, `ApprovalReceipt`, and Evidence Archive originals): lossless, host-retained outside guest write reach, purged only by explicit out-of-guest `OPERATOR_HUMAN` disposition; (2) **OTLP operational telemetry** (`otel-collector` spans, metrics, structured diagnostic logs): bounded observability retention and local buffering, never relied upon as the sole record of durable work; and (3) **Docker proxy egress logs** (`sandboxd` / `NetworkEvent` audit stream): bounded security/audit retention distinct from both OTLP diagnostics and durable work recovery.

## 7. Deployment

| Node | Components hosted | Network and trust boundary | Storage durability |
| --- | --- | --- | --- |
| Developer laptop (awake, optional during runtime) | CLI, `star`, `writ`, local DevLore Broker (for SSH Operation A `plan.logon` dispatch), SSH client (for SSH Operation B Operator UDS forwarding), Desktop VS Code, personal dev clones (never mounted into SBX) | Outbound SSH (`~/.ssh/config`) for Operations A and B; outbound HTTPS to VS Code tunnel relay; sleeping the laptop has zero impact on running sandboxes or iPad role access | Personal dev clones isolated from sandbox lifecycle writes |
| iPad Pro | Browser editor client (`https://vscode.dev/tunnel/<name>/...`) | Authenticated HTTPS to outbound tunnel relay (WORKSTATION-001) for opening/using existing roles while laptop sleeps; off-box human auth to `access-router` for approvals, Git grants, Owner overrides, barrier release, successor view admission tokens, and waking stopped sandboxes (D2 / `WCP-007`) | Stateless client |
| Always-awake sandbox host (Mac mini or Minisforum) | `workstation-cp` on an always-awake host DevLore Broker (colocated on the sandbox host for single-host deployments and coordinating multiple hosts as capacity grows; Hop 1 Operator UDS + per-host Hop 2g authenticated `workstation-gateway` listener/virtio-vsock), always-local per-host `git-recovery` (object lenders, authoritative `.git` metadata for primary + additional repos, host-enforced write-time draft interception mount, `noblefactor-agents` Trusted Publisher), `access-router`, Host-Isolated Verifier Runner, `sandboxd` + VM write barrier + egress/secret proxy (`gateway.docker.internal:3128`), SBX microVMs | Inbound SSH from authorized developer hosts (Operations A and B); per-runtime authenticated `workstation-gateway` (`host.docker.internal:<sandbox_port>` + epoch cred or virtio-vsock) to running guests; outbound HTTPS through host proxy; Minisforum shares budget with centralized logging (D5) | Durable host filesystem for dual-slot control-plane store + read-only snapshots, dedicated read-only host object lenders (`gc.pruneExpire never`), authoritative `.git` metadata, independent Git and protected-draft recovery store, staged pre-pause `NativeStateExportManifest` bundles, immutable verification snapshots, and durable schedule workspaces; backed up externally |
| Inside SBX microVM | Private Linux kernel, private Docker daemon, `lifecycle@1` startup reporting `StartupReadinessStatus`, default (`d0`) or independent (`d1`, `i1`) `EditorBackend` instances (`Start-CodeTunnel` + VS Code `git.path`), `Start-AgentSession`, kit `git` shim, unmodified `star`/`gh` (using proxy-injected non-push token), mediating host drivers + Native State Export Adapters, native host servers (`agy`, `claude`, `codex`, `opencode`), editable working files ONLY (primary + secondary `HOST_MANAGED_WORKTREE`), read-only `/run/sandbox/source` + `/home/agent/Snapshots`, local capture spool | All outbound HTTP/HTTPS forced through host proxy; raw TCP/UDP/ICMP denied by default; zero inbound ports opened; native agent listeners bound strictly to guest loopback/UDS; single shared guest runtime identity (`GUEST_RUNTIME` tier only; zero `noblefactor-agents` push credentials) | VM rootfs survives `sbx stop` and is destroyed on `sbx rm`; acknowledged Git history and write-time preserved permanent drafts survive outside VM; native conversation survival gated by `NativeStateContract` + pre-pause export |
| Shared external services | `evidence-archive` (`PostgreSQL` catalog + originals), `otel-collector`, GitHub (protected-branch merge authority under ruleset `12426847`), hosted model providers | Separate service identity outside schedule sandboxes; agents use scoped APIs, never raw archive mounts; `noblefactor-agents` topic pushes travel exclusively through grant-checked host Trusted Publisher; GitHub enforces `strict_required_status_checks_policy: true` + `quality-gate` on protected PR merges | Independent backup and retention owned by Archive (`#496`); OTLP and Docker proxy logs kept on distinct retention schedules from durable work recovery |

## 8. Shared concepts

- **Identity, pre-schedule keys, local vs. portable VM names, relay-bound tunnel naming, and startup readiness:** `Environment` identity uses `environment_identity_key = non_empty(schedule_key, epic_or_feature_key, environment.meta.uid)` derived on the host so pre-schedule D1 environments never hash an empty key. Local `SandboxRuntimeSpec.sandbox_name` defaults to the Owner's dotted `<account>.<repo>.<schedule>` name (2–63 chars, `WSB-001`), while `portable_runtime_name` generates a hyphen-only 2–63-char slug (no periods, never `default`) whenever targeting `sbx --cloud`. The run command passes `EditorBackendSpec` carrying `(environment_id, runtime_id, provider, provider_account_id, host_name, backend_id, is_default_shared_backend)` to `EnsureEditorBackend`—supporting one default multi-device shared backend (`d0`) alongside independent per-device backends (`d1`, `i1`, `WSB-007`)—and consumes the host-returned `<= 20`-char `EditorBackendSpec.instance_name` (dynamically trimming hash width for 4-digit schedules `#1000+` and atomically binding `(provider_account_id, instance_name, relay_tunnel_id, environment_uid, environment_identity_key, backend_id)` in `TunnelNameReservation` so VS Code CLI never adopts a foreign inactive tunnel; [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules)). Protected work waits for `SandboxRuntimeStatus.startup_readiness.ready_for_protected_work == true` before starting across concurrent Docker `lifecycle@1` hooks (`WSB-004`/`005`).
- **Optimistic concurrency, idempotency, and dual fencing:** Every mutating RPC enforces `idempotency_key` deduplication (payload mismatch → `INVALID_ARGUMENT`) and explicit per-method concurrency preconditions (`etag`/`expected_etag`/`expected_target_etag`, `expected_head_oid`, `expected_stash_oid`, `expected_binding_revision`, `expected_inventory_revision` excluding `revoked_inventory_revisions`, `runtime_fencing_epoch`, `role_fencing_epoch`, or `expected_native_turn_id`, rejecting stale writes with `ABORTED`).
- **Host-owned write-time recovery, Git grants, `noblefactor-agents` write custody, and GitHub merge authority:** Read/write host repositories are never shared with sandboxes; `Workspace` exposes only `HOST_MANAGED_WORKTREE` (for protected work) and disposable `SCRATCH`. Both primary (`is_primary_clone_mode=true`, borrowing from read-only `/run/sandbox/source` with `gc.pruneExpire never` per `WSB-008`) and additional origin-cloned repositories (`WSB-003`) run as `HOST_MANAGED_WORKTREE` behind kit `git` shim + VS Code `git.path` (`GitStage`, `GitCommit` including `amend=true` + `expected_head_oid`, `GitStash` `PUSH`/`LIST`/`APPLY`/`POP`/`DROP`/`CLEAR` binding `target_stash_id` + `expected_stash_oid`, and `GitPush`) plus host-enforced write-time preservation of designated permanent drafts (`ProtectedDraftPolicy` / `ProtectedFileVersion`, handling direct writes, truncations, atomic temp-file-and-rename saves, and unlinks; failing closed if preservation fails; restricting last-copy purge to out-of-guest `OPERATOR_HUMAN` `PurgeProtectedFileVersions`). One non-Owner GitHub identity (`noblefactor-agents`, `WSB-006`) keeps push credentials strictly inside host `git-recovery` (never copied into guest memory or proxy-injected onto raw guest `git push`), while `sandboxd`'s host proxy injects a non-push `noblefactor-agents` token for guest `star`/`gh`. `GitCommit` and topic-branch `GitPush` require active `GitAuthorizationGrant`s (with one-shot grants pinned to exact source ref and candidate OID); `RecordOwnerGateOverride` preserves failed receipts immutably; and **GitHub** is the merge authority for protected branches under [Branch protection §2.1](../../github-branch-protection.md#21-protected-branch-rules) (`strict=true` on `quality-gate`), with `VerifyIntegrationGate` serving local receipt checks or a future optional required `devlore-verification-gate` GitHub check ([WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host)).
- **Secret and credential custody:** All host secrets stay outside the sandbox managed by the control plane (`CredentialBinding`), and `sandboxd`'s host proxy injects tokens on the wire strictly for `allowed_hosts` wherever an outbound API call needs a sandbox-safe token (AI model APIs, private read-only fetches, and non-push `noblefactor-agents` GitHub metadata calls; never injecting Git push or Owner GitHub credentials). Owner VS Code tunnel sign-ins (`WSB-007`) and guest agent subscription sign-ins stay separate from `noblefactor-agents` and host-proxy secrets ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability), [sbx-proxy-capabilities.md](../../reference/sbx-proxy-capabilities.md)).
- **Observability and retention separation:** Human narration rides `stderr` / console `narration`, structured deliverables ride `stdout` / console `output`, collection state changes ride `store_revision:event_ordinal` watch streams, and three retention classes stay strictly separate even when sharing host transport: (1) lossless Owner-governed durable work & host recovery (plus Evidence Archive capture spool), (2) bounded OTLP operational telemetry (`otel-collector`), and (3) bounded Docker proxy egress audit logs (`sandboxd` / `NetworkEvent`).

## 9. Significant decisions

All nine architectural decisions (`WCP-001` through `WCP-009`) were accepted by Owner David Noble on 2026-12-05 in [Workstation control plane decisions](1-control-plane.decisions.md) under [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644):

| ID | Accepted decision | Companion link |
| --- | --- | --- |
| WCP-001 | Serve a Protobuf-first dual gRPC and REST/SSE facade on DevLore's local HTTP/2 broker listener with `store_revision:event_ordinal` watch cursors, full-scope `ListApprovals`, per-method preconditions, distinct SSH operations, and bare-named DevLore `service.Resource` graphs with writable post-rollback store restoration | [WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener) |
| WCP-002 | Separate schedule-scoped `Environment` identity from replaceable `SandboxRuntime` instances, split `runtime_fencing_epoch` from `role_fencing_epoch`, fence native producers before final export and verify post-pause host generation under a host write barrier (zero guest execution/RPCs after pause), provide explicit `ResumeQuiescedRuntime` barrier release and inventory invalidation, and separate exportable pending approvals from blocking ambiguous state | [WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances) |
| WCP-003 | Model `Workspace` as a top-level resource with two modes only—protected `HOST_MANAGED_WORKTREE` (across primary object-borrowing and additional origin-cloned repos, never sharing host dev repos) and disposable `SCRATCH`—with dedicated host object lenders (`gc.pruneExpire never`), host-owned `.git` isolation supporting commit/amend and bound active-stash operations via kit `git` shim, concrete host-enforced write-time preservation of designated permanent drafts (including atomic temp-file-and-rename saves), and write-barriered `PreservationReceipt` teardown guards | [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation) |
| WCP-004 | Exclude direct client-to-agent PTY streaming from the control plane and enforce WORKSTATION-001/WORKSTATION-002 boundaries | [WCP-004](1-control-plane.decisions.md#4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries) |
| WCP-005 | Define deterministic schedule/pre-schedule naming rules reconciling Owner's dotted local VM name preference (`WSB-001`) with hyphen-only `portable_runtime_name` (`sbx --cloud`), caller `environment_id` → host-derived `environment_identity_key` handoff with dynamic hash shortening for `#1000+`, default shared (`d0`) vs. independent (`d1`, `i1`) backends (`WSB-007`), `StartupReadinessStatus` (`WSB-004`/`005`), and relay-ID-bound `<= 20`-char tunnel reservations | [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules) |
| WCP-006 | Keep all host secrets in the control plane outside the sandbox, inject sandbox-safe tokens at the `sbx` host proxy (including non-push `noblefactor-agents` GitHub metadata tokens for `gh`/`star`), keep push and Owner GitHub credentials strictly host-executed, and keep tunnel (`WSB-007`) and guest subscription sign-ins separate | [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability) |
| WCP-007 | Adopt a seven-level egress precedence table (`kit DENY` beats `runtime ALLOW`) consuming kit allow-list (`WSB-002`) and per-sandbox host-listener (`WSB-010`) inputs compiled onto `sandboxd`, exact/glob/query coverage reporting, deterministic tie-breaking, workstation kit immutability, passive auditing, distinct retention classes, and off-box reachability | [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability) |
| WCP-008 | Run the control plane on an always-awake host (supporting one or many sandbox hosts) while keeping an always-local host service and recovery writer on each sandbox host behind one stable per-runtime authenticated `workstation-gateway` (`WSB-010` / `WCP-008`) with operation-accurate local-mandatory vs. forwardable outage semantics, split privilege tiers, and `EditorViewAdmissionToken` gating for successor roles | [WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers) |
| WCP-009 | Retain acknowledged Git operations (stage, commit/amend, bound stash create/drop, push across primary + secondary repos via kit `git` shim and VS Code `git.path`) and designated permanent drafts at write time on the host, keep `noblefactor-agents` push custody in the Trusted Publisher, enforce bounded and exact-candidate one-shot `GitAuthorizationGrant`s, preserve failed receipts under `RecordOwnerGateOverride`, and align protected-branch merge gating with GitHub ruleset `12426847` (`strict=true`, `quality-gate`) plus optional `devlore-verification-gate` | [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host) |

[WCP-010](1-control-plane.decisions.md#10-give-each-environment-three-role-bindings-keyed-developer-reviewer-and-auditor) gives each environment three role bindings: `developer` for the Developer, `reviewer` for the Technical Reviewer, and `auditor` for the Standards Auditor. The Owner approved them on 2026-12-19 in the [plan for `NobleFactor/noblefactor-engprod#698`](../../plans/doc/698-three-roles.md).

### 9.1 Reconciliation crosswalk with Workstation Sandbox Design (`#649` / `#650`)

This RFC coordinates shared host/guest interfaces with the sibling workstation sandbox kit design ([Draft sandbox RFC (`#649`)](https://github.com/NobleFactor/noblefactor-engprod/issues/649) and [Design workstation sandbox (`#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), `WSB-001`–`WSB-010`). Reciprocal file links to `2-sandbox.md` will be added to [Workstation architecture](index.md) once both RFCs reside on `develop`:

| Sandbox area (`#649` / `#650`) | Control-plane interface (`#644`) | Reconciled contract and joint test |
| --- | --- | --- |
| `WSB-001` (dotted local VM name, `<= 20`-char tunnel at `#1000+`, default shared vs. independent backends) | `WCP-005`, `SandboxRuntimeSpec`, `EditorBackendSpec`, §6.1 | Local dotted `sandbox_name` default + hyphen-only `portable_runtime_name` (`sbx --cloud`); run command supplies `EditorBackendSpec` carrying `(environment_id, runtime_id, provider, provider_account_id, host_name, backend_id, is_default_shared_backend)` (`d0` shared vs. `d1`/`i1` independent) and host derives `environment_identity_key` and returns host-reserved `<= 20`-char relay-bound `instance_name` (joint Q10 / `WSB-Q7` stable names & `WSB-Q8` second-device attachment) |
| `WSB-002` (kit outbound allow-list destinations) | `WCP-007`, `PolicyService`, §6.6 | Kit allow-list enters as `kit/<ref>` `ALLOW` inputs; deny precedence, secret injection, and boot-immutable kit digest stay under host policy (joint Q8 / `WSB-Q10`) |
| `WSB-003` & `WSB-008` (primary clone-mode `/run/sandbox/source` object lender + additional origin-cloned repos) | `WCP-003`, `WCP-009`, `WorkspaceSpec`, `GitCommitRequest`, `GitStashRequest`, §6.3 | Both primary (`is_primary_clone_mode=true`, borrowing from RO `/run/sandbox/source` with `gc.pruneExpire never`) and additional origin-cloned repos run as `HOST_MANAGED_WORKTREE` behind kit `git` shim (`GitStage`, `GitCommit` + `amend=true`, `GitStash` `PUSH`/`LIST`/`APPLY`/`POP`/`DROP`/`CLEAR`, `GitPush`) + VS Code `git.path` + host-enforced write-time draft interception mount (joint Q3 / `WSB-Q6`) |
| `WSB-004` & `WSB-005` (concurrent Docker `lifecycle@1` base layer + tool updates on start) | `WCP-005`, `StartupReadinessStatus`, §6.1 | Protected schedule work waits for `startup_readiness.ready_for_protected_work == true` recording effective `base_layer_commit_oid`, `devlore_version`, `sbx_version`, and `startup_log_ref` (joint Q10 / `WSB-Q1` delayed/failed startup hook) |
| `WSB-006` (one non-Owner GitHub identity `noblefactor-agents`, subscription auth) | `WCP-006`, `WCP-009`, §6.3 | `noblefactor-agents` push credential stays strictly on host inside `git-recovery` Trusted Publisher (never guest memory or proxy-injected `git push`); `sandboxd` host proxy injects non-push `noblefactor-agents` metadata token for guest `star`/`gh`; agent subscription sign-ins stay separate per host (joint Q3 / Q9) |
| `WSB-007` (editor tunnel access, second-device attachment, and tunnel OAuth sign-in) | `WCP-005`, `WCP-006`, `EditorBackendSpec`, §6.1, §6.3 | Supports default shared backend (`d0`) plus independent second-device backends (`d1`, `i1`) with relay-bound `<= 20`-char tunnel names; keeps Owner VS Code tunnel OAuth sign-in separate from `noblefactor-agents` and qualifies exact tunnel OAuth scopes (joint Q10 / `WSB-Q8`) |
| `WSB-009` & Sandbox §6.5 (VM replacement with pending work and sibling roles) | `WCP-002`, `QuiesceRuntime`, `VerifyNativeStatePreserved`, `ResumeQuiescedRuntime`, §6.5 | Native producers are fenced/stopped BEFORE final export (`producer_fenced_before_export=true`), staging `NativeStateExportManifest` + `exported_store_generation`; post-pause `VerifyNativeStatePreserved` verifies host-only artifacts and `host_observed_post_pause_generation == exported_store_generation` with zero guest execution/RPCs under `host_write_barrier_held=true`; Owner cancel resumes cleanly and rejects late retries; single-role S8 never authorizes VM removal (joint Q4) |
| `WSB-010` (`host.docker.internal:<port>` stable guest address, remote relay, channel isolation, diagnostics) | `WCP-007`, `WCP-008`, §5.1, §6.6 | One stable `workstation-gateway` endpoint authenticated per runtime by unique port/socket + epoch-bound credential; mandatory local completion for stage/stash/draft preservation (with no commit grant/receipt); fail-closed remote forwarding; separate durable-work, OTLP, and Docker proxy retention classes (joint Q1 / Q8 / `WSB-Q10`) |

## 10. Quality requirements

| Scenario | Stimulus | Observable acceptance result | Verification evidence |
| --- | --- | --- | --- |
| Q1 — Role open from iPad while laptop sleeps and `workstation-gateway` outage/isolation (F1, joint `WSB-Q10`) | Developer laptop is asleep while **two concurrent sandboxes** run; iPad opens an existing role on sandbox A, disconnects, and reconnects; sandbox B attempts to call sandbox A's `workstation-gateway` listener; replace sandbox A's VM and replay the retired runtime's credential; separately simulate remote control-plane unavailability while running local `GitStage`, `GitStash` (create + drop), and designated permanent-draft save (with **no** commit grant or pre-commit receipt) alongside a remote-dependent control call | Sandbox A's guest `Start-AgentSession` authenticates over `workstation-gateway` (`Hop 2g`) to sandbox-host `workstation-cp`, obtains `RoleAttachmentGrant`, and attaches to the original `native_session_id` both times while laptop sleeps; sandbox B and the retired VM credential are rejected (`PERMISSION_DENIED` / `ABORTED` — port reachability alone never grants identity); during remote outage, local host `git-recovery` stage, stash, and permanent-draft capture succeed locally without a commit grant or receipt while remote-dependent mutations fail closed (`UNAVAILABLE`) without acknowledging unretained writes | End-to-end iPad + sleeping-laptop + dual-sandbox + remote-outage fixture |
| Q2 — Concurrent creation and lost creation reply (I2, F9) | Two editor profiles call `ResolveOrCreateRole` simultaneously, and a fault drops the native creation reply before store commit | Exactly one native session is created; `RoleBinding` stays `CREATION_PENDING`, fails closed on retry, and recovers via public `ReconcileRoleCreation` (both gRPC and REST) without duplicate creation | Concurrent fault-injection test over gRPC and REST |
| Q3 — Primary + secondary protected worktrees, kit-shim amend/bound stash drops, multi-version temp-file-rename permanent drafts, capture outage, and one-shot grants (F2, R2-H3, R3-C1, R4-DataLoss, joint `WSB-Q6`) | Provision **both** a primary clone-mode repo (`is_primary_clone_mode=true`, borrowing from RO `/run/sandbox/source` with `gc.pruneExpire never`) AND a secondary origin-cloned repo (`WSB-003`) as `HOST_MANAGED_WORKTREE` with `ProtectedDraftPolicy`, and execute **both** repo types through the kit `git` shim: (a) run an ordinary unmodified alternate Git client locally in both repos; (b) stage a partial index, commit, **amend `HEAD` via `GitCommit(amend=true, expected_head_oid=...)`**, create two distinct stashes (`GitStash(action=PUSH)`), **drop both specific stashes by bound `(target_stash_id, expected_stash_oid)` (`GitStash(action=LIST\|DROP)`)** until `stash_count=0`, and restage a partial index; (c) repeat stage, commit/amend, and stash create/drop with local `git-recovery` unavailable; (d) via an editor in **both** repos, create a designated permanent draft by **renaming a temporary file into place with content `V1`**, overwrite it via temp-file rename with distinct content **`V2`**, overwrite again via temp-file rename with distinct content **`V3`**, then delete it (`unlink`) before teardown; fault-inject host capture failure during BOTH an **atomic temp-file rename-over** targeting a protected file holding `V_prev` AND an **unlink/deletion** of a second protected draft; (e) attempt out-of-scope push, mismatched-source `one_shot=true` push, and `PurgeProtectedFileVersions` from `GUEST_RUNTIME` | Alternate unmodified Git client fails cleanly in both repos; when `git-recovery` is unavailable, stage, commit/amend, and stash create/drop all return `UNAVAILABLE` with zero unretained successes; after removing guest access completely, host records alone recover **both dropped stashes, the pre-amend commit, and the restaged partial index** (`RestoreRecoveryPoint`) in both repos AND verify exact `capture_reason` AND `content_sha256` across all three distinct host draft versions (`INITIAL_PROTECTED_WRITE` for `V1`, `PRE_OVERWRITE`/`PRE_RENAME` for `V2`, and `PRE_DELETE` for `V3`) restored byte-for-byte via `RestoreProtectedFileVersion` (without requiring native viewer prompts); fault-injected rename-over fails closed BEFORE replacing the target so the previously visible file keeps exact `V_prev` bytes, and fault-injected deletion fails before unlinking; out-of-scope/mismatched pushes and guest `PurgeProtectedFileVersions` return `PERMISSION_DENIED`; last-copy purge succeeds only via out-of-guest `OPERATOR_HUMAN` disposition | Joint primary+secondary kit-shim, multi-version temp-file-rename draft, rename-over refusal, outage, and grant security suite (`#644` / `#650`) |
| Q4 — Pre-export producer fencing, export-to-pause interval test, write-barriered post-pause verification, safe barrier release on refusal/cancel, and exportable vs. blocking approvals (F3, R2-H2, R3-H2, R4-BarrierResume, joint `#650` VM replacement) | Quiesce a VM with a verified `APPROVAL_PENDING` on a resumable host, sibling active roles, and a permanent draft (`#458`): stop editors, fence native producers BEFORE final export (`producer_fenced_before_export=true`), stage `NativeStateExportManifest` + `exported_store_generation`, **attempt a native state transition in the export-to-pause interval (between final export and `sbx stop`)**, engage `host_write_barrier_held=true` (`sbx stop` + RO remount), verify `VerifyNativeStatePreserved` inspects strictly host-side artifacts (`host_observed_post_pause_generation`) with **zero guest execution and zero guest RPCs**, and also inject a late editor save under the barrier; separately simulate a stale post-export generation mismatch (`host_observed_post_pause_generation != exported_store_generation`) or unfenced host; trigger a blocked destruction (`FAILED_PRECONDITION`) or Owner cancel, invoke `ResumeQuiescedRuntime`, perform a guest file save, and submit a late retry of the original destruction request carrying the old `expected_inventory_revision` + approval; separately test a `SUBMITTING`/`UNKNOWN` approval, an `UNVERIFIED` active host, single-role S8 approval presented for whole-VM removal, and `on_dirty=FORCE_DISCARD` vs. `OwnerLossDisposition` | The export-to-pause native transition is EITHER refused before acknowledgment (by pre-export producer fencing), durably restored under its original identity after replacement, OR detected strictly on the host by `VerifyNativeStatePreserved` (`host_observed_post_pause_generation != exported_store_generation` / `producer_fenced_before_export=false`), blocking ordinary destruction (`FAILED_PRECONDITION`) and retaining the VM intact under the write barrier; zero guest processes or RPCs execute after pause; late editor save under the barrier receives a clear read-only/disconnected refusal before acknowledging success; single-role S8 approval is rejected for whole-VM removal; `ResumeQuiescedRuntime` releases the barrier (`host_write_barrier_held=false`, `Phase=READY`), allows the subsequent file save to succeed, and rejects the late retry of the original destruction request (`WriteBarrierRequiredDetail` / `StaleInventoryDetail`); on an approved replacement, `verified_exportable_approvals` restore under their original slot identities alongside `native_session_id` and drafts while `blocking_approvals` and unverified active hosts fail closed unless enumerated in `OwnerLossDisposition` with mandatory whole-runtime `runtime_owner_approval_ref` | Joint pre-export fence + export-to-pause race + write-barrier + refusal/resume/late-retry + replacement fixture (`#644` / `#650`) |
| Q5 — Role-scoped fencing and successor view admission (F4, R2-H4, R3-H3) | The Developer loses its native session, and the Owner approves S8 `RecordSuccession` while the Technical Reviewer is mid-turn; the Developer's old revoked attachment calls `ResolveOrCreateRole` asking for a *fresh* grant; authorized human operator mints `EditorViewAdmissionToken` and attaches to successor | Only the Developer's `role_fencing_epoch` increments; old caller requesting a fresh grant without a valid `EditorViewAdmissionToken` returns `PERMISSION_DENIED` (`AdmissionTokenRequiredDetail`); authorized operator attaches cleanly to successor; the Technical Reviewer completes its turn uninterrupted; `UNVERIFIED` hosts set `enforcement_degraded=true` | Multi-role S8 succession + view-admission test |
| Q6 — Single-slot cross-view approval authority and read-only viewer enforcement (F5, R2-H4) | Guest runtime attempts `ResolveApproval`; native viewer attempts direct decision on human-only request; two human views concurrently submit conflicting answers with different keys while first native reply drops; a third submits mutated `scope_hash` | Guest call returns `PERMISSION_DENIED`; native viewer displays read-only without deciding (per qualified host driver); mutated `scope_hash` returns `ApprovalScopeMismatchDetail` inside the single lock; both human views see shared `UNKNOWN` until readback commits one verdict and never forward a second decision | Cross-view approval race + viewer isolation test |
| Q7 — Multi-resource transaction watch replay and full-scope post-compaction approval recovery (F6, R2-H6, R3-C2) | One atomic transaction updates two watched resources at `store_revision=R` and client disconnects after `(R, 1)`; separately, operator disconnects before an approval is raised whose short `action_summary` matches two plausible targets, history compacts, and operator reconnects | Reconnecting with `<collection>:R:1` delivers `(R, 2)` without loss; after `RESET`, `ListApprovals` returns the exact `canonical_action_payload` / `immutable_scope_artifact_ref` bound to `expected_scope_hash` distinguishing the exact target and resumes `WatchApprovals` from `list_revision` across gRPC and SSE | Dual-facade watch replay, compaction, and scope-inspection test |
| Q8 — Canonical egress precedence, kit/listener inputs, `/repos` vs. `/repos/items`, unmasked same-rank tie, and concurrent rule edits (F7, R2-M1, R2-M2, R3-C3, joint `WSB-Q10`) | Load kit `WSB-002` `ALLOW` inputs and a per-sandbox `runtime/<id>` host-listener rule (`localhost:<sandbox_port>` scoped `--sandbox <name>`); test `kit DENY` + `runtime ALLOW`; separately test an **unmasked** same-rank tie between two `runtime ALLOW` rules with no higher `DENY`; test `EXACT` path `/repos` against `/repos/items` plus an unsupported query/glob feature; send two concurrent `UpsertPolicyRule` calls with the same `expected_etag`; verify Docker proxy logs, OTLP spans, and host recovery records stay in distinct retention stores | Effective listener rule, per-runtime sandbox identity/fencing, and observed allow/deny outcome are verified independently; `CheckPolicy` and host proxy return identical winner on `kit DENY` and the unmasked same-rank tie; `/repos` exact rule does not match `/repos/items`; unsupported rule features return `INCOMPLETE_COVERAGE_UNSUPPORTED_RULE_FEATURE`; second concurrent `UpsertPolicyRule` fails with `ABORTED`; live `kit/*` edits fail with `ImmutableFieldDetail` | Joint pinned-`sbx` policy parity, listener-rule, exact-path, unmasked-tie, and etag test (`#644` / `#650`) |
| Q9 — Pre-commit audit, preserved-failure override, `noblefactor-agents` offline-Owner preauthorized topic push, and GitHub strict target-freshness merge flow (F8, R2-H1, R3-H1, R4-GitHub, `WSB-006`) | Walk full sequence: (a) matching `FAIL` receipt blocks `GitCommit`, (b) `RecordOwnerGateOverride` allows commit while preserving the original `FAIL` verdict immutably, (c) restaging during audit invalidates pre-commit receipt, (d) guest `star`/`gh` attempts a direct branch push or Git Data API write while raw guest `git push` bypasses `git-recovery`, then **with the Owner's laptop/iPad disconnected** an already-authorized topic-branch `GitPush` runs through host `git-recovery` (`noblefactor-agents`) with active grant, `expected_old_oid`, and NO closing review receipt (plus separate faults testing pre-dispatch failure vs. lost network reply after dispatch), (e) an ordinary PR falls behind `develop`, is blocked by GitHub ruleset `12426847` (`strict=true` on `quality-gate`), merges `develop` (never rebase), re-passes required `quality-gate` (plus the `test-macos`, `test-windows (windows-11-arm)`, and `test-windows (windows-2025)` checks the repository ruleset requires), and becomes merge-eligible again, and (f) when invoking `VerifyIntegrationGate` (locally or via a future required `devlore-verification-gate` GitHub check), an unrelated local restage after closing review still accepts a matching squash while a moved base or altered tree fails closed | Guest `star`/`gh` and raw guest `git push` cannot push or mutate repository refs (host proxy never injects push credentials onto raw guest `git push`); preauthorized host `GitPush` succeeds under `noblefactor-agents` even while the Owner's device is disconnected, fails closed before dispatch if GitHub/publisher/grant is unavailable, and retains objects with `push_outcome=UNKNOWN` on a lost reply after dispatch; GitHub ruleset `12426847` enforces strict target freshness on protected merges; GitHub requires all four platform checks on the pushed head; and optional `VerifyIntegrationGate` checks receipts/trees independently of live local restages | Push-to-merge + `noblefactor-agents` custody + offline-Owner push + GitHub strict-branch + override gate suite |
| Q10 — Local vs. portable VM names, `environment_id` → host-reserved `<= 20`-char tunnel handoff at `#1000+`, default vs. second-device backends, and `StartupReadinessStatus` gate (F10, R2-M3, R3-C5, joint `WSB-001`/`004`/`005`/`007`, `WSB-Q1`, `WSB-Q7` & `WSB-Q8`) | Provision local dotted `sandbox_name` (`NobleFactor.noblefactor-engprod.1024`) and `--cloud` hyphen-only `portable_runtime_name`; invoke `EnsureEditorBackend` passing `EditorBackendSpec` (`environment_id` + provider/backend inputs, letting the host derive `environment_identity_key`) for default shared backend (`d0`) plus independent desktop (`d1`) and second-device iPad (`i1`) backends on a 4-digit schedule (`#1024`), a pre-schedule D1 environment with empty `schedule_key`, a forced local hash collision, and a pre-registered inactive foreign relay tunnel under a different `relay_tunnel_id`; launch an agent role concurrently with slow or failed `lifecycle@1` startup | Every host-returned `instance_name` stays `<= 20` ASCII chars even at `#1024` (`WSB-Q7`); `TunnelNameReservation` refuses to adopt the foreign inactive relay tunnel, advances `collision_salt` within 20 characters, binds `(provider_account_id, instance_name, relay_tunnel_id, environment_identity_key)`, hashes `epic_or_feature_key`/`environment.meta.uid` for D1, serves multi-device traffic on `d0` while attaching a second device cleanly on independent `d1`/`i1` (`WSB-Q8`), and gates protected role work until `startup_readiness.ready_for_protected_work == true` with recorded `base_layer_commit_oid` and `devlore_version` (surfacing `failed_step` on delayed or failed startup hook, `WSB-Q1`) | Joint naming handoff + `#1000+` + second-device attach + relay collision + `StartupReadinessStatus` test (`#644` / `#650`, `WSB-Q1`/`Q7`/`Q8`) |
| Q11 — Shared-service failed upgrade, writable post-swap rollback, and post-rollback durable write via DevLore `service.Resource` (F11, R2-M4, R3-C6, R4-RollbackWrite) | DevLore `plan.logon` executes the proposed workstation-service upgrade graph over bare-named `service.NewResource(env, "", "workstation-cp")`, saves read-only `snapshots/store_vN_revR`, swaps `current` to `store_vN+1`, fails post-swap `HealthCheck`, rolls back to a fresh writable clone `store_vN_rollback_<op_id>`, and issues one live durable write (`store_revision = R + 1`) while a schedule sandbox runs | DevLore stops `vN+1`, keeps `snapshots/store_vN_revR` permanently read-only and intact, atomically points `current` to writable `store_vN_rollback_<op_id>`, restarts `vN`, preserves zero-loss checksums across all bindings/grants/approvals/recovery points/protected file versions/overrides without incrementing fencing epochs, and commits the post-rollback durable write (`store_revision = R + 1`) cleanly | DevLore post-swap rollback + post-rollback write fault-injection test |
| Q12 — Idle reaper stability, turn-exact delayed stop, and guarded `StopScopedTarget` preconditions (I5, F9, R2-H5, R3-C4) | Idle timeout expires on a running sandbox; send delayed `StopScopedTarget(TURN, expected_native_turn_id="turn-A")` after `turn-B` starts; send `StopScopedTarget(RUNTIME)` with stale `expected_target_etag` and `StopScopedTarget(ENVIRONMENT)` without `owner_approval_ref` through both gRPC and REST | Idle reaper sets `desired_state=STOPPED` (`IDLE_TIMEOUT`) without reconciler fight; delayed stop for `turn-A` leaves `turn-B` running (`TurnObsoleteDetail`); stale `expected_target_etag` returns `ABORTED` and missing retirement approval returns `FAILED_PRECONDITION` across both facades | Lifecycle controller + dual-facade scoped-stop test |
| Q13 — `.git` host-escape and secret boundary enforcement (CP4, CP5) | Guest root attempts to modify dedicated host lender/clone `.git/hooks`, `core.fsmonitor`, recovery refs, or send a placeholder secret to a non-allow-listed host | Host lender/clone and recovery refs remain bit-for-bit unchanged; host proxy denies egress (`DENIED` `NetworkEvent`), injects no real secret, and emits no secret values to logs or OTLP | Host isolation and secret redaction security test |

## 11. Risks and open choices

| Risk or open item | Related decision | Impact if unresolved | Owner and required qualification |
| --- | --- | --- | --- |
| Live `workstation-gateway` transport selection and per-runtime identity qualification on pinned `sbx` (`host.docker.internal:<sandbox_port>` + epoch cred vs. virtio-vsock) | [WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers), `WSB-010` | Transport availability, per-sandbox `--sandbox <name>` listener scoping, and cross-sandbox / retired-VM isolation must be proved on the workstation's pinned `sbx` release before G2 | A1 (`#517`) and `#650`; qualify with joint Q1/Q8/`WSB-Q10` on pinned `sbx` |
| Off-box iPad wake, view admission, barrier release, Git grants, overrides, and approval transport (`access-router`) | [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability), [WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers), D2 | Running sandboxes work from an iPad while the laptop sleeps, but waking a `STOPPED` sandbox and submitting human `ResolveApproval`, `MintViewAdmissionToken`, `ResumeQuiescedRuntime`, `GrantGitAuthorization`, or `RecordOwnerGateOverride` calls from an iPad require the authenticated off-box router | A1 (`#517`) and A4 (`#520`); qualify before G2 |
| Native attachment fencing & read-only approval enforcement under shared guest `sudo` (separate from host-enforced data-loss protection) | [WCP-008](1-control-plane.decisions.md#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers), D3 | All four native hosts currently start `UNVERIFIED` (`enforcement_degraded=true`); guest `sudo` inside a shared VM can bypass guest-resident drivers unless agent execution drops `sudo` or mediation moves host-side (affects approval-dependent workflows and attachment revocation; does not weaken host-enforced Git/draft retention) | Agent hosts (`#459`) with A1 (`#517`); qualify or explicitly report `UNSUPPORTED` per pinned host |
| Optional required GitHub check for DevLore closing-review receipts (`devlore-verification-gate`) | [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host) | GitHub ruleset `12426847` enforces `strict=true` on `quality-gate` (verified 2026-12-01), which guarantees target freshness but does not itself check a DevLore `VerificationReceipt`; if receipt enforcement at GitHub's merge button is later desired, `devlore-verification-gate` must be implemented and added per [Branch protection §3.2](../../github-branch-protection.md#only-require-checks-that-run-on-pull-requests) | A3 (`#519`) and Owner disposition |
| Kit `network-policy@1` `DENY`, host-listener exception, and exact/glob/query L7 enforcement on pinned `sbx` version | [WCP-007](1-control-plane.decisions.md#7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability), `WSB-002`/`010` | Precedence between kit `DENY` and runtime `ALLOW`, per-sandbox listener rule isolation, startup deny-rule timing (`sbx v0.55.0+`), and exact/glob/query selector support must match real proxy behavior before enforcement claims | A4 (`#520`) and `#650`; qualify on pinned `sbx` release before G2 |
| Per-host native conversation durability, pre-export producer fencing, and Native State Export Adapters (`agy`, `claude`, `codex`, `opencode`) | [WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances), D3, `WSB-009` | All four hosts start `UNVERIFIED`, causing planned `ReplaceRuntime` to fail closed until persistent volumes or pre-export producer-fenced export/import adapters (`NativeStateExportManifest` + post-pause generation check) are qualified per host | Agent hosts (`#459`) with A1 (`#517`); qualify per pinned host release |
| Enforced `HOST_MANAGED_WORKTREE` host/guest boundary, host write-time intercepting draft mount (including temp-file-rename), and `:ro` additional mounts against guest `sudo` | [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [WCP-009](1-control-plane.decisions.md#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host), `WSB-003`/`008` | Local Git recovery tests verified storage mechanics as one OS user; live guest-root isolation for primary + additional `HOST_MANAGED_WORKTREE` mounts, host FUSE/VFS write-time interception of atomic temp-file-rename saves under `ProtectedDraftPolicy`, `:ro` `additionalWorkspaces`, and kit `git` shim (`amend`, `stash` select/drop) / VS Code `git.path` ergonomics require pinned-`sbx` qualification | A2 (`#518`) with `#458` and `#650`; qualify host/guest boundary before G2/G4 |
| VS Code tunnel OAuth scopes and subscription sign-in persistence across `sbx rm` | [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability), `WSB-006`/`007` | Actual GitHub OAuth scopes granted to `Start-CodeTunnel`, non-push `noblefactor-agents` dynamic token rotation via `sbx secret`, and persistent kit volumes vs. manual device-code re-login require live qualification | A4 (`#520`) and `#650`; live OAuth and volume qualification |
| Proposed DevLore workstation-service dual-slot upgrade graph and `sbx` provider | [WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener), D6 | Existing DevLore `service` provider handles OS start/stop via bare names (`"workstation-cp"`) but does not yet provide read-only snapshot + writable rollback slot orchestration or `sbx` provider resources | DevLore lifecycle owner (`NobleFactor/devlore-cli`) with A4 (`#520`) ahead of Wave 5 |
| Branch and sibling-RFC cross-reference coordination (`kits/workstation/README.md` and `docs/architecture/workstation/2-sandbox.md`) | Step 2 cross-reference tracking | `kits/workstation/README.md` resides on `feature/sandboxed-workstation` and `docs/architecture/workstation/2-sandbox.md` is being drafted under `#649`/`#650`; reciprocal file links in `index.md` must land once those branches merge to `develop` | A1 (`#517`) / `#649`/`#650` owners |

## 12. Glossary

| Term | Meaning |
| --- | --- |
| Approval decision slot | Single lockable control-plane record keyed by `(environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)` (excluding `scope_hash`) storing `expected_scope_hash` and full `canonical_action_payload` / `immutable_scope_artifact_ref` |
| Binding revision | Monotonic integer on a `RoleBinding` validated before every attachment, submission, approval, or succession |
| Candidate tree OID | Immutable Git tree OID (`git write-tree`) captured from the host staged index during a pre-commit audit before the commit object exists |
| Developer | The role that designs, plans, and implements a schedule's work, with the role key `developer`. The developer's laptop, command-line tools, and SSH key in this design belong to the person who operates the workstation, not to this role |
| Dual facade | Serving Protobuf-defined gRPC and curl-native REST/JSON + SSE over one local HTTP/2 broker listener backed by one Go core |
| Editor view admission token | Single-use host-signed token (`EditorViewAdmissionToken`) minted strictly outside guest write reach by `OPERATOR_HUMAN` / `access-router` to admit a human view to a successor role binding |
| Environment | Durable schedule-scoped (or pre-schedule D1) logical identity owning at most one active `SandboxRuntime`, a `runtime_fencing_epoch`, and three role bindings, keyed `developer`, `reviewer`, and `auditor` |
| Git authorization grant | Explicit Owner-issued record (`GitAuthorizationGrant`, bounded branch grant or exact-candidate one-shot approval) authorizing `GitCommit` or topic-branch `GitPush` independently of host credential possession |
| Host write barrier | Host-enforced VM pause/stop and read-only mount lock held from final `RuntimeDestructionInventory` capture through destruction (or explicit Owner release via `ResumeQuiescedRuntime` permanently invalidating that inventory revision) so no guest editor save can succeed after verification |
| Native state export adapter | Pre-pause component of each mediating host driver (`Agent hosts #459`) invoked during `QuiesceRuntime` **after** fencing/stopping its native producer (`producer_fenced_before_export=true`) and **before** VM pause to flush session stores and serialize `APPROVAL_PENDING` records into a host-staged bundle + SHA-256 `NativeStateExportManifest` verified strictly on the host against `host_observed_post_pause_generation` after pause |
| Owner gate override | Independently recorded `OPERATOR_HUMAN` override (`OwnerGateOverride`) citing an exact preserved `FAIL`/`INCONCLUSIVE` `VerificationReceipt` without overwriting its verdict |
| Preservation receipt | Host-verified record (`captured_under_write_barrier=true` for teardown) proving that acknowledged Git recovery points and host-retained permanent-draft versions reside outside an outgoing microVM disk |
| Protected file version | Host-retained immutable copy (`ProtectedFileVersion`) of a designated permanent untracked draft (`#458`) captured outside guest write reach on first non-empty write or atomic temp-file-rename creation and before any destructive overwrite, rename-over, or deletion completes |
| Role attachment grant | Host-signed short-lived token verified by the mediating host driver to enforce `role_fencing_epoch` revocation and read-only approval presentation |
| Role fencing epoch | Per-role monotonic authority counter (`RoleBindingStatus.role_fencing_epoch`) incremented only on S8 single-role succession so healthy sibling roles continue uninterrupted |
| Runtime fencing epoch | Environment-wide monotonic authority counter (`EnvironmentStatus.runtime_fencing_epoch`) incremented only on whole-runtime replacement (`ReplaceRuntime`) |
| Startup readiness status | Explicit readiness and provenance gate (`StartupReadinessStatus`) confirming concurrent Docker `lifecycle@1` base-layer deployment (`base_layer_commit_oid`), tool updates (`devlore_version`), `git` shim setup, and `workstation-gateway` handshake completed before protected work begins |
| Store revision and event ordinal | Monotonic 64-bit control-plane transaction counter paired with a 1-based intra-transaction event ordinal for gap-free multi-resource collection watch resume |
| Workstation gateway (`workstation-gateway`) | Stable guest logical endpoint (`Hop 2g`) backed on the sandbox host by a per-runtime authenticated listener (`host.docker.internal:<sandbox_port>` + epoch-bound credential or hypervisor virtio-vsock) bound strictly to `(environment_id, runtime_id, runtime_fencing_epoch)` that completes recovery writes locally and fails closed on remote outage |

## 13. Delivery references

- Workstation subfolder index: [Workstation architecture](index.md).
- Parent design and roadmap: [Agentic developer workstation](../agentic-developer-workstation.md), [Agentic developer workstation decisions](../agentic-developer-workstation.decisions.md), and [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md).
- Companion decision records: [Workstation control plane decisions](1-control-plane.decisions.md).
- Sibling workstation sandbox design (reconciled interfaces): [Draft the workstation sandbox architecture RFC (`NobleFactor/noblefactor-engprod#649`)](https://github.com/NobleFactor/noblefactor-engprod/issues/649) and [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650) (`WSB-001`–`WSB-010`; reciprocal links to `docs/architecture/workstation/2-sandbox.md` deferred in `index.md` until merged to `develop`).
- Branch-protection policy and ruleset evidence: [Branch protection §2.1](../../github-branch-protection.md#21-protected-branch-rules) and [Configuration evidence §6](../../github-branch-protection.md#6-configuration-evidence).
- DevLore broker, service provider, and resource specifications: [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md), [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md), [Resource Management](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/4-resource-management.md), [DevLore resource parser `pkg/op/resource.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/resource.go#L508), [DevLore service provider `resource.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/provider/service/resource.go#L233-L250), and [DevLore service URI test `product_type_test.go`](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/pkg/op/provider/service/product_type_test.go#L33-L43).
- Owning Epic, Feature, Schedule, and Tasks: [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514), [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643), [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642), Step 1 [Draft the workstation control-plane architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#646`)](https://github.com/NobleFactor/noblefactor-engprod/issues/646), Step 2 [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644), and Step 3 [Produce the workstation control-plane implementation roadmap (`NobleFactor/noblefactor-engprod#645`)](https://github.com/NobleFactor/noblefactor-engprod/issues/645).
- Execution plans: [Plan: Draft the workstation control-plane architecture RFC and decision companion](../../plans/doc/646-draft-control-plane-rfc.md) (complete at `9c30195`) and [Plan: Revise workstation control-plane design for Codex review findings and align cross-references](../../plans/doc/644-design-control-plane.md).
- Prototype branch coordination: `kits/workstation/README.md` (currently on `feature/sandboxed-workstation`, e.g., at `be8d8cfbc114`, and absent from `develop`; cross-references tracked as a merge-coordination dependency).
- Cooperating implementation Features: [Developer control and schedule continuity (`NobleFactor/noblefactor-engprod#517`)](https://github.com/NobleFactor/noblefactor-engprod/issues/517), [Protected workspaces and cross-platform execution (`NobleFactor/noblefactor-engprod#518`)](https://github.com/NobleFactor/noblefactor-engprod/issues/518), [Continuous compliance and exact-snapshot commit gate (`NobleFactor/noblefactor-engprod#519`)](https://github.com/NobleFactor/noblefactor-engprod/issues/519), [Engineering-service operations and recovery (`NobleFactor/noblefactor-engprod#520`)](https://github.com/NobleFactor/noblefactor-engprod/issues/520), [SBX requirements (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458), and [Agent hosts (`NobleFactor/noblefactor-engprod#459`)](https://github.com/NobleFactor/noblefactor-engprod/issues/459).
