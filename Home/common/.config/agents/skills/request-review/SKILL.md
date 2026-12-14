---
name: request-review
title: "Request a review or audit"
description: "Prepare the Coder’s request for an independent review, standards audit, or recheck. Tailor the prompt to the recipient’s role and the context their session already has."
---

# Request a review or audit

Read the live PR head and the deployed handbook entry point for the requested role. Follow the role’s independence rules and the Owner’s review order. When the audit follows technical review, wait for the assigned Reviewer’s written clearance of the exact head and the Owner’s direction to request the audit.

## Choose the handoff

**Fresh session.** Use this when the recipient needs the assignment, even if the work is a recheck. Give the full path to the deployed role page and its Common commandments. Name the schedule, PR, worktree, full head SHA, scope, relevant decisions and verification evidence. For a recheck, include the prior report, verdict and revision. Say which work the earlier verdict covered and which changes now need examination.

**Continuing session.** Use this when the assigned session retains its role and PR context. Lead with the action and full head SHA. Identify the schedule and PR, the session’s previous report, verdict and revision, what changed, the new evidence, outstanding decisions and the report destination. Restore any context the recipient has lost. If you cannot establish what the session knows, use the fresh handoff.

## Choose the role

**Reviewer.** “Review [scope] on [schedule, PR and full SHA]. Compare [changes or prior findings] with [requirements and evidence]. Check [specific questions of substance]. Record your independent verdict and supporting evidence at [full report path].”

**Standards Auditor.** “Audit [scope] on [schedule, PR and full SHA] against [applicable standards or outstanding findings]. The assigned Reviewer’s verdict for this head is [verdict and report, or current status]. Check [process and evidence]. Record [requested verdicts] at [full report path].” Name any separately judged work, such as a real Owner-script handoff.

Use full paths for local evidence and a new report destination under the workspace’s `reviews/` folder. Give the recipient enough evidence to distinguish a cleared plan from its implementation. Check the live head again at handoff. If it moved, update the request and recheck any clearance it depends on.

## Deliver the request

When the Owner asks for a prompt, return only its text. When the Owner asks you to send it, confirm the assigned independent recipient’s role, schedule and session identifier against the destination. A Coder’s child agent cannot supply an independent verdict. If you cannot verify the destination or observe delivery, give the prompt to the Owner and say which check remains open.

Send through the authorized channel to that session. Read back the request or its receipt from the destination and report the recipient, revision and delivery evidence. Obtain the verdict separately from the recipient’s report for that revision.
