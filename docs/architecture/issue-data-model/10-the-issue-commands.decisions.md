---
title: "Issue command decisions"
status: approved
updated: 2026-12-24
---

<a id="10-the-issue-commands-design-decisions"></a>

# Issue command decisions

These records explain the [issue command design](10-the-issue-commands.md). The [Issue verbs plan](../../plans/doc/589-issue-verbs.md) preserves approval evidence and implementation progress.

Until 2026-12-24, these records had the IDs D-001 to D-014. Their numbers are the same, and links to the old IDs still work.

The [decision-record standard](../../standards/documentation.md#decision-records) governs these footers. Unknown attribution and dates remain null; combined approval dates stay in their source evidence. Recording time identifies this revision.

## 1. Decision index

| ID | Decision | Status | Design section |
| --- | --- | --- | --- |
| [ISSUE-001](#issue-001) | The verbs are `open`, `move`, `close` and `reopen`, and `create` is another name for `open` | Accepted | [The commands](10-the-issue-commands.md#the-commands) |
| [ISSUE-002](#issue-002) | The issue verbs act on epics, features, tasks and bugs; Schedule and Scenario issues belong to their groups | Accepted | [The commands](10-the-issue-commands.md#the-commands) |
| [ISSUE-003](#issue-003) | An issue goes wherever its type allows, from wherever it is | Accepted | [Where an issue lives](10-the-issue-commands.md#where-an-issue-lives) |
| [ISSUE-004](#issue-004) | An epic or a feature stays on the Backlog until it closes, its state its children's | Accepted | [Epics and features](10-the-issue-commands.md#epics-and-features) |
| [ISSUE-005](#issue-005) | `open` opens its issue in the repository of the clone it runs in | Accepted | [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create) |
| [ISSUE-006](#issue-006) | `open` gives the issue no row; the Triage workflow does | Accepted | [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create) |
| [ISSUE-007](#issue-007) | `open`'s defaults: Priority Medium, Severity by type, no assignee | Accepted | [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create) |
| [ISSUE-008](#issue-008) | Work not done closes as completed, with a Resolution | Accepted | [Closing an issue](10-the-issue-commands.md#closing-an-issue-close) |
| [ISSUE-009](#issue-009) | `close` writes the comment, the Resolution, the closure, then the rows | Accepted; two parts superseded by [ISSUE-013](#issue-013) | [Closing an issue](10-the-issue-commands.md#closing-an-issue-close) |
| [ISSUE-010](#issue-010) | `close` closes no parent | Accepted | [Closing an issue](10-the-issue-commands.md#closing-an-issue-close) |
| [ISSUE-011](#issue-011) | `reopen` reopens the issue's closed parents and schedules, and gives an issue with no row a Triage row | Accepted | [Reopening an issue](10-the-issue-commands.md#reopening-an-issue-reopen) |
| [ISSUE-012](#issue-012) | Every project's first view is named Default; the Backlog has an Epics and features view | Accepted | [Epics and features](10-the-issue-commands.md#epics-and-features) |
| [ISSUE-013](#issue-013) | `close` and `reopen` are idempotent: run again, each ends where one complete run would have ended | Accepted | [Closing an issue](10-the-issue-commands.md#closing-an-issue-close); [Reopening an issue](10-the-issue-commands.md#reopening-an-issue-reopen) |
| [ISSUE-014](#issue-014) | `open` checks for no duplicate; each run opens a new issue | Accepted | [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create) |
| [ISSUE-015](#issue-015) | The issue itself records its move to Triage or the Backlog | Accepted | [Move work](10-the-issue-commands.md#moving-an-issue-move) |
| [ISSUE-016](#issue-016) | A feature or an epic closes after the work under it | Accepted | [Close work](10-the-issue-commands.md#closing-an-issue-close) |

## 2. Decision records

<a id="21-d-001-the-verbs-are-open-move-close-and-reopen"></a>

<a id="d-001"></a>

<a id="issue-001"></a>

### 2.1. ISSUE-001: The verbs are open, move, close and reopen

**Context and criteria:** The commands change an issue's state and place. Their names should be the words a GitHub user already uses for an issue's state, and should pair up.

**Decision:** The verbs are `open`, `move`, `close` and `reopen`. `create` is another name for `open`, the same command.

**Reasons:** Open and closed are GitHub's own words for an issue's state, so `open`, `close` and `reopen` say what they do and pair with each other. People who use `gh` reach for `create`, so it runs `open`.

**Alternatives:** `file` for opening an issue, which pairs with nothing; `create` alone, which doesn't pair with `close`.

**Consequences:** Create is registered through a second manifest entry sharing open's implementation and flags. Native alias support is tracked in NobleFactor/devlore-cli#1235.

**Design links:** [The commands](10-the-issue-commands.md#the-commands).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12.

**Related decisions:** [ISSUE-002](#issue-002).

```yaml
id: "ISSUE-001"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="22-d-002-the-issue-verbs-act-on-epics-features-tasks-and-bugs"></a>

<a id="d-002"></a>

<a id="issue-002"></a>

### 2.2. ISSUE-002: The issue verbs act on epics, features, tasks and bugs

**Context and criteria:** A Schedule or Scenario issue is the record of its collection: its row is the collection's own, on its Schedule or Scenario project. One set of words should open, close and reopen every kind of thing.

**Decision:** `star github issue` opens, moves, closes and reopens epics, features, tasks and bugs, and refuses a Schedule or Scenario issue, naming its group's command. `star github schedule` and `star github scenario` each have `open`, with `create`, `close` and `reopen`.

**Reasons:** Opening, closing and reopening a collection changes its option and its own row, which the issue verbs don't touch. The same words across the three groups mean a reader learns them once.

**Alternatives:** Letting `issue` verbs open or close a Schedule or Scenario issue, which would leave its option and own row out of step with it.

**Consequences:** The collection groups expose open/create, close and reopen consistently; the issue group also owns movement.

**Design links:** [The commands](10-the-issue-commands.md#the-commands); [section 8](8-the-schedule-commands.md); [section 9](9-the-scenario-commands.md).

**Approval evidence:** The owner, 2026-11-17 (#595), recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 2, Issue 595.

**Related decisions:** [ISSUE-001](#issue-001).

```yaml
id: "ISSUE-002"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="23-d-003-an-issue-goes-wherever-its-type-allows-from-wherever-it-is"></a>

<a id="d-003"></a>

<a id="issue-003"></a>

### 2.3. ISSUE-003: An issue goes wherever its type allows, from wherever it is

**Context and criteria:** Work has to reach the place it belongs in one command, whatever project it is on now. Each project holds only the types that make sense there.

**Decision:** `move` puts an epic, a feature, a task or a bug in Triage or the Backlog, and a task or a bug on a schedule or a scenario, from wherever it is; an issue with no type goes only to Triage; a Schedule or Scenario issue goes nowhere. It leaves its old place as that place records a move.

**Reasons:** The only limit on a move is the type of the issue. Schedules and scenarios are lists of work, so they hold tasks and bugs; an issue with no type hasn't been classified, so it waits in Triage.

**Alternatives:** Moving only off a schedule or a scenario, which left an issue opened into Triage no way to reach the Backlog by command.

**Consequences:** Every source records a move it loses: a schedule's amendment, a scenario's comment and body line, or a removed Triage or Backlog row.

**Design links:** [Where an issue lives](10-the-issue-commands.md#where-an-issue-lives); [Moving an issue](10-the-issue-commands.md#moving-an-issue-move).

**Approval evidence:** The owner, 2026-11-17 (#597), recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 6.

**Related decisions:** [ISSUE-004](#issue-004).

```yaml
id: "ISSUE-003"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="24-d-004-an-epic-or-a-feature-stays-on-the-backlog-until-it-closes"></a>

<a id="d-004"></a>

<a id="issue-004"></a>

### 2.4. ISSUE-004: An epic or a feature stays on the Backlog until it closes

**Context and criteria:** An epic or a feature classifies work rather than being worked itself. A reader needs to see every open epic and feature, and its state, without a command having to move it as its children move.

**Decision:** An epic or a feature goes to Triage when it is opened and to the Backlog once it is classified, and stays there until it closes. Its state comes from its children: it is in progress when any issue under it is, and it is ready to close when all of them are closed.

**Reasons:** The trackers we compared, read on 2026-11-17, keep an epic or a feature where it is while its work is pulled into a sprint, and change its state instead:

| Tracker | Where epics and features live | What goes into a sprint | How their state changes |
| --- | --- | --- | --- |
| Azure Boards | Portfolio backlogs, Features and Epics, apart from the product backlog of stories and bugs | Stories and bugs; features and epics "might take one or more sprints" | Shown on their backlog while Proposed, In Progress or Resolved, and hidden once Completed; rollup columns show the children's progress |
| Jira | An epics panel beside the backlog | Stories, bugs and tasks | Set by hand, or by an automation rule that moves the epic to In Progress when a child moves |
| Shortcut | Its epics list | Stories; its iteration automations handle stories alone | Auto Start Epic when a story starts, and Auto Complete Epic when every story is done |
| Linear | Parent issues | Issues | Optionally, the parent is marked done when every sub-issue is |

**Alternatives:** Taking an epic or a feature off the Backlog when its first task or bug is pulled onto a schedule or a scenario. That records its state by moving its row, and every move of a child would have to check its parents in both directions, since a child can go back to the Backlog. Leaving it on no project once classified hides it from every board.

**Consequences:** The Backlog holds epics and features beside tasks and bugs, so it has a view of each kind ([ISSUE-012](#issue-012)). `star github triage sweep` flags an epic or a feature on a Schedule or Scenario project, not one on the Backlog. A reopened epic or feature, which `close` took off the Backlog, goes to Triage ([ISSUE-011](#issue-011)).

**Design links:** [Epics and features](10-the-issue-commands.md#epics-and-features).

**Approval evidence:** The owner, 2026-11-17 and 2026-11-18 (#597), recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 7.

**Related decisions:** [ISSUE-003](#issue-003), [ISSUE-011](#issue-011), [ISSUE-012](#issue-012). Sources: [Azure Boards: Use backlogs to manage projects](https://learn.microsoft.com/en-us/azure/devops/boards/backlogs/backlogs-overview), [Azure Boards: Define features and epics](https://learn.microsoft.com/en-us/azure/devops/boards/backlogs/define-features-epics), [Shortcut: Automations](https://www.shortcut.com/help/fields-and-features/automations), [Linear: Parent and sub-issues](https://linear.app/docs/parent-and-sub-issues), and [Atlassian Community: Automation for moving epics to In Progress when any child story is moved](https://community.atlassian.com/t5/Jira-questions/Automation-for-Moving-Epics-to-In-Progress-when-any-of-the-child/qaq-p/2490530).

```yaml
id: "ISSUE-004"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: null
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="25-d-005-open-opens-its-issue-in-the-clones-repository"></a>

<a id="d-005"></a>

<a id="issue-005"></a>

### 2.5. ISSUE-005: open opens its issue in the clone's repository

**Context and criteria:** `open` must know which repository to open an issue in, without the person repeating what the clone they're in already says.

**Decision:** `open` opens its issue in the repository its clone's origin names. `--directory <path>` names another clone, as git's `-C` does.

**Reasons:** It matches how git and `star github plan link` find their repository. A workflow runs in a checkout of the repository it files in.

**Alternatives:** A required `--repository` flag; defaulting to the parent's repository, which an epic doesn't have.

**Consequences:** `--directory` has no short name until star lets an extension flag have one (NobleFactor/devlore-cli#1236).

**Design links:** [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 3.

```yaml
id: "ISSUE-005"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="26-d-006-open-gives-the-issue-no-row"></a>

<a id="d-006"></a>

<a id="issue-006"></a>

### 2.6. ISSUE-006: open gives the issue no row

**Context and criteria:** Intake gives an ordinary new issue its initial Triage row; classification and explicit moves establish its home. The [placement rule](../../issue-standards.md#placement) permits a temporary Triage fault row beside one home. Issue creation and intake still need distinct writers to avoid competing placement.

**Decision:** `open` takes no `--project` or `--status`. The Triage workflow gives the issue its row, and `move` places it from there.

**Reasons:** A row `open` made on the Backlog would leave the issue on two projects once the workflow added its Triage row.

**Alternatives:** Making the row in `open`'s one call and having the workflow skip an issue that already has a row.

**Consequences:** An issue opened for the Backlog takes two commands: `open`, then `move --backlog`.

**Design links:** [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 4.

**Related decisions:** [ISSUE-003](#issue-003).

```yaml
id: "ISSUE-006"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T16:19:16Z"
```

<a id="27-d-007-opens-defaults"></a>

<a id="d-007"></a>

<a id="issue-007"></a>

### 2.7. ISSUE-007: open's defaults

**Context and criteria:** Filing needs predictable metadata defaults, and automation should not assign work to its bot unless requested.

**Decision:** Priority is Medium unless given. A Bug's Severity is Medium unless given, as the Triage workflow starts a bug; every other type's Severity is N/A. No one is assigned unless `--assignee` names someone.

**Reasons:** Medium is the Priority the issues split from features have had, and the Severity the Triage workflow gives a new bug. Only a bug has a Severity.

**Alternatives:** A required Priority; assigning whoever runs the command, as `schedule open` does.

**Consequences:** `--severity` is refused on any type but Bug.

**Design links:** [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, question 2 and departure 5.

```yaml
id: "ISSUE-007"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="28-d-008-work-not-done-closes-as-completed-with-a-resolution"></a>

<a id="d-008"></a>

<a id="issue-008"></a>

### 2.8. ISSUE-008: Work not done closes as completed, with a Resolution

**Context and criteria:** A closed issue must say whether its work was done, and if not, why.

**Decision:** An issue whose work was done closes with its evidence. An issue whose work wasn't done closes as completed, with its Resolution, Declined, Duplicate or Invalid, and a comment saying why. GitHub's "not planned" is never used.

**Reasons:** The Resolution says why in one field a report can read, where GitHub's reason can't say which of the three it was.

**Alternatives:** Closing as "not planned".

**Consequences:** In the supported user-account profile, the Resolution is a `resolution:` label. This describes our representation, not a restriction on GitHub's native User fields; native adoption, access and command support remain unqualified.

**Design links:** [Closing an issue](10-the-issue-commands.md#closing-an-issue-close).

**Approval evidence:** The owner, 2026-11-03, recorded in the [issue standards](../../issue-standards.md).

**Related decisions:** [ISSUE-009](#issue-009).

```yaml
id: "ISSUE-008"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-03"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="29-d-009-close-writes-the-comment-the-resolution-the-closure-then-the-rows"></a>

<a id="d-009"></a>

<a id="issue-009"></a>

### 2.9. ISSUE-009: close writes the comment, the Resolution, the closure, then the rows

[ISSUE-013](#issue-013) supersedes two parts of this decision: that `close` changes nothing on an issue already closed, and that somebody changes the rows by hand after a run that stopped. The order of the writes stands.

**Context and criteria:** `close` writes several things, and a reader of the issue should see why it closed before anything else changes.

**Decision:** For each issue, `close` writes the comment, then the Resolution, then closes the issue, then changes its rows. An issue already closed is left as it is.

**Reasons:** The issue's record of why it closed comes first, as the design was approved.

**Alternatives:** Changing the rows first and closing the issue last, so a run that stops partway leaves the issue open, and changing the rows of an issue already closed.

**Consequences:** A run that stops after closing the issue leaves its rows to be changed by hand. Superseded by [ISSUE-013](#issue-013): `close`, run again, changes them.

**Design links:** [Closing an issue](10-the-issue-commands.md#closing-an-issue-close).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 1.

**Related decisions:** [ISSUE-008](#issue-008).

```yaml
id: "ISSUE-009"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="210-d-010-close-closes-no-parent"></a>

<a id="d-010"></a>

<a id="issue-010"></a>

### 2.10. ISSUE-010: close closes no parent

**Context and criteria:** A feature or an epic has its own evidence of completion, which its last child's evidence isn't.

**Decision:** `close` doesn't close a parent when it closes the parent's last open child; its record names the parent.

**Reasons:** A feature or an epic closes with its own evidence, by `close` run on it.

**Alternatives:** Closing the parent with its last child.

**Consequences:** Someone closes each feature and epic deliberately, prompted by the record.

**Design links:** [Closing an issue](10-the-issue-commands.md#closing-an-issue-close).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, question 1.

**Related decisions:** [ISSUE-011](#issue-011).

```yaml
id: "ISSUE-010"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="211-d-011-reopen-reopens-what-the-issue-belongs-to"></a>

<a id="d-011"></a>

<a id="issue-011"></a>

### 2.11. ISSUE-011: reopen reopens what the issue belongs to

**Context and criteria:** A reopened issue is open work, so a closed feature, epic or schedule it belongs to is open again too, and the issue needs a place to be seen.

**Decision:** `reopen` reopens the issue's closed parents, its feature and then its epic, and each closed schedule it is a step of, setting the schedule's own row In progress and unticking its every-step criterion. An issue or a parent it reopens with no row on its team's four projects gets a Triage row. Since [ISSUE-013](#issue-013), it also finishes a parent or schedule that is open but still holds what a closing left. A schedule that has closed before gets its own row set In progress whatever its Status; one that has never closed keeps the Status its opening gave it, Open, since its steps haven't started.

**Reasons:** A schedule is in progress while any of its steps is open. The Triage workflow runs only when an issue is opened, so a reopened issue with no row would be on no board.

**Alternatives:** Reopening the issue alone; sending a reopened item back to the scenario it left.

**Consequences:** A reopened epic or feature, whether named or reopened for an issue under it, goes to Triage, not back to the Backlog, for review.

**Design links:** [Reopening an issue](10-the-issue-commands.md#reopening-an-issue-reopen); [section 8, Reopening a schedule](8-the-schedule-commands.md#reopening-a-schedule-reopen).

**Approval evidence:** The owner, 2026-11-17, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 2.

**Related decisions:** [ISSUE-004](#issue-004), [ISSUE-010](#issue-010).

```yaml
id: "ISSUE-011"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="212-d-012-every-projects-first-view-is-named-default"></a>

<a id="d-012"></a>

<a id="issue-012"></a>

### 2.12. ISSUE-012: Every project's first view is named Default

**Context and criteria:** A project's views should say what each shows, and the Backlog holds both kinds of issue ([ISSUE-004](#issue-004)).

**Decision:** Every project's first view is named Default and shows every row. Each Backlog also has an Epics and features view. In NobleFactor, the Backlog's By priority view shows its tasks and bugs in Priority order; David-Noble-at-work's supported label profile has no By priority view; its Priority is represented by labels.

**Reasons:** "Default" says what the view is; "View 1" is only GitHub's name for a new project's first view. Work is taken from the Backlog's tasks and bugs in Priority order.

**Alternatives:** Keeping GitHub's "View 1".

**Consequences:** Project templates supply Default and the Backlog's separate views. Model application reconciles that configuration.

**Design links:** [Epics and features](10-the-issue-commands.md#epics-and-features).

**Approval evidence:** The owner, 2026-11-18, recorded in [the plan](../../plans/doc/589-issue-verbs.md), § 12, departure 9.

**Related decisions:** [ISSUE-004](#issue-004).

```yaml
id: "ISSUE-012"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-18"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="213-d-013-close-and-reopen-are-idempotent"></a>

<a id="d-013"></a>

<a id="issue-013"></a>

### 2.13. ISSUE-013: close and reopen are idempotent

**Context and criteria:** A run of `close` or `reopen` can stop partway: GitHub refuses a write, GitHub accepts a write whose answer is lost, or the run is killed between two writes. A pull request's `Closes` line also closes an issue, and leaves its rows; clicking Reopen on GitHub's page reopens only the issue itself. Every command is to be idempotent: run again, it never leaves its work half done, and never does the same work twice.

**Decision:** `close`, run on an issue already closed, writes only what one complete run would have written and the earlier run didn't. A comment is written only if the issue's history since it last reopened holds none of its kind; a comment on a Scenario issue counts only for the item it names. The Resolution asked for is set when the issue doesn't hold it, every other `resolution:` label removed, and a change of it gets no comment of its own: GitHub's history records it. `reopen` chooses its work from each issue's records, not its history: an issue, parent or schedule that is open but still holds a Resolution, a Closed row, a row without a Status, no row, a ticked every-step criterion, an own row not In progress on a schedule that has closed before, or no reopening's comment since it last closed gets only what is missing; an issue that has never closed gets no comment. An issue with nothing left to do is `unchanged`, and nothing is written.

**Reasons:** The finished state is right however an issue reached a half-finished one, so a second run needn't know who left it. Looking back only to the last reopening keeps one comment for each close, and lets a later close have its own. A comment on each change of Resolution would be a second record that must stay in step with GitHub's own history, which already records each change; its value, the reason it carries, doesn't justify the machinery that keeping it in step takes, since GitHub's timeline can list an issue-field change after a comment written later.

**Alternatives:** Leaving a stopped run's rows to be changed by hand ([ISSUE-009](#issue-009)), and a stopped `reopen` recording `unchanged`. A marker each run writes for the next to find. Matching a comment by its full text, which holds the date and who ran it. Refusing a different Resolution, though anyone can change it by hand. A comment on each change of Resolution, written after the change and recovered from what `close` last recorded, which lost a change after a reset by hand; or written first as a request and matched against GitHub's field events, which can't be ordered reliably against comments. Running `close` as a graph that can be undone, which needs a GitHub provider first (NobleFactor/devlore-cli#1238).

**Consequences:** `close` reads each issue's history, and each Scenario issue's, before its first write; `reopen` reads each issue's, each parent's and each schedule's. Two workers changing one issue at the same moment are not covered: the last write wins. The rule doesn't yet cover recovering a stopped `open`, which NobleFactor/devlore-cli#1238 does through a graph, or `move`'s comment on a Scenario issue, which #611 fixes.

**Design links:** [Closing an issue](10-the-issue-commands.md#closing-an-issue-close); [Reopening an issue](10-the-issue-commands.md#reopening-an-issue-reopen).

**Approval evidence:** Approved 2026-11-19 in [the plan for #609](../../plans/feature/609-rerun-finishes.md), § 12, at revision 71f40ef.

**Related decisions:** [ISSUE-008](#issue-008), [ISSUE-009](#issue-009), [ISSUE-011](#issue-011).

```yaml
id: "ISSUE-013"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-19"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="214-d-014-open-checks-for-no-duplicate"></a>

<a id="d-014"></a>

<a id="issue-014"></a>

### 2.14. ISSUE-014: open checks for no duplicate

**Context and criteria:** `open` has a `--unique` flag that looks among the parent's first 100 sub-issues for one with the same title, and opens nothing when it finds one. A stopped `open` whose issue GitHub made, but whose answer was lost, opens a second issue when run again without the flag.

**Decision:** `open` checks for no duplicate, and `--unique` is removed. Each run of `open` opens a new issue, which is what it is for, so `open` is idempotent in its own sense: its result is a new issue every time. `open` and `create` refuse `--unique`, and a template whose header names `unique`.

**Reasons:** Two issues with the same title and description happen only when someone sets out to make them. A model provider will judge duplicates later, by more than a title.

**Alternatives:** Making `--unique` the default, its search extended past the first page and to issues without a parent. A flag to open one anyway. Matching on the whole filing rather than the title.

**Consequences:** A stopped `open` whose answer was lost leaves an issue that a second run doesn't find. Recovering it is the graph approach of NobleFactor/devlore-cli#1238, with Scenario NobleFactor/devlore-cli#1239 as its prototype.

**Design links:** [Opening an issue](10-the-issue-commands.md#opening-an-issue-open-and-create).

**Approval evidence:** Approved 2026-11-19 in [the plan for #609](../../plans/feature/609-rerun-finishes.md), § 12, at revision 71f40ef.

**Related decisions:** [ISSUE-005](#issue-005), [ISSUE-013](#issue-013).

```yaml
id: "ISSUE-014"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-19"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="issue-015"></a>

### 2.15. ISSUE-015: The issue itself records its move to Triage or the Backlog

**Context and criteria:** `issue move` takes a reason for every move. A Schedule keeps it in its amendments, and a Scenario in a comment on its own issue. A move between Triage and the Backlog recorded it nowhere, so nobody could see later why the issue moved.

**Decision:** A move into Triage or the Backlog that leaves no Schedule or Scenario writes a comment on the issue: where it came from, where it went, when, who ran the command, and why. A move onto a Schedule or a Scenario writes none there, since the collection's own issue has the reason. The comment comes before the rows change.

**Reasons:** Every other move leaves the same record. Triage and the Backlog have no issue of their own to hold it.

**Alternatives:** Taking no reason for these moves, which leaves nobody able to say why an issue went back to Triage.

**Consequences:** A run that stops partway and runs again can leave a second comment. An issue that's already there gets none.

**Design links:** [Move work](10-the-issue-commands.md#moving-an-issue-move).

**Approval evidence:** The Owner ruled on 2026-12-24, on row 15 of the list in [#746's plan](../../plans/feature/746-lock-step.md#row-15), that these moves work the way all the others do.

**Related decisions:** [ISSUE-003](#issue-003).

```yaml
id: "ISSUE-015"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-25T00:27:29Z"
```

<a id="issue-016"></a>

### 2.16. ISSUE-016: A feature or an epic closes after the work under it

**Context and criteria:** `close` closed a feature or an epic whatever was open under it, and said nothing. The open issues then had a closed parent, and no place in the plan.

**Decision:** `close` refuses a feature or an epic that has an open issue directly under it, and names each one, before it writes anything. An issue that the same run closes first doesn't count.

**Reasons:** A feature isn't done before the work under it. Naming the open issues says what's left to do.

**Alternatives:** Closing with a warning, which is easy to miss. Closing the open issues as well, which would close work that nobody has finished or declined.

**Consequences:** Whoever declines a feature decides on each issue under it first. GitHub's own page and a pull request can still close a feature with open work under it, so the check at the end of a delivery has to look for that.

**Design links:** [Close work](10-the-issue-commands.md#closing-an-issue-close).

**Approval evidence:** The Owner ruled on 2026-12-24, on row 16 of the list in [#746's plan](../../plans/feature/746-lock-step.md#row-16). That day, none of NobleFactor's 27 closed features and epics had an open issue under it.

**Related decisions:** [ISSUE-009](#issue-009), [ISSUE-011](#issue-011).

```yaml
id: "ISSUE-016"
status: accepted
supersedes: []
proposed_by: Claude Code
approved_by: David Noble
recorded_by: Claude Code
decided_at: "2026-12-24"
recorded_at: "2026-12-25T00:47:01Z"
```

---

Adapted from [arc42 architecture decisions](https://docs.arc42.org/section-9/), by Gernot Starke and Peter Hruschka, under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
