---
title: "Shared skills"
status: draft
created: 2026-12-11
updated: 2026-12-11
owner: "NobleFactor/engprod"
change_process: "../process.md#prepare-and-review"
---

# Shared skills

[Up: Common commandments](commandments.md)

Every agent host loads these skills from `$HOME/.config/agents/skills/`, which writ deploys from `Home/common/.config/agents/skills/`, as the [workstation design](../../architecture/agentic-developer-workstation.md#shared-agent-assets) sets out. Each skill changes through [prepare and review](../process.md#prepare-and-review).

| Skill | What it does | Who uses it |
| --- | --- | --- |
| [get-schedule-assignment](../../../Home/common/.config/agents/skills/get-schedule-assignment/SKILL.md) | Answers which schedule the session works on, and its link | Every role |
| [get-schedule-status](../../../Home/common/.config/agents/skills/get-schedule-status/SKILL.md) | Reports a schedule's or a scenario's status and next work, and answers questions across issues | Every role |
| [show-review-findings](../../../Home/common/.config/agents/skills/show-review-findings/SKILL.md) | Shows the Owner a review's or an audit's findings: the verdict, then each finding's problem, impact, fix, and evidence | Reviewer, Standards Auditor, and any agent relaying findings |
| [submit-owner-script](../../../Home/common/.config/agents/skills/submit-owner-script/SKILL.md) | Checks a script or command before an agent hands it to the Owner to run | Any agent that hands the Owner a script |
| [write-engineering-document](../../../Home/common/.config/agents/skills/write-engineering-document/SKILL.md) | Writes, revises, and reviews engineering documents, applying Google's [style guide](https://developers.google.com/style), [technical writing courses](https://developers.google.com/tech-writing), and [documentation best practices](https://google.github.io/styleguide/docguide/best_practices.html) | Every role that writes or reviews a document |
