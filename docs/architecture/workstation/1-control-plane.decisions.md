---
title: "Workstation control plane decisions"
status: draft
created: 2026-11-29
updated: 2026-12-01
---

# Workstation control plane decisions

[Index](index.md) · [Design](1-control-plane.md) · [Parent workstation decisions](../agentic-developer-workstation.decisions.md)

These records follow the [decision-record standard](../../standards/documentation.md#decision-records). Every record below remains `proposed` (with empty Owner approval fields) pending round 2 independent review and formal Owner disposition in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644). Scoping direction from the Owner and independent reviewer recommendations from Codex are cited explicitly as evidence without marking any choice accepted prior to Owner approval.

<a id="1-serve-a-protobuf-first-dual-grpc-and-rest-sse-facade-on-devlores-local-http2-broker-listener"></a>

## 1. Serve a Protobuf-first dual gRPC and REST/SSE facade on DevLore's local HTTP/2 broker listener

Expose the workstation control plane through canonical `.proto` resource and service contracts mounted as a dual facade—typed gRPC alongside curl-native REST/JSON and `Last-Event-ID`-resumable SSE—on DevLore Broker's local HTTP/2 listener (`h2c` over Unix domain socket or Windows named pipe with OS peer credentials), using a control-plane-store monotonic `store_revision` plus per-transaction `event_ordinal` for collection watches (`<collection>:<store_revision>:<event_ordinal>`) rather than DevLore's per-run console `seq`, while keeping DevLore's SSH remote execution leg (`plan.logon`) separate from SSH Operator-tier UDS forwarding and keeping OTLP for operational events.

**Context and reasons:** [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md) settles on a transport-agnostic in-process Go core, local HTTP/2 (`h2c`) over Unix domain socket or Windows named pipe with `SO_PEERCRED` / `getpeereid` / named-pipe identity, SSH for remote executor dispatch (withdrawing the earlier remote HTTP/2-over-TLS leg on 2026-10-24), and OTLP for operational events, while explicitly anticipating a gRPC facade beside curl-native REST/SSE on the same HTTP/2 listener. Round 1 review identified two wire-level ambiguities: DevLore assigns `seq` separately per run stream (so two runs can each emit `seq = 17` and a single `store_revision` drops the second event of a multi-resource atomic commit on mid-transaction disconnect), and DevLore's `plan.logon` SSH leg ships an executor bundle rather than serving persistent Operator control-plane RPCs. Pairing `store_revision` with a 1-based `event_ordinal` (plus `List*Response.list_revision = "<collection>:<store_revision>:max"`) gives gap-free collection watch replay across multi-resource commits and compaction, while separating SSH Operation A (`plan.logon` executor dispatch) from SSH Operation B (`direct-streamlocal@openssh.com` UDS forwarding to the sandbox-host Broker) preserves DevLore's no-TLS-PKI remote posture.

**Alternatives:** A standalone gRPC daemon with `grpc-gateway` and remote mTLS provides automatic OpenAPI generation and native bidirectional streaming, but adds a translation proxy, conflicts with DevLore's 2026-10-24 withdrawal of remote HTTP/2-TLS, and splits control-plane stacks ahead of Wave 5 ([D6](../agentic-developer-workstation.decisions.md#d6)). Hand-written REST/SSE JSON structs lose strict schema checks, `FieldMask` updates, and typed multi-language client codegen. Using `store_revision` alone without an intra-transaction `event_ordinal` (or indivisible transaction batching) allows the second event of a two-resource transaction to disappear if the client disconnects after the first event.

**Consequences:** Programmatic Go and orchestrator callers get typed gRPC with AIP-193 `google.rpc.Status` details; operators and scripts get `curl`-drivable JSON and `Last-Event-ID` SSE streams with exact `List`-to-`Watch` handoff via `list_revision`; per-run console streaming retains DevLore's per-run `seq`; and remote hosts require no remote TLS PKI. Whether the REST/JSON projection uses thin native handlers, ConnectRPC, or `grpc-gateway` over the local HTTP/2 listener remains open for implementation qualification.

**Evidence:** Verified against [The DevLore Broker: The Control Plane and Its Wire](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md) (lines 276–560) and [Eventing Infrastructure](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.8-eventing-infrastructure.md) on 2026-11-29, and refined against Codex's round 1 findings F6 and F9 plus follow-up watch-replay and SSH clarifications on 2026-11-30. On 2026-11-29 the Owner confirmed favoring the dual facade on DevLore's HTTP/2 broker listener for this RFC. Runtime parity, HTTP/2 demultiplexing, and compaction replay remain to be qualified in implementation.

```yaml
id: "WCP-001"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="2-separate-schedule-scoped-environment-identity-from-replaceable-sandboxruntime-instances"></a>

## 2. Separate schedule-scoped `Environment` identity from replaceable `SandboxRuntime` instances

Model the durable schedule-scoped `Environment` separately from the replaceable `SandboxRuntime` (`sbx` microVM), split fencing into two independent monotonic epochs (`EnvironmentStatus.runtime_fencing_epoch` for whole-VM replacement and `RoleBindingStatus.role_fencing_epoch` for single-role S8 succession), require per-host `NativeStateContract` verification and a full `RuntimeDestructionInventory` before destroying a shared microVM, and require idle timeouts to mutate `SandboxRuntimeSpec.desired_state`.

**Context and reasons:** [W4](../agentic-developer-workstation.decisions.md#w4) requires one logical environment per committed schedule that survives PR worktree cycles, device changes, and runtime replacement, while [W3](../agentic-developer-workstation.decisions.md#w3) requires restoring original native sessions before Owner-approved succession and fencing prior authority. Round 1 review identified two high-severity defects in a single environment-wide epoch and unverified replacement: advancing an environment-wide `fencing_epoch` on single-role S8 succession would revoke the running VM and healthy sibling roles mid-turn, and replacing a VM without verifying per-host native conversation durability or accounting for sibling bindings, pending approvals, protected workspaces, and `UNKNOWN` operations could silently destroy recoverable conversations while retaining only dead native session IDs. Separating `runtime_fencing_epoch` from `role_fencing_epoch` keeps single-role succession isolated to the replaced role, while gating `ReplaceRuntime` / `DeleteRuntime` on `VerifyNativeStatePreserved` and a complete `RuntimeDestructionInventory` guarantees that Owner approval to replace one lost role never authorizes destroying a shared microVM unexamined.

**Alternatives:** Keeping a single `Environment`-level `fencing_epoch` simplifies schema fields but forces every single-role succession to either break four healthy sibling roles or invent a complex multi-role token-reissue handoff. Allowing `ReplaceRuntime` to proceed on `UNVERIFIED` or `EPHEMERAL_ONLY` native hosts speeds planned upgrades but violates W3's restore-first guarantee by erasing conversation state that the Evidence Archive cannot reconstruct. Keeping `desired_state` unchanged on idle timeout triggers reconciler reboot loops.

**Consequences:** Runtime replacement, host migration, and disaster recovery retain stable environment and role identities; single-role succession (`RecordSuccession`) revokes stale views and authority strictly for the replaced role while sibling roles finish active turns uninterrupted; planned `ReplaceRuntime` fails closed (`FAILED_PRECONDITION`) until every active host (`agy`, `claude`, `codex`, `opencode`) reaches `DURABLE_VERIFIED` or `EXPORTABLE` under D3 qualification and every sibling binding, pending approval, workspace, and `UNKNOWN` operation is accounted for. Pre-schedule design contexts remain subject to [D1](../agentic-developer-workstation.decisions.md#d1).

**Evidence:** Derived from [Agentic developer workstation](../agentic-developer-workstation.md) §4, §6.2, §6.7, and §8.4, `sbx stop` vs. `sbx rm` persistence semantics documented in `kits/workstation/README.md` (on `feature/sandboxed-workstation`, read 2026-11-29), and Codex's round 1 findings F3 and F4 plus recovery-scope clarification on 2026-11-30. Per-host durability adapters and runtime controller behavior remain unimplemented and unqualified under D3.

```yaml
id: "WCP-002"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation"></a>

## 3. Model `Workspace` as a top-level resource with four SBX modes and `.git` isolation

Represent `Workspace` as a top-level resource independent of `SandboxRuntime`, supporting all four SBX workspace modes (`DIRECT`, `HOST_WORKTREE`, `CLONE`, and `MOUNTLESS`), adopting the dedicated read-only host sandbox clone separate from the developer's personal checkout, enforcing `GitIsolationPolicy` (including `--no-tags` with explicit branch refspecs on host fetches), treating `DirtyState.stash_count` as diagnostic only, and requiring verified `PreservationReceipt` evidence before destructive deletion, detachment, replacement, or `PRESERVE_WORKSPACES`.

**Context and reasons:** MicroVM hypervisors (Apple Virtualization Framework and KVM) typically bind host virtiofs mounts at VM boot, whereas in-guest clones can attach dynamically. Making `Workspace` top-level lets `SandboxRuntimeSpec.boot_workspaces` bind durable workspaces at boot and separates workspace lifetime from VM destruction. Furthermore, [SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage) notes that an ordinary linked Git worktree writes into the main repository's `.git` directory, exposing `.git/hooks/*` or `.git/config` (`core.fsmonitor`, `core.sshCommand`) if mounted writable, while using the developer's personal checkout as an `sbx` clone source injects `sandbox-<name>` remotes and couples schedules to whatever branch the developer has checked out. Finally, round 1 review demonstrated that teardown dirty checks alone cannot prove safety—an agent can create and drop a stash leaving `modified_files`, `untracked_files`, `unpushed_commits`, and `stash_count` all zero—so destructive transitions must verify host-side `PreservationReceipt` records produced at write time ([WCP-009](#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host)) and confirm durable storage resides outside the outgoing VM disk before `PRESERVE_WORKSPACES` destroys a runtime.

**Alternatives:** Nesting worktrees strictly as child subresources of a sandbox simplifies URL hierarchy but couples workspace survival to VM lifetime. Using the developer's personal checkout directly as the `sbx --clone` source avoids one dedicated host clone per repository but pollutes personal Git configuration and couples sandboxes to personal checkout state. Relying on teardown `DirtyState` counts (`modified_files`, `untracked_files`, `unpushed_commits`, `stash_count`) without write-time host preservation allows an agent to erase stashes or amend commits undetected before teardown.

**Consequences:** Teardown, detachment, and `PRESERVE_WORKSPACES` fail closed (`FAILED_PRECONDITION`) whenever a verified `PreservationReceipt` outside the outgoing VM disk is absent, unpreserved dirty edits exist, or `unknown_git_operations > 0`. `DirtyState.stash_count` remains visible as an operator diagnostic rather than a safety proof. Host fetches from `sandbox-<name>` remotes use explicit branch refspecs with `--no-tags` to prevent unintended tag auto-following.

**Evidence:** Distinguished accurately into three layers (resolving round 1 finding F12): (1) **Committed prototype declaration:** `NobleFactor/noblefactor-engprod/sbxenv.yaml` on branch `feature/sandboxed-workstation` (commit `4e1779bbbea1`, also present at `be8d8cfbc114`) declares `agent: shell`, `kits: [ghcr.io/noblefactor/workstation:latest]`, and primary `workspace: { path: ., clone: true }` with **no `additionalWorkspaces`**; (2) **Local uncommitted prototype fixtures:** untracked local `sbxenv.yaml` working-tree files in `devlore-cli` (outside commit `4ce85ac9f1eb`) and a sibling personal checkout declare primary `clone: true` plus `additionalWorkspaces` mounting a sibling `engprod` directory with `readOnly: true`; and (3) **Proposed steady-state layout vs. live qualification:** Docker documents that the primary clone-mode host source at `/run/sandbox/source` stays read-only even for guest root, whereas live write-blocking behavior of `:ro` `additionalWorkspaces` against guest `sudo` and exact clone-mode guest paths remain **unqualified** on the workstation's pinned `sbx` version (`0.54.1` observed during the 2026-11-30 Git protection assessment). Disposable Git 2.56.1 tests confirmed branch-only `--no-tags` fetch behavior and recovery-point storage mechanics.

```yaml
id: "WCP-003"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="4-exclude-direct-client-to-agent-pty-streaming-and-enforce-w1-and-w2-boundaries"></a>

## 4. Exclude direct client-to-agent PTY streaming and enforce W1 and W2 boundaries

Omit raw `AttachPty` and ad-hoc guest tmux session management from the control-plane API; instead manage `EditorBackend`, `HostServer`, and `RoleBinding` resources while delegating interactive terminal views to editor backends inside SBX and session execution to native host servers.

**Context and reasons:** Accepted decision [W1](../agentic-developer-workstation.decisions.md#w1) requires developer devices to connect through editor backends inside SBX (`Start-CodeTunnel` and `.code-workspace` tasks running `Start-AgentSession`), keeping native agent endpoints private to the guest. Accepted decision [W2](../agentic-developer-workstation.decisions.md#w2) assigns 1:N conversation and sub-agent execution to native servers (`agy`, `claude`, `codex`, `opencode`). Mixing interactive PTY framing and structured JSON-RPC/stdio execution inside one control-plane stream also corrupts protocol framing and duplicates supervision already owned by editors and native servers.

**Alternatives:** Exposing `AttachPty` and `StartSession` directly on the control plane (as in standalone agent-runner APIs) allows non-editor CLI clients to attach raw terminals without VS Code, but directly violates W1, requires bidirectional full-duplex streaming across browser/REST boundaries, and reintroduces a competing process supervisor beside native host daemons.

**Consequences:** The control plane stays cleanly unary plus server-streaming (matching the dual gRPC and REST/SSE HTTP/2 facade), native host endpoints never cross the microVM boundary, and `RoleBindingService` generalizes `Start-AgentSession`'s fail-closed locking and inventory reconciliation (`chooseSession` as an internal core helper triggered via `ResolveOrCreateRole` and `ReconcileRoleCreation`). Any future headless CLI attachment outside editors must be scoped as an explicit separate decision amending W1.

**Evidence:** Verified against [W1](../agentic-developer-workstation.decisions.md#w1), [W2](../agentic-developer-workstation.decisions.md#w2), and `kits/workstation/src/launch.go` / `kits/workstation/src/internal/state/record.go` (on `feature/sandboxed-workstation`, read 2026-11-29). Multi-view simultaneous TUI behavior across `agy`, `claude`, `codex`, and `opencode` remains under D3 qualification.

```yaml
id: "WCP-004"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules"></a>

## 5. Define deterministic schedule-key-to-sandbox and tunnel naming rules

Separate sandbox naming from editor tunnel naming because they have incompatible length limits and cardinalities: derive `SandboxRuntimeSpec.sandbox_name` deterministically from `schedule_key` (`<owner>/<repository>#<number>`) as a lowercase ASCII hyphen-only slug bounded to **2–63 characters** (no periods for `--cloud`, no reserved `default`), and derive `EditorBackendSpec.instance_name` deterministically from **`(schedule_key, backend_id)`** as a lowercase ASCII hyphen-only slug strictly bounded to the VS Code CLI's **20-character maximum**, reserving space inside those 20 characters for a 4-character deterministic hash of `schedule_key` plus a compact stable `backend_id` discriminator (format `<prefix<=9>-<hash4>-<backend_tag<=5>` `<= 20` characters), while storing verbatim `schedule_key` and `schedule_title` in `EnvironmentSpec`.

**Context and reasons:** `sbx create --help` permits 2 to 63 ASCII letters, digits, hyphens, or periods (rejecting periods under `--cloud` and reserving `default`). By contrast, round 1 review and Codex's follow-up check against `microsoft/vscode` (`cli/src/tunnels/dev_tunnels.rs`) established two separate constraints for `EditorBackendSpec.instance_name`: first, simultaneous desktop and iPad backends on the same schedule collide if derived from `schedule_key` alone (because VS Code Remote Tunnels allows one client per server instance per D2); and second, the VS Code CLI enforces a hard **20-character maximum** on tunnel names, rejecting any 63-character slug. Reserving 11 characters inside the 20-character ceiling for `-<hash4>-<backend_tag<=5>` guarantees collision-free, deterministic, stable tunnel names even when two schedules or backends share the exact same first 20 unfiltered characters.

**Alternatives:** Sharing a single 63-character slug generator for both `sandbox_name` and `instance_name` causes `code tunnel --name` to reject valid long slugs and causes desktop and iPad backends on the same schedule to collide. Truncating `schedule_key` to 15 characters and appending `-d1` / `-i1` without a hash risks collisions across long repository names that share a common prefix (such as `noblefactor-engprod-...`). Requiring manual user-supplied names breaks automation from `NFEP_AGENT_SCHEDULE`.

**Consequences:** `SandboxRuntimeSpec.sandbox_name` stays readable up to 63 characters across local SBX, cloud SBX, and SSH/DNS hostnames (`<slug<=54>-<hash8>`), while every `EditorBackend` (`backend_id` such as `d1` for desktop, `i1` for iPad) gets a stable, distinct `<= 20`-character tunnel name (`<prefix<=9>-<hash4>-<backend_tag<=5>`) so desktop and iPad clients disconnect and reconnect independently to their original backends without collision. Acceptance testing (Q10) explicitly verifies two backends sharing the same first 20 unfiltered characters reconnecting independently.

**Evidence:** `sbx create --help` rules verified from `kits/workstation/README.md` §2 and §7 (read 2026-11-29); VS Code CLI 20-character tunnel name limit verified against `microsoft/vscode` `cli/src/tunnels/dev_tunnels.rs` (cited in Codex follow-up review 2026-11-30); multi-backend collision identified in Codex round 1 finding F10. Live `sbx exec NAME uname -n` and `code tunnel --name` acceptance remain to be verified on the first live run.

```yaml
id: "WCP-005"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability"></a>

## 6. Separate host-proxy secret injection from guest subscription sign-in durability

Require API keys and machine tokens to stay on the host—bound through `CredentialBinding` and injected on the wire by `sandboxd`'s proxy strictly for `allowed_hosts`—while treating interactive guest subscription sign-ins (VS Code Tunnel GitHub auth, `star` GitHub login, and `agy`/`claude`/`codex`/`opencode` OAuth tokens) as an explicit durability choice between ephemeral per-sandbox sign-in and dedicated persistent kit volumes.

**Context and reasons:** Passing raw API keys via `SandboxRuntimeSpec.env` violates SBX's isolation model because an autonomous agent with guest root/sudo can exfiltrate guest environment variables. At the same time, the workstation kit (`kits/workstation/spec.yaml`) runs agents on subscription sign-ins plus `Start-CodeTunnel` and `star`, whose OAuth/device-code state resides in guest home directories (`/home/agent/.vscode/cli`, agent config directories) and is wiped on `sbx rm` unless backed by persistent volumes. Meanwhile, a Linux microVM cannot read the host macOS login keychain directly ([SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials)).

**Alternatives:** Injecting all credentials via host proxy alone does not currently cover OAuth/subscription flows that require client-side refresh inside each agent CLI without reverse-engineering vendor auth protocols. Persisting all of `/home/agent` across `sbx rm` would retain sign-ins automatically, but would also carry forward corrupted state, untrusted caches, and mixed deployed/ephemeral configuration classes ([SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage)). Requiring fresh manual device-code logins after every `sbx rm` minimizes credential persistence risk at the cost of high operator friction during sandbox replacement.

**Consequences:** `SandboxRuntimeSpec.env` is strictly restricted to non-secret configuration; API credentials use `CredentialBinding` with host-proxy allow-listing; GitHub push credentials stay off the guest inside the host Trusted Publisher ([WCP-009](#9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host)); and guest subscription persistence remains an explicit Owner security vs. ergonomics choice (ephemeral re-login vs. scoped per-provider persistent volumes) to be settled before unattended replacement is claimed.

**Evidence:** Verified against `kits/workstation/spec.yaml` (subscription sign-in allow-list), `kits/workstation/bin/Start-CodeTunnel`, `kits/workstation/README.md` §4 and §7, and the Owner's 2026-11-26 remote SBX verification log (showing macOS keychain unlock on the remote host and guest Claude reporting `Not logged in`, read 2026-11-29). Persistent kit volume behavior across `sbx rm` remains untested.

```yaml
id: "WCP-006"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="7-adopt-a-seven-level-egress-precedence-table-default-to-passive-auditing-and-define-off-box-reachability"></a>

## 7. Adopt a seven-level egress precedence table, default to passive auditing, and define off-box reachability

Adopt one canonical seven-level egress policy decision table shared identically by `PolicyService.CheckPolicy` and host-proxy enforcement—**(1) `global DENY` → (2) `kit DENY` → (3) `runtime DENY` → (4) `runtime ALLOW` → (5) `kit ALLOW` → (6) `global ALLOW` → (7) `BaseStance`**—with explicit boot-immutability for kit `network-policy@1` rules (requiring sandbox creation / `ReplaceRuntime`) qualified on the workstation's pinned `sbx` version; default `PolicyService` to immediate passive auditing (`ALLOW` / `DENY` + `NetworkEvent` streaming + optional `expires_at` TTLs); and scope off-box iPad reachability for waking a stopped sandbox and answering out-of-guest human approvals through `service://access-router` (D2).

**Context and reasons:** Round 1 review (finding F7) exposed a contradiction between the schema (which permitted kit-scoped `DENY` rules with deny precedence) and the six-level prose evaluation list (which omitted `kit DENY`). In follow-up review, Codex explicitly recommended `kit DENY` taking precedence over `runtime ALLOW` for Owner disposition: Docker's `network-policy@1` supports host-level `deny` rules in a kit (the current workstation kit's use of `allow` alone is a property of that kit, not a platform restriction), and adding or modifying a kit with those rules is boot-immutable (requiring sandbox creation). Making that lifecycle constraint explicit and qualifying proxy precedence on the workstation's pinned `sbx` version (noting Docker `sbx` 0.55.0's startup per-sandbox deny-rule fix vs. 0.54.1) ensures `CheckPolicy` dry-runs and live proxy enforcement return identical `(decision, winning_rule_id, winning_scope)` results. Separately, while [WCP-008](#8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers) solves opening existing roles on a running sandbox from an iPad while the laptop sleeps, waking a **stopped** sandbox and submitting human-authenticated `ResolveApproval` verdicts from an iPad still require an off-box authenticated endpoint (`service://access-router`) outside guest agent write reach.

**Alternatives:** Validating kits as allow-only (rejecting `kit DENY` rules at `CreateRuntime`) simplifies live runtime overrides, but surrenders a kit author's ability to declare a protective baseline deny floor that a per-runtime allow rule cannot accidentally punch through. Pausing every denied HTTP CONNECT request awaiting interactive human approval improves live ergonomics for an attentive operator, but adds proxy statefulness, SDK timeouts, and deadlocks during unattended runs. Opening an unproxied remote mTLS gRPC port on the sandbox host solves iPad wake directly but reopens the remote TLS/token PKI that DevLore withdrew on 2026-10-24.

**Consequences:** `CheckPolicy` and host-proxy enforcement share one unambiguous seven-level table; live edits (`UpdateRuntime` / `UpsertPolicyRule`) targeting `kit/*` scope return `FAILED_PRECONDITION` (`ImmutableFieldDetail`); initial `PolicyService` remains stateless per connection and safe for unattended runs with `expires_at` TTLs; and off-box iPad wake and out-of-guest human approvals remain cleanly isolated in `service://access-router` for D2 qualification.

**Evidence:** Derived from Docker Sandboxes `network-policy@1` capability documentation, Docker `sbx` 0.55.0 release notes vs. 0.54.1 observed locally on 2026-11-30, [Agentic developer workstation](../agentic-developer-workstation.md) §5 (shared `Access` and `Control` outside schedule sandboxes), and Codex's round 1 finding F7 plus follow-up reviewer recommendation (`kit DENY` over `runtime ALLOW`, 2026-11-30). Live proxy precedence enforcement on the workstation's pinned `sbx` version and `service://access-router` iPad transport remain to be qualified.

```yaml
id: "WCP-007"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="8-colocate-the-authoritative-control-plane-on-the-sandbox-host-with-split-operator-and-guest-privilege-tiers"></a>

## 8. Colocate the authoritative control plane on the sandbox host with split Operator and Guest privilege tiers

Colocate the authoritative workstation control-plane service (`service://workstation-cp`) and its durable store on the always-awake sandbox host beside `sandboxd` and the host DevLore Broker; split access into four explicit privilege tiers (`OPERATOR_HUMAN`, hypervisor-bound `GUEST_RUNTIME`, `HOST_ISOLATED_VERIFIER`, and `SERVICE_INTERNAL`); expose a least-privilege Guest Role-Launcher Gateway over a hypervisor-bound virtio-vsock channel authenticated by `(environment_id, runtime_id, runtime_fencing_epoch)`; require `OPERATOR_HUMAN` authority outside guest write reach for `ResolveApproval` and `RecordSuccession`; and coordinate `ResolveApproval` through one lockable decision slot per native pending request excluding `scope_hash` from the lock key.

**Context and reasons:** Round 1 review (findings F1 and F5) and Codex's follow-up clarifications identified two fundamental security and availability failures in placing the Broker listener solely on the developer laptop or authenticating all guest calls with one shared runtime token: (1) when the developer laptop sleeps while a sandbox runs on the Mac mini or Minisforum, an iPad connected through `Start-CodeTunnel` could not reach a laptop-only Broker to run `EnsureHostServer` or `ResolveOrCreateRole`; and (2) because all five specialist roles share one microVM runtime identity (with guest `sudo`), trusting the shared guest identity for human approvals (`ResolveApproval`), succession (`RecordSuccession`), or closing-review auditor verdicts (`RecordVerificationReceipt`) would let a compromised `Coder` agent approve its own actions or forge a passing compliance receipt. In addition, placing `scope_hash` inside the `ResolveApproval` lock key would let two competing answers to the same native request acquire separate locks instead of serializing on one decision slot.

**Alternatives:** Keeping the authoritative control-plane service on the developer laptop and caching role bindings inside the guest allows offline laptop control, but breaks iPad access whenever the laptop sleeps and creates split-brain bindings between guest cache and laptop store. Letting guest `Start-AgentSession` call full Operator-tier RPCs over the guest gateway simplifies client plumbing, but hands a sandboxed agent with guest `sudo` authority to approve its own requests, weaken egress policy, or destroy sibling roles' data. Including `scope_hash` in the approval lock key detects scope mismatches only by opening a second lockable slot, allowing a race between two answers to the same native pending request.

**Consequences:** Opening an existing role from an iPad while the laptop sleeps executes end-to-end between the iPad, guest `Start-CodeTunnel`, guest `Start-AgentSession`, and sandbox-host `service://workstation-cp` with zero laptop participation; native agent listeners stay strictly guest-local (W1); `ResolveApproval` rejects `GUEST_RUNTIME` callers (`PERMISSION_DENIED`), locks strictly on `(environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)`, rejects changed `presented_scope_hash` inside the lock (`ApprovalScopeMismatchDetail`), and returns one consistent verdict or `UNKNOWN` state across competing views; and `RecordVerificationReceipt` stamps `HOST_ISOLATED_VERIFIER` vs. `SHARED_GUEST_ADVISORY` strictly from host-side caller authentication.

**Evidence:** Derived from [Agentic developer workstation](../agentic-developer-workstation.md) §2 (shared-sandbox trust limits), §6.6 (I4 approval contract), and §8.3 (device sleep continuity), [2.7-control-plane.md](https://github.com/NobleFactor/devlore-cli/blob/4ce85ac9f1eb996f57fc55938e34705891113909/docs/architecture/2.7-control-plane.md#L465-L466) (SSH remote leg), and Codex's round 1 findings F1 and F5 plus follow-up broker-placement and approval-authority clarifications on 2026-11-30. Hypervisor virtio-vsock binding and host-isolated verifier runner packaging remain to be implemented and qualified in Waves 1–4.

```yaml
id: "WCP-008"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```

<a id="9-retain-acknowledged-git-operations-and-immutable-verification-snapshots-on-the-host"></a>

## 9. Retain acknowledged Git operations and immutable verification snapshots on the host

Adopt the host-side Git recovery capture architecture (`service://git-recovery` and Trusted Publisher, incorporating Codex's `git-recovery-host-capture` proposal) retaining immutable `GitRecoveryPoint` records outside guest write authority **before** acknowledging `GitStage`, `GitCommit`, `GitStash`, or `GitPush`, and back `VerificationService` (`VerificationSnapshot` and `VerificationReceipt`) from that host recovery store so pre-commit audits bind to the immutable staged `candidate_tree_oid` and `base_commit_oid` before the commit exists, while post-commit and PR reviews bind to immutable commits outside the coder's live working tree.

**Context and reasons:** Round 1 review (findings F2 and F8), the Owner's Git data protection requirements, and Codex's `git-recovery-host-capture` analysis established that teardown-only dirty checks and periodic branch fetches leave wide windows where an agent can stage and restage, commit and amend, stash and drop/clear, or push and force-push/delete before the host ever sees the intermediate work. Similarly, [agentic-developer-workstation.md §8.2](../agentic-developer-workstation.md#82-durable-work-and-verification) requires auditors to inspect identified immutable inputs and reviewers to verify separately identified snapshots whose integrated content matches reviewed content. Because a pre-commit compliance hook runs before the candidate commit object exists, binding a pre-commit receipt to a nonexistent `candidate_commit_oid` is impossible; binding it instead to `candidate_tree_oid` (from host-side `git write-tree` on the captured staged index) plus `base_commit_oid` makes the commit gate exact and automatically invalidates the receipt if any file is restaged during the audit.

**Alternatives:** Relying on periodic host fetches from `sandbox-<name>` remotes or teardown dirty checks cannot recover dropped stashes, overwritten partial stages, or pre-amend commits. Putting capture wrappers or hooks solely inside the guest lets guest root or alternate Git clients bypass capture or delete recovery refs. Letting auditors and reviewers read the coder's live mutable workspace allows silent drift between audited bytes and committed/merged bytes.

**Consequences:** Every acknowledged stage (including conflict stages 1–3 and split-index shared-index files), commit, stash (including untracked and ignored files), and push (including `expected_old_oid` and `UNKNOWN` lost-reply pushes) is immediately recoverable on the host even if the guest later clears stashes, amends commits, or is destroyed; agent sandboxes hold no direct push credentials bypassing the Trusted Publisher; recovery storage retains an independent host lifetime unaffected by `writ` unregister/repoint and rejects new writes fail-closed (`RESOURCE_EXHAUSTED`) if host storage quota is reached; and `GitCommit` / integration gates enforce `commit^{tree} == receipt.candidate_tree_oid` and `commit^1 == receipt.base_commit_oid` alongside `HOST_ISOLATED_VERIFIER` provenance for closing gates. Supported guest CLI and editor Git paths must route through `service://git-recovery` or explicitly refuse unsupported mutations.

**Evidence:** Derived from [Agentic developer workstation](../agentic-developer-workstation.md#82-durable-work-and-verification) §8.2, Codex's round 1 findings F2 and F8 plus pre-commit audit clarification on 2026-11-30, and Codex's `git-recovery-host-capture` assessment and disposable Git 2.56.1 verification suite (verifying stage/amend recovery after reflog expiry and GC, multi-stash restore after drop/clear, unmerged conflict and split-index restore, lost-reply push recovery after remote branch replacement/deletion, and deduplicated pack reuse across recovery points). Enforced host/guest permission boundaries, live GitHub outage behavior, and deployed CLI/editor integration remain to be qualified under A2 (`#518`), A3 (`#519`), and `#458`.

```yaml
id: "WCP-009"
status: proposed
supersedes: []
proposed_by: "Antigravity"
approved_by: null
recorded_by: "Antigravity"
decided_at: null
recorded_at: "2026-12-01T09:00:00-08:00"
```
