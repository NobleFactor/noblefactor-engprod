---
title: "Plan: Revise workstation control-plane design for Codex review findings and align cross-references"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/644
status: complete
created: 2026-11-30
updated: 2026-12-06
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
| All round 1–8 Codex findings and `#644` ↔ `#649`/`#650` reconciliation items resolved | Each finding and cross-design interface maps cleanly to revised RFC sections (including §9.1 `WCP` ↔ `WSB` crosswalk), Protobuf contracts (70 RPCs across 7 services, including `GitCommit` amend, `GitStash` active-stash operations, two-mode `WorkspaceSpec.Mode`, and pre-export producer fencing + host post-pause generation verification), REST/SSE + privilege-tier + precondition mappings, `docs/github-branch-protection.md` §2.1/§6, `docs/reference/sbx-proxy-capabilities.md` (`sbx v0.55.0`), joint acceptance scenarios (Q1–Q13), and accepted decision records (`WCP-001`–`WCP-009`) | Traceability review, `protoc` compile, live GitHub ruleset readback, and direct inspection | Merged in PR `#656` (`53fa74c`) and closing `#644` disposition PR |
| Cross-references aligned | Workstation RFC, parent decisions, parent roadmap, workstation subfolder index, `sbx` proxy capability reference, branch-protection policy, and docs index link cleanly with zero competing definitions (noting 2 inherited pre-existing broken review links on `docs/index.md` lines 48 and 50 from `#641`, left untouched as out-of-scope; `kits/workstation/README.md` and reciprocal `2-sandbox.md` links coordinated with PR `#655`) | Link/anchor verifier and direct inspection | `doc/644-design-control-plane` closing branch |
| Repository quality gate | `make check` passes locally and all four CI checks (`quality-gate`, `test-macos`, `test-windows (windows-11-arm)`, `test-windows (windows-2025)`) pass on the exact pushed SHA | Local `make check` and GitHub Actions run | PR `#656` (run `#47476037995`) and closing `#644` PR |
| Independent review acceptance and Owner disposition | Codex verified the round 8 candidate (PR `#656` merged at `53fa74c`, post-merge audit PASS) and Owner accepted `WCP-001`–`WCP-009` on 2026-12-05 with refinements to `WCP-003`, `WCP-006`, and `WCP-008` | Review record, accepted YAML footers, and `#644` closing comment | `NobleFactor/noblefactor-engprod#644` |

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes (RFC, decisions, `sbx` proxy reference, branch-protection policy, Step 1 evidence, cross-references, `#644` ↔ `#649`/`#650` reconciliation, and 2026-12-05 Owner acceptance edits) | Committed revisions passing `make check` and `protoc` | Complete |
| Merge | Yes (reviewed and Owner-accepted design merged to `develop`) | PR `#656` merged at `53fa74c`; PR `#655` merged at `9b1ec2f` | Owner acceptance and the roadmap (#645) await the combined merge |
| Deployment | No (documentation-only design deliverable) | N/A | N/A |
| Verification | Yes (`make check`, `protoc`, all 4 CI checks on pushed SHA, Codex round 8 review, Owner acceptance) | Recorded on `#644` | Round 8 verified on `53fa74c`; combined PR verification pending |

## 9. Implementation phases

### 9.1 Phase 1: Revise RFC, branch-protection policy, and decision companion across rounds 1–6 review findings and `#644` ↔ `#650` reconciliation

- [x] Revise `docs/architecture/workstation/1-control-plane.md` addressing all round 1–6 findings and Codex's `#644` ↔ `#649`/`#650` reconciliation review (70 RPCs across 7 services: GitHub ruleset `12426847` `strict=true` + `quality-gate` named as protected-branch merge authority with `VerifyIntegrationGate` scoped as local / future optional `devlore-verification-gate` check; primary `/run/sandbox/source` object-borrowing + additional origin-cloned `HOST_MANAGED_WORKTREE` layout behind kit `git` shim and VS Code `git.path` supporting `GitCommit(amend=true, expected_head_oid)` and `GitStash(PUSH|LIST|APPLY|POP|DROP|CLEAR)` with bound `(target_stash_id, expected_stash_oid)`; concrete host-enforced write-time intercepting workspace mount for designated permanent drafts verifying distinct `V1`/`V2`/`V3` versions and rename-over refusal before mutation; `noblefactor-agents` push custody strictly on host inside `git-recovery` vs. non-push guest `star`/`gh`; pre-export native producer fencing (`producer_fenced_before_export=true`) + host post-pause generation check (`host_observed_post_pause_generation == exported_store_generation`) + zero guest execution/RPCs after pause + explicit `ResumeQuiescedRuntime` barrier release and `revoked_inventory_revisions`; stable per-runtime authenticated `workstation-gateway` + split operation-accurate outage table matching RPC grants; caller `environment_id` → host-derived `environment_identity_key` naming handoff with dotted local `sandbox_name`, hyphen-only `portable_runtime_name`, `<= 20`-char `#1000+` tunnel reservation, default `d0` vs. independent `d1`/`i1` backends (`WSB-007`), and `StartupReadinessStatus`; `WSB-002`/`WSB-010` policy inputs and three-way retention split; §9.1 `WCP` ↔ `WSB` crosswalk mapping `WSB-Q1`/`WSB-Q7`/`WSB-Q8`/`WSB-Q10`; bare-named DevLore `service.NewResource(env, "", "workstation-cp")` + writable post-rollback slot restoration; and extended joint acceptance tests Q1, Q3/`WSB-Q6`, Q4, Q8/`WSB-Q10`, Q9, Q10/`WSB-Q1`/`WSB-Q7`/`WSB-Q8`, Q11).
- [x] Update `docs/github-branch-protection.md` §2.1 (lines 65 and 72) and §6 with the 2026-12-01 live effective readback confirming `strict_required_status_checks_policy: true` on `quality-gate` under organization ruleset `12426847`.
- [x] Revise `docs/architecture/workstation/1-control-plane.decisions.md` updating `WCP-001`–`WCP-009` (all `proposed`, `approved_by: null`, `decided_at: null`).

### 9.2 Phase 2: Align cross-references and Step 1 plan evidence

- [x] Add `docs/architecture/workstation/index.md` and update cross-references in `docs/architecture/agentic-developer-workstation.md`, `docs/architecture/agentic-developer-workstation.decisions.md`, `docs/roadmaps/agentic-developer-workstation.md`, and `docs/index.md`.
- [x] Update `docs/plans/doc/646-draft-control-plane-rfc.md` (`status: complete`) recording that all four PR `#647` jobs passed on GitHub test merge `ccf9d7c` for PR head `8ff67ae`, alongside the post-merge `push` run `46542167200` on `9c30195` (macOS timing failure `job/142283401255`) and identical Git tree `4342e094f659c3353583fd93fd640f42f4af57b2`.
- [x] Update this plan's phase boxes in the commit that completes Phases 1 and 2.

### 9.3 Phase 3: Merge Round 8 candidate (`PR #656`) and record Owner acceptance of `WCP-001`–`WCP-009`

- [x] Land Codex-reviewed Round 8 control-plane design candidate via PR `#656` (`53fa74c955d523cd90b1c96997a46522f5851312`, CI run `#47476037995` attempt `1`, Codex post-merge audit PASS).
- [x] Record Owner's 2026-12-05 acceptance of `WCP-001`–`WCP-009` (including Owner simplifications/restatements to `WCP-003`, `WCP-006`, and `WCP-008`), add `docs/reference/sbx-proxy-capabilities.md` (`sbx v0.55.0`), update document statuses to `Accepted`/`approved`, and verify `make check` and `protoc`.

## 10. Files and related assets

### Workstation control-plane design (`#644`)

- Create: `docs/plans/doc/644-design-control-plane.md` (this plan).
- Create: `docs/architecture/workstation/index.md`.
- Create: `docs/reference/sbx-proxy-capabilities.md`.
- Modify: `docs/architecture/workstation/1-control-plane.md`.
- Modify: `docs/architecture/workstation/1-control-plane.decisions.md`.
- Modify: `docs/architecture/agentic-developer-workstation.md`.
- Modify: `docs/architecture/agentic-developer-workstation.decisions.md`.
- Modify: `docs/roadmaps/agentic-developer-workstation.md`.
- Modify: `docs/index.md`.
- Modify: `docs/github-branch-protection.md`.
- Modify: `docs/plans/doc/646-draft-control-plane-rfc.md`.

### PR-script template and delivery tooling carried on PR `#653` / `#656` (distinct from `#644` workstation design findings)

- Modify: `docs/guides/pr-script-template.md` and `cmd/git-deliver-pr/` (Go `git deliver-pr` landed and verified in PR `#656`, `53fa74c`).

## 11. Dependencies, overlaps and blockers

Step 1 (`NobleFactor/noblefactor-engprod#646`) is closed at `9c30195`. PR `#656` merged Round 8 to `develop` at `53fa74c`. Sibling workstation sandbox PR `#655` (`#650`) pins the `53fa74c` SHA-256 of `1-control-plane.md` and `1-control-plane.decisions.md` and brings `kits/workstation/README.md` plus reciprocal `2-sandbox.md` index links to `develop`; the combined design and roadmap candidate includes the Owner acceptance on top of the merged sandbox changes. Two pre-existing broken links in `docs/index.md` lines 48 and 50 (historical review files removed in `#641`) are inherited out-of-scope exceptions. Step 3 (`NobleFactor/noblefactor-engprod#645`) is unblocked by Owner's 2026-12-05 acceptance of `WCP-001`–`WCP-009`.

## 12. Approval and departures

- 2026-11-30: Codex published round 1 independent design review of `9c30195` with 12 findings.
- 2026-11-30: Owner directed iterating on the design for round 2 review ("Let's iterate. Update the design and let's go for another round of review.").
- 2026-11-30: Codex sent follow-up reviewer recommendation (`kit DENY` over `runtime ALLOW` with boot-immutable kit creation lifecycle constraint qualified on pinned `sbx`) and six concrete drafting clarifications.
- 2026-12-01: Codex published round 2 pre-commit review closing F1 and F12; Owner committed round 2 baseline at `294a83d` and opened PR `#653`.
- 2026-12-01: Codex published round 3 design review closing delayed-turn stop (H5) and post-compaction approval discovery (H6) and identifying script, Step 1 CI, and design findings addressed in round 4.
- 2026-12-01: Owner enabled `strict_required_status_checks_policy: true` on organization ruleset `12426847` (`quality-gate`) and clarified in-sandbox data-loss boundaries; Codex published amended round 4 review closing approval-scope recovery, scoped-stop etags, HTTP matcher coverage, and relay tunnel identity, while identifying two PR-script hold defects (validating `headRefOid` before any PATCH and delimited script-owned PR body updates protecting inline Owner edits), four design alignment items (branch-protection policy + RFC alignment, write-time permanent-draft preservation, `ResumeQuiescedRuntime` barrier release, and bare DevLore `service.Resource` names + writable post-rollback store), and the Step 1 `ccf9d7c` test-merge checkout wording—all addressed in the round 5 candidate.
- 2026-12-01: Codex published two standalone reconciliation reviews comparing the uncommitted `#644` control-plane worktree and Claude Code's uncommitted `#649`/`#650` sandbox worktree. Owner approved folding the `#644` control-plane interface specifications and shared joint acceptance tests directly into the `#644` candidate (round 6) before updating PR `#653`.
- 2026-12-01: Codex published the round 6 combined review verifying all round 4 closures and reconciliation interfaces, while retaining the publication hold for two PR-script issues (pinning both phases strictly to `#653` with no creation fallback and delimiting Part 2 `## Time` to preserve trailing Owner notes) and holding `#644` open for five concrete design refinements (adding host `GitCommit` amend and `GitStash` active-stash select/drop operations; fencing native producers before final export with host post-pause generation comparison across the export-to-pause interval; splitting the §5.1 outage table to match RPC grants; fixing `EnsureEditorBackend` caller `environment_id` handoff and `WSB-007`/`WSB-Q7`/`WSB-Q8`/`WSB-Q10` test mappings; and asserting distinct `V1`/`V2`/`V3` draft version reasons/digests plus rename-over refusal in Q3). All seven items were resolved in the round 7/8 candidate.
- 2026-12-01: Owner directed including the two round 6 PR-script corrections in the shared template (`docs/guides/pr-script-template.md`, both Bash and PowerShell examples) plus focused mocked-GitHub regression coverage (`tests/Test-PrScriptLifecycle`) in the next revision of PR `#653`, explicitly distinguished from the `#644` workstation design findings.
- 2026-12-05: Owner merged PR `#656` (`53fa74c955d523cd90b1c96997a46522f5851312`) landing the Codex Round 8 control-plane design candidate and `git deliver-pr` tooling; Codex post-merge audit returned PASS.
- 2026-12-05: Owner walked and accepted all nine control-plane decisions (`WCP-001`–`WCP-009`): accepted `WCP-001`, `WCP-002`, `WCP-004`, `WCP-005`, `WCP-007`, and `WCP-009` as written; simplified `WCP-003` to two workspace modes only (`HOST_MANAGED_WORKTREE` + `SCRATCH`, dropping `DIRECT` and `HOST_WORKTREE` because read/write repos are never shared between host and sandboxes); restated `WCP-006` to use `sbx` host-proxy token injection wherever outbound API calls need sandbox-safe tokens (including non-push `noblefactor-agents` GitHub metadata tokens for `gh`/`star`) while keeping push and Owner credentials strictly host-executed; restated `WCP-008` to distinguish the always-awake control plane (capable of managing one or many hosts) from each sandbox host's always-local service and recovery; and directed capturing the `sbx v0.55.0` proxy capability table in `docs/reference/sbx-proxy-capabilities.md`.

## 13. Completion review

Round 8 design candidate merged via PR `#656` (`53fa74c955d523cd90b1c96997a46522f5851312`, CI run `#47476037995` attempt `1`, Codex audit PASS). All nine decisions (`WCP-001`–`WCP-009`) were accepted by Owner David Noble on 2026-12-05 and recorded alongside `docs/reference/sbx-proxy-capabilities.md`, unblocking Step 3 (`NobleFactor/noblefactor-engprod#645`, control-plane implementation roadmap and Planner handoff). The Owner directed the design acceptance and roadmap (#645) to land in the same PR.
