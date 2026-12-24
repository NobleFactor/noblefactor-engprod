---
title: "Plan: Draft the workstation control-plane architecture RFC and decision companion"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/646
status: complete
created: 2026-11-29
updated: 2026-12-01
documents:
  - kind: "Enabler feature"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/643"
    text: "Feature: Workstation control-plane design (NobleFactor/noblefactor-engprod#643)"
  - kind: "Schedule"
    url: "https://github.com/NobleFactor/noblefactor-engprod/issues/642"
    text: "Schedule: workstation control-plane architecture (NobleFactor/noblefactor-engprod#642)"
  - kind: "Draft control-plane RFC"
    path: "docs/architecture/workstation/1-control-plane.md"
    text: "Workstation control plane (Draft RFC)"
  - kind: "Draft decision records"
    path: "docs/architecture/workstation/1-control-plane.decisions.md"
    text: "Workstation control plane decisions"
  - kind: "Workstation architecture"
    path: "docs/architecture/agentic-developer-workstation.md"
    text: "Agentic developer workstation"
  - kind: "Workstation decisions"
    path: "docs/architecture/agentic-developer-workstation.decisions.md"
    text: "Agentic developer workstation decisions"
  - kind: "DevLore control plane"
    url: "https://github.com/NobleFactor/devlore-cli/blob/develop/docs/architecture/2.7-control-plane.md"
    text: "The DevLore Broker: The Control Plane and Its Wire"
---

# Plan: Draft the workstation control-plane architecture RFC and decision companion

## 1. Role assignments

Owner: David Noble. Participant (Designer): Antigravity. Reviewers: Formal design review occurs in [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644) after this draft merges to `develop`. Observers: None.

## 2. Summary and promised result

Publish the initial draft of the workstation control-plane architecture RFC at `docs/architecture/workstation/1-control-plane.md` and its companion decision records at `docs/architecture/workstation/1-control-plane.decisions.md`, passing `make check`, and merge them to `develop` as the reviewable baseline for formal design iteration in Step 2 (`NobleFactor/noblefactor-engprod#644`) and implementation roadmap delivery in Step 3 (`NobleFactor/noblefactor-engprod#645`).

Scope exclusions: Formal decision approval, cross-reference updates to existing architecture/roadmap/kit files (Step 2, `NobleFactor/noblefactor-engprod#644`), implementation roadmap authoring (Step 3, `NobleFactor/noblefactor-engprod#645`), and code implementation are outside this Task.

## Issue 646

