---
title: "noblefactor-engprod"
description: "NobleFactor engineering process, standards and deployed base-layer tools"
updated: 2026-12-23
---

# noblefactor-engprod

This repository supplies NobleFactor's engineering handbook, standards, templates and process tools. Its `Home/` tree is a DevLore base layer deployed with `writ`.

<a id="the-standards-claudemd-points-at"></a>

## Engineering handbook

Start with the [handbook](docs/engineering/index.md). Agents use the [common commandments and assigned role](docs/engineering/agents/commandments.md), together with mandatory repository/host instructions.

| Resource | Purpose |
| --- | --- |
| [Engineering process](docs/engineering/process.md) | Plans, review, implementation, delivery and approvals |
| [Work organization](docs/engineering/work-organization.md) | Issue ownership, schedules, dependencies and amendments |
| [Work assets](docs/engineering/work-assets.md) | Designs, plans, document links, locations and completion evidence |
| [Documentation standard](docs/standards/documentation.md) | Writing, metadata, source layout and structured decisions |
| [Coding standards](docs/standards/coding/index.md) | Shared and language-specific code requirements |
| [Templates](docs/templates/index.md) | Reusable structures for work records |
| [Pull request scripts and `git deliver-pr`](docs/guides/pr-script-template.md) | What a pull request script does with git and gh, and what `git deliver-pr finish` records after the merge |
| [Branch protection](docs/github-branch-protection.md) | Required checks and protected-branch policy |

Repository instructions reference shared requirements and record approved local variations. The [documentation index](docs/index.md) also links designs, roadmaps and preserved review evidence.

<a id="what-is-here"></a>

<a id="the-layer-content"></a>

## Deployed layer

`Home/` mirrors the home-directory paths that `writ` deploys. It includes shell process helpers, Git workflow commands and the `com.noblefactor.ops.GitHub` extension under `Home/common/.local/share/devlore/star/extensions/`.

The extension provides these command groups:

- `star github issue open|create|move|close|reopen`
- `star github schedule report|list|get|open|create|close|reopen`
- `star github scenario list|get|open|create|close|reopen`
- `star github plan link`
- `star github triage sweep`
- `star github model get|diff|apply|backup|restore`

The [issue-model command references](docs/architecture/issue-data-model/index.md) define their contracts. `create` is another spelling of `open`, not a separate issue lifecycle. Check the installed command's help and build before using a documented operation.

<a id="the-star-work-is-not-here"></a>

<a id="tools"></a>

<a id="what-is-not-here-despite-what-this-file-used-to-say"></a>

## Shared skills

The [open-design-schedule skill](Home/common/.config/agents/skills/open-design-schedule/SKILL.md) helps a Developer set up a design schedule's design and roadmap Tasks under their enabler Feature. The [open-implementation-schedule skill](Home/common/.config/agents/skills/open-implementation-schedule/SKILL.md) opens the implementation schedules that follow a design. See the [shared skills catalog](docs/engineering/agents/skills.md) for the other skills.

## Product and repository tools

[devlore-cli](https://github.com/NobleFactor/devlore-cli) owns the `star` and `writ` binaries and their product documentation. This repository owns the extension and base-layer assets it deploys.

Repository-only tools live in `bin/`, with manuals in `share/man/man1/` and completions in `share/bash-completion/completions/`. They include `Test-Here`, `Test-OnHosts`, the Windows `Test-Here.ps1` entry point, and `Test-CodexHost`, which tests what a fresh Codex session loads. Site-hosting tools belong to their owning site repository.

`workflow-templates/` holds the source of the workflow templates each account's `.github` repository publishes, the Triage workflow and the daily credentials check, and of the steps a job that signs in ends with, to report its own failure. They are tested here, by `tests/Test-CredentialsCheck` and `tests/Test-TriageTemplates`. It also holds the check's script and permissions file, which the workflows of NobleFactor's and David-Noble-at-work's participating repositories run from here, at `develop`, and keep no copy of ([ACCESS-009](docs/architecture/issue-data-model/4-storage-and-reach.decisions.md#access-009)). An account that somebody else sets up [runs its own copies](docs/architecture/issue-data-model/11-setting-up-an-account.md).

<a id="deploying-it"></a>

## Deployment

Use [DevLore's installation and deployment documentation](https://github.com/NobleFactor/devlore-cli#install) to register this repository as the base layer and deploy it. Team and personal layers can be registered above it. `writ` combines layer content into the home directory; a higher layer wins when layers supply the same path.

Verify the installed product's supported registration/deployment syntax rather than copy a command from a different release. Source examples and installed behavior are separate evidence.

<a id="ci"></a>

## Verification

Use the repository's `Makefile` targets for its checks and tests. `make check` runs the gates and the tests at once, `make test` runs the scripts under `tests/` and the Go tests at once, and `make build PLATFORM=all` builds for every platform at once; `JOBS=1` runs everything one at a time. `make test HOSTS="<host> <host>"` tests every host named at once. [CI](.github/workflows/ci.yaml) runs `make check` on Linux, the tests `make test` runs on two Macs at once, each with half of the scripts, and PowerShell tests on Windows arm64/amd64. Preserve the `quality-gate` check name required by protection policy.

After each `writ deploy`, run `make test-codex`. It starts a fresh, read-only Codex session in an empty folder and fails unless the session loads the shared rules and every shared skill, and none of the retired skills the test names. It needs a signed-in Codex, so neither `make check` nor CI runs it.

[The frontmatter checker](.github/scripts/Test-Frontmatter.sh) is the reference implementation for the shared document families. Repositories adopting that gate use the same script. Spelling, shell/Starlark checks and tests follow the current `Makefile` and CI configuration.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
