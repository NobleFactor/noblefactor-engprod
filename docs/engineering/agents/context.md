---
title: "Shared agent context contract"
status: draft
created: 2026-11-21
updated: 2026-12-20
owner: "NobleFactor/engprod"
change_process: "../process.md#prepare-and-review"
---

# Shared agent context contract

[Up: Common commandments](commandments.md)

Every agent starts with four things, whatever its role: the common commandments, its role page, the instructions of its repository and host, and its assignment. This page says what each holds, what an assignment names, how an agent's identities relate, and what an agent records about what it read. The rules themselves stay in the handbook pages linked here.

## 1. What every role receives

| Context | What it holds | Where it lives |
| --- | --- | --- |
| Common commandments | The obligations every role shares | [Common commandments](commandments.md) |
| Role page | The role's purpose, inputs, outputs, authority, and reading | [Developer](developer.md), [Technical Reviewer](reviewer.md), or [Standards Auditor](auditor.md) |
| Repository and host instructions | The rules of the repository and of the agent host, such as `AGENTS.md` and `CLAUDE.md` | The repository and the host |
| Assignment | The work the agent does now, as section 2 sets out | Given to the agent when it starts |

An agent reads these four at startup and again after compaction. It reads the rest when the work needs it: the [handbook](../index.md), the [process](../process.md), [work organization](../work-organization.md), [work assets](../work-assets.md), and the shared skills, which writ deploys to `$HOME/.config/agents/skills/` from the noblefactor-engprod layer.

## 2. The assignment

Record the assignment using the [assignment examples](../../templates/agent-context.md). Each assignment names the following.

- the Owner, the role, and the repository;
- the Schedule, the current issue, the native issue key and type of its parent, and any applicable implementation plan;
- the worktree’s branch, source, local path and evidence;
- the host, the model, and the session, as section 3 describes them;
- the resources to read, and the revision of each that the work expects;
- the approved scope, and any authority granted beyond the role page;
- each input’s source, revision, purpose and evidence, the expected output paths, and each recipient’s full schedule issue key and role.

Include the parent Epic when verified. Under the designer hat, a Developer records the companion roadmap Task in `roadmap_issue` and marks the implementation plan inapplicable when producing the design, decisions and roadmap.

A missing value is marked unknown, with the reason and the work it blocks. An agent never infers a missing value from a branch, a folder, or a title, and it holds the work that needs the value until the Owner supplies it. A value that does not apply to the role is marked not applicable.

A specialist role isn't one of the process's [responsibilities](../process.md#roles-and-responsibilities): a Technical Reviewer or Standards Auditor agent doesn't take on the Owner's accountability. An assignment grants nothing by itself. Git, pull request scripts, merges, and another worker's files each need their own grant ([authority](../agent-operation.md#owner-supervised-agents-authority-and-progression)). Talking to another worker needs the Owner's approval, naming the participants and the topic. Messages between a controller and its worker inside an approved assignment need no approval, but they must stay observable ([conversations](../agent-operation.md#owner-supervised-agents-conversations)).

## 3. Identity

The workstation design defines the identities an assignment keeps apart ([identity and authority](../../architecture/agentic-developer-workstation.md#52-identity-authority-and-lifetime)):

| Identity | What it is |
| --- | --- |
| Role | The specialist an agent acts as: the Developer, the Technical Reviewer or the Standards Auditor. |
| Host server | One running Antigravity, Claude, Codex, or OpenCode instance: the host's daemon. It manages its sessions, can serve several roles, and can outlive the views attached to it. |
| Session | The host's own conversation: the primary conversation a role works in. Routine recovery keeps its identity. |
| Assignment | The bounded work a role is given: its objective, its issue or step, its sources and permissions, and the outcome recorded when it ends. |
| View | One client attached to a session, such as a terminal or an editor window. A view can close and open again without changing the session. |

Within a schedule's environment, each role has at most one authoritative session. A schedule has [one Developer](../work-organization.md#one-developer-per-schedule), which can run helpers, such as subagents, under its own session; a helper has no role or session name of its own. A second view attaches to that session: it works in the session's role, with the session's authority, and it opens no new assignment. When an assignment ends, the role and its session continue.

An agent records its host and the host's version, its model's provider, identifier, and family, and its session's native identity and name, and it records any change to them when the change happens. Audit independence rests on the model actually used, never on the host's name ([standards auditing](../agent-operation.md#standards-auditing)).

## 4. What was read

For each resource it relies on, an agent records its kind, source, revision, time read with the UTC offset when known, and whether it was read in full. Mark resources that were unavailable or unread, and record a replacement only after reading it. The revision is a commit for a repository source, a release for released material, or a content hash for uncommitted work. Publishing a page does not show that an agent read it.

At startup and after compaction, an agent follows the [shared obligations](../agent-operation.md#all-agents-shared-obligations), compares the revisions it read with the ones its assignment names, and reports to the Owner any resource that changed or is missing, with the work affected. This contract does not decide when a running agent reloads a resource that changed.

[Schedule: engineering handbook (#551)](https://github.com/NobleFactor/noblefactor-engprod/issues/551) requires all four hosts, Antigravity, Claude Code, Codex, and OpenCode, to load the shared rules and skills at session start, and asks each to show it in a fresh session. Of the schedule's tasks, [Claude (#562)](https://github.com/NobleFactor/noblefactor-engprod/issues/562) and [Codex (#563)](https://github.com/NobleFactor/noblefactor-engprod/issues/563) check it on the running host, [OpenCode (#564)](https://github.com/NobleFactor/noblefactor-engprod/issues/564) reviews likely compatibility without running the host. These three tasks leave Antigravity session-start loading unassigned. [Four-host verification (#690)](https://github.com/NobleFactor/noblefactor-engprod/issues/690) covers the findings and Owner-script skills on all four hosts.

## 5. Handoffs

For each recipient, resolve the current session from the destination schedule and role, following the coordination authority in section 2. If the binding is ambiguous or missing, hold that delivery and tell the Owner. Read back the handoff or its receipt in the intended session and retain that evidence.

A handoff names its inputs and their revisions, its outputs, the decisions made, and the questions still open. Use the [role deliverables](../work-assets.md#role-deliverables) and preserve the assignment, source identities and unfinished work so the recipient can resume. Each output is marked proposed, approved, implemented, merged, deployed, or verified, and a merged output names its merge commit. The [documentation standard](../../standards/documentation.md#links-changes-and-history) and the tenth of the [common commandments](commandments.md) keep these states apart. Keep formal reports in the [workspace review directory](../work-assets.md#workspace-locations) and link their findings to the introducing PR under the applicable review procedure.
