---
title: "Implement and qualify sandbox policy and credential separation"
status: approved
created: 2026-12-05
updated: 2026-12-06
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/666
repository: NobleFactor/noblefactor-engprod
documents:
  - kind: Design
    path: docs/architecture/workstation/1-control-plane.md
  - kind: Decisions
    path: docs/architecture/workstation/1-control-plane.decisions.md
  - kind: Roadmap
    path: docs/roadmaps/workstation-control-plane.md
  - kind: Schedule plan
    path: docs/plans/feature/659-protected-workstation-work-and-publication.md
  - kind: Feature
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/520
---

# Implement and qualify sandbox policy and credential separation

<a id="role-assignments"></a>

## 1. Role assignments

Owner: David Noble. Codex is the Designer and Planner for this proposal. Agy reviews the design, dependencies and evidence criteria. Implementation participant assignment follows Owner approval. No observers are proposed.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

Preview and enforcement identify the same winning rule when supported. Coverage gaps are explicit. A kit-digest change creates a replacement requirement and no push authority enters the guest.

## Issue 666

[Task #666](https://github.com/NobleFactor/noblefactor-engprod/issues/666) · [Schedule B, Step 3](https://github.com/NobleFactor/noblefactor-engprod/issues/659) · [noblefactor-engprod#520](https://github.com/NobleFactor/noblefactor-engprod/issues/520).

<a id="current-state"></a>

## 3. Current state

The accepted policy relies on sandboxd enforcement and separate authorities for read access, publication and human actions.

`docs/reference/sbx-proxy-capabilities.md` inventories the pinned Docker policy/secret capabilities. The full kit's `kits/workstation/spec.yaml` is available at be8d8cfbc114.

<a id="design-impact"></a>

## 4. Design impact

Implements WCP-006, WCP-007, WCP-008 within the accepted workstation contract. [Accepted control-plane RFC](../../architecture/workstation/1-control-plane.md) · [Accepted decisions](../../architecture/workstation/1-control-plane.decisions.md) · [Roadmap](../../roadmaps/workstation-control-plane.md). The Owner reviews any discovered contract change before it enters implementation.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

Translate host, kit and runtime rules to native sbx policy. Implement the seven-level preview and deterministic matching for the actual supported selectors.

Configure host-proxy sbx secret injection only for permitted hosts and scoped machine credentials. Separate the topic publisher, Owner credentials, tunnel login and per-agent subscription login.

Use the [Docker SBX proxy capabilities](../../reference/sbx-proxy-capabilities.md) inventory to reconcile the pinned native daemon with CheckPolicy. Configure sbx secret for the non-push noblefactor-agents metadata credential on its scoped GitHub destination. The host publisher has separate push custody and Owner credentials stay outside sandbox traffic.

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

Native sandboxd policy keeps preview and live enforcement comparable. A custom evaluator must never assert coverage beyond the native selector support.

**Proposed effort: High.** Native rule coverage and host-specific authentication require qualification.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Promised result | Preview and enforcement identify the same winning rule when supported. Coverage gaps are explicit. A kit-digest change creates a replacement requirement and no push authority enters the guest. | Compare recorded identities and state before and after the operation. | A2g's disposable SBX, pinned sandboxd, approved and denied controlled destinations, and a scoped test metadata credential. |
| Failure and recovery | Exercise kit DENY versus runtime ALLOW, unsupported selectors, wrong destination, kit update and proxy restart. Inspect effective native rules and redacted events. | Retain the ordered fault, refusal or recovery trace and compare it with the expected state. | A2g's disposable SBX, pinned sandboxd, approved and denied controlled destinations, and a scoped test metadata credential. |
| WCP-006 and Q13 metadata identity | Unmodified guest star and gh perform authorized metadata operations. Guest push and Owner-only operations are refused. Off-destination traffic receives no injected token. | Use a scoped test credential and redacted observations. Verify separate publisher custody and check logs/OTLP for secret values. | A2g's disposable SBX, pinned sandboxd, approved and denied controlled destinations, and a scoped test metadata credential. |
| Q8 native verdict and precedence | An EXACT /repos rule does not match /repos/items. With no higher deny, a same-rank tie resolves by specificity then rule.id. An unsupported applicable selector reports INCOMPLETE_COVERAGE_UNSUPPORTED_RULE_FEATURE. | Compare CheckPolicy with sbx policy check and sbx policy log --json under a kit DENY/runtime ALLOW and an unmasked tie. | A2g's disposable SBX, pinned sandboxd, approved and denied controlled destinations, and a scoped test metadata credential. |
| Q8 updates and boot immutability | Racing two UpsertPolicyRule calls with the same expected_etag allows one write and returns ABORTED on the stale one. A live kit/* edit refuses with ImmutableFieldDetail. | Verify the winning revision, unchanged kit digest and the replacement path for an approved change. | A2g's disposable SBX, pinned sandboxd, approved and denied controlled destinations, and a scoped test metadata credential. |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required | Expected evidence | State |
| --- | --- | --- | --- |
| Implementation | Yes | Reviewed artifacts for B3 at an identified revision | Pending |
| Merge | Yes | Owner-accepted PR and merge revision in noblefactor-engprod | Pending |
| Deployment | Yes, to the qualification target | Target, installed revisions and configuration | Pending |
| Verification | Yes | §7 results and linked evidence | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

Qualification target: A2g's disposable SBX, pinned sandboxd, approved and denied controlled destinations, and a scoped test metadata credential.

1. [ ] Translate host, kit and runtime rules to native sbx policy. Implement the seven-level preview and deterministic matching for the actual supported selectors.
2. [ ] Configure host-proxy sbx secret injection only for permitted hosts and scoped machine credentials. Separate the topic publisher, Owner credentials, tunnel login and per-agent subscription login.
3. [ ] Exercise kit DENY versus runtime ALLOW, unsupported selectors, wrong destination, kit update and proxy restart. Inspect effective native rules and redacted events.
4. [ ] Record verification and update affected documentation with the behavior change.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

PolicyService, CredentialBinding, sandboxd rule/secret adapter, kit manifest and redacted parity fixtures.

Owning repository: `NobleFactor/noblefactor-engprod`. The issue-bound worktree will determine final implementation paths. [Schedule plan](659-protected-workstation-work-and-publication.md#issue-659).

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

Direct predecessors: [A2g](https://github.com/NobleFactor/noblefactor-engprod/issues/661).

Qualify the native SBX version and record unsupported selectors. Supply the resulting credential boundary and redacted parity evidence to A4 and B5.

<a id="approval-and-departures"></a>

## 12. Approval and departures

David Noble approved revision 645-R2 on December 6, 2026, including the roadmap, Schedules A and B, and their Task plans. He authorized opening both Schedules and filing their 20 Task issues with links to the plans. Implementation requires a separate assignment.

<a id="completion-review"></a>

## 13. Completion review

Pending. Compare the delivered result against §7, link the merged and installed revisions, itemize limitations, and record the Owner's decision.
