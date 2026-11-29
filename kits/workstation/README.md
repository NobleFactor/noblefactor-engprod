---
title: "Workstation sandbox kit"
description: "How a schedule's workstation sandbox starts, what it holds, and the code command line that opens its workspace"
status: draft
created: 2026-11-29
updated: 2026-11-29
---

# Workstation sandbox kit

This directory is the sbx sandbox kit for the agentic developer workstation's prototype (#514). Each schedule gets a sandbox of its own, named for the schedule, holding the schedule's VS Code workspace file. Every client opens that workspace through the sandbox's VS Code tunnel, and the workspace's tasks attach each of the schedule's five roles to its agent session. `make Build-Sandbox`, run from the repository's root, builds the kit and checks it with `sbx kit validate`.

This document describes how a schedule's sandbox starts and what it holds. Its goal is one `code` command line that opens the schedule's workspace, and the list of assets each sandbox needs for that command to work. It states what the kit does today, what Docker's documentation or a test confirms, and, in [section 7](#7-open-items), what is still to verify or decide. The architecture RFC describes the same startup without naming its mechanisms, in [I1. Prepare the environment and editor](../../docs/architecture/agentic-developer-workstation.md#i1-prepare-the-environment-and-editor).

## 1. The kit

| File | What it is |
| --- | --- |
| `spec.yaml` | The kit's descriptor: a workload kit, its network allow list, and its startup command, Start-CodeTunnel. |
| `spec.dockerfile` | The kit's recipe. It builds Start-AgentSession, then installs the real `man` and bash completion, the agent CLIs, DevLore, and last the workstation's own commands, so that editing one of those downloads nothing again. |
| `bin/Start-CodeTunnel` | Starts the sandbox's VS Code tunnel unless one is running. |
| `src/` | Start-AgentSession, which attaches a terminal to the one native session that serves a role on a schedule. |
| `staging/` | Filled by `make Build-Sandbox` with the files the image takes from the repository's layers, at their paths under the home directory: Declare-BashScript, Set-Environment, and New-CodeWorkspace with its man page and bash completion. Git ignores it. |

## 2. Names

A schedule's sandbox, tunnel and workspace file are each named for the schedule, whose key is `<owner>/<repository>#<number>`, such as `NobleFactor/noblefactor-engprod#551`.

| Name | Rule | Source |
| --- | --- | --- |
| Sandbox | 2 to 63 ASCII letters, digits, hyphens or periods; each dot-separated part begins and ends with a letter or digit; `default` is reserved; periods are refused with `--cloud`. A schedule key, with its `/` and `#`, is not a valid name, so it needs a rule that maps it to one. | `sbx create --help` |
| Tunnel | Start-CodeTunnel names the tunnel `uname -n`, the sandbox's hostname, unless `--name` gives another. The VS Code CLI refuses an invalid name, but its help gives no rule. | `bin/Start-CodeTunnel`, `code tunnel --help` |
| Workspace file | New-CodeWorkspace names it `<repository>-<number>.code-workspace` unless `--file` gives another: `noblefactor-engprod-551.code-workspace`. | `New-CodeWorkspace(1)` |

## 3. Startup

The steps from one command on the machine that runs the sandbox, such as danoble-mbp-a.local, to a VS Code window with the schedule's workspace open:

