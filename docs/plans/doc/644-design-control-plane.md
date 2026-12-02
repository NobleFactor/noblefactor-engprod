---
title: "Plan: Revise workstation control-plane design for Codex review findings and align cross-references"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/644
status: active
created: 2026-11-30
updated: 2026-12-01
documents:
  - kind: "Enabler feature"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/643"
    text: "Feature: Workstation control-plane design (NobleFactor/noblefactor-engprod#643)"
  - kind: "Schedule"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/642"
    text: "Schedule: workstation control-plane architecture (NobleFactor/noblefactor-engprod#642)"
  - kind: "Control-plane RFC"
    path: "docs/architecture/workstation/1-control-plane.md"
    text: "Workstation control plane (Draft RFC)"
  - kind: "Control-plane decisions"
    path: "docs/architecture/workstation/1-control-plane.decisions.md"
    text: "Workstation control plane decisions"
  - kind: "Workstation architecture"
    path: "docs/architecture/agentic-developer-workstation.md"
    text: "Agentic developer workstation"
  - kind: "Workstation decisions"
    path: "docs/architecture/agentic-developer-workstation.decisions.md"
    text: "Agentic developer workstation decisions"
  - kind: "Workstation roadmap"
    path: "docs/roadmaps/agentic-developer-workstation.md"
    text: "Agentic developer workstation roadmap"
  - kind: "DevLore control plane"
    url: "https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md"
    text: "The DevLore Broker: The Control Plane and Its Wire"
---

# Plan: Revise workstation control-plane design for Codex review findings and align cross-references

## 1. Role assignments

Owner: David Noble. Participant (Designer): Antigravity. Independent Reviewer: Codex (round 1 design review of `9c30195` dated 2026-11-30; round 2 recheck follows this revision). Observers: None.

## 2. Summary and promised result

Address all twelve findings from Codex's round 1 independent design review of `9c30195` across `docs/architecture/workstation/1-control-plane.md` and `docs/architecture/workstation/1-control-plane.decisions.md`, add `docs/architecture/workstation/index.md`, update cross-references in existing workstation architecture, roadmap, and documentation index files on `develop`, mark the completed Step 1 plan `docs/plans/doc/646-draft-control-plane-rfc.md` complete with `9c30195`, and publish a verified candidate revision for Codex round 2 review and Owner disposition.

Scope exclusions: Formal Owner acceptance of `proposed` decisions remains pending round 2 review; updating `kits/workstation/README.md` (currently on `feature/sandboxed-workstation` and absent from `develop`) is tracked as a branch-coordination dependency; authoring `docs/roadmaps/workstation-control-plane.md` belongs to Step 3 (`NobleFactor/noblefactor-engprod#645`); and software implementation remains separate.

## Issue 644

[Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644) is Step 2 of [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642) under [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643). It iterates on the Step 1 draft merged at `9c30195` until the design and decision companion pass independent review and Owner acceptance.

## 3. Current state

Commit `9c30195` on `develop` holds the initial draft RFC (`docs/architecture/workstation/1-control-plane.md`) and seven `proposed` decision records (`docs/architecture/workstation/1-control-plane.decisions.md`). Codex reviewed `9c30195` on 2026-11-30 and recorded twelve findings (eight High, four Medium) recommending further work before acceptance: missing guest-to-broker path while the laptop sleeps, teardown-only Git dirty checks missing write-time agent-error recovery, missing per-host native conversation durability during runtime replacement, overly coarse environment-wide fencing revoking healthy sibling roles, uncoordinated cross-view approval resolution, per-run vs. collection watch cursor mismatch without a `List` snapshot cursor, omitted kit-level `DENY` evaluation precedence, missing immutable verification snapshot contract for auditor and reviewer roles, incomplete Protobuf service signatures and REST route mappings, colliding multi-device editor tunnel names, omitted DevLore shared-service lifecycle ownership under D6, and inaccurate prototype `sbxenv.yaml` evidence citation in `WCP-003`.

## 4. Design impact

Revises `docs/architecture/workstation/1-control-plane.md` and `docs/architecture/workstation/1-control-plane.decisions.md` (adding new `proposed` decision records for sandbox-host control-plane placement / two-tier guest auth and host-side Git recovery capture), adds `docs/architecture/workstation/index.md`, and adds cross-references in `docs/architecture/agentic-developer-workstation.md`, `docs/architecture/agentic-developer-workstation.decisions.md`, `docs/roadmaps/agentic-developer-workstation.md`, and `docs/index.md` without creating competing definitions or marking any unresolved choice accepted before Owner approval.

