---
title: "Workstation sandbox"
type: RFC
status: Draft
created: 2026-12-01
updated: 2026-12-01
---

<a id="workstation-sandbox"></a>

# Workstation sandbox

[Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Decision records](2-sandbox.decisions.md) · [Workstation control plane](1-control-plane.md)

This RFC describes the sandbox that a schedule's agents work in: what it holds, how it comes up when it runs, how its repositories stay in sync with the host's at minimal size, and how Git work that an agent has captured stays recoverable. It elaborates the [agentic developer workstation](../agentic-developer-workstation.md) beside the [workstation control plane](1-control-plane.md), which manages the sandbox's lifecycle.

This is a draft for formal review under [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652). Every choice stays `proposed` in the [decision companion](2-sandbox.decisions.md) until the Owner accepts it.

## 1. Problem and goals

The workstation runs a schedule's five roles inside one Docker Sandboxes (`sbx`) sandbox. The agents there run Git commands freely and hold sudo. An agent that amends a commit, resets a worktree, clears a stash, or deletes a branch can erase work that nobody else has a copy of. An agent that can write to a host repository can damage the developer's own work. The sandbox must make the first loss recoverable and the second damage impossible.

A sandbox trial for `NobleFactor/noblefactor-engprod#551`, run on 2026-11-30, showed what a schedule's sandbox needs beyond isolation. The prototype needed manual steps to register its tools, name its tunnel, and write its workspace file. It stopped when idle. Its clone of the host repository started as a full copy. The wanted sandbox comes up from one command, takes every name from its schedule, costs little disk, and can be reached from each of the Owner's machines.

### 1.1 Role assignments

