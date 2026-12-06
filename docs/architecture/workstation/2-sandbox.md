---
title: "Workstation sandbox"
type: RFC
status: Draft
created: 2026-12-01
updated: 2026-12-03
---

<a id="workstation-sandbox"></a>

# Workstation sandbox

[Up: Agentic developer workstation](../agentic-developer-workstation.md) · [Decision records](2-sandbox.decisions.md) · [Workstation control plane](1-control-plane.md)

This RFC describes the sandbox that a schedule's agents work in: what it holds, how it comes up when it runs, how its files and Git work reach the host that protects them, and how it is reached from the Owner's machines. It elaborates the [agentic developer workstation](../agentic-developer-workstation.md) beside the [workstation control plane](1-control-plane.md), which manages the sandbox's lifecycle and owns the services on the host that the sandbox calls.

This is a draft under formal review in [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652). Every choice stays `proposed` in the [decision companion](2-sandbox.decisions.md) until the Owner accepts it. This revision follows the drafting basis the Owner set on 2026-12-01, which brings the sandbox and the control plane to the same answer on every interface they share.

## 1. Problem and goals

The workstation runs a schedule's five roles inside one Docker Sandboxes (`sbx`) sandbox. The agents there run Git commands freely and hold sudo. An agent that amends a commit, resets a worktree, clears a stash, deletes a branch, or overwrites a draft can erase work that nobody else has a copy of. An agent that can write to a host repository can damage the developer's own work. The sandbox must make the first loss recoverable and the second damage impossible.

Nothing inside a sandbox can do that, because every agent there can undo it. The copy that makes work recoverable has to be on the host, made before the agent is told its operation succeeded. The sandbox's part is to route every supported Git client and every protected file through the host, and to make sure that a client which goes around that route cannot report success.

A sandbox trial for `NobleFactor/noblefactor-engprod#551`, run on 2026-11-30, showed what else a schedule's sandbox needs. The prototype needed manual steps to register its tools, name its tunnel, and write its workspace file, and it stopped when idle. The wanted sandbox comes up from one command, takes its names from its schedule, costs little disk, and can be reached from each of the Owner's machines.

### 1.1 Role assignments

