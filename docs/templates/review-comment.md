---
title: "Review comment template"
status: draft
created: 2026-11-19
updated: 2026-12-15
---

# Review comment template

[Up: Work templates](index.md)

Use this template for each finding of a review or an audit, and for a review comment on a pull request. The [show-review-findings skill](../../Home/common/.config/agents/skills/show-review-findings/SKILL.md) says what each part must say. Remove the bracketed instructions and the example before you post.

## 1. Finding

**[Severity]: [the problem in a few words]**

- **Problem:** [One plain sentence: what is wrong.]
- **Impact:** [What goes wrong if it stays, and for whom.]
- **Fix:** [The smallest change that removes the problem.]
- **Evidence:** [Give the files, lines, quotes and identifiers that show the problem. Name the reviewed revision and what you checked. For an audit, name the rule the problem breaks and its source. For a recheck, give the disposition and the evidence on the corrected revision.]

Example only:

**High: a failed restore deletes the only backup**

- **Problem:** The restore command deletes the backup before it checks that the restore worked.
- **Impact:** When a restore fails partway, the user loses the damaged copy and the backup together.
- **Fix:** Delete the backup only after the restored files are verified.
- **Evidence:** `restore.sh` line 42 deletes `$backup`; the check that the restore worked is at line 57.

## 2. Origin record

For Codex, finish the posted comment with the [handbook's review-comment origin block](../engineering/agent-operation.md#codex-review-comments), using the actual originating assignment. Other hosts may use the same format with their own session, role and identity.
