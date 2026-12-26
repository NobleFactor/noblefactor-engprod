---
title: "Workstation sandbox"
type: RFC
status: Accepted
created: 2026-12-01
updated: 2026-12-24
---

<a id="workstation-sandbox"></a>

# Workstation sandbox

[Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Decision records](2-sandbox.decisions.md) · [Workstation control plane](1-control-plane.md)

This RFC describes the sandbox that a schedule's agents work in: what it holds, how it comes up when it runs, how its files and Git work reach the host that protects them, and how it is reached from the Owner's machines. It elaborates the [agentic developer workstation](../agentic-developer-workstation.md) beside the [workstation control plane](1-control-plane.md), which manages the sandbox's lifecycle and owns the services on the host that the sandbox calls.

The Owner accepted this design's ten decisions on 2026-12-05, most of them with revisions, in a walkthrough with the Sandbox Architecture Reviewer under [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652). The [decision companion](2-sandbox.decisions.md) holds the records, and this revision applies the rulings that came with the acceptance. An eleventh record, WSB-011, applies to a sandbox his ruling of 2026-12-09 on shared agent files. A twelfth, WSB-012, adds the organization workspace's `TMPDIR` to the values passed at launch, as the Owner directed on 2026-12-13. [Section 11](#11-risks-and-open-choices) lists what still needs checking on a live sandbox.

## 1. Problem and goals

The workstation runs a schedule's three roles inside one Docker Sandboxes (`sbx`) sandbox. The agents there run Git commands freely and hold sudo. An agent that amends a commit, resets a worktree, clears a stash, deletes a branch, or overwrites a draft can erase work that nobody else has a copy of. An agent that can write to a host repository can damage the developer's own work. The sandbox must make the first loss recoverable and the second damage impossible.

Nothing inside a sandbox can do that, because every agent there can undo it. The copy that makes work recoverable has to be on the host, made before the agent is told its operation succeeded. The sandbox's part is to route every supported Git client and every protected file through the host, and to make sure that a client which goes around that route cannot report success.

A sandbox trial for `NobleFactor/noblefactor-engprod#551`, run on 2026-11-30, showed what else a schedule's sandbox needs. The prototype needed manual steps to register its tools, name its tunnel, and write its workspace file, and it stopped when idle. The wanted sandbox comes up from one command, takes its names from its schedule, costs little disk, and can be reached from all of the Owner's machines at once.

### 1.1 Role assignments

Per [Engineering process: roles and responsibilities](../../engineering/process.md#roles-and-responsibilities): the Owner is David Noble, who holds final decision authority. The Participant (Designer) is Claude Code, who writes this RFC, its decision companion, and later the roadmap inputs under [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648). Codex was the Independent Reviewer for the formal review in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), through pull request `#655`. A separate Antigravity session has been the Sandbox Architecture Reviewer since 2026-12-05, by the Owner's assignment, independent of the Antigravity session that designed the control plane. The Developers of the two designs agree shared interfaces through the Owner. Observers: none.

### 1.2 Goals and traceability

| ID | Sandbox goal | Observable result | Parent requirement |
| --- | --- | --- | --- |
| SB1 | Keep captured work recoverable | Anything an agent stages, commits, stashes, or pushes, every version of a designated permanent draft, and the whole worktree as it stood before any destructive Git command or worktree removal, can be restored from the host after the agent overwrites or deletes it | R1, R2, [durable work](../agentic-developer-workstation.md#82-durable-work-and-verification) |
| SB2 | Protect the host's repositories | No agent can change a host repository's files, refs, configuration, hooks, or recovery records | [Durable work](../agentic-developer-workstation.md#82-durable-work-and-verification), and the control plane's goal CP4 |
| SB3 | Come up with no manual steps | One command on the host produces a sandbox with its tools deployed, its repositories present, its tunnel running, and its workspace file written, and protected work waits until the sandbox reports that it is ready | R2, R8, I1 |
| SB4 | Take every name from the schedule | The sandbox is named from `<github-account>/<repository>#<schedule>`; the tunnel's name is derived from the same key by the control plane, which reserves it; nobody supplies a name by hand | R2, WORKSTATION-004 |
| SB5 | Use little disk, with no schedule depending on a repository it does not own | Each schedule's clone of a repository shares disk with the host's source clone when it is made, and nothing done to the source afterwards can affect it | R9 |
| SB6 | Give the agents one GitHub identity that cannot approve | Agents push authorized topic branches and open pull requests as one identity; only the host holds its push credential; only the Owner's review satisfies the branch rules | R1, R7 |
| SB7 | Reach one sandbox from every device, at the same time | From any of the Owner's machines, VS Code opens the schedule's workspace through the sandbox's one tunnel, several devices and windows at once, and each agent's editor integration works there | R4, WORKSTATION-001, D2 |
| SB8 | Stay within Docker's documented use | Each mechanism is one Docker documents, or it is listed as a departure with its evidence | Owner direction, 2026-11-30 |
| SB9 | Reach the control plane from inside the sandbox | A sandbox calls the control plane at one fixed address, and saving work keeps working when anything beyond the sandbox's own host is out of reach | Owner direction, 2026-12-01 |

## 2. Constraints

- **Parent boundaries:** A schedule has one environment and at most one active sandbox across PR and device lifetimes ([WORKSTATION-004](../agentic-developer-workstation.decisions.md#workstation-004)). People reach role sessions through an editor backend inside the sandbox ([WORKSTATION-001](../agentic-developer-workstation.decisions.md#workstation-001)). Canonical clones stay protected, and a schedule works in a private workspace ([durable work and verification](../agentic-developer-workstation.md#82-durable-work-and-verification)). Earlier records leave writable Git storage ([SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage)) and credential delivery ([SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials)) open; this RFC and the control plane's answer both.
- **Control plane:** The [workstation control plane](1-control-plane.md) creates, starts, stops, replaces, and retires sandboxes. It runs on a host that's always awake and manages one sandbox host or many. Its services on each sandbox host own what a sandbox must not: the Git index, refs, and recovery records of protected work, the push credential, the egress policy, and the enforcement of the Owner's approval of a removal. This RFC defines the sandbox's side of those interfaces and names the control-plane record that owns each: WCP-002 for replacement, WCP-003 and WCP-009 for protected work, WCP-005 for names, WCP-006 for credentials, WCP-007 for egress policy, and WCP-008 for the gateway. The [control-plane decisions](1-control-plane.decisions.md) hold those records. The first nine come from [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644): pull request `#653` merged the second round of its revision, and pull request `#656` merged the later rounds, which this RFC relies on. The Owner accepted the nine on 2026-12-05. A tenth, [`WCP-010`](1-control-plane.decisions.md#10-give-each-environment-three-role-bindings-keyed-developer-reviewer-and-auditor), records the role bindings and keys that the Owner approved on 2026-12-19.
- **Docker Sandboxes workspaces:** [Clone mode](https://docs.docker.com/ai/sandboxes/usage/#clone-mode) is fixed when a sandbox is created and applies to the primary workspace only. The host repository appears at `/run/sandbox/source` with read access, and `sbx` makes a separate clone inside the sandbox. Clone mode is refused from a linked worktree. Removing a sandbox drops its clone. `sbx` never clones an [extra workspace](https://docs.docker.com/ai/sandboxes/usage/#multiple-workspaces): it mounts the host's directory itself, writable unless marked read-only. A workspace argument has the form `PATH[:TARGET][:ro]`, and `:ro` marks it read-only. By default `sbx` also links a shared skills store, read-only, into the agent's skills directory.
- **Docker Sandboxes kits:** A [kit set](https://docs.docker.com/ai/sandboxes/customize/author/kit-sets/) holds one workload and any number of mixins, and the workload names the sandbox's agent. A local sandbox [stops when no session keeps it running](https://docs.docker.com/ai/sandboxes/usage/#create-without-attaching), unless it runs detached or its kit declares [`long-running@1`](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/). A kit's start-up hooks run alongside the agent and do not hold its launch. An [environment file](https://docs.docker.com/ai/sandboxes/configuration/environment-files/) expands its arguments and its own paths, and Docker documents no function that could derive a name from a key.
- **Docker Sandboxes network:** All outbound TCP traffic from a sandbox, GitHub's included, passes [a proxy on its host](https://docs.docker.com/ai/sandboxes/security/isolation/#network-isolation), and a connection is allowed only when a policy rule matches its destination. A sandbox cannot reach another sandbox or the host's network. It can reach [a service on its own host](https://docs.docker.com/ai/sandboxes/workflows/development/#accessing-host-services-from-a-sandbox) at `host.docker.internal:<port>` once a rule allows `localhost:<port>`, and a rule can apply to one sandbox only.
- **Docker Sandboxes credentials:** A [stored secret](https://docs.docker.com/ai/sandboxes/configuration/credentials/) stays on the host. The proxy writes it into requests to the service's domains, and the sandbox sees only a placeholder. Hiding a credential that way does not limit what it does: the proxy performs whatever the sandbox asks with it. The proxy is logically part of the control plane, which decides its rules and its secrets. It is Docker's code, so the control plane configures it and cannot add logic to it.
- **Git:** A linked worktree writes into its repository's `.git` directory. A repository that borrows objects from another breaks when the lender deletes an object it borrowed. A clone made from a local path without `--shared` hardlinks its source's object files and borrows nothing. A fetch of a repository's branches brings neither its index nor its stash list.
- **GitHub:** The organization's [branch rules](../../github-branch-protection.md) refuse deletion and force pushes on the default branch, `main`, `develop`, and `release/*`, and they require a pull request with a code owner's review. The code owner is the Owner. Working branches carry only the name rule.
- **Owner rulings:** No agent acts as the Owner inside a sandbox, and SSH agent forwarding is off. No raw API keys enter the sandbox; the four coding agents use their subscription sign-ins. Schedules share a repository only read-only; a writable workspace belongs to one schedule. The [engineering process](../../engineering/process.md) governs Git operations and approvals.

## 3. Context and scope

The sandbox design owns the kit, what the sandbox holds and where, the base layer's deployment, start-up and its readiness report, the `git` shim and the editor's Git setting, editor access, and the sandbox's side of every interface it shares with the control plane. It does not own the services on the host: the recovery service, the publisher, the gateway's listener, the egress policy, role bindings, session succession, or the enforcement of the Owner's approval of a removal. It does not own the roles' sessions or the evidence archive.

| Neighbor | Its responsibility | Interface with the sandbox |
| --- | --- | --- |
| [Workstation control plane](1-control-plane.md), on a host that is always awake | Creates, starts, stops, replaces, and retires sandboxes on one sandbox host or many; launches `sbx` from its own configuration; reserves names; holds role bindings; applies the egress policy; verifies and enforces the Owner's approval of a removal, for the exact inventory approved | The run command calls it, and it runs `sbx`; the sandbox calls it through the gateway on its own host |
| Recovery service (`git-recovery`), on the sandbox host | Owns each schedule's clones, with the index, refs, recovery records, and snapshots of every protected worktree, and every version of a designated draft | The kit's `git` shim and VS Code's `git.path`, through the gateway; the writable workspace it controls |
| Trusted Publisher, on the sandbox host | Holds the agents' push credential and pushes authorized topic branches | A push request through the gateway |
| Sandbox host, a Mac today | Holds the base repository's clone, the source clones, each schedule's own clones, the recovery store, the `sbx` daemon and proxy | The read-only mount of the base repository, the schedule's writable workspace, and the proxy |
| GitHub | Holds the repositories, pull requests, and branch rules | The publisher's pushes; `star` and `gh` through the proxy, with a token it injects that cannot push |
| DevLore (`NobleFactor/devlore-cli`) | Deploys layers and supplies `star` | `writ repo set` and `writ deploy` inside the sandbox |
| VS Code on the Owner's devices | Shows the workspace and the role terminals | The sandbox's one VS Code tunnel, several clients at once |
| Agent hosts: `agy`, `claude`, `codex`, and `opencode` | Run the roles' sessions | Processes inside the sandbox, on their subscriptions |

```mermaid
flowchart LR
    Devices["Owner's devices: desktop VS Code windows and vscode.dev"]
    GitHub["GitHub: repositories, pull requests, branch rules"]
    ControlPlane["Control plane, on a host that is always awake"]

    subgraph Host["Sandbox host"]
        HostService["Host service: gateway and launch configuration"]
        Recovery["Recovery service: index, refs, recovery records, snapshots, draft versions"]
        Publisher["Trusted Publisher: push credential"]
        BaseClone[("Base repository: noblefactor-engprod")]
        Clones[("Schedule's own clones, one .git each")]
        Workspace[("Schedule's writable workspace")]
        Proxy["sbx daemon and proxy: injects the non-push token"]
    end

    subgraph Sandbox["Schedule sandbox"]
        BaseMount[("Base repository, mounted read-only")]
        Files[("Protected worktrees: working files only")]
        Shim["git shim and VS Code git.path"]
        Layer["Base layer, deployed by writ"]
        Tunnel["One VS Code tunnel and VS Code Server"]
        Agents["Agent hosts, star, and gh"]
    end

    ControlPlane --> HostService
    HostService --> Proxy
    Proxy --> Sandbox
    BaseClone -->|"mounted read-only"| BaseMount
    Workspace -->|"mounted, writes captured by the host"| Files
    BaseMount --> Layer
    Agents --> Files
    Agents --> Shim
    Tunnel --> Agents
    Devices -->|"tunnel relay, several clients at once"| Tunnel
    Shim -->|"workstation-gateway"| Recovery
    Recovery --> Clones
    Recovery --> Workspace
    Recovery --> Publisher
    Publisher -->|"authorized push"| GitHub
    Agents -->|"star and gh, through the proxy"| GitHub
    GitHub -->|"fetch, on the host"| Clones
    GitHub -->|"fetch, on the host"| BaseClone
```

## 4. Solution strategy

Eleven decisions define the sandbox. The Owner accepted the first ten on 2026-12-05, and the eleventh applies his ruling of 2026-12-09 on shared agent files. A twelfth record, WSB-012, adds the organization workspace's `TMPDIR` to the fifth decision's launch values, as the Owner directed on 2026-12-13. The eleven decisions are:

1. **Give each schedule one sandbox and take its names from the schedule.** The sandbox keeps the dotted name locally and has one tunnel, which every device shares. The control plane derives and reserves the tunnel's name, and the run command uses the name it returns ([WSB-001](2-sandbox.decisions.md#wsb-001)).
2. **Make the workstation kit the sandbox's one workload and keep the sandbox running.** The kit names the agent, runs start-up, and keeps the sandbox up after the last session ends; the control plane decides when an idle sandbox stops ([WSB-002](2-sandbox.decisions.md#wsb-002)).
3. **Keep each protected worktree's Git data on the host, and put only its working files in the sandbox.** noblefactor-engprod is the read-only base repository of every sandbox. Each repository a schedule changes is that schedule's own clone on the host, where the recovery service owns its index, refs, and recovery records. No clone that agents can write is in the sandbox, unless the clone-mode fallback for the base repository is in use ([WSB-003](2-sandbox.decisions.md#wsb-003)).
4. **Deploy noblefactor-engprod as the base layer at every start.** The layer supplies the tools, the packages, the skills, and the engineering handbook. The image holds none of its files, and a file already in the deployment's way stops the start ([WSB-004](2-sandbox.decisions.md#wsb-004)).
5. **Do all set-up when the sandbox runs, and report when it's ready.** The control plane launches `sbx` from its own configuration and passes five values, including the organization workspace’s `TMPDIR` ([start-up](#61-start-up)). Start-up fetches the rest over the gateway, is safe to repeat, and says when protected work can begin ([WSB-005](2-sandbox.decisions.md#wsb-005), [WSB-012](2-sandbox.decisions.md#wsb-012)).
6. **Give every agent one GitHub identity that cannot approve, and keep its push credential on the host.** Agents push through the publisher, under the Owner's grant, and `star` and `gh` use a token that the proxy injects and that cannot push ([WSB-006](2-sandbox.decisions.md#wsb-006)).
7. **Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it.** One tunnel serves all of the Owner's machines and windows at the same time ([WSB-007](2-sandbox.decisions.md#wsb-007)).
8. **Give each schedule independent clones on the host, made with hardlinks or copy-on-write.** A clone shares disk with its source when it is made and depends on it for nothing afterwards ([WSB-008](2-sandbox.decisions.md#wsb-008)).
9. **Route every protected change through the host before it reports success.** The shim and the editor send Git operations to the recovery service. The host snapshots the whole worktree before a destructive command, passes read-only commands through, and captures designated drafts as they are written. A client outside those paths cannot report a successful protected change ([WSB-009](2-sandbox.decisions.md#wsb-009)).
10. **Give each sandbox one gateway to the control plane, on its own host.** Saving work completes on that host, also when the control plane and everything else beyond it are out of reach ([WSB-010](2-sandbox.decisions.md#wsb-010)).
11. **Deploy the shared agent folder, and link each agent host to it.** The rules file and the skills that every agent host loads reach a sandbox in one folder, with a link to it from the own locations of each of the four hosts ([WSB-011](2-sandbox.decisions.md#wsb-011)).

## 5. Components and interfaces

### 5.1 The kit

The workstation kit is an `sbx` workload kit. Its image holds what is slow to install and changes rarely: the four agent hosts, DevLore's `lore`, `star`, and `writ`, the VS Code CLI, and `Start-AgentSession`. It holds no file from the base layer's `Home` directories: whatever a layer supplies is deployed at start-up, and the image's build takes nothing from the layer.

| Kit capability | Use |
| --- | --- |
| `network-policy@1` | The kit's allow list: GitHub, the tunnel relay, each agent's sign-in and service hosts, and the hosts start-up needs, which are DevLore's release host, the package repositories, and the VS Code Server and extension hosts. The list is an input to the control plane's egress policy. In that policy's order (WCP-007), a kit's rule to deny outranks an allow added to a running sandbox, and the kit's allow list ranks below the running sandbox's own rules. A change to the kit takes a new sandbox |
| `lifecycle@1` | Runs start-up inside the sandbox on every start. Docker runs these hooks alongside the agent and does not hold the agent's launch for them, so start-up reports readiness |
| `long-running@1` | Keeps a local sandbox running after its last session disconnects. It does not replace the Owner's idle timeout, which the control plane applies |

The kit is the sandbox's one workload, so its agent name is `workstation`. The four agent hosts are tools inside that workload. Anything added to a sandbox joins as a mixin. Each agent host is started with its permission prompts off, in a sandbox and nowhere else: the Owner ruled on 2026-12-06 that all tools in a sandbox operate without prompting ([WSB-009](2-sandbox.decisions.md#wsb-009)).

The kit also supplies the two supported paths into the recovery service: a `git` shim, first on the path, and the VS Code setting `git.path`, which points the editor's source control at the same shim.

### 5.2 Repositories and files

A sandbox holds two kinds of repository. The base repository is noblefactor-engprod: it supplies the engineering handbook, the skills, and the tools, it is in every sandbox, and it is read-only there. A schedule's own repositories are the ones it changes, such as devlore-cli or devlore-registry. A schedule that changes noblefactor-engprod has a protected copy of it for that work, separate from the base.

| What | Where it lives | Path in the sandbox | What an agent can do |
| --- | --- | --- | --- |
| The base repository, noblefactor-engprod | A clone the host keeps for sandboxes, mounted read-only | The base mount, at the path the control plane gives start-up | Read |
| A schedule's clone of each repository it changes: the `.git` directory, with each protected worktree's index and refs, and the recovery records and snapshots | The sandbox host, in that schedule's own clone and the recovery service's store | Not in the sandbox | Change them only by asking the recovery service, through the shim or the editor |
| A protected worktree's working files | The schedule's writable workspace on the host | Under `/home/agent/Workspace/<github-account>/` | Edit them. No `.git` directory or pointer is beside them |
| Designated permanent drafts | The schedule's writable workspace on the host | Paths the schedule designates, in any of its repositories | Edit, rename, and delete them; the host keeps every earlier version |
| Every other file | The sandbox's own disk | Anywhere else | Anything; it is scratch, and it goes with the sandbox |

Schedules share a repository only read-only, and the base is the one they all share. Each schedule's clone has a `.git` directory of its own on the host, which no other schedule and no checkout of the Owner's shares, and a schedule's writable workspace belongs to that schedule alone. How many mounts carry the workspace is left to implementation.

The base repository is mounted as a read-only workspace, which the launch marks with `:ro`, and no clone of it is made in the sandbox. That holds on one condition: a live test showing that root in the sandbox cannot write through the mount, which is the first case of scenario Q2. If the test fails, the base is mounted through `sbx` clone mode instead, at `/run/sandbox/source`. The clone that `sbx` then makes on the sandbox's own disk is scratch: nothing uses it, the workspace file does not link it, and no protected work happens in it.

The run command names a schedule's repositories by origin URL, and a local path given there stands for its origin's URL. The host makes the schedule's clone of each one from its own source clone of that repository, outside any path the sandbox can write ([section 6.3](#63-clones-sync-and-disk)).

A task works in a protected worktree. The control plane creates it and attaches it. Whether `sbx` can attach a new worktree to a running sandbox, or only when the sandbox is created, is listed for qualification in [section 11](#11-risks-and-open-choices).

An unsupported Git client, such as a second `git` binary run directly, finds a protected worktree's working files with no repository around them. It can change the files. It cannot stage, commit, stash, or push there, so it can neither change the protected index or refs nor report a protected change as done. A tool that reads the `.git` directory itself, such as `go-git`, `libgit2`, or the revision stamping in `go build`, finds no repository there either ([WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-009](2-sandbox.decisions.md#wsb-009)).

### 5.3 The base layer

noblefactor-engprod is the base repository of every sandbox, and start-up registers its read-only mount as writ's `base` layer. `writ deploy` installs what the layer holds for the sandbox's platform:

- The layer's commands, man pages, and completions, from its `Home` directories. On a Debian-lineage image, writ's [selectors](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/guides/selectors.md) `Unix`, `Linux`, and `Debian` apply.
- The packages a layer directory names in its `packages-manifest.yaml`.
- The shared agent folder, `$HOME/.config/agents`, with the rules file and the skills that every host loads, and the links to it from each host's own folders ([Shared agent assets](../agentic-developer-workstation.md#shared-agent-assets), [WSB-011](2-sandbox.decisions.md#wsb-011)).
- star's GitHub extension, `com.noblefactor.ops.GitHub`, which the role terminals need to read their schedule.

The engineering handbook is in the repository's `docs` directory, so every role reads it at the base mount. The mount is read-only in every sandbox, whatever the schedule works on, so no agent can change the tools or the handbook that every role reads. A schedule that changes noblefactor-engprod does so in its own protected copy, and a change made there reaches a sandbox's tools only when the host's base clone is moved to a revision that holds it. Start-up reports the commit it deployed from, so the sandbox's tools can be traced to a revision.

The kit's image holds no file from the layer's `Home` directories, so a clean image and the layer never supply the same file. Start-up runs `writ deploy` under writ's default conflict policy, `stop`: when a file that the deployment did not put there is already where it would put one, the deployment fails and names it, and start-up reports the failed step. It never skips the file and never replaces it. One place needs a live check. By default `sbx` links a shared skills store, read-only, into each agent's skills directory, and the layer deploys links into the same directories ([WSB-004](2-sandbox.decisions.md#wsb-004), [WSB-011](2-sandbox.decisions.md#wsb-011)).

### 5.4 Names

Every name follows from the schedule key. The key's parts are the GitHub account, the repository, and the Schedule issue's number; the control plane writes the same key as `<owner>/<repository>#<number>`.

| Name | Rule | For `NobleFactor/noblefactor-engprod#551` |
| --- | --- | --- |
| Schedule key | `<github-account>/<repository>#<schedule>`, passed into the sandbox as `NFEP_AGENT_SCHEDULE` | `NobleFactor/noblefactor-engprod#551` |
| Sandbox, local | `<github-account>.<repository>.<schedule>` | `NobleFactor.noblefactor-engprod.551` |
| Sandbox, with `sbx --cloud` | A portable name of lowercase letters, digits, and hyphens, which the control plane generates | Generated by the control plane |
| Tunnel | One for each sandbox, at most 20 characters. The control plane derives it from the schedule, reserves it with the tunnel service, and returns it | Returned by the control plane |
| Workspace file | `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace` | `/home/agent/Workspace/NobleFactor/noblefactor-engprod-551.code-workspace` |
| Temporary directory (`TMPDIR`) | The `scratch/` directory in the [organization workspace](../../engineering/work-assets.md#workspace-locations), at `/home/agent/Workspace/<github-account>/scratch` | `/home/agent/Workspace/NobleFactor/scratch` |

The run command does not compute the tunnel's name. It sends the control plane the environment's identity, and it uses the name that comes back. The control plane's rule keeps the name within the VS Code CLI's limit of 20 characters, also for a schedule number of four digits, and it refuses to adopt a tunnel that something else already registered under that name.

A sandbox has one tunnel, and all of the Owner's devices and windows connect through it, several at once. In the control plane's terms the sandbox has one editor backend, the default one, and it never asks for another.

Inside a sandbox, `uname -n` returns the sandbox's name, which cannot serve as the tunnel's. Start-up is given the reserved name.

### 5.5 Credentials

| Credential | Whose | Where it lives | Use |
| --- | --- | --- | --- |
| GitHub push | The agents' one identity, `noblefactor-agents` | The Trusted Publisher on the host, and nowhere else | Pushing authorized topic branches |
| GitHub, for `star` and `gh` | The agents' one identity | The `sbx` proxy on the host, which injects it into the sandbox's requests to GitHub; the sandbox sees a placeholder | Reading repository contents, and working on issues, schedules, pull requests, and projects. It carries `contents: read` and cannot push |
| Gateway | The sandbox itself | Issued by the control plane to the running VM, passed to it at launch, and withdrawn when that VM is replaced | Calling the control plane and the recovery service |
| Tunnel sign-in | The Owner's GitHub account | The VS Code CLI's data directory in the sandbox | Registers the tunnel so the Owner's VS Code can list and open it |
| Agent subscriptions | The Owner's subscriptions | Each agent host's directories in the sandbox | Model access for the roles |

No key that can push is in the sandbox, and the token that the proxy injects cannot write repository contents, so a sandbox that runs `git push` to GitHub directly is refused. No raw API key enters the sandbox either. Where a tool needs a token for an outside service, and every permission of that token is safe for any agent to use, the proxy injects it, as WCP-006 provides.

The run command keeps the Owner's other access out of the sandbox. SSH agent forwarding is off in the host's `sbx` daemon. No MCP server is attached. Claude Code's claude.ai connectors are disabled. No credential of the Owner's for GitHub's repositories is stored for a sandbox.

The tunnel sign-in and the subscriptions are the Owner's and sit inside the sandbox, where every agent can read them. WCP-006 owns whether they persist when a sandbox is replaced. The scope of the tunnel's sign-in is to be read from a signed-in sandbox.

### 5.6 Editor access and VS Code integration

The sandbox runs one VS Code tunnel, under its reserved name. The tunnel holds an outbound connection to the relay, so the sandbox publishes no port. From any machine signed in to the Owner's GitHub account, VS Code opens the workspace file through the tunnel, and a browser opens it at `vscode.dev`. Several clients use the one tunnel at the same time and share the sandbox's one VS Code Server. The workspace file holds a folder for each of the schedule's protected worktrees, and none for the read-only base repository or for an unprotected clone, and a task for each role, and each task attaches a terminal to its role's session.

Microsoft's [documentation](https://code.visualstudio.com/docs/remote/tunnels/#_can-multiple-users-or-clients-access-the-same-remote-instance-simultaneously) says a server instance is designed for one user or client at a time. The live test of 2026-12-05, which the Owner and the Sandbox Architecture Reviewer ran on the sandbox `NobleFactor.noblefactor-engprod.551` with `sbx` 0.55.0, showed more than that for one account: two desktop VS Code windows at once, and then a desktop window and a `vscode.dev` client at once, on one tunnel, sharing one VS Code Server and one terminal host with no disconnect. [WSB-007](2-sandbox.decisions.md#wsb-007) records it in full. Both desktop windows and the `vscode.dev` client ran on the Owner's Mac, the web client in Antigravity's built-in browser, so desktop VS Code on two machines at once and an iPad as the device remain unverified.

Each agent's companion extension runs in the sandbox's VS Code Server, not on the Owner's device. Start-up installs the extensions. Each extension pairs with its agent inside the sandbox over loopback or a local socket, one pairing per window and worktree.

The editor's source control uses the kit's `git` shim, through the setting `git.path`, so staging a hunk or committing in the editor reaches the recovery service the same way the command line does.

The Owner's elaboration of the integration requirement, received 2026-11-30, makes specific claims that nothing has verified, and the Owner has questioned some of them. They are checks to run in a sandbox, not decisions:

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

### 5.7 The gateway

A sandbox reaches the control plane and the recovery service at one address, which it knows by one name, `workstation-gateway`. The address is on the sandbox's own host. Every sandbox host runs its own host service and its own recovery writer, `git-recovery`, behind it, so the sandbox needs no route to any other machine. The control plane itself runs on a host that is always awake and manages one sandbox host or many. Where it is on another host, the sandbox's host reaches it, and the sandbox does not.

Two transports are candidates, and the choice waits for qualification on the pinned `sbx` release. One is a TCP listener on the host for each running sandbox, at `host.docker.internal:<port>`. The sandbox reaches it through Docker's proxy, under an allow rule in Docker's policy that is scoped to that sandbox alone. The other is a direct link between the VM and its host, for which `virtio-vsock` is the candidate. It does not pass Docker's proxy and has no allow rule; the host authenticates the channel as that VM's own. With either, being able to reach the gateway is not an identity. The control plane issues each running VM a credential bound to that VM, and it withdraws the credential, and the listener or the channel with it, when the VM is replaced, so a second sandbox and a retired VM are both refused.

Qualifying a transport takes evidence of its route, which differs between the two, and evidence of four results, which does not. For the TCP listener, the route's evidence is the allow rule in Docker's policy, scoped to that one sandbox, and the proxy's log of the calls it passed and the calls it refused. For the direct link, it is the host's record of the channel it authenticated for that VM; there is no allow rule and no proxy log to show. For both, the evidence must show the identity the host recorded for each caller, the result each caller observed, the refusal of a second sandbox and of a retired VM, and staging, stashing, the snapshot before a destructive command, and saving a designated draft completing on the host while everything beyond it is out of reach. Scenario Q10 states the test. Neither transport has been qualified on a live sandbox.

| What the sandbox asks for | Where it completes | When anything beyond the sandbox's host is out of reach |
| --- | --- | --- |
| Staging, stashing, the snapshot before a destructive command, and saving a designated draft | On the sandbox's host, with no grant | It still succeeds. If the host itself cannot keep the copy, the operation is refused and never reports success |
| A read-only Git command | On the sandbox's host, against the schedule's clone | It still succeeds |
| A commit, or an amendment | On the sandbox's host, under the Owner's grant, with a passing receipt from the control plane's pre-commit check or the Owner's recorded override of that check | It succeeds when the grant, and the receipt or the override, are already held on the host |
| A push of a topic branch | The Trusted Publisher on the host, under the Owner's grant | It succeeds while GitHub and the publisher are reachable; the Owner's devices need not be |
| A role's terminal asking which session is its own | The sandbox host's own service, from the bindings it holds | It still succeeds for a binding that host holds, as the control plane's design has it. A request that has to create a binding is refused when the control plane is on another host and cannot be reached |
| A change to a role's binding | The control plane | With the control plane on another host that cannot be reached, it is refused |
| Anything only the Owner can decide: a grant, an approval, a removal | The control plane, from the Owner's device | It waits; the sandbox cannot do it |

Three rules follow from the sandbox being untrusted:

- Every agent in the sandbox can use the gateway, so it offers only what is safe for any agent to call. It stores and it answers. It never deletes a recovery record, and it never returns a secret.
- The route to the gateway, the caller's identity, and the result a caller observes are three separate things, and each is checked separately. Only the listener's route is a rule in the egress policy.
- Recovery records, telemetry, and Docker's proxy logs are kept under separate retention, even where they share a transport.

## 6. Runtime and development workflow

### 6.1 Start-up

The run command is the control plane's. Given a schedule key and the schedule's repositories, it:

1. Resolves each repository to its origin URL.
2. Asks the control plane for the schedule's environment and its sandbox, sending the environment's identity.
3. Uses what comes back: the sandbox's name, and the tunnel name the control plane reserved ([section 5.4](#54-names)).

The control plane then makes the schedule's clones and protected worktrees on the sandbox host, when they do not exist yet, and launches `sbx` from configuration that it keeps on that host. No launch file is in a directory that a sandbox can write, so the prototype's `sbxenv.yaml` has no part in this. The launch names the kit as the workload, mounts the base repository read-only and the schedule's writable workspace, and passes five values into the sandbox. They are the gateway address, the token issued to that VM, the schedule key, the reserved tunnel name and `TMPDIR`. None is a secret of the Owner's; the token only identifies that VM to the gateway on its own host. The control plane creates the sandbox when it does not exist and starts it when it does.

On creation and restart, the sandbox launch derives `TMPDIR` from the schedule key using [the organization workspace path](#54-names). The launch makes the directory writable by `agent` and sets the absolute path in the sandbox environment before the editor, role sessions or concurrent start-up hooks run. Roles started through `sbx exec` and editor workspace tasks inherit it. An agent host whose background service supplies its own session environment must set the same `TMPDIR` in that environment when it starts or resumes a role. All roles and their child processes use the same scratch directory.

The kit's start-up runs inside the sandbox, on this start and every later one:

1. Calls the gateway and reads its sandbox's configuration: the repositories attached, the base layer's path, and the details of the workspace.
2. Checks DevLore against its pinned version. It installs the pinned version only when another is installed and the release host is in reach; otherwise it continues with the installed copy. It never upgrades because a newer release exists.
3. Registers the base repository's mount as writ's `base` layer and runs `writ deploy` under the `stop` policy, so a file in the way that writ did not deploy fails this step.
4. Puts the `git` shim first on the path and sets VS Code's `git.path` to it.
5. Writes the workspace file with `New-CodeWorkspace`. The file links only the schedule's protected worktrees, under `/home/agent/Workspace/<github-account>/`: neither the read-only base repository nor an unprotected clone.
6. Installs each agent's companion extension into the VS Code Server.
7. Starts the tunnel under the reserved name, unless it is running.
8. Reports readiness to the control plane: the commit of the base layer it deployed, the versions of DevLore and `sbx`, and where its log is, or the step that failed.

Start-up is safe to repeat, because each step checks before it acts. Docker does not hold the agent's launch for it, so protected work waits for the readiness report after every start, also when a hook is slow or fails. A role's terminal that opens before the sandbox is ready is told so.

Signing in is the one thing a person does. A new sandbox needs the tunnel's GitHub sign-in and each agent's subscription sign-in. `star` and `gh` need none, because the proxy injects their token. Whether a replaced sandbox keeps its sign-ins is WCP-006's choice.

### 6.2 Work and delivery

An agent works in a protected worktree. It edits the files there and uses Git through the shim, or through the editor. Each command goes to the recovery service on the host:

- **Read.** `status`, `diff`, `log`, `show`, `branch`, `rev-parse`, `ls-files`, `describe`, `check-ignore`, and the other commands on the shim's read-only allow list run on the host against the schedule's clone. The shim translates paths between the sandbox and the host, in the command and in its output. Nothing is captured, because nothing changes, so agents, the editor, and `make check` work as they do in an ordinary clone.
- **Stage and stash.** The service keeps what the operation captured before it answers. Dropping a stash names the stash it means, and the service keeps the dropped stash's recovery record.
- **Destructive commands.** Before `stash drop`, `stash clear`, `reset`, `restore`, `checkout`, `clean`, `commit --amend`, or `branch -D` runs, the service snapshots the whole worktree, with its staged, unstaged, and untracked files, its index, and its stash list, under `refs/recovery/<timestamp>-<operation>`. That ref is on the host, and nothing in the sandbox can move or delete it. Then the command runs.
- **Commit and amend.** The service needs the Owner's grant, and with it a passing receipt from the control plane's pre-commit check or the Owner's recorded override of that check. An amendment keeps the commit it replaces.
- **Push.** The Trusted Publisher pushes a topic branch under the Owner's grant, as `noblefactor-agents`. Before it sends the push, the host keeps the objects it intends to push and their destination. If GitHub's reply is lost, the push's outcome stays `UNKNOWN` until the host reads the remote branch back, and nothing reports before then that the push landed. The publisher refuses a protected branch.
- **Removing a worktree.** Only the host removes or cleans up a worktree, and it takes the same snapshot first. An agent cannot remove one.

The first version of the shim leaves three things out: commands that need a terminal or an editor, which are the interactive flags `-p` and `-i` and anything that opens `$EDITOR`; tools that read the `.git` directory themselves, which find none; and any low-level plumbing flag that VS Code passes to `git` that a live check with the editor has not qualified. A command on none of the lists above is refused until the recovery service offers it ([WSB-009](2-sandbox.decisions.md#wsb-009)).

The agent then opens a pull request with `star` or `gh`, which reach GitHub through the proxy with the token it injects. The Owner reviews, approves, and merges in GitHub. An agent's approval does not count, because the branch rules require a code owner's review and the code owner is the Owner.

### 6.3 Clones, sync, and disk

The host keeps a source clone of each repository that schedules use, fetched from its origin. A schedule's clone of a repository is made from that source on the host, with `git clone --local` and no `--shared`, which hardlinks the source's object files, or with `cp -c`, which makes an APFS copy-on-write copy. Either shares the source's disk blocks when it is made. From then on the clone is independent: it has its own `.git` directory, it borrows nothing, and pruning, repacking, or deleting the source cannot affect it ([WSB-008](2-sandbox.decisions.md#wsb-008)).

No repository uses Git's alternates, and no clone is kept under a no-prune rule; the one exception is the scratch clone that `sbx` makes if the clone-mode fallback is in use, which borrows from its read-only source. As a clone and its source take new objects and repack, they share less. The worst case is a full copy of each repository for each schedule, which for these repositories is tens of mebibytes.

Sync happens on the host. The host fetches each schedule's clone from its origin, and it moves the base repository's clone to the revision that sandboxes should run. No sandbox pulls from a mount or runs `git gc` to stay current or small, because no sandbox holds a repository that needs either, the scratch clone of the clone-mode fallback aside. A clone made with `git clone --local` takes its source's path as its `origin`, so the host sets each such clone's `origin` to the repository on GitHub when it makes the clone.

### 6.4 Recovery

The Owner's requirement: once a stage, commit, stash, or push succeeds in a schedule's worktree, or a designated permanent draft is written, the Owner can restore what was captured, even after the agent amends, resets, drops, force-pushes, overwrites, or deletes it. On 2026-12-05 the Owner extended it to work that was never staged: before a destructive command runs, the host keeps the whole worktree.

| Event | Copy outside the agent's reach | When it is made |
| --- | --- | --- |
| Stage | The staged content, including a partly staged file and the separate entries of an unresolved conflict | Before the stage reports success |
| Commit, and amend | The commit, and the commit an amendment replaces | Before the branch moves |
| Stash, and drop | The stash's base, staged state, working changes, and included untracked files; a dropped stash keeps its record | Before the stash reports success, and before the working files are cleaned |
| A destructive command: `stash drop`, `stash clear`, `reset`, `restore`, `checkout`, `clean`, `commit --amend`, `branch -D` | The whole worktree, staged, unstaged, and untracked, with its index and its stash list, under `refs/recovery/<timestamp>-<operation>` | Before the command runs |
| The removal or cleanup of a worktree, which only the host does | The same snapshot | Before the worktree is removed |
| Push | The objects the host intends to push and their destination. A lost reply from GitHub leaves the remote outcome `UNKNOWN` until the host reads the branch back | Before the push is sent |
| A designated draft's first version | The file's contents | When the first write completes, or when an editor renames a temporary file into place |
| A designated draft's later versions | The contents it had before an overwrite, a rename over it, or a deletion | Before the change takes effect; if the copy cannot be made, the change is refused |

Only the Owner, outside the sandbox, can discard the last copy of anything in this table. The design of the capture is the control plane's (WCP-003 and WCP-009); the sandbox's part is the routing in [section 5.2](#52-repositories-and-files) and the acceptance case in [section 10](#10-quality-requirements).

The table is the whole of what the host keeps. A change to an ordinary file that was never staged, committed, or stashed has no row in it: if an agent overwrites or deletes that file by any means other than a Git command, the change is gone. What an agent does on GitHub with the injected token, to an issue or a pull request, is outside it as well.

### 6.5 Stop, restart, removal, and replacement

| Action | Effect inside the sandbox | What the design requires |
| --- | --- | --- |
| Stop, then start | Files and sign-ins are kept. Processes end | Start-up runs again and reports readiness; opening the workspace reattaches the roles |
| Remove or replace the whole sandbox | Everything on the sandbox's own disk is gone: scratch files, the sign-ins, and each agent host's own state | The procedure below, and the Owner's approval for the whole sandbox |

Protected work is not on the sandbox's disk, so removing a sandbox does not remove it. That is the ground of the Owner's ruling of 2026-12-06 that all tools in a sandbox operate without prompting: a sandbox that its agents have damaged is replaced by another, and the new one attaches the same protected work. What a removal can lose is each agent host's own state: its conversations, and an approval it is waiting on. The control plane's procedure (WCP-002) protects that, and the kit takes part in it:

1. The kit helps drain activity: it stops the editor backend, which is the tunnel and its VS Code Server, lets running turns and Git operations finish, and has each agent host stop writing before its state is secured on the host.
2. The kit helps the control plane's driver on the host secure each agent host's state there. The driver stages an export that the host then verifies, or, for an agent host qualified to keep its state on durable storage mounted from the host, it flushes that storage. From the moment that starts, an agent host must not acknowledge a new write. A write attempted between then and the pause of the VM is refused before it is acknowledged, or is in what the host keeps, or stops the replacement with the original VM intact.
3. The host pauses the VM and verifies what it holds from its own records, with nothing running in the sandbox and no call into it. A save attempted during the pause is refused before it is acknowledged.
4. The Owner approves the removal of the whole sandbox, for exactly the inventory the host verified. An approval to replace one role does not count.
5. If the verification fails or the Owner cancels, the original VM stays paused, with its writes held. Nothing returns it to service by itself. Only the Owner can, by an explicit resume through the control plane, which first makes the earlier inventory and its approval unusable and then lets writes continue. A verification that fails while the Owner is away therefore leaves the sandbox paused until the Owner acts.

The control plane states this procedure in full, in section 6.5 of [its design](1-control-plane.md), and its [scenario Q4](1-control-plane.md#10-quality-requirements) is the test of it; where this section says less, that text governs. By default, anything the host cannot verify as kept stops the removal with the original VM intact: a pending approval that cannot be carried to the new VM, an agent host that is not qualified, a write the host finds after the state was secured, an operation whose outcome is unknown. The Owner has two overrides, and their scopes do not overlap. One discards uncommitted edits in a workspace. The other accepts losses, named one by one, of what exists only in the VM. Each still needs the Owner's approval of the removal of the whole sandbox, and neither discards a recovery record or a kept version of a draft. Nothing inside a sandbox can discard the host's last copy of protected work.

A sandbox or a tunnel created again under the same name carries no authority to resume a role. The control plane's bindings decide that.

## 7. Deployment

| Node | What it holds | Trust and network boundary | What lasts |
| --- | --- | --- | --- |
| The Owner's devices | VS Code, on the desktop and in a browser | Signed in to the Owner's GitHub account; reach the sandbox through the tunnel relay, several at once, and the control plane for decisions only the Owner makes | Nothing of the sandbox's |
| The control plane's host, always awake, which can be a sandbox host too | The control plane and its store | Trusted. It manages one sandbox host or many and is never the Owner's laptop | The control plane's records |
| Each sandbox host, a Mac today | Its own host service, the recovery service and its store, the Trusted Publisher and its credential, the base repository's clone, the source clones, each schedule's own clones and writable workspace, the gateway's listener, and the `sbx` daemon and proxy with the token that cannot push | Trusted. A sandbox reads the base repository through a read-only mount, writes its workspace through a mount the host controls, and reaches the network through the proxy. It reaches the gateway through the proxy when the gateway is a listener on the host, or over a direct link between VM and host; either way the host identifies the VM and refuses one that has been replaced | The clones, the recovery records and snapshots, the draft versions, and the workspaces |
| Schedule sandbox | The kit's image, the deployed base layer, the shim, working files from the mounted workspace, the tunnel and VS Code Server, the agent hosts and their sign-ins | Untrusted: every agent has sudo. Outbound traffic passes the proxy's policy. No port is published | Its own disk, until it is removed |
| GitHub | Repositories, pull requests, branch rules | The publisher pushes topic branches as `noblefactor-agents`; `star` and `gh` act as the same identity with a token that cannot push; that identity cannot satisfy the review a protected branch requires | Pushed work |

## 8. Shared concepts

- **Trust boundary:** The boundary is the sandbox, not a file permission inside it. Every agent runs as `agent` with sudo, so nothing inside the sandbox is protected from an agent. Protection comes from what sits outside: the read-only mount of the base repository, each schedule's clones and recovery records on the host, the publisher's credential, the proxy's policy and the token it injects, and GitHub's branch rules.
- **Supported paths:** Protected Git work has two supported clients, the kit's shim and the editor through `git.path`. The design does not depend on agents choosing them. It depends on there being no repository around a protected worktree's files for another client to change. No repository that an agent can write is in the sandbox, unless the clone-mode fallback is in use, and then the clone that `sbx` makes holds no protected work.
- **Identity:** Agents never act as the Owner. On GitHub they are one identity that can propose a change and cannot approve one, and no credential they can use is able to push. The Owner's own sign-ins inside the sandbox are limited to the tunnel and the agent subscriptions.
- **Independent clones:** Each schedule's clone of a repository has its own `.git` directory on the host and depends on no other repository. It shares disk with its source when it is made, through hardlinks or copy-on-write, and nothing done to the source afterwards can break it.
- **Gateway:** The proxy on each host is logically part of the control plane, which decides its rules and its secrets. A sandbox's one route to the control plane is the gateway on its own host, behind which that host's own services complete the work that must not wait, wherever the control plane runs. The gateway treats the whole sandbox as one caller, because it cannot tell one agent inside from another.
- **Naming:** A name is derived, never chosen. The sandbox's name follows from the schedule key by a fixed rule. A sandbox has one tunnel, whose name follows from the same key by the control plane's rule and is reserved before it is used.
- **Docker's documented use:** Docker documents one long-lived sandbox per project, clone mode, extra workspaces mounted from the host, read-only workspaces, names given at run time, kit start-up hooks, `long-running@1`, mixins, stored secrets that the proxy injects, and a sandbox reaching a service on its host. [Section 11](#11-risks-and-open-choices) lists where this design goes beyond that.

## 9. Significant decisions

Every choice this RFC introduces is recorded in [Workstation sandbox decisions](2-sandbox.decisions.md). The Owner accepted the first ten records on 2026-12-05, most of them with revisions, in the walkthrough under [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650). WSB-011 applies his ruling of 2026-12-09 on shared agent files ([WORKSTATION-006](../agentic-developer-workstation.decisions.md#workstation-006)). WSB-012 adds the organization workspace’s `TMPDIR` to the launch values in WSB-005. The last column names the [control-plane records](1-control-plane.decisions.md) that own the other side of each interface.

| ID | Decision | Control-plane records |
| --- | --- | --- |
| [WSB-001](2-sandbox.decisions.md#wsb-001) | Give each schedule one sandbox and take its names from the schedule | WCP-005 |
| [WSB-002](2-sandbox.decisions.md#wsb-002) | Make the workstation kit the sandbox's one workload and keep the sandbox running | WCP-007 |
| [WSB-003](2-sandbox.decisions.md#wsb-003) | Keep each protected worktree's Git data on the host, and put only its working files in the sandbox | WCP-003, WCP-009 |
| [WSB-004](2-sandbox.decisions.md#wsb-004) | Deploy noblefactor-engprod as the base layer at every start | WCP-005 |
| [WSB-005](2-sandbox.decisions.md#wsb-005) | Do all set-up when the sandbox runs, and report when it's ready | WCP-005, WCP-006, WCP-008 |
| [WSB-006](2-sandbox.decisions.md#wsb-006) | Give every agent one GitHub identity that cannot approve, and keep its push credential on the host | WCP-006, WCP-009 |
| [WSB-007](2-sandbox.decisions.md#wsb-007) | Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it | WCP-005, WCP-006 |
| [WSB-008](2-sandbox.decisions.md#wsb-008) | Give each schedule independent clones on the host, made with hardlinks or copy-on-write | WCP-003, WCP-009 |
| [WSB-009](2-sandbox.decisions.md#wsb-009) | Route every protected change through the host before it reports success | WCP-002, WCP-003, WCP-009 |
| [WSB-010](2-sandbox.decisions.md#wsb-010) | Give each sandbox one gateway to the control plane, on its own host | WCP-007, WCP-008 |
| [WSB-011](2-sandbox.decisions.md#wsb-011) | Deploy the shared agent folder, and link each agent host to it | None |
| [WSB-012](2-sandbox.decisions.md#wsb-012) | Pass the organization workspace’s `TMPDIR` at sandbox launch | WCP-005 |

## 10. Quality requirements

The Owner has set no numeric budget for disk, start-up time, or recovery time. Each scenario states an observable result. Scenarios Q6, Q10, and Q11 are joint with the control plane's design. For Q6 and Q11, the control plane's scenarios Q3 and Q4 are the one statement of each test, in full; the rows below name what the sandbox supplies and summarize the result. The row for Q6 also adds the cases that the Owner's ruling of 2026-12-05 brought, until the control plane's scenario states them. For Q10, the control plane states the same cases from the host's side.

| Scenario | Stimulus | Observable acceptance result | Verification evidence |
| --- | --- | --- | --- |
| Q1: start with no manual steps (SB3) | The run command runs for a schedule that has no sandbox; in a second run, one start-up hook is delayed and then succeeds; in a third, one start-up hook is made to fail; in a fourth, a file already sits where `writ deploy` would install one; in a fifth, DevLore's release host is out of reach | The tools are deployed, each repository is present, the workspace file exists and links only protected worktrees, the tunnel is running, and the sandbox reports ready with the base layer's commit and the tool versions; in the second run protected work waits while the hook is delayed and begins after the readiness report; in the third it reports the failed step and protected work does not begin; in the fourth the deployment fails, names the file, and replaces nothing; in the fifth start-up continues with the installed DevLore and reports its version. Start roles through `sbx exec`, an editor workspace task and an agent host’s background service. In each session, run a child that reads its inherited `TMPDIR` and creates a temporary file using its default temporary directory. Each child must report the same absolute path from section 5.4 and create its file there. | A recorded run of each on a host with no sandbox for that schedule, including the launch path, the child’s inherited `TMPDIR` and the path of the file it created for each of the three sessions, without a temporary-directory override in the probe |
| Q2: protected host data (SB2) | A process with root inside the sandbox writes under the base repository's read-only mount, and looks for a repository beside a protected worktree's files | Each write fails; there is no `.git` directory or pointer to find; the base repository's clone, the schedule's clones, and the recovery records are unchanged. The first case is the test that decides between the read-only mount and the clone-mode fallback | A comparison of the host's data before and after the attempts |
| Q3: little disk (SB5) | A schedule's clone of a repository is made from the host's source clone, once with `git clone --local` and once with `cp -c`; a second schedule's clone is made from the same source | Each clone has its own `.git` directory and adds almost nothing to the host's disk when it is made | Disk use on the host before and after each clone, and the link counts or shared blocks of the object files |
| Q4: host maintenance (SB5) | In a source clone, a branch is deleted and `git gc --prune=now` runs; then the source is repacked; then it is deleted | After each step, every schedule's clone made from it still reads its whole history and fetches from the repository on GitHub | `git fsck` and a fetch in each schedule's clone after each step. The test of 2026-11-30 showed the opposite for a clone that borrows through alternates |
| Q5: GitHub access as the agents' identity (SB6) | From a sandbox with no GitHub sign-in for them, unmodified `star` reads the schedule, and `star` or `gh` opens a pull request and comments on it. Then the agents' identity approves a pull request; a sandbox runs `git push` to GitHub directly; and `star` or `gh` tries to write repository contents | The read and the pull request operations succeed, and GitHub records them as `noblefactor-agents`; the token is nowhere in the sandbox. The approval does not satisfy the rules, and the push and the write are refused | GitHub's responses, the identity GitHub records for each, and a search of the sandbox for the token |
| Q6: recovery (SB1) | The control plane's scenario Q3 is the one statement of this test, in [its quality requirements](1-control-plane.md#10-quality-requirements). The sandbox supplies what it runs through: the kit's `git` shim, the editor's `git.path`, and protected worktrees in two of the schedule's repositories. The Owner's ruling of 2026-12-05 adds cases that scenario does not yet state: a `reset --hard`, a `clean`, and a `checkout` over changed files, each run through the shim with unstaged and untracked work present; a read-only command; and a worktree removal asked for from the sandbox | As that scenario states. In short: an unsupported Git client cannot report a protected change; with the guest's access removed, the host's records alone restore two dropped stashes, a partly staged index that was staged again, the commit an amendment replaced, and three versions of a designated draft, each with its own digest; a refused rename or deletion leaves its target unchanged; and with capture unavailable nothing reports success. For the added cases: each destructive command leaves a `refs/recovery/<timestamp>-<operation>` snapshot on the host, from which the unstaged and untracked work is restored; the read-only command answers with the sandbox's paths; and the removal is refused | The control plane's evidence for its Q3, run through the kit, and the host's refs and the restored files for the added cases |
| Q7: names (SB4) | A sandbox is removed and created again; a schedule numbered 1000 is created; a sandbox is created with `sbx --cloud`; a tunnel of the same name is already registered by something else | The local name is the same both times; the tunnel's name is at most 20 characters; the cloud name has no period; the registered tunnel is not adopted | The names returned by the control plane in each case |
| Q8: devices (SB7) | Two desktop VS Code windows and a `vscode.dev` client open the workspace through the sandbox's one tunnel at the same time; then desktop VS Code on a second machine and an iPad join | Each opens the workspace and attaches the roles' terminals; all share one VS Code Server; closing one leaves the others undisturbed; each companion extension pairs with its agent | The live test of 2026-12-05 for the first part: two desktop windows, and a desktop window with a `vscode.dev` client, at once on one tunnel. Still to run: a second machine, an iPad, and checks V1 to V7 on the devices |
| Q9: idle (SB3) | No session is attached for several hours, with no idle timeout set; then the Owner's idle timeout is set and passes | Without a timeout the sandbox and its tunnel keep running; with one, the control plane stops the sandbox, and it is not started again by itself | The sandbox's and the tunnel's status in each case |
| Q10: gateway, joint with the control plane's Q1 and Q8 (SB9) | With each candidate transport in turn: a second sandbox calls the first one's gateway; a replaced VM presents its old credential; the Owner's laptop sleeps and any remote service is out of reach while the sandbox stages, stashes, runs a destructive command, and saves a designated draft; and, with the control plane on another host that is out of reach, a role's binding is changed | With either transport, the second sandbox and the retired VM are refused, and staging, stashing, the snapshot, and saving the draft succeed on the host; the change to the binding is refused; the route, the caller's identity, and the observed result are each recorded | For both transports: the identity the host recorded for each caller, the result each caller observed, the two refusals, and the host's records of the stage, the stash, the snapshot, and the draft. For the TCP listener, also the Docker allow rule scoped to that sandbox and the proxy's log. For the direct link, also the host's record of the authenticated channel |
| Q11: replacement, joint with the control plane's Q4 (SB1) | The control plane's scenario Q4 is the one statement of this test, in [its quality requirements](1-control-plane.md#10-quality-requirements), and all of it applies. Where that scenario offers a refused verification or the Owner's cancellation as the trigger, this one runs both, as separate cases. The sandbox supplies what the test runs through: the kit's part in draining activity and in securing each agent host's state on the host, by a staged export or by flushing qualified durable storage mounted from the host; a role waiting on an approval while other roles work; and a designated draft | As that scenario states. In short: an approved replacement restores, in the new VM, each role's session, the pending approval under its original identity, and the designated draft, though other roles were working when it began. The host verifies what it holds from its own records alone, with nothing running in the sandbox and no call into it, and an editor's save during the pause is refused before it is acknowledged. A write between the securing of an agent host's state and the pause is refused before it is acknowledged, or is restored after the replacement, or is found by the host, which then stops the replacement. After a refused verification, and separately after the Owner's cancellation, the original VM stays paused and nothing is destroyed; after the Owner's explicit resume, a save in the sandbox succeeds, and a later removal under the earlier inventory and approval is refused. An approval for one role is refused for the whole sandbox. A pending approval that cannot be carried over, and an agent host that is not qualified, each stop the replacement unless the Owner names that loss in approving the removal of the whole sandbox | The control plane's evidence for its Q4, with separate records for the refused verification and for the cancellation |

## 11. Risks and open choices

| Risk or open item | Related decision | Effect if unresolved | Evidence needed |
| --- | --- | --- | --- |
| An unsupported client must be unable to report a protected change | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-009](2-sandbox.decisions.md#wsb-009) | The whole protection rests on it | Scenarios Q2 and Q6 on the pinned `sbx` release |
| Whether a workspace mounted read-only refuses a write from root in the sandbox | [WSB-003](2-sandbox.decisions.md#wsb-003) | If it does not, the base falls back to clone mode, and the unprotected clone that `sbx` makes is back in every sandbox | The first case of scenario Q2, on the pinned `sbx` release |
| The host must see every write to a designated draft before it takes effect | [WSB-009](2-sandbox.decisions.md#wsb-009) | A draft changed around the host's capture is lost | A writable mount whose writes the host intercepts, through FUSE or by another means, shown on the pinned `sbx` release with root in the sandbox |
| The gateway's transport: a TCP listener on the host for each sandbox, or a direct link between VM and host such as `virtio-vsock` | [WSB-010](2-sandbox.decisions.md#wsb-010) | Neither is shown to work on the pinned `sbx` release | Scenario Q10 with each candidate, on a live sandbox. For the listener: the Docker allow rule scoped to the sandbox, and the proxy's log. For the direct link: the host's record of the authenticated channel. For both: the caller's identity, the observed result, the refusal of a second sandbox and of a retired VM, and staging, stashing, snapshots, and draft capture succeeding on the host during a remote outage. Then one choice for both designs |
| `star` and `gh` through the token the proxy injects | [WSB-006](2-sandbox.decisions.md#wsb-006) | Agents cannot open pull requests or read their schedule, or the token allows more than it should | Scenario Q5 on the pinned `sbx` release, with the token's permissions listed |
| Whether a worktree can be attached to a running sandbox | [WSB-003](2-sandbox.decisions.md#wsb-003) | A new task would need the sandbox created again | An attach on the pinned `sbx` release, or one workspace root that holds every worktree |
| The disk that a hardlinked or copy-on-write clone shares, and for how long | [WSB-008](2-sandbox.decisions.md#wsb-008) | A schedule costs a full copy of each repository sooner than expected | Scenarios Q3 and Q4 on the sandbox host, with Q3 repeated after a repack on each side |
| The snapshot before a destructive command copies every changed and untracked file | [WSB-009](2-sandbox.decisions.md#wsb-009) | On a worktree with a large untracked tree, an ordinary `checkout` is slow and the recovery store fills | The added cases of scenario Q6, timed on such a worktree, and a rule for ignored files if the cost needs one |
| The shim's read-only commands and their path translation | [WSB-009](2-sandbox.decisions.md#wsb-009) | `make check`, the editor, or an agent gets a host path or a wrong answer | `make check` and the editor's source control run in a protected worktree on the pinned `sbx` release |
| The first version of the shim leaves out interactive commands, tools that read `.git` themselves, and unqualified editor plumbing | [WSB-009](2-sandbox.decisions.md#wsb-009) | A workflow that needs one fails in a sandbox: `git add -p`, a commit message written in an editor, a build stamped with its revision | A list of what the roles' work uses, from live qualification with VS Code and with this repository's own checks |
| State-changing commands on none of the shim's lists, `fetch` and `merge` among them | [WSB-009](2-sandbox.decisions.md#wsb-009), WCP-009 | A step of the engineering process, such as merging the target branch, is refused | The control plane's list of operations, checked against the process's own Git steps |
| An agent host may acknowledge a write after its state is secured on the host | [WSB-009](2-sandbox.decisions.md#wsb-009) | A replacement could lose that write | Scenario Q11 for each of the four agent hosts |
| `writ deploy` under its `stop` policy on a live start | [WSB-004](2-sandbox.decisions.md#wsb-004) | A file that the image should not hold stops every start | A complete `writ deploy` in a sandbox built from the clean image |
| Whether the layer's links into each agent host's skills folder collide with the store that `sbx` links into the same folders, and whether all four hosts load the shared rules and skills | [WSB-011](2-sandbox.decisions.md#wsb-011) | `writ deploy` stops on the conflict, and the sandbox doesn't become ready | A live start with the default `--skills readonly`, then each of the four hosts asked in a fresh session; if they collide, a correction proposed by this design's Developer |
| Whether start-up receives all five launch values, including `TMPDIR`, and can read the rest over the gateway | [WSB-005](2-sandbox.decisions.md#wsb-005), [WSB-010](2-sandbox.decisions.md#wsb-010), [WSB-012](2-sandbox.decisions.md#wsb-012) | Start-up can miss the gateway, schedule or tunnel. A role missing `TMPDIR` can write outside the organization’s scratch directory. The control plane's records don't yet list the read of a sandbox's configuration | On the pinned `sbx` release, verify all five values without logging the token. Use Q1 to check the `TMPDIR` supplied by the [control-plane launch](1-control-plane.md#6-runtime-and-development-workflow) in each role launch path |
| DevLore pinned, and a start with its release host out of reach | [WSB-005](2-sandbox.decisions.md#wsb-005) | A start fails offline, or two starts of one sandbox run different tools | The fifth case of scenario Q1 |
| Sign-ins are manual and are lost when a sandbox is removed | [WSB-005](2-sandbox.decisions.md#wsb-005), WCP-006 | SB3 holds only between removals | WCP-006's choice on persistent kit volumes, for each agent host |
| The Owner's tunnel sign-in is readable by every agent in the sandbox | [WSB-007](2-sandbox.decisions.md#wsb-007) | An agent could use the tunnel's token as the Owner | The token's scope, read from a signed-in sandbox |
| The VS Code specifics are unverified | [WSB-007](2-sandbox.decisions.md#wsb-007) | Start-up may install the wrong extensions or miss allow-list hosts | Checks V1 to V8 |
| A VS Code tunnel is not a route Docker documents; Docker documents Remote-SSH to `<name>.sbx` | [WSB-007](2-sandbox.decisions.md#wsb-007), SB8 | An `sbx` release could break the tunnel without notice | The tunnel checked on each `sbx` release |
| Several clients at once on one tunnel is more than Microsoft documents | [WSB-001](2-sandbox.decisions.md#wsb-001), [WSB-007](2-sandbox.decisions.md#wsb-007) | A VS Code release could end it, and the design holds no second tunnel to fall back on | Scenario Q8 on each VS Code release. The live test of 2026-12-05 is its first pass, with every client on the Owner's Mac; a second machine and an iPad remain unverified |
| The parent design proposes independent instances for devices connected at the same time | [WSB-007](2-sandbox.decisions.md#wsb-007), [D2](../agentic-developer-workstation.decisions.md#d2) | The parent design and this one disagree | The Owner's direction on the parent design |
| The control plane's records don't yet carry three of these rulings: one tunnel, independent clones, and snapshots with read-only commands passed through | [WSB-001](2-sandbox.decisions.md#wsb-001), [WSB-007](2-sandbox.decisions.md#wsb-007), [WSB-008](2-sandbox.decisions.md#wsb-008), [WSB-009](2-sandbox.decisions.md#wsb-009); WCP-003, WCP-005, WCP-009 | The two designs describe different tunnels, clones, and captures | The control-plane design's Developer applying them under `NobleFactor/noblefactor-engprod#644` |
| Each agent host needs a setting that turns its permission prompts off, and nobody has named one | [WSB-009](2-sandbox.decisions.md#wsb-009); WCP-008 | An agent host that still asks stops unattended work at every prompt. The control plane's separate qualification of native approval has no tool call left to carry | The setting for each of the four agent hosts, shown in a sandbox, and the control-plane design's Developer saying what remains of that qualification |
| A change to an ordinary file that was never staged, committed, or stashed is not captured | [WSB-009](2-sandbox.decisions.md#wsb-009) | An agent running without prompts can destroy it with a plain file command, and no new sandbox brings it back | None for the ruling: the Owner had it recorded with this limit on 2026-12-06. Capturing every file at write time would close it, and that is the control plane's to design |
| Four agent hosts in one workload; Docker documents one agent per sandbox | [WSB-002](2-sandbox.decisions.md#wsb-002), SB8 | Agent-specific kit features assume one agent | Qualification with the pinned `sbx` release |
| A mount whose writes the host intercepts is not something Docker documents | [WSB-009](2-sandbox.decisions.md#wsb-009), SB8 | It depends on how `sbx` shares a host directory, which can change | Scenario Q6 on each `sbx` release |
| `sbx` changes between releases | All | A fact verified on one release may not hold on the next | The trial's checks and the live test repeated on the pinned release |
| The prototype names the kit by `:latest` and sets `agent: shell` beside the workload kit | [WSB-002](2-sandbox.decisions.md#wsb-002) | A moved tag changes every new sandbox, and the launch names the wrong agent | A versioned kit reference in the control plane's launch configuration, and the agent set to the kit's name |
| The kit's image lacks the `en_US.UTF-8` locale | [WSB-007](2-sandbox.decisions.md#wsb-007) | `bash` warns from `setlocale` whenever a terminal starts | The locale generated in the kit's Dockerfile |

## 12. Glossary

| Term | Meaning |
| --- | --- |
| Base layer | noblefactor-engprod, registered with writ as `base`, from which `writ deploy` installs tools, packages, skills, and star's GitHub extension |
| Base mount | The base repository as the sandbox sees it, read-only |
| Base repository | noblefactor-engprod as every sandbox holds it: a clone the host keeps for sandboxes, mounted read-only, the same for every schedule |
| Designated permanent draft | A file a schedule marks as work to keep, whose every version the host retains |
| Gateway | A sandbox's one route to the control plane and the recovery service, on its own host, known in the sandbox as `workstation-gateway` |
| Protected worktree | A task's working files in the sandbox, whose Git index, refs, and recovery records the host owns |
| Recovery record | A retained version that the Owner can find and restore without the agent's index, branches, or stash list |
| Recovery service | The service on each sandbox host, `git-recovery`, that owns protected Git data and keeps recovery records |
| Recovery snapshot | The whole worktree, with its index and its stash list, kept under `refs/recovery/<timestamp>-<operation>` on the host before a destructive command or the removal of a worktree |
| Run command | The host command that asks the control plane for a schedule's sandbox and uses the names it returns |
| Schedule key | `<github-account>/<repository>#<schedule>`, the identity of a Schedule issue |
| Schedule's clone | A schedule's own clone of a repository it changes, on the sandbox host, with a `.git` directory that nothing else shares |
| Shim | The kit's `git` command, which sends each Git operation to the recovery service and passes read-only commands through to the host |
| Source clone | A clone of a repository that the host keeps, fetched from its origin, from which each schedule's clone is made |
| Start-up | The kit's commands that run inside the sandbox on every start, ending with a readiness report |
| Trusted Publisher | The service on the sandbox host that holds the agents' push credential and pushes authorized topic branches |

## 13. Delivery references

- Parent design and roadmap: [Agentic developer workstation](../agentic-developer-workstation.md), [Agentic developer workstation decisions](../agentic-developer-workstation.decisions.md), and [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md).
- Companion decision records: [Workstation sandbox decisions](2-sandbox.decisions.md).
- Sibling design: [Workstation control plane](1-control-plane.md) and [Workstation control plane decisions](1-control-plane.decisions.md).
- Earlier sandbox records: [SBX session deployment decisions](../agent-schedule/3-agent-sandbox.decisions.md).
- Kit: [Workstation sandbox kit](../../../kits/workstation/README.md), whose other files are on `feature/sandboxed-workstation`.
- Owning Epic, Feature, Schedule, and Tasks: [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514), [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648), [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652), Step 1 [Draft the workstation sandbox architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#649`)](https://github.com/NobleFactor/noblefactor-engprod/issues/649), Step 2 [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), and Step 3 [Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651).
- Plans: [Plan: Draft the workstation sandbox architecture RFC and decision companion](../../plans/doc/649-draft-sandbox-rfc.md) and [Plan: Reconcile the workstation sandbox design with the control plane and record its decisions](../../plans/doc/650-design-sandbox.md), whose [section 5.1](../../plans/doc/650-design-sandbox.md#51-the-owners-dispositions-of-2026-12-05) lists the Owner's dispositions of 2026-12-05.
- Cooperating work: [The SBX environment: agents work in Docker SBX sandboxes, the main clones read-only (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458).