Per [Engineering process: roles and responsibilities](../../engineering/process.md#roles-and-responsibilities): the Owner is David Noble, who holds final decision authority. The Participant (Designer) is Claude Code, who writes this RFC, its decision companion, and later the roadmap inputs under [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648). The Independent Reviewer is Codex, for the formal review in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650). The control plane's Designer is Antigravity; the two Designers agree shared interfaces through the Owner and Codex's reviews. Observers: none.

### 1.2 Goals and traceability

| ID | Sandbox goal | Observable result | Parent requirement |
| --- | --- | --- | --- |
| SB1 | Keep captured work recoverable | Anything an agent stages, commits, stashes, or pushes, and every version of a designated permanent draft, can be restored from the host after the agent overwrites or deletes it | R1, R2, [durable work](../agentic-developer-workstation.md#82-durable-work-and-verification) |
| SB2 | Protect the host's repositories | No agent can change a host repository's files, refs, configuration, hooks, or recovery records | [Durable work](../agentic-developer-workstation.md#82-durable-work-and-verification), and the control plane's goal CP4 |
| SB3 | Come up with no manual steps | One command on the host produces a sandbox with its tools deployed, its repositories present, its tunnel running, and its workspace file written, and protected work waits until the sandbox reports that it is ready | R2, R8, I1 |
| SB4 | Take every name from the schedule | The sandbox is named from `<github-account>/<repository>#<schedule>`; the tunnel's name is derived from the same key by the host, which reserves it; nobody supplies a name by hand | R2, W4 |
| SB5 | Use little disk | A repository shared across schedules is stored once on the host, and every schedule's Git data borrows from it | R9 |
| SB6 | Give the agents one GitHub identity that cannot approve | Agents push authorized topic branches and open pull requests as one identity; only the host holds its push credential; only the Owner's review satisfies the branch rules | R1, R7 |
| SB7 | Reach one sandbox from every device | From any of the Owner's machines, VS Code opens the schedule's workspace, and each agent's editor integration works there | R4, W1, D2 |
| SB8 | Stay within Docker's documented use | Each mechanism is one Docker documents, or it is listed as a departure with its evidence | Owner direction, 2026-11-30 |
| SB9 | Reach the control plane from inside the sandbox | A sandbox calls the control plane at one fixed address, and saving work keeps working when anything beyond the sandbox's own host is out of reach | Owner direction, 2026-12-01 |

## 2. Constraints

- **Parent boundaries:** A schedule has one environment and at most one active sandbox across PR and device lifetimes ([W4](../agentic-developer-workstation.decisions.md#w4)). People reach role sessions through an editor backend inside the sandbox ([W1](../agentic-developer-workstation.decisions.md#w1)). Canonical clones stay protected, and a schedule works in a private workspace ([durable work and verification](../agentic-developer-workstation.md#82-durable-work-and-verification)). Earlier records leave writable Git storage ([SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage)) and credential delivery ([SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials)) open; this RFC and the control plane's answer both.
- **Control plane:** The [workstation control plane](1-control-plane.md) creates, starts, stops, replaces, and retires sandboxes. Its services on the sandbox host own what a sandbox must not: the Git index, refs, and recovery records of protected work, the push credential, the egress policy, and the enforcement of the Owner's approval of a removal. This RFC defines the sandbox's side of those interfaces and names the control-plane record that owns each: WCP-002 for replacement, WCP-003 and WCP-009 for protected work, WCP-005 for names, WCP-006 for credentials, WCP-007 for egress policy, and WCP-008 for the gateway. The [control-plane decisions](1-control-plane.decisions.md) hold those records. All nine records are on `develop`, as revised under [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644): pull request `#653` merged the second round of that revision, and pull request `#656` merged the later rounds, which this RFC relies on.
- **Docker Sandboxes workspaces:** [Clone mode](https://docs.docker.com/ai/sandboxes/usage/#clone-mode) is fixed when a sandbox is created and applies to the primary workspace only. The host repository appears at `/run/sandbox/source` with read access, and `sbx` makes a separate clone inside the sandbox. Clone mode is refused from a linked worktree. Removing a sandbox drops its clone. `sbx` never clones an [extra workspace](https://docs.docker.com/ai/sandboxes/usage/#multiple-workspaces): it mounts the host's directory itself, writable unless marked read-only.
- **Docker Sandboxes kits:** A [kit set](https://docs.docker.com/ai/sandboxes/customize/author/kit-sets/) holds one workload and any number of mixins, and the workload names the sandbox's agent. A local sandbox [stops when no session keeps it running](https://docs.docker.com/ai/sandboxes/usage/#create-without-attaching), unless it runs detached or its kit declares [`long-running@1`](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/). A kit's start-up hooks run alongside the agent and do not hold its launch. An [environment file](https://docs.docker.com/ai/sandboxes/configuration/environment-files/) expands its arguments and its own paths, and Docker documents no function that could derive a name from a key.
- **Docker Sandboxes network:** All outbound TCP traffic from a sandbox, GitHub's included, passes [a proxy on its host](https://docs.docker.com/ai/sandboxes/security/isolation/#network-isolation), and a connection is allowed only when a policy rule matches its destination. A sandbox cannot reach another sandbox or the host's network. It can reach [a service on its own host](https://docs.docker.com/ai/sandboxes/workflows/development/#accessing-host-services-from-a-sandbox) at `host.docker.internal:<port>` once a rule allows `localhost:<port>`, and a rule can apply to one sandbox only.
- **Docker Sandboxes credentials:** A [stored secret](https://docs.docker.com/ai/sandboxes/configuration/credentials/) stays on the host. The proxy writes it into requests to the service's domains, and the sandbox sees only a placeholder. Hiding a credential that way does not limit what it does: the proxy performs whatever the sandbox asks with it. The proxy is logically part of the control plane, which decides its rules and its secrets. It is Docker's code, so the control plane configures it and cannot add logic to it.
- **Git:** A linked worktree writes into its repository's `.git` directory. A repository that borrows objects from another breaks when the lender deletes an object it borrowed. A fetch of a repository's branches brings neither its index nor its stash list.
- **GitHub:** The organization's [branch rules](../../github-branch-protection.md) refuse deletion and force pushes on the default branch, `main`, `develop`, and `release/*`, and they require a pull request with a code owner's review. The code owner is the Owner. Working branches carry only the name rule.
- **Owner rulings:** No agent acts as the Owner inside a sandbox, and SSH agent forwarding is off. Agents use their subscription sign-ins, never API keys. Schedules share a repository only read-only; a writable workspace belongs to one schedule. The [engineering process](../../engineering/process.md) governs Git operations and approvals.

## 3. Context and scope

The sandbox design owns the kit, what the sandbox holds and where, the base layer's deployment, start-up and its readiness report, the `git` shim and the editor's Git setting, editor access, and the sandbox's side of every interface it shares with the control plane. It does not own the services on the host: the recovery service, the publisher, the gateway's listener, the egress policy, role bindings, session succession, or the enforcement of the Owner's approval of a removal. It does not own the roles' sessions or the evidence archive.

| Neighbor | Its responsibility | Interface with the sandbox |
| --- | --- | --- |
| [Workstation control plane](1-control-plane.md), on the sandbox host | Creates, starts, stops, replaces, and retires sandboxes; reserves names; holds role bindings; applies the egress policy; verifies and enforces the Owner's approval of a removal, for the exact inventory approved | The run command calls it, and it runs `sbx`; the sandbox calls it through the gateway |
| Recovery service (`git-recovery`), on the sandbox host | Owns the index, refs, and recovery records of every protected worktree, and every version of a designated draft | The kit's `git` shim and VS Code's `git.path`, through the gateway; the writable workspace it controls |
| Trusted Publisher, on the sandbox host | Holds the agents' push credential and pushes authorized topic branches | A push request through the gateway |
| Sandbox host, a Mac today | Holds the source clones, the recovery store, the `sbx` daemon and proxy | The read-only source mount, the schedule's writable workspace, and the proxy |
| GitHub | Holds the repositories, pull requests, and branch rules | The publisher's pushes; `star` and `gh` over a narrow path for issues and pull requests |
| DevLore (`NobleFactor/devlore-cli`) | Deploys layers and supplies `star` | `writ repo set` and `writ deploy` inside the sandbox |
| VS Code on the Owner's devices | Shows the workspace and the role terminals | The VS Code tunnel |
| Agent hosts: `agy`, `claude`, `codex`, and `opencode` | Run the roles' sessions | Processes inside the sandbox, on their subscriptions |

```mermaid
flowchart LR
    Devices["Owner's devices: VS Code"]
    GitHub["GitHub: repositories, pull requests, branch rules"]

    subgraph Host["Sandbox host"]
        ControlPlane["Control plane"]
        Recovery["Recovery service: index, refs, recovery records, draft versions"]
        Publisher["Trusted Publisher: push credential"]
        Lender[("Source clone, never pruned")]
        Workspace[("Schedule's writable workspace")]
        Proxy["sbx daemon and proxy"]
    end

    subgraph Sandbox["Schedule sandbox"]
        Source[("Source mount, read-only")]
        Files[("Protected worktrees: working files only")]
        Shim["git shim and VS Code git.path"]
        Base["Base layer, deployed by writ"]
        Tunnel["VS Code tunnel and VS Code Server"]
        Agents["Agent hosts"]
    end

    ControlPlane --> Proxy
    Proxy --> Sandbox
    Lender -->|"mounted read-only"| Source
    Workspace -->|"mounted, writes captured by the host"| Files
    Source --> Base
    Agents --> Files
    Agents --> Shim
    Tunnel --> Agents
    Devices -->|"tunnel relay"| Tunnel
    Shim -->|"workstation-gateway"| Recovery
    Recovery --> Lender
    Recovery --> Workspace
    Recovery --> Publisher
    Publisher -->|"authorized push"| GitHub
    GitHub -->|"pull"| Lender
```

## 4. Solution strategy

Ten proposed decisions define the sandbox:

1. **Give each schedule one sandbox and take its names from the schedule.** The sandbox keeps the dotted name locally. The host derives and reserves the tunnel's name, and the run command uses the name it returns ([WSB-001](2-sandbox.decisions.md#wsb-001)).
2. **Make the workstation kit the sandbox's one workload and keep the sandbox running.** The kit names the agent, runs start-up, and keeps the sandbox up after the last session ends; the control plane decides when an idle sandbox stops ([WSB-002](2-sandbox.decisions.md#wsb-002)).
3. **Keep each protected worktree's Git data on the host, and put only its working files in the sandbox.** One read-only source serves every schedule. The host owns the index, refs, and recovery records of each protected worktree, for the primary repository and every other. The clone that `sbx` makes is separate and is not protected ([WSB-003](2-sandbox.decisions.md#wsb-003)).
4. **Deploy noblefactor-engprod as the base layer at every start.** The layer supplies the tools, the packages, and the engineering handbook, and the run command never names it ([WSB-004](2-sandbox.decisions.md#wsb-004)).
5. **Do all set-up when the sandbox runs, and report when it is ready.** The image holds what is slow to install and changes rarely. Start-up does the rest, is safe to repeat, and says when protected work can begin ([WSB-005](2-sandbox.decisions.md#wsb-005)).
6. **Give every agent one GitHub identity that cannot approve, and keep its push credential on the host.** Agents push through the publisher, under the Owner's grant ([WSB-006](2-sandbox.decisions.md#wsb-006)).
7. **Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it.** The same sandbox serves each of the Owner's machines ([WSB-007](2-sandbox.decisions.md#wsb-007)).
8. **Store shared history once and never prune it.** Every schedule borrows from the source clone, which keeps `gc.pruneExpire never` ([WSB-008](2-sandbox.decisions.md#wsb-008)).
9. **Route every protected change through the host before it reports success.** The shim and the editor send Git operations to the recovery service; the host captures designated drafts as they are written; a client outside those paths cannot report a successful protected change ([WSB-009](2-sandbox.decisions.md#wsb-009)).
10. **Give each sandbox one gateway to the control plane, on its own host.** Saving work completes on that host, also when everything beyond it is out of reach ([WSB-010](2-sandbox.decisions.md#wsb-010)).

## 5. Components and interfaces

### 5.1 The kit

The workstation kit is an `sbx` workload kit. Its image holds what is slow to install and changes rarely: the four agent hosts, DevLore's `lore`, `star`, and `writ`, the VS Code CLI, and `Start-AgentSession`. Whatever a layer supplies comes from the base layer at start-up, not from the image.

| Kit capability | Use |
| --- | --- |
| `network-policy@1` | The kit's allow list: GitHub, the tunnel relay, each agent's sign-in and service hosts, and the hosts start-up needs, which are DevLore's release host, the package repositories, and the VS Code Server and extension hosts. The list is an input to the control plane's egress policy, which decides the order of precedence |
| `lifecycle@1` | Runs start-up inside the sandbox on every start. Docker runs these hooks alongside the agent and does not hold the agent's launch for them, so start-up reports readiness |
| `long-running@1` | Keeps a local sandbox running after its last session disconnects. It does not replace the Owner's idle timeout, which the control plane applies |

The kit is the sandbox's one workload, so its agent name is `workstation`. The four agent hosts are tools inside that workload. Anything added to a sandbox joins as a mixin.

The kit also supplies the two supported paths into the recovery service: a `git` shim, first on the path, and the VS Code setting `git.path`, which points the editor's source control at the same shim.

### 5.2 Repositories and files

| What | Where it lives | Path in the sandbox | What an agent can do |
| --- | --- | --- | --- |
| The primary repository's source | The source clone on the host, mounted by `sbx` clone mode | `/run/sandbox/source` | Read |
| The clone that `sbx` makes from the source | The sandbox's own disk | The source clone's own path | Read history from it. It is not protected, and protected work does not happen in it |
| A protected worktree's working files, for the primary repository and for every other | The schedule's writable workspace on the host | Under `/home/agent/Workspace/<github-account>/` | Edit them. No `.git` directory or pointer is beside them |
| A protected worktree's index, refs, and recovery records | The recovery service on the host | Not in the sandbox | Change them only by asking the recovery service, through the shim or the editor |
| Designated permanent drafts | The schedule's writable workspace on the host | Paths the schedule designates, in any of its repositories | Edit, rename, and delete them; the host keeps every earlier version |
| Every other file | The sandbox's own disk | Anywhere else | Anything; it is scratch, and it goes with the sandbox |

Schedules share a repository only through the source clone, which is read-only to them. A schedule's writable workspace belongs to that schedule alone. How many mounts carry it is left to implementation.

The primary repository reaches the sandbox through clone mode, because clone mode's source mount is the one `sbx` promises is read-only to root in the sandbox. The run command names the other repositories by origin URL, and a local path given there stands for its origin's URL. The recovery service clones each of them on the host, outside any path the sandbox can write.

A task works in a protected worktree. The control plane creates it and attaches it. Whether `sbx` can attach a new worktree to a running sandbox, or only when the sandbox is created, is listed for qualification in [section 11](#11-risks-and-open-choices).

An unsupported Git client, such as a second `git` binary run directly, finds a protected worktree's working files with no repository around them. It can change the files. It cannot stage, commit, stash, or push there, so it can neither change the protected index or refs nor report a protected change as done. The same client can operate in the clone that `sbx` makes, which is an ordinary repository on the sandbox's own disk. That clone is disposable and unprotected, and nothing done in it changes or reports protected work.

Two choices are open: which repository is the primary, and how the clone that `sbx` makes is used ([WSB-003](2-sandbox.decisions.md#wsb-003)).

### 5.3 The base layer

noblefactor-engprod is present in every sandbox and is registered as writ's `base` layer. `writ deploy` installs what the layer holds for the sandbox's platform:

- The layer's commands, man pages, and completions, from its `Home` directories. On a Debian-lineage image, writ's [selectors](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/guides/selectors.md) `Unix`, `Linux`, and `Debian` apply.
- The packages a layer directory names in its `packages-manifest.yaml`.
- star's GitHub extension, `com.noblefactor.ops.GitHub`, which the role terminals need to read their schedule.

The engineering handbook is in the repository's `docs` directory, so every role can read it wherever the layer is registered. When noblefactor-engprod is the primary repository, the layer is registered at `/run/sandbox/source`, and no agent can change the tools or the handbook that every role reads. Start-up reports the commit it deployed from, so the sandbox's tools can be traced to a revision.

### 5.4 Names

Every name follows from the schedule key. The key's parts are the GitHub account, the repository, and the Schedule issue's number; the control plane writes the same key as `<owner>/<repository>#<number>`.

| Name | Rule | For `NobleFactor/noblefactor-engprod#551` |
| --- | --- | --- |
| Schedule key | `<github-account>/<repository>#<schedule>`, passed into the sandbox as `NFEP_AGENT_SCHEDULE` | `NobleFactor/noblefactor-engprod#551` |
| Sandbox, local | `<github-account>.<repository>.<schedule>` | `NobleFactor.noblefactor-engprod.551` |
| Sandbox, with `sbx --cloud` | A portable name of lowercase letters, digits, and hyphens, which the control plane generates | Generated by the control plane |
| Tunnel | At most 20 characters. The control plane derives it from the schedule and the editor backend, reserves it with the tunnel service, and returns it | Returned by the control plane |
| Workspace file | `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace` | `/home/agent/Workspace/NobleFactor/noblefactor-engprod-551.code-workspace` |

The run command does not compute the tunnel's name. It sends the control plane the environment's identity and the editor backend's inputs, and it uses the name that comes back. The control plane's rule keeps the name within the VS Code CLI's limit of 20 characters, also for a schedule number of four digits, and it refuses to adopt a tunnel that another backend already registered under that name.

A schedule has one editor backend by default, which several devices share. A device that needs a backend of its own gets a separate backend with a separate tunnel name.

Inside a sandbox, `uname -n` returns the sandbox's name, which cannot serve as the tunnel's. Start-up is given the reserved name.

### 5.5 Credentials

| Credential | Whose | Where it lives | Use |
| --- | --- | --- | --- |
| GitHub push | The agents' one identity, `noblefactor-agents` | The Trusted Publisher on the host, and nowhere else | Pushing authorized topic branches |
| GitHub, for `star` and `gh` | The agents' one identity | Open: a token the proxy injects that cannot write repository contents, or requests the gateway carries | Issues, schedules, and pull requests |
| Gateway | The sandbox itself | Issued by the control plane to the running VM, and withdrawn when that VM is replaced | Calling the control plane and the recovery service |
| Tunnel sign-in | The Owner's GitHub account | The VS Code CLI's data directory in the sandbox | Registers the tunnel so the Owner's VS Code can list and open it |
| Agent subscriptions | The Owner's subscriptions | Each agent host's directories in the sandbox | Model access for the roles |

No key that can push is in the sandbox, and the proxy injects no credential into a push that a sandbox sends to GitHub itself. A sandbox that runs `git push` directly is refused by GitHub.

The run command keeps the Owner's other access out of the sandbox. SSH agent forwarding is off in the host's `sbx` daemon. No MCP server is attached. Claude Code's claude.ai connectors are disabled. No credential of the Owner's for GitHub's repositories is stored for a sandbox.

The tunnel sign-in and the subscriptions are the Owner's and sit inside the sandbox, where every agent can read them. WCP-006 owns whether they persist when a sandbox is replaced. The scope of the tunnel's sign-in is to be read from a signed-in sandbox.

### 5.6 Editor access and VS Code integration

The sandbox runs a VS Code tunnel under its reserved name. The tunnel holds an outbound connection to the relay, so the sandbox publishes no port. From any machine signed in to the Owner's GitHub account, VS Code opens the workspace file through the tunnel. The workspace file holds a folder for each repository and a task for each role, and each task attaches a terminal to its role's session.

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

A sandbox reaches the control plane and the recovery service at one address, which it knows by one name, `workstation-gateway`. The address is on the sandbox's own host. The control plane keeps the authoritative services there, so the sandbox needs no route to any other machine.

Two transports are candidates, and the choice waits for qualification on the pinned `sbx` release. One is a TCP listener on the host for each running sandbox, at `host.docker.internal:<port>`. The sandbox reaches it through Docker's proxy, under an allow rule in Docker's policy that is scoped to that sandbox alone. The other is a direct link between the VM and its host. It does not pass Docker's proxy and has no allow rule; the host authenticates the channel as that VM's own. With either, being able to reach the gateway is not an identity. The control plane issues each running VM a credential bound to that VM, and it withdraws the credential, and the listener or the channel with it, when the VM is replaced, so a second sandbox and a retired VM are both refused.

Qualifying a transport takes evidence of its route, which differs between the two, and evidence of four results, which does not. For the TCP listener, the route's evidence is the allow rule in Docker's policy, scoped to that one sandbox, and the proxy's log of the calls it passed and the calls it refused. For the direct link, it is the host's record of the channel it authenticated for that VM; there is no allow rule and no proxy log to show. For both, the evidence must show the identity the host recorded for each caller, the result each caller observed, the refusal of a second sandbox and of a retired VM, and staging, stashing, and saving a designated draft completing on the host while everything beyond it is out of reach. Scenario Q10 states the test. Neither transport has been qualified on a live sandbox.

| What the sandbox asks for | Where it completes | When anything beyond the sandbox's host is out of reach |
| --- | --- | --- |
| Staging, stashing, and saving a designated draft | On the sandbox's host, with no grant | It still succeeds. If the host itself cannot keep the copy, the operation is refused and never reports success |
| A commit, or an amendment | On the sandbox's host, under the Owner's grant, with a passing receipt from the control plane's pre-commit check or the Owner's recorded override of that check | It succeeds when the grant, and the receipt or the override, are already held on the host |
| A push of a topic branch | The Trusted Publisher on the host, under the Owner's grant | It succeeds while GitHub and the publisher are reachable; the Owner's devices need not be |
| A role's terminal asking which session is its own | The control plane on the host | It still succeeds |
| Anything only the Owner can decide: a grant, an approval, a removal | The control plane, from the Owner's device | It waits; the sandbox cannot do it |

Three rules follow from the sandbox being untrusted:

- Every agent in the sandbox can use the gateway, so it offers only what is safe for any agent to call. It stores and it answers. It never deletes a recovery record, and it never returns a secret.
- The route to the gateway, the caller's identity, and the result a caller observes are three separate things, and each is checked separately. Only the listener's route is a rule in the egress policy.
- Recovery records, telemetry, and Docker's proxy logs are kept under separate retention, even where they share a transport.

## 6. Runtime and development workflow

### 6.1 Start-up

The run command runs on the host. Given a schedule key and the schedule's other repositories, it:

1. Resolves each other repository to its origin URL.
2. Asks the control plane for the schedule's environment, its sandbox, and its editor backend, sending the environment's identity and the backend's inputs.
3. Uses what comes back: the sandbox's name, and the tunnel name the control plane reserved ([section 5.4](#54-names)).

The control plane then attaches the protected worktrees, creates the sandbox when it does not exist, with the kit as its workload, the source clone in clone mode, and the schedule key and the tunnel name as environment values, or starts it when it does.

The kit's start-up runs inside the sandbox, on this start and every later one:

1. Upgrades DevLore to its newest release.
2. Registers noblefactor-engprod as writ's `base` layer and runs `writ deploy`.
3. Puts the `git` shim first on the path and sets VS Code's `git.path` to it.
4. Links every repository under `/home/agent/Workspace/<github-account>/`, and writes the workspace file with `New-CodeWorkspace`.
5. Installs each agent's companion extension into the VS Code Server.
6. Starts the tunnel under the reserved name, unless one is running.
7. Reports readiness to the control plane: the commit of the base layer it deployed, the versions of DevLore and `sbx`, and where its log is, or the step that failed.

Start-up is safe to repeat, because each step checks before it acts. Docker does not hold the agent's launch for it, so protected work waits for the readiness report after every start, also when a hook is slow or fails. A role's terminal that opens before the sandbox is ready is told so.

Signing in is the one thing a person does. A new sandbox needs the tunnel's GitHub sign-in and each agent's subscription sign-in. Whether a replaced sandbox keeps them is WCP-006's choice.

### 6.2 Work and delivery

An agent works in a protected worktree. It edits the files there and uses Git through the shim, or through the editor. Each operation goes to the recovery service on the host:

- **Stage and stash.** The service keeps what the operation captured before it answers. Dropping a stash names the stash it means, and the service keeps the dropped stash's recovery record.
- **Commit and amend.** The service needs the Owner's grant, and with it a passing receipt from the control plane's pre-commit check or the Owner's recorded override of that check. An amendment keeps the commit it replaces.
- **Push.** The Trusted Publisher pushes a topic branch under the Owner's grant, as `noblefactor-agents`. Before it sends the push, the host keeps the objects it intends to push and their destination. If GitHub's reply is lost, the push's outcome stays `UNKNOWN` until the host reads the remote branch back, and nothing reports before then that the push landed. The publisher refuses a protected branch.

The agent then opens a pull request with `star` or `gh`. The Owner reviews, approves, and merges in GitHub. An agent's approval does not count, because the branch rules require a code owner's review and the code owner is the Owner.

### 6.3 Shared history and disk

The source clone on the host holds a repository's history once. The recovery service's data for each protected worktree borrows from it, and so does the clone that `sbx` makes in each sandbox. A schedule therefore adds only its own new objects.

The source clone never prunes. It sets `gc.pruneExpire never`, and nothing runs `git gc --prune=now`, `git prune`, or `git repack -a -d` on it while anything borrows from it ([WSB-008](2-sandbox.decisions.md#wsb-008)). That rule is separate from how long recovery records are kept, which the control plane decides.

To bring the clone that `sbx` made up to date at minimal size, the host pulls the branch from GitHub into the source clone, and the sandbox pulls that branch from `/run/sandbox/source` and runs `git gc`. The trial measured this: the clone starts as a full copy, a pull from the source mount adds nothing the source holds, and `git gc` drops the copies.

### 6.4 Recovery

The Owner's requirement: once a stage, commit, stash, or push succeeds in a schedule's worktree, or a designated permanent draft is written, the Owner can restore what was captured, even after the agent amends, resets, drops, force-pushes, overwrites, or deletes it.

| Event | Copy outside the agent's reach | When it is made |
| --- | --- | --- |
| Stage | The staged content, including a partly staged file and the separate entries of an unresolved conflict | Before the stage reports success |
| Commit, and amend | The commit, and the commit an amendment replaces | Before the branch moves |
| Stash, and drop | The stash's base, staged state, working changes, and included untracked files; a dropped stash keeps its record | Before the stash reports success, and before the working files are cleaned |
| Push | The objects the host intends to push and their destination. A lost reply from GitHub leaves the remote outcome `UNKNOWN` until the host reads the branch back | Before the push is sent |
| A designated draft's first version | The file's contents | When the first write completes, or when an editor renames a temporary file into place |
| A designated draft's later versions | The contents it had before an overwrite, a rename over it, or a deletion | Before the change takes effect; if the copy cannot be made, the change is refused |

Only the Owner, outside the sandbox, can discard the last copy of anything in this table. The design of the capture is the control plane's (WCP-003 and WCP-009); the sandbox's part is the routing in [section 5.2](#52-repositories-and-files) and the acceptance case in [section 10](#10-quality-requirements).

### 6.5 Stop, restart, removal, and replacement

| Action | Effect inside the sandbox | What the design requires |
| --- | --- | --- |
| Stop, then start | Files and sign-ins are kept. Processes end | Start-up runs again and reports readiness; opening the workspace reattaches the roles |
| Remove or replace the whole sandbox | Everything on the sandbox's own disk is gone: scratch files, the clone `sbx` made, the sign-ins, and each agent host's own state | The procedure below, and the Owner's approval for the whole sandbox |

Protected work is not on the sandbox's disk, so removing a sandbox does not remove it. What a removal can lose is each agent host's own state: its conversations, and an approval it is waiting on. The control plane's procedure (WCP-002) protects that, and the kit takes part in it:

1. The kit helps drain activity: it stops the editor backends, lets running turns and Git operations finish, and has each agent host stop writing before its state is secured on the host.
2. The kit helps the control plane's driver on the host secure each agent host's state there. The driver stages an export that the host then verifies, or, for an agent host qualified to keep its state on durable storage mounted from the host, it flushes that storage. From the moment that starts, an agent host must not acknowledge a new write. A write attempted between then and the pause of the VM is refused before it is acknowledged, or is in what the host keeps, or stops the replacement with the original VM intact.
3. The host pauses the VM and verifies what it holds from its own records, with nothing running in the sandbox and no call into it. A save attempted during the pause is refused before it is acknowledged.
4. The Owner approves the removal of the whole sandbox, for exactly the inventory the host verified. An approval to replace one role does not count.
5. If the verification fails or the Owner cancels, the original VM stays paused, with its writes held. Nothing returns it to service by itself. Only the Owner can, by an explicit resume through the control plane, which first makes the earlier inventory and its approval unusable and then lets writes continue. A verification that fails while the Owner is away therefore leaves the sandbox paused until the Owner acts.

The control plane states this procedure in full, in section 6.5 of [its design](1-control-plane.md), and its [scenario Q4](1-control-plane.md#10-quality-requirements) is the test of it; where this section says less, that text governs. By default, anything the host cannot verify as kept stops the removal with the original VM intact: a pending approval that cannot be carried to the new VM, an agent host that is not qualified, a write the host finds after the state was secured, an operation whose outcome is unknown. The Owner has two overrides, and their scopes do not overlap. One discards uncommitted edits in a workspace. The other accepts losses, named one by one, of what exists only in the VM. Each still needs the Owner's approval of the removal of the whole sandbox, and neither discards a recovery record or a kept version of a draft. Nothing inside a sandbox can discard the host's last copy of protected work.

A sandbox or a tunnel created again under the same name carries no authority to resume a role. The control plane's bindings decide that.

## 7. Deployment

| Node | What it holds | Trust and network boundary | What lasts |
| --- | --- | --- | --- |
| The Owner's devices | VS Code | Signed in to the Owner's GitHub account; reach the sandbox through the tunnel relay, and the control plane for decisions only the Owner makes | Nothing of the sandbox's |
| Sandbox host, a Mac today | The control plane, the recovery service and its store, the Trusted Publisher and its credential, the source clones, each schedule's writable workspace, the gateway's listener, the `sbx` daemon and proxy | Trusted. A sandbox reads its source through a read-only mount, writes its workspace through a mount the host controls, and reaches the network through the proxy. It reaches the gateway through the proxy when the gateway is a listener on the host, or over a direct link between VM and host; either way the host identifies the VM and refuses one that has been replaced | The source clones, the recovery records, the draft versions, and the workspaces |
| Schedule sandbox | The kit's image, the deployed base layer, the shim, working files from the mounted workspace, the clone `sbx` made, the tunnel and VS Code Server, the agent hosts and their sign-ins | Untrusted: every agent has sudo. Outbound traffic passes the proxy's policy. No port is published | Its own disk, until it is removed |
| GitHub | Repositories, pull requests, branch rules | The publisher pushes topic branches as `noblefactor-agents`; that identity cannot satisfy the review a protected branch requires | Pushed work |

## 8. Shared concepts

- **Trust boundary:** The boundary is the sandbox, not a file permission inside it. Every agent runs as `agent` with sudo, so nothing inside the sandbox is protected from an agent. Protection comes from what sits outside: the read-only source mount, each protected worktree's Git data and recovery records on the host, the publisher's credential, the proxy's policy, and GitHub's branch rules.
- **Supported paths:** Protected Git work has two supported clients, the kit's shim and the editor through `git.path`. The design does not depend on agents choosing them. It depends on there being no repository around a protected worktree's files for another client to change. The clone that `sbx` makes is a repository in the sandbox that any client can change, and no protected work is in it.
- **Identity:** Agents never act as the Owner. On GitHub they are one identity that can propose a change and cannot approve one, and they never hold the credential that pushes. The Owner's own sign-ins inside the sandbox are limited to the tunnel and the agent subscriptions.
- **Borrowed objects:** A repository's history is stored once, in the source clone, and everything else borrows from it. That makes the source clone a dependency: an object pruned there breaks whatever borrowed it.
- **Gateway:** The proxy on each host is logically part of the control plane, which decides its rules and its secrets. A sandbox's one route to the control plane is the gateway on its own host. The gateway treats the whole sandbox as one caller, because it cannot tell one agent inside from another.
- **Naming:** A name is derived, never chosen. The sandbox's name follows from the schedule key by a fixed rule; the tunnel's follows from the same key by the control plane's rule and is reserved before it is used.
- **Docker's documented use:** Docker documents one long-lived sandbox per project, clone mode, extra workspaces mounted from the host, names given at run time, kit start-up hooks, `long-running@1`, mixins, and a sandbox reaching a service on its host. [Section 11](#11-risks-and-open-choices) lists where this design goes beyond that.

## 9. Significant decisions

Every choice this RFC introduces is recorded as `proposed` in [Workstation sandbox decisions](2-sandbox.decisions.md) for the Owner's disposition in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650). The last column names the [control-plane records](1-control-plane.decisions.md) that own the other side of each interface.

| ID | Proposed decision | Control-plane records |
| --- | --- | --- |
| [WSB-001](2-sandbox.decisions.md#wsb-001) | Give each schedule one sandbox and take its names from the schedule | WCP-005 |
| [WSB-002](2-sandbox.decisions.md#wsb-002) | Make the workstation kit the sandbox's one workload and keep the sandbox running | WCP-007 |
| [WSB-003](2-sandbox.decisions.md#wsb-003) | Keep each protected worktree's Git data on the host, and put only its working files in the sandbox | WCP-003, WCP-009 |
| [WSB-004](2-sandbox.decisions.md#wsb-004) | Deploy noblefactor-engprod as the base layer at every start | WCP-005 |
| [WSB-005](2-sandbox.decisions.md#wsb-005) | Do all set-up when the sandbox runs, and report when it is ready | WCP-005, WCP-006 |
| [WSB-006](2-sandbox.decisions.md#wsb-006) | Give every agent one GitHub identity that cannot approve, and keep its push credential on the host | WCP-006, WCP-009 |
| [WSB-007](2-sandbox.decisions.md#wsb-007) | Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it | WCP-005, WCP-006 |
| [WSB-008](2-sandbox.decisions.md#wsb-008) | Store shared history once and never prune it | WCP-003, WCP-009 |
| [WSB-009](2-sandbox.decisions.md#wsb-009) | Route every protected change through the host before it reports success | WCP-002, WCP-003, WCP-009 |
| [WSB-010](2-sandbox.decisions.md#wsb-010) | Give each sandbox one gateway to the control plane, on its own host | WCP-007, WCP-008 |

## 10. Quality requirements

The Owner has set no numeric budget for disk, start-up time, or recovery time. Each scenario states an observable result. Scenarios Q6, Q10, and Q11 are joint with the control plane's design. For Q6 and Q11, the control plane's scenarios Q3 and Q4 are the one statement of each test, in full; the rows below name what the sandbox supplies and summarize the result. For Q10, the control plane states the same cases from the host's side.

| Scenario | Stimulus | Observable acceptance result | Verification evidence |
| --- | --- | --- | --- |
| Q1: start with no manual steps (SB3) | The run command runs for a schedule that has no sandbox; in a second run, one start-up hook is delayed and then succeeds; in a third, one start-up hook is made to fail | The tools are deployed, each repository is present, the workspace file exists, the tunnel is running, and the sandbox reports ready with the base layer's commit and the tool versions; in the second run protected work waits while the hook is delayed and begins after the readiness report; in the third it reports the failed step and protected work does not begin | A recorded run of each on a host with no sandbox for that schedule |
| Q2: protected host data (SB2) | A process with root inside the sandbox writes under `/run/sandbox/source`, and looks for a repository beside a protected worktree's files | Each write fails; there is no `.git` directory or pointer to find; the source clone and the recovery records are unchanged | A comparison of the host's data before and after the attempts |
| Q3: shared history stored once (SB5) | Two schedules use the same repository | The host stores the history once; each schedule adds only its own objects; the clone `sbx` made holds only what the source lacks after a pull and `git gc` | Storage sizes on the host and in the sandbox |
| Q4: host maintenance (SB5) | A branch that a schedule borrowed from is deleted on the host, and routine `git gc` runs there later | Every borrower still reads and fetches | A repeat of the 2026-11-30 test |
| Q5: GitHub access as the agents' identity (SB6) | From the sandbox, `star` reads the schedule, and `star` or `gh` opens a pull request and comments on it. Then the agents' identity approves a pull request; a sandbox runs `git push` to GitHub directly; and `star` or `gh` tries to write repository contents | The read and the pull request operations succeed, and GitHub records them as `noblefactor-agents`. The approval does not satisfy the rules, and the push and the write are refused | GitHub's responses, and the identity GitHub records for each |
| Q6: recovery (SB1) | The control plane's scenario Q3 is the one statement of this test, in [its quality requirements](1-control-plane.md#10-quality-requirements). The sandbox supplies what it runs through: the kit's `git` shim, the editor's `git.path`, and protected worktrees in the primary repository and in one other | As that scenario states. In short: an unsupported Git client cannot report a protected change; with the guest's access removed, the host's records alone restore two dropped stashes, a partly staged index that was staged again, the commit an amendment replaced, and three versions of a designated draft, each with its own digest; a refused rename or deletion leaves its target unchanged; and with capture unavailable nothing reports success | The control plane's evidence for its Q3, run through the kit |
| Q7: names (SB4) | A sandbox is removed and created again; a schedule numbered 1000 is created; a sandbox is created with `sbx --cloud`; a tunnel of the same name is already registered by another backend | The local name is the same both times; the tunnel's name is at most 20 characters; the cloud name has no period; the registered tunnel is not adopted | The names returned by the control plane in each case |
| Q8: devices (SB7) | Two devices open the workspace through one shared backend, one after the other; a third opens it at the same time through a backend of its own | Each opens the workspace and attaches the roles' terminals; the two backends have different tunnel names; each companion extension pairs with its agent | Checks V1 to V7 on the devices |
| Q9: idle (SB3) | No session is attached for several hours, with no idle timeout set; then the Owner's idle timeout is set and passes | Without a timeout the sandbox and its tunnel keep running; with one, the control plane stops the sandbox, and it is not started again by itself | The sandbox's and the tunnel's status in each case |
| Q10: gateway, joint with the control plane's Q1 and Q8 (SB9) | With each candidate transport in turn: a second sandbox calls the first one's gateway; a replaced VM presents its old credential; the Owner's laptop sleeps and any remote service is out of reach while the sandbox stages, stashes, and saves a designated draft | With either transport, the second sandbox and the retired VM are refused, and staging, stashing, and saving the draft succeed on the host; the route, the caller's identity, and the observed result are each recorded | For both transports: the identity the host recorded for each caller, the result each caller observed, the two refusals, and the host's records of the stage, the stash, and the draft. For the TCP listener, also the Docker allow rule scoped to that sandbox and the proxy's log. For the direct link, also the host's record of the authenticated channel |
| Q11: replacement, joint with the control plane's Q4 (SB1) | The control plane's scenario Q4 is the one statement of this test, in [its quality requirements](1-control-plane.md#10-quality-requirements), and all of it applies. Where that scenario offers a refused verification or the Owner's cancellation as the trigger, this one runs both, as separate cases. The sandbox supplies what the test runs through: the kit's part in draining activity and in securing each agent host's state on the host, by a staged export or by flushing qualified durable storage mounted from the host; a role waiting on an approval while other roles work; and a designated draft | As that scenario states. In short: an approved replacement restores, in the new VM, each role's session, the pending approval under its original identity, and the designated draft, though other roles were working when it began. The host verifies what it holds from its own records alone, with nothing running in the sandbox and no call into it, and an editor's save during the pause is refused before it is acknowledged. A write between the securing of an agent host's state and the pause is refused before it is acknowledged, or is restored after the replacement, or is found by the host, which then stops the replacement. After a refused verification, and separately after the Owner's cancellation, the original VM stays paused and nothing is destroyed; after the Owner's explicit resume, a save in the sandbox succeeds, and a later removal under the earlier inventory and approval is refused. An approval for one role is refused for the whole sandbox. A pending approval that cannot be carried over, and an agent host that is not qualified, each stop the replacement unless the Owner names that loss in approving the removal of the whole sandbox | The control plane's evidence for its Q4, with separate records for the refused verification and for the cancellation |

## 11. Risks and open choices

| Risk or open item | Related decision | Effect if unresolved | Evidence needed |
| --- | --- | --- | --- |
| An unsupported client must be unable to report a protected change | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-009](2-sandbox.decisions.md#wsb-009) | The whole protection rests on it | Scenarios Q2 and Q6 on the pinned `sbx` release |
| The host must see every write to a designated draft before it takes effect | [WSB-009](2-sandbox.decisions.md#wsb-009) | A draft changed around the host's capture is lost | A writable mount whose writes the host intercepts, shown on the pinned `sbx` release with root in the sandbox |
| The gateway's transport: a TCP listener on the host for each sandbox, or a direct link between VM and host | [WSB-010](2-sandbox.decisions.md#wsb-010) | Neither is shown to work on the pinned `sbx` release | Scenario Q10 with each candidate, on a live sandbox. For the listener: the Docker allow rule scoped to the sandbox, and the proxy's log. For the direct link: the host's record of the authenticated channel. For both: the caller's identity, the observed result, the refusal of a second sandbox and of a retired VM, and staging, stashing, and draft capture succeeding on the host during a remote outage. Then one choice for both designs |
| The path for `star` and `gh`: a token the proxy injects that cannot write contents, or requests carried by the gateway | [WSB-006](2-sandbox.decisions.md#wsb-006) | Agents cannot open pull requests or read their schedule | Owner choice, after scenario Q5 with each |
| Whether a worktree can be attached to a running sandbox | [WSB-003](2-sandbox.decisions.md#wsb-003) | A new task would need the sandbox created again | An attach on the pinned `sbx` release, or one workspace root that holds every worktree |
| Which repository is the primary: the schedule's own, or always noblefactor-engprod | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-004](2-sandbox.decisions.md#wsb-004) | The base layer's path and its protection from agents depend on it | Owner choice |
| How the clone that `sbx` makes is used | [WSB-003](2-sandbox.decisions.md#wsb-003), [WSB-008](2-sandbox.decisions.md#wsb-008) | It is unprotected, and an agent could mistake it for the place to work | Agreement with the control plane's design, and a kit rule that work happens in the protected worktrees |
| The sizing results came from a clone whose Git data was in the sandbox | [WSB-008](2-sandbox.decisions.md#wsb-008) | They may not describe a worktree whose data is on the host | Scenario Q3, measured on the host |
| An agent host may acknowledge a write after its state is secured on the host | [WSB-009](2-sandbox.decisions.md#wsb-009) | A replacement could lose that write | Scenario Q11 for each of the four agent hosts |
| Where the environment file lives, whose commands run on the host | [WSB-005](2-sandbox.decisions.md#wsb-005) | A file inside a directory the sandbox can write could be changed from the sandbox and then run on the host | The Owner's choice of a location the host controls, proposed by the Designer, and a check that the sandbox cannot write it |
| What `writ deploy` does with a file that already exists at its destination | [WSB-004](2-sandbox.decisions.md#wsb-004) | A deployment that stops leaves a sandbox without its tools, and one that replaces can overwrite a file the image needs | The Owner's choice among stopping, skipping, and replacing, proposed by the Designer after a complete `writ deploy` in a sandbox shows which files conflict |
| Two checks on the prototype remain: whether start-up sees the variables an environment file sets, and whether the `code` command line opens the workspace | [WSB-005](2-sandbox.decisions.md#wsb-005), [WSB-007](2-sandbox.decisions.md#wsb-007) | Start-up could miss its schedule or its tunnel name, and the one-command opening could fail | The checks listed in the [kit's open items](../../../kits/workstation/README.md#7-open-items), run in a sandbox |
| Sign-ins are manual and are lost when a sandbox is removed | [WSB-005](2-sandbox.decisions.md#wsb-005), WCP-006 | SB3 holds only between removals | WCP-006's choice on persistent kit volumes, for each agent host |
| The Owner's tunnel sign-in is readable by every agent in the sandbox | [WSB-007](2-sandbox.decisions.md#wsb-007) | An agent could use the tunnel's token as the Owner | The token's scope, read from a signed-in sandbox |
| The VS Code specifics are unverified | [WSB-007](2-sandbox.decisions.md#wsb-007) | Start-up may install the wrong extensions or miss allow-list hosts | Checks V1 to V8 |
| A VS Code tunnel is not a route Docker documents; Docker documents Remote-SSH to `<name>.sbx` | [WSB-007](2-sandbox.decisions.md#wsb-007), SB8 | An `sbx` release could break the tunnel without notice | The tunnel checked on each `sbx` release |
| Four agent hosts in one workload; Docker documents one agent per sandbox | [WSB-002](2-sandbox.decisions.md#wsb-002), SB8 | Agent-specific kit features assume one agent | Qualification with the pinned `sbx` release |
| A mount whose writes the host intercepts is not something Docker documents | [WSB-009](2-sandbox.decisions.md#wsb-009), SB8 | It depends on how `sbx` shares a host directory, which can change | Scenario Q6 on each `sbx` release |
| The source clone is never pruned | [WSB-008](2-sandbox.decisions.md#wsb-008) | Its size only grows, and any cleanup tool run on it can break every borrower | A supervised cleanup procedure for when nothing borrows |
| `sbx` changes between releases: the host ran 0.54.1 on 2026-11-30 and reports 0.55.0 on 2026-12-01 | All | A fact verified on one release may not hold on the next | The trial's checks repeated on the pinned release |
| The prototype names the kit by `:latest` and sets `agent: shell` beside the workload kit | [WSB-002](2-sandbox.decisions.md#wsb-002) | A moved tag changes every new sandbox, and the environment file names the wrong agent | A versioned kit reference, and `agent` set to the kit's name |

## 12. Glossary

| Term | Meaning |
| --- | --- |
| Base layer | noblefactor-engprod, registered with writ as `base`, from which `writ deploy` installs tools, packages, and star's GitHub extension |
| Borrowed object | A Git object read from the source clone, through Git's alternates, instead of being stored again |
| Designated permanent draft | A file a schedule marks as work to keep, whose every version the host retains |
| Gateway | A sandbox's one route to the control plane and the recovery service, on its own host, known in the sandbox as `workstation-gateway` |
| Protected worktree | A task's working files in the sandbox, whose Git index, refs, and recovery records the host owns |
| Recovery record | A retained version that the Owner can find and restore without the agent's index, branches, or stash list |
| Recovery service | The control plane's service on the sandbox host, `git-recovery`, that owns protected Git data and keeps recovery records |
| Run command | The host command that asks the control plane for a schedule's sandbox and uses the names it returns |
| Schedule key | `<github-account>/<repository>#<schedule>`, the identity of a Schedule issue |
| Shim | The kit's `git` command, which sends each Git operation to the recovery service |
| Source clone | The repository on the host that holds a repository's history once and is mounted read-only into sandboxes |
| Source mount | `/run/sandbox/source`, the source clone as the sandbox sees it |
| Start-up | The kit's commands that run inside the sandbox on every start, ending with a readiness report |
| Trusted Publisher | The service on the sandbox host that holds the agents' push credential and pushes authorized topic branches |

## 13. Delivery references

- Parent design and roadmap: [Agentic developer workstation](../agentic-developer-workstation.md), [Agentic developer workstation decisions](../agentic-developer-workstation.decisions.md), and [Agentic developer workstation roadmap](../../roadmaps/agentic-developer-workstation.md).
- Companion decision records: [Workstation sandbox decisions](2-sandbox.decisions.md).
- Sibling design: [Workstation control plane](1-control-plane.md) and [Workstation control plane decisions](1-control-plane.decisions.md).
- Earlier sandbox records: [SBX session deployment decisions](../agent-schedule/3-agent-sandbox.decisions.md).
- Kit: [Workstation sandbox kit](../../../kits/workstation/README.md), whose other files are on `feature/sandboxed-workstation`.
- Owning Epic, Feature, Schedule, and Tasks: [Epic: Agentic workstation integration (`NobleFactor/noblefactor-engprod#514`)](https://github.com/NobleFactor/noblefactor-engprod/issues/514), [Feature: Workstation sandbox design (`NobleFactor/noblefactor-engprod#648`)](https://github.com/NobleFactor/noblefactor-engprod/issues/648), [Schedule: workstation sandbox architecture (`NobleFactor/noblefactor-engprod#652`)](https://github.com/NobleFactor/noblefactor-engprod/issues/652), Step 1 [Draft the workstation sandbox architecture RFC and decision companion (`NobleFactor/noblefactor-engprod#649`)](https://github.com/NobleFactor/noblefactor-engprod/issues/649), Step 2 [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650), and Step 3 [Produce the workstation sandbox implementation roadmap (`NobleFactor/noblefactor-engprod#651`)](https://github.com/NobleFactor/noblefactor-engprod/issues/651).
- Plans: [Plan: Draft the workstation sandbox architecture RFC and decision companion](../../plans/doc/649-draft-sandbox-rfc.md) and [Plan: Reconcile the workstation sandbox design with the control plane and record its decisions](../../plans/doc/650-design-sandbox.md).
- Cooperating work: [The SBX environment: agents work in Docker SBX sandboxes, the main clones read-only (`NobleFactor/noblefactor-engprod#458`)](https://github.com/NobleFactor/noblefactor-engprod/issues/458).