[Draft the workstation control-plane architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#646`)](https://github.com/NobleFactor/noblefactor-engprod/issues/646) is Step 1 of [Schedule: workstation control-plane architecture (`NobleFactor/noblefactor-engprod#642`)](https://github.com/NobleFactor/noblefactor-engprod/issues/642) under [Feature: Workstation control-plane design (`NobleFactor/noblefactor-engprod#643`)](https://github.com/NobleFactor/noblefactor-engprod/issues/643). It establishes a committed, schema-level draft RFC on `develop` so subsequent formal review and iteration work against a concrete versioned baseline.

## 3. Current state

`docs/architecture/agentic-developer-workstation.md` defines mechanism-neutral workstation goals (R1–R10), boundaries (W1–W5), interactions (I1–I7), eight startup combinations, and disaster-recovery succession (S8), leaving the concrete control-plane resource and wire interface open under D6. `kits/workstation/README.md`, `kits/workstation/spec.yaml`, `kits/workstation/src/`, and the repositories' `sbxenv.yaml` files implement the Wave 1 prototype (`Start-CodeTunnel`, `New-CodeWorkspace`, `Start-AgentSession`). `NobleFactor/devlore-cli` `docs/architecture/2.7-control-plane.md` and `2.8-eventing-infrastructure.md` define DevLore's local HTTP/2 broker listener (`h2c` on Unix domain socket or Windows named pipe), SSH remote execution leg, and OTLP eventing.

## 4. Design impact

Creates two new draft architecture documents elaborating `docs/architecture/agentic-developer-workstation.md` without modifying existing architecture documents or claiming approval of unresolved choices. All new architectural choices are recorded with `status: proposed` and `approved_by: null` in `docs/architecture/workstation/1-control-plane.decisions.md`.

## 5. Proposed implementation

Author two documents conforming to `docs/standards/documentation.md` (US English, Google style, arc42 sections per `docs/templates/design.md`, one physical source line per prose paragraph, hierarchical numbering, catalog/working frontmatter, and ordered YAML decision footers per `docs/templates/decision.md`):

- `docs/architecture/workstation/1-control-plane.md` (`type: RFC`, `status: Draft`) specifying the resource and identity model (`Environment`, `SandboxRuntime`, `Workspace`, `EditorBackend`, `HostServer`, `RoleBinding`, `OperationReceipt`, `NetworkPolicy`, `CredentialBinding`), the Protobuf-first dual facade (gRPC + curl-native REST/JSON and `Last-Event-ID`-resumable SSE) on DevLore's local HTTP/2 broker listener, SSH remote execution and OTLP eventing hops, compliance with W1–W5, runtime mapping onto I1–I7 / eight startup combinations / S8 fencing and succession, steady-state D6 adoption boundary, and quality scenarios.
- `docs/architecture/workstation/1-control-plane.decisions.md` (`status: draft`) recording each major choice (dual HTTP/2 facade + SSH remote leg, top-level `Workspace` and `.git` isolation, schedule-key-to-sandbox-name mapping, off-box/iPad launcher reachability, credential and sign-in persistence across `sbx rm`, passive-audit vs. hold-and-approve network policy) as `proposed` with context, alternatives, tradeoffs, consequences, and evidence.

## 6. Alternatives and challenges

- Flat sibling `docs/architecture/workstation-control-plane.md` vs. subfolder `docs/architecture/workstation/1-control-plane.md`: Owner selected the subfolder on 2026-11-29 while leaving `docs/architecture/agentic-developer-workstation.md` in place.
- Standalone gRPC + `grpc-gateway` + mTLS daemon vs. dual gRPC + REST/SSE facade on DevLore's HTTP/2 broker listener: Owner selected the dual facade on DevLore's HTTP/2 broker listener on 2026-11-29; full tradeoffs are recorded in the decision companion.

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Complete arc42 draft RFC | `docs/architecture/workstation/1-control-plane.md` covers all required resources, dual HTTP/2 broker facade, W1–W5, I1–I7, S8, and D6 interface | Direct review of committed file | `doc/646-draft-control-plane-rfc` branch |
| Decision companion formatted to standard | `docs/architecture/workstation/1-control-plane.decisions.md` uses ordered 8-field YAML footers with unresolved choices `proposed` | Direct inspection and `make check` | `doc/646-draft-control-plane-rfc` branch |
| Repository quality gate | `make check` passes locally and CI (`quality-gate`, `test-macos`, `test-windows (windows-11-arm)`, `test-windows (windows-2025)`) passes on PR `#647` | All four jobs passed on GitHub test merge `ccf9d7c` for PR head `8ff67ae` ([quality-gate](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187440), [test-macos](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187682), [test-windows (windows-11-arm)](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981186905), [test-windows (windows-2025)](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187511)); post-merge `push` [run 46542167200](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46542167200) on `9c30195` passed `quality-gate` and both Windows jobs while `test-macos` ([job 142283401255](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46542167200/job/142283401255)) failed a Bash 3.2 `Test-PrScriptGate` timing assertion (21 s vs. 20 s ceiling) | PR `#647` (`ccf9d7c` for `8ff67ae`) and `develop` (`9c30195`) |
| Published to `develop` | PR `#647` squash-merged to `develop` as `9c301957029f197059434b3a71219b1d9c064a22` with identical Git tree `4342e094f659c3353583fd93fd640f42f4af57b2` across `8ff67ae`, `ccf9d7c`, and `9c30195` plus required `Signed-off-by:` and `Assisted-by:` trailers | Merged PR `#647`, verified tree equality, and `#646` closure comment | `NobleFactor/noblefactor-engprod` `develop` |

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes (draft RFC and decision companion authored) | Committed revision passing `make check` | Complete (`8ff67ae`) |
| Merge | Yes (goal is to merge draft RFC to `develop`) | Owner squash-merge PR closing `#646` | Complete (PR `#647`, squash commit `9c301957029f197059434b3a71219b1d9c064a22`) |
| Deployment | No (documentation-only draft; no layer or binary change) | N/A | N/A |
| Verification | Yes (`make check` and CI checks recorded accurately for PR and landed commit) | Local and GitHub Actions run results recorded on `#646` | All four jobs passed on GitHub test merge `ccf9d7c` for PR head `8ff67ae` ([quality-gate](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187440), [test-macos](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187682), [test-windows (windows-11-arm)](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981186905), [test-windows (windows-2025)](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187511)); post-merge `push` [run 46542167200](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46542167200) on `9c30195` passed `quality-gate` and both Windows jobs while `test-macos` ([job 142283401255](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46542167200/job/142283401255)) failed a Bash 3.2 `Test-PrScriptGate` timing check (21 s vs. 20 s). All three commits (`8ff67ae`, `ccf9d7c`, `9c30195`) share identical Git tree `4342e094f659c3353583fd93fd640f42f4af57b2`; any separate Owner disposition of the post-merge macOS timing failure requires its own recorded evidence |

## 9. Implementation phases

### 9.1 Phase 1: Draft RFC and decision companion

- [x] Author `docs/architecture/workstation/1-control-plane.md` (`type: RFC`, `status: Draft`).
- [x] Author `docs/architecture/workstation/1-control-plane.decisions.md` (`status: draft`).
- [x] Update this plan's phase boxes and document list in the commit that completes Phase 1.

### 9.2 Phase 2: Verify and publish PR to `develop`

- [x] Run `make check` and verify frontmatter, spelling, one-line prose layout, links/anchors, and YAML decision footers.
- [x] Publish PR targeting `develop` (closing `#646`) via Owner-run PR script and verify `quality-gate` passes on the published head.

## 10. Files and related assets

- Create: `docs/plans/doc/646-draft-control-plane-rfc.md` (this plan).
- Create: `docs/architecture/workstation/1-control-plane.md` (draft RFC).
- Create: `docs/architecture/workstation/1-control-plane.decisions.md` (draft decision companion).

## 11. Dependencies, overlaps and blockers

No upstream blockers; this Task was Step 1 of Schedule `#642` and unblocked Step 2 (`NobleFactor/noblefactor-engprod#644`) upon merge at `9c30195`.

## 12. Approval and departures

- 2026-11-29: Owner selected subfolder path `docs/architecture/workstation/1-control-plane.md`, dual gRPC + REST/SSE facade on DevLore's HTTP/2 broker listener, Option A enabler Feature `#643`, and adding Step 1 (`#646`) to draft and merge the initial RFC to `develop` ahead of formal review in Step 2 (`#644`).
- 2026-11-29: Owner ran the first script and directed proceeding to draft the RFC and decision companion ("Script completed successfully. next.").
- 2026-11-30: Owner squash-merged PR `#647` to `develop` as `9c301957029f197059434b3a71219b1d9c064a22` (`9c30195`) and authorized post-merge cleanup on `#646`.

## 13. Completion review

Complete for delivery of the Step 1 draft baseline. On PR `#647`, all four jobs passed on GitHub test merge `ccf9d7c` for PR head `8ff67ae` ([quality-gate](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187440), [test-macos](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187682), [test-windows (windows-11-arm)](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981186905), and [test-windows (windows-2025)](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46456594381/job/141981187511)). The Owner squash-merged PR `#647` into `develop` as `9c301957029f197059434b3a71219b1d9c064a22` (`9c30195`) with required `Signed-off-by:` and `Assisted-by:` trailers and closed `#646`. All three commits (`8ff67ae`, `ccf9d7c`, `9c30195`) carry identical Git tree `4342e094f659c3353583fd93fd640f42f4af57b2` (establishing content identity). A separate post-merge `push` workflow ([run 46542167200](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46542167200)) ran on `9c30195`: `quality-gate` and both Windows jobs passed, while `test-macos` ([job 142283401255](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/46542167200/job/142283401255)) failed a Bash 3.2 `Test-PrScriptGate` timing assertion at 21 seconds against a 20-second ceiling; any Owner disposition of that post-merge macOS timing failure requires its own recorded evidence. Formal design review and iteration proceed under [Plan: Revise workstation control-plane design for Codex review findings and align cross-references](644-design-control-plane.md).
