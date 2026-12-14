---
title: "Clear workflow deprecations and plan scheduled work across agents"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/688
status: draft
created: 2026-12-14
updated: 2026-12-14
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

`ISSUE_TRACKING_CLIENT_ID` is an account-wide setting for the issue-tracking system. Every repository in the account must be able to read the same value, including repositories without Triage and repositories added later.

- [ ] Before the first consuming merge, the Owner copies the Client ID from the General settings of the `noblefactor-automation` GitHub App. Under NobleFactor → Settings → Secrets and variables → Actions → Variables, set `ISSUE_TRACKING_CLIENT_ID` with **All repositories** access. Read it back and verify both the value and `visibility: all`. Keep the numeric App ID and private key for existing consumers.
- [ ] For `star github model diff`, `apply` and `restore`, resolve the client ID from `--client-id` first, then the `STAR_GITHUB_CLIENT_ID` environment variable, then `github.client_id` in DevLore config. Describe the flag as “Client ID of the account’s GitHub App.” Use the same lookup for all three commands. If all three sources are absent, name the setting and how to supply it before making changes. Test conflicting values, both fallbacks and the missing-value case.
- [ ] Have star’s organization `model diff` require both the resolved client ID and `visibility: all` on the organization Actions variable. Report `private` or `selected` as drift even when every current Triage repository has access. Have `model apply` and `model restore` set and read back the value and `visibility: all` through their shared apply path before installing Triage. Document the flag, environment and config examples and how to obtain the correct ID for new and existing Apps in the [credentials guide](../../reference/issue-tracking-credentials.md). Cover new-organization setup, repair of a wrong value, `private` visibility and a selection containing all five Triage repositories, followed by restore and a clean second diff in `Test-StarGitHub`. Preserve user-account setup.
- [ ] In engprod’s organization templates and installed workflows, move both Triage and credentials check to checkout v6. Pass `client-id: ${{ vars.ISSUE_TRACKING_CLIENT_ID }}` to Triage’s existing token action, retaining its key and owner. In CI move all three checkout and setup-go declarations to v6. Run the Triage and credentials tests and `make check`. [Triage baseline](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/48715962244) · [CI baseline](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49220733110)
- [ ] Open one linked issue per row below, record its URL on #688 and give the Owner its repository-local number before opening that worktree. Each agent owns one worktree and one PR. Agents can prepare changes in parallel once the engprod sources are ready. Merge engprod first, publish in `.github` next, then merge the three consumer PRs independently after comparing both installed files with the published templates.

| Repository | Local issue and PR scope | PR target |
| --- | --- | --- |
| `NobleFactor/.github` | Publish both organization templates and update installed Triage and credentials check | `main` |
| `NobleFactor/devlore-cli` | Update installed Triage and credentials check | `develop` |
| `NobleFactor/devlore-registry` | Update installed Triage and credentials check | `develop` |
| `NobleFactor/devlore.noblefactor.com` | Update installed Triage and credentials check | `develop` |

- [ ] Record **11 successful post-merge runs** on #688. For each repository, use an ordinary issue opening or transfer that exercises token creation, Triage placement and sparse checkout, and dispatch its credentials check on the default branch. For engprod CI, use a merge push or dispatch covering Linux, macOS and both Windows jobs. Record the workflow, event, run URL and attempt, merge and run revisions, and job results. Verify each run contains the merged workflow and every job’s paginated annotations and full logs, including cleanup, show zero Node.js 20 and deprecated `app-id` warnings.
- [ ] Each rollout PR references #688 without a closing keyword. After the account-wide visibility readback, final run and credentials guide are recorded, the Owner closes #688 manually and the Coder verifies Step 12’s status on the schedule.

Outside this rollout are engprod’s user-account Triage and credentials templates, both failure-step templates, the CLI’s release, docs-publish and knowledge-extract workflows, the registry’s sync-model-limits, validate and update-indexes workflows, and the site’s Azure deployment.

## Issue 694

- [ ] Make the [three planning edits](https://github.com/NobleFactor/noblefactor-engprod/issues/694#plan) in the engineering process, schedule-status skill and plan template.
- [ ] After merge and deployment, link the three published edits and a live handoff showing which agents started different issues concurrently, each issue’s PR and the reason for any serial handoff.