## 5. Proposed implementation

1. **Resolve High-severity findings F1–F8:**
   - **F1 (Role access while laptop sleeps):** Colocate the authoritative workstation control-plane service on the always-awake sandbox host beside `sandboxd`; split APIs into Operator tier and hypervisor-authenticated Guest Role-Launcher tier scoped to one `(environment_id, runtime_id, runtime_fencing_epoch)` (`WCP-008`). Draw the concrete end-to-end flow for **laptop asleep + sandbox running + iPad opens an existing role**, naming the sandbox-host component that authenticates the request and commits the binding, and show DevLore's existing SSH executor-bundle leg (`plan.logon`) and SSH operator-tier access to the persistent workstation service as distinct operations.
   - **F2 (Git recovery after agent error):** Adopt the three-clone host layout and host-owned Git recovery service and trusted publisher (`WCP-003` / `WCP-009`) retaining immutable recovery points before acknowledging **stage** (including conflict entries and split-index files), **commit**, **stash** (with untracked/ignored files), and **push** (expected old OID + unknown-reply retention). Require verified `PreservationReceipt` evidence before destructive deletion, replacement, or `PRESERVE_WORKSPACES`, keep `DirtyState.stash_count` diagnostic only, and make the acceptance check whether the host can restore each acknowledged stash after the agent clears the stash list.
   - **F3 (Native conversation durability and recovery scope):** Add per-host `NativeStateContract` (`durable_verified`, `exportable`, `ephemeral_only`, `unverified`) to `HostServer` and the survival matrix; require `VerifyNativeStatePreserved` before `ReplaceRuntime` or `DeleteRuntime` destroys a VM holding `BOUND` roles and fail closed on unverified or failed preservation. Enforce that Owner approval to replace one lost role (for example, `Coder`) covers only that role: before destroying a shared microVM, the control plane must account for every other role binding, every pending approval, every protected workspace, and every operation with an `UNKNOWN` outcome.
   - **F4 (Scoped fencing):** Split fencing into `runtime_fencing_epoch` (Environment → `SandboxRuntime`, bumped only on `ReplaceRuntime`) and `role_fencing_epoch` (per `RoleBinding`, paired with `binding_revision`, bumped only on single-role S8 `RecordSuccession`) so four healthy sibling roles continue uninterrupted.
   - **F5 (Approval authority and single-slot coordination):** Because all five roles share one runtime identity, specify how the sandbox host verifies who may answer a human approval (human-authenticated Operator/Editor-Identity principal minted outside guest agent write reach, rejecting guest-runtime-only callers) and who may submit an auditor or reviewer verdict (host-isolated verifier credentials vs. untrusted shared-guest claims). Add `ResolveApproval` and `GetApproval` with one decision slot keyed strictly by `(environment_id, role, binding_revision, native_session_id, native_turn_id, native_request_id)` without `scope_hash`; store `expected_scope_hash` on that slot and reject a changed or mismatched scope inside the lock, persist `ApprovalReceipt`, retain `UNKNOWN` on lost reply until native readback, and return the single recorded verdict to competing views.
   - **F6 (Collection watch cursor and multi-resource transactions):** Replace per-run `seq` on collection watches with a control-plane-store monotonic 64-bit `store_revision` paired with a per-transaction monotonic `event_ordinal` (`resume_token = "<collection>:<store_revision>:<event_ordinal>"`, or indivisible transaction batches) so disconnecting after the first event of a transaction that mutates two watched resources never drops the second event on resume; return `list_revision = "<collection>:<store_revision>:max"` on every `List*Response`.
   - **F7 (Egress policy precedence and kit lifecycle constraint):** Publish one canonical seven-level decision table (`global DENY` → `kit DENY` → `runtime DENY` → `runtime ALLOW` → `kit ALLOW` → `global ALLOW` → `BaseStance`) shared identically by `CheckPolicy` and host-proxy enforcement, returning `winning_rule_id` and `winning_scope`. Record Codex's reviewer recommendation (`kit DENY` over `runtime ALLOW`) in `WCP-007` for Owner disposition, make explicit that Docker `network-policy@1` host-level `deny` rules in a kit are boot-immutable (adding or modifying such a kit requires sandbox creation / `ReplaceRuntime`), and qualify enforcement behavior on the workstation's pinned `sbx` version.
   - **F8 (Immutable verification snapshots and pre-commit tree binding):** Add `VerificationSnapshot` (`CreateVerificationSnapshot`, `GetVerificationSnapshot`, `RecordVerificationReceipt`) backed by the host Git recovery store and read-only guest mounts (`/home/agent/Snapshots/<snapshot_id>`). Because a pre-commit hook runs before the candidate commit exists, bind pre-commit receipts to the immutable host-captured staged **`candidate_tree_oid`** and **`base_commit_oid`** (with optional `candidate_commit_oid` for post-commit/PR review) plus `policy_digest` and `check_env_digest`, and require the commit/integration gate to verify that the resulting commit's tree matches `candidate_tree_oid` and its parent matches `base_commit_oid` (invalidating the receipt if anything is restaged during audit).
