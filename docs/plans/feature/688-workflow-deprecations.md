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

The first PR targets engprod’s `develop`. One agent can update the workflows for [workflow deprecations (#688)](https://github.com/NobleFactor/noblefactor-engprod/issues/688) while another makes the three documentation edits for [schedule planning (#694)](https://github.com/NobleFactor/noblefactor-engprod/issues/694). David Noble runs Git and merges the PRs. Each issue closes on its own evidence.

## Issue 688

- [ ] Before merging a consuming workflow, copy the Client ID from the `noblefactor-automation` GitHub App’s General settings. In NobleFactor settings → Secrets and variables → Actions → Variables, create `NOBLEFACTOR_AUTOMATION_APP_CLIENT_ID` and select `.github`, `noblefactor-engprod`, `devlore-cli`, `devlore-registry` and `devlore.noblefactor.com`. Verify the value and repository selection. Document these steps in the [credentials guide](../../reference/issue-tracking-credentials.md).
- [ ] Update the organization Triage source and its engprod copy to checkout v6 and `client-id: ${{ vars.NOBLEFACTOR_AUTOMATION_APP_CLIENT_ID }}`. Keep the existing private key and installation owner. Update checkout in the organization credentials-check source and engprod copy. Its script still uses the numeric App ID. In engprod CI update all three checkout and setup-go declarations to v6. All four CI jobs reported both actions in the Node.js 20 warning. Run the Triage and credentials tests and the repository checks. [Triage baseline](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/48715962244) · [CI baseline](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/49220733110)
- [ ] Publish the organization templates and installed Triage workflow in `NobleFactor/.github` on `main`. Once the Triage source is fixed, three repository agents can prepare the matching Triage changes for the CLI, registry and site in parallel, each targeting its own `develop` PR. Check each installed copy against the published template.
- [ ] After each merge, record the workflow, run link and attempt, event, revision and job results on the issue. For **each of the five Triage workflows**, use an issue opening or transfer that exercises token creation, Triage placement and sparse checkout. For **engprod credentials**, use a scheduled or dispatched run. For **engprod CI**, use the merge push or dispatch and check Linux, macOS and both Windows jobs. Require successful runs containing the changes and zero Node.js 20 or deprecated `app-id` warnings in every job’s annotations and logs, including cleanup. Apply the same test to any additional credentials workflow changed in rollout.

## Issue 694

- [ ] Make the three edits specified in the [issue’s plan](https://github.com/NobleFactor/noblefactor-engprod/issues/694#plan) in the engineering process, the existing schedule-status skill and the plan template.
- [ ] After merge and deployment, link the published edits and a real handoff showing which agents started different issues concurrently, which PR each targets and why any work had to wait.
