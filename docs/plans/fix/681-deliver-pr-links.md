---
title: "git deliver-pr publishes symbolic links"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/681
status: draft
created: 2026-12-09
updated: 2026-12-09
documents:
  - kind: Guide
    path: docs/guides/pr-script-template.md
    text: "PR delivery with git deliver-pr"
  - kind: Handbook
    path: docs/engineering/agent-operation.md
    text: "Agent operation: authority and progression"
  - kind: Feature
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/519
    text: "Continuous compliance and exact-snapshot commit gate (NobleFactor/noblefactor-engprod#519)"
  - kind: Schedule
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/652
    text: "Schedule: Workstation sandbox architecture (NobleFactor/noblefactor-engprod#652)"
---

# git deliver-pr publishes symbolic links

<a id="role-assignments"></a>

## 1. Role assignments

- Owner: David Noble.
- Participant: Claude Code, the Designer of Schedule `#652`, as coder.
- Reviewer: the Sandbox Architecture Reviewer, an Antigravity session.
- Standards Auditor: an Antigravity session of the Gemini model family.

<a id="summary-and-promised-result"></a>

## 2. Summary and promised result

`git deliver-pr` publishes a symbolic link as it publishes a file, on every platform, so that the roadmap's pull request (`#651`) can publish its seven links. A link's `sha256` in the manifest is the digest of the path it points to, which is what git stores for it, and the tool checks that digest on disk, in the index, and in the final commit. On Windows with `core.symlinks` off, git checks a link out as a plain file holding that path: the tool accepts the file and warns, naming the links. Nothing refuses a link.

The branch also writes into the handbook the standing grant the Owner approved on 2026-12-09: in its own worktree, an agent may run the repository's gate, tests, and build without asking.

Out of scope: the manifest's schema, any check that a link's target exists, and every other check the tool makes.

## Issue 681