2. **Resolve Medium-severity findings F9–F12:**
   - **F9 (Complete service signatures and REST/SSE mappings):** Add full Protobuf `service` blocks and a 1:1 RPC-to-REST/SSE + privilege-tier table covering every public RPC including `ReconcileRoleCreation`, `StopScopedTarget`, `InspectDirtyState`, `ResolveApproval`, `GetApproval`, `CreateVerificationSnapshot`, `RecordVerificationReceipt`, and Git recovery operations.
   - **F10 (Multi-device tunnel naming within 20-character limit):** Correct `WCP-005` so `SandboxRuntimeSpec.sandbox_name` retains `sbx`'s 2–63-character bound while `EditorBackendSpec.instance_name` enforces the VS Code CLI's hard **20-character maximum** (`code tunnel --name`); derive tunnel names from `(schedule_key, backend_id)` reserving space inside the 20-character limit for a deterministic hash and backend discriminator, and verify with an acceptance test where two backends share the same first 20 unfiltered characters and reconnect independently to their original backends.
   - **F11 (Shared-service lifecycle under D6):** Expand §5.5 with DevLore `op.Resource` ownership and lifecycle contracts for shared services (Evidence Archive, Host Git Recovery, Access Router, OTel Collector, Workstation Control Plane), walking a failed shared-service upgrade and rollback case with explicit owners.
   - **F12 (Accurate prototype evidence in `WCP-003`):** Cite `noblefactor-engprod/sbxenv.yaml` at `be8d8cfbc114` (primary `clone: true` only) separately from `devlore-cli/sbxenv.yaml` and `personal/sbxenv.yaml` (primary `clone: true` plus read-only `additionalWorkspaces` to `engprod`) and distinguish declared mounts, proposed layout, and unqualified live permissions.
3. **Cross-references and bookkeeping:**
   - Add `docs/architecture/workstation/index.md` and link `docs/architecture/workstation/1-control-plane.md` and `1-control-plane.decisions.md` from `docs/architecture/agentic-developer-workstation.md`, `docs/architecture/agentic-developer-workstation.decisions.md`, `docs/roadmaps/agentic-developer-workstation.md`, and `docs/index.md`.
   - Record the coordination dependency for `kits/workstation/README.md` (currently on `feature/sandboxed-workstation`).
   - Update `docs/plans/doc/646-draft-control-plane-rfc.md` to `status: complete` citing merge commit `9c30195`.

## 6. Alternatives and challenges

- Kit egress `DENY` precedence (F7): Codex recommends `kit DENY` over `runtime ALLOW` with the explicit boot-immutable kit creation constraint (Docker `network-policy@1`) qualified on the workstation's pinned `sbx` version; both protective-floor precedence and allow-only kit validation remain documented in `WCP-007` as `proposed` for Owner disposition.
- Step 2 review iteration: Because formal review is iterative, a PR publishing round 2 for Codex recheck advances `#644` without closing `#644` until Codex rechecks and the Owner accepts or dispositions all decisions.

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| All 12 Codex findings and 6 drafting clarifications resolved | Each finding F1–F12 and follow-up detail maps cleanly to revised RFC sections, Protobuf signatures, REST/SSE + privilege-tier mappings, acceptance scenarios, and decision records | Traceability matrix and direct inspection | `doc/644-design-control-plane` branch |
| Cross-references aligned | Workstation RFC, parent decisions, parent roadmap, workstation subfolder index, and docs index link cleanly with zero competing definitions | Link/anchor verifier and direct inspection | `doc/644-design-control-plane` branch |
| Repository quality gate | `make check` passes locally and CI `quality-gate` passes on the published head | Local `make check` and GitHub Actions run | Local worktree and PR |
| Independent round 2 review and Owner disposition | Codex rechecks all 12 findings and follow-up details, and Owner accepts or dispositions decisions | Review record and `#644` comment | `NobleFactor/noblefactor-engprod#644` |

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes (RFC, decisions, cross-references revised) | Committed revision passing `make check` | Ready for round 2 review |
| Merge | Yes (reviewed design merged to `develop`) | Owner squash-merge PR after round 2 review | Pending |
| Deployment | No (documentation-only design deliverable) | N/A | N/A |
| Verification | Yes (`make check`, CI `quality-gate`, Codex round 2 recheck, Owner disposition) | Recorded on `#644` | Pending |

