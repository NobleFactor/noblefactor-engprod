---
title: "Workstation control plane decisions"
status: draft
created: 2026-11-29
updated: 2026-11-29
---

# Workstation control plane decisions

[Design](1-control-plane.md) · [Parent workstation decisions](../agentic-developer-workstation.decisions.md)

These records follow the [decision-record standard](../../standards/documentation.md#decision-records). Every record below is `proposed` for formal Owner review in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644). Scoping direction given by the Owner during drafting is cited as evidence without marking any record accepted prior to formal review.

<a id="1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener"></a>

## 1. Serve a Protobuf-first dual gRPC and REST/SSE facade on DevLore's local HTTP/2 broker listener

Expose the workstation control plane through canonical `.proto` service and resource contracts mounted as a dual facade—typed gRPC alongside curl-native REST/JSON and `Last-Event-ID`-resumable SSE—on DevLore Broker's single local HTTP/2 listener (`h2c` over Unix domain socket or Windows named pipe with OS peer credentials), keeping DevLore's SSH remote execution leg and OTLP eventing.

**Context and reasons:** [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) settles on a transport-agnostic in-process Go core, local HTTP/2 (`h2c`) over Unix domain socket or Windows named pipe with `SO_PEERCRED` / `getpeereid` / named-pipe identity, SSH for remote host execution (withdrawing the earlier remote HTTP/2-over-TLS leg on 2026-10-24), and OTLP for operational events, while explicitly anticipating a gRPC facade beside curl-native REST/SSE on the same HTTP/2 listener. Authoring the workstation API in Protobuf adds machine-checked schemas, `FieldMask` partial updates, structured `google.rpc.Status` errors, and typed multi-language clients without introducing a second daemon, remote PKI, or incompatible event bus at Wave 5 ([D6](../agentic-developer-workstation.decisions.md#d6)).

**Alternatives:** A standalone gRPC daemon with `grpc-gateway` and remote mTLS provides automatic OpenAPI generation and native gRPC bidirectional streaming, but adds a reverse-proxy translation layer, weakens REST stream resume relative to standard SSE `Last-Event-ID`, conflicts with DevLore's 2026-10-24 withdrawal of remote HTTP/2-TLS, and creates two parallel control-plane stacks before Wave 5. Hand-written REST/SSE JSON structs alone avoid Protobuf tooling but lose strict contract checking, `FieldMask` semantics, and typed client codegen across nine resource types. ConnectRPC over Go `net/http` eliminates `grpc-gateway` boilerplate while keeping `.proto` contracts and HTTP/2, at the cost of Connect streaming framing rather than standard SSE `Last-Event-ID` and OpenAPI REST paths unless layered separately; whether the REST/JSON projection uses thin native handlers, ConnectRPC, or `grpc-gateway` over the local HTTP/2 listener remains open for implementation qualification.

**Consequences:** Programmatic Go and orchestrator callers get typed gRPC with structured error payloads; operators and shell scripts get `curl`-drivable JSON and `Last-Event-ID` SSE watch streams backed by the Broker's `seq`-ordered log and ring buffer; remote sandbox hosts such as `media-server.localdomain` require no broker daemon or TLS certificate management. Callers that cannot reach a local UDS or SSH (such as an iPad browser) require an explicit reachability path ([WCP-007](#7-default-to-passive-egress-auditing-and-define-off-box-control-plane-reachability)).

**Evidence:** Verified against [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) (lines 276–560) and [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md) on 2026-11-29. On 2026-11-29 the Owner confirmed favoring the dual facade on DevLore's HTTP/2 broker listener for this draft RFC. Runtime parity and exact HTTP/2 demultiplexing behavior remain untested.

```yaml
id: "WCP-001"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```

<a id="2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances"></a>

## 2. Separate schedule-scoped `Environment` identity from replaceable `SandboxRuntime` instances

Model the durable schedule-scoped `Environment` (holding `schedule_key`, `active_runtime_id`, and monotonic `fencing_epoch`) separately from the concrete, replaceable `SandboxRuntime` (`sbx` microVM instance), and require idle timeouts to update `SandboxRuntimeSpec.desired_state` rather than only observed status.

**Context and reasons:** [W4](../agentic-developer-workstation.decisions.md#w4) requires one logical environment per committed schedule that survives PR worktree cycles, device changes, and runtime replacement, while [W3](../agentic-developer-workstation.decisions.md#w3) requires fencing an old runtime before activating a replacement or session successor. Conflating the `sbx` microVM with the environment identity makes `sbx rm` destroy or orphan environment metadata and leaves no durable anchor for `fencing_epoch`. Separately, an idle reaper that stops a VM without updating `desired_state` triggers a reconciliation loop where the controller immediately reboots the stopped VM.

**Alternatives:** Modeling a single `Sandbox` resource (as in generic sandbox control planes) reduces resource count by one, but forces runtime replacement to either mutate identity in place or break references from `RoleBinding`, `Workspace`, and `OperationReceipt`. Keeping `desired_state` unchanged on idle timeout and suppressing restarts via a hidden runtime flag hides authoritative state from callers and complicates recovery after host reboot.

**Consequences:** Runtime recreation, host migration, and disaster recovery retain stable environment and role identities while preventing returning old runtimes from acting on stale epochs. Separating boot-immutable fields (`kit`, `mixins`, `compute`, `boot_workspaces`) from live-mutable fields (`network_policy`, `credential_bindings`, `lifecycle`, `desired_state`) gives callers explicit zero-downtime vs. replacement semantics. Pre-schedule design contexts remain subject to [D1](../agentic-developer-workstation.decisions.md#d1).

**Evidence:** Derived from [Agentic developer workstation](../agentic-developer-workstation.md) §4, §6.2, §6.7, and §8.4, plus `sbx stop` vs. `sbx rm` persistence semantics documented in `kits/workstation/README.md` (on `feature/sandboxed-workstation`, read 2026-11-29). Runtime controller behavior is unimplemented.

```yaml
id: "WCP-002"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```

<a id="3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation"></a>

## 3. Model `Workspace` as a top-level resource with four SBX modes and `.git` isolation

Represent `Workspace` as a top-level resource independent of `SandboxRuntime`, supporting all four SBX workspace modes (`DIRECT`, `HOST_WORKTREE`, `CLONE`, and `MOUNTLESS`), enforcing `GitIsolationPolicy` to prevent canonical `.git` host escape, and tracking `unpushed_commits` in `DirtyState` to gate teardown and detachment.

**Context and reasons:** MicroVM hypervisors (Apple Virtualization Framework and KVM) typically bind host virtiofs mounts at VM boot, whereas in-guest clones can attach dynamically. Making `Workspace` top-level lets `SandboxRuntimeSpec.boot_workspaces` bind durable workspaces at boot and lets `DeleteRuntime(on_dirty=PRESERVE_WORKSPACES)` destroy a VM without losing dirty work. Furthermore, [SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage) notes that an ordinary linked Git worktree must write into the main repository's `.git` directory; exposing a host canonical `.git` directory read-write inside an untrusted microVM allows `.git/hooks/*` or `.git/config` (`core.fsmonitor`, `core.sshCommand`) poisoning. Finally, a clean working tree in `CLONE` or `MOUNTLESS` mode can still hold unpushed commits that `sbx rm` would silently destroy.

**Alternatives:** Nesting worktrees strictly as child subresources of a sandbox simplifies URL hierarchy but forces worktrees to die with the VM or rely on ad-hoc orphaning flags. Supporting only `HOST_WORKTREE` ignores `sbxenv.yaml`'s existing `clone: true` configuration across `noblefactor-engprod`, `devlore-cli`, and `personal`. Checking only modified working-tree files misses unpushed commits on clean branches.

**Consequences:** Teardown fails closed (`FAILED_PRECONDITION` with `DirtyWorkspaceDetail`) whenever modified files, untracked files, or unpushed commits exist unless `FORCE_DISCARD` or `PRESERVE_WORKSPACES` is explicitly chosen. `CLONE` mode (with read-only canonical reference workspaces) avoids host `.git` escape while requiring runtime qualification of clone paths inside SBX and durable backing storage across `sbx rm`.

**Evidence:** Verified against `sbxenv.yaml` in `noblefactor-engprod`, `devlore-cli`, and `personal` (`clone: true` plus read-only `additionalWorkspaces`), [SBX session deployment decisions](../agent-schedule/3-agent-sandbox.decisions.md) (`SBX-004`), and `kits/workstation/README.md` §7 (all read 2026-11-29). Exact SBX clone-mode guest path remains undocumented and requires live qualification.

```yaml
id: "WCP-003"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```

<a id="4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries"></a>

## 4. Exclude direct client-to-agent PTY streaming and enforce W1 and W2 boundaries

Omit raw `AttachPty` and ad-hoc guest tmux session management from the control-plane API; instead manage `EditorBackend`, `HostServer`, and `RoleBinding` resources while delegating interactive terminal views to editor backends inside SBX and session execution to native host servers.

**Context and reasons:** Accepted decision [W1](../agentic-developer-workstation.decisions.md#w1) requires developer devices to connect through editor backends inside SBX (`Start-CodeTunnel` and `.code-workspace` tasks running `Start-AgentSession`), keeping native agent endpoints private to the guest. Accepted decision [W2](../agentic-developer-workstation.decisions.md#w2) assigns 1:N conversation and sub-agent execution to native servers (`agy`, `claude`, `codex`, `opencode`). Mixing interactive PTY framing and structured JSON-RPC/stdio execution inside one control-plane stream also corrupts protocol framing and duplicates supervision already owned by editors and native servers.

**Alternatives:** Exposing `AttachPty` and `StartSession` directly on the control plane (as in standalone agent-runner APIs) allows non-editor CLI clients to attach raw terminals without VS Code, but directly violates W1, requires bidirectional full-duplex streaming across browser/REST boundaries, and reintroduces a competing process supervisor beside native host daemons.

**Consequences:** The control plane stays cleanly unary + server-streaming (ideal for the dual gRPC and REST/SSE HTTP/2 facade), native host endpoints never cross the microVM boundary, and `RoleBindingService` directly generalizes `Start-AgentSession`'s fail-closed locking and inventory reconciliation (`chooseSession`). Any future headless CLI attachment outside editors must be scoped as an explicit separate decision amending W1.

**Evidence:** Verified against [W1](../agentic-developer-workstation.decisions.md#w1), [W2](../agentic-developer-workstation.decisions.md#w2), and `kits/workstation/src/launch.go` / `kits/workstation/src/internal/state/record.go` (on `feature/sandboxed-workstation`, read 2026-11-29). Multi-view simultaneous TUI behavior across `agy`, `claude`, `codex`, and `opencode` remains under D3 qualification.

```yaml
id: "WCP-004"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```

<a id="5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules"></a>

## 5. Define deterministic schedule-key-to-sandbox and tunnel naming rules

Derive `SandboxRuntimeSpec.sandbox_name` and `EditorBackendSpec.instance_name` deterministically from the repository-qualified schedule key (`<owner>/<repository>#<number>`) using lowercase ASCII letters, digits, and hyphens only (no periods, no reserved `default`, length bounded to 63 characters, with a short deterministic hash suffix when truncated), while storing the verbatim schedule key and title in `EnvironmentSpec`.

**Context and reasons:** `sbx create --help` permits 2 to 63 ASCII letters, digits, hyphens, or periods (with dot-separated parts starting and ending in a letter or digit), reserves `default`, and rejects periods under `--cloud`. VS Code CLI refuses invalid tunnel names without documenting its exact grammar. Raw schedule keys such as `NobleFactor/noblefactor-engprod#642` contain `/` and `#` and cannot be passed directly to `sbx` or `code tunnel --name`.

**Alternatives:** Allowing dot-separated names (such as `noblefactor.noblefactor-engprod.642`) improves readability locally but fails under `sbx --cloud` and risks VS Code tunnel rejection. Requiring manual user-supplied sandbox names risks collisions across repositories with identical issue numbers and breaks automation from `NFEP_AGENT_SCHEDULE`.

**Consequences:** Hyphen-only slugs (for example, `nf-noblefactor-engprod-642` or `<repo>-<num>-<short-hash>` when owner disambiguation or length truncation is needed) work uniformly across local SBX, cloud SBX, DNS/SSH hostnames, and VS Code tunnels without losing lossless lookup by verbatim `schedule_key` in `EnvironmentSpec`.

**Evidence:** Naming limits recorded from `sbx create --help` and `code tunnel --help` in `kits/workstation/README.md` §2 and §7 (read 2026-11-29). Actual guest `uname -n` and VS Code tunnel acceptance for the selected slug pattern remain to be verified on the first live run.

```yaml
id: "WCP-005"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```

<a id="6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability"></a>

## 6. Separate host-proxy secret injection from guest subscription sign-in durability

Require API keys and machine tokens to stay on the host—bound through `CredentialBinding` and injected on the wire by `sandboxd`'s proxy strictly for `allowed_hosts`—while treating interactive guest subscription sign-ins (VS Code Tunnel GitHub auth, `star` GitHub login, and `agy`/`claude`/`codex`/`opencode` OAuth tokens) as an explicit durability choice between ephemeral per-sandbox sign-in and dedicated persistent kit volumes.

**Context and reasons:** Passing raw API keys via `SandboxRuntimeSpec.env` violates SBX's isolation model because an autonomous agent with guest root/sudo can exfiltrate guest environment variables. At the same time, the workstation kit (`kits/workstation/spec.yaml`) runs four agents on their subscription sign-ins plus `Start-CodeTunnel` and `star`, whose OAuth/device-code state resides in guest home directories (`/home/agent/.vscode/cli`, agent config directories) and is wiped on `sbx rm` unless backed by persistent volumes. Meanwhile, a Linux microVM cannot read the host macOS login keychain directly ([SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials)).

**Alternatives:** Injecting all credentials via host proxy alone does not currently cover OAuth/subscription flows that require client-side refresh inside each agent CLI without reverse-engineering vendor auth protocols. Persisting all of `/home/agent` across `sbx rm` would retain sign-ins automatically, but would also carry forward corrupted state, untrusted caches, and mixed deployed/ephemeral configuration classes ([SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage)). Requiring fresh manual device-code logins after every `sbx rm` minimizes credential persistence risk at the cost of high operator friction during sandbox replacement.

**Consequences:** `SandboxRuntimeSpec.env` is strictly restricted to non-secret configuration; API credentials use `CredentialBinding` with host-proxy allow-listing; and guest subscription persistence is isolated as an explicit Owner security vs. ergonomics choice (ephemeral re-login vs. scoped per-provider persistent volumes) to be settled before unattended replacement is claimed.

**Evidence:** Verified against `kits/workstation/spec.yaml` (subscription sign-in allow-list), `kits/workstation/bin/Start-CodeTunnel`, `kits/workstation/README.md` §4 and §7, and the Owner's 2026-11-26 remote SBX verification log (showing macOS keychain unlock on the remote host and guest Claude reporting `Not logged in`, read 2026-11-29). Persistent kit volume behavior across `sbx rm` remains untested.

```yaml
id: "WCP-006"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```

<a id="7-default-to-passive-egress-auditing-and-define-off-box-control-plane-reachability"></a>

## 7. Default to passive egress auditing and define off-box control-plane reachability

Default `PolicyService` to immediate rule evaluation (`ALLOW` / `DENY`) with real-time `NetworkEvent` streaming (passive audit plus explicit `UpsertPolicyRule` with optional `expires_at` TTLs), leaving interactive hold-and-approve CONNECT pausing as a future opt-in extension, and flag off-box iPad control-plane reachability for waking a stopped runtime as an explicit design dependency.

**Context and reasons:** Under `sbx`, all outbound HTTP/HTTPS traverses the host-side proxy (`gateway.docker.internal:3128`). Immediate deny plus live `StreamNetworkEvents` gives complete audit visibility and supports short-lived temporary allow rules (`expires_at`) without stalling headless agent HTTP clients on human timeouts. Separately, because Hop 1 of the DevLore Broker is local UDS/named pipe and Hop 2b uses SSH, an iPad Pro running only a browser editor has no local UDS or SSH client to invoke `CreateEnvironment` or wake a `STOPPED` `SandboxRuntime` before connecting to `Start-CodeTunnel`.

**Alternatives:** Pausing every denied HTTP CONNECT request for 30 seconds awaiting interactive human approval improves live ergonomics for an attentive operator, but adds proxy statefulness, timeout failure modes in agent SDKs, and deadlocks when no viewer is attached. Opening an unproxied remote mTLS gRPC port on the sandbox host solves iPad control-plane access directly, but reopens the remote TLS/token infrastructure that DevLore withdrew on 2026-10-24.

**Consequences:** Initial `PolicyService` implementation stays deterministic, stateless per connection, and safe for unattended runs while keeping the `PolicyRule.expires_at` and `NetworkEvent` schema ready for future approval gates. Off-box iPad wake/control remains an explicit open choice under [D2](../agentic-developer-workstation.decisions.md#d2) (candidate options: authenticated launcher web endpoint colocated with the access router outside SBX, or keeping sandbox wake on desktop/SSH/always-awake host policy).

**Evidence:** Derived from `sbx policy` governance capabilities, [Agentic developer workstation](../agentic-developer-workstation.md) §5 (shared `Access` and `Control` outside schedule sandboxes), and [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) (2026-10-24 SSH ruling, read 2026-11-29). Neither interactive proxy pausing nor iPad wake routing has been qualified.

```yaml
id: "WCP-007"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-11-29T18:40:00-08:00"
```
