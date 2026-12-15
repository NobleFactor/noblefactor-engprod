---
title: "Clear workflow deprecations and plan scheduled work across agents"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/688
status: active
created: 2026-12-14
updated: 2026-12-15
documents:
  - kind: Workflow
    path: .github/workflows/triage.yml
    text: "Triage"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/551
    text: "Engineering handbook (#551)"
---

# Clear workflow deprecations and plan scheduled work across agents

The engprod PR targets `develop` and serves [workflow deprecations (#688)](https://github.com/NobleFactor/noblefactor-engprod/issues/688) and [schedule planning (#694)](https://github.com/NobleFactor/noblefactor-engprod/issues/694). The Step 12 Coder integrates both changes, runs the checks and writes the single PR script. A documentation agent drafts the three planning edits in scratch concurrently and hands over a patch. David Noble runs Git and merges each PR. The separate [issue-forms review (#572)](https://github.com/NobleFactor/noblefactor-engprod/issues/572) already has its own worktree and can proceed independently with its assigned worker.

## Issue 688

- [x] Fix the prerequisite shell warning in [the frontmatter checker](../../../.github/scripts/Test-Frontmatter.sh). Read the first line directly so checking the opening delimiter cannot end a pipeline early.

`ISSUE_TRACKING_CLIENT_ID` is an account-wide setting for the issue-tracking system. Every repository in the account must be able to read the same value, including repositories without Triage and repositories added later.

- [x] Before the first consuming merge, the Owner copies the Client ID from the General settings of the `noblefactor-automation` GitHub App. Under NobleFactor → Settings → Secrets and variables → Actions → Variables, set `ISSUE_TRACKING_CLIENT_ID` with **All repositories** access. Read it back and verify both the value and `visibility: all`. Keep the numeric App ID and private key for existing consumers.
- [x] In the GitHub extension manifest, declare `github.client_id` as a string with no default and add `--client-id` to `star github model diff`, `apply` and `restore`. Describe it as “Client ID of the account’s GitHub App.” For an organization, resolve the flag first, then `STAR_GITHUB_CLIENT_ID`, then `config.get`. Test precedence and both fallbacks through the extension. Test all three commands on a user account with its classic token and no client ID.
- [x] For an organization, verify the resolved client ID against its own installed automation App before comparing or writing settings. Identify the installation by the model’s numeric App ID when readable. When GitHub holds that secret (`held`), use the documented `<lowercase-organization>-automation` slug and confirm that GitHub lists the organization as both App owner and installation target. Require the installation’s client ID to match the resolved value. `diff` reports a missing or mismatched ID as drift. If the lookup fails or cannot identify one App, `diff` reports the identity as unverified and gives the reason. `apply` and `restore` stop before writing in all three cases. Test a matching `held` record, a missing ID, another installed App on the same organization, a second account’s ID and an unavailable lookup.
- [x] Have star’s organization `model diff` require both the resolved client ID and `visibility: all` on the organization Actions variable. Report `private` or `selected` as drift even when every current Triage repository has access. Have `model apply` and `model restore` set and read back the value and `visibility: all` through their shared apply path before installing Triage. Document the flag, environment and config examples and how to obtain the correct ID for new and existing Apps in the [credentials guide](../../reference/issue-tracking-credentials.md). Cover new-organization setup, repair of a wrong value, `private` visibility and a selection containing all five Triage repositories, followed by restore and a clean second diff in `Test-StarGitHub`. Preserve user-account setup.
- [x] In engprod’s organization templates and installed workflows, move both Triage and credentials check to checkout v6. Pass `client-id: ${{ vars.ISSUE_TRACKING_CLIENT_ID }}` to Triage’s existing token action, retaining its key and owner. In CI move all three checkout and setup-go declarations to v6. Run the Triage and credentials tests and `make check`. [Triage baseline](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/48715962244) · [CI baseline](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49220733110)
- [x] Pass `vars.ISSUE_TRACKING_CLIENT_ID` to the credentials script in the source and engprod’s installed workflows, covering the daily check and Triage’s report and close steps. Compare it with the client ID in the intended App’s GitHub metadata. A missing or wrong value raises a dedicated client-ID alert even when the numeric App ID and key work. Close that alert only after a verified match. An unavailable GitHub lookup leaves the result inconclusive. Test the alert, recovery and lookup failure in daily and Triage paths with healthy numeric credentials. Preserve existing callers that use only the numeric ID.
- [x] Open one linked issue per row below, record its URL on #688 and give the Owner its repository-local number before opening that worktree. The four [repository Tasks are recorded on the coordinating issue](https://github.com/NobleFactor/noblefactor-engprod/issues/688#issuecomment-7716220986).
- [ ] Each repository agent owns one worktree and one PR. Prepare the changes in parallel from the checked engprod sources. Merge engprod first, publish in `.github` next, then merge the three consumer PRs independently after comparing both installed workflows and the credentials-check script byte for byte with the published files.

| Repository | Local issue and PR scope | PR target |
| --- | --- | --- |
| [.github #27](https://github.com/NobleFactor/.github/issues/27) | Publish the two organization workflow templates and the credentials-check script from engprod, and update all three installed copies | `main` |
| [devlore-cli #1248](https://github.com/NobleFactor/devlore-cli/issues/1248) | Update installed Triage, credentials check and its script | `develop` |
| [devlore-registry #107](https://github.com/NobleFactor/devlore-registry/issues/107) | Update installed Triage, credentials check and its script | `develop` |
| [devlore.noblefactor.com #555](https://github.com/NobleFactor/devlore.noblefactor.com/issues/555) | Update installed Triage, credentials check and its script | `develop` |

- [ ] After the engprod merge, deploy the layer on the Owner’s workstation and verify the installed star extension matches the merged revision. Run the installed `star github model diff` for NobleFactor and record the revision, resolved extension path, command, and a clean client-ID comparison against the organization’s value and `visibility: all`.
- [ ] Record **11 successful post-merge runs** on #688. For each repository, use an ordinary issue opening or transfer that exercises token creation, Triage placement and sparse checkout, and dispatch its credentials check on the default branch and verify it checked that repository’s effective client ID. For engprod CI, use a merge push or dispatch covering Linux, macOS and both Windows jobs. Record the workflow, event, run URL and attempt, merge and run revisions, and job results. Verify each run contains the merged workflow and every job’s paginated annotations and full logs, including cleanup, show zero Node.js 20 and deprecated `app-id` warnings.

  Engprod completed its three runs on merge `d055fcf8`. The [CI push](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49595821501/attempts/1), [Triage](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49623908331/attempts/1) and [credentials check](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49643514083/attempts/1) passed without either warning through cleanup. The [CI and Triage verification record](https://github.com/NobleFactor/noblefactor-engprod/issues/688#issuecomment-7746780187) covers the logs and annotations for the first two runs. The [credentials verification record](https://github.com/NobleFactor/noblefactor-engprod/issues/688#issuecomment-7749349193) covers the third run, the client-ID match and account-wide visibility. Eight runs remain across the four rollout repositories.

- [ ] Each rollout PR references #688 without a closing keyword. Record the installed star check, account-wide visibility readback, final workflow run and credentials guide on #688 for the closure audit.

Outside this rollout are engprod’s user-account Triage and credentials templates, both failure-step templates, the CLI’s release, docs-publish and knowledge-extract workflows, the registry’s sync-model-limits, validate and update-indexes workflows, and the site’s Azure deployment. The four rollout PRs cover only Triage, credentials check and its script.

## Issue 694

- [x] Make the [three planning edits](https://github.com/NobleFactor/noblefactor-engprod/issues/694#plan) in the engineering process, schedule-status skill and plan template.
- [x] Link the three published edits on the [parallel planning issue](https://github.com/NobleFactor/noblefactor-engprod/issues/694#issuecomment-7746785219).
- [ ] After deployment, carry out the [live schedule exercise](../fix/696-finish-schedule-lookup.md#close-three-issues-in-pr-697) and link its handoff on #694.

## Audit before issue closure

Before merge, the updated PR head needs four passing CI jobs, the assigned Reviewer’s written recheck and the continuing Standards Auditor’s clearance. Record the repeated handoff findings in the [Owner-script incident history](../../guides/agent-rules.md#22-recorded-incident-check-a-script-before-the-owner-runs-it).

[PR #695](https://github.com/NobleFactor/noblefactor-engprod/pull/695) merged head `cc699f09` into `develop` as `d055fcf8` on December 15, 2026. [PR CI](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49590315654) passed before merge. Claude cleared that head after merge, and the Standards Auditor held delivery for an explicit Owner disposition on the order of review and completion of the delivery records. The first `git deliver-pr finish` run wrote the [Time comment](https://github.com/NobleFactor/noblefactor-engprod/pull/695#issuecomment-7746193807) and stopped during board discovery before updating the issues or schedule rows.

- [ ] Before the Owner merges [PR #697](https://github.com/NobleFactor/noblefactor-engprod/pull/697), give the independent Standards Auditor the Reviewer’s clearance for its final head, the delivery and deployment revisions, and the evidence above for #688 and #694. Link the Auditor’s verdict on each issue. Follow the [three-issue closure plan](../fix/696-finish-schedule-lookup.md#close-three-issues-in-pr-697) to record the post-merge checks on each issue and complete both plans in the documentation-only follow-up PR.
