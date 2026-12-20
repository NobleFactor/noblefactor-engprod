---
title: "Agent Rules \u2014 retained entry point"
type: Reference
status: "Superseded by docs/engineering/agent-operation.md"
updated: 2026-12-20
---

# Agent Rules

[Up: Engineering handbook](../index.md)

The current requirements are in [Agent operation](../engineering/agent-operation.md). This retained entry point preserves earlier links; it does not define a competing process or standard. On 2026-11-16, the Owner replaced mandatory breach reporting with compliance auditing, called [standards auditing](../engineering/agent-operation.md#standards-auditing) since 2026-12-08, and withdrew breach-cost estimates. The retained headings and cases below are history, not a requirement to produce breach reports.

The [source captured before cutover](../engineering/review/sources/adoption-2026-11-15/agent-rules.txt) preserves the prior text, including its examples and incident history. [The handbook transition](../engineering/index.md#temporary-live-entrypoint-overrides) records the Owner-approved temporary overrides in live host instructions.

<a id="1-a-tool-we-build-is-verified-before-its-command-is-handed-over"></a>

## 1. Earlier section: 1. A tool we build is verified before its command is handed over

See [Agent operation](../engineering/agent-operation.md#all-agents-tools-and-status).

<a id="2-rulings-lead-the-guides-and-the-binary"></a>

## 2. Earlier section: 2. Rulings lead the guides and the binary

See [Agent operation](../engineering/agent-operation.md#all-agents-tools-and-status).

<a id="3-a-question-about-issues-is-answered-by-the-report"></a>

## 3. Earlier section: 3. A question about issues is answered by the report

See [Agent operation](../engineering/agent-operation.md#all-agents-tools-and-status).

<a id="4-a-generated-list-is-proven-before-it-is-handed-over"></a>

## 4. Earlier section: 4. A generated list is proven before it is handed over

See [Agent operation](../engineering/procedures/pull-request.md#review-boundary).

<a id="5-a-layer-change-is-finished-when-the-machine-is-converged-not-when-the-pr-merges"></a>

## 5. Earlier section: 5. A layer change is finished when the machine is converged, not when the PR merges

See [Agent operation](../engineering/process.md#verify-and-review-results).

<a id="6-lead-with-the-answer"></a>

## 6. Earlier section: 6. Lead with the answer

See [Agent operation](../engineering/agent-operation.md#all-agents-shared-obligations).

<a id="7-nothing-while-a-pull-request-is-in-flight"></a>

## 7. Earlier section: 7. Nothing while a pull request is in flight

See [Agent operation](../engineering/process.md#pull-request-and-integration).

<a id="8-a-blocked-branch-is-nuked-not-parked"></a>

## 8. Earlier section: 8. A blocked branch is nuked, not parked

See [Agent operation](../engineering/process.md#preserve-and-clean-up).

<a id="9-a-violation-is-disclosed-as-a-violation"></a>

## 9. Earlier section: 9. A violation is disclosed as a violation

The former breach-reporting requirement was withdrawn on 2026-11-16. See [Standards auditing](../engineering/agent-operation.md#standards-auditing) for the replacement.

<a id="10-a-finding-is-consulted-the-moment-it-is-found"></a>

## 10. Earlier section: 10. A finding is consulted the moment it is found

See [Agent operation](../engineering/process.md#implement-the-approved-work).

<a id="11-works-means-works-for-the-user"></a>

## 11. Earlier section: 11. "Works" means works for the user

See [Agent operation](../engineering/process.md#verify-and-review-results).

<a id="12-a-document-a-commit-makes-stale-is-corrected-in-that-commit"></a>

## 12. Earlier section: 12. A document a commit makes stale is corrected in that commit

See [Agent operation](../engineering/work-assets.md#lifecycle-and-freshness).

<a id="13-a-pull-request-discloses-ai-the-way-the-contribution-terms-say"></a>

## 13. Earlier section: 13. A pull request discloses AI the way the contribution terms say

See [Agent operation](../engineering/procedures/pull-request.md#review-boundary).

<a id="14-a-claim-says-how-it-is-known"></a>

## 14. Earlier section: 14. A claim says how it is known

See [Agent operation](../engineering/agent-operation.md#all-agents-shared-obligations).

<a id="15-an-issue-is-checked-for-its-documents-table-before-it-is-filed"></a>

## 15. Earlier section: 15. An issue is checked for its documents table before it is filed

See [Agent operation](../engineering/work-assets.md#plans-and-designs).

<a id="16-a-worktree-and-its-script-go-with-the-merge"></a>

## 16. Earlier section: 16. A worktree and its script go with the merge

See [Agent operation](../engineering/process.md#preserve-and-clean-up).

<a id="17-every-git-command-is-asked-for-by-name-and-granted-once"></a>

## 17. Earlier section: 17. Every git command is asked for by name and granted once

See [Agent operation](../engineering/agent-operation.md#owner-supervised-agents-authority-and-progression).

<a id="18-another-agent-is-spoken-to-only-on-the-owners-yes-and-nothing-is-done-outside-the-owners-orders"></a>

## 18. Earlier section: 18. Another agent is spoken to only on the owner's yes, and nothing is done outside the owner's orders

See [Agent operation](../engineering/agent-operation.md#owner-supervised-agents-conversations).

<a id="19-a-session-keeps-its-steps-current-as-it-goes"></a>

## 19. Earlier section: 19. A session keeps its steps current as it goes

See [Schedule commitment](../engineering/work-organization.md#schedule-commitment).

## 20. Recorded incident: consult preserved decisions first

The authoritative obligation is in [Agent operation: writing for publication](../engineering/agent-operation.md#all-agents-writing-for-publication).

On 2026-11-15, during Handbook consolidation (#420), Codex asked whether plan approval should require separate direction to start before reading preserved finding F05 and the Owner's concurrence. The question reopened a settled decision. It was withdrawn; the agreed sequence remained unchanged. The [preserved review](https://github.com/NobleFactor/noblefactor-engprod/blob/fe18e5880ca4d5f02df27912bab789ac184ce58e/ENGINEERING-DOCUMENTATION-REVIEW.findings.md) and [current disposition](../engineering/review/adoption-review.md) retain the evidence.

## 21. Recorded incident: scope PR serialization to the session

The authoritative transition scope is in [Temporary live-entrypoint overrides](../engineering/index.md#temporary-live-entrypoint-overrides).

On 2026-11-16, during Handbook consolidation (#420), Codex incorrectly enforced the session's one-PR-at-a-time rule across all NobleFactor and personal repositories. The resulting guard blocked publication on other workers' PRs and led to an unnecessary request for an exception. The Owner clarified that the restriction applies to this session's work and that the Owner coordinates other workers. The guard now checks only this session's assigned branches; other workers' PRs do not block it.

## 22. Recorded incident: check a script before the Owner runs it

The checks are in the [submit-owner-script skill](../../Home/common/.config/agents/skills/submit-owner-script/SKILL.md), and the obligations behind them are in the [pull request procedure](../engineering/procedures/pull-request.md#dedicated-pr-script-standard).

On 2026-12-07, the Standards Auditor found that Claude Code had handed the Owner a script whose header still described an earlier run, while recording the sandbox design's dispositions (#650). On 2026-12-10, its audit of pull request #685 found four more slips in Claude Code's scripts and handovers: two script runs that continued directly from a proposal commit into its implementation (`9e64f802` to `56941a6e` and `78a6b8b6` to `6cf11c85`), before the Owner could review the committed proposal and direct implementation; a script overwritten without being read first; a handover that left out an edit to a pull request's description; and a command, withdrawn before it ran, that would have moved the Owner's files to test a guess. After #685 merged, Claude Code's first script for the rename of the findings skill (#687) named a branch type that the branch rules refuse, and its header said that `star github plan link` writes an issue's table, when it rewrites the issue's whole documents section, which deleted the issue's design-impact statement. The rules existed, in the pull request procedure, the PR script template, and the Owner's instructions, but nothing put them in front of the agent while it wrote a script. On 2026-12-10, the Owner approved the skill that does (#686).

On 2026-12-14, the pre-merge audit of [workflow deprecations and parallel schedule planning (PR #695)](https://github.com/NobleFactor/noblefactor-engprod/pull/695) found that Codex credited the Reviewer as the builder, omitted the committed paths from its handoff, and checked the remote revision immediately after pushing. Codex also handed the Owner chained commands twice. The Owner directed corrections and asked for a script for multi-step work.

<a id="23-tell-the-owner-when-a-scheduled-step-will-stay-open"></a>

## 23. Recorded incident: the Owner learned late that step 5 would stay open

The notification rule is in [Schedule commitment](../engineering/work-organization.md#schedule-commitment).

After PR #685 merged on December 10, 2026, Claude Code left step 5 of the engineering handbook schedule (#551) open. The writing skill (#599) still lacked its catalog entry. Claude Code recorded the deferral in the plan and pull request description and did not tell the Owner in chat. On December 11 the Owner assigned the entry to [PR #689](https://github.com/NobleFactor/noblefactor-engprod/pull/689).

The Owner judged Claude Code’s failure to complete and close step 5 at the scheduled merge a very serious infraction. The [progress comment on the writing-skill issue](https://github.com/NobleFactor/noblefactor-engprod/issues/599#issuecomment-7630267639) documented the published skill, its installation and the document trial. It also identified the catalog entry still due.

<a id="24-load-the-writing-skill-before-writing"></a>

## 24. Recorded incident: the Developer wrote the plan for three roles without the writing skill

The writing rules are in the [write-engineering-document skill](../../Home/common/.config/agents/skills/write-engineering-document/SKILL.md) and in [Agent operation: writing for publication](../engineering/agent-operation.md#all-agents-writing-for-publication).

Claude Code, as the Developer, wrote the [plan to replace the five agent roles](../plans/doc/698-three-roles.md) (#698) without loading the writing skill. On 2026-12-18 the Technical Reviewer held the plan, with one High, five Medium and four Low findings. On 2026-12-19 the Standards Auditor held it again, with one High, four Medium and three Low findings, and its findings on readability cite the skill's own rules. The Owner wrote that day that "more needs to be done right the first time by a developer," and that complaints from the auditors "should be an exception, not the norm."

Its rule: load the writing skill before writing a document or an issue, and review the draft with it before asking for a technical review.
