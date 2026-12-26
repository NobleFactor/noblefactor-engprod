---
name: confirm-issue-closure
title: "Confirm issue closure"
description: "Use before handing a pull request to the Owner and after it merges. Check each promised closure against the revision, GitHub’s closing list and the schedule, then report missing evidence in chat."
---

# Confirm issue closure

Apply the handbook’s [closure and delivery procedure](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/procedures/pull-request.md#issue-closure). Use the access granted for the task.

## 1. Before handoff

1. Reconstruct the promised steps and issues from the agreed scope and schedule for this PR. For a historical check, use records from the time of handoff. A schedule row can later move to another PR. Keep each originally promised issue on your list until you can cite the Owner’s decision to move or defer its closure.
2. For each promised issue, read its acceptance criteria and locate the evidence on the proposed revision. Tick each box whose result you've verified. Identify what the merge delivers and where any later verification belongs.
3. Read GitHub’s closing issues for the PR, for example its `closingIssuesReferences` field. Compare the complete list with the promised issues you verified. Look for promised issues missing from the list and listed issues lacking completion evidence. For unpushed changes, check the proposed edits and confirm the live list and head after publication.
4. For each missed closure, look for an explicit Owner disposition. A deferral written in a plan or PR description establishes what the author proposed. If the record contains no Owner decision for that issue, tell the Owner in chat immediately, even when GitHub’s closing list matches the description. Name the step and issue, what is missing, and where the remaining work belongs. Write the actual chat message to the Owner and ask a direct question. For example, “Step [number], [issue], will stay open because [evidence]. Should we complete [remaining work] in this PR or track it in [destination]?” If you are preparing a handoff, include the message ready to send. Wait for the Owner’s answer in chat before changing the commitment. Record the answer on the issue or, when moving a step, in the move’s `--reason`. Revise the plan to show the resulting scope and where the remaining work belongs.

## 2. After merge

1. Read the PR’s merged state and merge SHA. For each promised issue, read its actual state and its schedule row after delivery recording. Check the row’s status and PR link.
2. Record the result on the issue with the merge SHA and supporting evidence. Tick the boxes that the merge completes, until none is empty. For partial delivery, keep the outstanding work and the Owner’s disposition visible.
3. If records disagree, report the mismatch. Make only authorized corrections and read back the affected issue and schedule row. Bring any unresolved discrepancy to the Owner.
