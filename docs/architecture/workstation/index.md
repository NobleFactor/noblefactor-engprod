---
title: "Workstation architecture"
status: draft
created: 2026-12-01
updated: 2026-12-01
---

<a id="workstation-architecture"></a>

# Workstation architecture

[Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Roadmap](../../roadmaps/agentic-developer-workstation.md) · [Documentation index](../../index.md)

This folder holds detailed subsystem architecture specifications elaborating the [agentic developer workstation](../agentic-developer-workstation.md) system design without duplicating or competing with its top-level goals (R1–R10), boundaries (W1–W5), or interaction contracts (I1–I7, S8).

## 1. Documents in this folder

| Subsystem | Design specification | Decision companion | Status |
| --- | --- | --- | --- |
| Workstation control plane | [Workstation control plane](1-control-plane.md) | [Workstation control plane decisions](1-control-plane.decisions.md) | Draft RFC (`WCP-001`–`WCP-009` `proposed`) |

## 2. Authoritative boundaries

- [Agentic developer workstation](../agentic-developer-workstation.md) and its [decision companion](../agentic-developer-workstation.decisions.md) remain authoritative for system goals (R1–R10), settled workstation boundaries (W1–W3), proposed boundaries (W4–W5), interaction lifecycles (I1–I7), session succession (S8), and open workstation decisions (D1–D6).
- [Workstation control plane](1-control-plane.md) and its [decision companion](1-control-plane.decisions.md) specify the concrete control-plane resource schemas, Protobuf service contracts, REST/SSE + privilege-tier mappings, sandbox-host placement, write-time Git recovery, immutable verification snapshots, canonical egress precedence, and DevLore lifecycle interface (D6).
- [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md) owns delivery waves, qualification gates, and scenario walkthroughs for the workstation; the control-plane implementation roadmap will be produced separately in Step 3 ([Produce the workstation control-plane implementation roadmap (`NobleFactor/noblefactor-engprod#645`)](https://github.com/NobleFactor/noblefactor-engprod/issues/645)).
- Prototype kit reference: `kits/workstation/README.md` currently lives on branch `feature/sandboxed-workstation` and is absent from `develop`; cross-references there are tracked as a branch-coordination dependency until merged.
