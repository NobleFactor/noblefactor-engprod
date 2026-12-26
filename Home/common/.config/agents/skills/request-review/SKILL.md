---
name: request-review
title: "Request a review or audit"
description: "Prepare the Developer’s request for an independent review, standards audit, or recheck. Tailor the prompt to the recipient’s role and the context their session already has."
---

# Request a review or audit

Every pull request goes through the [review and audit cycle](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/process.md#review-and-audit-cycle) before it merges, without exception: first the review, then the audit, repeated until both clear the same head.

Read the deployed handbook entry point for the requested role, and the live head of the pull request when the work is in one. Follow the role’s independence rules. Once the assigned Technical Reviewer has cleared the exact head in writing, prepare the request for its audit at once. When either report holds the PR, fix every finding, and prepare the request for the review of the new head. The [last section](#deliver-the-request) says how to deliver each request.

## Before you ask

Run these checks on every document you changed, and fix what they find in the whole file. Only Vale's alerts in lines that you left alone can stay, under a [standing exception](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agents/auditor.md#grades) that the Owner granted. Count them, and give the checks and their results in the request.

1. **Prose:** `vale <files>`. The base layer deploys its settings as `~/.config/vale/.vale.ini`, where Vale finds them. Each machine needs `vale sync` once, which fetches the Google style.
2. **Spelling:** `codespell --builtin clear,rare,en-GB_to_en-US <files>`, for American English.
3. **Format:** `markdownlint-cli2 <files>`. Three of its rules contradict the documentation standard, so disregard them: MD013 on line length, MD025 on a second title, and MD033 on the anchors that keep links working.

[Issue #710](https://github.com/NobleFactor/noblefactor-engprod/issues/710) brings the checks into one command, and ends the exception.

## Choose the handoff

**Fresh session.** Use this when the recipient needs the assignment, even if the work is a recheck. Give the full path to the deployed role page and its Common commandments. Name the schedule, PR, worktree, full head SHA, scope, relevant decisions and verification evidence. For a recheck, include the prior report, verdict and revision. Say which work the earlier verdict covered and which changes now need examination.

**Continuing session.** Use this when the assigned session retains its role and PR context. Lead with the action and full head SHA. Identify the schedule and PR, the session’s previous report, verdict and revision, what changed, the new evidence, outstanding decisions and the report destination. Restore any context the recipient has lost. If you cannot establish what the session knows, use the fresh handoff.

For work outside a pull request, both handoffs name the work, and its commit or its saved copy, in place of the PR and its head.

## Choose the role

**Technical Reviewer.** “Review [scope] on [schedule, PR and full SHA]. Compare [changes or prior findings] with [requirements and evidence]. Check [specific questions of substance]. Grade every language that the change touches, pass or fail, for what it adds and for the whole files. List the findings by language, and name every exception with where the Owner granted it and how many breaks it covers. Record your independent verdict and supporting evidence at [full report path].”

**Standards Auditor.** “Audit [scope] on [schedule, PR and full SHA] against [applicable standards or outstanding findings]. The assigned Technical Reviewer cleared this same head in [full path of the clearing report]. Check [process and evidence]. Grade every language that the change touches, pass or fail, for what it adds and for the whole files. List the findings by language, and name every exception with where the Owner granted it and how many breaks it covers. Certify the head when you clear it. Record [requested verdicts] at [full report path].” Without a clearing report for that head, don't send it. Name any separately judged work, such as a real Owner-script handoff.

**Standards Auditor, for work outside a pull request.** The Owner can ask for an audit of other work, such as a plan or a schedule. “Audit [the work, with its link or full path] as it stood at [its commit, or the time of its saved copy and that copy’s full path] against [applicable standards or outstanding findings]. Its technical review is [verdict and report, or not done]. Check [process and evidence]. Grade every language that it holds, pass or fail. List the findings by language, and name every exception with where the Owner granted it and how many breaks it covers. Record [requested verdicts] at [full report path].” Before you ask, save a copy of anything that has no commit, such as a schedule’s rows. This audit certifies no head and allows no merge.

Use full paths for local evidence and a new report destination under the workspace’s `reviews/` folder. Give the recipient enough evidence to distinguish a cleared plan from its implementation. For a pull request, check the live head again at handoff. If it moved, update the request and recheck any clearance it depends on. For other work, check that it still matches its commit or its saved copy.

## Deliver the request

When the Owner asks for a prompt, return only its text. When asked to send it, find the live session that holds the recipient’s role on the schedule. Look in the session list of the agent host that the recipient runs in, on the machine where it runs. For Claude Code, that’s `claude agents --json --all`. The Technical Reviewer and the Standards Auditor can run in different hosts and on different machines. Match the assignment and record the session ID before sending. If there is no unique match, give the Owner the prompt and ask them to identify the destination.

A fresh review uses the full handoff in the assigned session. Creating, clearing or replacing a session requires explicit Owner direction. A Developer’s helper can't supply an independent verdict.

Send through the authorized channel to that exact session ID. Report delivery only after you find the request in that session’s transcript. Report that review has started only after you verify that the same session opened the named revision. If either check is unavailable, say which check is pending. Obtain the verdict from the recipient’s report for that revision.
