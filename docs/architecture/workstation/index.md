---
title: "Workstation architecture"
status: approved
created: 2026-12-01
updated: 2026-12-20
---

<a id="workstation-architecture"></a>

# Workstation architecture

[Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Roadmap](../../roadmaps/agentic-developer-workstation.md) · [Documentation index](../../index.md)

This folder holds detailed subsystem architecture specifications elaborating the [agentic developer workstation](../agentic-developer-workstation.md) system design without duplicating or competing with its top-level goals (R1–R10), boundaries (WORKSTATION-001 to WORKSTATION-005), or interaction contracts (I1–I7, S8).

## 1. Documents in this folder

The [control-plane implementation roadmap](../../roadmaps/workstation-control-plane.md) gives the delivery increments and qualification criteria for the accepted control-plane design.

| Subsystem | Design specification | Decision companion | Status |
| --- | --- | --- | --- |
| Workstation control plane | [Workstation control plane](1-control-plane.md) | [Workstation control plane decisions](1-control-plane.decisions.md) | Accepted RFC (`WCP-001`–`WCP-009` `accepted` 2026-12-05, `WCP-010` `accepted` 2026-12-19) |
| Workstation sandbox | [Workstation sandbox](2-sandbox.md) | [Workstation sandbox decisions](2-sandbox.decisions.md) | Accepted RFC (`WSB-001`–`WSB-010` `accepted` 2026-12-05, `WSB-011` `accepted` 2026-12-09, `WSB-012` `accepted` 2026-12-13) |

## 2. Authoritative boundaries

- [Agentic developer workstation](../agentic-developer-workstation.md) and its [decision companion](../agentic-developer-workstation.decisions.md) remain authoritative for system goals (R1–R10), settled workstation boundaries (WORKSTATION-001 to WORKSTATION-003), proposed boundaries (WORKSTATION-004 to WORKSTATION-005), interaction lifecycles (I1–I7), session succession (S8), and open workstation decisions (D1–D8).
- [Workstation control plane](1-control-plane.md), its [decision companion](1-control-plane.decisions.md), and [Docker Sandboxes (`sbx`) proxy capabilities](../../reference/sbx-proxy-capabilities.md) specify the accepted control-plane resource schemas, Protobuf service contracts, REST/SSE + privilege-tier mappings, always-awake control plane vs. per-host service placement, write-time Git recovery, immutable verification snapshots, canonical egress precedence, and DevLore lifecycle interface (D6).
- [Workstation sandbox](2-sandbox.md) and its [decision companion](2-sandbox.decisions.md), which the Owner accepted on 2026-12-05, specify the sandbox's side of those interfaces: the kit, what a schedule's sandbox holds and where, the base layer's deployment, start-up and its readiness report, the `git` shim, editor access, and the gateway as the sandbox sees it. This index links both RFCs. Where they share an interface, the control-plane RFC owns the host's side: the service, its records, and its enforcement. The sandbox RFC owns the sandbox's side: what runs in the sandbox and how it calls that service.
- [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md) owns delivery waves, qualification gates, and scenario walkthroughs for the workstation; the [control-plane implementation roadmap](../../roadmaps/workstation-control-plane.md) is its Step 3 deliverable ([Produce the workstation control-plane implementation roadmap (`NobleFactor/noblefactor-engprod#645`)](https://github.com/NobleFactor/noblefactor-engprod/issues/645)).
- Prototype kit reference: the [kit's README](../../../kits/workstation/README.md) is on `develop` and tells what the prototype does today from what the sandbox design decides. The kit's other files are on branch `feature/sandboxed-workstation` until that branch merges.