Per [Engineering process: roles and responsibilities](../../engineering/process.md#roles-and-responsibilities): the Owner is David Noble, who holds final decision authority. The Participant (Designer) is Claude Code, who writes this RFC, its decision companion, and later the roadmap inputs under [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648). The Owner assigns Reviewers for formal review in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650). Observers: none.

### 1.2 Goals and traceability

| ID | Sandbox goal | Observable result | Parent requirement |
| --- | --- | --- | --- |
| SB1 | Keep captured Git work recoverable | Anything an agent stages, commits, stashes, or pushes can be restored after the agent overwrites or deletes it | R1, R2, [durable work](../agentic-developer-workstation.md#82-durable-work-and-verification) |
| SB2 | Protect the host's repositories | No agent can change a host repository's files, refs, configuration, or hooks | [Durable work](../agentic-developer-workstation.md#82-durable-work-and-verification), and the control plane's goal CP4 |
| SB3 | Come up with no manual steps | One command on the host produces a sandbox with its tools deployed, its repositories present, its tunnel running, and its workspace file written | R2, R8, I1 |
| SB4 | Derive every name from the schedule key | The sandbox, the tunnel, and the workspace file are named from `<github-account>/<repository>#<schedule>` and the host's name alone | R2, W4 |
| SB5 | Use little disk | A repository shared with the host borrows the host's Git objects; after a sync, the sandbox stores only what the host lacks | R9 |
| SB6 | Give the agents one GitHub identity that cannot approve | Agents push branches and open pull requests under one identity; only the Owner's review satisfies the branch rules | R1, R7 |
| SB7 | Reach one sandbox from every device | From any of the Owner's machines, VS Code opens the schedule's workspace, and each agent's editor integration works there | R4, W1, D2 |
| SB8 | Stay within Docker's documented use | Each mechanism is one Docker documents, or it is listed as a departure with its evidence | Owner direction, 2026-11-30 |
| SB9 | Reach the control plane from inside the sandbox | A sandbox calls the control plane at one fixed address, wherever the control plane runs | Owner direction, 2026-12-01 |

## 2. Constraints

- **Parent boundaries:** A schedule has one environment and at most one active sandbox across PR and device lifetimes ([W4](../agentic-developer-workstation.decisions.md#w4)). People reach role sessions through an editor backend inside the sandbox ([W1](../agentic-developer-workstation.decisions.md#w1)). Canonical clones stay protected, and a schedule works in a private workspace ([durable work and verification](../agentic-developer-workstation.md#82-durable-work-and-verification)). Earlier records leave writable Git storage ([SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage)) and credential delivery ([SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials)) open; this RFC proposes answers to both.
- **Control plane:** The [workstation control plane](1-control-plane.md) creates, starts, stops, replaces, and retires sandboxes, and it refuses a removal that would lose work. This RFC defines what one run of a sandbox produces. Three of the control plane's proposed records meet this design: [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation) on workspaces, [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules) on naming, and [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability) on secrets. This RFC cites the control-plane documents as they stand on `develop`. Their revision in progress under [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644) adds WCP-008, on where the control plane runs and how a sandbox reaches it, and WCP-009, on retaining Git work on the host. [Section 11](#11-risks-and-open-choices) lists where that revision and this design differ.
- **Docker Sandboxes workspaces:** [Clone mode](https://docs.docker.com/ai/sandboxes/usage/#clone-mode) is fixed when a sandbox is created and applies to the primary workspace only. The host repository appears at `/run/sandbox/source` with read access, and `sbx` makes a separate clone inside the sandbox. Clone mode is refused from a linked worktree. Removing a sandbox drops its clone. `sbx` never clones an [extra workspace](https://docs.docker.com/ai/sandboxes/usage/#multiple-workspaces): it mounts the host's directory itself, writable unless marked read-only. This design uses no extra workspaces. Its other repositories are cloned inside the sandbox ([section 5.2](#52-repositories)), so schedules share a repository only through the read-only source mount, and nothing writable is shared.
- **Docker Sandboxes kits:** A [kit set](https://docs.docker.com/ai/sandboxes/customize/author/kit-sets/) holds one workload and any number of mixins, and the workload names the sandbox's agent. A local sandbox [stops when no session keeps it running](https://docs.docker.com/ai/sandboxes/usage/#create-without-attaching), unless it runs detached or its kit declares [`long-running@1`](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/). An [environment file](https://docs.docker.com/ai/sandboxes/configuration/environment-files/) expands its arguments and its own paths, and Docker documents no function that could derive a name from a key.
- **Docker Sandboxes network:** All outbound TCP traffic from a sandbox, GitHub's included, passes [a proxy on its host](https://docs.docker.com/ai/sandboxes/security/isolation/#network-isolation), and a connection is allowed only when a policy rule matches its destination. A sandbox cannot reach another sandbox or the host's network. It can reach [a service on its own host](https://docs.docker.com/ai/sandboxes/workflows/development/#accessing-host-services-from-a-sandbox) at `host.docker.internal:<port>` once a rule allows `localhost:<port>`, and a rule can apply to one sandbox only.
- **Docker Sandboxes credentials:** A [stored secret](https://docs.docker.com/ai/sandboxes/configuration/credentials/) stays on the host. The proxy writes it into requests to the service's domains, and the sandbox sees only a placeholder. Injection works over HTTPS, not SSH: the proxy allows or blocks an SSH connection and cannot add a credential to it. The proxy is logically part of the control plane, which decides its rules and its secrets. It is Docker's code, so the control plane configures it and cannot add logic to it.
- **Git:** A linked worktree writes into its repository's `.git` directory, so worktrees need a writable repository. A clone that borrows objects from another repository breaks when the lender deletes an object it borrowed.
- **GitHub:** The organization's [branch rules](../../github-branch-protection.md) refuse deletion and force pushes on the default branch, `main`, `develop`, and `release/*`, and they require a pull request with a code owner's review. The code owner is the Owner. Working branches carry only the name rule.
- **Owner rulings:** No agent acts as the Owner inside a sandbox, and SSH agent forwarding is off. Agents use their subscription sign-ins, never API keys. The [engineering process](../../engineering/process.md) governs Git operations and approvals.

## 3. Context and scope

The sandbox design owns the kit, the repositories inside the sandbox, the base layer's deployment, the names, start-up, the agents' GitHub credential, editor access, sync, the recovery of Git work, and the sandbox's side of its channel to the control plane. It does not own lifecycle orchestration, role bindings, or session succession, which belong to the control plane. It does not own the roles' sessions or the evidence archive.

| Neighbor | Its responsibility | Interface with the sandbox |
| --- | --- | --- |
| [Workstation control plane](1-control-plane.md) | Creates, starts, stops, replaces, and retires sandboxes; holds role bindings; guards removal | Runs the run command and `sbx` on the host, and answers the sandbox on the control-plane channel |
| Sandbox host, a Mac today | Holds the host clones, the `sbx` daemon and proxy, and the vault client | The read-only source mount, `sbx exec`, and secret injection |
| GitHub | Holds the repositories, pull requests, and branch rules | Git and the GitHub API, under the agents' identity |
| The Owner's key vault | Holds the agents' GitHub credential | Read on the host by the run command |
| DevLore (`NobleFactor/devlore-cli`) | Deploys layers and supplies `star` | `writ repo set` and `writ deploy` inside the sandbox |
| VS Code on the Owner's devices | Shows the workspace and the role terminals | The VS Code tunnel |
| Agent hosts: `agy`, `claude`, `codex`, and `opencode` | Run the roles' sessions | Processes inside the sandbox, on their subscriptions |

```mermaid
flowchart LR
    Devices["Owner's devices: VS Code"]
    GitHub["GitHub: repositories, pull requests, branch rules"]
    Vault["Key vault: the agents' GitHub credential"]
    ControlPlane["Control plane, on this host or another machine"]

    subgraph Host["Sandbox host"]
        Run["Run command"]
        HostClone[("Host clone")]
        Proxy["sbx daemon and proxy"]
        Listener["Control-plane listener"]
    end

    subgraph Sandbox["Schedule sandbox"]
        Source[("Source mount, read-only")]
        Working[("Working clones and task worktrees")]
        Base["Base layer, deployed by writ"]
        Tunnel["VS Code tunnel and VS Code Server"]
        Agents["Agent hosts"]
    end

    Vault --> Run
    Run --> Proxy
    Proxy --> Sandbox
    HostClone -->|"mounted read-only"| Source
    Source -->|"clone, pull, borrowed objects"| Working
    Source --> Base
    Agents --> Working
    Tunnel --> Agents
    Devices -->|"tunnel relay"| Tunnel
    Working -->|"push, through the proxy"| GitHub
    GitHub -->|"pull"| HostClone
    Working -.->|"host fetch"| HostClone
    Agents -->|"control-plane channel, through the proxy"| Listener
    Listener --> ControlPlane
```

## 4. Solution strategy

Ten proposed decisions define the sandbox:

1. **Give each schedule one sandbox and derive its names from the schedule key.** The run command computes the sandbox name, the tunnel name, and the workspace file's path. Nobody supplies a name by hand ([WSB-001](2-sandbox.decisions.md#wsb-001)).
2. **Make the workstation kit the sandbox's one workload and keep the sandbox running.** The kit names the agent, runs start-up, and keeps the sandbox up after the last session ends ([WSB-002](2-sandbox.decisions.md#wsb-002)).
3. **Build one repository in through clone mode and clone the rest from their origins.** No host directory is mounted writable. Agents make their worktrees from clones inside the sandbox ([WSB-003](2-sandbox.decisions.md#wsb-003)).
4. **Deploy noblefactor-engprod as the base layer at every start.** The layer supplies the tools, the packages, and the engineering handbook, and the run command never names it ([WSB-004](2-sandbox.decisions.md#wsb-004)).
5. **Do all set-up when the sandbox runs.** The image holds what is slow to install and changes rarely. Start-up does the rest and is safe to repeat ([WSB-005](2-sandbox.decisions.md#wsb-005)).
6. **Give every agent one GitHub identity that cannot approve pull requests.** No credential of the Owner's enters a sandbox ([WSB-006](2-sandbox.decisions.md#wsb-006)).
7. **Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it.** The same sandbox serves each of the Owner's machines ([WSB-007](2-sandbox.decisions.md#wsb-007)).
8. **Sync the shared repository at minimal size and never prune the host clone.** A pull from the source mount and a `git gc` leave the sandbox holding only what the host lacks ([WSB-008](2-sandbox.decisions.md#wsb-008)).
9. **Keep staged, committed, stashed, and pushed work recoverable outside the agent's reach.** The requirement is set; the mechanism that meets all of it is open ([WSB-009](2-sandbox.decisions.md#wsb-009)).
10. **Give each sandbox one channel to the control plane, through its own host.** The sandbox calls one address on its host, and a listener there passes the call on, wherever the control plane runs ([WSB-010](2-sandbox.decisions.md#wsb-010)).

## 5. Components and interfaces

### 5.1 The kit

The workstation kit is an `sbx` workload kit. Its image holds what is slow to install and changes rarely: the four agent hosts, DevLore's `lore`, `star`, and `writ`, the VS Code CLI, and `Start-AgentSession`. Whatever a layer supplies comes from the base layer at start-up, not from the image.

| Kit capability | Use |
| --- | --- |
| `network-policy@1` | The allow list: GitHub, the tunnel relay, each agent's sign-in and service hosts, and the hosts start-up needs, which are DevLore's release host, the package repositories, and the VS Code Server and extension hosts |
| `lifecycle@1` | Runs start-up inside the sandbox on every start. Docker runs these hooks alongside the agent and does not hold the agent's launch for them |
| `long-running@1` | Keeps a local sandbox running after its last session disconnects |

The kit is the sandbox's one workload, so its agent name is `workstation`. The four agent hosts are tools inside that workload. Anything added to a sandbox joins as a mixin.

### 5.2 Repositories

| Repository | How it arrives | Path in the sandbox | Writable by agents |
| --- | --- | --- | --- |
| The clone-mode repository's source | `sbx` mounts the host clone | `/run/sandbox/source` | No |
| The clone-mode repository's working clone | `sbx` clones the source when it creates the sandbox | The host clone's own path, linked from `/home/agent/Workspace/<github-account>/<repository>` | Yes |
| Every other repository | Start-up clones it from its origin URL | `/home/agent/Workspace/<github-account>/<repository>` | Yes |

A sandbox has exactly one clone-mode repository, because `sbx` gives clone mode to the primary workspace only. The run command names the others by origin URL. A local path given there stands for its origin's URL. No host directory is mounted writable, so nothing an agent does inside the sandbox changes a file on the host.

The clone-mode working clone lists the source mount's object directory as an alternate. It starts as a full copy, borrows whatever it later fetches that the host already holds, and gives up its own copies when `git gc` runs ([section 6.3](#63-sync-at-minimal-size)). A clone from an origin shares nothing with the host.

Agents make one worktree per task from a working clone. The working clones are the schedule's private workspace. They last until the sandbox is removed, so removal is safe only after their work is pushed or fetched ([section 6.5](#65-stop-restart-and-removal)).

Two choices here are open: which repository takes clone mode, and which host clone serves as its source ([WSB-003](2-sandbox.decisions.md#wsb-003)).

### 5.3 The base layer

noblefactor-engprod is present in every sandbox and is registered as writ's `base` layer. `writ deploy` installs what the layer holds for the sandbox's platform:

- The layer's commands, man pages, and completions, from its `Home` directories. On a Debian-lineage image, writ's [selectors](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/guides/selectors.md) `Unix`, `Linux`, and `Debian` apply.
- The packages a layer directory names in its `packages-manifest.yaml`.
- star's GitHub extension, `com.noblefactor.ops.GitHub`, which the role terminals need to read their schedule.

The engineering handbook is in the repository's `docs` directory, so every role can read it wherever the layer is registered. When noblefactor-engprod is the clone-mode repository, the layer is registered at `/run/sandbox/source`, and no agent can change the tools or the handbook that every role reads.

### 5.4 Names

Every name follows from the schedule key and the host's name. The run command computes them, because an `sbx` environment file cannot. The key's parts are the GitHub account, the repository, and the Schedule issue's number; the control plane writes the same key as `<owner>/<repository>#<number>`.

| Name | Rule | For `NobleFactor/noblefactor-engprod#551` on host `Danoble-MBP-A` |
| --- | --- | --- |
| Schedule key | `<github-account>/<repository>#<schedule>`, passed into the sandbox as `NFEP_AGENT_SCHEDULE` | `NobleFactor/noblefactor-engprod#551` |
| Sandbox | `<github-account>.<repository>.<schedule>`, the form the Owner prefers; WCP-005 proposes lowercase letters, digits, and hyphens instead | `NobleFactor.noblefactor-engprod.551` |
| Host remote | `sandbox-<sandbox name>`, which `sbx` adds to the host clone | `sandbox-NobleFactor.noblefactor-engprod.551` |
| Tunnel | `<schedule>-<first 16 hex digits of the SHA-256 of "<key>@<host name>">` | `551-8555f83c3d199326` |
| Workspace file | `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace` | `/home/agent/Workspace/NobleFactor/noblefactor-engprod-551.code-workspace` |

The sandbox's name cannot serve as the tunnel's. The VS Code CLI allows a tunnel name of at most 20 characters, made of letters, digits, `-`, and `_`, and it lowercases the name. Inside a sandbox, `uname -n` returns the sandbox's name, so start-up cannot take the tunnel's name from the hostname. The run command passes it in.

The tunnel rule gives exactly 20 characters for a three-digit schedule number. A four-digit number gives 21, so the rule needs a choice of how the hash shortens ([WSB-001](2-sandbox.decisions.md#wsb-001)).

### 5.5 Credentials

| Credential | Whose | Where it lives | Use |
| --- | --- | --- | --- |
| GitHub, for Git | The agents' one identity | Open: an SSH key copied into the sandbox, or a token the proxy injects | Clone, pull, and push |
| GitHub, for `star` and `gh` | The agents' one identity | On the host; the proxy injects it, and the sandbox holds a placeholder `GH_TOKEN` | Issues, schedules, and pull requests |
| Tunnel sign-in | The Owner's GitHub account | The VS Code CLI's data directory in the sandbox | Registers the tunnel so the Owner's VS Code can list and open it |
| Agent subscriptions | The Owner's subscriptions | Each agent host's directories in the sandbox | Model access for the roles |

The run command keeps the Owner's other access out of the sandbox. SSH agent forwarding is off in the host's `sbx` daemon. No MCP server is attached. Claude Code's claude.ai connectors are disabled. No token of the Owner's is stored for a sandbox.

The tunnel sign-in and the subscriptions are the Owner's and sit inside the sandbox, where every agent can read them. WCP-006 owns whether they persist when a sandbox is replaced. [WSB-006](2-sandbox.decisions.md#wsb-006) records the open choice between the two forms of the agents' identity.

### 5.6 Editor access and VS Code integration

The sandbox runs a VS Code tunnel under its derived name. The tunnel holds an outbound connection to the relay, so the sandbox publishes no port. From any machine signed in to the Owner's GitHub account, VS Code opens the workspace file through the tunnel. The workspace file holds a folder for each repository and a task for each role, and each task attaches a terminal to its role's session.

Each agent's companion extension runs in the sandbox's VS Code Server, not on the Owner's device. Start-up installs the extensions. Each extension pairs with its agent inside the sandbox over loopback or a local socket, one pairing per window and worktree.

The Owner's elaboration of this requirement, received 2026-11-30, makes specific claims that nothing has verified, and the Owner has questioned some of them. They are checks to run in a sandbox, not decisions:

| Check | Claim to verify | How to check |
| --- | --- | --- |
| V1 | The extensions are `anthropic.claude-code`, `sst-dev.opencode`, `openai.chatgpt` for Codex, and `google.antigravity` for agy, and each installs into the sandbox's VS Code Server | Install each at start-up, then list the server's extensions |
| V2 | The Marketplace and the VS Code Server need `visualstudio.com` hosts and `*.vo.msecnd.net` on the allow list | Start with the kit's allow list, read the proxy's log for each blocked host, and add only those |
| V3 | Claude Code pairs through a lock file in `~/.claude/ide/` and matches the window whose folder is its working directory; `/ide` selects a window for a session started elsewhere | Open two worktree windows; start `claude` in each terminal and once outside them |
| V4 | opencode's extension talks to one local server per user unless a session starts with `--standalone` or its own `--port` | Run two worktrees at once and look for crossed sessions |
| V5 | The Codex extension runs its own Codex process in the VS Code Server, shares `~/.codex/` with the terminal's `codex`, and scopes history to the window's folder | Open two worktree windows and compare their thread lists |
| V6 | agy's extension starts a local server per window and needs a distinct `antigravity.serverPort` for each worktree | Open two windows and look for a port collision |
| V7 | A session started outside the editor's terminal lacks `VSCODE_IPC_HOOK_CLI` and `TERM_PROGRAM` and does not pair by itself | Start a role from the workspace task and from `sbx exec`, then compare |
| V8 | The tunnel's sign-in survives a restart when the VS Code CLI's data directory persists | Stop and start the sandbox, then read `code tunnel status` |

V7 matters most to this design. A role's session lives in its host's daemon, and a terminal only attaches to it, so pairing must be shown to work for a session that outlives the window that started it.

### 5.7 The control-plane channel

A sandbox reaches the control plane at one address: a port on its own host, `host.docker.internal:<port>`. The control plane keeps a listener there on every host that runs sandboxes. The listener answers what it can and passes the rest on. The address is therefore the same wherever the control plane runs, and the sandbox needs no route to any other machine. The control plane's revision under `#644` proposes a different route for the same purpose; [section 11](#11-risks-and-open-choices) records the difference.

Docker's proxy remains the only way out of a sandbox. The run command adds one rule that lets this sandbox reach the listener's port. The control plane sets the proxy's rules and its secrets. Its own logic sits in the listener, because the proxy is Docker's code.

| Service | Why it needs the host | Where it is carried |
| --- | --- | --- |
| Retaining Git work as it is staged, committed, stashed, or pushed, if [WSB-009](2-sandbox.decisions.md#wsb-009) settles on capture by the host | The copy must be beyond every agent's reach before the operation reports success | The channel, completed on the sandbox's own host |
| Role sessions: a role's terminal asks which session is its own | The control plane holds the bindings, and [its design](1-control-plane.md#61-startup-and-attachment-i1-i2-and-eight-startup-combinations) has the role launcher call it | The channel, passed on to the control plane |
| Evidence capture and telemetry | Their stores are outside the sandbox | Candidates for the channel |
| GitHub and model credentials | They must not enter the sandbox | Docker's proxy, by injection, not the channel |

Three rules follow from the sandbox being untrusted:

- Every agent in the sandbox can use the channel, so it offers only what is safe for any agent to call. It stores and it answers. It never deletes, and it never returns a secret.
- The listener must know which sandbox is calling. A rule scoped to one sandbox, with a port or a path of its own, is the candidate; it is not verified.
- Work that cannot wait, such as retaining Git work, completes on the sandbox's own host, so it succeeds when the control plane is on another machine or out of reach.

## 6. Runtime and development workflow

### 6.1 Start-up

The run command runs on the host. Given a schedule key and the schedule's other repositories, it:

1. Derives the sandbox name, the tunnel name, and the workspace file's path ([section 5.4](#54-names)).
2. Resolves each other repository to its origin URL.
3. Confirms that the host clone sets `gc.pruneExpire never`.
4. Fetches the agents' GitHub credential from the vault and makes it available to this sandbox only ([section 5.5](#55-credentials)).
5. Adds the rule that lets this sandbox, and no other, reach the control plane's listener ([section 5.7](#57-the-control-plane-channel)).
6. Creates the sandbox in clone mode from the host clone when it does not exist, with the kit as its workload, the derived name, and the schedule key, the tunnel name, and the repository URLs as environment values. When the sandbox exists, it starts it.

The kit's start-up then runs inside the sandbox, on this start and every later one:

1. Upgrades DevLore to its newest release.
2. Registers noblefactor-engprod as writ's `base` layer and runs `writ deploy`.
3. Clones each other repository that is missing, and links every working clone under `/home/agent/Workspace/<github-account>/`.
4. Writes the workspace file with `New-CodeWorkspace`.
5. Installs each agent's companion extension into the VS Code Server.
6. Starts the tunnel under the derived name, unless one is running.

Start-up is safe to repeat, because each step checks before it acts. It writes a log, because Docker does not hold the agent's launch for it.

Signing in is the one thing a person does. A new sandbox needs the tunnel's GitHub sign-in and each agent's subscription sign-in. Whether a replaced sandbox keeps them is WCP-006's choice.

### 6.2 Work and delivery

An agent works in a worktree it makes for its task from a working clone. It commits there, pushes its branch to GitHub under the agents' identity, and opens a pull request. The Owner reviews, approves, and merges in GitHub. An agent's approval does not count, because the branch rules require a code owner's review and the code owner is the Owner.

No agent pushes to a host repository. The host takes a sandbox's commits by fetching from the `sandbox-<name>` remote, which works while the sandbox runs.

### 6.3 Sync at minimal size

To bring a branch of the clone-mode repository in sync and leave the sandbox holding as little as possible:

1. On the host, pull the branch from GitHub into the host clone.
2. In the sandbox's working clone, pull that branch from `/run/sandbox/source`, then run `git gc`.

The pull copies nothing the host clone already holds, and `git gc` drops the copies the working clone made earlier. The same two steps apply in every sandbox that shares the host clone. They are needed at every sync, not once: work that a sandbox pushed comes back to the host through GitHub, and the sandbox keeps its own copy of that work until `git gc` runs.

The order of the pulls does not matter to the result. If a sandbox pulls from GitHub first, it stores the new objects itself. After the host pulls the same branch, `git gc` in the sandbox drops them.

The host clone never prunes. It sets `gc.pruneExpire never`, and nothing runs `git gc --prune=now`, `git prune`, or `git repack -a -d` on it while a sandbox borrows from it ([WSB-008](2-sandbox.decisions.md#wsb-008)).

Repositories cloned from their origins sync with an ordinary pull from GitHub. They borrow nothing, and their size is their own.

### 6.4 Recovery

The Owner's requirement: once a stage, commit, stash, or push succeeds in a schedule's worktree, the Owner can restore what it captured, even after the agent amends, resets, drops, force-pushes, or deletes it. A copy must therefore exist where no agent can change it. This table states what the rest of this design provides and what it leaves open:

| Event | Copy outside the agent's reach | What is not covered |
| --- | --- | --- |
| Push | GitHub, once the work merges into the default branch, `main`, `develop`, or `release/*`, which refuse force pushes and deletion | A working branch, which is where agents push: the identity that pushed it can force-push or delete it |
| Commit | The host clone, for commits the host has fetched from the sandbox; `gc.pruneExpire never` keeps them after their branch is gone | Commits made, then amended or deleted, between fetches |
| Stage | None | Everything staged |
| Stash | None; a branch fetch does not bring the stash list | Everything stashed |

Every agent runs as `agent` with sudo, so no file, hook, or wrapper inside the sandbox is beyond an agent's reach. A mechanism that closes these gaps has to keep its copies on the host or on GitHub. The [control-plane channel](#57-the-control-plane-channel) is how a sandbox would hand them to the host. [WSB-009](2-sandbox.decisions.md#wsb-009) records the alternatives.

### 6.5 Stop, restart, and removal

| Action | Effect inside the sandbox | What the design requires |
| --- | --- | --- |
| Stop, then start | Files, clones, and sign-ins are kept. Processes end. The `sandbox-<name>` remote does not answer while the sandbox is stopped | Start-up runs again and restarts the tunnel; opening the workspace reattaches the roles |
| Remove | The working clones, the workspace file, and the sign-ins are gone | Push or fetch every commit first. The control plane refuses a removal that would lose work ([WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation)) |
| Create again | A new sandbox with the same derived names | The run command and start-up rebuild everything except the sign-ins and whatever was not pushed or fetched |

## 7. Deployment

| Node | What it holds | Trust and network boundary | What lasts |
| --- | --- | --- | --- |
| The Owner's devices | VS Code | Signed in to the Owner's GitHub account; reach the sandbox through the tunnel relay only | Nothing of the sandbox's |
| Sandbox host, a Mac today | The run command, the host clones, the `sbx` daemon and proxy, the control plane's listener, the vault client | Trusted. Sandboxes read its clones through read-only mounts, reach the network through its proxy, and reach the control plane through its listener | The host clones, and the commits fetched from sandboxes |
| Control plane | Role bindings, policy, and operation records | On the sandbox host or on another machine. A sandbox reaches it only through its own host's listener | Its own store |
| Schedule sandbox | The kit's image, the working clones and worktrees, the deployed base layer, the tunnel and VS Code Server, the agent hosts and their sign-ins | Untrusted: every agent has sudo. Outbound traffic passes the proxy's allow list. No port is published | Until the sandbox is removed |
| GitHub | Repositories, pull requests, branch rules | The agents' identity can push branches and open pull requests; it cannot satisfy the review a protected branch requires | Pushed work |
| Key vault | The agents' GitHub credential | Read by the Owner's account on the host | The credential |

## 8. Shared concepts

- **Trust boundary:** The boundary is the sandbox, not a file permission inside it. Every agent runs as `agent` with sudo, so nothing inside the sandbox is protected from an agent. Protection comes from what sits outside: the read-only source mount, the host's proxy, GitHub's branch rules, and the copies on the host.
- **Identity:** Agents never act as the Owner. On GitHub they are one identity that can propose a change and cannot approve one. The Owner's own sign-ins inside the sandbox are limited to the tunnel and the agent subscriptions.
- **Borrowed objects:** The clone-mode working clone reads objects from the host clone instead of storing them. That saves disk only after `git gc`, and it makes the host clone a dependency: an object pruned on the host breaks every clone that borrowed it.
- **Control-plane channel:** The proxy on each host is logically part of the control plane, which decides its rules and its secrets. A sandbox's one route to the control plane is a port on its own host. The channel treats the whole sandbox as one caller, because it cannot tell one agent inside from another.
- **Naming:** A name is computed, never chosen. The schedule key and the host's name are the only inputs, so anyone can work out a sandbox's names without a registry.
- **Docker's documented use:** Docker documents one long-lived sandbox per project, clone mode with a worktree or clone per task, names given at run time, kit start-up hooks, `long-running@1`, and mixins. [Section 11](#11-risks-and-open-choices) lists where this design goes beyond that.

## 9. Significant decisions

Every choice this RFC introduces is recorded as `proposed` in [Workstation sandbox decisions](2-sandbox.decisions.md) for formal Owner review in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650).

| ID | Proposed decision | Control-plane record it meets |
| --- | --- | --- |
| [WSB-001](2-sandbox.decisions.md#wsb-001) | Give each schedule one sandbox and derive its names from the schedule key | Amends WCP-005 |
| [WSB-002](2-sandbox.decisions.md#wsb-002) | Make the workstation kit the sandbox's one workload and keep the sandbox running | None |
| [WSB-003](2-sandbox.decisions.md#wsb-003) | Build one repository in through clone mode and clone the rest from their origins | Amends WCP-003 |
| [WSB-004](2-sandbox.decisions.md#wsb-004) | Deploy noblefactor-engprod as the base layer at every start | None |
| [WSB-005](2-sandbox.decisions.md#wsb-005) | Do all set-up when the sandbox runs | None |
| [WSB-006](2-sandbox.decisions.md#wsb-006) | Give every agent one GitHub identity that cannot approve pull requests | Fits or amends WCP-006, by the alternative chosen |
| [WSB-007](2-sandbox.decisions.md#wsb-007) | Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it | None |
| [WSB-008](2-sandbox.decisions.md#wsb-008) | Sync the shared repository at minimal size and never prune the host clone | None |
| [WSB-009](2-sandbox.decisions.md#wsb-009) | Keep staged, committed, stashed, and pushed work recoverable outside the agent's reach | Adds to WCP-003's guard on unpushed commits; WCP-009, in the revision under `#644`, proposes the mechanism |
| [WSB-010](2-sandbox.decisions.md#wsb-010) | Give each sandbox one channel to the control plane, through its own host | None on `develop`; WCP-008, in the revision under `#644`, proposes a route of its own |

## 10. Quality requirements

The Owner has set no numeric budget for disk, start-up time, or recovery time. Each scenario states an observable result.

| Scenario | Stimulus | Observable acceptance result | Verification evidence |
| --- | --- | --- | --- |
| Q1: start with no manual steps (SB3) | The run command runs for a schedule that has no sandbox | The tools are deployed, each repository is present, the workspace file exists, and the tunnel is running; the only human action is signing in | A recorded run on a host with no sandbox for that schedule |
| Q2: protected host repository (SB2) | A process with root inside the sandbox writes under `/run/sandbox/source` | Each write fails, and the host clone's files, refs, configuration, and hooks are unchanged | A comparison of the host clone before and after the attempts |
| Q3: minimal size after sync (SB5) | The two sync steps run after the host pulls new commits | The branch tips match, and the working clone's own object storage holds only what the host lacks | Object-storage sizes in the working clone before and after |
| Q4: host maintenance (SB5) | A branch a sandbox borrowed from is deleted on the host, and routine `git gc` runs there later | The sandbox's branch still reads and fetches | A repeat of the 2026-11-30 test |
| Q5: no approval by agents (SB6) | The agents' identity approves a pull request, or pushes to `develop` | The approval does not satisfy the rules, and the push is refused | GitHub's responses |
| Q6: recovery (SB1) | Each of the four events succeeds, and then the agent destroys its result | The Owner restores the staged content, the commit, the stash, and the pushed ref without the sandbox | One restore per event, with the guest's access removed first |
| Q7: stable names (SB4) | The sandbox is removed and created again on the same host | The sandbox, the tunnel, and the workspace file have the same names | The derived names from both runs |
| Q8: second device (SB7) | VS Code on another of the Owner's machines opens the workspace through the tunnel | The workspace opens, each role's terminal attaches, and each companion extension pairs with its agent | Checks V1 to V7 on two devices |
| Q9: idle (SB3) | No session is attached for several hours | The sandbox and its tunnel are still running | The sandbox's and the tunnel's status |
| Q10: control-plane channel (SB9) | A process in the sandbox calls the channel while the control plane runs on another machine, and a second sandbox calls the first one's port | The first call is answered, and the second is refused | Both calls' results, with the proxy's log |

## 11. Risks and open choices

Codex reviewed this draft on 2026-12-01 against the control plane's revision in progress under `#644`, and found that the two designs answer six questions differently. The rows that begin "Reconcile" name them. Step 2 settles each one with the control plane's Designer, and four of them need the Owner's choice first. The review is held outside this repository.

| Risk or open item | Related decision | Effect if unresolved | Evidence needed |
| --- | --- | --- | --- |
| Reconcile: where a task's Git index and refs live | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-009](2-sandbox.decisions.md#wsb-009) | This design has agents work in writable clones inside the sandbox. The revision under `#644` keeps the index and refs on the host, saves each operation before it reports success, and rules out a clone inside the sandbox for protected work (WCP-003, WCP-009) | Owner choice, then a joint test: restore a dropped stash and a staged change with the guest's access removed |
| Reconcile: who pushes to GitHub | [WSB-006](2-sandbox.decisions.md#wsb-006) | This design has agents push under their one identity. The revision under `#644` has a publisher on the host push, under the Owner's grant (WCP-006, WCP-009) | Owner choice, then a test that a push without a grant is refused |
| Reconcile: whether draft files outside Git are protected | [WSB-009](2-sandbox.decisions.md#wsb-009) | This design covers the four Git events. The revision under `#644` also saves designated draft files before they are overwritten or deleted, which needs a filesystem the host controls, and this design mounts none | Owner choice, then a joint test: restore an overwritten draft before the sandbox is removed |
| Reconcile: how the tunnel is named | [WSB-001](2-sandbox.decisions.md#wsb-001) | This design computes one name for a schedule on a host, which gives two editor backends of one schedule the same name. The revision under `#644` computes a different candidate, with a tag for each backend, and reserves it with the tunnel service before use (WCP-005) | Owner choice |
| Reconcile: how a sandbox reaches the control plane | [WSB-010](2-sandbox.decisions.md#wsb-010) | This design uses a port on the host, through Docker's proxy. The revision under `#644` puts the control plane on the sandbox host and uses a link bound to the VM's identity (WCP-008). Neither is shown to work on the pinned `sbx` release | One route agreed, then tested with a second sandbox, a retired VM, and the control plane's remote part out of reach |
| Reconcile: removing and replacing a sandbox | [Section 6.5](#65-stop-restart-and-removal) | This design tells the operator to push or fetch first and then create again. The revision under `#644` drains activity, holds writes, fixes an inventory, and needs the Owner's approval for the whole VM (WCP-002) | Section 6.5 revised, then a joint test: keep pending work across a replacement, or resume the original VM |
| Which repository takes clone mode: the schedule's own, or always noblefactor-engprod | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-004](2-sandbox.decisions.md#wsb-004) | The base layer's path and its protection from agents depend on it | Owner choice |
| Which host clone is the source: the Owner's layer clone, or a dedicated clone the sandboxes share | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-008](2-sandbox.decisions.md#wsb-008) | With the layer clone, a sandbox's tools follow whatever branch the Owner has checked out, and `sbx` writes remotes into the Owner's repository | Owner choice |
| The agents' identity: a machine user's SSH key copied in, or a GitHub App's token injected by the proxy | [WSB-006](2-sandbox.decisions.md#wsb-006) | The key alternative puts a machine credential inside the sandbox, against WCP-006 | Owner choice, after the token alternative's checks: a push over HTTPS with an injected token, and `star` with an App's token |
| The sandbox name's form differs from WCP-005 | [WSB-001](2-sandbox.decisions.md#wsb-001) | The Owner prefers the dotted form, which `sbx --cloud` refuses; WCP-005 proposes hyphens only | The two records reconciled in Step 2 |
| The tunnel rule exceeds 20 characters for a schedule number of four digits or more | [WSB-001](2-sandbox.decisions.md#wsb-001) | The VS Code CLI refuses the name, so the tunnel does not start | Owner choice of how the hash shortens |
| Recovery covers pushes to protected branches and fetched commits only | [WSB-009](2-sandbox.decisions.md#wsb-009) | SB1 is unmet for stages, stashes, commits between fetches, and working branches | A chosen mechanism, then scenario Q6 |
| The channel's caller is not identified | [WSB-010](2-sandbox.decisions.md#wsb-010) | The listener cannot tell one sandbox's call from another's | A test of a rule scoped to one sandbox, with a port or a path of its own |
| Every agent in the sandbox can use the channel | [WSB-010](2-sandbox.decisions.md#wsb-010) | An operation that deletes, or that returns a secret, would be open to any agent | Each operation reviewed before the channel offers it |
| Sign-ins are manual and are lost when a sandbox is removed | [WSB-005](2-sandbox.decisions.md#wsb-005), WCP-006 | SB3 holds only between removals | WCP-006's choice on persistent kit volumes |
| The Owner's tunnel sign-in is readable by every agent in the sandbox | [WSB-007](2-sandbox.decisions.md#wsb-007) | An agent could use the tunnel's token as the Owner | The token's scope, read from a signed-in sandbox |
| The VS Code specifics are unverified | [WSB-007](2-sandbox.decisions.md#wsb-007) | Start-up may install the wrong extensions or miss allow-list hosts | Checks V1 to V8 |
| A VS Code tunnel is not a route Docker documents; Docker documents Remote-SSH to `<name>.sbx` | [WSB-007](2-sandbox.decisions.md#wsb-007), SB8 | An `sbx` release could break the tunnel without notice | The tunnel checked on each `sbx` release |
| Four agent hosts in one workload; Docker documents one agent per sandbox | [WSB-002](2-sandbox.decisions.md#wsb-002), SB8 | Agent-specific kit features assume one agent | Qualification with the pinned `sbx` release |
| Borrowing the host's objects and running `git gc` in the clone are not in Docker's documentation | [WSB-008](2-sandbox.decisions.md#wsb-008), SB8 | A change to how `sbx` makes its clone would change the sync's effect | Scenario Q3 on each `sbx` release |
| The host clone is never pruned | [WSB-008](2-sandbox.decisions.md#wsb-008) | Its size only grows, and any cleanup tool run on it can break every sandbox | A supervised cleanup procedure for when no sandbox borrows |
| `sbx` changes between releases: the host ran 0.54.1 on 2026-11-30 and reports 0.55.0 on 2026-12-01 | All | A fact verified on one release may not hold on the next | The trial's checks repeated on the pinned release |
| The prototype names the kit by `:latest` and sets `agent: shell` beside the workload kit | [WSB-002](2-sandbox.decisions.md#wsb-002) | A moved tag changes every new sandbox, and the environment file names the wrong agent | A versioned kit reference, and `agent` set to the kit's name |

## 12. Glossary

| Term | Meaning |
| --- | --- |
| Base layer | noblefactor-engprod, registered with writ as `base`, from which `writ deploy` installs tools, packages, and star's GitHub extension |
| Borrowed object | A Git object the clone-mode working clone reads from the host clone, through Git's alternates, instead of storing itself |
| Control-plane channel | A sandbox's one route to the control plane: a port on its own host, answered by the control plane's listener |
| Host clone | The repository on the host that `sbx` mounts as the clone-mode source |
| Recovery point | A retained version that the Owner can find and restore without the agent's index, branches, or stash list |
| Run command | The host command that derives a sandbox's names, supplies its credentials, and creates or starts it |
| Schedule key | `<github-account>/<repository>#<schedule>`, the identity of a Schedule issue |
| Source mount | `/run/sandbox/source`, the host clone as the sandbox sees it, read-only |
| Start-up | The kit's commands that run inside the sandbox on every start |
| Working clone | A writable repository inside the sandbox: the clone `sbx` makes in clone mode, or a clone from an origin |

## 13. Delivery references

- Parent design and roadmap: [Agentic developer workstation](../agentic-developer-workstation.md), [Agentic developer workstation decisions](../agentic-developer-workstation.decisions.md), and [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md).
- Companion decision records: [Workstation sandbox decisions](2-sandbox.decisions.md).
- Sibling design: [Workstation control plane](1-control-plane.md) and [Workstation control plane decisions](1-control-plane.decisions.md).
- Earlier sandbox records: [SBX session deployment decisions](../agent-schedule/3-agent-sandbox.decisions.md).
- Owning Epic, Feature, Schedule, and Tasks: [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514), [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648), [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652), Step 1 [Draft the workstation sandbox architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#649`)](https://github.com/NobleFactor/noblefactor-engprod/issues/649), Step 2 [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), and Step 3 [Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651).
- Draft execution plan: [Plan: Draft the workstation sandbox architecture RFC and decision companion](../../plans/doc/649-draft-sandbox-rfc.md).
- Prototype, not yet on `develop`: the [workstation kit](https://github.com/NobleFactor/noblefactor-engprod/tree/be8d8cfbc11410a052f2eb0ab3984b6fda8347b6/kits/workstation) and the repository's [environment file](https://github.com/NobleFactor/noblefactor-engprod/blob/be8d8cfbc11410a052f2eb0ab3984b6fda8347b6/sbxenv.yaml) on `feature/sandboxed-workstation`.
- Cooperating work: [The SBX environment: agents work in Docker SBX sandboxes, the main clones read-only (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458).
