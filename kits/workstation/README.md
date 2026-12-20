---
title: "Workstation sandbox kit"
description: "How a schedule's workstation sandbox starts, what it holds, and the code command line that opens its workspace"
status: draft
created: 2026-11-29
updated: 2026-12-20
---

# Workstation sandbox kit

This directory is the `sbx` sandbox kit for the agentic developer workstation's prototype (#514). Each schedule gets a sandbox of its own, named for the schedule, holding the schedule's VS Code workspace file. Every client opens that workspace through the sandbox's VS Code tunnel, and the workspace's tasks attach each role to its agent session. `make Build-Sandbox`, run from the repository's root on the branch `feature/sandboxed-workstation`, builds the kit and checks it with `sbx kit validate`.

This document describes how the prototype's sandbox starts and what it holds today. The design for what a schedule's sandbox should be is [Workstation sandbox](../../docs/architecture/workstation/2-sandbox.md), with its [decision records](../../docs/architecture/workstation/2-sandbox.decisions.md), which the Owner accepted on 2026-12-05; where the prototype differs from that design, this document says so. [Section 7](#7-open-items) lists what the trial of 2026-11-30 and the live test of 2026-12-05 verified, and what is still to verify or decide. The kit's other files are on the branch `feature/sandboxed-workstation` until that branch merges; this document is on `develop` ahead of them.

## 1. The kit

| File | What it is |
| --- | --- |
| `spec.yaml` | The kit's descriptor: a workload kit, its network allow list, and its startup command, Start-CodeTunnel. |
| `spec.dockerfile` | The kit's recipe. It builds Start-AgentSession, then installs the real `man` and bash completion, the agent CLIs, DevLore, and last the workstation's own commands, so that editing one of those downloads nothing again. |
| `bin/Start-CodeTunnel` | Starts the sandbox's VS Code tunnel unless one is running. |
| `src/` | Start-AgentSession, which attaches a terminal to the one native session that serves a role on a schedule. |
| `staging/` | Filled by `make Build-Sandbox` with the files the image takes from the repository's layers, at their paths under the home directory: Declare-BashScript, Set-Environment, and New-CodeWorkspace with its man page and bash completion. Git ignores it. |

The design removes `staging/` and the build steps that fill it and copy from it: the image is built with no file from the repository's `Home` directories, and `writ deploy` supplies them at every start and fails if a file that writ did not deploy is in the way (WSB-004). The design also adds a `git` shim and a readiness report, which the prototype does not have.

## 2. Names

A schedule's sandbox, tunnel and workspace file are each named for the schedule, whose key is `<github-account>/<repository>#<schedule>`, such as `NobleFactor/noblefactor-engprod#551`.

| Name | Rule | Source |
| --- | --- | --- |
| Sandbox | `<github-account>.<repository>.<schedule>` for a local sandbox, such as `NobleFactor.noblefactor-engprod.551`, and a portable name of lowercase letters, digits and hyphens with `--cloud`. sbx allows 2 to 63 ASCII letters, digits, hyphens or periods; each dot-separated part begins and ends with a letter or digit; `default` is reserved; periods are refused with `--cloud`. | `sbx create --help`; the design's section 5.4 |
| Tunnel | At most 20 bytes, which is 20 characters for an ASCII name, of letters, digits, `-` and `_`. The CLI's message names only letters, digits and `-`, but its check also passes `_`. The CLI refuses a `--name` that breaks the rule. With no `--name`, it takes the hostname, lowercased, with invalid characters removed, cut to 20. In the design, a sandbox has one tunnel, and the control plane derives its name, reserves it, and hands it to the startup. The prototype's Start-CodeTunnel passes `--name` from `uname -n` unless it is given another, and `uname -n` in a sandbox is the sandbox's name, so the prototype's tunnel does not start under a dotted sandbox name. | `bin/Start-CodeTunnel`; `cli/src/tunnels/dev_tunnels.rs` in microsoft/vscode: `MAX_TUNNEL_NAME_LENGTH`, `is_valid_name`, `get_placeholder_name` |
| Workspace file | `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace`. New-CodeWorkspace names the file `<repository>-<schedule>.code-workspace` in the directory it runs in unless `--file` gives another: `noblefactor-engprod-551.code-workspace`. | `New-CodeWorkspace(1)`; the design's section 5.4 |

## 3. Startup

The steps the prototype takes from one command on the machine that runs the sandbox, such as danoble-mbp-a.local, to a VS Code window with the schedule's workspace open. The design's start-up, in its section 6.1, adds the base layer's deployment, the `git` shim, the companion extensions, and a readiness report, and it has the control plane launch sbx from configuration of its own on the host, in place of an environment file, and reserve the tunnel's name.

1. **Create or start the sandbox, on its machine.** `sbx env run --detach [--name NAME] [--env-arg NAME=VALUE]... [PATH]` reads an environment file, `sbxenv.yaml`. When the sandbox does not exist, it creates it: the agent, kits, workspaces, environment variables, secrets, credential bindings and ports the file declares. When the sandbox exists but is stopped, it starts it without provisioning it again. sbx runs a local sandbox only on the machine where it runs, so a sandbox on another machine is started by running sbx there.
2. **Run the host's lifecycle commands.** The environment file's `initialize` commands run on the host on every `create` and `run`, and its `postCreate` commands run once, when a new sandbox exists. They run with the user's privileges and, by default, ask for approval on every invocation (`--force`, or the `env.rememberHostCommands` setting, skips the prompt). Each sees `SBX_SANDBOX_NAME`, `SBX_WORKSPACE` and the other `SBX_` variables. The environment file has no hook that runs inside the sandbox.
3. **Start the tunnel, inside the sandbox.** The kit's `lifecycle@1` startup runs `/home/agent/.local/bin/Start-CodeTunnel`. When no tunnel is running, it starts `code tunnel --accept-server-license-terms --name NAME` in a session of its own. The first time, with no sign-in, the tunnel signs in to GitHub: with the token in `VSCODE_CLI_ACCESS_TOKEN` when that is set, and otherwise with a device code, written to `~/.local/state/Start-CodeTunnel/tunnel.log`, for entry at https://github.com/login/device. The tunnel holds an outbound connection to Microsoft's dev tunnels relay, so the sandbox opens no inbound port.
4. **Write the workspace file, inside the sandbox.** Today New-CodeWorkspace runs by hand. The design has the startup write the file from the schedule handed to the sandbox, so that the sandbox holds its own workspace from the first start.
5. **Sign in, the first time only.** The agents run on their subscriptions: Claude Code, Codex, agy and opencode each sign in once in the sandbox, and star signs in to GitHub for the schedule's issues. The design replaces star's sign-in: the sbx proxy injects a `noblefactor-agents` token that cannot push, so star and `gh` work in the sandbox with no sign-in of their own (WSB-006).
6. **Open the workspace, on the client.** The command in [section 5](#5-the-code-command-line). VS Code connects through the relay, and the tunnel starts the VS Code Server, which matches the client's VS Code release and is downloaded the first time. The window opens the workspace file, and VS Code asks once whether to allow the tasks that run when a folder opens.
7. **Attach the roles.** Each task runs Start-AgentSession for its role. Start-AgentSession starts the role's host daemon unless it is running, creates the role's session the first time, and replaces itself with the host's attach command. The session lives in the daemon, not the terminal, so closing a window ends only that view, and the next open attaches again.

## 4. A running sandbox's state

| What | Where | After `sbx stop` and a start | After `sbx rm` |
| --- | --- | --- | --- |
| The kit's programs: the agent CLIs, Start-AgentSession, New-CodeWorkspace, Start-CodeTunnel, Declare-BashScript, lore, star and writ | `/home/agent/.local/bin`; the VS Code CLI in `/usr/local/bin` | Kept | Rebuilt from the kit with the next sandbox |
| Repositories | In the prototype, a clone-mode clone sits at its source's own path, and its source is read-only at `/run/sandbox/source`. In the design, noblefactor-engprod is mounted read-only with no clone of it in the sandbox, unless the clone-mode fallback is in use, and a task's working files come from the host while its Git data stays on the host | Kept | In the prototype, a clone and its unpushed commits are lost. In the design, protected work is on the host and stays |
| The workspace file | `/home/agent/Workspace/<github-account>/<repository>-<schedule>.code-workspace` | Kept | Lost. In the prototype, someone runs New-CodeWorkspace again by hand. In the design, the startup writes it |
| The tunnel's sign-in, its registration and the VS Code Server builds | The VS Code CLI's data directory, `~/.vscode/cli` by default | Kept | Lost: the next sandbox signs in and registers again |
| The agents' native sessions | Each agent's own directories under `/home/agent` | Kept | Lost in the prototype. In the design, the control plane's replacement procedure restores a session from an export, for an agent host qualified for it |
| The agents' subscription sign-ins | Each agent's own directories under `/home/agent` | Kept | Lost: each agent signs in again. Whether a sign-in can instead persist in a kit volume is a separate choice for each agent host, which the control plane's WCP-006 owns |
| Start-AgentSession's records | `~/Workspace/NobleFactor/scratch/role-sessions/<host>/<owner>/<repository>/<number>/<role>/session.json` | Kept | Lost |
| Processes: the tunnel, the VS Code Server, the agent daemons | | Ended; the startup restarts the tunnel, and opening the workspace restarts the daemons | Ended |

Docker's documentation says a stopped sandbox keeps its VM filesystem: installed packages, images, configuration and files. `sbx rm` deletes the VM and everything in it; only the host's own files and a kit's persistent volumes survive removal. A local sandbox also stops by itself when no session keeps it running, unless it runs detached or its kit declares `long-running@1`.

## 5. The code command line

```
code --file-uri "vscode-remote://tunnel+TUNNEL/home/agent/Workspace/ACCOUNT/FILE.code-workspace"
```

`TUNNEL` is the sandbox's tunnel name, `ACCOUNT` the schedule's GitHub account, and `FILE` its workspace file's name. `--file-uri` and `--folder-uri` are hidden: `code --help` does not list them, but VS Code defines them. A browser opens the same tunnel at `https://vscode.dev/tunnel/TUNNEL/PATH`, and VS Code's Remote Explorer lists every tunnel on the GitHub account the client signs in with.

In the live test of 2026-12-05 this command line opened the workspace, as `code --file-uri "vscode-remote://tunnel+551-8555f83c3d199326/home/agent/Workspace/NobleFactor/noblefactor-engprod-551.code-workspace"`.

## 6. What each sandbox needs

1. **The kit**, built with `make Build-Sandbox` on the branch `feature/sandboxed-workstation`. The repository's `sbxenv.yaml` names it `ghcr.io/noblefactor/workstation:latest`.
2. **An environment file** that declares the sandbox: its name, the kit, its workspaces, its environment, and the schedule as an argument. An argument is declared under `args` with exactly one of `default` or `required: true`, and may carry an `enum` or a `pattern`. A value refers to it as `${{ env.args.NAME }}`, and `sbx env run --env-arg NAME=VALUE` supplies it. One file can then serve every schedule. The design has no environment file: the control plane launches sbx from configuration it keeps on the host, outside every directory a sandbox can write (WSB-005).
3. **The schedule, inside the sandbox**, for the startup to write the workspace file. The environment file's `env` sets variables inside the sandbox, and a kit entry's `args` passes values to the arguments a kit declares. The trial passed the schedule as `NFEP_AGENT_SCHEDULE`.
4. **The tunnel's name**, handed to the startup, since the hostname cannot supply it.
5. **The workspace file**, written by New-CodeWorkspace from the schedule, its repositories and the host of each role. New-CodeWorkspace names the roles in its own code, and its input chooses only the host each role runs on ([section 7](#7-open-items)).
6. **The repositories**, at `/home/agent/Workspace/<github-account>/<repository>`, where the workspace file expects them.
7. **The sign-ins**: GitHub for the tunnel, the four agents' subscriptions, and GitHub for star, which the design drops.
8. **Network access** through the kit's allow list: GitHub, the tunnel relay, and each agent's sign-in and service hosts.

## 7. Open items

Verified in the sandbox trial of 2026-11-30, with sbx 0.54.1:

- The sandbox's hostname is the sandbox's name: `sbx exec NAME uname -n`.
- A dotted sandbox name such as `NobleFactor.noblefactor-engprod.551` is accepted by sbx for a local sandbox, and it is not a valid tunnel name.
- A sandbox created from this kit's directory reports the kit as its agent, `workstation`.
- A clone-mode clone sits at its source's own path inside the sandbox.
- A sandbox stops minutes after its last session ends.

Verified in the live test of 2026-12-05, which the Owner and the Sandbox Architecture Reviewer ran on the sandbox `NobleFactor.noblefactor-engprod.551`, with sbx 0.55.0, VS Code CLI 1.148.0 and VS Code Server 1.149.0 (commit `fd90a6deb021003d28f232fd2199a70348aa3d28`). The design's decision record WSB-007 holds the same evidence:

- The command line in [section 5](#5-the-code-command-line) opens the workspace: `code --file-uri "vscode-remote://tunnel+551-8555f83c3d199326/home/agent/Workspace/NobleFactor/noblefactor-engprod-551.code-workspace"`. The sandbox ran one tunnel, `551-8555f83c3d199326`, as PID 185.
- One tunnel serves two desktop VS Code windows at once. Their extension hosts were PIDs 265 and 1358, and closing the second window left the first undisturbed.
- One tunnel serves desktop VS Code (PID 265) and a `vscode.dev` web client (channel 7, PID 2592) at once. They shared one VS Code Server (PID 242) and one `ptyHost` (PID 382), and neither disconnected.
- An interactive `bash` terminal on `pts/0`, open beside the desktop's on `pts/3`, ran `echo WEB_TUNNEL_PROOF_OK && uname -n && date -u` (`2026-12-06T04:10:39Z`).

Still to verify:

- Check that the prototype’s startup command receives the variables set by the environment file’s `env`. For the [designed launch](../../docs/architecture/workstation/2-sandbox.md#61-start-up), verify that startup receives all five values, including `TMPDIR`, without logging the gateway token. In [scenario Q1](../../docs/architecture/workstation/2-sandbox.md#10-quality-requirements), a child in each role launch path must inherit `TMPDIR` and create its temporary file in the organization’s scratch directory.
- Whether the hosts that serve the VS Code Server's download and extensions are allowed.
- Two views of one role's session at once, for Claude Code, Codex and agy. The summary of the live test reports two windows on one tunnel, and does not report two views of one session. opencode's server is built for several clients.
- Desktop VS Code on two machines at once, and an iPad as the device.
- The design's checks V1 to V8 on each agent's VS Code extension.
- The setting that turns off the permission prompts of each agent host: Claude Code, Codex, agy and opencode.

To correct in the prototype:

- The repository's `sbxenv.yaml` names this workload kit under `kits` with `agent: shell`. Docker's documentation says to set `agent` to the workload's repository name, `workstation`.
- The kit is named by the tag `latest`, which can move.
- The startup's tunnel takes its name from the hostname.
- The image lacks the `en_US.UTF-8` locale, which makes `bash` print `bash: warning: setlocale`. The kit's Dockerfile has to generate it. Found in the live test of 2026-12-05.
- `staging/` and the build steps that fill it and copy from it, which the design removes.
- The roles. New-CodeWorkspace names five roles in its code and writes a task for each. Start-AgentSession accepts only those five roles, and its first prompt includes each role's page from the handbook's agents directory. A schedule has three roles: the [Developer](../../docs/engineering/agents/developer.md), the [Technical Reviewer](../../docs/engineering/agents/reviewer.md) and the [Standards Auditor](../../docs/engineering/agents/auditor.md), with the role keys `developer`, `reviewer` and `auditor`.

Decided by the Owner on 2026-12-05, in the design's decision records:

- The sandbox's and the tunnel's names, and one tunnel for a sandbox (WSB-001, WSB-007).
- Where the repositories and a task's working files come from: noblefactor-engprod read-only in every sandbox, and each schedule's own repositories as clones on the host (WSB-003, WSB-008).
- How the schedule reaches the sandbox's startup: the control plane passes four values at launch, and the startup fetches the rest over the gateway (WSB-005).
- Where the launch configuration lives: with the control plane on the host, so where the environment file lives is no longer a question (WSB-005).
- GitHub for star and `gh`: a token that the sbx proxy injects and that cannot push (WSB-006).

Decided by the Owner on 2026-12-06:

- Every tool in a sandbox runs without prompting, so each agent host is started with its permission prompts off, in a sandbox and nowhere else. A sandbox that its agents have damaged is replaced by another, and protected work, which is on the host, is attached to the new one. What that does not cover is in the record (WSB-009).
- The read-only base repository stays out of the workspace file. A schedule that works on noblefactor-engprod names it among the repositories of its run and gets its own clone (WSB-005, WSB-003).

Decided by the Owner on 2026-12-13

- On creation and restart, the control plane passes `TMPDIR` as the fifth launch value. Every role uses the same writable scratch directory at `/home/agent/Workspace/<github-account>/scratch`. [WSB-012](../../docs/architecture/workstation/2-sandbox.decisions.md#wsb-012) amends the December 5 launch decision.

Still to decide:

- Whether sign-ins survive `sbx rm`, through a kit's persistent volumes, or are made again in each new sandbox.