## 9. Implementation phases

### 9.1 Phase 1: Revise RFC and decision companion for findings F1–F12 and follow-up clarifications

- [x] Revise `docs/architecture/workstation/1-control-plane.md` addressing F1–F11 and all six Codex drafting clarifications with full Protobuf `service` blocks, 1:1 REST/SSE + privilege-tier mappings, sleeping-laptop sequence diagram, and updated quality scenarios.
- [x] Revise `docs/architecture/workstation/1-control-plane.decisions.md` updating `WCP-001`–`WCP-007` (fixing F7 with kit-creation lifecycle constraint, F10 with 20-character VS Code tunnel bound, and F12) and adding `WCP-008` (sandbox-host placement, distinct SSH paths, and two-tier guest/approval auth) and `WCP-009` (host-side Git recovery capture and pre-commit tree-bound verification snapshots), all `proposed`.

### 9.2 Phase 2: Align cross-references and close Step 1 plan metadata

- [x] Add `docs/architecture/workstation/index.md` and update cross-references in `docs/architecture/agentic-developer-workstation.md`, `docs/architecture/agentic-developer-workstation.decisions.md`, `docs/roadmaps/agentic-developer-workstation.md`, and `docs/index.md`.
- [x] Mark `docs/plans/doc/646-draft-control-plane-rfc.md` `status: complete` citing `9c30195`.
- [x] Update this plan's phase boxes in the commit that completes Phases 1 and 2.

### 9.3 Phase 3: Verify and hand off for Codex round 2 review

- [ ] Run `make check`, link/anchor checks, one-line prose checks, and YAML footer checks on the exact candidate revision.
- [ ] Push branch (or publish PR advancing `#644` without closing it) for Codex round 2 recheck and Owner disposition.

## 10. Files and related assets

- Create: `docs/plans/doc/644-design-control-plane.md` (this plan).
- Create: `docs/architecture/workstation/index.md`.
- Modify: `docs/architecture/workstation/1-control-plane.md`.
- Modify: `docs/architecture/workstation/1-control-plane.decisions.md`.
- Modify: `docs/architecture/agentic-developer-workstation.md`.
- Modify: `docs/architecture/agentic-developer-workstation.decisions.md`.
- Modify: `docs/roadmaps/agentic-developer-workstation.md`.
- Modify: `docs/index.md`.
- Modify: `docs/plans/doc/646-draft-control-plane-rfc.md`.

## 11. Dependencies, overlaps and blockers

Step 1 (`NobleFactor/noblefactor-engprod#646`) is closed at `9c30195`. `kits/workstation/README.md` lives on `feature/sandboxed-workstation` and is tracked as a branch-coordination dependency until merged to `develop`. Step 3 (`NobleFactor/noblefactor-engprod#645`) remains blocked by `#644`.

## 12. Approval and departures

- 2026-11-30: Codex published round 1 independent design review of `9c30195` with 12 findings.
- 2026-11-30: Owner directed iterating on the design for round 2 review ("Let's iterate. Update the design and let's go for another round of review.").
- 2026-11-30: Codex sent follow-up reviewer recommendation (`kit DENY` over `runtime ALLOW` with boot-immutable kit creation lifecycle constraint qualified on pinned `sbx`) and six concrete drafting clarifications (broker placement, approval authority and single decision slot, recovery scope and diagnostic `stash_count`, multi-resource watch replay cursor, pre-commit `candidate_tree_oid`, and 20-character VS Code tunnel limit).

## 13. Completion review

Pending Codex round 2 recheck, Owner acceptance/disposition of decisions `WCP-001` through `WCP-009`, and merge to `develop`.
