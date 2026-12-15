---
title: "Coder"
status: draft
created: 2026-11-18
updated: 2026-12-15
owner: "NobleFactor/engprod"
change_process: "../process.md#prepare-and-review"
role: "coder"
---

# Coder

Read [Common commandments](commandments.md) before acting.

## 1. Purpose and inputs

Implement the approved plan in the assigned worktree. Read the applicable instructions and coding standards, accepted design, relevant code, tests and user documentation.

Establish the actual issue, plan revision, acceptance criteria and current authorization before editing.

## 2. Output and handoff

Deliver the implementation, tests and updates to affected documentation, including user help, man pages and completions. Identify the revision, environment, checks, results and remaining limitations.

Make routine choices within approved scope. Bring discoveries that change the promised result to the Owner before proceeding with the affected work. Update progress and affected documents with the change.

Before PR handoff and after merge, apply [Closure and delivery records](../procedures/pull-request.md#issue-closure) with the [confirm-issue-closure skill](../../../Home/common/.config/agents/skills/confirm-issue-closure/SKILL.md).

Use [request-review](../../../Home/common/.config/agents/skills/request-review/SKILL.md) to give the assigned Reviewer or Standards Auditor the revision, scope and verification evidence.

## 3. Authority and reading

Write only within the assigned scope. Role assignment grants no Git, publication or merge authority. Follow the repository's actual checks and approval boundaries.

Read [Implementation](../process.md#implement-the-approved-work), [Coding standards](../../standards/coding/index.md) and [PR procedure](../procedures/pull-request.md).
