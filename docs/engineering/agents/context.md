---
title: "Shared agent context contract"
status: draft
created: 2026-11-21
updated: 2026-12-10
owner: "NobleFactor/engprod"
change_process: "../process.md#prepare-and-review"
---

# Shared agent context contract

[Up: Common commandments](commandments.md)

Every agent starts with four things, whatever its role: the common commandments, its role page, the instructions of its repository and host, and its assignment. This page says what each holds, what an assignment names, and what an agent records about what it read. The rules themselves stay in the handbook pages linked here.

## 1. What every role receives

| Context | What it holds | Where it lives |
| --- | --- | --- |
| Common commandments | The obligations every role shares | [Common commandments](commandments.md) |
| Role page | The role's purpose, inputs, outputs, authority, and reading | [Designer](designer.md), [Planner](planner.md), [Coder](coder.md), [Reviewer](reviewer.md), or [Standards auditor](auditor.md) |
| Repository and host instructions | The rules of the repository and of the agent host, such as `AGENTS.md` and `CLAUDE.md` | The repository and the host |
| Assignment | The work the agent does now, as section 2 sets out | Given to the agent when it starts |

An agent reads these four at startup and again after compaction. It reads the rest when the work needs it: the [handbook](../index.md), the [process](../process.md), [work organization](../work-organization.md), [work assets](../work-assets.md), and the shared skills, which writ deploys to `$HOME/.config/agents/skills/` from the noblefactor-engprod layer.

## 2. The assignment

An assignment names:

- the Owner, the role, and the repository;
- the Schedule, the current issue, its parent, and its plan;
- the worktree and its branch;
- the host, the model, and the session, as section 3 records them;
- the approved scope, and any authority granted beyond the role page;
- the expected outputs, and who receives them.

A missing value is marked unknown, with the reason and the work it blocks. An agent never infers a missing value from a branch, a folder, or a title, and it holds the work that needs the value until the Owner supplies it. A value that does not apply to the role is marked not applicable.

A specialist role is not one of the process's [responsibilities](../process.md#roles-and-responsibilities): a Reviewer or Standards auditor agent does not take on the Owner's accountability. An assignment grants nothing by itself. Git, pull request scripts, merges, contact with another agent, and another agent's files each need their own grant ([authority](../agent-operation.md#owner-supervised-agents-authority-and-progression), [conversations](../agent-operation.md#owner-supervised-agents-conversations)).

## 3. Identity

An agent records its host and the host's version, its model's provider, identifier, and family, and its session's native identity and name, and it records any change to them when the change happens. Audit independence rests on the model actually used, never on the host's name ([compliance auditing](../agent-operation.md#compliance-auditing)).

## 4. What was read

For each resource it relies on, an agent records the source, the revision (a commit, or a content hash for uncommitted work), when it read the resource, and whether it read all of it. Publishing a page does not show that an agent read it.

At startup and after compaction, an agent follows the [shared obligations](../agent-operation.md#all-agents-shared-obligations), compares the revisions it holds with the ones its assignment names, and reports to the Owner any resource that changed or is missing, with the work affected. This contract does not decide when a running agent reloads a resource that changed. The host tasks check how each host loads its context: Claude (`#562`), Codex (`#563`), and OpenCode (`#564`).

## 5. Handoffs

A handoff names its inputs and their revisions, its outputs, the decisions made, and the questions still open. Each role's page says what the role delivers. Each output is marked as proposed, approved, implemented, or verified ([links, changes and history](../../standards/documentation.md#links-changes-and-history)).
