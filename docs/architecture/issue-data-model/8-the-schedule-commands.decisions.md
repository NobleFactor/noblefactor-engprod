---
title: "Schedule command decisions"
status: approved
updated: 2026-12-24
---

<a id="8-the-schedule-commands-design-decisions"></a>

# Schedule command decisions

These records explain the [Schedule command design](8-the-schedule-commands.md). Approval evidence links the plans; implementation progress and migration history remain in those plans.

Until 2026-12-24, these records had the IDs D-001 to D-008. Their numbers are the same, and links to the old IDs still work.

The [decision-record standard](../../standards/documentation.md#decision-records) governs these footers. Unknown attribution and dates remain null; combined approval dates stay in their source evidence. Recording time identifies this revision.

## 1. Decision index

| ID | Decision | Status | Design section |
| --- | --- | --- | --- |
| [SCHEDULE-001](#schedule-001) | The commands select and shape results with star's `--filter`, `--jq` and `--output` | Accepted | [The commands](8-the-schedule-commands.md#the-commands) |
| [SCHEDULE-002](#schedule-002) | A command that writes reads everything first and reads each write back | Accepted | [The commands](8-the-schedule-commands.md#the-commands) |
| [SCHEDULE-003](#schedule-003) | One command, `star github issue move`, changes a schedule's steps | Accepted | [What a move records](8-the-schedule-commands.md#what-a-move-records-on-a-schedule) |
| [SCHEDULE-004](#schedule-004) | Each change to a schedule's steps writes one amendment line | Accepted | [What a move records](8-the-schedule-commands.md#what-a-move-records-on-a-schedule) |
| [SCHEDULE-005](#schedule-005) | Steps stay consecutive, closed steps renumbered with open ones | Accepted | [What a move records](8-the-schedule-commands.md#what-a-move-records-on-a-schedule) |
| [SCHEDULE-006](#schedule-006) | `close` posts what merged, by pull request | Accepted | [Closing a schedule](8-the-schedule-commands.md#closing-a-schedule-close) |
| [SCHEDULE-007](#schedule-007) | A closed schedule's option stays | Accepted | [Closing a schedule](8-the-schedule-commands.md#closing-a-schedule-close) |
| [SCHEDULE-008](#schedule-008) | `reopen` sets the schedule's own row In progress and unticks its every-step criterion | Accepted | [Reopening a schedule](8-the-schedule-commands.md#reopening-a-schedule-reopen) |

## 2. Decision records

<a id="21-d-001-results-are-selected-and-shaped-by-stars-common-flags"></a>

<a id="d-001"></a>

<a id="schedule-001"></a>

### 2.1. SCHEDULE-001: Results are selected and shaped by star's common flags

**Context and criteria:** Readers need to narrow, reshape and render results, the same way on every command.

**Decision:** No command has its own flags for selecting, grouping or rendering. star's `--filter`, `--jq` and `--output` do that work, and `get` returns one schedule by its key.

**Reasons:** A group takes no action of its own; a `--where` flag would be a third way to select, beside `--filter` and `--jq`; grouping is `--jq`'s work; and a schedule's key already names its account.

**Alternatives:** A `star github schedule --group-by Schedule --account NobleFactor --team engprod --where …` command, the owner's example of 2026-11-04.

**Consequences:** The rows of all of a team's schedules are a `report` narrowed with `--jq`.

**Design links:** [The commands](8-the-schedule-commands.md#the-commands).

**Approval evidence:** The owner, 2026-11-11, question 2, recorded in [#439's plan](../../plans/doc/439-schedule-commands.md), § Rulings.

```yaml
id: "SCHEDULE-001"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-11"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="22-d-002-a-command-reads-first-and-reads-each-write-back"></a>

<a id="d-002"></a>

<a id="schedule-002"></a>

### 2.2. SCHEDULE-002: A command reads first and reads each write back

**Context and criteria:** A command depends on several remote resources and can fail between writes. Validation and visible outcomes are necessary for safe recovery.

**Decision:** Read the prerequisites before the first write and read each write back. The accepted recovery goal requires supported partial operations to be recoverable; it does not establish that every delivered command finishes every interrupted operation on retry. The [command contract](8-the-schedule-commands.md) states the actual recovery paths and limits.

**Reasons:** A refusal before any write is cheap; a half-made change found afterward is not.

**Alternatives:** Writing as it reads, and repairing by hand.

**Consequences:** Preflight and readback add remote reads. A failure during mutation can still leave partial state; readback is not a transaction or exactly-once guarantee.

**Design links:** [The commands](8-the-schedule-commands.md#the-commands).

**Approval evidence:** The owner, 2026-11-11, question 3, recorded in [#439's plan](../../plans/doc/439-schedule-commands.md), § Rulings; reads before the first write, #531.

```yaml
id: "SCHEDULE-002"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-11"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="23-d-003-one-command-changes-a-schedules-steps"></a>

<a id="d-003"></a>

<a id="schedule-003"></a>

### 2.3. SCHEDULE-003: One command changes a schedule's steps

**Context and criteria:** Adding a step, moving one and taking one off are one act, moving an issue from where it is to somewhere else.

**Decision:** `star github issue move` puts an issue on a schedule, moves it within one, and takes it off. The issue is its one argument, and its destination a flag.

**Reasons:** A reader can tell which key names the schedule and which the issue, and one command moves an issue anywhere, schedules and scenarios alike.

**Alternatives:** `schedule add`, `move` and `remove`, three commands for one act.

**Consequences:** `move` is a command of `star github issue`, not of `star github schedule` ([section 10](10-the-issue-commands.md#moving-an-issue-move)).

**Design links:** [What a move records on a schedule](8-the-schedule-commands.md#what-a-move-records-on-a-schedule).

**Approval evidence:** The owner, 2026-11-15, recorded in [#507's plan](../../plans/doc/507-scenario-commands.md), § Rulings.

**Related decisions:** [SCHEDULE-004](#schedule-004).

```yaml
id: "SCHEDULE-003"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-15"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="24-d-004-each-change-to-a-schedules-steps-writes-one-amendment-line"></a>

<a id="d-004"></a>

<a id="schedule-004"></a>

### 2.4. SCHEDULE-004: Each change to a schedule's steps writes one amendment line

**Context and criteria:** A schedule's steps change, and a reader needs to see when, by whom and why. Nothing in GitHub marks a schedule committed.

**Decision:** Each change writes one line at the end of the Schedule issue's Amendments section, naming the date, who ran the command, what changed and the `--reason`. The line is written first, marked "(in progress)", and settled last.

**Reasons:** One line per change keeps the record next to the schedule. Writing it first means a run that stops partway leaves a line a reader sees is unfinished, which the same command run again finishes.

**Alternatives:** An amendment only on a committed schedule, which GitHub can't tell apart.

**Consequences:** The command records who ran it, not on whose word, which it can't know.

**Design links:** [What a move records on a schedule](8-the-schedule-commands.md#what-a-move-records-on-a-schedule).

**Approval evidence:** The owner, 2026-11-11, question 4, recorded in [#439's plan](../../plans/doc/439-schedule-commands.md), § Rulings.

**Related decisions:** [SCHEDULE-003](#schedule-003).

```yaml
id: "SCHEDULE-004"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-11"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="25-d-005-steps-stay-consecutive-closed-steps-renumbered-with-open-ones"></a>

<a id="d-005"></a>

<a id="schedule-005"></a>

### 2.5. SCHEDULE-005: Steps stay consecutive, closed steps renumbered with open ones

**Context and criteria:** Closed steps can lie between open steps. Inserting or moving work must preserve one consecutive sequence without changing issue identities.

**Decision:** The steps are consecutive whole numbers, and every later step, closed or open, moves when a step is added, moved or taken off.

**Reasons:** A rule that a closed step keeps its number would refuse almost every `--after`.

**Alternatives:** Closed steps keep their numbers.

**Consequences:** A closed step's number can change after it closes; its amendment lines record each change.

**Design links:** [What a move records on a schedule](8-the-schedule-commands.md#what-a-move-records-on-a-schedule).

**Approval evidence:** The owner, 2026-11-11, question 5, recorded in [#439's plan](../../plans/doc/439-schedule-commands.md), § Rulings.

**Related decisions:** [SCHEDULE-004](#schedule-004).

```yaml
id: "SCHEDULE-005"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-11"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="26-d-006-close-posts-what-merged-by-pull-request"></a>

<a id="d-006"></a>

<a id="schedule-006"></a>

### 2.6. SCHEDULE-006: close posts what merged, by pull request

**Context and criteria:** Every Schedule issue asks for its evidence of completion, which should show what was delivered and when.

**Decision:** `close` refuses while any step is open or any exit criterion is unticked, then posts one row for each merged pull request, with the date it merged and the steps it closed, then each step no merged pull request closed, with how it closed.

**Reasons:** The pull requests are what merged; listing them in order shows what was delivered and when. A step's pull request is one GitHub records as closing it, or whose commit closed it, so a pull request that only mentions an issue doesn't count.

**Alternatives:** One row per step.

**Consequences:** A step closed by hand, with no `Closes` line, shows no pull request.

**Design links:** [Closing a schedule](8-the-schedule-commands.md#closing-a-schedule-close).

**Approval evidence:** The owner, 2026-11-12, question 6, recorded in [#439's plan](../../plans/doc/439-schedule-commands.md), § Rulings.

**Related decisions:** [SCHEDULE-007](#schedule-007).

```yaml
id: "SCHEDULE-006"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-12"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="27-d-007-a-closed-schedules-option-stays"></a>

<a id="d-007"></a>

<a id="schedule-007"></a>

### 2.7. SCHEDULE-007: A closed schedule's option stays

**Context and criteria:** A step isn't a sub-issue of its Schedule issue, so its row's Schedule field is the only link between them. Deleting an option blanks every row that held it.

**Decision:** `close` keeps the schedule's option.

**Reasons:** The option records which schedule each closed step belonged to.

**Alternatives:** Deleting the option when the schedule closes.

**Consequences:** GitHub allows at most 50 options in a single-select field, and a team's Schedule field grows by one per schedule; how the record is kept once a field nears 50 is decided then.

**Design links:** [Closing a schedule](8-the-schedule-commands.md#closing-a-schedule-close).

**Approval evidence:** The owner, 2026-11-11, recorded in [#439's plan](../../plans/doc/439-schedule-commands.md), § Rulings.

**Related decisions:** [SCHEDULE-006](#schedule-006).

```yaml
id: "SCHEDULE-007"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-11"
recorded_at: "2026-11-20T15:55:37Z"
```

<a id="28-d-008-reopen-sets-the-own-row-in-progress-and-unticks-the-every-step-criterion"></a>

<a id="d-008"></a>

<a id="schedule-008"></a>

### 2.8. SCHEDULE-008: reopen sets the own row In progress and unticks the every-step criterion

**Context and criteria:** A schedule is in progress while any of its steps is open, so one closed before a step was reopened or added has to be reopened.

**Decision:** `reopen` reopens the Schedule issue with a comment, sets its own row In progress, and unticks each ticked exit criterion whose text begins "Every step" or "Every other step". `star github issue reopen` does the same for each closed schedule a reopened issue is a step of.

**Reasons:** The schedule then says what it is: in progress, with its every-step criterion unmet.

**Alternatives:** Reopening the issue alone, which leaves its row and criteria saying it's finished.

**Consequences:** A schedule with no such criterion is reopened all the same, and its record says none was unticked.

**Design links:** [Reopening a schedule](8-the-schedule-commands.md#reopening-a-schedule-reopen).

**Approval evidence:** The owner, 2026-11-17 (#595), recorded in [#589's plan](../../plans/doc/589-issue-verbs.md), § 2, Issue 595.

**Related decisions:** [ISSUE-011](10-the-issue-commands.decisions.md#issue-011).

```yaml
id: "SCHEDULE-008"
status: accepted
supersedes: []
proposed_by: null
approved_by: David Noble
recorded_by: Codex
decided_at: "2026-11-17"
recorded_at: "2026-11-20T15:55:37Z"
```

---

Adapted from [arc42 architecture decisions](https://docs.arc42.org/section-9/), by Gernot Starke and Peter Hruschka, under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
