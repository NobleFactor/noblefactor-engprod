---
title: "Run the tests, gates, builds and host runs in parallel"
issue: https://github.com/NobleFactor/noblefactor-engprod/issues/718
status: complete
created: 2026-12-20
updated: 2026-12-23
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

- **Done.** [#721](https://github.com/NobleFactor/noblefactor-engprod/pull/721) merged as `cf2e7f1` and [#735](https://github.com/NobleFactor/noblefactor-engprod/pull/735) as `d090d55`, both on 2026-12-22. #718 closed that day, with [its evidence](https://github.com/NobleFactor/noblefactor-engprod/issues/718) in a comment. The points below are as they stood during the work.
- **Branch and worktree.** `feature/718-parallel-runs`, in `~/Workspace/NobleFactor/noblefactor-engprod.718-parallel-runs`, opened from `develop` at `e320c0b` on 2026-12-20. It carries this plan and becomes pull request 1. Pull request 2 gets its own branch, `feature/718-star-tests-in-parts`, opened from `develop` with `git open-branch 718 --name star-tests-in-parts` after pull request 1 merges.
- **Progress.** The Owner reviewed this plan, committed as `094098e`, and directed the work on 2026-12-20: "The plan is well formed and at the right level of detail. let's continue." The boxes in sections 3 and 4 record what is done: a successor reads them, the branch's commits and #718, and continues with the first open box. Line numbers are those of `develop` at `e320c0b`.
- **Roles.** Owner: David Noble. Developer: Claude Code (claude-opus-5-5). The Owner assigns the Technical Reviewer and the Standards Auditor.
- **Placement.** #718 is in Triage and on no schedule, so no Schedule row tracks it.
- **Owner decisions, 2026-12-20.** The rule above. Work starts "after all current PRs are in": #715 and #717, both merged that day. Windows is held back for reasons outside this issue. A plan articulates each pull request's commits, detailed enough to convince a reviewer and for a successor to pick up the work. During pull request 1, after a run of the tests printed nothing for minutes, the Owner directed that a run say once a minute where the testing stands, not only that it is still running. The Owner also directed that every exit code be documented with its symbolic name and meaning, as HTTP status codes are, such as 70 EX_SOFTWARE (internal software error).
- **Proposals awaiting the Owner.** Leaving the Go tests and Windows as they are, and splitting Test-StarGitHub before #474 (section 5). Running the macOS tests as two shares on two Macs, which amends #718's change 3 and its third evidence item: they promise a macOS job for each part (section 4).

## 2. Baseline and how to measure

- **#717's checks**, [run 50681371183](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/50681371183). `test-macos`, job 156387504365, took 15 min 8 s, of which `make test` took 847 s: `Test-StarGitHub` 706 s and the six other scripts 135 s. `quality-gate`, job 156387503967, on Linux, took 8 min 31 s, of which `make check` took 460 s and `Test-StarGitHub` 361 s.
- **The six other scripts on the Mac.** Test-CredentialsCheck 72 s, Test-GitCloseBranch 26 s, Test-StartClaude 23 s, Test-GitOpenBranch 4 s, Test-DeclareBashScript 3 s, Test-TriageTemplates 2 s.
- **Test-StarGitHub.** 763 cases, in scenarios numbered up to 261 and not in numeric order, run one after another in one run directory (line 1910). No scenario dominates: the median took 1.8 s on the Mac and 1.0 s on Linux.
- **How to time a script or a scenario.** Save a job's log with `gh run view --repo NobleFactor/noblefactor-engprod --job <id> --log`, and take the differences between the timestamps of its `[Test-…]` lines.
- **The Owner's workstation.** It has 16 CPUs. On 2026-12-20 the agent ran pull request 1's `bin/Test-Here` there at 16, 3, 2 and 1 scripts at a time: the runs took 11 min 13 s, 11 min 12 s, 11 min 33 s and 13 min 4 s. `Test-StarGitHub` took from 11 min 3 s to 11 min 13 s in each, about as long as on GitHub's Mac, so it sets the length of every run. The 12 min 53 s that an earlier run took, one script at a time, fits. Other work ran on the machine meanwhile, at a load average of 2.5 to 3.9. Before and after this work, time `bin/Test-Here` there with nothing else running.
- **Running side by side.** On 2026-12-20, on the workstation, four loops of eight `star github issue open --help` calls at once took 4.6 s, against 4.0 s for one loop. Four loops of 400 `jq` and `git` calls took 5.4 s, against 4.3 s. The programs the tests run lose little when they run beside each other, which is what the estimates assume. GitHub's Mac has 3 CPUs, and pull request 1's run there measures it (section 4's first box).

## 3. Pull request 1: the scripts, gates, builds and hosts at once

Branch `feature/718-parallel-runs`. Its description says it is part of #718 and closes nothing. It holds four commits. The first three make the first three boxes: `feat(test-here): run the tests under tests/ at once`, `feat(make): run the gates, the tests and the builds at once`, and `feat(test-onhosts): test the hosts at once, and record pull request 1 in the plan`, which also brings this plan up to date. The fourth, `docs(manuals): name each exit status, as sysexits.h does`, makes the two manuals and this plan document each exit code as the Owner directed.

- [x] **Test-Here runs the test scripts at once.** In `bin/Test-Here`:
  - It runs every file directly under `tests/`, except the `*.ps1` ones, in name order in the C locale, and a file that cannot run fails. It skips directories, so `tests/lib/` can hold pull request 2's library.
  - It runs up to `--jobs <n>` scripts at a time, by default the CPU count from `getconf _NPROCESSORS_ONLN`. Each script reads `/dev/null` and writes its output to its own file, in a temporary folder that the run names at the start. As each finishes, which `wait -n -p` reports (bash 5.1 or later; Declare-BashScript requires 5.3), its output prints whole, then a line with its result and time.
  - Once a minute, as the Owner directed, a line says where the run stands: its time, how many scripts are done, failed and waiting, and each script still running, with its time and the cases it has reported, such as `at 1 min 0 s: 1 of 2 tests done, 0 failed and 0 waiting; running Test-Slow (1 min 0 s, 12 cases)`.
  - Each script runs in a process group of its own, so an interrupt stops every running script and its children, and prints what each wrote before it stopped.
  - It fails as before, with 70 EX_SOFTWARE (internal software error), naming every script that failed. Its manual gave a status that the script never returned. It now names each status as sysexits.h does, with its meaning, and says what any other status means.
  - `--share <k>/<n>` runs every n-th script of the sorted list, starting at the k-th, so `--share 1/2` and `--share 2/2` together run every script exactly once, including one added later. Pull request 2's CI uses it.
  - `share/man/man1/Test-Here.1` describes the options, the output and the minute lines, and `share/bash-completion/completions/Test-Here` completes the options.
  - Verified on 2026-12-20. On the workstation, `bin/Test-Here` passed at 16, 3, 2 and 1 scripts at a time (section 2). On stand-in scripts in a scratch folder: with `--jobs 2`, a script that fails and a file that cannot run both failed, named in name order, and the run exited with 70 EX_SOFTWARE (internal software error); a script's lines printed together; `--share 1/2` and `--share 2/2` ran every script once; a SIGTERM mid-run ended it with 143 SIGTERM (terminated), printed the running script's partial output and stopped its child; and a 130-second script drew a line at 1 and at 2 minutes, with its case count.
- [x] **make runs the gates, the tests and the builds at once.** In `Makefile`:
  - `JOBS` defaults to the CPU count, and `MAKEFLAGS += --jobs=$(JOBS) --output-sync=target` runs `check`'s six prerequisites at once, each one's output printed whole when it finishes. `JOBS=1` runs them one at a time, and Test-Here's scripts too, since `script-test` passes `--jobs $(JOBS)` on. GNU make 4.4.1 honors both flags when the Makefile sets them: on 2026-12-20, three two-second targets took 2 s. An older make warns that it runs the targets one at a time.
  - `test` gets a second prerequisite beside `go-test`: a new target, `script-test`, that holds the recipe `test` has at line 128 (`HOSTS`, Windows or `bin/Test-Here`). The Go tests and the script tests then run at once. `check` lists `test` first, so that its longest prerequisite starts first.
  - `script-test`'s recipe line is marked `+`, whose output `--output-sync=target` does not hold, so the scripts' output and the minute lines show as they come. `make -n`, `-t` and `-q` run a line marked `+`, so there the line runs `:` instead.
  - `build` depends on one target per platform in `$(call select,host)`, such as `build-darwin-arm64`, each running the loop body at line 68 for its platform. `make build PLATFORM=all` then builds the five executables at once.
  - The comment in `.github/workflows/ci.yaml` on `make check` says that it runs the gates and the tests at once. CI needs no other change: `quality-gate` runs `make check`, and `test-macos` runs `make test`.
  - Verified on 2026-12-20, on the workstation. The five gates and the Go tests passed, in 13 s at once and 25 s with `JOBS=1`. Through `make script-test`, the minute lines arrived as they were printed, not when the scripts ended. With a stand-in `bin/Test-Here`, `make -n`, `-t` and `-q`, alone or with other flags, did not run it, and a plain `make` did. In a scratch export, `make build PLATFORM=all` wrote the five executables, each for its OS and architecture as `file` reports, and this worktree's tracked executables stayed unchanged. `make check` as a whole runs on this pull request's `quality-gate`.
- [x] **Test-OnHosts tests the hosts at once.** In `bin/Test-OnHosts`, the loop at line 231:
  - Each host's run starts in the background, in a process group of its own, whether this machine's `bin/Test-Here`, `run_on_unix` or `run_on_windows`, and writes to its own file, in a folder that the run names at the start. When a host finishes, its output prints whole under its name. A host named twice runs twice, except that a macOS or Linux host's second run finds the first's branch in its clone and stops. An interrupt stops every host's run and prints what each wrote.
  - It fails as before, with 70 EX_SOFTWARE (internal software error), naming every host that failed, in the order given. Its manual gave a status that the script never returned, and now names each status as Test-Here's does.
  - Once a minute from 70 s, lines say how many hosts are done and failed and, for each host still running, its time and the last minute line its Test-Here printed. `Test-Here.ps1` prints none, so a Windows host's line gives its time alone.
  - Nothing local is shared. A macOS or Linux host tests in its writ clone of noblefactor-engprod, switched for the run to this branch as GitHub has it, which must be at this working tree's head, and switched back by a trap set first. A Windows host gets a folder of its own, named with a GUID, and the tree over ssh from `tree_archive`. The runs share the ssh agent, which ssh supports.
  - Why the clone: on 2026-12-20 the copy of `Home`, `bin` and `tests` failed `Test-CredentialsCheck` and `Test-TriageTemplates` on Linux, which read `workflow-templates` and `.github`. On 2026-12-22 the Owner directed testing the pushed branch in each host's own clone instead.
  - `share/man/man1/Test-OnHosts.1` describes the change.
  - Verified on 2026-12-20, on stand-in scripts in a scratch folder. `localhost localhost no-such-host.invalid` ran both localhost runs at once, failed the unreachable host in 0 s, named it alone, and exited with 70 EX_SOFTWARE (internal software error). A 130-second script drew lines at 70 s and 130 s that carried its Test-Here line. A SIGTERM mid-run ended it with 143 SIGTERM (terminated), printed the partial output, and left nothing running.
  - Verified on 2026-12-22. In each host's own clone at 1a66643, every test passed on Media-Server.local (macOS) in 8 min 35 s and on danoble-ud24-1.local (Linux) in 3 min 9 s, and both clones ended on develop. With this Test-OnHosts, `make test HOSTS='Media-Server.local danoble-ud24-1.local'` started both hosts at once and passed every test on both: on Linux in 3 min 31 s, and on macOS in 34 min 21 s, nearly all of it `Test-StarGitHub`; the cause of that slowdown is not established, since the same host took 8 min 35 s alone 40 minutes before. Both clones ended on develop. A SIGTERM to `Test-OnHosts` mid-run on Linux ended it with 143 SIGTERM (terminated); the host's tests stopped, and its clone came back on develop with the run's branch deleted, within 45 s, when its `Test-Here` next printed.
- [x] **Deliver.** All seven checks pass, and the description records each check's time on the last run. Expected: `quality-gate` falls to about 7 minutes, the time of `Test-StarGitHub` on Linux plus setup. `test-macos` hardly moves, since `Test-StarGitHub` alone is 706 s of it; pull request 2 removes that floor.

## 4. Pull request 2: Test-StarGitHub in six parts, on two Macs

Branch `feature/718-star-tests-in-parts`. Its description says `Closes #718`.

- [x] **Check that the Mac gains.** On pull request 1's last run, `test-macos` ran the seven scripts at once on 3 CPUs. Compare `Test-StarGitHub`'s time there with its 706 s alone. If running beside the others slowed it by more than a third, stop and bring the numbers to the Owner, since parts on one Mac would then gain little and the design needs revisiting. On 2026-12-22 it took 847 s at f19d6dc, 20% more, so the split went ahead.

- [x] **Test-StarGitHub's shared setup moves to a library.** `tests/lib/StarGitHub.bash` holds it, and `tests/Test-StarGitHub` sources it. It moves:
  - Everything before the first scenario, lines 1 to 1937: the helpers, the stand-ins, the fixtures, the run directory and the data directory.
  - Every definition that a later scenario reuses and that does not depend on an earlier scenario's results. These are the functions `world_set` (line 5136), `failed_login` (5776) and `refuses` (5897), and the constants and jq programs defined between scenarios, among them `writes` (2203), `reference` (2211), `client_variable` (2218), `app_fixtures` (2222), `model_nf` (2231), `org_template` (2401) and `fingerprint` (2519). A definition that depends on an earlier result stays with the scenarios that use it. The list is a start: the analysis behind it checked variables and two run-directory files, not the remotes, home, cache or data directories, so each part passing alone is the real test.
  - The writer of `task.md` at line 4543, which scenarios read up to line 4987.
  - The run's last line gives the case count, such as "every one of the 763 cases passed".
  - Verify: `tests/Test-StarGitHub` passes with the case count `develop` has, 763 at `e320c0b`.
  - Built on 2026-12-22, with all 763 cases passing. The library holds what more than one part uses, so `world_set`, `failed_login`, `refuses` and `fingerprint` stay in the one part that uses each. Two functions replace setup that cases shared: `model_accounts`, which makes the accounts, the Apps and `model_nf`, and `form_accounts`, which makes the issue forms and `task.md`.
- [x] **Test-StarGitHub runs as six scripts.** `tests/Test-StarGitHub-1` to `tests/Test-StarGitHub-6` replace it. Each sources the library, which gives it its own run directory, and holds a contiguous run of scenarios. The cuts fall by line, before the scenarios at lines 2560 (scenario 33), 3275 (71), 4103 (110), 4803 (149) and 5407 (195), so each part took roughly a sixth of the 706 s on the Mac on #717. A cut goes only where the scenario after it makes every file and variable it reads, apart from the library's. If one does not, move the cut or the definition, and record which here.
  - Verify: each part passes alone, and all six pass at once under `bin/Test-Here`. Their case counts add up to the single script's.
  - Built on 2026-12-22, cut before scenarios 33, 62, 107, 147 and 195. Scenarios 62 and 107 begin a group whose definitions then stay in one part, and 147 keeps the parts even: on #717 each part's scenarios took from 105 to 124 s. Scenarios 33, 39, 195 and 221 now make the repositories, secrets and key that earlier ones had left them.
- [x] **CI runs the macOS tests on two Macs.** In `.github/workflows/ci.yaml`:
  - `test-macos-part`, a matrix of shares 1 and 2, runs the steps `test-macos` has, with `make test` replaced by `bin/Test-Here --jobs 6 --share <k>/2`. Share 2, the shorter, also runs `make go-test`.
  - `test-macos` runs on `ubuntu-26.04`, so it takes no Mac. It needs `test-macos-part`, runs with `if: always()`, and fails unless `needs.test-macos-part.result` is `success`. The ruleset on `develop` requires a check named `test-macos`, which this keeps, and a part that failed, was skipped or was canceled fails it.
  - Two Macs, not more: the Team plan runs 5 macOS jobs at a time for the whole organization ([Actions limits](https://docs.github.com/en/actions/reference/limits)), and two leave three for other runs. Each Mac runs its six scripts at once: at three, one for each processor, the last long one would run alone.
  - GitHub lists a job that needs others only once they end, so the pull request script template waits for `test-macos` after the parts.
  - The CI sentence in `README.md`, line 79, describes the two Macs.
  - Verify: both parts and `test-macos` pass. A temporary commit that makes one part fail makes `test-macos` fail, and the next commit removes it. A canceled run leaves `test-macos` failed, not skipped.
  - Verified on 2026-12-22, on #735: `test-macos` failed [when a part failed](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/51201834920/attempts/1) and [when the parts were canceled](https://github.com/NobleFactor/noblefactor-engprod/actions/runs/51201834920/attempts/2), and passed on the last commit.
- [x] **Deliver.** All checks pass. A comment on #718 gives each check's time on the last run against section 2's baseline, and `bin/Test-Here`'s time on the Owner's workstation before and after, each run with nothing else running. The estimate: `test-macos` and `quality-gate` each under 5 minutes.
  - Measured on #735: `quality-gate` took 4 min 52 s, down from 8 min 31 s. `test-macos` took 5 min 16 s, down from 15 min 8 s, 16 s over the estimate. On the Owner's workstation, `bin/Test-Here` took 2 min 26 s, down from 13 min 4 s.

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
