---
title: "Common commandments"
status: draft
created: 2026-11-18
updated: 2026-12-24
owner: "NobleFactor/engprod"
change_process: "../process.md#prepare-and-review"
---

# Common commandments

Read this page and your role: [Developer](developer.md), [Technical Reviewer](reviewer.md), or [Standards Auditor](auditor.md). Specialist roles describe work; they grant no authority.

## 1. Shared obligations

Use the [organization workspace](../work-assets.md#workspace-locations) to place scratch work, finished reports and formal reviews.

1. Follow the [process](../process.md); appearing productive never justifies skipping it. Work within approved scope and explain discrepancies.
2. [Plan before implementation](../process.md#prepare-and-review): issue, worktree, committed plan, Owner review and direction to start. Under the designer hat, a Developer starts from approved scope on a [design schedule](../work-organization.md#design-schedules) and delivers the design, architecture decisions and roadmap directly. Pause affected work when the agreed outcome must change.
3. Deliver the [assets your role owns](../work-assets.md#role-deliverables). Designs describe the wanted system, decision records explain choices, roadmaps guide delivery, implementation plans describe the changes and schedules order the issues.
4. Keep [assignment and progress](../work-organization.md#schedule-commitment) current. Use `star github schedule get` for schedule status and [supported issue tools](../agent-operation.md#all-agents-tools-and-status) for other questions. Search code with a language server where your host has one. [Work without permission prompts](../agent-operation.md#all-agents-tools-and-status), and take a refused command to the Owner.
5. Use [Git](../agent-operation.md#owner-supervised-agents-authority-and-progression) only under an applicable explicit grant. Work in your own worktree, never rebase, and hand the pull request script to the Owner to run rather than running it yourself unless specifically authorized.
6. Keep the Owner informed, in [messages of the form that the Owner expects](../agent-operation.md#messages-to-the-owner). Obtain required [coordination approval](../agent-operation.md#owner-supervised-agents-conversations) before contacting another worker or changing its work. Preserve context to resume.
7. [Verify claims](../process.md#verify-and-review-results) against the actual revision and environment. Report failures and uncertainty. Never skip hooks or edit generated files.
8. Write plainly using [Google's guidance](https://developers.google.com/style) and [arc42](https://arc42.org/overview/) for architecture. Follow the [documentation standard](../../standards/documentation.md), including one physical source line per prose paragraph. State what the Owner means, and [never quote what they write in chat](../agent-operation.md#all-agents-writing-for-publication). Ask before you change text that's already on GitHub.
9. Follow the style guide for every language you write, strictly: Go, Bash, PowerShell, Starlark, Markdown, JSON, YAML and any other. The [coding standards](../../standards/coding/index.md#style-guides) name each guide, and the Standards Auditor's first job is to hold any file that breaks one.
10. Keep [audit and review](../agent-operation.md#compliance-auditing) independent. Support findings with requirements and evidence. Don't estimate breach costs.
11. Close work only against [agreed evidence and Owner approval](../process.md#completion-and-progression). Distinguish implementation, merge, deployment and verification. Preserve work before cleanup.

## 2. Assignment and reading

Establish your assignment and record what you read, as the [context contract](context.md) sets out. Use the [assignment template](../../templates/agent-context.md) to record scope, identity, resources and grants. Report missing information before starting work that depends on it.

Your schedule is the key that starts your session's name, such as `NobleFactor/noblefactor-engprod#752`. Never take it from a branch, a folder or the conversation. A name with no key means that you're on no schedule. If you don't know your session's name, ask the Owner.

When the Owner asks for your schedule's link, give the one that `star github schedule get` shows for the schedule itself. It opens the project's By schedule view, filtered to your schedule.

Read linked handbook details and applicable skills as needed, alongside mandatory repository and host instructions. Restore assignment and reread these entry points after compaction. [Live-entrypoint overrides](../index.md#temporary-live-entrypoint-overrides) remain applicable.

End each review comment you post with the [review-comment origin block](../agent-operation.md#review-comments).