1. **Create or start the sandbox, on its machine.** `sbx env run --detach [--name NAME] [--env-arg NAME=VALUE]... [PATH]` reads an environment file, `sbxenv.yaml`. When the sandbox does not exist, it creates it: the agent, kits, workspaces, environment variables, secrets, credential bindings and ports the file declares. When the sandbox exists but is stopped, it starts it without provisioning it again. sbx runs a local sandbox only on the machine where it runs, so a sandbox on another machine is started by running sbx there.
2. **Run the host's lifecycle commands.** The environment file's `initialize` commands run on the host on every `create` and `run`, and its `postCreate` commands run once, when a new sandbox exists. They run with the user's privileges and, by default, ask for approval on every invocation (`--force`, or the `env.rememberHostCommands` setting, skips the prompt). Each sees `SBX_SANDBOX_NAME`, `SBX_WORKSPACE` and the other `SBX_` variables. The environment file has no hook that runs inside the sandbox.
3. **Start the tunnel, inside the sandbox.** The kit's `lifecycle@1` startup runs `/home/agent/.local/bin/Start-CodeTunnel`. When no tunnel is running, it starts `code tunnel --accept-server-license-terms --name NAME` in a session of its own. The first time, with no sign-in, the tunnel signs in to GitHub: with the token in `VSCODE_CLI_ACCESS_TOKEN` when that is set, and otherwise with a device code, written to `~/.local/state/Start-CodeTunnel/tunnel.log`, for entry at https://github.com/login/device. The tunnel holds an outbound connection to Microsoft's dev tunnels relay, so the sandbox opens no inbound port.
4. **Write the workspace file, inside the sandbox.** Today New-CodeWorkspace runs by hand. The goal is that the startup writes the file from the schedule handed to the sandbox, so that the sandbox holds its own workspace from the first start.
5. **Sign in, the first time only.** The agents run on their subscriptions: Claude Code, Codex, agy and opencode each sign in once in the sandbox, and star signs in to GitHub for the schedule's issues.
6. **Open the workspace, on the client.** The command in [section 5](#5-the-code-command-line). VS Code connects through the relay, and the tunnel starts the VS Code Server, which matches the client's VS Code release and is downloaded the first time. The window opens the workspace file, and VS Code asks once whether to allow the tasks that run when a folder opens.
7. **Attach the roles.** Each task runs Start-AgentSession for its role. Start-AgentSession starts the role's host daemon unless it is running, creates the role's session the first time, and replaces itself with the host's attach command. The session lives in the daemon, not the terminal, so closing a window ends only that view, and the next open attaches again.

## 4. A running sandbox's state

| What | Where | After `sbx stop` and a start | After `sbx rm` |
| --- | --- | --- | --- |
| The kit's programs: the agent CLIs, Start-AgentSession, New-CodeWorkspace, Start-CodeTunnel, Declare-BashScript, lore, star and writ | `/home/agent/.local/bin`; the VS Code CLI in `/usr/local/bin` | Kept | Rebuilt from the kit with the next sandbox |
| Repositories | See [section 7](#7-open-items): a mounted workspace appears at its host path; a clone's path is undocumented | Kept | Mounted ones stay on the host; a clone and its unpushed commits are lost |
| The workspace file | Proposed: `/home/agent/Workspace/<repository>-<number>.code-workspace` | Kept | Lost; the startup writes it again |
| The tunnel's sign-in, its registration and the VS Code Server builds | The VS Code CLI's data directory, `~/.vscode/cli` by default | Kept | Lost: the next sandbox signs in and registers again |
| The agents' sign-ins and native sessions | Each agent's own directories under `/home/agent` | Kept | Lost |
| Start-AgentSession's records | `~/Workspace/NobleFactor/scratch/role-sessions/<host>/<owner>/<repository>/<number>/<role>/session.json` | Kept | Lost |
| Processes: the tunnel, the VS Code Server, the agent daemons | | Ended; the startup restarts the tunnel, and opening the workspace restarts the daemons | Ended |

Docker's documentation says a stopped sandbox keeps its VM filesystem: installed packages, images, configuration and files. `sbx rm` deletes the VM and everything in it; only the host's own files and a kit's persistent volumes survive removal.

## 5. The code command line

```
code --file-uri "vscode-remote://tunnel+TUNNEL/home/agent/Workspace/FILE.code-workspace"
```

`TUNNEL` is the sandbox's tunnel name and `FILE` its workspace file's name. `--file-uri` and `--folder-uri` are hidden: `code --help` does not list them, but VS Code defines them. A browser opens the same tunnel at `https://vscode.dev/tunnel/TUNNEL/PATH`, and VS Code's Remote Explorer lists every tunnel on the GitHub account the client signs in with.

## 6. What each sandbox needs

1. **The kit**, built with `make Build-Sandbox`. The repository's `sbxenv.yaml` names it `ghcr.io/noblefactor/workstation:latest`.
2. **An environment file** that declares the sandbox: its name, the kit, its workspaces, its environment, and the schedule as an argument. An argument is declared under `args` with exactly one of `default` or `required: true`, and may carry an `enum` or a `pattern`. A value refers to it as `${{ env.args.NAME }}`, and `sbx env run --env-arg NAME=VALUE` supplies it. One file can then serve every schedule.
3. **The schedule, inside the sandbox**, for the startup to name the tunnel and write the workspace file. The environment file's `env` sets variables inside the sandbox, and a kit entry's `args` passes values to the arguments a kit declares.
4. **The workspace file**, written by New-CodeWorkspace from the schedule, its repositories and its role hosts.
5. **The repositories**, at `/home/agent/Workspace/<account>/<name>`, where the workspace file expects them.
6. **The sign-ins**: GitHub for the tunnel, the four agents' subscriptions, and GitHub for star.
7. **Network access** through the kit's allow list: GitHub, the tunnel relay, and each agent's sign-in and service hosts.

## 7. Open items

To verify on the first real run:

- The sandbox's hostname, which names its tunnel: `sbx exec NAME uname -n`. Docker's documentation does not say.
- Whether the tunnel service accepts a name such as a dotted schedule key.
- That `code --file-uri` opens a `.code-workspace` file through a tunnel as a workspace.
- Whether the kit's startup command sees the variables an environment file's `env` sets.
- Whether the hosts that serve the VS Code Server's download and extensions are allowed.
- Two views of one session at once, from two devices, for Claude Code, Codex and agy. opencode's server is built for several clients.
- The repository's `sbxenv.yaml` names this workload kit under `kits` with `agent: shell`. Docker's documentation says `agent` names an agent kit, and the kits listed beside a built-in agent are mixins.

To decide:

- The rule that maps a schedule key to its sandbox and tunnel names.
- Where the repositories come from. A mounted workspace appears at its host path, `/Users/…`, not under `/home/agent/Workspace`; `additionalWorkspaces` entries can mount each at a `target` of `/home/agent/Workspace/<account>/<name>`, though a worktree's `.git` file names its repository by absolute host path. Clone mode keeps the host's repository read-only at `/run/sandbox/source` and gives the agent a private clone at a path the documentation does not name. A third way is to clone from GitHub at startup.
- How the schedule reaches the sandbox's startup: an environment variable, such as `NFEP_AGENT_SCHEDULE`, which the schedule-assignment skill already reads, or a kit argument.
- Where the environment file lives. Docker's documentation says to keep it outside every mounted directory, since its commands run on the host; the repository's `sbxenv.yaml` sits in the workspace it mounts.
- Whether sign-ins survive `sbx rm`, through a kit's persistent volumes, or are made again in each new sandbox.
