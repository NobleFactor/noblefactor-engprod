---
title: "Retained role context and handoffs"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/558
status: complete
created: 2026-12-15
updated: 2026-12-18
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

- [x] The context contract names each handoff recipient by the destination schedule's full issue key and role. The sender uses the authorized session binding for that pair and checks delivery there. Validate the Coder and Designer examples against the contract, including an unresolved destination.
- [x] The design-schedule skill and its instructions can be opened through each of the four host paths. Check the links from the host's point of view. Its header matches the other skills' headers, as the Owner directed on 2026-12-16. Identify any separately scoped changes needed to existing skills: the get-schedule-status skill links its instructions by relative paths that climb out of a host's skill folder, and #698 renames this skill to open-design-schedule.
- [x] The coverage record says what was checked and at which revision, and leaves the checks on later revisions to the PR. Its references and those in the workstation and archive documents distinguish the closed role-context delivery from this PR. Check the role names, host capabilities, decision identifiers and sources against their defining documents. Verify the archive purge sequence against its transaction contract, apart from its treatment of holds.
- [x] Every host ends each review comment it posts with the origin block, as the Owner ruled on 2026-12-16. The handbook rule and the five pages that cite it say so, and decision 68 replaces decision 58.
- [x] The PR script template waits until GitHub shows the pushed commit as the pull request's head and lists its checks before it watches them. It no longer sleeps a fixed 15 seconds, which can watch the previous commit's checks or find none.
- [x] Record the reviewed head, passing CI and exact-head technical review and standards audit on the PR. After merge, deploy the shared skill, verify it in a fresh session on each host and record the results. For a live handoff, record the receiving schedule, role and delivery receipt under the Owner's coordination grant. The [delivery record](https://github.com/NobleFactor/noblefactor-engprod/pull/616#issuecomment-7818024007) and the [post-merge checks](https://github.com/NobleFactor/noblefactor-engprod/pull/616#issuecomment-7818131960) on the PR record these.

The handbook Coder owns the contract, examples and skill. The accompanying [archive design and decision records (#623)](https://github.com/NobleFactor/noblefactor-engprod/issues/623) can be checked in parallel on [the archive schedule](https://github.com/NobleFactor/noblefactor-engprod/issues/619). What the host purge does to holds moved to #623 on [the Owner's ruling of 2026-12-16](https://github.com/NobleFactor/noblefactor-engprod/issues/623#issuecomment-7787884073), and the design is revised there after this PR merges. The combined revision goes to the Reviewer, then the Standards Auditor. The archive roadmap has its own [task (#624)](https://github.com/NobleFactor/noblefactor-engprod/issues/624).