[git deliver-pr refuses to publish a symbolic link (`NobleFactor/noblefactor-engprod#681`)](https://github.com/NobleFactor/noblefactor-engprod/issues/681): every manifest that declares a link is refused, so no branch that adds or changes one can be published.

<a id="current-state"></a>

## 3. Current state

Read at develop's `72a7c4c`, in `cmd/git-deliver-pr/deliver/git.go`:

- `ConfirmIndexMatchesManifest` refuses a declared path that is not a regular file on disk (lines 393–397).
- Its index check reads modes 100644 and 100755 only (`reStageEntry`, line 18), so a staged link, mode 120000, reads as not staged.
- `ConfirmFinalDeliveryCommit` hashes the working copy with `sha256File`, which follows a link (lines 197–202).

The final commit's tree check already takes a link, which git stores as a blob (line 180). The status check already refuses every unstaged change, including a link turned into a file (lines 488–491). The delivery guide says a file's `sha256` is its "exact raw-byte SHA-256 digest" and says nothing about links (`docs/guides/pr-script-template.md`, line 179).

<a id="design-impact"></a>

## 4. Design impact

The delivery guide is the tool's design. Its `files` entry gains one sentence: a link's `sha256` is the digest of the path it points to. No other document describes these checks.

<a id="proposed-implementation"></a>

## 5. Proposed implementation

In `cmd/git-deliver-pr/deliver/`:

- A helper in `helpers.go` hashes a declared path as git stores it: a link's target, read without following the link, or a regular file's bytes. On Windows the target's `\` become `/`, as git reads a link back there. Anything else is refused, as now.
- `ConfirmIndexMatchesManifest` and `ConfirmFinalDeliveryCommit` hash through the helper. `reStageEntry` takes mode 120000, and the refusal that names it says "file or link".
- On Windows, when the index holds a declared path as a link and `core.symlinks` is false, the tool narrates a warning that names those links. It doesn't refuse.
- A new test file, `links_test.go`, covers a link to a file, a link to a folder, a link declared with its target's digest, which is refused, and a plain file staged as a link with `core.symlinks` off. A test that needs a link skips where the platform can't make one.

Outside the package:

- The guide's sentence, and the five tracked builds of the tool, rebuilt with `make build PLATFORM=all` as `#680` did.
- In `docs/engineering/agent-operation.md`, section 7, after the single-use rule, the grant as the Owner approved it: "One grant stands without asking. In its own worktree, an agent may run the repository's gate, tests, and build: `make check`, `make test`, `make build`, `go vet`, and `go test`. These run Git only to read the worktree, or inside throwaway repositories in the system's temporary folder. The grant covers no Git command the agent runs itself."

<a id="alternatives-and-challenges"></a>

## 6. Alternatives and challenges

- A `link` key in the manifest: not taken. The index records the type, git's status already refuses a link that turned into a file, and a new key would change the schema for every manifest writer.
- Hashing a link's target: not taken. git publishes the link, not the target, and a folder has no bytes.
- Refusing links when `core.symlinks` is off: not taken. The Owner ruled on 2026-12-09: "we should not prohibit the operation anywhere", and asked for the `core.symlinks` check on Windows only.

<a id="acceptance-criteria-and-evidence"></a>

## 7. Acceptance criteria and evidence

| Criterion | Observable result | Evidence/method | Environment/artifact |
| --- | --- | --- | --- |
| Links publish | A link to a file and a link to a folder pass both checks and are committed as mode 120000 | `links_test.go` | `make test` on the Owner's Mac; CI's Linux, macOS, and two Windows legs |
| A wrong digest is refused | A link declared with its target's digest stops with `ManifestContentMismatch` | `links_test.go` | The same |
| Windows with `core.symlinks` off | The plain file passes, and the warning names the link | `links_test.go` | CI's two Windows legs |
| The guide | It says what a link's `sha256` is | Reading it | The pull request |
| The grant | Section 7 of the agent-operation page states it as the Owner approved it | Reading it | The pull request |
| The roadmap's links | `git deliver-pr publish` takes `#651`'s manifest with its seven links | The roadmap's publication | The Owner's Mac, after the merge |

<a id="required-completion-milestones"></a>

## 8. Required completion milestones

| Milestone | Required? | Expected evidence | State/result |
| --- | --- | --- | --- |
| Implementation | Yes | A committed revision that passes `make check` and `make test` | Pending |
| Merge | Yes | The pull request, published with `git deliver-pr` | Pending |
| Deployment | Yes: the layer tracks the tool's builds | The rebuilt builds on develop, and on the Owner's Mac once the layer clone has them | Pending |
| Verification | Yes | The roadmap's pull request (`#651`) published with its links | Pending |

<a id="implementation-phases"></a>

## 9. Implementation phases

<a id="phase-1-the-fix"></a>

### 9.1 Phase 1: The fix

- [ ] The helper, the two checks, the index mode, the Windows warning, and `links_test.go`, passing `make test`.
- [ ] The guide's sentence, the grant, the five builds, and this plan, in the same commit.

<a id="phase-2-review-and-publication"></a>

### 9.2 Phase 2: Review and publication

- [ ] The Reviewer's findings corrected and rechecked, then the Standards Auditor's audit.
- [ ] The Owner publishes with `git deliver-pr`, merges, and runs `git deliver-pr finish`.

<a id="files-and-related-assets"></a>

## 10. Files and related assets

- Modify: `cmd/git-deliver-pr/deliver/git.go` and `cmd/git-deliver-pr/deliver/helpers.go`.
- Create: `cmd/git-deliver-pr/deliver/links_test.go`.
- Modify: `docs/guides/pr-script-template.md` and `docs/engineering/agent-operation.md`.
- Modify, by `make build PLATFORM=all`: `git-deliver-pr` in `Home/common.Darwin.arm64/.local/bin/`, `Home/common.Linux.amd64/.local/bin/`, and `Home/common.Linux.arm64/.local/bin/`, and `git-deliver-pr.exe` in `Home/common.Windows.amd64/.local/bin/` and `Home/common.Windows.arm64/.local/bin/`.
- Create: this plan.

<a id="dependencies-overlaps-and-blockers"></a>

## 11. Dependencies, overlaps and blockers

The work starts from develop at `72a7c4c` and blocks the roadmap's step, `#651`, on Schedule `#652`. The Owner's grant covers the tests and the build in this worktree. The roadmap's branch also changes `docs/engineering/agent-operation.md`, in other lines, so whichever branch merges second merges develop first. If another branch changes these files first, develop is merged in before publication.
