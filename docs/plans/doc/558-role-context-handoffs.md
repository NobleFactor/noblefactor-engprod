---
title: "Retained role context and handoffs"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/558
status: active
created: 2026-12-15
updated: 2026-12-15
documents:
  - kind: Context contract
    path: docs/engineering/agents/context.md
  - kind: Assignment examples
    path: docs/templates/agent-context.md
  - kind: Archive design
    path: docs/architecture/engineering-evidence-archive.md
---

# Retained role context and handoffs

## Issue 558

[Role context (#558)](https://github.com/NobleFactor/noblefactor-engprod/issues/558) closed after [the role entry points](https://github.com/NobleFactor/noblefactor-engprod/pull/601) and [the context contract](https://github.com/NobleFactor/noblefactor-engprod/pull/685) merged. [The original plan](558-role-entry-points.md) records that delivery. This addendum covers the examples, skills and handbook changes retained in [the combined PR](https://github.com/NobleFactor/noblefactor-engprod/pull/616) on [the engineering handbook schedule](https://github.com/NobleFactor/noblefactor-engprod/issues/551).

## Acceptance

- [ ] The context contract names each handoff recipient by the destination schedule's full issue key and role. The sender uses the authorized session binding for that pair and checks delivery there. Validate the Coder and Designer examples against the contract, including an unresolved destination.
- [ ] The design-schedule skill and its instructions can be opened through each of the four host paths. Check the links from the host's point of view and validate the skill header with the installed Codex skill validator. Identify any separately scoped changes needed to existing skills.
- [ ] The coverage record describes what was checked at this revision. Its references and those in the workstation and archive documents distinguish the closed role-context delivery from this PR. Check the role names, host capabilities, decision identifiers and sources against their defining documents. Verify the archive purge sequence against its transaction contract.
- [ ] Record the reviewed head, passing CI and exact-head technical review and standards audit on the PR. After merge, deploy the shared skill, verify it in a fresh session on each host and record the results. For a live handoff, record the receiving schedule, role and delivery receipt under the Owner's coordination grant.

The handbook Coder owns the contract, examples and skill. The accompanying [archive design and decision records (#623)](https://github.com/NobleFactor/noblefactor-engprod/issues/623) can be checked in parallel on [the archive schedule](https://github.com/NobleFactor/noblefactor-engprod/issues/619). The combined revision goes to the Reviewer, then the Standards Auditor. The archive roadmap has its own [task (#624)](https://github.com/NobleFactor/noblefactor-engprod/issues/624).
