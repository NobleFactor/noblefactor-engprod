---
title: "Work assets"
status: draft
created: 2026-10-28
updated: 2026-12-25
---

# Work assets

[Up: Engineering handbook](index.md)

<a id="identity-and-relationships"></a>

## 1. Identity and relationships

Each asset answers a distinct engineering question.

| Asset | Purpose |
| --- | --- |
| Research findings | Evidence, conclusions, and remaining uncertainty from investigation |
| Design | The system we want: behavior, structure, requirements and significant choices |
| Architecture decisions | Significant architectural choices documented as architecture decision records (ADRs), with context, alternatives, reasons, status, and consequences |
| Decision record | A significant policy or process choice, its reasons, alternatives, consequences, and attribution |
| Roadmap | Useful delivery increments, dependencies, and outcomes that the implementation schedules carry out |
| Plan | How to reach that system from what exists: approach, changes, commits, transitions and verification |
| Schedule | The committed before → after outcome, ordered issues, dependencies, work locations, progress and approved amendments |
| Issue | A defined problem, scope and intended result, with parent, applicable schedule and document links |
| Approval | Who approved which proposal/revision, when, and within what limits |
| Completion review | Promised and delivered results, evidence, remaining work and approval to finish or continue |

An [enabler Feature](../issue-standards.md#enabler-features) can own Tasks producing these assets to enable later capabilities. Its Feature issue identifies the outcome; the documents and findings supply its evidence.

Planning produces issues and a schedule that orders them. Each issue links its plans and applicable designs; a plan can cover several issues. [Work organization](work-organization.md#schedule-commitment) defines schedule execution.

Branches/worktrees identify their starting issue. A PR names the issues and approved changes it delivers. Verification records identify what was checked, where and with what result.

Use plain language and define necessary terms. Every word should help the reader understand.

<a id="role-deliverables"></a>

### 1.1. Role deliverables

Each role owes these deliverables.

| Role | Deliverables |
| --- | --- |
| Developer, designer hat | One or more design documents, [architecture decisions](../standards/documentation.md#architecture-decisions), a roadmap, and the implementation schedules opened from that roadmap, with their ordered issues, dependencies and completion criteria |
| Developer, implementer hat | Implementation plans kept current until the work merges, proposed schedule amendments, the implemented change, appropriate tests, updated affected assets, and verification evidence |
| Technical Reviewer | Findings, [a pass or a fail for every language](agents/auditor.md#grades) that a pull request touches, corrective rechecks, and an acceptance recommendation covering designs, architecture decisions, roadmaps, plans, schedules, code, and affected artifacts, including help, man pages, and completions |
| Standards Auditor | An assessment of those assets against applicable adopted requirements, with [a pass or a fail for every language](agents/auditor.md#grades), cited evidence, findings, corrective rechecks, unresolved departures from those requirements, and a certification of each pull request's head that it clears |

Under the designer hat, a Developer owes a design, its architecture decisions, and a roadmap, not a plan for writing a design. Work starts from the Owner-approved problem and scope on a [design schedule](work-organization.md#design-schedules). The design schedule's Developer uses the delivered assets to open the [implementation schedules](work-organization.md#implementation-schedules), and each implementation schedule's Developer plans its own issues.

<a id="workspace-locations"></a>

## 2. Workspace locations

The organization workspace is the persistent working directory shared by engineering tasks for one organization. Its root is `~/Workspace/<org>/`. For NobleFactor on the Owner’s Mac, the root is `/Users/david-noble/Workspace/NobleFactor`.

Choose a directory under that root according to who needs the artifact and why.

| Directory | What belongs there |
| --- | --- |
| `scratch/` | Work in progress, including a test fixture directory a script creates and a verification log another agent needs to read. Keep the log available through the relevant review. |
| `reports/` | Finished standalone reports for the Owner. |
| `reviews/` | Formal review and audit reports, including rechecks. Give each recheck its own file so readers can trace the verdicts. |

Keep all scratch work under the workspace’s `scratch/` directory. Never use the system temporary directory for it. Set the temporary directory in the agent’s process environment before running tools. On the Owner’s Mac, set `TMPDIR` to `/Users/david-noble/Workspace/NobleFactor/scratch`. Export it in the launching shell for processes that inherit that environment. For a Claude Code background session, pass the same absolute path as `env.TMPDIR` in `claude --settings` alongside the schedule variables. Verify it by running `printenv TMPDIR` inside the session before setting anything in its shell. Scripts that the session starts inherit the value.

The root also holds canonical clone entries, issue-named worktrees and the pull request script beside each worktree. A layer clone lives at `~/.local/share/devlore/writ/repos/<clone>`; the workspace entry is its symlink. Keep one canonical clone per layer on the selected PR target, usually the default branch. Development belongs in worktrees.

A worktree is `<clone>.<issue>-<name>`. Its pull request script, `<worktree>.bash`, or `<worktree>.ps1` on Windows, lives beside it, and `git close-branch` removes both. Permission for one script does not authorize changes to another worker's script or worktree.

Branch types are `doc`, `feature`, `fix`, `hotfix`, `refactor` and `release`. Create the issue-bound branch from the selected target using the [open-branch procedure](procedures/worktrees.md) and [maintained manual](../../Home/common/.local/share/man/man1/git-open-branch.1). Its type follows the issue's type, or its type label for a user account; it adds no issue-hierarchy level.

<a id="plans-and-designs"></a>

## 3. Plans and designs

<a id="designs"></a>

### 3.1. Designs

A design describes the system we want: what people can do, how its parts fit together and the rules it must satisfy. Describe the whole intended system clearly.

Explain significant choices, alternatives, tradeoffs and consequences using the [decision-record standard](../standards/documentation.md#decision-records). Keep transition decisions, migration steps and change history in plans. When the wanted system changes, revise its design and the plan for reaching it.

Designs belong under `docs/architecture/` in their owning repository. Leave other approved locations in place until a move is approved.

<a id="plans"></a>

### 3.2. Plans

A plan starts with what exists and explains how to reach the design. Record changes, approach, commits, transition decisions, migration steps, completion checks and results. Link the design rather than repeat its system description.

A plan can divide a pull request's work into commits, in the order they're made. They're the commits on that pull request's branch, and a squash merge turns them into one. Records stay in step by pull request, not by commit, as [section 4](#lifecycle-and-freshness) says.

An open plan that still has phases stands as the Owner approved it until its next approved revision. That revision turns each phase that changes a branch into commits. What follows the merge, such as a deployment or an acceptance, becomes a completion milestone. A review or an audit is neither, because every pull request goes through the [cycle](process.md#review-and-audit-cycle). The revision keeps the plan's evidence, its checked boxes and its links. A completed plan keeps its wording.

The Owner approves every pull request, and that approval is the record: a plan records no approvals and keeps no log of reviews or audits. Approval applies only to the named scope.

<a id="33-document-formats-and-links"></a>

<a id="document-formats-and-links"></a>

### 3.3. Formats and links

Plans use `docs/plans/<type>/<issue>-<name>.md`, matching the branch that began the work. Additional issue plans name those issues. A shared plan has stable `## Issue NNN` headings: number only, without a title or `#` prefix. Preserve incoming links and completed historical plans unless an explicit migration authorizes changes.

Every issue ends with `## Plan and design documents` and a two-column Kind and Document table. For work requiring an implementation plan, include a plan row, using “Not yet opened” until that plan exists. For a Task on a design schedule, the plan row states “Not required: design deliverables” and the table links the design, architecture decisions, and roadmap. Include all required plans and applicable designs. State design impact in the issue and any applicable implementation plan, including when the work needs no separate design. Under the designer hat, a Developer records the design scope in the design issue without creating a plan for it.

Open issues link committed files on the default branch and stable issue anchors. Issues closed by a merged PR link documents at its merge commit. If the file is absent there, is in another repository, or closure had no such PR, retain a default-branch link and the linking command's explanation. Before merge, provide the committed review revision too.

Plans supply the document table through their `issue:` field and stable issue headings. Their `documents:` entries have `kind` and a repository-relative `path` or `url`, with optional display `text`.

After pushing the first plan, run `star github plan link`. Inspect action, reason and dropped-row records. Report refused issues or dropped rows even if the command exits 0. Preserve the issue's filed table until a plan covers it.

<a id="lifecycle-and-freshness"></a>

## 4. Lifecycle and freshness

The [documentation standard](../standards/documentation.md#document-families-and-metadata) defines statuses. [Completion and progression](process.md#completion-and-progression) defines plan completion, issue closure and post-merge records.

A change and its records move together, and the pull request is the boundary. Before a pull request merges, its issues, schedule, plan, designs, decision and status records, and user documentation agree with the implementation and with one another, with no gaps between them. That includes the plan's boxes and every mention of an API or a path that the change removes. Mark historical records clearly. Templates show required structure; boxes alone don't establish completion.

<a id="clone-retirement"></a>

## 5. Clone retirement

Before retirement, save recoverable unique work, identify transferred worktrees, check registrations/links and report the saved locations. Follow the [clone-retirement procedure](procedures/clone-retirement.md) before deletion.

<a id="layer-script-locations"></a>

## 6. Layer script locations

Code contributing to or depending on a repository belongs in its named `Home/<repository>[.<selector>]` project. Self-contained code deployed everywhere belongs in `Home/common[.<selector>]`.

The Bash `git-*` commands (`git-open-branch`, `git-close-branch`, `git-reset-branch`) live beside Declare-BashScript in engprod's `Home/common/.local/bin`, while compiled cross-platform binaries (`git-deliver-pr`) build into platform-qualified `Home/common.<OS>.<arch>/.local/bin` layers. Repository-specific projects keep their scripts and source the base helper in place. [Bash standards](../standards/coding/bash.md) defines dependency declarations.
