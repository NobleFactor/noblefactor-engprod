---
title: "Engineering documentation"
status: draft
created: 2026-10-29
updated: 2026-12-23
---

<a id="engineering-handbook"></a>

# Engineering documentation

Use the [engineering handbook](engineering/index.md) for NobleFactor's shared process, required work records, agent responsibilities, standards and procedures. Small role entry points guide agents to the detailed material needed for their assignments.

## 1. Workflow and responsibilities

- [Handbook entry](engineering/index.md): authority, audience, reading paths and effective host instructions.
- [Process](engineering/process.md): outcomes, approvals, implementation, integration and completion.
- [Work organization](engineering/work-organization.md): issues, schedules, dependencies and amendments.
- [Work assets](engineering/work-assets.md): designs, plans, approvals, locations, links and freshness.
- [Agent operation](engineering/agent-operation.md): authority, visibility, coordination, context and tools.
- [Release and recovery](engineering/release-and-recovery.md): additional release, signing and recovery obligations.
- [Common commandments and roles](engineering/agents/commandments.md): shared entry and specialist context.

<a id="2-standards-and-procedures"></a>

## 2. Standards, procedures and templates

- [Coding standards](standards/coding/index.md): shared, Bash, Go, PowerShell and Starlark requirements.
- [Documentation standard](standards/documentation.md): writing, metadata, source layout, links and decision records.
- [Issue standards](issue-standards.md): classification and GitHub representation.
- [Design-schedule Tasks](templates/design-schedule.md) and [agent assignment context](templates/agent-context.md): reusable design setup and explicit role assignments.
- [Work templates](templates/index.md): schedules, issues, plans, designs, decisions, completion reviews and review comments.
- [Procedures](engineering/procedures/index.md): mechanics for carrying out the process.

## 3. Designs

- [Issue data model](architecture/issue-data-model/index.md): hierarchy, attributes, collections, storage, workflow and commands.
- [Issue tracking setup roadmap](roadmaps/issue-tracking-setup.md): how anyone gets to [set the system up on their own GitHub account](architecture/issue-data-model/11-setting-up-an-account.md), in five increments.
- [Agent schedules](architecture/agent-schedule/index.md): native sessions, launchers, assignment interfaces and SBX.
- [Developer workstation](architecture/agentic-developer-workstation.md): schedule environments, role sessions and multi-device editor access.
- [Workstation control plane](architecture/workstation/index.md): control-plane resources, Protobuf wire contracts, host Git recovery, and DevLore lifecycle interface ([RFC](architecture/workstation/1-control-plane.md), [decisions](architecture/workstation/1-control-plane.decisions.md), [`sbx` proxy capabilities](reference/sbx-proxy-capabilities.md)).
- [Docker SBX proxy capabilities](reference/sbx-proxy-capabilities.md): native enforcement, credential injection and qualification evidence.
- [Workstation sandbox](architecture/workstation/2-sandbox.md): what a schedule's sandbox holds, how it starts, and how its work reaches the host that protects it ([decisions](architecture/workstation/2-sandbox.decisions.md), [kit](../kits/workstation/README.md)).
- [Workstation sandbox roadmap](roadmaps/workstation-sandbox.md): how the sandbox gets built, in two Schedules, and what it needs from the control plane.
- [Workstation roadmap](roadmaps/agentic-developer-workstation.md): delivery dependencies and the opening of implementation schedules.
- [Workstation control-plane implementation roadmap](roadmaps/workstation-control-plane.md): delivery increments and qualification criteria for the control-plane design.
- [Engineering evidence archive](architecture/engineering-evidence-archive.md): capture, shared retention, retrieval, provenance and recovery.
- [Evidence archive roadmap](roadmaps/engineering-evidence-archive.md): candidate capabilities, dependencies and acceptance evidence for planning.

<a id="3-decisions-and-preservation-evidence"></a>

## 4. Decisions and preservation evidence

- [Role-context author coverage](engineering/review/role-context-review.md): requirement mapping, five-role walkthrough, and consistency evidence.
- [Decision log](engineering/review/decisions.md): approved choices and their sources.
- [Review resolutions](engineering/review/open-decisions.md): O01–O11 and original Owner responses.
- [Original findings](https://github.com/NobleFactor/noblefactor-engprod/blob/fe18e5880ca4d5f02df27912bab789ac184ce58e/ENGINEERING-DOCUMENTATION-REVIEW.findings.md), [adoption review](engineering/review/adoption-review.md) and [conflict register](engineering/review/conflicts.md).
- [Requirement migration](engineering/review/requirement-migration.md): the 58 inventory groups and nineteen original agent rules.
- [Import identities](engineering/review/worktree-import.json), [resumption evidence](engineering/review/reconciliation-2026-11-15.json) and [original review-package description](https://github.com/NobleFactor/noblefactor-engprod/blob/fe18e5880ca4d5f02df27912bab789ac184ce58e/ENGINEERING-DOCUMENTATION-REVIEW.md).

Keep original responses, snapshots and import identities as evidence. Current instructions have their own authoritative handbook homes.

<a id="4-adoption-and-live-entrypoint-transition"></a>

## 5. Adoption and host loading

[Handbook consolidation (#420)](plans/doc/420-consolidate-engineering.md) records adoption and completion. [Handbook adoption (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551) owns the remaining role-context, skill, reading, host and formatting qualifications.

The common and role entry points are shared resources; native host loading and runtime behavior need their own evidence. [Effective host overrides](engineering/index.md#temporary-live-entrypoint-overrides) remain until their approved cutovers. Handbook publication alone does not change execution permissions.
