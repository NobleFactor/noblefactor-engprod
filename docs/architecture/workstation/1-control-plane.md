---
title: "Workstation control plane"
type: RFC
status: Draft
created: 2026-11-29
updated: 2026-11-29
---

<a id="workstation-control-plane"></a>

# Workstation control plane

[Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Decision records](1-control-plane.decisions.md)

This RFC specifies the control-plane resource model, service contracts, wire facade, and SBX integration boundaries for the [agentic developer workstation](../agentic-developer-workstation.md). It defines a declarative, Protobuf-first control plane hosted as a dual gRPC and REST/SSE facade on DevLore's local HTTP/2 broker listener, preserving DevLore's SSH remote execution leg, OpenTelemetry eventing, and accepted workstation boundaries W1 through W3.

This is a draft architecture proposal for formal review under [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642). Unresolved choices remain `proposed` in the [decision companion](1-control-plane.decisions.md) until explicitly approved by the Owner.

## 1. Problem and goals

The [agentic developer workstation](../agentic-developer-workstation.md) defines what the system must do—five persistent specialist roles (`Designer`, `Planner`, `Coder`, `Compliance auditor`, and `Reviewer`) running inside a schedule-scoped Docker Sandboxes (`sbx`) microVM, reached from desktop and iPad editors across PR cycles, disconnects, and disaster recovery—while intentionally leaving concrete resource schemas, wire interfaces, SBX policy/credential boundaries, and DevLore lifecycle adoption open under [D6](../agentic-developer-workstation.decisions.md#d6). Without a single control-plane contract, local prototypes (`Start-AgentSession`, `Start-CodeTunnel`, `New-CodeWorkspace`, and per-repository `sbxenv.yaml` files on `feature/sandboxed-workstation`) risk diverging from DevLore's broker architecture and creating competing lifecycle managers, duplicated native sessions, unsafe `.git` mounts, or incompatible transport stacks at Wave 5.

### 1.1 Role assignments

Per [Engineering process: roles and responsibilities](../../engineering/process.md#roles-and-responsibilities): Owner is David Noble (final decision authority across design, roadmap, and approvals); Participant (Designer) is Antigravity (authoring the draft RFC, decision companion, and later roadmap inputs under [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643)); Reviewers will be assigned by the Owner for formal review in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644); Observers: none.

### 1.2 Goals and traceability

| ID | Control-plane goal | Observable result | Parent requirement |
| --- | --- | --- | --- |
| CP1 | Separate durable environment identity from disposable microVM runtimes | Replacing or stopping an SBX microVM preserves schedule identity, role bindings, fencing epoch, and durable work | R2, W4 |
| CP2 | Enforce fail-closed single-session role bindings | Concurrent opens, restarts, and lost creation replies never create duplicate native sessions; unresolved outcomes stay visibly blocked | R1, R3, I2, W2 |
| CP3 | Preserve the editor access boundary | Interactive human views enter through authenticated editor backends inside SBX; native agent endpoints remain private to the guest and no raw PTY rides the control plane | R4, W1 |
| CP4 | Govern SBX workspaces, `.git` isolation, and dirty teardown | All four SBX workspace modes are modeled explicitly; host `.git` hooks/config are protected and teardown refuses silent loss of uncommitted or unpushed work | R2, A2 (`#518`), `#458` |
| CP5 | Separate host-proxy secret injection from guest subscription logins | Raw API keys never enter guest environment variables; egress policy is layered, testable, and auditable | R1, R9, A4 (`#520`) |
| CP6 | Enforce restore-first recovery and mandatory fencing | Routine faults restore the original native session ID; Owner-approved succession activates only after the old runtime and binding are fenced | R1, R2, W3, I6, S8 |
| CP7 | Align with DevLore's broker and resource model | One transport-agnostic Go core serves Protobuf-defined gRPC and curl-native REST/SSE over DevLore's local HTTP/2 broker listener, with SSH remote execution and OTLP telemetry | R8, D6 |

## 2. Constraints

The control plane operates within settled architectural, platform, and organizational boundaries:

- **Accepted workstation boundaries (W1–W3):** Human views reach role sessions through editor backends inside SBX rather than direct client-to-agent connections ([W1](../agentic-developer-workstation.decisions.md#w1)); native host servers (`agy`, `claude`, `codex`, `opencode`) own their assigned 1:N sessions and delegated children while the control plane owns server lifecycle and durable bindings ([W2](../agentic-developer-workstation.decisions.md#w2)); and original native sessions are restored before Owner-approved succession, which requires fencing the prior runtime and binding ([W3](../agentic-developer-workstation.decisions.md#w3)).
- **Proposed workstation boundaries (W4–W5):** One durable schedule-scoped environment binds to at most one active SBX runtime across PR and device lifetimes ([W4](../agentic-developer-workstation.decisions.md#w4)); evidence capture, provenance catalog, and scoped retrieval live outside schedule sandboxes with a protected local capture spool inside the durable workspace ([W5](../agentic-developer-workstation.decisions.md#w5)).
- **DevLore broker rulings (2026-10-21 through 2026-10-24):** Per [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) and [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md), the local app-to-broker leg uses HTTP/2 cleartext (`h2c`) over a Unix domain socket or Windows named pipe authenticated by OS peer credentials; the remote HTTP/2-over-TLS leg was withdrawn in favor of SSH using the user's SSH client configuration with no broker installed on remote machines; operational events emit via OTLP (`:4317` gRPC or `:4318` HTTP) orthogonal to console streams; and the broker holds no passwords, keys, or tokens.
- **Docker Sandboxes (`sbx`) realities:** Each `sbx` instance wraps a microVM (Apple Virtualization Framework on Apple Silicon macOS; KVM on Linux) with its own kernel, private Docker daemon, host-side daemon (`sandboxd`), and host-side egress proxy (`gateway.docker.internal:3128`) enforcing deny-by-default networking. `sbx stop` retains the VM filesystem while `sbx rm` destroys all VM-local state except host files and persistent kit volumes. Kit descriptors use `schemaVersion: "3"` (`com.docker.sandbox/sbx@1`, `network-policy@1`, `lifecycle@1`) and environment files use `schemaVersion: "1"` (`sbxenv.yaml`). Sandbox names allow 2 to 63 ASCII letters, digits, hyphens, or periods (no periods with `--cloud`, and `default` is reserved), so raw schedule keys (`<owner>/<repository>#<number>`) cannot serve verbatim as sandbox names.
- **Authority and platform limits:** GitHub remains the sole source of truth for issues, schedules, scenarios, source code, and PRs. Initial physical deployment targets existing Mac mini and Minisforum hardware (the Minisforum sharing capacity with centralized logging) using hosted models; local inference remains separate under [Local inference and capacity qualification (`NobleFactor/noblefactor-engprod#515`)](https://github.com/NobleFactor/noblefactor-engprod/issues/515).

## 3. Context and scope

The workstation control plane sits between developer/automation callers, host-side SBX runtimes, and shared engineering services. It owns lifecycle orchestration, durable runtime bindings, workspace attachment governance, network/credential policy projection, and operation reconciliation. It does not replace GitHub planning, does not proxy interactive editor terminals, and does not embed agent conversation storage.

| Neighboring system or owner | Responsibility boundary | Interface with workstation control plane |
| --- | --- | --- |
| Developer CLI, TUI, and automation callers | Invoke lifecycle, inspection, policy, and recovery operations | Local HTTP/2 dual facade (gRPC or REST/SSE) on DevLore Broker |
| Desktop VS Code and iPad browser editors | Render workspace files, source diffs, and role terminal views | Connect to `EditorBackend` inside SBX via outbound dev tunnels (W1); never attach to native agent endpoints directly |
| GitHub | Authoritative source for issues, schedules, plans, repositories, and PRs | Queried via `star github` for schedule metadata; referenced by key, never duplicated as a second backlog |
| Host `sandboxd` and SBX microVMs | Provision microVMs, host virtiofs mounts, private Docker daemon, and host-side egress/credential proxy | Driven by local executor or remote SSH-dispatched executor on the sandbox host |
| Native host servers (`agy`, `claude`, `codex`, `opencode`) | Own conversation history, turns, approvals, and delegated children inside the guest | Driven through common host drivers (Agent hosts, `NobleFactor/noblefactor-engprod#459`) on guest-local endpoints |
| Shared Evidence Archive (`NobleFactor/noblefactor-engprod#490`) | Own durable evidence catalog, originals, scoped retrieval, and checkpoints outside SBX | Receives incremental spool flush; control plane surfaces spool lag and blocks evidence-gated transitions on outage |
| OpenTelemetry Collector | Collect operational spans, logs, and diagnostics from every component | Receives OTLP from broker, executors, and guest tools orthogonal to control-plane console streams |
| DevLore (`NobleFactor/devlore-cli`) | Owns the broker, `authz` provider, `op.Resource` catalog, and execution-graph runtime | Hosts the control-plane listener, remote SSH execution leg, and steady-state `sbx` provider (D6) |

```mermaid
flowchart TB
    Caller["CLI, star, scripts, and local orchestrators"]
    EditorClient["Desktop VS Code and iPad browser"]
    GitHub["GitHub: schedules, issues, repos, PRs"]
    Archive["Shared Evidence Archive"]
    Collector["OpenTelemetry Collector"]

    subgraph CP["Workstation Control Plane on DevLore Broker"]
        Facade["Dual HTTP/2 Facade: gRPC + REST/JSON + SSE"]
        Core["Transport-agnostic Go Core and Reconciler"]
        Store[("Durable Bindings, Receipts, and Fencing Store")]
        Authz["Socket Peer Auth and authz Policy"]
        Facade --> Authz
        Authz --> Core
        Core --> Store
    end

    subgraph Host["Sandbox Host: local or remote over SSH"]
        Exec["DevLore Executor"]
        SbxD["Host sandboxd and Egress/Secret Proxy"]
        subgraph Guest["SBX MicroVM"]
            Ed["Editor Backend: Start-CodeTunnel"]
            Launcher["Guest Role Launcher: Start-AgentSession"]
            Hosts["Native Host Servers: agy, claude, codex, opencode"]
            Work[("Durable Workspace and Capture Spool")]
            Ed --> Launcher
            Launcher --> Hosts
            Hosts --> Work
        end
        Exec --> SbxD
        SbxD --> Guest
    end

    Caller -->|"Local UDS or Named Pipe h2c"| Facade
    Core -->|"Local socket or Remote SSH"| Exec
    Core <--> GitHub
    Core -->|"OTLP"| Collector
    Exec -->|"OTLP"| Collector
    EditorClient -->|"Outbound Dev Tunnel (W1)"| Ed
    Work -->|"Incremental Capture"| Archive
```

## 4. Solution strategy

Six architectural decisions define the steady-state control plane:

1. **Split durable `Environment` identity from replaceable `SandboxRuntime` instances.** A committed schedule (or pre-schedule design context per [D1](../agentic-developer-workstation.decisions.md#d1)) owns one durable `Environment` with a monotonic `fencing_epoch`. An `sbx` microVM is a replaceable `SandboxRuntime` bound to that environment. Stopping, recreating, or migrating a microVM never discards environment identity, role bindings, or operation history ([WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances)).
2. **Promote `Workspace` to a top-level resource covering all four SBX modes.** Modeling `DIRECT`, `HOST_WORKTREE`, `CLONE`, and `MOUNTLESS` workspaces independently of the VM accommodates boot-time virtiofs mount constraints, preserves dirty workspaces across sandbox teardown, enforces explicit `.git` host-escape defenses, and blocks teardown on unpushed commits as well as modified files ([WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation)).
3. **Use a transport-agnostic Go core behind a Protobuf-first dual HTTP/2 facade on DevLore's Broker.** Canonical `.proto` schemas generate typed Go/client contracts, `FieldMask` updates, and structured `google.rpc.Status` errors. One local HTTP/2 listener (`h2c` on Unix domain socket or Windows named pipe) serves gRPC for programmatic clients and curl-native REST/JSON plus `Last-Event-ID`-resumable SSE for operators and scripts, while remote host execution rides DevLore's SSH leg and events ride OTLP ([WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener)).
4. **Exclude direct client-to-agent PTY streaming from the control plane.** Honoring [W1](../agentic-developer-workstation.decisions.md#w1) and [W2](../agentic-developer-workstation.decisions.md#w2), the control plane manages `EditorBackend`, `HostServer`, and `RoleBinding` resources rather than proxying interactive PTYs or running a guest tmux multiplexer. Guest-side `Start-AgentSession` resolves bindings against the control plane's fail-closed state machine ([WCP-004](1-control-plane.decisions.md#4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries)).
5. **Persist operation intent before consequential effects and reconcile unknown outcomes.** Every create, start, stop, replace, or succession writes a durable `OperationReceipt` with an `idempotency_key` and `expected_binding_revision` before invoking `sandboxd` or a native host server. Lost replies enter explicit reconciliation rather than blind retry or silent replacement.
6. **Govern network egress and credentials outside the guest trust boundary.** Layered policies (`global` → `kit` → `sandbox`) execute in `sandboxd`'s host-side proxy with structured audit events, injecting host-resolved API secrets on the wire only for allow-listed hosts while managing subscription OAuth sign-in persistence explicitly ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability), [WCP-007](1-control-plane.decisions.md#7-default-to-passive-egress-auditing-and-define-off-box-control-plane-reachability)).

## 5. Components and interfaces

### 5.1 Control-plane topology and hops

The control plane preserves DevLore's three-hop communication model alongside the separate W1 human editing path:

| Hop | Endpoints | Transport and protocol | Authentication and authorization | What travels on this hop |
| --- | --- | --- | --- | --- |
| Hop 1 (Local dual facade) | CLI, `star`, scripts, local UI ⇄ DevLore Broker | HTTP/2 cleartext (`h2c`) over Unix domain socket (`0600`) or Windows named pipe | OS kernel peer identity (`SO_PEERCRED` / `getpeereid` / named-pipe token) enforced by Broker `authz` | gRPC unary and server-stream RPCs; REST/JSON requests; `Last-Event-ID` SSE watch and console streams |
| Hop 2a (Local execution) | DevLore Broker ⇄ local account Executor | Local Unix socket, named pipe, or socketpair | Account runner lease granted by `authz` | Signed `plan.logon` subgraphs and `sbx` lifecycle actions (`narration`, `output`, `control` frames) |
| Hop 2b (Remote SSH leg) | DevLore Broker ⇄ remote sandbox host Executor (for example, `media-server.localdomain`) | SSH using the user's SSH client config; no remote Broker installed | User SSH keys/agent; remote elevation by account policy | Self-contained executor bundle + signed subgraph on stdin; stderr `narration`; stdout JSON result; exit status |
| Hop 3 (Telemetry) | Any component ⇄ OpenTelemetry Collector | OTLP over gRPC (`:4317`) or HTTP (`:4318`); across SSH via Go SSH channel or `-R 4317` | Collector perimeter policy | Structured operational events, spans, network audit events, and diagnostics |
| Human editing path (W1) | Desktop VS Code / iPad browser ⇄ `EditorBackend` inside SBX | Outbound VS Code Remote Tunnel (or qualified D2 backend) | GitHub / editor tunnel authentication | Workspace files, source diffs, editor tasks launching `Start-AgentSession` inside the guest |

### 5.2 Resource and identity model

Every declarative resource carries `ResourceMeta` (`id`, immutable `uid`, `etag` for optimistic concurrency, `generation` vs. `observed_generation` for reconciliation visibility, `labels`, `annotations`, and timestamps) and separates desired `spec` from observed `status`.

| Resource | URI scheme (DevLore D6) | Lifetime | Authoritative owner | Key responsibility |
| --- | --- | --- | --- | --- |
| `Environment` | `workstation://env/<owner>/<repo>/<num>` | Schedule (or pre-schedule context) | Control plane | Durable logical identity, active runtime binding, `fencing_epoch`, and schedule reference |
| `SandboxRuntime` | `sbx://runtime/<host>/<sandbox_name>` | MicroVM instance (replaceable) | Control plane + `sandboxd` | Kit v3 + mixins, compute/private-Docker quotas, connectivity, lifecycle policy, VM phase and usage |
| `Workspace` | `workstation://workspace/<id>` | Independent (survives `sbx rm`) | Control plane + host/guest Git | Four SBX workspace modes, `.git` isolation policy, sync status, and unpushed-commit `DirtyState` |
| `EditorBackend` | `workstation://editor/<env_id>/<id>` | Device/editor backend lifetime | Control plane + editor service | Independent desktop/iPad tunnel/server instances, auth state, and `.code-workspace` generation |
| `HostServer` | `workstation://host/<env_id>/<host>` | Runtime daemon lifetime | Control plane + host driver | Shared `agy`, `claude`, `codex`, or `opencode` server health, version, and capability matrix |
| `RoleBinding` | `workstation://role/<env_id>/<role>` | Environment lifetime (across succession) | Control plane + native host | One authoritative native session per role with `binding_revision`, creation intent, and `SuccessionRecord` |
| `OperationReceipt` | `workstation://op/<op_id>` | Retained audit/reconciliation window | Control plane | Intent-before-action record, `idempotency_key`, expected revision, and observed outcome |
| `PolicyRule` | `sbx://policy/<scope>/<rule_id>` | Global or sandbox-scoped | Control plane + `sandboxd` proxy | Layered allow/deny egress rules, dry-run evaluation, and egress audit stream |
| `CredentialBinding` | `sbx://secret/<scope>/<name>` | Global or sandbox-scoped | Host secret store + proxy | Host-side secret reference mapped to placeholder/header injection on allow-listed hosts only |

#### Canonical Protobuf schema (control-plane contract)

```protobuf
syntax = "proto3";
package noblefactor.workstation.v1;

import "google/protobuf/duration.proto";
import "google/protobuf/field_mask.proto";
import "google/protobuf/struct.proto";
import "google/protobuf/timestamp.proto";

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

message WatchRequest {
  string filter = 1;
  string resume_token = 2;             // Monotonic seq / resource_version cursor (maps to SSE Last-Event-ID)
  bool send_initial_state = 3;
}

message WatchEvent {
  enum Type {
    TYPE_UNSPECIFIED = 0;
    ADDED = 1;
    MODIFIED = 2;
    DELETED = 3;
    BOOKMARK = 4;                      // Advances resume_token without resource payload
    RESET = 5;                         // Cursor compacted; client must re-List and resume
  }
  Type type = 1;
  string resume_token = 2;
  oneof resource {
    Environment environment = 3;
    SandboxRuntime runtime = 4;
    Workspace workspace = 5;
    EditorBackend editor_backend = 6;
    HostServer host_server = 7;
    RoleBinding role_binding = 8;
  }
}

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
  string target_host = 5;              // SSH host alias or "localhost" (Hop 2a vs. Hop 2b)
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
  uint64 fencing_epoch = 3;            // Monotonically incremented on replacement or succession (W3)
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
  uint64 fencing_epoch = 2;            // Must match EnvironmentStatus.fencing_epoch to retain authority
  string sandbox_name = 3;             // Valid SBX name derived from schedule_key (WCP-005)
  enum DesiredState {
    DESIRED_STATE_UNSPECIFIED = 0;
    RUNNING = 1;
    STOPPED = 2;
  }
  DesiredState desired_state = 4;

  // Boot-immutable fields (patch requires allow_recreate or explicit runtime replacement)
  string target_host = 5;
  string base_agent = 6;               // e.g., "shell" or workload kit agent ref
  KitRef kit = 7;                      // OCI kit v3 ref, e.g., "ghcr.io/noblefactor/workstation@sha256:..."
  repeated MixinRef mixins = 8;
  ComputeSpec compute = 9;
  repeated WorkspaceBinding boot_workspaces = 10;

  // Live-reconcilable fields (hot-applied via UpdateRuntime + FieldMask)
  NetworkPolicyOverride network_policy = 11;
  repeated CredentialBinding credential_bindings = 12;
  map<string, string> env = 13;        // Strictly non-secret environment variables
  ConnectivitySpec connectivity = 14;
  LifecyclePolicy lifecycle = 15;
}

message KitRef {
  string ref = 1;
  map<string, string> args = 2;        // Kit schemaVersion 3 arguments (for example, schedule key)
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
  uint32 host_port = 2;                // 0 selects an ephemeral loopback port
  string protocol = 3;                 // "tcp" | "http"
}

message LifecyclePolicy {
  google.protobuf.Duration idle_timeout = 1; // Writes desired_state=STOPPED with reason IDLE_TIMEOUT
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
    FENCED = 6;                        // Authority revoked; awaiting teardown
    TERMINATING = 7;
    FAILED = 8;
  }
  Phase phase = 1;
  string guest_hostname = 2;
  string vm_ip = 3;
  string ssh_endpoint = 4;
  repeated Condition conditions = 5;
  ResourceUsage usage = 6;
  google.protobuf.Timestamp last_heartbeat = 7;
}

message ResourceUsage {
  double cpu_cores_used = 1;
  uint64 memory_mib_used = 2;
  uint64 rootfs_mib_used = 3;
  uint64 docker_storage_mib_used = 4;
}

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
    CLONE = 3;                         // Isolated clone inside durable sandbox storage (host source RO)
    MOUNTLESS = 4;                     // In-guest clone from remote Git URL; no host checkout mounted
  }
  Mode mode = 1;
  string repository = 2;               // "<owner>/<name>"
  string host_path = 3;                // Required for DIRECT, HOST_WORKTREE, local CLONE
  string repo_url = 4;                 // Required for MOUNTLESS or remote CLONE
  string base_ref = 5;
  string branch = 6;
  GitIsolationPolicy git_isolation = 7;
  bool durable_across_rm = 8;          // True for schedule workspaces; false only for explicit scratch
}

message GitIsolationPolicy {
  bool protect_canonical_clone = 1;    // Canonical clone remains read-only for development writes
  bool block_host_git_hooks = 2;       // Prevents guest writes to host .git/hooks
  bool read_only_main_git_config = 3;  // Prevents core.fsmonitor or core.sshCommand host escape
  bool allow_push = 4;                 // Enforced at host proxy / credential boundary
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
  google.protobuf.Timestamp last_sync_time = 5;
}

message DirtyState {
  bool is_dirty = 1;                   // True when ANY count below > 0
  uint32 modified_files = 2;
  uint32 untracked_files = 3;
  uint32 unpushed_commits = 4;         // Guards against silent loss in CLONE and MOUNTLESS modes
  string diff_summary = 5;
}

message EditorBackend {
  ResourceMeta meta = 1;
  EditorBackendSpec spec = 2;
  EditorBackendStatus status = 3;
}

message EditorBackendSpec {
  string environment_id = 1;
  string runtime_id = 2;
  string provider = 3;                 // e.g., "vscode-tunnel", "code-server" (D2)
  string instance_name = 4;            // Separate instances enable simultaneous desktop + iPad clients
  string workspace_file_path = 5;      // Generated by New-CodeWorkspace under /home/agent/Workspace/
  bool desired_running = 6;
}

message EditorBackendStatus {
  enum State {
    STATE_UNSPECIFIED = 0;
    ABSENT = 1;
    STARTING = 2;
    AWAITING_LOGIN = 3;                // Device code emitted to Start-CodeTunnel log
    READY = 4;
    FAILED = 5;
  }
  State state = 1;
  string tunnel_uri = 2;               // e.g., "vscode-remote://tunnel+<name>/home/agent/Workspace/..."
  string browser_uri = 3;              // e.g., "https://vscode.dev/tunnel/<name>/..."
  uint32 connected_clients = 4;
}

message HostServer {
  ResourceMeta meta = 1;
  HostServerSpec spec = 2;
  HostServerStatus status = 3;
}

message HostServerSpec {
  string environment_id = 1;
  string runtime_id = 2;
  string host_name = 3;                // "agy", "claude", "codex", "opencode"
  string pinned_version = 4;
  bool desired_running = 5;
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
  map<string, string> capability_evidence = 4; // "demonstrated" | "untested" | "unsupported" (D3)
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
    FENCED = 5;                        // Superseded after Owner-approved succession (W3)
  }
  State state = 1;
  int64 binding_revision = 2;          // Validated on every attach, submit, approval, and succession
  uint64 fencing_epoch = 3;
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
  string owner_approval_ref = 3;       // Explicit Owner approval citation (S8)
  uint64 fenced_epoch = 4;
  string incident_summary = 5;
  repeated string context_gaps = 6;
  google.protobuf.Timestamp cutover_time = 7;
}

message OperationReceipt {
  string operation_id = 1;
  string idempotency_key = 2;
  string target_uri = 3;
  string action = 4;                   // e.g., "CreateRoleSession", "ReplaceRuntime", "StopHostServer"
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
    BASE_STANCE_UNSPECIFIED = 0;       // Inherits global daemon stance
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
    DENY = 2;                          // Explicit DENY wins over ALLOW at same or narrower scope
  }
  Effect effect = 3;
  string target = 4;                   // Hostname, wildcard ("*.tunnels.api.visualstudio.com"), or CIDR
  string protocol = 5;                 // "https", "http", "tcp", "udp"
  repeated uint32 ports = 6;
  google.protobuf.Timestamp expires_at = 7;
}

message CredentialBinding {
  string name = 1;                     // e.g., "anthropic-api", "github-token"
  string secret_ref = 2;               // Host-resolved ref: "sbx://...", "op://...", keychain ref
  repeated string allowed_hosts = 3;   // Proxy injects secret ONLY for requests matching these hosts
  oneof injection {
    string env_placeholder = 4;        // Synthetic placeholder in VM env swapped on wire by host proxy
    string http_header = 5;            // Header injected directly at host proxy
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
  string matched_rule_id = 7;
  bool secret_injected = 8;            // Audit boolean; secret value is never logged
}
```

#### Mutability and state-survival matrices

| `SandboxRuntimeSpec` field group | Mutability | Reconciliation behavior |
| --- | --- | --- |
| `labels`, `annotations`, `desired_state`, `network_policy`, `credential_bindings`, `connectivity.port_forwards`, `lifecycle` | Live-mutable | Reconciled in place via host `sandboxd` proxy reload or VM state transition without destroying VM disk state |
| `target_host`, `base_agent`, `kit`, `mixins`, `compute`, `boot_workspaces` | Boot-immutable | `UpdateRuntime` returns `FAILED_PRECONDITION` (`ImmutableFieldDetail`) unless caller explicitly requests runtime replacement (which fences the prior epoch first) |

| Guest and host state category | After `sbx stop` + start | After `sbx rm` (runtime replacement) | Durability owner |
| --- | --- | --- | --- |
| `Environment`, `RoleBinding`, `OperationReceipt`, `fencing_epoch` | Preserved | Preserved | Host-side control-plane store |
| Kit binaries (`Start-AgentSession`, `Start-CodeTunnel`, `New-CodeWorkspace`, CLIs, DevLore) | Preserved | Rebuilt from pinned OCI kit v3 | OCI registry + `kits/workstation` |
| Durable schedule workspace and capture spool | Preserved | Preserved when backed by durable storage/host mount; lost if stored only inside ephemeral VM disk | `Workspace` (`durable_across_rm=true`) + Archive spool |
| Ephemeral PR clone / unpushed commits inside VM disk | Preserved | Lost unless exported or refused by `DeleteRuntime` dirty guard | `WorkspaceStatus.dirty` guard |
| VS Code tunnel registration and agent subscription sign-ins (`/home/agent/.vscode/cli`, agent config dirs) | Preserved | Lost unless mapped to persistent kit volumes ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability)) | Kit persistent volume or re-login |
| Running processes (tunnel, VS Code Server, native agent daemons) | Stopped; restarted on start/attach | Stopped; recreated in replacement runtime | Reconciler + `lifecycle@1` + `Start-AgentSession` |

### 5.3 Service contracts

Six focused services cover the declarative resources and operational actions. Every mutating RPC accepts an `idempotency_key` (scoped to `(caller, method, key)` for 24 hours; identical key + differing request payload returns `INVALID_ARGUMENT`) and `etag` (or `expected_binding_revision`) for optimistic concurrency.

| Service | RPCs | REST/SSE projection on DevLore Broker HTTP/2 listener | Notes |
| --- | --- | --- | --- |
| `EnvironmentService` | `CreateEnvironment`, `GetEnvironment`, `ListEnvironments`, `UpdateEnvironment`, `RetireEnvironment`, `WatchEnvironments` | `POST/GET /v1/environments`, `GET/PATCH /v1/environments/{id}`, `POST /v1/environments/{id}:retire`, `GET /v1/environments:watch` (SSE) | `CreateEnvironment` returns an `OperationReceipt`; `RetireEnvironment` checks active runtimes and dirty workspaces |
| `RuntimeService` | `CreateRuntime`, `GetRuntime`, `ListRuntimes`, `UpdateRuntime`, `ReplaceRuntime`, `DeleteRuntime`, `WatchRuntimes` | `POST/GET /v1/runtimes`, `GET/PATCH/DELETE /v1/runtimes/{id}`, `POST /v1/runtimes/{id}:replace`, `GET /v1/runtimes:watch` (SSE) | `DeleteRuntime` takes `on_dirty` (`FAIL_IF_DIRTY` default, `PRESERVE_WORKSPACES`, `FORCE_DISCARD`) and `force_stop_servers`; `ReplaceRuntime` fences old epoch before activating new runtime |
| `WorkspaceService` | `CreateWorkspace`, `GetWorkspace`, `ListWorkspaces`, `AttachWorkspace`, `SyncWorkspace`, `InspectDirtyState`, `ExportDiff`, `DetachWorkspace`, `DeleteWorkspace` | `POST/GET /v1/workspaces`, `GET/DELETE /v1/workspaces/{id}`, `POST /v1/workspaces/{id}:attach\|sync\|detach\|export-diff` | `DetachWorkspace` and `DeleteWorkspace` fail with `FAILED_PRECONDITION` (`DirtyWorkspaceDetail`) if modified files, untracked files, or unpushed commits exist unless `force=true` |
| `RoleBindingService` | `EnsureEditorBackend`, `EnsureHostServer`, `StopScopedTarget`, `ResolveOrCreateRole`, `ReconcileRoleCreation`, `RecordSuccession`, `GetRoleBinding`, `ListRoleBindings`, `WatchRoleBindings` | `POST /v1/environments/{id}/editors:ensure`, `POST /v1/environments/{id}/hosts/{host}:ensure`, `POST /v1/environments/{id}/roles/{role}:resolve`, `POST /v1/environments/{id}/roles/{role}:succeed`, `GET /v1/environments/{id}/roles:watch` (SSE) | Direct programmatic contract backing `Start-AgentSession` and I1–I7/S8; returns native attach coordinates without opening a control-plane PTY |
| `PolicyService` | `GetEffectivePolicy`, `UpsertPolicyRule`, `DeletePolicyRule`, `UpsertCredentialBinding`, `DeleteCredentialBinding`, `CheckPolicy`, `StreamNetworkEvents` | `GET /v1/policy/effective`, `PUT/DELETE /v1/policy/rules/{id}`, `PUT/DELETE /v1/policy/credentials/{name}`, `POST /v1/policy:check`, `GET /v1/policy/events` (SSE) | `CheckPolicy` performs dry-run evaluation against global + kit + runtime layers; `StreamNetworkEvents` streams live egress decisions |
| `OperationsService` | `GetOperation`, `WaitOperation`, `ListOperations`, `CancelOperation` | `GET /v1/operations`, `GET /v1/operations/{id}`, `POST /v1/operations/{id}:wait\|cancel` | Tracks async microVM boot, teardown, clone, and role creation intent/outcomes |

#### Error semantics (AIP-193 aligned with DevLore Broker)

Errors carry structured `google.rpc.Status` details in gRPC trailers and an equivalent JSON error envelope on REST so callers never parse free-text error strings:

| gRPC code | HTTP status | When returned | Typed detail payload |
| --- | --- | --- | --- |
| `INVALID_ARGUMENT` | 400 | Invalid schedule key, invalid SBX name, shell string instead of argv, or `idempotency_key` reused with a different request fingerprint | `BadRequest` |
| `FAILED_PRECONDITION` | 400 | Dirty workspace or unpushed commits on delete/detach, patching boot-immutable fields without replacement, missing fencing before succession, or interrupted role creation blocking duplicate creation | `DirtyWorkspaceDetail`, `ImmutableFieldDetail`, `RecoveryBlockedDetail`, `FencingRequiredDetail` |
| `PERMISSION_DENIED` | 403 | Broker `authz` refuses requested account or secret scope, or egress blocked by global deny rule | `PolicyDeniedDetail` |
| `NOT_FOUND` | 404 | Unknown environment, runtime, workspace, role binding, or operation ID | `ResourceInfo` |
| `ALREADY_EXISTS` | 409 | Active resource already owns `id` without a matching `idempotency_key` | `ResourceInfo` |
| `ABORTED` | 409 | `etag` or `expected_binding_revision` optimistic-concurrency mismatch, or stale runtime returning with an old `fencing_epoch` | `ConcurrencyConflictDetail` |
| `RESOURCE_EXHAUSTED` | 429 | Host hypervisor CPU, RAM, disk, or VM-count budget exhausted | `QuotaFailure` |
| `UNAVAILABLE` | 503 | `sandboxd` restarting, remote SSH host unreachable, or native host server unreachable (never treated as proof of absence) | `RetryInfo` |

### 5.4 Wire protocol and DevLore broker alignment

The workstation control plane reuses DevLore Broker's listener model from [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) rather than introducing a parallel daemon or remote TLS stack:

- **One transport-agnostic Go core, two facades on one HTTP/2 listener:** All state transitions, locking, fencing, and reconciliation execute in an in-process Go core. On Hop 1 (local `h2c` over Unix domain socket or Windows named pipe), the HTTP/2 listener demultiplexes gRPC requests (by `Content-Type: application/grpc`) to the generated gRPC handlers and HTTP/JSON + SSE requests to the REST/SSE handlers over the exact same core.
- **Resumable watch streams via `seq` and `Last-Event-ID`:** Every watch event carries a monotonic `resume_token` backed by the Broker's append-only log (`events.ndjson`) and memory ring. gRPC clients supply `WatchRequest.resume_token`; `curl` and browser/script callers subscribe via `GET …:watch` with `Accept: text/event-stream` and reconnect using standard HTTP `Last-Event-ID`. Periodic `BOOKMARK` frames advance the cursor across quiet intervals; compacted cursors emit `RESET`.
- **Console, events, and results stay orthogonal:** Long-running SBX or Git subgraphs executed through Hop 2 emit stderr narration and stdout results on the Broker's run console stream (`GET /v1/runs/{id}/console`) while operational events, spans, and egress audit records emit natively to OTLP ([Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md)).
- **Why direct `AttachPty` is excluded:** Because W1 routes interactive terminals through `EditorBackend` inside SBX and DevLore's console stream keeps stdout/stderr separate (never merging them through a TTY), the control plane exposes no `AttachPty` RPC. Programmatic non-interactive commands ride DevLore's structured argv execution (`6.3-command-execution.md`), never shell strings.

### 5.5 Steady-state DevLore lifecycle interface (D6)

In steady state, DevLore owns lifecycle execution for workstation environments and shared services ([D6](../agentic-developer-workstation.decisions.md#d6)). Workstation domain resources project onto DevLore's URI-based resource model ([Resource Management](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/4-resource-management.md)):

- **Sealed provider resources:** A DevLore `sbx` provider (in `NobleFactor/devlore-cli`) declares sealed `op.Resource` types embedding `op.ResourceBase` for `sbx://runtime/...`, `workstation://env/...`, `workstation://workspace/...`, and `sbx://policy/...`, participating in `ResourceCatalog` (`Discover`, `GetOrCreate`, `Resolve`, `Shadow`) and trace receipts.
- **Plan-time intent vs. runtime discovery:** Graphs planned for an environment record pending resource intent and carry the `ResourceCatalog` slice inside signed `plan.logon` subgraphs. On the target host (local or remote over SSH), the executor verifies pre-flight claims, reconciles live `sandboxd` observations as `op.Observation` results, and records compensable receipts (for example, releasing newly provisioned temporary resources if a boot graph unwinds, while never auto-destroying a dirty workspace).
- **Single-authority binding store:** Prototype guest records (such as `Start-AgentSession`'s `session.json` layout) and DevLore lifecycle operations share the same logical `RoleBinding` and `OperationReceipt` fields so the control-plane contract stays identical whether driven locally or through DevLore's graph executor.

## 6. Runtime and development workflow

### 6.1 Startup and attachment (I1, I2, and eight startup combinations)

Opening a role from an editor follows [I1](../agentic-developer-workstation.md#i1-prepare-the-environment-and-editor) and [I2](../agentic-developer-workstation.md#i2-create-or-resume-a-role-including-concurrent-opens) with fail-closed serialization matching the locking invariants prototyped in `Start-AgentSession`:

1. **Prepare environment and editor (I1):** Caller invokes `CreateEnvironment` / `EnsureEditorBackend`. The control plane checks `EnvironmentStatus.phase` and `active_runtime_id`, reuses a `READY` runtime, joins an in-flight `PROVISIONING` operation, or starts a confirmed `STOPPED` runtime. It ensures durable workspaces are mounted, starts `Start-CodeTunnel` (or the qualified D2 editor backend), and generates the schedule `.code-workspace` file (`New-CodeWorkspace`) without starting any role server yet.
2. **Ensure native host server (serialized per `(environment_id, host_name)`):** When an editor task opens a role profile, the guest launcher calls `EnsureHostServer` under the per-host lock. It probes live daemon state before starting a server, preventing competing daemons across the eight `(Editor, Daemon, Binding)` startup combinations in [agentic-developer-workstation.md §6.3](../agentic-developer-workstation.md#eight-stable-startup-combinations).
3. **Resolve or create role binding (serialized per `(environment_id, role)`):** The launcher calls `ResolveOrCreateRole` with the host's live session inventory:
   - If `RoleBindingStatus.state == NEVER_CREATED` and inventory has zero matching sessions, the control plane writes `OperationReceipt(PENDING)` and transitions `RoleBinding` to `CREATION_PENDING` **before** asking the host server to create a native session with the approved initialization prompt (carrying the assignment marker and SHA-256 digests of `commandments.md` and the role page). After native confirmation and inventory readback, it commits `BOUND` with `binding_revision + 1`.
   - If `RoleBindingStatus.state == BOUND`, it verifies the recorded `native_session_id` exists in inventory (resuming if stopped/unloaded) and returns attach coordinates (`native_session_id`, `working_directory`, `binding_revision`).
   - If `RoleBindingStatus.state == CREATION_PENDING`, or inventory disagrees with the saved binding (missing session, duplicate assignment, or altered assignment title), the control plane **fails closed** (`FAILED_PRECONDITION` / `RecoveryBlockedDetail`) and enters `ReconcileRoleCreation` rather than creating a second conversation.

```mermaid
sequenceDiagram
    participant ViewA as Desktop Editor Profile A
    participant ViewB as iPad Editor Profile B
    participant CP as Control Plane and Role Lock
    participant Host as Native Host Server
    ViewA->>CP: ResolveOrCreateRole(env, coder)
    ViewB->>CP: ResolveOrCreateRole(env, coder)
    CP->>CP: Acquire per-role lock; confirm NEVER_CREATED
    CP->>CP: Persist OperationReceipt(PENDING) and RoleBinding(CREATION_PENDING)
    CP->>Host: Create native session with marker and reading digests
    alt Native session ID confirmed and read back
        Host-->>CP: native_session_id
        CP->>CP: Commit RoleBinding(BOUND, rev=1) and OperationReceipt(SUCCEEDED)
        CP-->>ViewA: Attach(native_session_id, rev=1)
        CP-->>ViewB: Attach(native_session_id, rev=1)
    else Creation reply lost
        CP->>CP: Retain OperationReceipt(UNKNOWN) and CREATION_PENDING
        CP->>Host: Inventory readback for assignment marker
        alt Exact session discovered
            Host-->>CP: native_session_id
            CP->>CP: Commit RoleBinding(BOUND, rev=1)
            CP-->>ViewA: Attach(native_session_id, rev=1)
            CP-->>ViewB: Attach(native_session_id, rev=1)
        else Unresolved
            CP-->>ViewA: FAILED_PRECONDITION(RecoveryBlocked, op_id)
            CP-->>ViewB: FAILED_PRECONDITION(RecoveryBlocked, op_id)
        end
    end
```

### 6.2 Views, work, and approvals (I3 and I4)

- **Multi-device views (I3):** Desktop VS Code and iPad browser clients connect to independent `EditorBackend` instances inside the same `SandboxRuntime` when product limits require one client per tunnel server ([D2](../agentic-developer-workstation.decisions.md#d2)). Each editor terminal runs the guest launcher, which validates `binding_revision` and attaches a native viewer to the same `native_session_id`. Closing one terminal decrements `active_views` without disturbing other views or native execution.
- **Work submissions and cross-view approvals (I4):** Consequential submissions and approval answers carry `expected_binding_revision` and an `idempotency_key`. If an answer reply is lost, `OperationReceipt` remains `UNKNOWN` until readback confirms the native host state; reconnecting views display the uncertain state rather than automatically resubmitting. A late approval answer against an already-resolved native request returns the recorded verdict or `ABORTED` (`ConcurrencyConflictDetail`) and never authorizes a second action.

### 6.3 Scoped stop, resume, and lifecycle policy (I5)

`StopScopedTarget` targets one explicit scope without cascading unintended side effects:

| Scope | Control-plane action | Unaffected resources |
| --- | --- | --- |
| Terminal view | Client closes editor terminal; no control-plane mutation required | Role conversation, other views, `EditorBackend`, `HostServer`, `SandboxRuntime` |
| `EditorBackend` | Sets `desired_running=false` on that backend instance | Native `HostServer`, conversations, durable `Workspace`, other `EditorBackend` instances |
| Active role turn | Forwards native interruption through host driver | `RoleBinding` identity, other roles on the same `HostServer` |
| `HostServer` | Persists `desired_running=false` + `OperationReceipt`, stops daemon, accounts for all assigned roles | `RoleBinding` records, durable `Workspace`, other `HostServer` daemons |
| `SandboxRuntime` | Persists `desired_state=STOPPED` (`state_change_reason=OWNER_REQUEST`), runs `sbx stop` | `Environment`, `RoleBinding` identities, durable `Workspace`, capture spool, external Archive |
| `Environment` retirement | Verifies dirty workspaces (`FAIL_IF_DIRTY` default), flushes capture spool, transitions `desired_state=RETIRED` | Retained archive evidence and historical bindings under retention policy |

**Preventing the reconciler-vs-idle-reaper loop:** When `LifecyclePolicy.idle_timeout` triggers an automatic stop, the idle reaper mutates `SandboxRuntimeSpec.desired_state` to `STOPPED` with `state_change_reason = "IDLE_TIMEOUT"` (under optimistic concurrency on `etag`), rather than only altering observed `status.phase`. Consequently, the reconciler never fights the idle reaper by immediately rebooting an idle-stopped microVM. Stale reconnect requests carrying an earlier `etag` or `generation` are rejected with `ABORTED` rather than silently reversing an intentional stop.

### 6.4 Failure recovery and session succession (I6 and S8)

Ordinary faults—viewing-device sleep, editor backend crash, native server crash, or SBX host reboot—preserve `Environment` and `RoleBinding` identities and reconcile through [I6](../agentic-developer-workstation.md#i6-recover-failures-while-preserving-identity). An unreachable server or host reports `UNAVAILABLE` and never triggers automatic session replacement.

When native conversation restoration is genuinely exhausted ([S8](../../roadmaps/agentic-developer-workstation.md#s8--disaster-recovery-after-loss-of-a-native-session), [W3](../agentic-developer-workstation.decisions.md#w3)), the control plane enforces a strict four-stage succession gate through `RecordSuccession`:

1. **Blocked state:** `RoleBinding` stays `RECOVERY_BLOCKED` while diagnostics and native restoration attempts are recorded; repeated client opens see the blocked status and cannot create a duplicate session.
2. **Owner approval:** Caller presents incident evidence, surviving workspace state, archive capture watermarks/gaps, and proposed successor host/model configuration; `RecordSuccession` refuses execution without an explicit `owner_approval_ref`.
3. **Mandatory fencing:** Before creating the successor native session, the control plane increments `EnvironmentStatus.fencing_epoch`, marks the prior `RoleBinding` `FENCED`, revokes credentials/grants bound to the old epoch at the Broker `authz` and host proxy layer, and verifies fencing succeeded. If fencing fails, cutover stays blocked (`FAILED_PRECONDITION` / `FencingRequiredDetail`).
4. **Cutover and reconstruction:** Under the per-role lock, the control plane creates the successor session with `OperationReceipt` tracking, records `SuccessionRecord` (linking `prior_native_session_id`, `fenced_epoch`, `owner_approval_ref`, and `context_gaps`), increments `binding_revision`, and rejects any late action from a returning old runtime with `ABORTED`.

```mermaid
stateDiagram-v2
    [*] --> NEVER_CREATED
    NEVER_CREATED --> CREATION_PENDING: Persist OperationReceipt(PENDING)
    CREATION_PENDING --> BOUND: Native ID confirmed and read back
    CREATION_PENDING --> RECOVERY_BLOCKED: Lost reply unresolved or conflict
    BOUND --> RECOVERY_BLOCKED: Native session missing or unresumable
    RECOVERY_BLOCKED --> BOUND: Original native session restored (I6)
    RECOVERY_BLOCKED --> FENCED: Owner approval + fencing_epoch incremented (S8)
    FENCED --> [*]: New RoleBinding created at rev+1 with SuccessionRecord
```

### 6.5 Configuration, delegation, and network governance (I7)

- **Configuration and native session controls:** Opening a profile compares requested `RoleBindingSpec` (host, model, reading digests) against the authoritative binding. Compatible reviewed reading reloads apply without changing identity; conflicting host or model changes fail closed rather than silently switching providers or falling back to a billable model. Managed guest attachments enforce the bound `native_session_id` so native new/fork/switch shortcuts cannot silently hijack a role binding.
- **Delegated children:** Native host servers own delegated sub-agents and helper processes under the primary role session's permissions. The control plane observes parent/child identities and telemetry through host drivers and OTLP without promoting children into top-level `RoleBinding` records.
- **Layered network and credential governance:** Effective policy evaluates rules in strict precedence: (1) global `DENY` rules, (2) runtime-specific `DENY` rules, (3) runtime-specific `ALLOW` rules, (4) kit `network-policy@1` `ALLOW` rules, (5) global `ALLOW` rules, and (6) effective `BaseStance` (`DENY_ALL`, `BALANCED`, or `ALLOW_ALL`). Every outbound connection decision emits a `NetworkEvent` to `StreamNetworkEvents` and OTLP without logging secret values.

## 7. Deployment

| Node | Components hosted | Network and trust boundary | Storage durability |
| --- | --- | --- | --- |
| Developer laptop (for example, `Danoble-MBP-A`) | CLI, `star`, `writ`, local DevLore Broker (Hop 1 dual HTTP/2 UDS listener), Desktop VS Code | Local UDS (`0600`, `SO_PEERCRED`); outbound SSH (Hop 2b) to sandbox host; outbound HTTPS to VS Code tunnel relay | Local broker logs/ring buffer; no guest credentials stored in Broker |
| iPad Pro | Browser editor client (`https://vscode.dev/tunnel/<name>/...`) | Authenticated HTTPS to tunnel relay; no direct network path to guest native agent endpoints; off-box control-plane wake path tracked in [WCP-007](1-control-plane.decisions.md#7-default-to-passive-egress-auditing-and-define-off-box-control-plane-reachability) | Stateless client |
| Sandbox host (Mac mini or Minisforum) | Host `sandboxd`, host egress/secret proxy (`gateway.docker.internal:3128`), SSH-dispatched DevLore Executor, durable `Environment` / `RoleBinding` store, host canonical clones (read-only to guests), SBX microVMs | Inbound SSH from authorized developer hosts; outbound HTTPS through host proxy; Minisforum shares budget with centralized logging | Durable host filesystem for control-plane store, canonical clones, and durable schedule workspaces; backed up externally |
| Inside SBX microVM | Private Linux kernel, private Docker daemon, `EditorBackend` (`Start-CodeTunnel`), `Start-AgentSession`, native host servers (`agy`, `claude`, `codex`, `opencode`), mounted/cloned workspace, local capture spool | All outbound HTTP/HTTPS forced through host proxy; raw TCP/UDP/ICMP denied by default; zero inbound ports opened; native agent listeners bound to guest loopback/Unix sockets only | VM rootfs survives `sbx stop` and is destroyed on `sbx rm`; durable workspace and capture spool survive replacement |
| Shared external services | Shared Evidence Archive (`PostgreSQL` catalog + originals), OpenTelemetry Collector, GitHub, hosted model providers | Separate service identity outside schedule sandboxes; agents use scoped APIs, never raw archive mounts | Independent backup and retention owned by Archive (`#496`) |

## 8. Shared concepts

- **Identity and naming:** `Environment` identity is keyed by repository-qualified schedule key (`<owner>/<repository>#<number>`) or parent Epic/Feature key (D1). Because SBX refuses `/` and `#` (and `--cloud` refuses `.`), `SandboxRuntime.spec.sandbox_name` and `EditorBackend.spec.instance_name` use a deterministic slug mapping ruleset ([WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules)), while `ResourceMeta.uid` guarantees uniqueness across delete-and-recreate cycles.
- **Optimistic concurrency and idempotency:** Every mutating RPC enforces `idempotency_key` deduplication (catching payload mismatches as `INVALID_ARGUMENT`) and `etag` / `expected_binding_revision` / `fencing_epoch` guards (rejecting stale writes as `ABORTED`).
- **`.git` host-escape defense and unpushed-work protection:** In `HOST_WORKTREE` mode, a secondary worktree's `.git` file points back to the canonical clone's `.git` directory; exposing that directory read-write inside an untrusted microVM permits host code execution via `.git/hooks/*`, `core.fsmonitor`, or `core.sshCommand`. `GitIsolationPolicy` requires isolating or protecting canonical `.git` metadata (preferring private durable clones per [agentic-developer-workstation.md §8.2](../agentic-developer-workstation.md#82-durable-work-and-verification) when linked worktrees cannot satisfy read-only canonical mounts), and `DirtyState` explicitly counts `unpushed_commits` alongside modified and untracked files before permitting detach or teardown.
- **Secret and credential custody:** Raw API keys stay on the host (resolved via `sbx secret`, OS keychain, or external secret-manager references) and are injected on the wire by `sandboxd`'s proxy strictly for `CredentialBinding.allowed_hosts`. Guest subscription sign-ins (Claude, Codex, `agy`, OpenCode, GitHub `star`, and `code tunnel`) are tracked separately because OAuth refresh tokens live in guest state directories ([WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability)).
- **Observability separation:** Following DevLore's three-stream ruling, human narration rides `stderr` / console `narration`, structured deliverables ride `stdout` / console `output`, operational telemetry and egress audit events ride OTLP, and conversation/work artifacts ride the Evidence Archive capture spool.

## 9. Significant decisions

All architectural choices introduced by this RFC are recorded as `proposed` in [Workstation control plane decisions](1-control-plane.decisions.md) for formal Owner review in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644):

| ID | Proposed decision | Companion link |
| --- | --- | --- |
| WCP-001 | Serve a Protobuf-first dual gRPC and REST/SSE facade on DevLore's local HTTP/2 broker listener; keep SSH remote leg and OTLP events | [WCP-001](1-control-plane.decisions.md#1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener) |
| WCP-002 | Separate schedule-scoped `Environment` identity from replaceable `SandboxRuntime` instances and track `fencing_epoch` | [WCP-002](1-control-plane.decisions.md#2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances) |
| WCP-003 | Model `Workspace` as a top-level resource covering all four SBX modes with `.git` isolation and unpushed-commit guards | [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation) |
| WCP-004 | Exclude direct client-to-agent PTY streaming from the control plane and enforce W1/W2 boundaries | [WCP-004](1-control-plane.decisions.md#4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries) |
| WCP-005 | Define deterministic schedule-key-to-sandbox and tunnel naming rules | [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules) |
| WCP-006 | Separate host-proxy secret injection from guest subscription sign-in durability across `sbx rm` | [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability) |
| WCP-007 | Default to passive egress auditing with an extensible approval seam and resolve off-box iPad control-plane reachability | [WCP-007](1-control-plane.decisions.md#7-default-to-passive-egress-auditing-and-define-off-box-control-plane-reachability) |

## 10. Quality requirements

| Scenario | Stimulus | Observable acceptance result | Verification evidence |
| --- | --- | --- | --- |
| Q1 — Concurrent first creation (I2) | Two editor profiles call `ResolveOrCreateRole` simultaneously for an unbound role | Exactly one native session is created; both callers receive the same `native_session_id` and `binding_revision` | Integration test with concurrent callers and host inventory check |
| Q2 — Lost creation reply (I2) | Host creates a native session but response drops before binding commit | `RoleBinding` remains `CREATION_PENDING`; subsequent opens fail closed and reconcile via inventory readback without creating a second session | Fault-injection test dropping reply between host create and store commit |
| Q3 — Safe teardown with unpushed commits | Caller invokes `DeleteRuntime` or `DetachWorkspace` on a clean working tree containing 1 unpushed commit in `CLONE` mode | Control plane returns `FAILED_PRECONDITION` with `DirtyWorkspaceDetail(unpushed_commits=1)` and leaves the workspace intact | Automated test on `CLONE` and `MOUNTLESS` fixtures |
| Q4 — `.git` host-escape defense | Guest process attempts to modify canonical `.git/hooks` or `.git/config` | Write is blocked by mount/clone isolation; host canonical clone remains bit-for-bit unchanged | Security verification test inspecting canonical repo checksum before and after guest write attempts |
| Q5 — Idle reaper stability (I5) | Idle timeout expires on a running sandbox | Reaper transitions `desired_state=STOPPED` with `state_change_reason=IDLE_TIMEOUT`; reconciler does not reboot the VM and stale attach requests see explicit stopped state | Lifecycle controller test across reconcile ticks |
| Q6 — Fenced succession (S8) | Native session data is deleted, restoration is exhausted, and Owner approves succession | `fencing_epoch` increments, prior binding becomes `FENCED`, successor activates at `rev+1` with `SuccessionRecord`, and a returning old runtime receives `ABORTED` | S8 disaster-recovery fixture per supported host |
| Q7 — Dual facade parity and SSE resume | Client mutates via gRPC while a second client watches via REST SSE, disconnects, and reconnects with `Last-Event-ID` | Both facades observe identical state transitions; reconnecting SSE client receives every missed event in `seq` order or explicit `RESET` if compacted | End-to-end Broker HTTP/2 UDS test with forced disconnect |
| Q8 — Secret boundary enforcement | Guest sends an HTTP request containing a placeholder token to a non-allow-listed host | Host proxy blocks the request (`DENIED` `NetworkEvent`), does not inject the real secret, and emits no secret material to logs or OTLP | Host proxy policy and log-redaction test |

## 11. Risks and open choices

| Risk or open item | Related decision | Impact if unresolved | Owner and required qualification |
| --- | --- | --- | --- |
| Off-box iPad control-plane reachability when SBX is stopped | [WCP-007](1-control-plane.decisions.md#7-default-to-passive-egress-auditing-and-define-off-box-control-plane-reachability), D2 | An iPad browser cannot dial a local UDS or SSH leg to wake a stopped runtime before connecting to `Start-CodeTunnel` | A1 (`#517`) and A4 (`#520`); qualify wake path before G2 |
| Schedule-key naming vs. SBX hostname and VS Code tunnel limits | [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules) | Invalid characters or `--cloud` period refusals break `sbx create` or `code tunnel --name` | A1 (`#517`); verify `sbx exec NAME uname -n` and tunnel naming rules on first live run |
| Kit v3 workload vs. mixin declaration in `sbxenv.yaml` | `kits/workstation` open item | Listing a `kind: workload` kit under `kits:` alongside `agent: shell` may conflict with Docker's mixin semantics across `sbx` upgrades | A2 (`#518`); qualify with `sbx env run` on pinned `sbx` version |
| Subscription sign-in persistence across `sbx rm` | [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability) | Rebuilding a sandbox forces manual device-code re-login across VS Code Tunnel, GitHub, and four agent subscriptions unless persistent volumes are approved | A4 (`#520`); weigh convenience against credential-blast-radius policy |
| Git storage layout for read-only canonical clones vs. linked worktrees | [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation), [SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage) | Ordinary linked worktrees require write access to main `.git`; clone mode path inside SBX requires runtime qualification | A2 (`#518`) with `#458`; verify clone-mode paths and `additionalWorkspaces` targets on live SBX |
| Remote OTLP transport and SSH connection multiplexing | DevLore `2.7-control-plane.md` § Open 17, 21, 22 | Unsettled SSH channel vs. `-R 4317` port forwarding affects remote observability and multi-subgraph latency on `media-server.localdomain` | DevLore broker owner (`NobleFactor/devlore-cli`) with A4 (`#520`) |
| Native host multi-client and idle-unload quirks (`agy`, `claude`, `codex`, `opencode`) | D3 | Codex thread unload after last subscriber leaves or unverified multi-view TUI support can break I3/I4 guarantees | Agent hosts (`#459`) with A1 (`#517`); qualify capability matrix per pinned release |

## 12. Glossary

| Term | Meaning |
| --- | --- |
| Binding revision | Monotonic integer on a `RoleBinding` validated before every attachment, submission, approval, or succession |
| Credential binding | Host-side declaration mapping a secret reference to a guest placeholder or HTTP header injected strictly for allow-listed target hosts |
| Dual facade | Serving Protobuf-defined gRPC and curl-native REST/JSON + SSE over one local HTTP/2 broker listener backed by one Go core |
| Environment | Durable schedule-scoped logical identity owning at most one active `SandboxRuntime`, a `fencing_epoch`, and five role bindings |
| Fencing epoch | Monotonic authority counter incremented on runtime replacement or session succession to invalidate actions from any prior runtime |
| Host server | Guest-side native daemon (`agy`, `claude`, `codex`, `opencode`) owning 1:N role conversations and delegated children |
| Operation receipt | Durable record persisted before a consequential action to support idempotency, locking, and lost-reply reconciliation |
| Sandbox runtime | Concrete `sbx` microVM instance provisioned from a kit v3 descriptor and replaceable without losing environment identity |

## 13. Delivery references

- Parent design and roadmap: [Agentic developer workstation](../agentic-developer-workstation.md), [Agentic developer workstation decisions](../agentic-developer-workstation.decisions.md), and [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md).
- Companion decision records: [Workstation control plane decisions](1-control-plane.decisions.md).
- DevLore broker and resource specifications: [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md), [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md), and [Resource Management](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/4-resource-management.md).
- Owning Epic, Feature, Schedule, and Tasks: [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514), [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643), [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642), Step 1 [Draft the workstation control-plane architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#646`)](https://github.com/NobleFactor/noblefactor-engprod/issues/646), Step 2 [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644), and Step 3 [Produce the workstation control-plane implementation roadmap (`NobleFactor/noblefactor-engprod#645`)](https://github.com/NobleFactor/noblefactor-engprod/issues/645).
- Draft execution plan: [Plan: Draft the workstation control-plane architecture RFC and decision companion](../../plans/doc/646-draft-control-plane-rfc.md).
- Cooperating implementation Features: [Developer control and schedule continuity (`NobleFactor/noblefactor-engprod#517`)](https://github.com/NobleFactor/noblefactor-engprod/issues/517), [Protected workspaces and cross-platform execution (`NobleFactor/noblefactor-engprod#518`)](https://github.com/NobleFactor/noblefactor-engprod/issues/518), [Engineering-service operations and recovery (`NobleFactor/noblefactor-engprod#520`)](https://github.com/NobleFactor/noblefactor-engprod/issues/520), [SBX requirements (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458), and [Agent hosts (`NobleFactor/noblefactor-engprod#459`)](https://github.com/NobleFactor/noblefactor-engprod/issues/459).
