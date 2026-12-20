---
title: "Run the tests, gates, builds and host runs in parallel"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/718
status: draft
created: 2026-12-20
updated: 2026-12-20
documents:
  - kind: PR delivery
    url: https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/procedures/pull-request.md
    text: "Handbook procedure"
  - kind: Related work
    url: https://github.com/NobleFactor/noblefactor-engprod/issues/474
    text: "Test-StarGitHub on Windows (#474)"
---

# Run the tests, gates, builds and host runs in parallel

Two pull requests make everything in this repository's checks that can run at once do so. The first runs the test scripts, make's gates and builds, and the test hosts at once, and changes no test. The second splits `tests/Test-StarGitHub`, which is most of the wait, into six parts and spreads the macOS tests over two Macs. On #717, `test-macos` took 15 min 8 s and `quality-gate` 8 min 31 s. The estimate is under 5 minutes for each, if the parts speed up with the CPUs as short programs and `star` calls do on the Owner's workstation (section 2).

## Issue 718

[#718](https://github.com/NobleFactor/noblefactor-engprod/issues/718) asks that every test, gate, build and host run that can run in parallel does, as the Owner directed on 2026-12-20: "Everything must run in parallel if it can." Each of them runs one step at a time, and a pull request waits on its slowest check.

## 1. Where the work stands

- **Branch and worktree.** `feature/718-parallel-runs`, in `~/Workspace/NobleFactor/noblefactor-engprod.718-parallel-runs`, opened from `develop` at `e320c0b` on 2026-12-20. It carries this plan and becomes pull request 1. Pull request 2 gets its own branch, `feature/718-star-tests-in-parts`, opened from `develop` with `git open-branch 718 --name star-tests-in-parts` after pull request 1 merges.
- **Progress.** No box starts until the Owner, having reviewed this plan, directs the work. The boxes in sections 3 and 4 then record what is done: a successor reads them, the branch's commits and #718, and continues with the first open box. Line numbers are those of `develop` at `e320c0b`.
- **Roles.** Owner: David Noble. Developer: Claude Code (claude-opus-5-5). The Owner assigns the Technical Reviewer and the Standards Auditor.
- **Placement.** #718 is in Triage and on no schedule, so no Schedule row tracks it.
- **Owner decisions, 2026-12-20.** The rule above. Work starts "after all current PRs are in": #715 and #717, both merged that day. Windows is held back for reasons outside this issue. A plan articulates each pull request's commits, detailed enough to convince a reviewer and for a successor to pick up the work.
- **Proposals awaiting the Owner.** Leaving the Go tests and Windows as they are, and splitting Test-StarGitHub before #474 (section 5). Running the macOS tests as two shares on two Macs, which amends #718's change 3 and its third evidence item: they promise a macOS job for each part (section 4).

## 2. Baseline and how to measure

- **#717's checks**, [run 50681371183](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/50681371183). `test-macos`, job 156387504365, took 15 min 8 s, of which `make test` took 847 s: `Test-StarGitHub` 706 s and the six other scripts 135 s. `quality-gate`, job 156387503967, on Linux, took 8 min 31 s, of which `make check` took 460 s and `Test-StarGitHub` 361 s.
- **The six other scripts on the Mac.** Test-CredentialsCheck 72 s, Test-GitCloseBranch 26 s, Test-StartClaude 23 s, Test-GitOpenBranch 4 s, Test-DeclareBashScript 3 s, Test-TriageTemplates 2 s.
- **Test-StarGitHub.** 763 cases, in scenarios numbered up to 261 and not in numeric order, run one after another in one run directory (line 1910). No scenario dominates: the median took 1.8 s on the Mac and 1.0 s on Linux.
- **How to time a script or a scenario.** Save a job's log with `gh run view --repo NobleFactor/noblefactor-engprod --job <id> --log`, and take the differences between the timestamps of its `[Test-…]` lines.
- **The Owner's workstation.** One run of `bin/Test-Here` by an agent, made while the agent ran other commands, took 12 min 53 s, about as long as GitHub's slower Mac. That is unexplained. Before and after this work, time `bin/Test-Here` there with nothing else running.
- **Running side by side.** On 2026-12-20, on the workstation, four loops of eight `star github issue open --help` calls at once took 4.6 s, against 4.0 s for one loop. Four loops of 400 `jq` and `git` calls took 5.4 s, against 4.3 s. The programs the tests run lose little when they run beside each other, which is what the estimates assume. GitHub's Mac has 3 CPUs, and pull request 1's run there measures it (section 4's first box).

## 3. Pull request 1: the scripts, gates, builds and hosts at once

Branch `feature/718-parallel-runs`. Its description says it is part of #718 and closes nothing.

- [ ] **Test-Here runs the test scripts at once.** In `bin/Test-Here`:
  - It runs each executable file directly under `tests/`, except the `*.ps1` ones, as before. It skips directories, so `tests/lib/` can hold pull request 2's library.
  - It runs up to `--jobs <n>` scripts at a time, by default the CPU count from `getconf _NPROCESSORS_ONLN`. Each script writes its output to its own file in a temporary directory. As each finishes, which `wait -n -p` reports (bash 5.1 or later; Declare-BashScript requires 5.3), its output prints whole and its status is recorded.
  - It fails as before, naming every script that failed.
  - `--share <k>/<n>` runs every n-th script of the sorted list, starting at the k-th, so `--share 1/2` and `--share 2/2` together run every script exactly once, including one added later. Pull request 2's CI uses it.
  - `share/man/man1/Test-Here.1` describes the options and the output order.
  - Verify: `bin/Test-Here` and `bin/Test-Here --jobs 1` pass. In a scratch export of the branch, made with `git archive`, add a test that exits 1 and a test that prints, sleeps and prints again: the run fails naming the first, and the second's lines print together. `--share 1/2` and `--share 2/2` together run every script once.
- [ ] **make runs the gates, the tests and the builds at once.** In `Makefile`:
  - `JOBS` defaults to the CPU count, and `MAKEFLAGS += --jobs=$(JOBS) --output-sync=target` runs `check`'s six prerequisites at once, each one's output printed whole when it finishes. `make check JOBS=1` runs them one at a time. GNU make 4.4.1 honors both flags when the Makefile sets them: on 2026-12-20, three two-second targets took 2 s.
  - `test` gets a second prerequisite beside `go-test`: a new target, `script-test`, that holds the recipe `test` has at line 128 (`HOSTS`, Windows or `bin/Test-Here`). The Go tests and the script tests then run at once.
  - `build` depends on one target per platform in `$(call select,host)`, such as `build-darwin-arm64`, each running the loop body at line 68 for its platform. `make build PLATFORM=all` then builds the five executables at once.
  - Verify: `make check` passes, and its log shows the gates starting together. In a scratch export, `make build PLATFORM=all` writes the five executables, each for its OS and architecture as `file` reports, and this worktree's tracked executables stay unchanged. `make check JOBS=1` passes.
  - CI needs no change: `quality-gate` runs `make check`, and `test-macos` runs `make test`.
- [ ] **Test-OnHosts tests the hosts at once.** In `bin/Test-OnHosts`, the loop at line 231:
  - Each host's run starts in the background, whether this machine's `bin/Test-Here`, `run_on_unix` or `run_on_windows`, and writes to its own file. When a host finishes, its output prints whole under its name. It fails as before, naming every host that failed.
  - Nothing local is shared. Each run makes its own folder on its host, with `mktemp -d` there or a GUID on Windows, and streams the tree over ssh with `tree_archive` (line 92). The runs share the ssh agent, which ssh supports.
  - `share/man/man1/Test-OnHosts.1` describes the change.
  - Verify: the Owner runs `make test HOSTS='<two test hosts>'`. Both hosts report, and the run takes about as long as the slower host.
- [ ] **Deliver.** All seven checks pass, and the description records each check's time on the last run. Expected: `quality-gate` falls to about 7 minutes, the time of `Test-StarGitHub` on Linux plus setup. `test-macos` hardly moves, since `Test-StarGitHub` alone is 706 s of it; pull request 2 removes that floor.

## 4. Pull request 2: Test-StarGitHub in six parts, on two Macs

Branch `feature/718-star-tests-in-parts`. Its description says `Closes #718`.

- [ ] **Check that the Mac gains.** On pull request 1's last run, `test-macos` ran the seven scripts at once on 3 CPUs. Compare `Test-StarGitHub`'s time there with its 706 s alone. If running beside the others slowed it by more than a third, stop and bring the numbers to the Owner, since parts on one Mac would then gain little and the design needs revisiting.

- [ ] **Test-StarGitHub's shared setup moves to a library.** `tests/lib/StarGitHub.bash` holds it, and `tests/Test-StarGitHub` sources it. It moves:
  - Everything before the first scenario, lines 1 to 1937: the helpers, the stand-ins, the fixtures, the run directory and the data directory.
  - Every definition that a later scenario reuses and that does not depend on an earlier scenario's results. These are the functions `world_set` (line 5136), `failed_login` (5776) and `refuses` (5897), and the constants and jq programs defined between scenarios, among them `writes` (2203), `reference` (2211), `client_variable` (2218), `app_fixtures` (2222), `model_nf` (2231), `org_template` (2401) and `fingerprint` (2519). A definition that depends on an earlier result stays with the scenarios that use it. The list is a start: the analysis behind it checked variables and two run-directory files, not the remotes, home, cache or data directories, so each part passing alone is the real test.
  - The writer of `task.md` at line 4543, which scenarios read up to line 4987.
  - The run's last line gives the case count, such as "every one of the 763 cases passed".
  - Verify: `tests/Test-StarGitHub` passes with the case count `develop` has, 763 at `e320c0b`.
- [ ] **Test-StarGitHub runs as six scripts.** `tests/Test-StarGitHub-1` to `tests/Test-StarGitHub-6` replace it. Each sources the library, which gives it its own run directory, and holds a contiguous run of scenarios. The cuts fall by line, before the scenarios at lines 2560 (scenario 33), 3275 (71), 4103 (110), 4803 (149) and 5407 (195), so each part took roughly a sixth of the 706 s on the Mac on #717. A cut goes only where the scenario after it makes every file and variable it reads, apart from the library's. If one does not, move the cut or the definition, and record which here.
  - Verify: each part passes alone, and all six pass at once under `bin/Test-Here`. Their case counts add up to the single script's.
- [ ] **CI runs the macOS tests on two Macs.** In `.github/workflows/ci.yaml`:
  - `test-macos-part`, a matrix of shares 1 and 2, runs the steps `test-macos` has, with `make test` replaced by `bin/Test-Here --share <k>/2`. Share 1 also runs `make go-test`.
  - `test-macos` runs on `ubuntu-26.04`, so it takes no Mac. It needs `test-macos-part`, runs with `if: always()`, and fails unless `needs.test-macos-part.result` is `success`. The ruleset on `develop` requires a check named `test-macos`, which this keeps, and a part that failed, was skipped or was canceled fails it.
  - Two Macs, not more: the Team plan runs 5 macOS jobs at a time for the whole organization ([Actions limits](https://docs.github.com/en/actions/reference/limits)), and two leave three for other runs. Each Mac runs its share three scripts at a time.
  - The CI sentence in `README.md`, line 79, describes the two Macs.
  - Verify: both parts and `test-macos` pass. A temporary commit that makes one part fail makes `test-macos` fail, and the next commit removes it. A canceled run leaves `test-macos` failed, not skipped.
- [ ] **Deliver.** All checks pass. A comment on #718 gives each check's time on the last run against section 2's baseline, and `bin/Test-Here`'s time on the Owner's workstation before and after, each run with nothing else running. The estimate: `test-macos` and `quality-gate` each under 5 minutes.

## 5. What stays as it is

- **The Go tests.** They take about 7 seconds, and their shared setup sets environment variables with `t.Setenv` (`cmd/git-deliver-pr/deliver/deliver_test.go:60`), which Go refuses in a test that runs in parallel. This is a proposal.
- **Windows.** `bin/Test-Here.ps1` has one script to run, and the Owner noted on 2026-12-20 that Windows is held back for reasons outside this issue. This is a proposal.
- **The lint jobs.** They already run beside the tests and finish in under a minute.
- **#474.** It also changes Test-StarGitHub, to run it on Windows, and waits on [NobleFactor/devlore-cli#1136](https://github.com/NobleFactor/devlore-cli/issues/1136). This plan proposes that the split comes first and #474 brings the parts to Windows.

## 6. Risks

- **A scenario that relies on another part's files** fails only in its own part. Each part runs alone before the parts run together.
- **A test that fails only beside others** is a finding. Fix it, or make it run alone, and record which in the pull request.
- **More processes than CPUs** slow everything down, so `--jobs` and `JOBS` default to the CPU count.

## 7. Design impact

None. No design describes how the tests, gates, builds or host runs are run. The README and the manuals for `Test-Here` and `Test-OnHosts` describe them, and change with them.
