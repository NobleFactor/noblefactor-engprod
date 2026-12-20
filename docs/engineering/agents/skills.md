---
title: "Shared skills"
status: draft
created: 2026-12-11
updated: 2026-12-20
owner: "NobleFactor/engprod"
change_process: "../process.md#prepare-and-review"
---

# Shared skills

[Up: Common commandments](commandments.md)

The base layer supplies these skills from `Home/common/.config/agents/skills/`. On the workstation, Antigravity and OpenCode link the whole folder. Claude Code and Codex link individual skills. These links resolve into the base clone. Each host also reaches the shared rules, `Home/common/.config/agents/AGENTS.md`, through a link of its own. See the [workstation host paths](../../architecture/agentic-developer-workstation.md#shared-agent-assets) and the [process for changing a skill](../process.md#prepare-and-review).

| Skill | What it does | Who uses it |
| --- | --- | --- |
| [confirm-issue-closure](../../../Home/common/.config/agents/skills/confirm-issue-closure/SKILL.md) | Checks promised issue closures against the revision and GitHub before handoff, then verifies issue and schedule records after merge | Developer |
| [get-schedule-assignment](../../../Home/common/.config/agents/skills/get-schedule-assignment/SKILL.md) | Answers which schedule the session works on, and its link | Every role |
| [get-schedule-status](../../../Home/common/.config/agents/skills/get-schedule-status/SKILL.md) | Reports a schedule's or a scenario's status and next work, and answers questions across issues | Every role |
| [open-design-schedule](../../../Home/common/.config/agents/skills/open-design-schedule/SKILL.md) | Sets up a design schedule and its design and roadmap Tasks under an enabler Feature | Developer |
| [open-implementation-schedule](../../../Home/common/.config/agents/skills/open-implementation-schedule/SKILL.md) | Proposes the implementation schedules and their issues from a design's roadmap, opens them once the Owner approves, and hands each to its Developer | Developer of a design schedule |
| [request-review](../../../Home/common/.config/agents/skills/request-review/SKILL.md) | Prepares a review or audit request for a fresh or continuing session and checks delivery when the Owner asks the Developer to send it | Developer |
| [show-review-findings](../../../Home/common/.config/agents/skills/show-review-findings/SKILL.md) | Shows the Owner a review's or an audit's findings: the verdict, then each finding's problem, impact, fix, and evidence | Technical Reviewer, Standards Auditor, and any agent relaying findings |
| [submit-owner-script](../../../Home/common/.config/agents/skills/submit-owner-script/SKILL.md) | Guides the agent before it drafts a command or reads a script it will replace, then checks the finished work and handover message | Any agent preparing a script or command for the Owner |
| [write-engineering-document](../../../Home/common/.config/agents/skills/write-engineering-document/SKILL.md) | Writes, revises, and reviews engineering documents, applying Google's [style guide](https://developers.google.com/style), [technical writing courses](https://developers.google.com/tech-writing), and [documentation best practices](https://google.github.io/styleguide/docguide/best_practices.html) | Every role that writes or reviews a document |
