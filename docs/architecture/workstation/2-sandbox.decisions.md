---
title: "Workstation sandbox decisions"
status: draft
created: 2026-12-01
updated: 2026-12-03
---

# Workstation sandbox decisions

[Design](2-sandbox.md) · [Control-plane decisions](1-control-plane.decisions.md) · [Parent workstation decisions](../agentic-developer-workstation.decisions.md)

These records follow the [decision-record standard](../../standards/documentation.md#decision-records). Every record is `proposed` for the Owner's disposition in [Design the workstation sandbox and record its decisions (`NobleFactor/noblefactor-engprod#650`)](https://github.com/NobleFactor/noblefactor-engprod/issues/650). Direction the Owner has given is cited as evidence; it does not mark a record accepted before that disposition.

This revision follows the drafting basis the Owner set on 2026-12-01, after Codex compared the sandbox design with the control plane's. Each record keeps its identifier. "The Step 1 draft" means the draft of 2026-12-01 that pull request `#654` merged as `e60dae1`. Where a record now says something different from it, the earlier direction is kept among its alternatives with its date. Each record names the control-plane records that own the other side of its interface; those are in the [control-plane decisions](1-control-plane.decisions.md). Pull request `#653` merged the second round of that document's revision, with all nine records, and pull request `#656` merged the later rounds, which this document relies on.

"The trial" means the sandbox trial for `NobleFactor/noblefactor-engprod#551`, run on the Owner's Mac on 2026-11-30, and a throwaway clone-mode sandbox used the same day to test Git storage. The host ran `sbx` 0.54.1 that day. Dates are in Pacific time.

<a id="wsb-001"></a>

## 1. Give each schedule one sandbox and take its names from the schedule

A schedule has one sandbox. Locally the sandbox is named `<github-account>.<repository>.<schedule>`. With `sbx --cloud` it takes a portable name of lowercase letters, digits, and hyphens, which the control plane generates. The control plane derives the tunnel's name from the schedule and the editor backend, keeps it within 20 characters, reserves it with the tunnel service, and returns it; the run command uses that name and computes none itself. The workspace file is `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace`. Nobody supplies a name by hand.

**Context and reasons:** The Owner wants every name to follow from the schedule key and prefers the dotted sandbox name, which reads as the key. A key holds `/` and `#`, which neither `sbx` nor the VS Code CLI accepts. The VS Code CLI allows a tunnel name of at most 20 characters, made of letters, digits, `-`, and `_`, and it lowercases the name, so the sandbox's name cannot serve as the tunnel's. A tunnel's name also has to be unique in the tunnel service under the Owner's account, and a schedule can have more than one editor backend. Only the host can check a name against what is already registered, so the host derives and reserves it.

**Alternatives:** The Step 1 draft had the run command compute the tunnel's name as the schedule number and 16 hex digits of a hash of the key and the host's name, which the Owner liked on 2026-11-30. That rule gives 21 characters for a four-digit schedule number, and it gives two editor backends of one schedule the same name, so this revision replaces it. Naming the tunnel after the sandbox fails on the limit and on the periods. A hyphen-only sandbox name everywhere would work with `sbx --cloud` and loses the name the Owner prefers locally.

**Consequences:** The run command depends on the control plane for the tunnel's name. A sandbox created again gets the same names, because the reservation outlives the VM. Each independent backend has its own tunnel name, and devices that share the default backend share one. The kit's tunnel command is given the reserved name, since `uname -n` inside a sandbox returns the sandbox's name. This record relies on WCP-005, which owns the tunnel's rule and its reservation.

**Evidence:** In the trial, `sbx` accepted the name `NobleFactor.noblefactor-engprod.551`, `uname -n` inside that sandbox returned it, and a tunnel under a 20-character name connected once the Owner signed in (2026-11-30, VS Code CLI 1.148.0). The tunnel limits are in the VS Code CLI's source, [`cli/src/tunnels/dev_tunnels.rs`](https://github.com/microsoft/vscode/blob/main/cli/src/tunnels/dev_tunnels.rs), where `MAX_TUNNEL_NAME_LENGTH` is 20 (read 2026-11-29 and 2026-12-01). The Owner, 2026-11-29, of `NobleFactor.noblefactor-engprod.551`: "I prefer that name." The Owner, 2026-11-30: "I would like it to be true that all names are derived from NobleFactor/noblefactor-engprod#551." The Owner, 2026-12-01: "Keep dotted local sandbox names and use the portable hyphenated name for `sbx --cloud`. The run command consumes the tunnel name the host reserves." Codex's review of 2026-12-01 found the two defects in the Step 1 rule. Not verified: a schedule numbered 1000, a name under `sbx --cloud`, and a name already registered with the tunnel service.

```yaml
id: "WSB-001"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-002"></a>

## 2. Make the workstation kit the sandbox's one workload and keep the sandbox running

The workstation kit is the sandbox's workload and names its agent, `workstation`. The four agent hosts are tools inside that workload, and anything else joins as a mixin. The kit declares `long-running@1`, so the sandbox keeps running after its last session ends; the control plane, not the kit, stops a sandbox that has passed the Owner's idle timeout. The kit's `lifecycle@1` start-up runs the sequence in the [design](2-sandbox.md#61-start-up) on every start. The kit's allow list is an input to the control plane's egress policy.

**Context and reasons:** Docker allows one workload in a kit set and names the sandbox's agent after it. A sandbox with no attached session stops, which ended two device sign-ins during the trial. A schedule's sandbox must stay up between sessions, because its tunnel and its roles' sessions serve devices that come and go. Staying up after the last viewer leaves and stopping after a period of no use are different things, and only the second is a decision about the Owner's resources. Egress policy has one owner, the control plane, so the kit states what it needs and does not rank it.

**Alternatives:** `sbx run --detach` also keeps a sandbox running and is set when the sandbox is created instead of in the kit; Docker says it switches an existing sandbox to detached mode permanently. Holding a session open, as the trial did with a background `sbx exec`, is a workaround that fails when that session ends. Docker also documents its shell workload with tools added as mixins; the workstation kit was not tried as a mixin.

**Consequences:** The sandbox no longer stops by itself. `long-running@1` needs `sbx` 0.47.0 or later, works for local sandboxes only, and takes effect when a sandbox is created. Four agent hosts in one workload go beyond the one agent per sandbox that Docker documents. An environment file must set `agent` to the kit's name; the prototype's sets `agent: shell` beside the workload kit. A change to the kit's allow list takes a new sandbox, because the control plane treats the kit as fixed for a sandbox's life. This record relies on WCP-007 for the policy's order of precedence.

**Evidence:** Docker's documentation, read 2026-12-01: [kit sets](https://docs.docker.com/ai/sandboxes/customize/author/kit-sets/) hold one workload, and a build fails when more than one kit is a workload; [using kits](https://docs.docker.com/ai/sandboxes/customize/use-kits/) sets `agent` to the workload's repository name; [kit capabilities](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/) lists `long-running@1` for local sandboxes from 0.47.0; [usage](https://docs.docker.com/ai/sandboxes/usage/#keep-a-sandbox-running-in-the-background) describes `--detach`. In the trial, a sandbox created from the kit's directory reported "Agent: workstation", and it stopped minutes after its last session (2026-11-30). The [prototype's environment file](https://github.com/NobleFactor/noblefactor-engprod/blob/be8d8cfbc11410a052f2eb0ab3984b6fda8347b6/sbxenv.yaml) shows the `agent: shell` setting. Not verified: `long-running@1` and `--detach` in a sandbox of ours.

```yaml
id: "WSB-002"
status: proposed
supersedes: []
proposed_by: "Claude Code"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-003"></a>

## 3. Keep each protected worktree's Git data on the host, and put only its working files in the sandbox

For each protected worktree, in the primary repository and in every other writable repository a schedule uses, the recovery service on the sandbox host owns the index, the refs, and the recovery records. The sandbox holds a protected worktree's working files only, in a writable workspace that the host controls and that belongs to that schedule alone, with no `.git` directory or pointer beside them. An agent edits those files through that mount and uses Git through the two supported clients, the kit's `git` shim and VS Code's `git.path`. Any other Git client finds no repository around a protected worktree's files, so it can neither change the protected index or refs nor report a protected change as done. The primary repository's source is mounted read-only at `/run/sandbox/source` through `sbx` clone mode. The separate clone that `sbx` makes from it is on the sandbox's own disk and is not protected: any Git client can operate in it, and nothing done there is protected work. Other repositories are named by origin URL, a local path standing for its origin's URL, and the recovery service clones them on the host. Three points are open: which repository is the primary, how the clone that `sbx` makes is used, and whether a worktree can be attached to a running sandbox.

**Context and reasons:** Every agent in a sandbox holds sudo, so a repository inside the sandbox can be rewritten by any of them, and a stage or a stash that exists only there can be destroyed before anyone copies it. Keeping a protected worktree's Git data on the host is what lets the host keep a copy before an operation reports success. The read-only source through clone mode is the one mount that `sbx` promises is read-only to root in the sandbox, so the primary repository keeps it. Schedules may share a repository read-only, because no schedule can change what another reads. They may not share a writable one: two schedules' agents would edit the same files, branches and the stash list belong to the repository and not to a schedule, and a writable mount of the host's own repository lets its configuration and hooks run on the host as the Owner.

**Alternatives:** The Step 1 draft made writable clones inside the sandbox the place where Git work happens, one through clone mode and the rest cloned from their origins inside the sandbox, as the Owner directed on 2026-11-30. This revision replaces that, because nothing inside a sandbox can protect a stage or a stash. Cloning every repository from GitHub with no mount was the Owner's choice on 2026-11-29, replaced on 2026-11-30 by the shared repository. A host worktree, or a direct mount with a writable `.git`, gives agents the host's refs, configuration, and hooks. For the primary, the schedule's own repository starts fastest for the work at hand, while always using noblefactor-engprod fixes the base layer at the source mount for every schedule.

**Consequences:** Every protected Git operation depends on the gateway and the recovery service; when the host cannot keep a copy, the operation is refused. Removing a sandbox no longer removes protected work. The source is a clone the host keeps for sandboxes, separate from the Owner's own checkout, so a sandbox no longer follows whatever the Owner has checked out. The clone that `sbx` makes from the source is still there and is not protected, so the kit has to keep work out of it. This answers the writable Git storage that [SBX-004](../agent-schedule/3-agent-sandbox.decisions.md#4-classify-durable-state-and-writable-git-storage) leaves open. It relies on WCP-003, which owns the kinds of workspace and which of them may hold protected work, and on WCP-009.

**Evidence:** Docker's [usage](https://docs.docker.com/ai/sandboxes/usage/#clone-mode) page, read 2026-12-01, states the clone-mode rules and that extra workspaces are mounted from the host. In the trial, the clone `sbx` made sat at the source's own path and listed `/run/sandbox/source/.git/objects` as an alternate (2026-11-30). The Owner, 2026-11-30: "zero extra disk overhead and a single repository shared by all sandboxes on a host," and "if someone gives a local path, then we get the origin's url and clone it. Otherwise, we expect you're giving us the origin's url." The Owner, 2026-12-01, on sharing: "It's aok to share read-only repos across schedules. I think there are problems with sharing read-write repos across schedules." The Owner, 2026-12-01, on this basis: "For the primary repo and every additional writable task repo, the sandbox host owns the index, refs and recovery records. The kit `git` shim and VS Code `git.path` are the supported paths. An unsupported client must be unable to report a successful protected mutation." Not verified: that refusal, and a worktree attached to a running sandbox, both on the pinned `sbx` release.

```yaml
id: "WSB-003"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-004"></a>

## 4. Deploy noblefactor-engprod as the base layer at every start

Every sandbox holds noblefactor-engprod, and the run command never names it. Start-up registers it as writ's `base` layer and runs `writ deploy` on every start. The deployment installs the layer's commands, the packages its manifests name, and star's GitHub extension, and the repository's `docs` directory gives every role the engineering handbook. When noblefactor-engprod is the primary repository, the layer is registered at `/run/sandbox/source` and agents cannot change it. Start-up reports the commit it deployed from.

**Context and reasons:** The roles need the layer's tools and the handbook in every sandbox, whatever repository the schedule works in. In the trial, the role terminals failed because the sandbox's `star` had no `github` command: that command comes from the layer's extension, not from DevLore. writ exists to deploy a layer's files and packages, and it applies the layer directories whose selectors match the machine. Reporting the commit lets anyone trace a sandbox's tools to a revision.

**Alternatives:** The prototype copies chosen layer files into the kit's image when the image is built, which leaves a sandbox's tools as old as its image and needs a rebuild for every layer change. Copying files into a running sandbox by hand was tried in the trial, and the Owner ruled it out. Registering the layer from a repository inside the sandbox that agents can write leaves the tools and the handbook open to change.

**Consequences:** A sandbox's tools and handbook match the source clone's files at each start, so the revision the host keeps in the source clone decides what every sandbox runs. `writ deploy` needs the network for packages and adds time to each start. DevLore must be in the image, and the image no longer needs the layer files that the deployment provides. Start-up must choose how `writ deploy` treats a file that already exists. This record relies on WCP-005 for the readiness report that carries the commit.

**Evidence:** In the trial, `star github schedule get` failed with an unknown command, `github`, until the layer's extension was present, and `writ repo set base /run/sandbox/source`, run with the Owner's approval, linked writ's `base` layer to the source mount (2026-11-30). The extension is at `Home/common/.local/share/devlore/star/extensions/com.noblefactor.ops.GitHub` in this repository's layer. DevLore's [selectors guide](https://github.com/NobleFactor/devlore-cli/blob/develop/docs/guides/selectors.md) gives the directories that apply on a Debian-lineage machine. The Owner, during the trial: "noblefactor-engprod is always installed. we should not need to specify that on the run command line." Not verified: a complete `writ deploy` inside a sandbox.

```yaml
id: "WSB-004"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-005"></a>

## 5. Do all set-up when the sandbox runs, and report when it is ready

One command on the host, given a schedule key and the schedule's other repositories, produces a working sandbox with no manual step other than signing in. The kit's image holds what is slow to install and changes rarely: the agent hosts, DevLore, the VS Code CLI, and `Start-AgentSession`. Everything that belongs to a schedule or changes often is done by the control plane on the host or by the kit's start-up inside the sandbox. Start-up runs on every start, is safe to repeat, and ends by reporting readiness: the commit of the base layer it deployed, its tool versions, and where its log is, or the step that failed. Protected work waits for that report after every start.

**Context and reasons:** The Owner wants nothing done by hand. The trial needed manual steps to register the base layer, name the tunnel, write the workspace file, and sign in. Docker runs a kit's start-up inside the sandbox alongside the agent and does not hold the agent's launch for it, so a role could otherwise begin protected work before the shim is in place or the base layer is deployed. A report is the only way the rest of the system can know that start-up finished, and with what.

**Alternatives:** Building an image per schedule would put everything in place at build time, at the cost of a build for each schedule and stale tools. An environment file alone cannot derive the names. Documented manual steps, as in the prototype's README, depend on a person repeating them correctly for every sandbox. Assuming that start-up has finished by the time a role opens fails whenever a hook is slow.

**Consequences:** Start-up needs the network for GitHub, DevLore's release host, the package repositories, and the VS Code Server's hosts, so the kit's allow list must include them. A first start takes longer than later ones. A role's terminal that opens before the sandbox is ready is told to wait. Sign-ins remain manual for a new sandbox unless WCP-006's choice keeps them across a replacement. This proposes the delivery mechanism that [SBX-005](../agent-schedule/3-agent-sandbox.decisions.md#5-trust-and-credentials) asks for, apart from the sign-ins. It relies on WCP-005, which owns the readiness status, and on WCP-006, which owns whether sign-ins persist.

**Evidence:** The Owner, during the trial: "we must do all of what we need to do when we run the sandbox." The Owner, 2026-12-01: "Gate protected work on readiness after each start." Docker's [kit capabilities](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/), read 2026-12-01, say local start-up hooks run alongside the agent, rather than blocking its launch. The [prototype's README](https://github.com/NobleFactor/noblefactor-engprod/tree/be8d8cfbc11410a052f2eb0ab3984b6fda8347b6/kits/workstation) lists the manual steps. Not verified: the full sequence in one run, and a start-up hook that fails.

```yaml
id: "WSB-005"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-006"></a>

## 6. Give every agent one GitHub identity that cannot approve, and keep its push credential on the host

Every agent in every sandbox acts on GitHub as one identity that is not the Owner, `noblefactor-agents`. Under it, agents push authorized topic branches and open pull requests. It cannot satisfy the review a protected branch requires. Only the Trusted Publisher on the sandbox host holds the credential that pushes: no key is in a sandbox, and the proxy injects no credential into a push a sandbox sends itself. `star` and `gh` in the sandbox get a narrow path for authorized issue, schedule, and pull request operations. The transport of that path is open, between a token the proxy injects that cannot write repository contents and requests the gateway carries. No credential of the Owner's for GitHub's repositories enters a sandbox.

**Context and reasons:** The Owner relies on GitHub to protect what is pushed, which holds only if no agent can act as the Owner. The branch rules require a pull request and a code owner's review, and the code owner is the Owner, so an approval by any other identity does not count. A credential that an agent can use, whether it sits in the sandbox or is injected by the proxy, lets that agent force-push or delete any working branch the identity can push, since GitHub protects only four branch patterns. Hiding a token from the sandbox does not change that: the proxy performs what the sandbox asks. Keeping the push with a publisher on the host means every push is checked against the Owner's grant and kept before it is sent.

**Alternatives:** The Step 1 draft recorded two forms, both replaced here. One was a machine user's SSH key fetched from the vault and copied into the sandbox, used over `ssh.github.com` on port 443, which was the Owner's direction on 2026-11-30. The other was a GitHub App's token that the proxy injects into pushes. Either gives agents a push they can use without a grant. Forwarding the Owner's SSH agent was ruled out by the Owner. Which kind of credential the publisher itself holds, a key or an App's token, is the control plane's choice.

**Consequences:** Only the Owner's review merges a change, and only a push the Owner granted reaches GitHub. A sandbox that runs `git push` to GitHub directly is refused. GitHub cannot tell one role or schedule from another, so branch names and pull request text carry that. The tunnel still signs in with the Owner's GitHub account, and the agents' subscriptions stay separate sign-ins. This record relies on WCP-006 for credential custody and on WCP-009 for the publisher and its grants.

**Evidence:** In the trial, `ssh -T -p 443 git@ssh.github.com` from the sandbox reached GitHub and showed GitHub's published ED25519 host key, and with SSH agent forwarding set off and the `sbx` daemon restarted, `ssh-add -l` inside the sandbox could not reach an agent (2026-11-30). Docker's [credentials](https://docs.docker.com/ai/sandboxes/configuration/credentials/) page, read 2026-12-01, describes stored secrets and the domains the `github` service is injected into. This repository's [branch protection](../../github-branch-protection.md) record gives the rules. The Owner, 2026-11-29: "no agent will work as me in the sandbox." The Owner, 2026-11-30: "I do not want agents to have PR approval rights." The Owner, 2026-12-01: "Agents can still push authorized topic branches and open PRs as `noblefactor-agents`. Only the host Trusted Publisher holds the push credential. Guest `star` and `gh` get a narrow path for authorized metadata operations. Leave the choice of that transport open for disposition." Not verified: either transport for `star` and `gh`, and the identity GitHub records for a publisher's push.

```yaml
id: "WSB-006"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-007"></a>

## 7. Reach the sandbox through a VS Code tunnel and run each agent's editor integration inside it

The sandbox runs a VS Code tunnel under the name the control plane reserved. From any of the Owner's machines, VS Code opens the schedule's workspace file through the tunnel. A schedule has one editor backend by default, which devices share; a device that needs its own gets a separate backend with its own tunnel name. Each agent's companion extension, for Claude Code, Codex, opencode, and agy, runs in the sandbox's VS Code Server and pairs with its agent inside the sandbox over loopback or a local socket. The editor's source control uses the kit's `git` shim through `git.path`. Start-up installs the extensions, and the kit's allow list includes the hosts the VS Code Server and the extensions download from. The sandbox publishes no port.

**Context and reasons:** The Owner works on one sandbox from at least three machines. Docker's documented editor route, Remote-SSH to `<name>.sbx`, ends at the `sbx` daemon on the host that runs the sandbox, so it serves that host only. A tunnel holds an outbound connection to a relay and serves any machine signed in to the account that registered it. Both routes run extensions inside the sandbox, which is where the agents are. Pointing the editor's Git at the shim keeps its staging and committing on the same protected path as the command line.

**Alternatives:** Remote-SSH alone follows Docker's documentation and serves one machine. Both routes can coexist: the tunnel for other machines and Remote-SSH on the host. A browser reaches the same tunnel at `vscode.dev` and is how an iPad would connect.

**Consequences:** The tunnel signs in with the Owner's GitHub account, and that sign-in sits in the sandbox where every agent can read it; its scope is to be read from a signed-in sandbox. A tunnel is beyond what Docker documents, so each `sbx` release needs a check. How each extension pairs with an agent whose session lives in a daemon, not in the editor's terminal, has to be shown for each agent host. This is one answer to the editor backend that [D2](../agentic-developer-workstation.decisions.md#d2) leaves open. It relies on WCP-005 for backends and tunnel names and on WCP-006 for the sign-in's custody.

**Evidence:** In the trial, the tunnel connected and the Owner opened the workspace through it (2026-11-30). Docker's [VS Code](https://docs.docker.com/ai/sandboxes/integrations/vscode/) page, read 2026-12-01, describes Remote-SSH, with extensions running inside the sandbox. The Owner, 2026-11-30: "I work from at least three machines and want to work on the same sandbox from every machine." The specifics in the Owner's elaboration of 2026-11-30 are unverified and are listed as checks V1 to V8 in the [design](2-sandbox.md#56-editor-access-and-vs-code-integration). Not verified: two devices on one backend, and a second independent backend.

```yaml
id: "WSB-007"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-008"></a>

## 8. Store shared history once and never prune it

A repository's history is stored once on the host, in its source clone. The recovery service's data for each protected worktree borrows from that clone, and so does the clone `sbx` makes in each sandbox. The source clone sets `gc.pruneExpire never`. Nothing runs `git gc --prune=now`, `git prune`, or `git repack -a -d` on it while anything borrows from it. That rule is kept separate from how long recovery records are retained. To bring the clone `sbx` made up to date at minimal size, the host pulls the branch into the source clone, and the sandbox pulls it from `/run/sandbox/source` and runs `git gc`.

**Context and reasons:** The Owner wants the shared repository to cost no extra disk. Borrowing objects through Git's alternates gives that, and its cost is that the lender must never delete an object a borrower still uses. Git deletes unreachable objects older than two weeks during routine garbage collection unless `gc.pruneExpire` is `never`. With the Git data of every schedule on the host, the borrowing happens there as well as in the sandbox, and the same rule protects both.

**Alternatives:** Leaving the clean-up of the sandbox's clone to `git gc --auto` rarely repacks everything, so its copies stay. Pulling from GitHub inside the sandbox works, but the sandbox stores whatever the source lacks until the host pulls and the sandbox runs `git gc`. Docker's `clone.originFromSource` setting points that clone's `origin` at the source mount. Git's default pruning deleted a borrowed commit in the trial.

**Consequences:** The source clone's size only grows, and cleaning it needs a supervised step when nothing borrows from it. Any cleanup tool run on it can break every borrower. A borrower that has lost an object cannot fetch until its broken branch is deleted. The trial's sizes were measured on a clone whose Git data was in the sandbox, so a schedule's cost on the host needs its own measurement. This record relies on WCP-003 and WCP-009, which own the source clone and the recovery store.

**Evidence:** Tests in a throwaway clone-mode sandbox on 2026-11-30, with `sbx` 0.54.1, at the Owner's request. The clone started at 7,848 KiB against the source's 7,832 KiB; pulling a 2 MB commit from the source mount added nothing; and `git gc` cut the clone's own storage to 24 KiB with all history readable. With Git's defaults on the host, deleting a branch the sandbox had pulled, ageing its objects past two weeks, and running a plain `git gc` deleted the commit, and the sandbox's branch and every later fetch failed until that branch was deleted. With `gc.pruneExpire never`, the same steps kept the commit; a hand-run `git gc --prune=now` still deleted it. The trial's clone of this repository held 18,712 KiB before any `git gc`. Git's [configuration reference](https://git-scm.com/docs/git-config) defines `gc.pruneExpire`. The Owner, 2026-12-01: "Keep the read-only source and its no-prune rule."

```yaml
id: "WSB-008"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-009"></a>

## 9. Route every protected change through the host before it reports success

Once a stage, commit, stash, or push succeeds in a schedule's worktree, or a designated permanent draft is written, the Owner can restore what was captured, even after the agent amends, resets, drops, force-pushes, overwrites, or deletes it. The sandbox routes each of those through the host. The kit's `git` shim and the editor send Git operations to the recovery service, which keeps its copy before it answers. The host captures a designated draft when it is first written, including a save that renames a temporary file into place, and captures its earlier contents before an overwrite, a rename over it, or a deletion takes effect. When the host cannot keep a copy, the operation is refused. Only the Owner, outside the sandbox, can discard a last copy. When a sandbox is replaced, the kit helps secure each agent host's state on the host, by a staged export or by flushing qualified durable storage mounted from the host, and a write acknowledged between then and the pause of the VM survives, or the replacement stops with the original VM intact and paused until the Owner resumes it.

**Context and reasons:** The Owner's stated requirement: "I can let a sandboxed agent run Git commands and trust that anything it stages, commits, stashes, or pushes remains recoverable, even if the agent later overwrites or deletes it." Every agent runs as `agent` with sudo, so nothing inside the sandbox can hold the protected copy, and a copy made later can miss what an agent did in between. A fetch of a sandbox's branches brings neither its index nor its stash list. Drafts that are not in Git can be lost the same way, and a copy taken when the sandbox is removed cannot bring back a draft deleted the day before.

**Alternatives:** A scheduled fetch of every sandbox's branches by the host is cheap, but an agent can commit and amend, or stash and drop, between two fetches. Hooks or wrappers inside the sandbox are familiar to use, and root in the sandbox can write around them. A GitHub ruleset that refuses force pushes and deletion on working branches would cover pushes there and nothing local. The Step 1 draft covered pushes to protected branches and fetched commits and left the mechanism open; this revision adopts capture by the host, which the research report on Git data protection in Docker Sandboxes first proposed.

**Consequences:** Every command line and editor that changes Git state has to use the shim, and an operation the recovery service does not offer is refused. Recovery records grow without limit until the Owner expires them. The sandbox depends on the host for every protected operation, and the host must be able to see a draft's writes before they take effect, which nobody has shown on `sbx`. This record relies on WCP-003 and WCP-009 for the capture and on WCP-002 for replacement.

**Evidence:** The report's disposable tests with Git 2.56.1 restored staged content, a commit replaced by an amend, dropped stashes, and replaced or deleted pushes from a separate repository; they ran as one user and did not test a boundary between host and sandbox. In Codex's isolated test of 2026-12-01, fetching every branch brought the baseline commit and missed two stashes and a staged-only change. The Owner, 2026-12-01: "The acceptance case I care about is restoring two dropped stashes and a restaged partial index after removing guest access," and "Protect designated permanent drafts at write time, including an editor saving by renaming a temporary file over the target," and "Any native write acknowledged in that interval must survive replacement, or replacement must stop with the original VM intact. Whole-VM removal requires my approval." Not verified: any of it across the sandbox's boundary on the pinned `sbx` release.

```yaml
id: "WSB-009"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```

<a id="wsb-010"></a>

## 10. Give each sandbox one gateway to the control plane, on its own host

A sandbox reaches the control plane and the recovery service at one address on its own host, which it knows as `workstation-gateway`. The control plane issues each running VM a credential bound to that VM and withdraws it when the VM is replaced, so a second sandbox and a retired VM are refused. Staging, stashing, and saving a designated draft complete on the sandbox's host with no grant, also when everything beyond that host is out of reach, and are refused when the host cannot keep the copy. An authorized push of a topic branch works while the Owner's devices are disconnected, if GitHub and the publisher are reachable. The gateway never deletes a recovery record and never returns a secret. Its transport is open, between a listener on the host for each sandbox, which Docker's proxy lets that sandbox alone reach, and a direct link between the VM and its host.

**Context and reasons:** The Owner wants a sandbox to reach the control plane wherever it runs, and sees the proxy on the host as logically the control plane. All outbound traffic from a sandbox passes that proxy, and a sandbox can reach neither another sandbox nor the host's network. The proxy is Docker's code, so the control plane configures it and its own logic sits behind it. The control plane keeps its authoritative services on the sandbox host, which is always awake, so the sandbox's one address is on that host and the work that must not wait, keeping a copy before an operation reports success, never depends on another machine. A reachable port says nothing about who is calling, so identity comes from the credential.

**Alternatives:** The Step 1 draft had a listener on the host pass calls on to a control plane that could be elsewhere. With the authoritative services on the sandbox host, most calls end there, and only decisions the Owner makes need another device. A sandbox could call the control plane at a network address of its own, which opens the Owner's network to it. The control plane could drive everything with `sbx exec` and let the sandbox call nothing, which cannot serve a Git operation that must be kept before it reports success.

**Consequences:** A sandbox needs no route to any other machine. With the listener it needs one rule in the egress policy, scoped to that sandbox; with the direct link it needs none. Every agent in a sandbox can use the gateway, so each operation it offers has to be safe for any agent to call. The route, the caller's identity, and the result a caller observes are checked separately. Qualifying the listener takes the Docker allow rule scoped to the sandbox and the proxy's log. Qualifying the direct link takes the host's record of the channel it authenticated for that VM. Either one also has to show the caller's identity, the observed result, the refusal of a second sandbox and of a retired VM, and staging, stashing, and draft capture succeeding on the host during a remote outage. Recovery records, telemetry, and Docker's proxy logs are kept under separate retention. A cloud sandbox has no host of ours, so the gateway does not exist there. This record relies on WCP-008 for the gateway and on WCP-007 for the listener's rule in the egress policy.

**Evidence:** Docker's documentation, read 2026-12-01: [network isolation](https://docs.docker.com/ai/sandboxes/security/isolation/#network-isolation) says all outbound TCP traffic passes a proxy on the host and that sandboxes cannot communicate with each other or share a network with the host; [accessing host services from a sandbox](https://docs.docker.com/ai/sandboxes/workflows/development/#accessing-host-services-from-a-sandbox) gives `host.docker.internal` and the rule for `localhost:<port>`. The help for `sbx policy allow network` on the Owner's Mac, `sbx` 0.55.0, says `--sandbox` scopes a rule to one sandbox. The Owner, 2026-12-01: "The host-side proxy is logically the control plane. It should be true that a sandbox can reach the control plane wherever the control plane runs," and "For the gateway, keep stage, stash and draft capture available during a remote outage and refuse the operation if local capture fails." Not verified: either transport, the credential's withdrawal when a VM is replaced, and the outage cases, all on the pinned `sbx` release.

```yaml
id: "WSB-010"
status: proposed
supersedes: []
proposed_by: "David Noble"
approved_by: null
recorded_by: "Claude Code"
decided_at: null
recorded_at: "2026-12-01T18:05:00-08:00"
```
