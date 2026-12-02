---
title: "Workstation sandbox decisions"
status: draft
created: 2026-12-01
updated: 2026-12-01
---

# Workstation sandbox decisions

[Design](2-sandbox.md) · [Control-plane decisions](1-control-plane.decisions.md) · [Parent workstation decisions](../agentic-developer-workstation.decisions.md)

These records follow the [decision-record standard](../../standards/documentation.md#decision-records). Every record is `proposed` for formal Owner review in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650). Direction the Owner gave during the sandbox trial is cited as evidence; it does not mark a record accepted before that review.

Three records meet proposed control-plane records: WSB-001 meets WCP-005, WSB-003 meets WCP-003, and WSB-006 meets WCP-006. Each says what it would change. None is marked as superseding, because the control-plane records are themselves proposed and each change is partial. WSB-010 proposes a path from a sandbox to the control plane, which the control-plane design on `develop` does not have.

These records cite the control-plane documents as they stand on `develop`. Their revision in progress under [Design the workstation control plane and record its decisions (`NobleFactor/noblefactor-engprod#644`)](https://github.com/NobleFactor/noblefactor-engprod/issues/644) changes several of them and adds WCP-008 and WCP-009. Codex compared the two designs on 2026-12-01; the [design](2-sandbox.md#11-risks-and-open-choices) lists the differences for Step 2 to settle.

"The trial" means the sandbox trial for `NobleFactor/noblefactor-engprod#551`, run on the Owner's Mac on 2026-11-30, and a throwaway clone-mode sandbox used the same day to test Git storage. The host ran `sbx` 0.54.1 that day. Dates are in Pacific time.

<a id="wsb-001"></a>

## 1. Give each schedule one sandbox and derive its names from the schedule key

A schedule has one sandbox. The run command derives the sandbox's name, its tunnel's name, and its workspace file's path from the schedule key, `<github-account>/<repository>#<schedule>`, and the host's name. Nobody supplies a name by hand. The sandbox is `<github-account>.<repository>.<schedule>`. The tunnel is `<schedule>-<first 16 hex digits of the SHA-256 of "<key>@<host name>">`. The workspace file is `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace`.

**Context and reasons:** The Owner wants every name to follow from the key. A key holds `/` and `#`, which neither `sbx` nor the VS Code CLI accepts in a name, so each name needs a rule. The dotted sandbox name reads as the key, and the Owner prefers it. It cannot also name the tunnel: the VS Code CLI allows a tunnel name of at most 20 characters, made of letters, digits, `-`, and `_`, and it lowercases the name. Inside a sandbox, `uname -n` returns the sandbox's name, so the kit's default, a tunnel named for the hostname, fails. The tunnel rule fits the limit for a three-digit schedule number, uses only lowercase hex digits and a hyphen, and differs between two hosts that run the same schedule. The workspace file sits in the account's directory beside the repositories it lists.

**Alternatives:** For the sandbox's name, [WCP-005](1-control-plane.decisions.md#5-define-deterministic-schedule-key-to-sandbox-and-tunnel-naming-rules) proposes lowercase letters, digits, and hyphens only, because `sbx --cloud` refuses periods and a dotted name is unsuitable as a hostname. For the tunnel, a name that spells out the repository would be readable but rarely fits 20 characters, and every tunnel name is visible in VS Code's tunnel list.

**Consequences:** Anyone can compute a schedule's names without a registry. The run command must compute them, because an `sbx` environment file cannot. A schedule that runs on two hosts has two tunnels, and renaming a host changes its tunnels' names. The tunnel rule as stated gives 21 characters for a four-digit schedule number, one more than the VS Code CLI allows, so the rule needs the Owner's choice of how the hash shortens. A dotted sandbox name cannot be used with `sbx --cloud`. This record would amend WCP-005: it keeps the derivation from the key, proposes the dotted sandbox name in place of the hyphen-only one, and replaces the tunnel rule.

**Evidence:** In the trial, `sbx` accepted the name `NobleFactor.noblefactor-engprod.551`, `uname -n` inside that sandbox returned it, and a tunnel named `551-8555f83c3d199326` connected once the Owner signed in (2026-11-30, VS Code CLI 1.148.0). The tunnel limits are in the VS Code CLI's source, [`cli/src/tunnels/dev_tunnels.rs`](https://github.com/microsoft/vscode/blob/main/cli/src/tunnels/dev_tunnels.rs), where `MAX_TUNNEL_NAME_LENGTH` is 20 (read 2026-11-29 and 2026-12-01). The Owner, 2026-11-29, of `NobleFactor.noblefactor-engprod.551`: "I prefer that name. It works as a microVM instance name in Docker, I think. It's not suitable for use as a hostname." The Owner, 2026-11-30: "I would like it to be true that all names are derived from NobleFactor/noblefactor-engprod#551," and, of the tunnel rule, "I like the tunnel name." The Owner chose the workspace file's directory the same day. Not verified: any name under `sbx --cloud`.

```yaml
id: "WSB-001"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-002"></a>

## 2. Make the workstation kit the sandbox's one workload and keep the sandbox running

The workstation kit is the sandbox's workload and names its agent, `workstation`. The four agent hosts are tools inside that workload, and anything else joins as a mixin. The kit declares `long-running@1`, so the sandbox keeps running after its last session ends. The kit's `lifecycle@1` start-up runs the sequence in the [design](2-sandbox.md#61-start-up) on every start.

**Context and reasons:** Docker allows one workload in a kit set and names the sandbox's agent after it. A sandbox with no attached session stops, which ended two device sign-ins during the trial. A schedule's sandbox must stay up between sessions, because its tunnel and its roles' sessions serve devices that come and go.

**Alternatives:** `sbx run --detach` also keeps a sandbox running and is set by the run command instead of the kit; Docker says it switches an existing sandbox to detached mode permanently. Holding a session open, as the trial did with a background `sbx exec`, is a workaround that fails when that session ends. Docker also documents its shell workload with tools added as mixins; the workstation kit was not tried as a mixin.

**Consequences:** The sandbox no longer stops by itself, so stopping an idle sandbox becomes the control plane's job. `long-running@1` needs `sbx` 0.47.0 or later, works for local sandboxes only, and takes effect when a sandbox is created. Four agent hosts in one workload go beyond the one agent per sandbox that Docker documents. An environment file must set `agent` to the kit's name; the prototype's sets `agent: shell` beside the workload kit.

**Evidence:** Docker's documentation, read 2026-12-01: [kit sets](https://docs.docker.com/ai/sandboxes/customize/author/kit-sets/) hold one workload, and a build fails when more than one kit is a workload; [using kits](https://docs.docker.com/ai/sandboxes/customize/use-kits/) sets `agent` to the workload's repository name; [kit capabilities](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/) lists `long-running@1` for local sandboxes from 0.47.0; [usage](https://docs.docker.com/ai/sandboxes/usage/#keep-a-sandbox-running-in-the-background) describes `--detach`. In the trial, a sandbox created from the kit's directory reported "Agent: workstation", and it stopped minutes after its last session (2026-11-30). The [prototype's environment file](https://github.com/NobleFactor/noblefactor-engprod/blob/be8d8cfbc11410a052f2eb0ab3984b6fda8347b6/sbxenv.yaml) shows the `agent: shell` setting. Not verified: `long-running@1` and `--detach` in a sandbox of ours.

```yaml
id: "WSB-002"
status: proposed
supersedes: []
proposed_by: "Claude Code"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-003"></a>

## 3. Build one repository in through clone mode and clone the rest from their origins

A sandbox gets exactly one repository through `sbx` clone mode. The host clone is mounted read-only at `/run/sandbox/source`, and `sbx` makes the working clone inside the sandbox. Start-up clones every other repository the schedule names from its origin URL into `/home/agent/Workspace/<github-account>/<repository>`. A local path given to the run command stands for its origin's URL. Agents make one worktree per task from these working clones. Schedules share a repository only read-only, through the source mount: no host directory is mounted writable, and every writable repository belongs to one schedule's sandbox. Two choices are open: which repository takes clone mode, and which host clone is its source.

**Context and reasons:** The Owner wants one repository on the host shared by every sandbox at no extra disk cost, and no agent able to change a host repository. Sharing a repository read-only across schedules is safe, because no schedule can change what another reads. Sharing one writable repository is not, for three reasons. Two schedules' agents would edit the same files, and one's change of branch would change the other's files. Branches, the stash list, and cleanup belong to the repository and not to a schedule, so one agent's deletion or pruning removes another schedule's work, and separate worktrees do not prevent that. A writable mount is also the host's own repository, whose configuration and hooks then run on the host as the Owner. `sbx` gives clone mode to the primary workspace only and mounts every extra workspace directly. A linked worktree writes into its repository's `.git` directory, so a read-only mount cannot hold the agents' worktrees; each needs a writable clone inside the sandbox. This answers the writable Git storage that [SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage) leaves open, with private clones.

**Alternatives:** Extra repositories could be mounted read-only and cloned inside the sandbox, which Docker allows, but the strength of a read-only extra mount against root in the sandbox is not verified, and the Owner chose one mechanism for all of them. Cloning every repository from GitHub with no mount was the Owner's choice on 2026-11-29, replaced on 2026-11-30 by the shared repository. For the clone-mode repository, the schedule's own repository starts fastest for the work at hand, while always using noblefactor-engprod fixes the base layer at the source mount for every schedule. For the source, the Owner's layer clone needs no second copy, but `sbx` writes a remote for each sandbox into its configuration and each sandbox starts from whatever it has checked out. A dedicated clone per repository, shared by the sandboxes, keeps the Owner's clone out of it at the cost of one more copy per repository on the host.

**Consequences:** Every sandbox needs a GitHub credential to clone and push. Each origin clone is a download and a full copy. Removing a sandbox drops every working clone, so work must be pushed or fetched first. The clone-mode working clone sits at the host clone's own path and is linked into `/home/agent/Workspace`. This record would amend [WCP-003](1-control-plane.decisions.md#3-model-workspace-as-a-top-level-resource-with-four-sbx-modes-and-git-isolation): a schedule's sandbox uses clone mode for one repository and clones made inside the sandbox for the rest, and it uses neither a writable mount nor a host worktree.

**Evidence:** Docker's [usage](https://docs.docker.com/ai/sandboxes/usage/#clone-mode) page, read 2026-12-01, states the clone-mode rules and that extra workspaces are always mounted directly. In the trial, the working clone sat at the host clone's own path and listed `/run/sandbox/source/.git/objects` as an alternate (2026-11-30). The Owner, 2026-11-30: "zero extra disk overhead and a single repository shared by all sandboxes on a host." The Owner, later that day: "we need just one builtin. that's fine. the run command will name the others," and "if someone gives a local path, then we get the origin's url and clone it. Otherwise, we expect you're giving us the origin's url." The Owner, 2026-12-01, reviewing this draft: "It's aok to share read-only repos across schedules. I think there are problems with sharing read-write repos across schedules." Not verified: whether root in a sandbox can write through a read-only extra mount, which this decision avoids.

```yaml
id: "WSB-003"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-004"></a>

## 4. Deploy noblefactor-engprod as the base layer at every start

Every sandbox holds noblefactor-engprod, and the run command never names it. Start-up registers it as writ's `base` layer and runs `writ deploy` on every start. The deployment installs the layer's commands, the packages its manifests name, and star's GitHub extension, and the layer's `docs` directory gives every role the engineering handbook. When noblefactor-engprod is the clone-mode repository, the layer is registered at `/run/sandbox/source` and agents cannot change it.

**Context and reasons:** The roles need the layer's tools and the handbook in every sandbox, whatever repository the schedule works in. In the trial, the role terminals failed because the sandbox's `star` had no `github` command: that command comes from the layer's extension, not from DevLore. writ exists to deploy a layer's files and packages, and it applies the layer directories whose selectors match the machine.

**Alternatives:** The prototype copies chosen layer files into the kit's image when the image is built, which leaves a sandbox's tools as old as its image and needs a rebuild for every layer change. Copying files into a running sandbox by hand was tried in the trial, and the Owner ruled it out. Registering the layer from a clone made inside the sandbox works for any schedule but leaves the tools and the handbook writable by agents.

**Consequences:** A sandbox's tools and handbook match the host clone's checked-out files at each start, so the branch checked out on the host clone decides what every sandbox runs. `writ deploy` needs the network for packages and adds time to each start. DevLore must be in the image, and the image no longer needs the layer files that the deployment provides. Start-up must choose how `writ deploy` treats a file that already exists.

**Evidence:** In the trial, `star github schedule get` failed with an unknown command, `github`, until the layer's extension was present, and `writ repo set base /run/sandbox/source`, run with the Owner's approval, linked writ's `base` layer to the source mount (2026-11-30). The extension is at `Home/common/.local/share/devlore/star/extensions/com.noblefactor.ops.GitHub` in this repository's layer. DevLore's [selectors guide](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/guides/selectors.md) gives the directories that apply on a Debian-lineage machine. The Owner, during the trial: "noblefactor-engprod is always installed. we should not need to specify that on the run command line." Not verified: a complete `writ deploy` inside a sandbox.

```yaml
id: "WSB-004"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-005"></a>

## 5. Do all set-up when the sandbox runs

One command on the host, given a schedule key and the schedule's other repositories, produces a working sandbox with no manual step other than signing in. The kit's image holds what is slow to install and changes rarely: the agent hosts, DevLore, the VS Code CLI, and `Start-AgentSession`. Everything that belongs to a schedule or changes often is done by the run command on the host or by the kit's start-up inside the sandbox. Start-up runs on every start and is safe to repeat.

**Context and reasons:** The Owner wants nothing done by hand. The trial needed manual steps to register the base layer, name the tunnel, write the workspace file, and sign in. Docker runs an environment file's host commands on the host and a kit's start-up inside the sandbox, so the work divides the same way: the host derives names and supplies credentials, and the sandbox deploys, clones, and starts the tunnel.

**Alternatives:** Building an image per schedule would put everything in place at build time, at the cost of a build for each schedule and stale tools. An environment file alone cannot derive the names. Documented manual steps, as in the prototype's README, depend on a person repeating them correctly for every sandbox.

**Consequences:** Start-up needs the network for GitHub, DevLore's release host, the package repositories, and the VS Code Server's hosts, so the kit's allow list must include them. A first start takes longer than later ones. Docker does not hold the agent's launch for start-up, so start-up must write a log and report a failed step. Sign-ins remain manual for a new sandbox unless WCP-006's choice keeps them across a replacement. This proposes the delivery mechanism that [SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials) asks for, apart from the sign-ins.

**Evidence:** The Owner, during the trial: "we must do all of what we need to do when we run the sandbox." Docker's [kit capabilities](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/), read 2026-12-01, say local start-up hooks run alongside the agent, rather than blocking its launch. The [prototype's README](https://github.com/NobleFactor/noblefactor-engprod/tree/be8d8cfbc11410a052f2eb0ab3984b6fda8347b6/kits/workstation) lists the manual steps. Not verified: the full sequence in one run.

```yaml
id: "WSB-005"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-006"></a>

## 6. Give every agent one GitHub identity that cannot approve pull requests

Every agent in every sandbox acts on GitHub as one identity that is not the Owner. It can push branches and open pull requests. It cannot satisfy the review a protected branch requires. No credential of the Owner's for GitHub's repositories enters a sandbox: SSH agent forwarding is off, and no token of the Owner's is stored for a sandbox. The identity's kind and the path its credential takes are open, between a machine user with an SSH key copied into the sandbox and a GitHub App whose token the host's proxy injects.

**Context and reasons:** The Owner relies on GitHub to protect what is pushed, and that holds only if no agent can act as the Owner. The branch rules require a pull request and a code owner's review, and the code owner is the Owner, so an approval by any other identity does not count. GitHub offers no permission that lets an identity open pull requests but not submit reviews; the rules make the agents' reviews ineffective. One identity for all agents keeps the count of keys or tokens at one, however many sandboxes exist.

**Alternatives:** The first is a machine user, `noblefactor-agents`, with one SSH key that the run command fetches from the vault and copies into the sandbox, used over `ssh.github.com` on port 443. This is the Owner's stated direction of 2026-11-30. It uses Git over SSH as the Owner does, and the transport is verified. The key is readable by every agent in the sandbox, it covers Git only, so `star` and `gh` need a token as well, and it puts a machine credential inside the sandbox, against [WCP-006](1-control-plane.decisions.md#6-separate-host-proxy-secret-injection-from-guest-subscription-sign-in-durability). The second is a GitHub App, which the Owner is evaluating. Its installation tokens last one hour and can be limited to named repositories and permissions when minted. `sbx` can store a host command as a secret's source, resolve it on the host, cache the result for 55 minutes by default, and inject it into requests to `github.com` and `api.github.com`, so the token never enters the sandbox and no scheduled job is needed. A scheduled job on the host that replaces a stored secret is the other way to refresh it. An App cannot use SSH. This alternative fits WCP-006. Forwarding the Owner's SSH agent was ruled out by the Owner, and a key per sandbox was set aside in favor of one.

**Consequences:** Only the Owner's review merges a change. The agents' identity can still force-push or delete any working branch it can push to, which bears on [WSB-009](#wsb-009). GitHub cannot tell one role or schedule from another, so branch names and pull request text carry that. The tunnel still signs in with the Owner's GitHub account, because a tunnel is registered to a user account.

**Evidence:** In the trial, `ssh -T -p 443 git@ssh.github.com` from the sandbox reached GitHub and showed GitHub's published ED25519 host key, so `sbx` passes SSH on port 443 through untouched (2026-11-30). With SSH agent forwarding set off and the `sbx` daemon restarted, `ssh-add -l` inside the sandbox could not reach an agent (2026-11-30). Docker's [credentials](https://docs.docker.com/ai/sandboxes/configuration/credentials/) page, read 2026-12-01, describes stored secrets, sources given by a command, the 55-minute cache, the `github` service's domains, and that a changed secret takes effect in a running local sandbox. This repository's [branch protection](../../github-branch-protection.md) record gives the rules. The Owner, 2026-11-29: "no agent will work as me in the sandbox." The Owner, 2026-11-30: "I am good with counting on github for remote protections. the key there is having a noblefactor-agents account used by all agents." The Owner, later that day: "we don't want passthrough we do need a key that is authorized on github. we can store and fetch it from a keyvault," and "I do not want agents to have PR approval rights." Not verified: a push over HTTPS with an injected token, `star` with an App's token, and a host command as the secret's source.

```yaml
id: "WSB-006"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-007"></a>

## 7. Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it

The sandbox runs a VS Code tunnel under its derived name. From any of the Owner's machines, VS Code opens the schedule's workspace file through the tunnel. Each agent's companion extension, for Claude Code, Codex, opencode, and agy, runs in the sandbox's VS Code Server and pairs with its agent inside the sandbox over loopback or a local socket. Start-up installs the extensions, and the kit's allow list includes the hosts the VS Code Server and the extensions download from. The sandbox publishes no port.

**Context and reasons:** The Owner works on one sandbox from at least three machines. Docker's documented editor route, Remote-SSH to `<name>.sbx`, ends at the `sbx` daemon on the host that runs the sandbox, so it serves that host only. A tunnel holds an outbound connection to a relay and serves any machine signed in to the account that registered it. Both routes run extensions inside the sandbox, which is where the agents are.

**Alternatives:** Remote-SSH alone follows Docker's documentation and serves one machine. Both routes can coexist: the tunnel for other machines and Remote-SSH on the host. A browser reaches the same tunnel at `vscode.dev` and is how an iPad would connect.

**Consequences:** The tunnel signs in with the Owner's GitHub account, and that sign-in sits in the sandbox where every agent can read it. A tunnel is beyond what Docker documents, so each `sbx` release needs a check. The tunnel's name shows in VS Code on every device. How each extension pairs with an agent whose session lives in a daemon, not in the editor's terminal, has to be shown for each agent host. This is one answer to the editor backend that [D2](../agentic-developer-workstation.decisions.md#d2) leaves open.

**Evidence:** In the trial, the tunnel connected and the Owner opened the workspace through it (2026-11-30). Docker's [VS Code](https://docs.docker.com/ai/sandboxes/integrations/vscode/) page, read 2026-12-01, describes Remote-SSH, with extensions running inside the sandbox. The Owner, 2026-11-30: "I work from at least three machines and want to work on the same sandbox from every machine." The specifics in the Owner's elaboration of 2026-11-30 are unverified and are listed as checks V1 to V8 in the [design](2-sandbox.md#56-editor-access-and-vs-code-integration).

```yaml
id: "WSB-007"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-008"></a>

## 8. Sync the shared repository at minimal size and never prune the host clone

To sync a branch of the clone-mode repository, pull it from GitHub into the host clone, then, in each sandbox's working clone, pull it from `/run/sandbox/source` and run `git gc`. The host clone sets `gc.pruneExpire never`. Nothing runs `git gc --prune=now`, `git prune`, or `git repack -a -d` on the host clone while a sandbox borrows from it.

**Context and reasons:** The Owner wants the shared repository to cost no extra disk. `sbx` makes the working clone with a full copy of the host clone's objects and an alternate that points at them. A later pull stores nothing the host clone already holds, and `git gc` in the working clone drops its copies of objects the host clone holds. The cost of borrowing is that the host clone must never delete an object a sandbox still uses. Git deletes unreachable objects that are older than two weeks during routine garbage collection unless `gc.pruneExpire` is `never`.

**Alternatives:** Leaving the clean-up to `git gc --auto` in the sandbox rarely repacks everything, so the copies stay. Pulling from GitHub inside the sandbox works, but the sandbox stores whatever the host clone lacks until the host pulls and the sandbox runs `git gc`. Docker's `clone.originFromSource` setting points the working clone's `origin` at the source mount, so a plain pull reads from the host; the GitHub remote then needs another name. Git's default pruning deleted a borrowed commit in the trial.

**Consequences:** The host clone's size only grows, and cleaning it needs a supervised step when no sandbox borrows from it. Any cleanup tool run on the host clone can break every sandbox that shares it. A working clone that has lost a borrowed object cannot fetch until its broken branch is deleted. The sync is two commands per sandbox, which the run command or the control plane can run.

**Evidence:** Tests in a throwaway clone-mode sandbox on 2026-11-30, with `sbx` 0.54.1, at the Owner's request. The working clone started at 7,848 KiB against the source's 7,832 KiB; pulling a 2 MB commit from the source mount added nothing; and `git gc` cut the working clone's own storage to 24 KiB with all history readable. With Git's defaults on the host, deleting a branch the sandbox had pulled, ageing its objects past two weeks, and running a plain `git gc` deleted the commit, and the sandbox's branch and every later fetch failed until that branch was deleted. With `gc.pruneExpire never`, the same steps kept the commit; a hand-run `git gc --prune=now` still deleted it. The trial's working clone of this repository held 18,712 KiB before any `git gc`. Git's [configuration reference](https://git-scm.com/docs/git-config) defines `gc.pruneExpire`. The Owner stated the two sync steps on 2026-11-30 and said they are needed every time the repositories are brought in sync at minimal size.

```yaml
id: "WSB-008"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-009"></a>

## 9. Keep staged, committed, stashed, and pushed work recoverable outside the agent's reach

Once a stage, commit, stash, or push succeeds in a schedule's worktree, the Owner can restore what it captured, even after the agent amends, resets, drops, force-pushes, or deletes it. The copy that allows this lives where no agent can change it. This record proposes the requirement. The mechanism is open: the rest of the design covers pushes to protected branches and commits the host has fetched, and nothing yet covers stages, stashes, commits made between fetches, or working branches on GitHub.

**Context and reasons:** The Owner's stated requirement: "I can let a sandboxed agent run Git commands and trust that anything it stages, commits, stashes, or pushes remains recoverable, even if the agent later overwrites or deletes it." Every agent runs as `agent` with sudo, so nothing inside the sandbox can hold the protected copy. A host fetch from the sandbox brings branch commits but neither the index nor the stash list. GitHub's rules protect four branch patterns and leave working branches to whoever can push them. Removing a sandbox drops its clones.

**Alternatives:** The research report on Git data protection in Docker Sandboxes, revised 2026-11-30 and held outside this repository, proposes that a service on the host own the index and the refs for each worktree and retain each operation's result before it reports success. That covers all four events, and it requires every command line and editor that writes through Git to use the service. A scheduled host fetch of every sandbox's branches is cheap, but an agent can commit and amend, or stash and drop, between two fetches. Hooks or wrappers inside the sandbox are familiar to use, and root in the sandbox can write around them. A GitHub ruleset that refuses force pushes and deletion on the agents' working branches would cover pushes there and nothing local; it has not been tried. GitHub also keeps a pull request's last head after its branch is deleted, which may cover deletion once a pull request exists; that was not tested either.

**Consequences:** Until a mechanism is accepted, the requirement is met only in part: for pushed work once it merges into a protected branch, and for commits once the host has fetched them. Recovery copies grow without limit until the Owner expires them. The choice interacts with [WSB-003](#wsb-003), because a dedicated host clone can hold recovery refs apart from the Owner's work, and with [WSB-006](#wsb-006), which decides who can push. It adds to WCP-003's guard, which refuses a removal that would lose unpushed commits but does not retain earlier versions.

**Evidence:** The report's disposable tests with Git 2.56.1 restored staged content, a commit replaced by an amend, dropped stashes, and replaced or deleted pushes from a separate repository. They ran as one user and did not test a boundary between host and sandbox. In the trial, `sbx` kept the refs under `refs/sandboxes/<name>/` that the host had fetched, and removed and restored the `sandbox-<name>` remote as the sandbox stopped and started (2026-11-30). This repository's [branch protection](../../github-branch-protection.md) record lists the protected patterns. Not verified: any mechanism for stages and stashes across the sandbox's boundary.

```yaml
id: "WSB-009"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T11:20:17-08:00"
```

<a id="wsb-010"></a>

## 10. Give each sandbox one channel to the control plane, through its own host

A sandbox reaches the control plane at one address, a port on its own host, wherever the control plane runs. The control plane keeps a listener at that port on every host that runs sandboxes, and the listener passes on what it cannot answer itself. Every service that a sandbox must ask the host for uses this one channel. Docker's proxy stays the only way out of a sandbox: the control plane sets its rules and its secrets, and credentials for GitHub and the model services stay with the proxy's injection.

**Context and reasons:** The Owner wants a sandbox to reach the control plane wherever the control plane runs, and sees the proxy on the host as logically the control plane. All outbound traffic from a sandbox passes that proxy, and a sandbox can reach neither another sandbox nor the host's network. Docker documents one exception that fits: a service on the sandbox's own host, at `host.docker.internal:<port>`, once a rule allows it. The proxy is Docker's code, so the control plane can configure it and cannot add logic to it; the control plane's own logic has to sit behind it. Two parts of the design need a sandbox to call out. Retaining Git work on the host as each operation succeeds needs it ([WSB-009](#wsb-009)). The control plane's design has a role's launcher inside the sandbox call the control plane to find its session. On `develop`, its table of hops includes no path from inside a sandbox. Its revision in progress under `#644` proposes one in WCP-008: the control plane on the sandbox host, and a link bound to the VM's identity.

**Alternatives:** A sandbox could call the control plane at its own network address. That puts the address inside the sandbox, needs a rule that opens the Owner's network or the internet to it, and changes whenever the control plane moves. The control plane could drive everything from the host with `sbx exec` and let the sandbox call nothing. That serves starting and stopping, and it cannot serve a call the sandbox starts, such as a Git operation that must be retained before it reports success. Each service could have its own port or host, which multiplies the rules and the identities to manage.

**Consequences:** A sandbox needs one more rule and no route to any other machine, and the control plane can move without a change inside any sandbox. Every agent in a sandbox can use the channel, so it may offer only what is safe for any agent to call: it stores and it answers, and it never deletes or returns a secret. The listener must know which sandbox is calling. The proxy injects credentials only into HTTPS requests, so a plain call to a port on the host carries none; a rule scoped to one sandbox, with a port or a path of its own, is the candidate. Work that cannot wait, such as retaining Git work, has to finish on the sandbox's own host. The two designs have to settle on one route. Step 2 decides the transport, which calls may be passed on to another machine, how the host refuses a VM that has been replaced, and where the allow rule sits in the egress policy of WCP-007 in the [control-plane decisions](1-control-plane.decisions.md). A cloud sandbox has no host of ours, so the channel does not exist there.

**Evidence:** Docker's documentation, read 2026-12-01: [network isolation](https://docs.docker.com/ai/sandboxes/security/isolation/#network-isolation) says all outbound TCP traffic passes a proxy on the host and that sandboxes cannot communicate with each other or share a network with the host; [accessing host services from a sandbox](https://docs.docker.com/ai/sandboxes/workflows/development/#accessing-host-services-from-a-sandbox) gives `host.docker.internal` and the rule for `localhost:<port>`; [credentials](https://docs.docker.com/ai/sandboxes/configuration/credentials/) says injection needs HTTPS. The help for `sbx policy allow network` on the Owner's Mac, `sbx` 0.55.0, says `--sandbox` scopes a rule to one sandbox and that HTTP rules take a method and a path. The [control plane's design](1-control-plane.md#61-startup-and-attachment-i1-i2-and-eight-startup-combinations) has the launcher's calls. The Owner, 2026-12-01: "The host-side proxy is logically the control plane. It should be true that a sandbox can reach the control plane wherever the control plane runs," and "We might maintain a dedicated channel for this and--maybe--other services." Not verified: a call from a sandbox of ours to a port on its host, a rule scoped to one sandbox as the caller's identity, and a relay from the host to a control plane on another machine.

```yaml
id: "WSB-010"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T12:46:35-08:00"
```
