# shellcheck shell=bash
# shellcheck disable=SC2034 # The tests that source this file use its variables.

# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Noble Factor. All rights reserved.

# StarGitHub.bash - What the tests of the com.noblefactor.ops.GitHub star extension share: a stand-in gh and the GitHub
# it answers for, the functions that run star and count cases, and the jq programs and fixtures more than one of them
# uses. A test sources it first, runs its cases, and ends with report_cases. Each has a run directory of its own, so the
# tests run at once (#718). A case makes what it reads, or its part does, and a new case takes the next free number, in
# the part that tests its subject.

[[ -r "$(dirname "$0")/../Home/common/.local/bin/Declare-BashScript" ]] || {
    printf '%s: cannot find Declare-BashScript in %s\n' "${0##*/}" "$(dirname "$0")/../Home/common/.local/bin" >&2
    exit 72 # EX_OSFILE
}

# The helper sources Set-Environment from ${XDG_DATA_HOME:-$HOME/.local/share}/shell/functions. This checkout's is the
# file under review, so the test points XDG_DATA_HOME at it while the helper loads; each star the test runs gets an
# XDG_DATA_HOME of its own, holding a copy of this checkout's extension.
XDG_DATA_HOME="$(cd "$(dirname "$0")/../Home/common/.local/share" && pwd)" || exit 72 # EX_OSFILE
export XDG_DATA_HOME

# shellcheck source=Declare-BashScript
source "$(dirname "$0")/../Home/common/.local/bin/Declare-BashScript" "$0" "help" "h" "$@"
require_command git jq mktemp star

declare -r extension_name=com.noblefactor.ops.GitHub
extension_source="${XDG_DATA_HOME}/devlore/star/extensions/${extension_name}"
declare -r extension_source

# What the daily credentials check proves a token or an app has, which the check star's commands make must ask no more than
# (#741).
credentials_config="$(cd "$(dirname "$0")/../workflow-templates" && pwd)/credentials-check.json"
declare -r credentials_config

###########
# Functions
###########

# cleanup removes the run's directory, which holds every case's extension, fixtures and calls, however the run ends;
# with TEST_STAR_GITHUB_KEEP set, it keeps the directory and names it, for a failing case's calls to be read.
#
# Returns:
#   - 0, the run's directory gone, or kept and named.
function cleanup {
    if [[ -n "${run_directory:-}" && -d "${run_directory}" ]]; then
        if [[ -n "${TEST_STAR_GITHUB_KEEP:-}" ]]; then
            printf 'kept: %s\n' "${run_directory}" >&2
            return 0
        fi
        rm -rf -- "${run_directory}"
    fi
}

# make_extension lays out an extension directory as writ deploys one: this checkout's manifest, commands, reference
# models and templates, linked, and no model file: an account's model is what GitHub holds, which the stand-in serves
# (#426).
#
# Parameters:
#   - `$1`: the data directory to make, which star is given as XDG_DATA_HOME.
#
# Returns:
#   - 0, with `$1`/devlore/star/extensions/com.noblefactor.ops.GitHub laid out.
function make_extension {
    local directory="$1/devlore/star/extensions/${extension_name}"

    mkdir -p -- "${directory}"
    ln -s -- "${extension_source}/extension.yaml" "${directory}/extension.yaml"
    ln -s -- "${extension_source}/commands" "${directory}/commands"
    ln -s -- "${extension_source}/reference" "${directory}/reference"
    ln -s -- "${extension_source}/templates" "${directory}/templates"
}

# override gives one data directory's GitHub a piece of its own: the stand-in answers `$1`/fixtures/`$2` before the
# run's fixture of the same path, so that a case may change what GitHub holds.
#
# Parameters:
#   - `$1`: the data directory make_extension made.
#   - `$2`: the fixture's path under fixtures, as the stand-in looks it up.
#   - standard input: the fixture.
#
# Returns:
#   - 0, the fixture written.
function override {
    mkdir -p -- "$(dirname "$1/fixtures/$2")"
    cat >"$1/fixtures/$2"
}

# remote makes an account's .github repository on the stand-in's GitHub: a bare repository under
# ${run_directory}/remotes whose main holds a README and, when given, model.yaml. Whatever an earlier one of the same
# name left goes with it: its pull requests, its CI's setting, and the clone a backup left in the run's home.
#
# Parameters:
#   - `$1`: the account.
#   - `$2`: model.yaml's content; optional, none by default.
#
# Returns:
#   - 0, the repository made.
function remote {
    local bare="${run_directory}/remotes/$1/.github.git" seed="${run_directory}/seed-$1" pulls="${run_directory}/remotes/pulls"

    rm -rf -- "${bare}" "${seed}" "${run_directory}/remotes/$1/.github.ci" "${run_directory}/home/Workspace/$1/.github"
    if [[ -f "${pulls}" ]]; then
        grep -v "^pr $1/.github " "${pulls}" >"${pulls}.kept" || true
        mv -- "${pulls}.kept" "${pulls}"
    fi
    git init --quiet --bare --initial-branch=main "${bare}"
    git init --quiet --initial-branch=main "${seed}"
    printf '# .github\n' >"${seed}/README.md"
    [[ -z "${2:-}" ]] || printf '%s\n' "$2" >"${seed}/model.yaml"
    HOME="${run_directory}/home" git -C "${seed}" add --all
    HOME="${run_directory}/home" git -C "${seed}" commit --quiet -m "seed"
    git -C "${seed}" push --quiet "${bare}" main
    rm -rf -- "${seed}"
}

# main_holds_model succeeds when an account's .github repository's main holds, as model.yaml, what get returns for it
# as YAML, in `get_yaml`.
#
# Parameters:
#   - `$1`: the account.
#
# Returns:
#   - 0 when they match; 1 otherwise.
function main_holds_model {
    [[ -n "${get_yaml}" && "$(git --git-dir="${run_directory}/remotes/$1/.github.git" show main:model.yaml 2>/dev/null)" == "${get_yaml}" ]]
}

# ci sets how the CI of an account's .github repository behaves on the stand-in's GitHub. With none, the default, main
# requires no check and no workflow runs. With pass or fail, main requires quality-gate, and the head commit's workflow
# run appears on the third read of its runs, is in progress on the fourth, and has finished on the fifth, its check
# passing or failing. With never, main requires quality-gate and no run starts. With private or refused, GitHub refuses
# to read the branch's rules, with the 403 it gives a private repository of a free user account (#538); the repository
# is private with private, public with refused.
#
# Parameters:
#   - `$1`: the account.
#   - `$2`: none, pass, fail, never, private or refused.
#
# Returns:
#   - 0, the setting written.
function ci {
    printf '%s\n' "$2" >"${run_directory}/remotes/$1/.github.ci"
}

# repository makes a repository on the stand-in's GitHub, a bare repository under ${run_directory}/remotes whose main
# holds a README and the files given; one made before goes first, with the clone of it left in the run's home.
#
# Parameters:
#   - `$1`: the repository, owner/name.
#   - `${@:2}`: the files, each path=content.
#
# Returns:
#   - 0, the repository made.
function repository {
    local name="$1" bare="${run_directory}/remotes/$1.git" seed="${run_directory}/seed-${1//\//-}" file
    shift 1

    rm -rf -- "${bare}" "${seed}" "${run_directory}/home/Workspace/${name}"
    git init --quiet --bare --initial-branch=main "${bare}"
    git init --quiet --initial-branch=main "${seed}"
    printf '# %s\n' "${name#*/}" >"${seed}/README.md"
    for file in "$@"; do
        mkdir -p -- "$(dirname "${seed}/${file%%=*}")"
        printf '%s\n' "${file#*=}" >"${seed}/${file%%=*}"
    done
    HOME="${run_directory}/home" git -C "${seed}" add --all
    HOME="${run_directory}/home" git -C "${seed}" commit --quiet -m "seed"
    git -C "${seed}" push --quiet "${bare}" main
    rm -rf -- "${seed}"
}

# todo_beside succeeds when one of the three lines before the line of an extension command's file that splits a flag's
# comma-separated value carries the TODO naming noblefactor-engprod#315 by its URL, and the TODO names the flag (#557).
#
# Parameters:
#   - `$1`: the file, under the extension's commands.
#   - `$2`: the flag, as the TODO names it.
#   - `$3`: the text of the line that splits the flag's value.
#
# Returns:
#   - 0 when the TODO is beside the split; 1 otherwise.
function todo_beside {
    awk -v flag="$2" -v text="$3" '
        index($0, text) {
            window = before3 "\n" before2 "\n" before1
            if (index(window, "TODO(https://github.com/NobleFactor/noblefactor-engprod/issues/315)") && index(window, flag)) found = 1
        }
        { before3 = before2; before2 = before1; before1 = $0 }
        END { exit found ? 0 : 1 }' "${extension_source}/commands/$1"
}

# move_file moves a file on a repository's main on the stand-in's GitHub, in a commit of its own, and prints the commit:
# a plan moved after the merge that closed its issue (#557).
#
# Parameters:
#   - `$1`: the repository, owner/name.
#   - `$2`: the file's path now.
#   - `$3`: its path after.
#
# Returns:
#   - 0, the commit made.
function move_file {
    local bare="${run_directory}/remotes/$1.git" seed="${run_directory}/seed-move-${1//\//-}"

    rm -rf -- "${seed}"
    git clone --quiet "${bare}" "${seed}"
    mkdir -p -- "$(dirname "${seed}/$3")"
    git -C "${seed}" mv -- "$2" "$3"
    HOME="${run_directory}/home" git -C "${seed}" commit --quiet -m "move $2"
    git -C "${seed}" push --quiet origin main
    git -C "${seed}" rev-parse HEAD
    rm -rf -- "${seed}"
}

# commit_model commits a model.yaml to an account's .github repository's main on the stand-in's GitHub, and prints the
# commit.
#
# Parameters:
#   - `$1`: the account.
#   - `$2`: model.yaml's content.
#
# Returns:
#   - 0, the commit made.
function commit_model {
    local bare="${run_directory}/remotes/$1/.github.git" seed="${run_directory}/seed-commit-$1"

    rm -rf -- "${seed}"
    git clone --quiet "${bare}" "${seed}"
    printf '%s\n' "$2" >"${seed}/model.yaml"
    HOME="${run_directory}/home" git -C "${seed}" add model.yaml
    HOME="${run_directory}/home" git -C "${seed}" commit --quiet -m "a backup"
    git -C "${seed}" push --quiet origin main
    git -C "${seed}" rev-parse HEAD
    rm -rf -- "${seed}"
}

# shows succeeds when a repository's main on the stand-in's GitHub holds a file with the content given.
#
# Parameters:
#   - `$1`: the repository, owner/name.
#   - `$2`: the file's path.
#   - `$3`: its content.
#
# Returns:
#   - 0 when it does; 1 otherwise.
function shows {
    [[ "$(git --git-dir="${run_directory}/remotes/$1.git" show "main:$2" 2>/dev/null)" == "$3" ]]
}

# lacks succeeds when a repository's main on the stand-in's GitHub holds no file at the path given.
#
# Parameters:
#   - `$1`: the repository, owner/name.
#   - `$2`: the file's path.
#
# Returns:
#   - 0 when it does not; 1 when it does.
function lacks {
    ! git --git-dir="${run_directory}/remotes/$1.git" cat-file -e "main:$2" 2>/dev/null
}

# same_text succeeds when two texts are the same and not empty.
#
# Parameters:
#   - `$1`, `$2`: the texts.
#
# Returns:
#   - 0 when they match; 1 otherwise.
function same_text {
    [[ -n "$1" && "$1" == "$2" ]]
}

# no_model_cached succeeds when star's cache holds no copy of a model.
#
# Returns:
#   - 0 when none is there; 1 otherwise.
function no_model_cached {
    [[ -z "$(find "${cache_home}" -name '*model*' 2>/dev/null)" ]]
}

# signs_in signs the stand-in's gh in as an account until signs_out, with the scopes given, as a login or a classic token
# has, or with none listed, as an app's token has: an app holds what grants gives it (#741).
#
# Parameters:
#   - `$1`: the account; an app's ends in [bot].
#   - `$2`: where gh found the token: keyring, or the variable that holds it.
#   - `$3`: its scopes, comma-separated; left out, gh lists none.
#
# Returns:
#   - 0, the sign-in written.
function signs_in {
    local -a scopes=()
    [[ $# -lt 3 ]] || scopes=("  - Token scopes: '${3//,/\', \'}'")
    printf '%s\n' "github.com" "  ✓ Logged in to github.com account $1 ($2)" "  - Active account: true" \
        "  - Git operations protocol: https" "${scopes[@]}" >"${run_directory}/remotes/auth-status"
}

# grants gives every installed app the permissions of credentials-check.json, which the daily credentials check proves,
# changed by a jq program: the default changes nothing, and `del(.members)` takes one away (#741).
#
# Parameters:
#   - `$1`: the jq program; optional.
#
# Returns:
#   - 0, the permissions written.
function grants {
    jq "${1:-.}" <<<"$(jq .organization.permissions "${credentials_config}")" \
        >"${run_directory}/remotes/app-permissions.json"
}

# signs_out ends what signs_in and grants set: the stand-in's gh is signed in as tester again, with every scope.
#
# Returns:
#   - 0.
function signs_out {
    rm -f -- "${run_directory}/remotes/auth-status" "${run_directory}/remotes/app-permissions.json"
}

# run_star runs one star command against a case's extension and the stand-in gh, outside any git tree, so that no
# project-local extension or configuration reaches it; or, when `star_directory` is set, in that directory, a clone the
# case made, as star github plan link runs in one (#557).
#
# Sets `output`, `errors` and `status`, and empties the calls the stand-in recorded before it runs. star runs with
# --silent unless `quiet` is set empty: an extension that fails to load says why only in star's narration. Its cache is
# `cache_home`; its home is the run's own, so that a clone goes under its Workspace and a commit names its identity.
#
# Parameters:
#   - `$1`: the data directory make_extension made.
#   - `${@:2}`: star's arguments.
#
# Returns:
#   - 0.
function run_star {
    local data="$1"
    shift 1

    run_program "${data}" star "$@" ${quiet}
}

# run_program runs a program that runs star itself, as a workflow's step does, in the environment run_star gives star,
# and sets and empties what run_star does.
#
# Parameters:
#   - `$1`: the data directory make_extension made.
#   - `${@:2}`: the program and its arguments.
#
# Returns:
#   - 0.
function run_program {
    local data="$1"
    shift 1

    : >"${run_directory}/calls.jsonl"
    : >"${run_directory}/state"
    status=0
    output="$(
        cd "${star_directory:-${run_directory}/work}" &&
            HOME="${run_directory}/home" PATH="${run_directory}/bin:${PATH}" XDG_DATA_HOME="${data}" \
                XDG_CACHE_HOME="${cache_home}" XDG_CONFIG_HOME="${run_directory}/config" \
                XDG_STATE_HOME="${run_directory}/state-home" GH_FIXTURES="${run_directory}/fixtures" \
                GH_REMOTES="${run_directory}/remotes" GH_CALLS="${run_directory}/calls.jsonl" GH_STATE="${run_directory}/state" \
                STAR_TEST_TODAY="${today}" "$@" 2>"${run_directory}/errors"
    )" || status=$?
    errors="$(<"${run_directory}/errors")"
}

# expect checks the last run_star: its status, and a jq program over its output that must print true.
#
# Parameters:
#   - `$1`: the case's name.
#   - `$2`: `ok` for a zero status, `error` for any other, `any` for either.
#   - `$3`: a jq program run over the output, which must print true; empty to check nothing. It sees the calls the
#     stand-in recorded as `$calls`, an array of argument arrays.
#   - `$4`: an extended regular expression a line of the errors must match; optional, empty to check nothing.
#   - `$5`: `json`, the default, when the output is JSON; `text` to give the program the output as one string.
#
# Returns:
#   - 0, the case counted as passed or failed.
function expect {
    local name="$1" want="$2" program="$3" pattern="${4:-}" input="${5:-json}" problem="" verdict
    local -a read_as=()

    case_count=$((case_count + 1))
    if [[ "${want}" == ok && ${status} -ne 0 ]]; then
        problem+="its status was ${status}, not 0; "
    elif [[ "${want}" == error && ${status} -eq 0 ]]; then
        problem+="its status was 0, not an error; "
    fi
    [[ "${input}" == json ]] || read_as=(--raw-input --slurp)
    if [[ -n "${program}" ]]; then
        verdict="$(jq "${read_as[@]}" --raw-output --slurpfile calls "${run_directory}/calls.jsonl" "${program}" \
            <<<"${output}" 2>&1)" || true
        [[ "${verdict}" == true ]] || problem+="the output does not satisfy ${program} (${verdict}); "
    fi
    if [[ -n "${pattern}" ]] && ! grep --quiet --extended-regexp --regexp="${pattern}" <<<"${errors}"; then
        problem+="no line of the errors matches '${pattern}'; "
    fi

    if [[ -z "${problem}" ]]; then
        success "${name}"
        return 0
    fi
    error 0 "${name}: ${problem%; }:"
    printf '    output: %s\n' "${output:0:2000}" >&2
    printf '    errors: %s\n' "${errors:0:2000}" >&2
    failures=$((failures + 1))
}

# check counts a case decided by a command rather than by star's output: a file the run left, or what the stand-in
# answered, as ${run_directory}/state records it.
#
# Parameters:
#   - `$1`: the case's name.
#   - `${@:2}`: the command, which must succeed.
#
# Returns:
#   - 0, the case counted as passed or failed.
function check {
    local name="$1"
    shift 1

    case_count=$((case_count + 1))
    if "$@"; then
        success "${name}"
        return 0
    fi
    error 0 "${name}: this did not hold: $*"
    printf '    errors: %s\n' "${errors:0:2000}" >&2
    failures=$((failures + 1))
}

# base_world prints the world issue move's cases start from (#438, #511), the GitHub the stand-in's schedule and
# scenario operations answer from.
#
#   Schedule: engprod: s1, NobleFactor/alpha#20's, steps 1 to 4: #21 closed, #22, #23 a closed bug, #24, whose Priority
#   is High and which #20's Amendments name; and s2, #30's, steps 1 to 3: #31, #32, #33. Backlog: engprod holds #25,
#   Triage: engprod #26, whose body ends in its Plan and design documents section, and Scenario: engprod's scenario
#   walk, #40's, whose walk numbers three steps, #27 at beat 1, whose body says it was found walking #40. #25 is also a
#   row, step 11, of a closed per-schedule project of 2026-11-01, as #438 itself is. #28 is an epic, #29 a closed task,
#   #41 a task on no project, blocked by #22.
#   Schedule: devlore: d1, NobleFactor/beta#50's, steps 1 and 2: beta#51 and beta#52; beta#53 is a devlore task on no
#   project. Scenario: devlore: other, beta#54's, whose walk numbers no step, #43 at beat 2.
#   Schedule: test-user: u1, test-user/personal#10's, step 1: personal#11; personal#12 a task on no project. Triage:
#   test-user holds nothing, and Scenario: test-user's user walk, personal#20's, numbers two steps.
#   Each Schedule project has the Schedule, Step, Status, Worktree and Iteration fields, and each Scenario project the
#   Scenario, Beat and Status fields, each field's ID its project's own. engprod's members are stand-in and member;
#   devlore's, other. gh runs as stand-in.
#   NobleFactor's Area and Priority issue fields are named by their IDs and their options', as star github schedule open
#   and scenario open set them (#509).
function base_world {
    jq -n '
        def id($repo; $n): "I_" + ($repo | split("/")[1]) + "_" + ($n | tostring);
        def issue($repo; $n; $type; $title; $extra):
            {(id($repo; $n)): ({id: id($repo; $n), repo: $repo, number: $n, title: $title, state: "OPEN", type: $type,
                labels: [], assignees: [], blockedBy: [], body: ""} + $extra)};
        def item($repo; $n; $values): {id: ("IT_" + ($repo | split("/")[1]) + "_" + ($n | tostring)), content: id($repo; $n), values: $values};
        def status: {id: "F_status", name: "Status", dataType: "SINGLE_SELECT", options: [{id: "O_open", name: "Open", description: ""},
            {id: "O_progress", name: "In progress", description: ""}, {id: "O_closed", name: "Closed", description: ""}]};
        def schedule_fields($options): [{id: "F_schedule", name: "Schedule", dataType: "SINGLE_SELECT", options: $options},
            {id: "F_step", name: "Step", dataType: "NUMBER"}, status, {id: "F_worktree", name: "Worktree", dataType: "TEXT"},
            {id: "F_iteration", name: "Iteration", dataType: "ITERATION"}];
        def body($option; $amendments): "## Deliverable\n\nWhat \($option) delivers.\n\n## Steps\n\nThe steps are the rows under \($option).\n\n## Amendments\n\n" + $amendments;
        def walk($steps): "### What the person wants to do\n\nTo walk.\n\n### How to walk through it\n\n" + $steps
            + "\n### The features it uses\n\nWalking.\n";
        def scenario_fields($options): [{id: "F_scenario", name: "Scenario", dataType: "SINGLE_SELECT", options: $options},
            {id: "F_beat", name: "Beat", dataType: "NUMBER"}, status];
        def step($s; $n; $status): {Schedule: $s, Step: $n, Status: $status};
        {viewer: "stand-in", teams: {engprod: ["stand-in", "member"], devlore: ["other"]},
        issue_fields: {IF_area: {name: "Area", options: {o_product: "Product", o_engineering: "Engineering"}},
            IF_priority: {name: "Priority", options: {o_urgent: "Urgent", o_high_priority: "High", o_medium_priority: "Medium",
                o_low_priority: "Low"}},
            IF_resolution: {name: "Resolution", options: {o_declined: "Declined", o_duplicate: "Duplicate", o_invalid: "Invalid"}},
            IF_severity: {name: "Severity", options: {o_critical: "Critical", o_high: "High", o_medium: "Medium", o_low: "Low", o_na: "N/A"}}},
        issues: (
            issue("NobleFactor/alpha"; 20; "Schedule"; "Schedule: s1"; {body: body("s1"; "- 2026-11-01, on the owner'"'"'s word: step 4 was added, Task NobleFactor/alpha#24.\n")})
            + issue("NobleFactor/alpha"; 21; "Task"; "the first step"; {state: "CLOSED"})
            + issue("NobleFactor/alpha"; 22; "Task"; "the second step"; {})
            + issue("NobleFactor/alpha"; 23; "Bug"; "the third step"; {state: "CLOSED"})
            + issue("NobleFactor/alpha"; 24; "Task"; "the fourth step"; {priority: "High"})
            + issue("NobleFactor/alpha"; 25; "Task"; "a task from the backlog"; {})
            + issue("NobleFactor/alpha"; 26; "Bug"; "a bug from triage"; {body: ("### What happened\n\nIt broke.\n\n"
                + "### Plan and design documents\n\n| Kind | Document |\n| --- | --- |\n| Plan | Not yet opened |\n")})
            + issue("NobleFactor/alpha"; 27; "Task"; "a task found walking"; {body: "Found while walking #40\n"})
            + issue("NobleFactor/alpha"; 28; "Epic"; "an epic"; {})
            + issue("NobleFactor/alpha"; 29; "Task"; "a closed task"; {state: "CLOSED"})
            + issue("NobleFactor/alpha"; 30; "Schedule"; "Schedule: s2"; {body: body("s2"; "- 2026-11-02, on the owner'"'"'s word: steps 1 to 3 were added.\n")})
            + issue("NobleFactor/alpha"; 31; "Task"; "s2 first"; {})
            + issue("NobleFactor/alpha"; 32; "Task"; "s2 second"; {})
            + issue("NobleFactor/alpha"; 33; "Task"; "s2 third"; {})
            + issue("NobleFactor/alpha"; 40; "Scenario"; "Scenario: walk"; {body: walk("1. Open it.\n2. Walk it.\n   1. Slowly.\n3. Close it.\n")})
            + issue("NobleFactor/alpha"; 41; "Task"; "a spare task"; {blockedBy: [id("NobleFactor/alpha"; 22)]})
            + issue("NobleFactor/alpha"; 43; "Task"; "a task on another scenario"; {})
            + issue("NobleFactor/beta"; 50; "Schedule"; "Schedule: d1"; {body: body("d1"; "")})
            + issue("NobleFactor/beta"; 51; "Task"; "d1 first"; {})
            + issue("NobleFactor/beta"; 52; "Task"; "d1 second"; {})
            + issue("NobleFactor/beta"; 53; "Task"; "a devlore task"; {})
            + issue("NobleFactor/beta"; 54; "Scenario"; "Scenario: other"; {body: walk("Wander, then stop.\n")})
            + issue("test-user/personal"; 10; null; "Schedule: u1"; {labels: ["schedule"], body: body("u1"; "")})
            + issue("test-user/personal"; 11; null; "u1 first"; {labels: ["task"]})
            + issue("test-user/personal"; 12; null; "a personal task"; {labels: ["task"]})
            + issue("test-user/personal"; 20; null; "Scenario: user walk"; {labels: ["scenario"], body: walk("1. Begin.\n2. End.\n")})),
        projects: {
            PVT_s_eng: {id: "PVT_s_eng", title: "Schedule: engprod", number: 26,
                fields: schedule_fields([{id: "O_s1", name: "s1", description: "NobleFactor/alpha#20"},
                    {id: "O_s2", name: "s2", description: "NobleFactor/alpha#30"}]),
                items: [item("NobleFactor/alpha"; 20; {Schedule: "s1", Status: "Open"}),
                    item("NobleFactor/alpha"; 21; step("s1"; 1; "Closed")), item("NobleFactor/alpha"; 22; step("s1"; 2; "Open")),
                    item("NobleFactor/alpha"; 23; step("s1"; 3; "Closed")), item("NobleFactor/alpha"; 24; step("s1"; 4; "Open")),
                    item("NobleFactor/alpha"; 30; {Schedule: "s2", Status: "Open"}),
                    item("NobleFactor/alpha"; 31; step("s2"; 1; "Open")), item("NobleFactor/alpha"; 32; step("s2"; 2; "Open")),
                    item("NobleFactor/alpha"; 33; step("s2"; 3; "Open"))]},
            PVT_b_eng: {id: "PVT_b_eng", title: "Backlog: engprod", number: 25, fields: [status],
                items: [item("NobleFactor/alpha"; 25; {Status: "Open"})]},
            PVT_t_eng: {id: "PVT_t_eng", title: "Triage: engprod", number: 5, fields: [status],
                items: [item("NobleFactor/alpha"; 26; {Status: "Open"})]},
            PVT_c_eng: {id: "PVT_c_eng", title: "Scenario: engprod", number: 27,
                fields: scenario_fields([{id: "O_walk", name: "walk", description: "NobleFactor/alpha#40"}]),
                items: [item("NobleFactor/alpha"; 40; {Scenario: "walk", Status: "Open"}),
                    item("NobleFactor/alpha"; 27; {Scenario: "walk", Beat: 1, Status: "Open"})]},
            PVT_c_dev: {id: "PVT_c_dev", title: "Scenario: devlore", number: 30,
                fields: scenario_fields([{id: "O_other", name: "other", description: "NobleFactor/beta#54"}]),
                items: [item("NobleFactor/beta"; 54; {Scenario: "other", Status: "Open"}),
                    item("NobleFactor/alpha"; 43; {Scenario: "other", Beat: 2, Status: "Open"})]},
            PVT_old: {id: "PVT_old", title: "Schedule: issue tracking, iteration 1", number: 12, closed: true,
                fields: [{id: "F_lane", name: "Step", dataType: "NUMBER"}, status],
                items: [{id: "IT_old_25", content: id("NobleFactor/alpha"; 25), values: {Step: 11, Status: "Open"}}]},
            PVT_s_dev: {id: "PVT_s_dev", title: "Schedule: devlore", number: 29,
                fields: schedule_fields([{id: "O_d1", name: "d1", description: "NobleFactor/beta#50"}]),
                items: [item("NobleFactor/beta"; 50; {Schedule: "d1", Status: "Open"}),
                    item("NobleFactor/beta"; 51; step("d1"; 1; "Open")), item("NobleFactor/beta"; 52; step("d1"; 2; "Open"))]},
            PVT_s_user: {id: "PVT_s_user", title: "Schedule: test-user", number: 7,
                fields: schedule_fields([{id: "O_u1", name: "u1", description: "test-user/personal#10"}]),
                items: [item("test-user/personal"; 10; {Schedule: "u1", Status: "Open"}),
                    item("test-user/personal"; 11; step("u1"; 1; "Open"))]},
            PVT_t_user: {id: "PVT_t_user", title: "Triage: test-user", number: 9, fields: [status], items: []},
            PVT_c_user: {id: "PVT_c_user", title: "Scenario: test-user", number: 8,
                fields: scenario_fields([{id: "O_uwalk", name: "user walk", description: "test-user/personal#20"}]),
                items: [item("test-user/personal"; 20; {Scenario: "user walk", Status: "Open"})]}}}
        | .projects |= with_entries(.key as $project | .value.fields |= map(.id += "_" + $project))'
}

# world gives one of add's cases its GitHub: base_world, changed by a jq program when one is given, as the world the
# stand-in's schedule operations answer from.
#
# Parameters:
#   - `$1`: a jq program to change base_world by; optional, none by default.
#
# Returns:
#   - 0, the world written.
function world {
    base_world | jq "${1:-.}" >"${run_directory}/remotes/world.json"
}

# world_holds succeeds when a jq program over the world, as the last run left it, prints true.
#
# Parameters:
#   - `$1`: the jq program.
#
# Returns:
#   - 0 when it prints true; 1 otherwise.
function world_holds {
    [[ "$(jq "$1" "${run_directory}/remotes/world.json")" == true ]]
}

# calls_hold succeeds when a jq program over the calls the last run made, as one array of argument arrays, prints true.
#
# Parameters:
#   - `$1`: the jq program.
#
# Returns:
#   - 0 when it prints true; 1 otherwise.
function calls_hold {
    [[ "$(jq --slurp "$1" "${run_directory}/calls.jsonl")" == true ]]
}

# plan_world gives one of plan link's cases its issues (#557), ${run_directory}/remotes/plan-issues.json, which the
# stand-in's starPlan operations answer from and its writes change: each issue of a JSON object on standard input, by
# its key, owner/name#N, with its body, and its kind, Issue unless it says PullRequest; its node ID and URL made from
# its key. The plans are files on the default branches of the repositories the case makes with repository.
#
# Parameters:
#   - standard input: the issues, as a JSON object.
#   - `$1`: true to make each write answer as done while the body stays as it was; optional, false by default.
#
# Returns:
#   - 0, the issues written.
function plan_world {
    jq -c --argjson drop "${1:-false}" '{drop_write: $drop, issues: (with_entries(.key as $k | .value |= ({kind: "Issue", body: ""}
        + . + {id: ("I_" + ($k | split("/")[1] | gsub("[#.-]"; "_"))), url: ("https://github.com/" + ($k | sub("#"; "/issues/")))})))}' \
        >"${run_directory}/remotes/plan-issues.json"
}

# plan_holds succeeds when a jq program over the issues, as the last run left them, prints true. It is given the
# library plan_library defines.
#
# Parameters:
#   - `$1`: the jq program.
#
# Returns:
#   - 0 when it prints true; 1 otherwise.
function plan_holds {
    [[ "$(jq "${plan_library}$1" "${run_directory}/remotes/plan-issues.json")" == true ]]
}

# plan_text prints a plan as the repositories hold them: its frontmatter, with a title carrying an unquoted colon, which
# is no YAML, so that a case reads only the keys the command decodes; its issue: line; the lines of frontmatter given;
# and its body.
#
# Parameters:
#   - `$1`: what the issue: line says, as YAML.
#   - `$2`: more frontmatter, each line ending in a newline; optional, none by default.
#   - `$3`: the plan's body; optional, none by default.
#
# Returns:
#   - 0, the plan printed.
function plan_text {
    printf -- '---\ntitle: Plan: a plan for a test\nissue: %s\nstatus: active\n%s---\n\n# Plan\n\n%s' "$1" "${2:-}" "${3:-}"
}

# issue_form prints an issue form as each account's .github repository holds it (read 2026-12-23): its name, what sets
# its issues' type, its Area dropdown, its textareas, and its Plan and design documents textarea with its default table
# (#509, #572).
#
# Parameters:
#   - `$1`: the form's name, its issue type.
#   - `$2`: what sets its type: type: <type> in an organization's form, labels: and its label in a user account's.
#   - `${@:3}`: its textareas before the documents one, in its order, each id=label, or id?=label for one that the form
#     leaves optional, or id=label|value for one whose value the form starts with.
#
# Returns:
#   - 0, the form printed.
function issue_form {
    local name="$1" sets="$2" textarea id label required
    shift 2

    printf 'name: %s\ndescription: A %s\n%s\nbody:\n' "${name}" "${name,,}" "${sets}"
    printf -- '- type: dropdown\n  id: area\n  attributes:\n    label: Area\n    options:\n    - Product\n    - Engineering\n'
    printf '  validations:\n    required: true\n'
    for textarea in "$@"; do
        id="${textarea%%=*}" label="${textarea#*=}" required=true
        [[ "${id}" != *\? ]] || required=false
        printf -- '- type: textarea\n  id: %s\n  attributes:\n    label: %s\n' "${id%\?}" "${label%%|*}"
        [[ "${label}" != *'|'* ]] || printf '    value: |\n      %s\n' "${label#*|}"
        printf '  validations:\n    required: %s\n' "${required}"
    done
    printf -- '- type: textarea\n  id: documents\n  attributes:\n    label: Plan and design documents\n    value: |\n'
    printf '      | Kind | Document |\n      | --- | --- |\n      | Plan | Not yet opened |\n'
    printf '  validations:\n    required: true\n'
}

# write_stand_in writes the stand-in for gh to the run's bin directory.
#
# It records each call as a JSON array of its arguments, one per line of ${GH_CALLS}, and answers from ${GH_FIXTURES}:
# a GraphQL request by the operation name the extension gives it, a REST request by its path. Every fixture file is a
# JSON array of responses, one per page; --paginate answers every page and a request without it the first, and --jq
# is applied to each, as gh does. An addition to a project is remembered in ${GH_STATE}, so that reading the row back
# finds it.
#
# A fixture may be the data directory's own, under ${XDG_DATA_HOME}/fixtures, which a case gives it with override; it
# is answered before the run's. A login in a fixture's path matches in any case, as GitHub's logins do (#485), and a
# REST fixture of more than one page answers its first with a Link header naming the next, as GitHub does (#484). An
# account's .github repository is a bare repository under ${GH_REMOTES}, which `repo view`, `repo create` and `repo
# clone` answer from, and a pull request opened on it is merged by moving its main to the pull request's branch: the
# git side of `star github model backup` (#426). Its pull requests are remembered in ${GH_REMOTES}/pulls, across runs,
# so that a backup run again finds the one an earlier run left open; its main's rules, its head commit's workflow runs
# and its checks are as the case's ci set them.
#
# The stand-in for sleep records how long it was asked to wait, among gh's calls, and returns at once. The stand-in for
# date answers `date -u +%Y-%m-%d`, the day star dates what it writes by, with ${STAR_TEST_TODAY}, the day the suite
# began, so that a run that crosses midnight UTC dates each write as the cases expect; any other use is the real date's.
#
# A write, a REST call with -X or a GraphQL mutation, is recorded among the calls and answered with a new ID; a secret
# set is remembered, value and all, a newline written as \n, in ${GH_REMOTES}/secrets, on a repository or an
# organization, so that a case can read back the token it was given. An organization secret is visible to all its
# repositories unless ${GH_REMOTES}/secret-visibility says otherwise, as `<organization> <name> selected
# <repository>,<repository>`; and a listing of a repository's or an organization's secrets, and of the organization
# secrets that reach a repository, is refused, HTTP 403, for one ${GH_REMOTES}/secrets-refused names (#451).
#
# Any repository under ${GH_REMOTES} answers what apply reads and writes of it (#437): GitHub's record of it, its files
# raw at a revision, the git data API apply commits through, a ref, a commit, a tree, and its variables, remembered in
# ${GH_REMOTES}/variables. A body sent with --input - is read from standard input.
#
# The schedule and scenario commands' operations (#438, #511, #509, #512), starViewer and every starStep one, answer
# from one world, ${GH_REMOTES}/world.json, which a case writes with world and its writes change, through world.jq
# beside the stand-in, so that a read after a write finds it, as GitHub's would: a project found by its title, a comment
# kept on its issue, an issue filed, and an issue closed, among them. How an issue closed is what a case gives it: its
# stateReason, its closedAt, its references, the pull requests GitHub records as closing it, and its closer. The world
# may name an operation to fail once, fail_on, after letting fail_skip calls of it through, none by default; one whose
# write is kept and its answer lost, once, fail_after (#609); and another writer's change to make after an operation's
# first answer, change. Each issue keeps its history, its comments, closes and reopens at the world's clock, as GitHub's
# timeline does (#609).
#
# star github plan link's operations (#557): starPlanBlobs and starPlanAt answer each aliased object(expression:
# "<revision>:<path>") with the file's text from the repository's bare repository under ${GH_REMOTES}, or null;
# starPlanIssues answers each aliased issueOrPullRequest from ${GH_REMOTES}/plan-issues.json, which plan_world writes,
# with the issue's state, its state reason, its last ClosedEvent's closer, its type, its labels and its issue fields, as
# the issue gives them, and a number it lacks with null and a NOT_FOUND error, gh's exit 1 with it, as GitHub and gh
# answer; starPlanWrite sets an issue's body there, unless the case asked that writes not stick, drop_write; and
# starPlanBody reads it back.
#
# Returns:
#   - 0, the stand-ins written and executable.
function write_stand_in {
    mkdir -p -- "${run_directory}/bin"
    cat >"${run_directory}/bin/sleep" <<'SLEEP'
#!/usr/bin/env bash
printf '%s\0' sleep "$@" | jq -c -R -s 'split("\u0000") | .[:-1]' >>"${GH_CALLS}"
SLEEP
    chmod +x "${run_directory}/bin/sleep"
    cat >"${run_directory}/bin/date" <<DATE
#!/usr/bin/env bash
if [[ \$# -eq 2 && \$1 == -u && \$2 == +%Y-%m-%d ]]; then
    printf '%s\\n' "\${STAR_TEST_TODAY:?}"
    exit 0
fi
exec $(command -v date) "\$@"
DATE
    chmod +x "${run_directory}/bin/date"
    cat >"${run_directory}/bin/az" <<'AZ'
#!/usr/bin/env bash
# The stand-in for Azure's CLI, as star reads a vault: source (#451): az account show succeeds unless
# ${GH_REMOTES}/az-signed-out exists, and az keyvault secret show answers --query id or --query value from
# ${GH_REMOTES}/vault, a line `vault <vault> <name> <value>` for each secret, a newline in the value written \n. Its calls
# are recorded among gh's, never a value.
printf '%s\0' az "$@" | jq -c -R -s 'split("\u0000") | .[:-1]' >>"${GH_CALLS}"
case "$1 $2" in
    "account show")
        [[ ! -e "${GH_REMOTES}/az-signed-out" ]] || { printf "ERROR: Please run 'az login' to setup account.\n" >&2; exit 1; }
        exit 0
        ;;
    "keyvault secret")
        if [[ "$3" == set ]]; then
            vault="" name="" file="" tags=() expires=""
            shift 3
            while (($#)); do
                case "$1" in
                    --vault-name) vault="$2" && shift ;;
                    --name) name="$2" && shift ;;
                    --file) file="$2" && shift ;;
                    --expires) expires="$2" && shift ;;
                    --tags) while [[ $# -gt 1 && "$2" != --* ]]; do tags+=("$2") && shift; done ;;
                esac
                shift
            done
            value="$(cat "${file}" && printf x)" && value="${value%x}"
            printf 'vault %s %s %s\n' "${vault}" "${name}" "${value//$'\n'/\\n}" >>"${GH_REMOTES}/vault"
            for tag in "${tags[@]}"; do
                printf 'tag %s %s %s %s\n' "${vault}" "${name}" "${tag%%=*}" "${tag#*=}" >>"${GH_REMOTES}/vault-tags"
            done
            [[ -z "${expires}" ]] || printf 'expires %s %s %s\n' "${vault}" "${name}" "${expires}" >>"${GH_REMOTES}/vault-tags"
            exit 0
        fi
        vault="" name="" query=""
        shift 3
        while (($#)); do
            case "$1" in
                --vault-name) vault="$2" && shift ;;
                --name) name="$2" && shift ;;
                --query) query="$2" && shift ;;
            esac
            shift
        done
        line="$(awk -v v="${vault}" -v n="${name}" '$1 == "vault" && $2 == v && $3 == n { $1 = $2 = $3 = ""; l = substr($0, 4) } END { print l }' \
            "${GH_REMOTES}/vault" 2>/dev/null)"
        [[ -n "${line}" ]] || { printf '(SecretNotFound) A secret with (name/id) %s was not found in this key vault.\n' "${name}" >&2; exit 1; }
        case "${query}" in
            id) printf 'https://%s.vault.azure.net/secrets/%s/0\n' "${vault}" "${name}" ;;
            value) printf '%b\n' "${line}" ;;
            tags.*)
                tag="${query#tags.}" tag="${tag//\"/}"
                awk -v v="${vault}" -v n="${name}" -v k="${tag}" '$1 == "tag" && $2 == v && $3 == n && $4 == k { t = $5 } END { print t }' \
                    "${GH_REMOTES}/vault-tags" 2>/dev/null
                ;;
        esac
        exit 0
        ;;
esac
printf 'stand-in az: %s is not answered\n' "$*" >&2
exit 2
AZ
    chmod +x "${run_directory}/bin/az"
    for opener in open xdg-open; do
        cat >"${run_directory}/bin/${opener}" <<'OPEN'
#!/usr/bin/env bash
# The stand-in for a browser opener (#451): it records what it was asked to open among gh's calls, and opens nothing.
printf '%s\0' "$(basename "$0")" "$@" | jq -c -R -s 'split("\u0000") | .[:-1]' >>"${GH_CALLS}"
OPEN
        chmod +x "${run_directory}/bin/${opener}"
    done
    cat >"${run_directory}/bin/world.jq" <<'JQ'
# The schedule commands' GitHub: one world that their reads answer from and their writes change. Its issues and its
# projects are keyed by node ID; a project's items are its rows, in its order, each with its content's ID and its
# values by field name, each answered as GitHub types the field's value. The answer is {answer} for a read, {answer,
# world} for a write.
def values_of($p; $item):
    [$item.values | to_entries[] | . as $e | ($p.fields[] | select(.name == $e.key)) as $f |
        if $f.dataType == "SINGLE_SELECT" then
            {name: $e.value, optionId: ([$f.options[] | select(.name == $e.value) | .id][0]), field: {name: $e.key}}
        elif $f.dataType == "TEXT" then {text: $e.value, field: {name: $e.key}}
        elif $f.dataType == "ITERATION" then {title: $e.value, field: {name: $e.key}}
        else {number: $e.value, field: {name: $e.key}} end];
# A repository or a project the world names in read_only, the sign-in can only read (#745).
def may($w; $name): ($w.read_only // []) | index($name) == null;
def role($w; $repo): if may($w; $repo) then "ADMIN" else "READ" end;
def content($w; $id):
    $w.issues[$id] as $i |
    {id: $i.id, number: $i.number, title: $i.title, state: $i.state,
        issueType: (if $i.type then {name: $i.type} else null end),
        labels: {nodes: [($i.labels // [])[] | {name: .}]}, repository: {nameWithOwner: $i.repo, viewerPermission: role($w; $i.repo)},
        assignees: {nodes: [($i.assignees // [])[] | {login: .}]},
        blockedBy: {nodes: [($i.blockedBy // [])[] | $w.issues[.] | {id, number, state, repository: {nameWithOwner: .repo}}]}};
def issue_node($w; $i):
    content($w; $i.id) + {body: $i.body, url: "https://github.com/\($i.repo)/issues/\($i.number)",
        projectItems: {nodes: [$w.projects[] as $p | $p.items[] | select(.content == $i.id) |
            {id, project: {id: $p.id, title: $p.title, number: $p.number, closed: ($p.closed // false), viewerCanUpdate: may($w; $p.title)},
                fieldValues: {nodes: values_of($p; .)}}]}};
def field($w; $p; $f): $w.projects[$p].fields[] | select(.id == $f);
def set_value($w; $p; $i; $name; $value):
    $w | .projects[$p].items |= map(if .id == $i then .values[$name] = $value else . end);
# An issue's history, as GitHub's timeline keeps it (#609): each comment, close and reopen in order, at the world's
# clock, one tick a write, which a case can set to place an issue's history before or after another's.
def stamp($id; $kind; $b):
    ((.clock // 0) + 1) as $t | .clock = $t
    | .issues[$id].timeline = ((.issues[$id].timeline // []) + [{kind: $kind, at: $t, body: $b}]);
# A tick of the clock as GitHub writes a time, which sorts as text: one second a tick, from noon.
def pad: (. + 100) | tostring | .[1:];
def at_time($t): (43200 + $t) as $s |
    "2026-11-19T\(($s / 3600 | floor) | pad):\((($s % 3600) / 60 | floor) | pad):\(($s % 60) | pad)Z";

. as $w |
(if $op == "starViewer" then {answer: {data: {viewer: {login: $w.viewer}}}}
elif $op == "starStepIssue" then
    {answer: {data: {repository: {issue: ([$w.issues[] | select(.repo == $repo and (.number | tostring) == $number)][0]
        | if . then issue_node($w; .) else null end)}}}}
elif $op == "restFileIssue" then
    ($body | fromjson) as $in | (((([$w.issues[] | select(.repo == $repo) | .number] | max) // 0) + 1)) as $n |
    ("I_" + ($repo | split("/")[1]) + "_" + ($n | tostring)) as $id |
    {world: ($w | .issues[$id] = {id: $id, repo: $repo, number: $n, title: $in.title, state: "OPEN", type: ($in.type // null),
            labels: ($in.labels // []), assignees: ($in.assignees // []), blockedBy: [], body: $in.body}),
        answer: {number: $n, node_id: $id, html_url: "https://github.com/\($repo)/issues/\($n)"}}
elif $op == "starStepOpen" then
    {answer: {data: {repository: {viewerPermission: role($w; $repo), issues: {nodes: ([$w.issues[] | select(.repo == $repo and .state == "OPEN")] | sort_by(-.number)
        | map({number, title}))}}}}}
elif $op == "starStepFields" then
    {answer: {data: {node: {issueFieldValues: {nodes: [($w.issues[$node].fields // {}) | to_entries[]
        | {name: .value, field: {name: .key}}]}}}}}
elif $op == "starStepClose" then
    {world: ($w | .issues[$i] |= (.state = "CLOSED" | .stateReason = "COMPLETED") | stamp($i; "closed"; "")),
        answer: {data: {closeIssue: {issue: {id: $i}}}}}
elif $op == "starStepRepository" then
    # A repository's node ID, its issue types, an organization's six, and its labels, the world's or the user account's.
    {answer: {data: {repository: {id: ("R_" + $repo), viewerPermission: role($w; $repo),
        issueTypes: {nodes: (if ($repo | startswith("test-user/")) then []
            else (["Epic", "Feature", "Task", "Bug", "Schedule", "Scenario"] | map({id: ("IT_" + .), name: .})) end)},
        labels: {nodes: (($w.labels[$repo] // ["epic", "feature", "task", "bug", "schedule", "scenario", "area:product",
            "area:engineering", "priority:urgent", "priority:high", "priority:medium", "priority:low", "severity:critical",
            "severity:high", "severity:medium", "severity:low", "severity:n/a"]) | map({id: ("L_" + .), name: .}))}}}}}
elif $op == "starStepSubIssues" then
    # An issue's sub-issues, open and closed: every issue whose parent it is.
    ([$w.issues[] | select(.repo == $repo and (.number | tostring) == $number) | .id][0]) as $pid |
    {answer: {data: {repository: {issue: {subIssues: {nodes: [$w.issues[] | select(.parent == $pid and $pid != null)
        | {number, title, state, repository: {nameWithOwner: .repo}}]}}}}}}
elif $op == "starStepCreate" then
    # GitHub's createIssue, its input the JSON star sent: the issue joins the world, numbered after its repository's last.
    ($body | fromjson | .variables.input) as $in | ($in.repositoryId | ltrimstr("R_")) as $r |
    (([$w.issues[] | select(.repo == $r) | .number] | max // 0) + 1) as $n |
    ("I_" + ($r | split("/")[1]) + "_" + ($n | tostring)) as $id |
    {world: ($w | .issues[$id] = {id: $id, repo: $r, number: $n, title: $in.title, state: "OPEN",
            type: (($in.issueTypeId // "") | ltrimstr("IT_") | if . == "" then null else . end),
            labels: [($in.labelIds // [])[] | ltrimstr("L_")], assignees: [($in.assigneeIds // [])[] | ltrimstr("U_")],
            blockedBy: [], body: $in.body, parent: ($in.parentIssueId // null),
            fields: (reduce ($in.issueFields // [])[] as $f ({};
                . + {($w.issue_fields[$f.fieldId].name): $w.issue_fields[$f.fieldId].options[$f.singleSelectOptionId]}))}),
        answer: {data: {createIssue: {issue: {number: $n}}}}}
elif $op == "starStepReopen" then
    {world: ($w | .issues[$i] |= (.state = "OPEN" | .stateReason = null) | stamp($i; "reopened"; "")),
        answer: {data: {reopenIssue: {issue: {id: $i}}}}}
elif $op == "starStepClearField" then
    $w.issue_fields[$f] as $field |
    {world: ($w | .issues[$i].fields |= ((. // {}) | del(.[$field.name]))), answer: {data: {deleteIssueFieldValue: {clientMutationId: null}}}}
elif $op == "starStepState" then
    {answer: {data: {node: ($w.issues[$node] | {state, stateReason: (.stateReason // (if .state == "CLOSED" then "COMPLETED" else null end))})}}}
elif $op == "starStepClosing" then
    # How an issue closed: what a case gives it, its references the pull requests GitHub records as closing it, and its
    # closer its last ClosedEvent's; a closed issue with no reason given closed as completed.
    {answer: {data: {repository: {issue: ([$w.issues[] | select(.repo == $repo and (.number | tostring) == $number)][0]
        | if . == null then null else {state, stateReason: (.stateReason // (if .state == "CLOSED" then "COMPLETED" else null end)),
            closedAt: (.closedAt // null), labels: {nodes: [(.labels // [])[] | {name: .}]},
            issueFieldValues: {nodes: [(.fields // {}) | to_entries[] | {name: .value, field: {name: .key}}]},
            closedByPullRequestsReferences: {nodes: (.references // [])},
            timelineItems: {nodes: (if .closer then [{closer: .closer}] else [] end)}} end)}}}}
elif $op == "starStepSetField" then
    $w.issue_fields[$f] as $field |
    {world: ($w | .issues[$i].fields[$field.name] = $field.options[$o]), answer: {data: {setIssueFieldValue: {clientMutationId: null}}}}
elif $op == "starStepOptions" then
    # A field's options written whole, as a literal in the mutation: each kept by its ID, each without one made anew.
    ($query | capture("fieldId: \"(?<f>[^\"]+)\", singleSelectOptions: \\[(?<o>.*)\\]\\}\\)")) as $m |
    ("[" + ($m.o | gsub("(?<p>\\{|, )(?<k>id|name|color|description): "; "\(.p)\"\(.k)\": ")
        | gsub("\"color\": (?<c>[A-Z_]+)"; "\"color\": \"\(.c)\"")) + "]" | fromjson) as $options |
    {world: ($w | .projects |= map_values(.fields |= map(if .id == $m.f then .options = [$options[]
            | {id: (.id // ("O_" + (.name | gsub("[^A-Za-z0-9]"; "_")))), name, color, description}] else . end))),
        answer: {data: {r: {projectV2Field: {id: $m.f}}}}}
elif $op == "starStepProject" then
    # Its views are the case's, or Default and, on a Schedule or a Scenario project, view 2, which groups its rows.
    {answer: {data: {node: ($w.projects[$node] | {id, title, number, viewerCanUpdate: may($w; .title),
        fields: {nodes: .fields}, views: {nodes: (.views // ([{name: "Default", number: 1}]
            + [{Schedule: "By schedule", Scenario: "By scenario"}[.title | split(":")[0]] // empty
                | {name: ., number: 2}]))}})}}}
elif $op == "starStepRows" then
    {answer: {data: {node: {items: {pageInfo: {hasNextPage: false, endCursor: null}, nodes: [$w.projects[$node] as $p |
        $p.items[] | {id, content: content($w; .content), fieldValues: {nodes: values_of($p; .)}}]}}}}}
elif $op == "starStepReadRow" then
    ([$w.projects[] as $p | $p.items[] | select(.id == $node) | {project: {id: $p.id}, fieldValues: {nodes: values_of($p; .)}}][0])
    | if . then {answer: {data: {node: .}}} else {error: "Could not resolve to a node with the global id of \($node)"} end
elif $op == "starStepBody" then {answer: {data: {node: {body: $w.issues[$node].body}}}}
elif $op == "starStepTeam" then
    {answer: {data: {organization: {team: {members: {nodes: [($w.teams[$slug] // [])[]
        | select(ascii_downcase | contains($member | ascii_downcase)) | {login: .}]}}}}}}
elif $op == "starStepUser" then {answer: {data: {user: {id: ("U_" + $user)}}}}
elif $op == "starStepAddRow" then
    ([$w.projects[$p].items[] | select(.content == $c) | .id][0]) as $have |
    if $have then {answer: {data: {addProjectV2ItemById: {item: {id: $have}}}}}
    else ("PVTI_" + $c) as $id |
        {world: ($w | .projects[$p].items += [{id: $id, content: $c, values: {}}]),
            answer: {data: {addProjectV2ItemById: {item: {id: $id}}}}} end
elif $op == "starStepSetOption" then
    field($w; $p; $f) as $fd |
    {world: set_value($w; $p; $i; $fd.name; ([$fd.options[] | select(.id == $o) | .name][0])),
        answer: {data: {updateProjectV2ItemFieldValue: {projectV2Item: {id: $i}}}}}
elif $op == "starStepSetStep" or $op == "starStepSetBeat" then
    {world: set_value($w; $p; $i; field($w; $p; $f).name; ($v | tonumber)),
        answer: {data: {updateProjectV2ItemFieldValue: {projectV2Item: {id: $i}}}}}
elif $op == "starStepFind" then
    {projectsV2: {nodes: [$w.projects[] | select(.title | contains($title)) | {id, title, closed: (.closed // false)}]}} as $found |
    {answer: {data: {organization: $found, user: $found}}}
elif $op == "starStepComment" then
    (($w.issues[$s].comments // []) | length) as $n |
    {world: ($w | .issues[$s].comments = ((.issues[$s].comments // []) + [$b]) | stamp($s; "comment"; $b)),
        answer: {data: {addComment: {commentEdge: {node: {id: ("IC_" + $s + "_" + ($n | tostring))}}}}}}
elif $op == "starStepLifecycle" then
    # An issue's history, one page: each comment with its body, and each close and reopen, at its time (#609).
    {answer: {data: {node: {timelineItems: {pageInfo: {hasNextPage: false, endCursor: null},
        nodes: [($w.issues[$s].timeline // [])[]
            | if .kind == "comment" then {__typename: "IssueComment", body, createdAt: at_time(.at)}
              elif .kind == "closed" then {__typename: "ClosedEvent", createdAt: at_time(.at)}
              else {__typename: "ReopenedEvent", createdAt: at_time(.at)} end]}}}}}
elif $op == "starStepPlace" then
    # With no row to follow, the row is placed first.
    ($w.projects[$p].items | map(select(.id == $i))[0]) as $it | ($w.projects[$p].items | map(select(.id != $i))) as $rest |
    (if $a == "" then -1 else ($rest | map(.id) | index($a)) end) as $at |
    {world: ($w | .projects[$p].items = ($rest[:($at + 1)] + [$it] + $rest[($at + 1):])),
        answer: {data: {updateProjectV2ItemPosition: {clientMutationId: null}}}}
elif $op == "starStepDeleteRow" then
    {world: ($w | .projects[$p].items |= map(select(.id != $i))), answer: {data: {deleteProjectV2Item: {deletedItemId: $i}}}}
elif $op == "starStepAmend" then {world: ($w | .issues[$i].body = $b), answer: {data: {updateIssue: {issue: {id: $i}}}}}
elif $op == "starStepParent" then
    # An issue's sub-issue parent, its parent the ID a case gives it, and the states of every issue with that parent.
    ([$w.issues[] | select(.repo == $repo and (.number | tostring) == $number)][0].parent // null) as $pid |
    {answer: {data: {repository: {issue: {parent: (if $pid == null then null else $w.issues[$pid] |
        {number, state, repository: {nameWithOwner: .repo}, subIssues: {nodes: [$w.issues[] | select(.parent == $pid) | {state}]}} end)}}}}}
elif $op == "restAddLabels" then
    # Labels added to an issue by REST, its number given as issue(number: N), the body {labels: [...]}.
    ([$w.issues[] | select(.repo == $repo and (.number | tostring) == $number) | .id][0]) as $id |
    {world: ($w | .issues[$id].labels = ((.issues[$id].labels // []) + ($body | fromjson | .labels) | unique)),
        answer: [($w.issues[$id].labels // [])[] | {name: .}]}
elif $op == "restRemoveLabel" then
    # A label removed from an issue by REST, its name given as label("<name>").
    ([$w.issues[] | select(.repo == $repo and (.number | tostring) == $number) | .id][0]) as $id |
    ($query | capture("label\\(\"(?<l>[^\"]+)\"\\)").l) as $label |
    {world: ($w | .issues[$id].labels = [(.issues[$id].labels // [])[] | select(. != $label)]), answer: []}
elif $op == "starStepBlock" then
    {world: ($w | .issues[$i].blockedBy += [$b]), answer: {data: {addBlockedBy: {clientMutationId: null}}}}
elif $op == "starStepAssign" then
    {world: ($w | .issues[$a].assignees += [$u | ltrimstr("U_")]), answer: {data: {addAssigneesToAssignable: {clientMutationId: null}}}}
else error("the world has no answer for " + $op) end) as $r |

# Another writer, as a case may ask: after the first answer to the operation it names, the rows it sets change.
if ($w.change.on? // "") == $op then
    $r | .world = ((.world // $w) | reduce $w.change.set[] as $s (.;
        .projects[$s.project].items |= map(if .id == $s.item then .values[$s.field] = $s.value else . end)) | del(.change))
else $r end
JQ
    cat >"${run_directory}/bin/gh" <<'GH'
#!/usr/bin/env bash
set -uo pipefail

# Each argument NUL-terminated, so that jq reads them as data: given them as --args, it parses gh's own options.
printf '%s\0' "$@" | jq -c -R -s 'split("\u0000") | .[:-1]' >>"${GH_CALLS}"

# answer prints a fixture's responses, every page with --paginate, through --jq when it was given.
function answer {
    local file="$1" filter="${2:-.}" count index
    [[ -r "${file}" ]] || { printf 'stand-in gh: no fixture %s\n' "${file}" >&2; exit 1; }
    count="$(jq 'length' "${file}")"
    ((paginate)) || count=1
    for ((index = 0; index < count; index++)); do
        jq -c ".[${index}] | ${filter}" "${file}" | if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
    done
}

# cased names a file under a fixtures directory as given, or, since GitHub's logins ignore case, the file whose path
# matches it in another case (#485); as given when neither is there.
function cased {
    local root="$1" relative="$2" found=""
    if [[ -e "${root}/${relative}" ]]; then
        printf '%s' "${root}/${relative}"
        return 0
    fi
    [[ -d "${root}" ]] && found="$(find "${root}" -ipath "${root}/${relative}" -print -quit 2>/dev/null)"
    printf '%s' "${found:-${root}/${relative}}"
}

# fixture names a fixture: the data directory's own, which a case may give it, before the run's.
function fixture {
    local own
    own="$(cased "${XDG_DATA_HOME}/fixtures" "$1")"
    if [[ -r "${own}" ]]; then printf '%s' "${own}"; else cased "${GH_FIXTURES}" "$1"; fi
}

# ci_mode prints how a repository's CI behaves, as the case's ci set it: none, pass, fail, never, private or refused.
function ci_mode {
    cat "${GH_REMOTES}/$1.ci" 2>/dev/null || echo none
}

# filtered prints standard input through --jq, when the arguments give it, as gh does.
function filtered {
    local program
    program="$(option --jq "$@")"
    if [[ -n "${program}" ]]; then jq -r "${program}"; else cat; fi
}

# option prints the value that follows a flag among the arguments, or nothing.
function option {
    local flag="$1"
    shift 1
    while (($#)); do
        [[ "$1" == "${flag}" ]] && { printf '%s' "${2:-}"; return 0; }
        shift 1
    done
}

# An account's .github repository is a bare repository under ${GH_REMOTES}; each pull request is remembered in
# ${GH_REMOTES}/pulls as `pr <repository> <number> <branch> <open|merged>`, and merging one moves main to its branch.
pulls="${GH_REMOTES}/pulls"
case "${1:-} ${2:-}" in
    "repo view" | "repo create" | "repo clone")
        target="${3:-}"
        if [[ "$2" == view && (-z "${target}" || "${target}" == -*) ]]; then
            echo "NobleFactor/alpha"
            exit 0
        fi
        bare="${GH_REMOTES}/${target}.git"
        case $2 in
            view)
                [[ -d "${bare}" ]] || { printf 'GraphQL: Could not resolve to a Repository with the name %s. (repository)\n' "${target}" >&2; exit 1; }
                printf '%s\n' "${target##*/}"
                ;;
            create)
                seed="${GH_REMOTES}/seed-${target//\//-}"
                mkdir -p -- "$(dirname "${bare}")"
                git init --quiet --bare --initial-branch=main "${bare}" && git init --quiet --initial-branch=main "${seed}" &&
                    printf '# .github\n' >"${seed}/README.md" && git -C "${seed}" add --all &&
                    git -C "${seed}" commit --quiet -m "Initial commit" && git -C "${seed}" push --quiet "${bare}" main &&
                    rm -rf -- "${seed}" || exit 1
                printf 'https://github.com/%s\n' "${target}"
                ;;
            clone)
                [[ -d "${bare}" ]] || { printf 'stand-in gh: no repository %s\n' "${target}" >&2; exit 1; }
                git clone --quiet "${bare}" "${4:-${target##*/}}" || exit 1
                ;;
        esac
        exit 0
        ;;
    "pr create")
        repo="$(option --repo "$@")" head="$(option --head "$@")"
        number=$(($(awk '$1 == "pr" && $5 == "open"' "${pulls}" 2>/dev/null | wc -l) + 1))
        printf 'pr %s %s %s open\n' "${repo}" "${number}" "${head}" >>"${pulls}"
        printf 'https://github.com/%s/pull/%s\n' "${repo}" "${number}"
        exit 0
        ;;
    "pr list")
        repo="$(option --repo "$@")" head="$(option --head "$@")"
        awk -v r="${repo}" -v h="${head}" '$1 == "pr" && $2 == r && $4 == h { state[$3] = $5 }
            END { for (n in state) if (state[n] == "open") print n }' "${pulls}" 2>/dev/null |
            jq -R -s -c --arg r "${repo}" '[split("\n")[] | select(. != "") | {number: tonumber, url: ("https://github.com/" + $r + "/pull/" + .)}]' |
            filtered "$@"
        exit 0
        ;;
    "pr checks")
        repo="$(option --repo "$@")"
        case "$(ci_mode "${repo}")" in
            pass) bucket=pass ;;
            fail) bucket=fail ;;
            *)
                printf "no checks reported on the 'chore' branch\n" >&2
                exit 1
                ;;
        esac
        jq -cn --arg b "${bucket}" '[{name: "quality-gate", bucket: $b}]' | filtered "$@"
        exit 0
        ;;
    "pr comment" | "pr edit")
        exit 0
        ;;
    "secret set")
        repo="$(option --repo "$@")" org="$(option --org "$@")" value="$(cat)"
        printf 'secret %s %s %s\n' "${repo:-${org}}" "$3" "${value//$'\n'/\\n}" >>"${GH_REMOTES}/secrets"
        exit 0
        ;;
    "secret list")
        repo="$(option --repo "$@")" org="$(option --org "$@")"
        if grep -qxF -- "${repo:-${org}}" "${GH_REMOTES}/secrets-refused" 2>/dev/null; then
            printf 'failed to get secrets: HTTP 403: Resource not accessible by integration\n' >&2
            exit 1
        fi
        awk -v r="${repo:-${org}}" '$1 == "secret" && $2 == r { print $3 }' "${GH_REMOTES}/secrets" 2>/dev/null | sort -u |
            while read -r name; do
                seen="$(awk -v o="${org}" -v n="${name}" '$1 == o && $2 == n { v = $3 } END { print v }' \
                    "${GH_REMOTES}/secret-visibility" 2>/dev/null)"
                jq -cn --arg n "${name}" --arg v "${seen:-all}" '{name: $n, visibility: $v}'
            done | jq -s -c '.' | filtered "$@"
        exit 0
        ;;
    "pr merge")
        repo="$(option --repo "$@")" number="${3:-}"
        head="$(awk -v r="${repo}" -v n="${number}" '$1 == "pr" && $2 == r && $3 == n { print $4; exit }' "${pulls}")"
        [[ -n "${head}" ]] || { printf 'stand-in gh: no pull request %s in %s\n' "${number}" "${repo}" >&2; exit 1; }
        git --git-dir="${GH_REMOTES}/${repo}.git" update-ref refs/heads/main "refs/heads/${head}" || exit 1
        printf 'pr %s %s %s merged\n' "${repo}" "${number}" "${head}" >>"${pulls}"
        exit 0
        ;;
    "pr view")
        repo="$(option --repo "$@")" number="${3:-}" state=OPEN
        grep -q "^pr ${repo} ${number} .* merged$" "${pulls}" 2>/dev/null && state=MERGED
        jq -cn --arg s "${state}" --arg u "https://github.com/${repo}/pull/${number}" '{state: $s, url: $u}' | filtered "$@"
        exit 0
        ;;
esac

case "${1:-} ${2:-}" in
    "auth status")
        # A case's own answer, from ${GH_REMOTES}/auth-status, as gh prints it for a failed login (#621).
        if [[ -f "${GH_REMOTES}/auth-status" ]]; then
            cat -- "${GH_REMOTES}/auth-status"
            exit 1
        fi
        printf '%s\n' "github.com" "  ✓ Logged in to github.com account tester (keyring)" "  - Active account: true" \
            "  - Git operations protocol: https" "  - Token scopes: 'admin:org', 'project', 'read:org', 'repo', 'workflow'"
        exit 0
        ;;
    "api rate_limit")
        # A case's own answer, from ${GH_REMOTES}/rate-limit, failing when ${GH_REMOTES}/rate-limit-fails exists (#621).
        if [[ -f "${GH_REMOTES}/rate-limit" ]]; then
            cat -- "${GH_REMOTES}/rate-limit"
            [[ ! -f "${GH_REMOTES}/rate-limit-fails" ]] || exit 1
            exit 0
        fi
        echo "4999 0"
        exit 0
        ;;
esac

declare -A vars=()
declare -a headers=()
paginate=0 jq_program="" rest_path="" include=0 method=GET input="" body=""
shift 1
while (($#)); do
    case $1 in
        graphql) rest_path=graphql ;;
        -f | -F)
            vars["${2%%=*}"]="${2#*=}"
            shift 1
            ;;
        --paginate) paginate=1 ;;
        --jq)
            jq_program="$2"
            shift 1
            ;;
        -i) include=1 ;;
        -X)
            method="$2"
            shift 1
            ;;
        --input)
            input="$2"
            shift 1
            ;;
        -H)
            headers+=("$2")
            shift 1
            ;;
        *) rest_path="$1" ;;
    esac
    shift 1
done

[[ "${input}" != - ]] || body="$(cat)"

# A GraphQL call sent with --input, as star github issue open sends createIssue (#338), is recorded with its query and its
# variables, as a call with -f records them, so that in_order and no_writes find it: its record, the last, is rewritten.
if [[ "${rest_path}" == graphql && "${input}" == - && -n "${body}" ]]; then
    last="$(tail -n 1 "${GH_CALLS}")"
    sed -i '$ d' "${GH_CALLS}"
    jq -c --arg q "query=$(jq -r '.query // ""' <<<"${body}")" --arg v "variables=$(jq -c '.variables // {}' <<<"${body}")" \
        '. + [$q, $v]' <<<"${last}" >>"${GH_CALLS}"
fi

# The rules on a repository's branch, and its head commit's workflow runs, as the case's ci set them.
ci_path='^repos/([^/]+/[^/]+)/(rules/branches/[^?]+|actions/runs\?head_sha=)'
if [[ "${rest_path}" =~ ${ci_path} ]]; then
    repo="${BASH_REMATCH[1]}" kind="${BASH_REMATCH[2]}"
    mode="$(ci_mode "${repo}")"
    if [[ "${kind}" == rules/* ]]; then
        if [[ "${mode}" == private || "${mode}" == refused ]]; then
            refusal='Upgrade to GitHub Pro or make this repository public to enable this feature.'
            jq -cn --arg m "${refusal}" '{message: $m, status: "403"}'
            printf 'gh: %s (HTTP 403)\n' "${refusal}" >&2
            exit 1
        fi
        body='[]'
        [[ "${mode}" == none ]] ||
            body='[{"type": "pull_request"}, {"type": "required_status_checks", "parameters": {"required_status_checks": [{"context": "quality-gate"}]}}]'
    else
        printf 'runs %s\n' "${repo}" >>"${GH_STATE}"
        reads="$(grep -c "^runs ${repo}$" "${GH_STATE}")"
        if [[ "${mode}" == none || "${mode}" == never ]] || ((reads < 3)); then
            body='{"workflow_runs": []}'
        elif ((reads < 5)); then
            body='{"workflow_runs": [{"id": 1, "status": "in_progress"}]}'
        else
            body='{"workflow_runs": [{"id": 1, "status": "completed"}]}'
        fi
    fi
    jq -c . <<<"${body}" | if [[ -n "${jq_program}" ]]; then jq -r "${jq_program}"; else cat; fi
    exit 0
fi

# respond prints an answer as gh does: with -i, its status line and headers first; through --jq, a success; and exits 1
# on an error, its body on standard output.
function respond {
    local status="$1" answer="$2"
    if ((include)); then
        printf 'HTTP/2.0 %s\r\nContent-Type: application/json\r\n\r\n%s' "${status}" "${answer}"
    elif [[ "${status}" == 2* && -n "${jq_program}" ]]; then
        jq -r "${jq_program}" <<<"${answer}"
    else
        printf '%s' "${answer}"
    fi
    [[ "${status}" == 2* ]] || exit 1
    exit 0
}

# A repository on the stand-in's GitHub, a bare repository under ${GH_REMOTES}: what GitHub says of it, its files raw at
# a revision, its default branch's by default, and the git data API's reads and writes, which apply commits through; and
# its variables, remembered in ${GH_REMOTES}/variables as `variable <repository> <name> <value>`; and its squash-merge
# setting, GitHub's default, COMMIT_OR_PR_TITLE and COMMIT_MESSAGES, until a PATCH sets it, remembered in
# ${GH_REMOTES}/squash as `squash <repository> <title> <message>`, with the token admin unless ${GH_REMOTES}/no-admin names
# the repository. A path none of these answers is left to the fixtures below.
# star github token make's reads (#451): a manifest's code exchanged for its app, from ${GH_REMOTES}/manifest-codes as
# `code <code> <id> <slug>`, each code good once; an organization's installations, from ${GH_REMOTES}/installations as
# `installation <organization> <app id> <slug>`, each with the permissions of ${GH_REMOTES}/app-permissions.json, and all of
# the organization's repositories, or only some while ${GH_REMOTES}/installations-selected exists (#745), or refused while
# ${GH_REMOTES}/installations-refused exists (#741); and the user a token belongs to, with its scopes and expiry, from
# ${GH_REMOTES}/tokens as `token <value> <login> <scopes,comma-separated> <expiry>`, when GH_TOKEN is one of them.
if [[ "${method} ${rest_path}" =~ ^POST\ app-manifests/([^/]+)/conversions$ ]]; then
    code="${BASH_REMATCH[1]}"
    line="$(awk -v c="${code}" '$1 == "code" && $2 == c { print $3, $4 }' "${GH_REMOTES}/manifest-codes" 2>/dev/null)"
    [[ -n "${line}" ]] || respond "404 Not Found" '{"message": "Not Found"}'
    awk -v c="${code}" '!($1 == "code" && $2 == c)' "${GH_REMOTES}/manifest-codes" >"${GH_REMOTES}/manifest-codes.next"
    mv -- "${GH_REMOTES}/manifest-codes.next" "${GH_REMOTES}/manifest-codes"
    respond "201 Created" "$(jq -cn --argjson i "${line%% *}" --arg s "${line#* }" '{id: $i, slug: $s,
        html_url: ("https://github.com/apps/" + $s), client_id: "Iv1.client", client_secret: "client-secret",
        pem: "-----BEGIN RSA PRIVATE KEY-----\nmanifest\n-----END RSA PRIVATE KEY-----\n"}')"
fi
if [[ "${method} ${rest_path}" =~ ^GET\ orgs/([^/]+)/installations ]]; then
    account="${BASH_REMATCH[1]}"
    [[ ! -e "${GH_REMOTES}/installations-unavailable" ]] || respond "503 Service Unavailable" '{"message":"try again"}'
    if [[ -e "${GH_REMOTES}/installations-refused" ]]; then
        printf 'gh: Resource not accessible by integration (HTTP 403)\n' >&2
        respond "403 Forbidden" '{"message": "Resource not accessible by integration"}'
    fi
    if jq -e '.[0].data.repositoryOwner.__typename == "User"' "$(fixture "starOwner/${account}.json")" >/dev/null 2>&1; then
        printf 'gh: Not Found (HTTP 404)\n' >&2
        respond "404 Not Found" '{"message": "Not Found"}'
    fi
    granted='{}' reached=all
    [[ ! -f "${GH_REMOTES}/app-permissions.json" ]] || granted="$(<"${GH_REMOTES}/app-permissions.json")"
    [[ ! -e "${GH_REMOTES}/installations-selected" ]] || reached=selected
    respond "200 OK" "$(awk -v o="${account}" '$1 == "installation" && $2 == o { print $3, $4, ($5 ? $5 : o), ($6 ? $6 : "Organization"), $7 }' \
        "${GH_REMOTES}/installations" 2>/dev/null | jq -R -s -c --argjson granted "${granted}" --arg o "${account}" --arg reached "${reached}" '
        [split("\n")[] | select(. != "") | split(" ")
            | {app_id: (.[0] | tonumber), app_slug: .[1], account: {login: .[2]}, target_type: .[3], permissions: $granted,
                repository_selection: $reached,
                html_url: "https://github.com/organizations/\($o)/settings/installations/\(.[0])"}
                + (if (.[4] // "") == "" then {} else {client_id: .[4]} end)] | {total_count: length, installations: .}')"
fi
# Organization Actions variables persist between commands. Each case can simulate a successful write that GitHub
# fails to retain, so apply and restore must verify the value and visibility by reading them back.
if [[ "${rest_path}" =~ ^orgs/([^/]+)/actions/variables(/ISSUE_TRACKING_CLIENT_ID)?$ ]]; then
    variable="${GH_REMOTES}/client-variable-${BASH_REMATCH[1]}.json"
    endpoint="${BASH_REMATCH[2]:-}"
    case "${method}:${endpoint}" in
        GET:/ISSUE_TRACKING_CLIENT_ID)
            [[ -f "${variable}" ]] || respond "404 Not Found" '{"message":"Not Found"}'
            respond "200 OK" "$(cat "${variable}")"
            ;;
        POST: | PATCH:/ISSUE_TRACKING_CLIENT_ID)
            [[ "${method}" != POST || ! -e "${variable}" ]] || respond "409 Conflict" '{"message":"already exists"}'
            [[ "${method}" != PATCH || -e "${variable}" ]] || respond "404 Not Found" '{"message":"Not Found"}'
            jq -e '.name == "ISSUE_TRACKING_CLIENT_ID" and (.value | type == "string") and .visibility == "all"' \
                <<<"${body}" >/dev/null || respond "422 Unprocessable Entity" '{"message":"invalid variable"}'
            [[ -e "${GH_REMOTES}/drop-variable-write" ]] || printf '%s\n' "${body}" >"${variable}"
            if [[ "${method}" == POST ]]; then respond "201 Created" ''; else respond "204 No Content" ''; fi
            ;;
        *) respond "405 Method Not Allowed" '{}' ;;
    esac
fi
if [[ "${method} ${rest_path}" == "GET user" && -n "${GH_TOKEN:-}" ]] &&
    line="$(awk -v k="${GH_TOKEN}" '$1 == "token" && $2 == k { $1 = $2 = ""; print substr($0, 3) }' "${GH_REMOTES}/tokens" 2>/dev/null)" &&
    [[ -n "${line}" ]]; then
    read -r login scopes expiry <<<"${line}"
    answer="$(jq -cn --arg l "${login}" '{login: $l}')"
    if ((include)); then
        printf 'HTTP/2.0 200 OK\r\nX-Oauth-Scopes: %s\r\nGitHub-Authentication-Token-Expiration: %s\r\n\r\n%s' \
            "${scopes//,/, }" "${expiry}" "${answer}"
    else
        printf '%s' "${answer}"
    fi
    exit 0
fi

repo_path='^repos/([^/]+/[^/?]+)(/(.*))?$'
if [[ "${rest_path}" =~ ${repo_path} ]]; then
    repo="${BASH_REMATCH[1]}" part="${BASH_REMATCH[3]}" git_dir="${GH_REMOTES}/${BASH_REMATCH[1]}.git"
    not_found='{"message": "Not Found", "status": "404"}'
    export GIT_AUTHOR_NAME=stand-in GIT_AUTHOR_EMAIL=stand-in@example.com GIT_COMMITTER_NAME=stand-in GIT_COMMITTER_EMAIL=stand-in@example.com
    case "${method} ${part}" in
        "GET ")
            [[ -d "${git_dir}" ]] || respond "404 Not Found" "${not_found}"
            read -r squash_title squash_message < <(awk -v r="${repo}" 'BEGIN { t = "COMMIT_OR_PR_TITLE"; m = "COMMIT_MESSAGES" }
                $1 == "squash" && $2 == r { t = $3; m = $4 } END { print t, m }' "${GH_REMOTES}/squash" 2>/dev/null ||
                echo COMMIT_OR_PR_TITLE COMMIT_MESSAGES)
            admin=true
            if grep -qxF -- "${repo}" "${GH_REMOTES}/no-admin" 2>/dev/null; then
                admin=false
            fi
            respond "200 OK" "$(jq -cn --arg r "${repo}" --arg m "$(ci_mode "${repo}")" --arg t "${squash_title}" \
                --arg b "${squash_message}" --argjson a "${admin}" '{full_name: $r, default_branch: "main",
                private: ($m == "private"), squash_merge_commit_title: $t, squash_merge_commit_message: $b,
                permissions: {admin: $a}}')"
            ;;
        "PATCH ")
            [[ -d "${git_dir}" ]] || respond "404 Not Found" "${not_found}"
            printf 'squash %s %s %s\n' "${repo}" "$(jq -r .squash_merge_commit_title <<<"${body}")" \
                "$(jq -r .squash_merge_commit_message <<<"${body}")" >>"${GH_REMOTES}/squash"
            respond "200 OK" "$(jq -cn --arg r "${repo}" '{full_name: $r}')"
            ;;
        "GET contents/"*)
            path="${part#contents/}" ref=main
            if [[ "${path}" == *"?ref="* ]]; then
                ref="${path#*\?ref=}" path="${path%%\?*}"
            fi
            path="$(printf '%b' "${path//%/\\x}")"
            if [[ -d "${git_dir}" ]] && content="$(git --git-dir="${git_dir}" show "${ref}:${path}" 2>/dev/null && printf x)"; then
                respond "200 OK" "${content%x}"
            fi
            respond "404 Not Found" "${not_found}"
            ;;
        "GET git/ref/heads/"*)
            ref="refs/heads/${part#git/ref/heads/}"
            sha="$(git --git-dir="${git_dir}" rev-parse --verify --quiet "${ref}" 2>/dev/null)" || respond "404 Not Found" "${not_found}"
            respond "200 OK" "$(jq -cn --arg s "${sha}" --arg r "${ref}" '{ref: $r, object: {sha: $s}}')"
            ;;
        "GET git/commits/"*)
            sha="${part#git/commits/}"
            tree="$(git --git-dir="${git_dir}" rev-parse --verify --quiet "${sha}^{tree}" 2>/dev/null)" || respond "404 Not Found" "${not_found}"
            respond "200 OK" "$(jq -cn --arg s "${sha}" --arg t "${tree}" '{sha: $s, tree: {sha: $t}}')"
            ;;
        "GET git/trees/"*)
            ref="${part#git/trees/}"
            listing="$(git --git-dir="${git_dir}" ls-tree -r --name-only "${ref%%\?*}" 2>/dev/null)" || respond "404 Not Found" "${not_found}"
            respond "200 OK" "$(jq -R -s -c '{tree: [split("\n")[] | select(. != "") | {path: ., type: "blob"}]}' <<<"${listing}")"
            ;;
        "POST git/trees")
            index="${GH_REMOTES}/index-$$"
            GIT_INDEX_FILE="${index}" git --git-dir="${git_dir}" read-tree "$(jq -r .base_tree <<<"${body}")" || exit 1
            for ((entry = 0; entry < $(jq '.tree | length' <<<"${body}"); entry++)); do
                blob="$(jq -j ".tree[${entry}].content" <<<"${body}" | git --git-dir="${git_dir}" hash-object -w --stdin)" || exit 1
                GIT_INDEX_FILE="${index}" git --git-dir="${git_dir}" update-index --add \
                    --cacheinfo "100644,${blob},$(jq -r ".tree[${entry}].path" <<<"${body}")" || exit 1
            done
            tree="$(GIT_INDEX_FILE="${index}" git --git-dir="${git_dir}" write-tree)" || exit 1
            rm -f -- "${index}"
            respond "201 Created" "$(jq -cn --arg t "${tree}" '{sha: $t}')"
            ;;
        "POST git/commits")
            commit="$(git --git-dir="${git_dir}" commit-tree "$(jq -r .tree <<<"${body}")" -p "$(jq -r '.parents[0]' <<<"${body}")" \
                -m "$(jq -r .message <<<"${body}")")" || exit 1
            respond "201 Created" "$(jq -cn --arg s "${commit}" '{sha: $s}')"
            ;;
        "POST git/refs")
            ref="$(jq -r .ref <<<"${body}")"
            ! git --git-dir="${git_dir}" rev-parse --verify --quiet "${ref}" >/dev/null ||
                respond "422 Unprocessable Entity" '{"message": "Reference already exists"}'
            git --git-dir="${git_dir}" update-ref "${ref}" "$(jq -r .sha <<<"${body}")" || exit 1
            respond "201 Created" "$(jq -cn --arg r "${ref}" '{ref: $r}')"
            ;;
        "PATCH git/refs/heads/"*)
            git --git-dir="${git_dir}" update-ref "refs/heads/${part#git/refs/heads/}" "$(jq -r .sha <<<"${body}")" || exit 1
            respond "200 OK" '{}'
            ;;
        "DELETE git/refs/heads/"*)
            git --git-dir="${git_dir}" update-ref -d "refs/heads/${part#git/refs/heads/}" || exit 1
            respond "204 No Content" ''
            ;;
        "GET actions/variables/"*)
            name="${part#actions/variables/}"
            value="$(awk -v r="${repo}" -v n="${name}" '$1 == "variable" && $2 == r && $3 == n { v = $4 } END { print v }' \
                "${GH_REMOTES}/variables" 2>/dev/null)"
            [[ -n "${value}" ]] || respond "404 Not Found" "${not_found}"
            respond "200 OK" "$(jq -cn --arg n "${name}" --arg v "${value}" '{name: $n, value: $v}')"
            ;;
        "GET actions/organization-secrets"*)
            ! grep -qxF -- "${repo}" "${GH_REMOTES}/secrets-refused" 2>/dev/null ||
                respond "403 Forbidden" '{"message": "Resource not accessible by integration"}'
            owner="${repo%%/*}"
            reaching="$(awk -v o="${owner}" '$1 == "secret" && $2 == o { print $3 }' "${GH_REMOTES}/secrets" 2>/dev/null |
                sort -u | while read -r name; do
                    seen="$(awk -v o="${owner}" -v n="${name}" '$1 == o && $2 == n { v = $3 " " $4 } END { print v }' \
                        "${GH_REMOTES}/secret-visibility" 2>/dev/null)"
                    case "${seen%% *}" in
                        "" | all) printf '%s\n' "${name}" ;;
                        selected) [[ ",${seen#* }," != *",${repo},"* ]] || printf '%s\n' "${name}" ;;
                    esac
                done)"
            respond "200 OK" "$(jq -R -s -c '[split("\n")[] | select(. != "") | {name: .}] | {total_count: length, secrets: .}' \
                <<<"${reaching}")"
            ;;
        "POST actions/variables" | "PATCH actions/variables/"*)
            printf 'variable %s %s %s\n' "${repo}" "$(jq -r .name <<<"${body}")" "$(jq -r .value <<<"${body}")" >>"${GH_REMOTES}/variables"
            respond "201 Created" '{}'
            ;;
    esac
fi

# world_answer answers an operation of the schedule and scenario commands from their world, through world.jq, and keeps
# what a write changes; when the world names the operation in fail_on, it fails once, after letting fail_skip calls of
# it through. What world.jq reads of a request is parsed from its GraphQL query, none for a REST call, and gh's -f and
# -F values, with a REST call's body.
#
# Parameters:
#   - `$1`: the operation: a GraphQL query's name, or, for a REST call, a name the stand-in gives it.
#   - `$2`: the repository a query or a REST path names, owner/name.
#
# Returns:
#   - it does not return: the stand-in prints the answer and exits 0, or exits 1.
function world_answer {
    local op="$1" repo="$2" world="${GH_REMOTES}/world.json" result number="" node="" slug="" member="" user="" title=""

    [[ -r "${world}" ]] || { printf 'stand-in gh: no world for %s\n' "${op}" >&2; exit 1; }
    if [[ "$(jq -r '.fail_on // ""' "${world}")" == "${op}" ]]; then
        if (($(jq '.fail_skip // 0' "${world}") > 0)); then
            jq '.fail_skip -= 1' "${world}" >"${world}.next" && mv -- "${world}.next" "${world}"
        else
            jq '.fail_on = ""' "${world}" >"${world}.next" && mv -- "${world}.next" "${world}"
            printf 'gh: %s failed, as the case asked\n' "${op}" >&2
            exit 1
        fi
    fi
    # GitHub takes a repository's name in any case, and answers in its own: the world's.
    if [[ -n "${repo}" ]]; then
        repo="$(jq -r --arg r "${repo}" '[.issues[].repo | select(ascii_downcase == ($r | ascii_downcase))][0] // $r' "${world}")"
    fi
    [[ "${query}" =~ issue\(number:[[:space:]]*([0-9]+)\) ]] && number="${BASH_REMATCH[1]}"
    [[ "${query}" =~ node\(id:[[:space:]]*\"([^\"]+)\" ]] && node="${BASH_REMATCH[1]}"
    [[ "${query}" =~ team\(slug:[[:space:]]*\"([^\"]+)\" ]] && slug="${BASH_REMATCH[1]}"
    [[ "${query}" =~ members\(query:[[:space:]]*\"([^\"]*)\" ]] && member="${BASH_REMATCH[1]}"
    [[ "${query}" =~ user\(login:[[:space:]]*\"([^\"]+)\" ]] && user="${BASH_REMATCH[1]}"
    [[ "${query}" =~ projectsV2\(first:[[:space:]]*[0-9]+,[[:space:]]*query:[[:space:]]*\"([^\"]*)\" ]] && title="${BASH_REMATCH[1]}"
    result="$(jq -c --arg op "${op}" --arg repo "${repo}" --arg number "${number}" --arg node "${node}" \
        --arg slug "${slug}" --arg member "${member}" --arg user "${user}" --arg title "${title}" --arg p "${vars[p]:-}" \
        --arg i "${vars[i]:-}" --arg c "${vars[c]:-}" --arg f "${vars[f]:-}" --arg o "${vars[o]:-}" --arg v "${vars[v]:-}" \
        --arg a "${vars[a]:-}" --arg b "${vars[b]:-}" --arg u "${vars[u]:-}" --arg s "${vars[s]:-}" --arg query "${query}" \
        --arg body "${body}" -f "${BASH_SOURCE[0]%/*}/world.jq" "${world}")" || exit 1
    # A node GitHub can't resolve, such as a deleted row read by its ID, is an error, and gh exits 1, as they do.
    if jq -e 'has("error")' <<<"${result}" >/dev/null; then
        printf 'gh: %s\n' "$(jq -r '.error' <<<"${result}")" >&2
        exit 1
    fi
    if jq -e 'has("world")' <<<"${result}" >/dev/null; then
        jq '.world' <<<"${result}" >"${world}.next" && mv -- "${world}.next" "${world}"
    fi
    # fail_after: the write is kept and its answer lost, once, as when GitHub accepts a call whose answer never arrives
    # (#609).
    if [[ "$(jq -r '.fail_after // ""' "${world}")" == "${op}" ]]; then
        jq '.fail_after = ""' "${world}" >"${world}.next" && mv -- "${world}.next" "${world}"
        printf 'gh: %s was written and its answer lost, as the case asked\n' "${op}" >&2
        exit 1
    fi
    # --jq prints a null result as gh does, an empty line.
    jq -c '.answer' <<<"${result}" |
        if [[ -n "${jq_program}" ]]; then jq -r -c "(${jq_program}) | if . == null then \"\" else . end"; else cat; fi
    exit 0
}

# An issue filed by a REST call, star github schedule open's and scenario open's (#509), when their world is there: it
# joins the world, as GitHub files it.
if [[ "${method}" == POST && "${rest_path}" =~ ^repos/([^/]+/[^/]+)/issues$ && -r "${GH_REMOTES}/world.json" ]]; then
    query=""
    world_answer restFileIssue "${BASH_REMATCH[1]}"
fi

# An issue's labels added and removed by REST, star github issue close's and reopen's resolution: label in a user
# account (#590, #587), when their world is there: the world's issue changes, as GitHub's would.
if [[ "${method}" == POST && "${rest_path}" =~ ^repos/([^/]+/[^/]+)/issues/([0-9]+)/labels$ && -r "${GH_REMOTES}/world.json" ]]; then
    query="issue(number: ${BASH_REMATCH[2]})"
    world_answer restAddLabels "${BASH_REMATCH[1]}"
fi
if [[ "${method}" == DELETE && "${rest_path}" =~ ^repos/([^/]+/[^/]+)/issues/([0-9]+)/labels/(.+)$ && -r "${GH_REMOTES}/world.json" ]]; then
    query="issue(number: ${BASH_REMATCH[2]}) label(\"$(printf '%b' "${BASH_REMATCH[3]//%/\\x}")\")"
    world_answer restRemoveLabel "${BASH_REMATCH[1]}"
fi

# A REST write: recorded among the calls, and answered with an ID.
if [[ "${method}" != GET && "${rest_path}" != graphql ]]; then
    jq -cn --arg p "${rest_path}" '{id: 9000, node_id: ("N_" + $p), html_url: ("https://github.com/" + $p)}' |
        if [[ -n "${jq_program}" ]]; then jq -r "${jq_program}"; else cat; fi
    exit 0
fi

if [[ "${rest_path}" != graphql ]]; then
    ((include)) || { printf 'stand-in gh: a REST call without -i: %s\n' "${rest_path}" >&2; exit 1; }
    file="$(fixture "rest/${rest_path//[?=&]/_}.json")"
    if [[ "${rest_path}" =~ ^orgs/[^/]+$ ]]; then
        # A case's own answer, from ${GH_REMOTES}/org-answer, failing as gh does for an HTTP error (#626).
        if [[ -f "${GH_REMOTES}/org-answer" ]]; then
            cat -- "${GH_REMOTES}/org-answer"
            exit 1
        fi
        printf 'HTTP/2.0 200 OK\n\n{}\n'
        exit 0
    fi
    [[ -r "${file}" ]] || { printf 'HTTP/2.0 404 Not Found\n\n{}\n'; exit 1; }
    printf 'HTTP/2.0 200 OK\nEtag: "e-%s"\n' "${rest_path//[^a-z]/}"
    # A fixture of more than one page says so as GitHub does, in a Link header naming the next (#484).
    if [[ "$(jq length "${file}")" -gt 1 ]]; then
        printf 'Link: <https://api.github.com/%s&page=2>; rel="next"\n' "${rest_path}"
    fi
    printf '\n'
    jq -c '.[0]' "${file}"
    exit 0
fi

query="${vars[query]:-}"
# A GraphQL call sent with --input, as star github issue open sends createIssue (#338): its query is in the JSON it reads.
[[ -n "${query}" || -z "${body}" ]] || query="$(jq -r '.query // ""' <<<"${body}")"
[[ "${query}" =~ (query|mutation)[[:space:]]+(star[A-Za-z]+) ]] || { printf 'stand-in gh: no operation name in %s\n' "${query}" >&2; exit 1; }
operation_kind="${BASH_REMATCH[1]}" operation="${BASH_REMATCH[2]}"
login="" owner="" name=""
[[ "${query}" =~ login:[[:space:]]*\"([^\"]+)\" ]] && login="${BASH_REMATCH[1]}"
[[ "${query}" =~ repository\(owner:[[:space:]]*\"([^\"]+)\",[[:space:]]*name:[[:space:]]*\"([^\"]+)\" ]] && owner="${BASH_REMATCH[1]}" name="${BASH_REMATCH[2]}"

# GitHub refuses a query that names a team's fields to a token without read:org, whatever the query would find (#741). An
# app's token lists no scopes, and is held to its permissions instead.
if [[ "${query}" =~ (^|[^A-Za-z])teams?\( ]] && grep -q 'Token scopes:' "${GH_REMOTES}/auth-status" 2>/dev/null &&
    ! grep -Eq "Token scopes:.*'(read|write|admin):org'" "${GH_REMOTES}/auth-status"; then
    refusal="Your token has not been granted the required scopes to execute this query. The 'slug' field requires one of the "
    refusal+="following scopes: ['read:org', 'read:discussion']."
    jq -cn --arg m "${refusal}" '{errors: [{type: "INSUFFICIENT_SCOPES", message: $m}]}'
    printf 'gh: %s\n' "${refusal}" >&2
    exit 1
fi

# The schedule commands' GitHub (#438): the world, read and changed through world.jq.
if [[ "${operation}" == starViewer || "${operation}" == starStep* ]]; then
    world_answer "${operation}" "${owner}/${name}"
fi

case ${operation} in
    starPlanBlobs | starPlanAt)
        git_dir="${GH_REMOTES}/${owner}/${name}.git" blobs='{}' rest="${query}"
        blob='(f[0-9]+): object\(expression: "([^"]*)"\)'
        while [[ "${rest}" =~ ${blob} ]]; do
            field="${BASH_REMATCH[1]}" expression="${BASH_REMATCH[2]}"
            rest="${rest#*"${BASH_REMATCH[0]}"}"
            if text="$(git --git-dir="${git_dir}" show "${expression}" 2>/dev/null && printf x)"; then
                blobs="$(jq -c --arg f "${field}" --arg t "${text%x}" '.[$f] = {__typename: "Blob", text: $t, isTruncated: false}' <<<"${blobs}")"
            else
                blobs="$(jq -c --arg f "${field}" '.[$f] = null' <<<"${blobs}")"
            fi
        done
        jq -c '{data: {repository: .}}' <<<"${blobs}"
        exit 0
        ;;
    starPlanIssues)
        answer="$(jq -c --arg repo "${owner}/${name}" --arg q "${query}" '
            [$q | scan("i([0-9]+): issueOrPullRequest") | .[0]] as $numbers | .issues as $issues
            | {data: {repository: (reduce $numbers[] as $n ({}; .["i" + $n] = ($issues[$repo + "#" + $n]
                | if . == null then null elif .kind == "PullRequest" then {__typename: "PullRequest", url}
                  else {__typename: "Issue", id, url, body, state: (.state // "OPEN"), stateReason: (.stateReason // null),
                      timelineItems: {nodes: (if .closer then [{closer: .closer}] else [] end)},
                      issueType: (if .type then {name: .type} else null end), labels: {nodes: [(.labels // [])[] | {name: .}]},
                      issueFieldValues: {nodes: [(.fields // {}) | to_entries[] | {field: {name: .key}, name: .value}]}} end)))},
              errors: [$numbers[] | select($issues[$repo + "#" + .] == null) | {type: "NOT_FOUND", path: ["repository", ("i" + .)],
                message: ("Could not resolve to an issue or pull request with the number of " + . + ".")}]}
            | if .errors == [] then del(.errors) else . end' "${GH_REMOTES}/plan-issues.json")" || exit 1
        printf '%s\n' "${answer}"
        if jq -e 'has("errors")' <<<"${answer}" >/dev/null; then
            printf 'gh: %s\n' "$(jq -r '.errors[0].message' <<<"${answer}")" >&2
            exit 1
        fi
        exit 0
        ;;
    starPlanWrite)
        world="${GH_REMOTES}/plan-issues.json"
        jq --arg i "${vars[i]:-}" --arg b "${vars[b]:-}" \
            'if .drop_write then . else .issues |= map_values(if .id == $i then .body = $b else . end) end' "${world}" >"${world}.next" &&
            mv -- "${world}.next" "${world}"
        jq -cn --arg i "${vars[i]:-}" '{data: {updateIssue: {issue: {id: $i}}}}'
        exit 0
        ;;
    starPlanBody)
        [[ "${query}" =~ node\(id:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        jq -c --arg i "${BASH_REMATCH[1]}" '{data: {node: (first(.issues[] | select(.id == $i)) | {body})}}' "${GH_REMOTES}/plan-issues.json"
        exit 0
        ;;
    starIssues)
        filter=.
        [[ "${query}" == *"states: [OPEN]"* ]] && filter='.data.repository.issues.nodes |= map(select(.state == "OPEN"))'
        answer "$(cased "${GH_FIXTURES}" "issues/${owner}/${name}.json")" "${filter}"
        ;;
    starSearchCount | starSearch)
        [[ "${vars[q]:-}" =~ repo:([^/[:space:]]+)/([^[:space:]\)]+) ]] || { printf 'stand-in gh: no repo: in %s\n' "${vars[q]:-}" >&2; exit 1; }
        answer "$(cased "${GH_FIXTURES}" "search/${BASH_REMATCH[1]}/${BASH_REMATCH[2]}.json")"
        ;;
    starOwner | starOrganizationModel | starUserModel | starProjects)
        answer "$(fixture "${operation}/${login}.json")"
        ;;
    starAccess)
        # Whether the sign-in owns the account: it does, unless ${GH_REMOTES}/not-owner names the account (#745).
        owns=true
        ! grep -qxF -- "${login}" "${GH_REMOTES}/not-owner" 2>/dev/null || owns=false
        answer "$(fixture "starOwner/${login}.json")" \
            ".data.repositoryOwner |= if .__typename == \"Organization\" then {__typename, viewerCanAdminister: ${owns}}
                elif . != null then {__typename, isViewer: ${owns}} else . end"
        ;;
    starTriage)
        [[ "${query}" =~ query:[[:space:]]*\"Triage:[[:space:]]*([^\"]+)\" ]] || { printf 'stand-in gh: no Triage title in %s\n' "${query}" >&2; exit 1; }
        answer "$(cased "${GH_FIXTURES}" "starTriage/${login}/${BASH_REMATCH[1]}.json")"
        ;;
    starTriageItems)
        [[ "${query}" =~ node\(id:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        answer "${GH_FIXTURES}/starTriageItems/${BASH_REMATCH[1]}.json"
        ;;
    starAddToTriage)
        [[ "${query}" =~ projectId:[[:space:]]*\"([^\"]+)\",[[:space:]]*contentId:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        printf 'PVTI_new_%s %s\n' "${BASH_REMATCH[2]}" "${BASH_REMATCH[1]}" >>"${GH_STATE}"
        jq -cn --arg id "PVTI_new_${BASH_REMATCH[2]}" '{data: {addProjectV2ItemById: {item: {id: $id}}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starTakeOffTriage)
        [[ "${query}" =~ itemId:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        jq -cn --arg id "${BASH_REMATCH[1]}" '{data: {deleteProjectV2Item: {deletedItemId: $id}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starSetStatus)
        jq -cn '{data: {updateProjectV2ItemFieldValue: {projectV2Item: {id: "set"}}}}'
        ;;
    starSweepComments)
        # The comments of an issue that is in Triage and has more than one home: none, unless a case gives them (#746).
        [[ "${query}" =~ node\(id:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        file="$(fixture "starSweepComments/${BASH_REMATCH[1]}.json")"
        [[ -r "${file}" ]] || file="${GH_FIXTURES}/starSweepComments/none.json"
        answer "${file}"
        ;;
    starComment)
        jq -cn --arg s "${vars[s]:-}" '{data: {addComment: {commentEdge: {node: {id: ("IC_" + $s)}}}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starProject)
        # A project apply has just made or copied: GitHub's own fields, Status with its three options, and View 1. The
        # IDs of a project made begin N and those of a copy C, so that a case can tell whose part a write names.
        prefix=N
        [[ "${query}" == *NEW_starCopyProject* ]] && prefix=C
        jq -cn --arg p "${prefix}" 'def names($list): {nodes: [$list[] | {name: .}]};
            {data: {node: {id: "NEW", number: 99, title: "new", template: false, closed: false, shortDescription: "", readme: "",
            public: false, teams: {nodes: []}, repositories: {nodes: []}, fields: {nodes: [
                {id: ($p + "F_title"), name: "Title", dataType: "TITLE"},
                {id: ($p + "F_assignees"), name: "Assignees", dataType: "ASSIGNEES"},
                {id: ($p + "F_status"), name: "Status", dataType: "SINGLE_SELECT", options: [
                    {id: ($p + "O_todo"), name: "Todo", color: "GRAY", description: ""},
                    {id: ($p + "O_progress"), name: "In Progress", color: "YELLOW", description: ""},
                    {id: ($p + "O_done"), name: "Done", color: "PURPLE", description: ""}]},
                {id: ($p + "F_labels"), name: "Labels", dataType: "LABELS"},
                {id: ($p + "F_prs"), name: "Linked pull requests", dataType: "LINKED_PULL_REQUESTS"},
                {id: ($p + "F_subissues"), name: "Sub-issues progress", dataType: "SUB_ISSUES_PROGRESS"}]},
            views: {nodes: [{id: ($p + "V_1"), name: "View 1", number: 1, layout: "TABLE_LAYOUT", filter: "",
                fields: names(["Title", "Assignees", "Status"]), groupByFields: names([]), verticalGroupByFields: names([]),
                sortByFields: {nodes: []}}]}}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starWorkflows)
        # The built-in workflows GitHub gives a project made or copied: two stand for them all, their IDs begun alike.
        prefix=N
        [[ "${query}" == *NEW_starCopyProject* ]] && prefix=C
        jq -cn --arg p "${prefix}" '{data: {node: {workflows: {nodes: [{id: ($p + "W_closed"), name: "Item closed"},
            {id: ($p + "W_merged"), name: "Pull request merged"}]}}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starIterations)
        # An Iteration field's iterations, completed ones among them, as the projects' fixture holds them, the data
        # directory's own first.
        [[ "${query}" =~ node\(id:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        field_id="${BASH_REMATCH[1]}" configuration=null
        for file in "${XDG_DATA_HOME}"/fixtures/starProjects/*.json "${GH_FIXTURES}"/starProjects/*.json; do
            [[ -r "${file}" && "${configuration}" == null ]] || continue
            configuration="$(jq -c --arg id "${field_id}" \
                'first(.[] | .. | objects | select(.id? == $id and has("configuration")) | .configuration) // null' "${file}")"
        done
        jq -cn --argjson c "${configuration}" '{data: {node: {configuration: $c}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starCount)
        jq -cn '{data: {search: {issueCount: 3}}}' | if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    starItem)
        [[ "${query}" =~ node\(id:[[:space:]]*\"([^\"]+)\" ]] || exit 1
        project="$(awk -v id="${BASH_REMATCH[1]}" '$1 == id { print $2 }' "${GH_STATE}")"
        jq -cn --arg p "${project}" '{data: {node: {project: {id: $p}, status: {name: "Open"}}}}' |
            if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
        ;;
    *)
        # A mutation the cases need no particular answer from: a new ID, number and URL, for the caller to read. One
        # that selects what GitHub's schema lacks is refused, as GitHub refuses it: a view's deletion answers the view,
        # and no deletedViewId (GitHub's GraphQL schema, DeleteProjectV2ViewPayload, read 2026-11-11). So is one that
        # writes an iteration's duration, an Int in that schema, as a decimal, which a number read from GitHub's JSON
        # becomes when it is decoded.
        if [[ "${operation_kind}" == mutation ]]; then
            if [[ "${query}" == *deletedViewId* ]]; then
                printf '%s\n' "{\"errors\": [{\"message\": \"Field 'deletedViewId' doesn't exist on type 'DeleteProjectV2ViewPayload'\"}]}"
                printf '%s\n' "gh: Field 'deletedViewId' doesn't exist on type 'DeleteProjectV2ViewPayload'" >&2
                exit 1
            fi
            if [[ "${query}" =~ duration:[[:space:]]*([0-9]+\.[0-9]+) ]]; then
                printf '%s\n' "{\"errors\": [{\"message\": \"Argument 'duration' has an invalid value (${BASH_REMATCH[1]}). Expected type 'Int!'.\"}]}"
                printf '%s\n' "gh: Argument 'duration' has an invalid value (${BASH_REMATCH[1]}). Expected type 'Int!'." >&2
                exit 1
            fi
            jq -cn --arg op "${operation}" '{data: {r: {node: {id: ("NEW_" + $op), number: 99,
                url: ("https://github.com/orgs/new/projects/99")}}}}' |
                if [[ -n "${jq_program}" ]]; then jq -r -c "${jq_program}"; else cat; fi
            exit 0
        fi
        printf 'stand-in gh: no answer for %s\n' "${operation}" >&2
        exit 1
        ;;
esac
GH
    chmod +x "${run_directory}/bin/gh"
}

# write_fixtures writes what the stand-in answers: each repository's issues, the searches, the accounts' records as
# the model's pull reads them, and the Triage projects with their rows.
#
# The issues, by what each case reads of them:
#
#   NobleFactor/alpha, engprod's: #1 an epic, with no evidence; #2 a feature under it, labeled good first issue; #3 a
#   task under #2 at step 2 of schedule s1, blocked by #4 at step 3; #4 a task at step 3, blocked by #6, closed; #5 a
#   bug with no Area, no evidence and Severity N/A, on no project; #6 a closed task; #7 a feature with no evidence, on
#   Backlog: engprod and on Schedule: engprod, already a row of Triage: engprod; #8 an open task with a Resolution; #9 a
#   task on Scenario: engprod with no Area and no evidence; #10 a task with Severity High; #11 a task at step 5 of s1,
#   blocked by NobleFactor/beta#1, on no schedule.
#   NobleFactor/beta, devlore's: #1 a task under NobleFactor/alpha#2.
#   test-user/personal: #1 an epic, with no evidence; #2 a task under it with two area: labels; #3 a bug with
#   area:product.
#   NobleFactor/many: 250 issues over three pages, every fifth closed.
#
# Returns:
#   - 0, with the fixtures under fixtures/.
function write_fixtures {
    local fixtures="${run_directory}/fixtures" library

    mkdir -p -- "${fixtures}"/{issues/NobleFactor,issues/test-user,search/NobleFactor,rest/orgs/NobleFactor,rest/repos/NobleFactor/noblefactor-engprod}
    mkdir -p -- "${fixtures}"/{rest/repos/NobleFactor/alpha,rest/repos/NobleFactor/beta,rest/orgs/Acme,rest/repos/Acme/site}
    mkdir -p -- "${fixtures}"/{rest/repos/Acme/app,rest/repos/Acme/docs}
    mkdir -p -- "${fixtures}"/{starOwner,starOrganizationModel,starUserModel,starProjects}
    mkdir -p -- "${fixtures}"/{starTriageItems,starSweepComments}
    mkdir -p -- "${fixtures}"/starTriage/{NobleFactor,test-user}

    # The jq that builds an issue node as GraphQL returns it, from the few things a fixture says of it.
    library='
        def evidence: "## Evidence of completion\n\nShown.";
        def node($repo; $n; $spec): {
            id: ("I_" + ($repo | gsub("/"; "_")) + "_" + ($n | tostring)), number: $n, title: ($spec.title // "Issue \($n)"),
            url: "https://github.com/\($repo)/issues/\($n)", state: ($spec.state // "OPEN"),
            stateReason: (if ($spec.state // "OPEN") == "CLOSED" then "COMPLETED" else null end),
            createdAt: "2026-11-01T00:00:00Z", updatedAt: "2026-11-02T00:00:00Z",
            closedAt: (if ($spec.state // "OPEN") == "CLOSED" then "2026-11-03T00:00:00Z" else null end),
            body: ($spec.body // evidence), repository: {nameWithOwner: $repo},
            issueType: (if $spec.type then {name: $spec.type} else null end),
            labels: {nodes: [($spec.labels // [])[] | {name: .}]}, assignees: {nodes: []},
            blockedBy: {nodes: [($spec.blocked // [])[] | {number: .[1], state: .[2], repository: {nameWithOwner: .[0]}}]},
            subIssuesSummary: {total: 0, completed: 0},
            issueFieldValues: {nodes: [($spec.fields // {}) | to_entries[] | {field: {name: .key}, name: .value}]},
            projectItems: {nodes: [($spec.rows // [])[] | {id: ("PVTI_" + .[0]), project: {id: .[0], number: .[1], title: .[2]},
                fieldValues: {nodes: ([{field: {name: "Title", dataType: "TITLE"}, text: "t"}] +
                    [.[3] | to_entries[] | if (.value | type) == "number" then {field: {name: .key, dataType: "NUMBER"}, number: .value}
                        else {field: {name: .key, dataType: "SINGLE_SELECT"}, name: .value} end])}}]},
            parent: $spec.parent
        };
        def parent($repo; $n; $type; $grand): {number: $n, repository: {nameWithOwner: $repo},
            issueType: (if $type then {name: $type} else null end), labels: {nodes: []}, parent: $grand};
        def uparent($repo; $n; $label; $grand): {number: $n, repository: {nameWithOwner: $repo}, issueType: null,
            labels: {nodes: [{name: $label}]}, parent: $grand};
        def page($nodes; $next): {data: {repository: {issues: {pageInfo: {hasNextPage: $next, endCursor: "c"}, nodes: $nodes}}}};
        def search($count; $nodes): {data: {search: {issueCount: $count, pageInfo: {hasNextPage: false, endCursor: null}, nodes: $nodes}}};
        def schedule($n; $step): ["PVT_schedule", 26, "Schedule: engprod", {Schedule: "s1", Step: $step, Status: "Open"}];
    '

    jq -n "${library}"'
        def epic: parent("NobleFactor/alpha"; 1; "Epic"; null);
        def feature: parent("NobleFactor/alpha"; 2; "Feature"; epic);
        [page([
            node("NobleFactor/alpha"; 1; {type: "Epic", fields: {Area: "Engineering", Severity: "N/A"},
                body: "What it owns."}),
            node("NobleFactor/alpha"; 2; {type: "Feature", parent: epic, labels: ["good first issue"], fields: {Area: "Engineering", Severity: "N/A"}}),
            node("NobleFactor/alpha"; 3; {type: "Task", parent: feature, fields: {Area: "Product", Severity: "N/A"},
                rows: [schedule(3; 2)], blocked: [["NobleFactor/alpha", 4, "OPEN"]]}),
            node("NobleFactor/alpha"; 4; {type: "Task", parent: feature, fields: {Area: "Product", Severity: "N/A"},
                rows: [schedule(4; 3)], blocked: [["NobleFactor/alpha", 6, "CLOSED"]]}),
            node("NobleFactor/alpha"; 5; {type: "Bug", fields: {Severity: "N/A"}, body: "A bug."}),
            node("NobleFactor/alpha"; 6; {type: "Task", parent: feature, state: "CLOSED", fields: {Area: "Product", Severity: "N/A"},
                rows: [schedule(6; 1)]}),
            node("NobleFactor/alpha"; 7; {type: "Feature", parent: epic, fields: {Area: "Product", Severity: "N/A"},
                body: "What it delivers.",
                rows: [["PVT_backlog", 24, "Backlog: engprod", {Status: "Open"}], schedule(7; 4),
                    ["PVT_triage_engprod", 5, "Triage: engprod", {Status: "Open"}]]}),
            node("NobleFactor/alpha"; 8; {type: "Task", parent: feature, fields: {Area: "Product", Severity: "N/A", Resolution: "Declined"}}),
            node("NobleFactor/alpha"; 9; {type: "Task", parent: feature, fields: {Severity: "N/A"}, body: "Found while walking.",
                rows: [["PVT_scenario", 8, "Scenario: engprod", {Scenario: "walk", Beat: 1}]]}),
            node("NobleFactor/alpha"; 10; {type: "Task", parent: feature, fields: {Area: "Product", Severity: "High"}}),
            node("NobleFactor/alpha"; 11; {type: "Task", parent: feature, fields: {Area: "Product", Severity: "N/A"},
                rows: [schedule(11; 5)], blocked: [["NobleFactor/beta", 1, "OPEN"]]}),
            node("NobleFactor/alpha"; 12; {type: "Task", parent: feature, fields: {Area: "Product", Severity: "N/A"},
                rows: [["PVT_schedule", 26, "Schedule: engprod", {Schedule: "s1", Status: "Open"}]]}),
            node("NobleFactor/alpha"; 13; {type: "Schedule", title: "Schedule: s1", fields: {Area: "Engineering", Severity: "N/A"},
                rows: [["PVT_schedule", 26, "Schedule: engprod", {Schedule: "s1", Status: "Open"}]]})
        ]; false)]' >"${fixtures}/issues/NobleFactor/alpha.json"

    jq -n "${library}"'
        [page([node("NobleFactor/beta"; 1; {type: "Task", fields: {Area: "Engineering", Severity: "N/A"},
            parent: parent("NobleFactor/alpha"; 2; "Feature"; parent("NobleFactor/alpha"; 1; "Epic"; null))})]; false)]
    ' >"${fixtures}/issues/NobleFactor/beta.json"

    jq -n "${library}"'
        [page([
            node("test-user/personal"; 1; {labels: ["epic", "area:engineering", "severity:n/a"],
                body: "What it owns."}),
            node("test-user/personal"; 2; {labels: ["task", "area:product", "area:engineering", "severity:n/a"],
                parent: uparent("test-user/personal"; 1; "epic"; null)}),
            node("test-user/personal"; 3; {labels: ["bug", "area:product", "severity:high"]}),
            node("test-user/personal"; 4; {labels: ["task", "bug", "area:product", "severity:n/a"]})
        ]; false)]' >"${fixtures}/issues/test-user/personal.json"

    jq -n "${library}"'
        [range(0; 3) as $p | page([range($p * 100 + 1; [($p + 1) * 100, 250] | min + 1) as $n |
            node("NobleFactor/many"; $n; {type: "Task", state: (if $n % 5 == 0 then "CLOSED" else "OPEN" end),
                fields: {Area: "Product", Severity: "N/A"}})]; $p < 2)]
    ' >"${fixtures}/issues/NobleFactor/many.json"

    jq -n "${library}"'[search(1; [node("NobleFactor/alpha"; 5; {type: "Bug", fields: {Severity: "N/A"}})])]' \
        >"${fixtures}/search/NobleFactor/alpha.json"
    jq -n "${library}"'[search(1001; [])]' >"${fixtures}/search/NobleFactor/huge.json"

    # The records the model's pull and every command's read-first make.
    jq -n '[{data: {repositoryOwner: {__typename: "Organization", login: "NobleFactor", id: "O_NobleFactor"}}}]' >"${fixtures}/starOwner/NobleFactor.json"
    jq -n '[{data: {repositoryOwner: {__typename: "User", login: "test-user", id: "U_test_user"}}}]' >"${fixtures}/starOwner/test-user.json"
    jq -n '[[
        {id: 1, name: "Epic", description: "Level 0: the root", color: "purple", is_enabled: true},
        {id: 2, name: "Feature", description: "Level 1: a capability", color: "blue", is_enabled: true},
        {id: 3, name: "Bug", description: "Level 2: unplanned work", color: "red", is_enabled: true},
        {id: 4, name: "Task", description: "Level 2: planned work", color: "yellow", is_enabled: true},
        {id: 5, name: "Schedule", description: "Collection: a schedule", color: "green", is_enabled: true},
        {id: 6, name: "Scenario", description: "Collection: a scenario", color: "orange", is_enabled: true}
    ]]' >"${fixtures}/rest/orgs/NobleFactor/issue-types.json"
    jq -n '[[]]' >"${fixtures}/rest/repos/NobleFactor/noblefactor-engprod/labels_per_page_100.json"
    # The labels of each repository a team maintains: alpha, engprod's, and beta, devlore's (#437).
    jq -n '[[{id: 101, node_id: "LA_alpha_gfi", name: "good first issue", color: "7057ff", description: "Good for newcomers"}]]' \
        >"${fixtures}/rest/repos/NobleFactor/alpha/labels_per_page_100.json"
    jq -n '[[{id: 201, node_id: "LA_beta_gfi", name: "good first issue", color: "7057ff", description: "Good for newcomers"}]]' \
        >"${fixtures}/rest/repos/NobleFactor/beta/labels_per_page_100.json"
    # Acme, an organization new to the model: GitHub's three issue types; three teams, web, b and c, each maintaining a
    # repository, site, app and docs; GitHub's default labels on each; no issue fields and no projects (#437).
    jq -n '[{data: {repositoryOwner: {__typename: "Organization", login: "Acme", id: "O_Acme"}}}]' >"${fixtures}/starOwner/Acme.json"
    jq -n '[[
        {id: 11, name: "Task", description: "A specific piece of work", color: "yellow", is_enabled: true},
        {id: 12, name: "Bug", description: "An unexpected problem or behavior", color: "red", is_enabled: true},
        {id: 13, name: "Feature", description: "A request, idea, or new functionality", color: "blue", is_enabled: true}
    ]]' >"${fixtures}/rest/orgs/Acme/issue-types.json"
    jq -n 'def team($slug; $repo): {name: $slug, slug: $slug, id: "T_\($slug)", description: "", privacy: "VISIBLE",
            notificationSetting: "NOTIFICATIONS_ENABLED", parentTeam: null,
            repositories: {edges: [{permission: "MAINTAIN", node: {nameWithOwner: $repo}}]}};
        [{data: {organization: {issueFields: {nodes: []}, issueTypes: {nodes: []},
            teams: {nodes: [team("web"; "Acme/site"), team("b"; "Acme/app"), team("c"; "Acme/docs")]}}}}]' \
        >"${fixtures}/starOrganizationModel/Acme.json"
    jq -n '[[{id: 301, node_id: "LA_site_bug", name: "bug", color: "d73a4a", description: "Something is not working"},
        {id: 302, node_id: "LA_site_gfi", name: "good first issue", color: "7057ff", description: "Good for newcomers"}]]' \
        >"${fixtures}/rest/repos/Acme/site/labels_per_page_100.json"
    for repo in app docs; do
        jq -n --arg r "${repo}" '[[{id: 401, node_id: "LA_\($r)_bug", name: "bug", color: "d73a4a", description: "Something is not working"},
            {id: 402, node_id: "LA_\($r)_gfi", name: "good first issue", color: "7057ff", description: "Good for newcomers"}]]' \
            >"${fixtures}/rest/repos/Acme/${repo}/labels_per_page_100.json"
    done
    jq -n '[{data: {organization: {projectsV2: {nodes: []}}}}]' >"${fixtures}/starProjects/Acme.json"
    jq -n '[{data: {organization: {
        issueFields: {nodes: [
            {__typename: "IssueFieldSingleSelect", name: "Area", dataType: "SINGLE_SELECT", id: "IF_area", fullDatabaseId: "71",
                description: "Product or engineering work", visibility: "ALL",
                options: [{id: "o_product", databaseId: 711, name: "Product", color: "BLUE", description: "", priority: 1},
                    {id: "o_engineering", databaseId: 712, name: "Engineering", color: "GREEN", description: "", priority: 2}]},
            {__typename: "IssueFieldSingleSelect", name: "Severity", dataType: "SINGLE_SELECT", id: "IF_severity",
                fullDatabaseId: "72", description: "How much harm a bug does", visibility: "ORG_ONLY",
                options: [{id: "o_critical", databaseId: 721, name: "Critical", color: "RED", description: "Stops the work", priority: 1},
                    {id: "o_high", databaseId: 722, name: "High", color: "ORANGE", description: "", priority: 2},
                    {id: "o_medium", databaseId: 723, name: "Medium", color: "YELLOW", description: "", priority: 3},
                    {id: "o_low", databaseId: 724, name: "Low", color: "GREEN", description: "", priority: 4},
                    {id: "o_na", databaseId: 725, name: "N/A", color: "GRAY", description: "Not a bug", priority: 5}]},
            {__typename: "IssueFieldSingleSelect", name: "Resolution", dataType: "SINGLE_SELECT", id: "IF_resolution",
                options: [{id: "o_declined", name: "Declined"}, {id: "o_duplicate", name: "Duplicate"}, {id: "o_invalid", name: "Invalid"}]},
            {__typename: "IssueFieldDate", name: "Target date", dataType: "DATE", id: "IF_target"}]},
        issueTypes: {nodes: [{name: "Bug", pinnedFields: [{name: "Severity"}, {name: "Area"}]},
            {name: "Task", pinnedFields: [{name: "Area"}]}, {name: "Epic", pinnedFields: []}]},
        teams: {nodes: [
            {name: "engprod", slug: "engprod", id: "T_engprod", description: "Engineering productivity", privacy: "VISIBLE",
                notificationSetting: "NOTIFICATIONS_ENABLED", parentTeam: null,
                repositories: {edges: [{permission: "MAINTAIN", node: {nameWithOwner: "NobleFactor/alpha"}},
                    {permission: "READ", node: {nameWithOwner: "NobleFactor/beta"}}]}},
            {name: "DevLore", slug: "devlore", id: "T_devlore", description: "", privacy: "VISIBLE",
                notificationSetting: "NOTIFICATIONS_ENABLED", parentTeam: null,
                repositories: {edges: [{permission: "MAINTAIN", node: {nameWithOwner: "NobleFactor/beta"}}]}},
            {name: "Owners", slug: "owners", id: "T_owners", description: "", privacy: "SECRET",
                notificationSetting: "NOTIFICATIONS_DISABLED", parentTeam: null, repositories: {edges: []}}]}}}}]' \
        >"${fixtures}/starOrganizationModel/NobleFactor.json"
    jq -n '[{data: {user: {repositories: {nodes: [
        {nameWithOwner: "test-user/personal", repositoryTopics: {nodes: [{topic: {name: "issue-model"}}]}, labels: {nodes: [
            {id: "LA_epic", name: "epic", color: "7057ff", description: "Level 0: the root"},
            {id: "LA_feature", name: "feature", color: "0e8a16", description: "Level 1: a capability"},
            {id: "LA_bug", name: "bug", color: "d73a4a", description: "Level 2: unplanned work"},
            {id: "LA_task", name: "task", color: "1d76db", description: "Level 2: planned work"},
            {id: "LA_schedule", name: "schedule", color: "cccccc", description: "Collection: a schedule"},
            {id: "LA_scenario", name: "scenario", color: "cccccc", description: "Collection: a scenario"},
            {id: "LA_area_product", name: "area:product", color: "1d76db", description: "Area"},
            {id: "LA_area_old", name: "area:old", color: "cccccc", description: "An area no reference names"},
            {id: "LA_gfi", name: "good first issue", color: "7057ff", description: "Good for newcomers"}]}},
        {nameWithOwner: "test-user/elsewhere", repositoryTopics: {nodes: []}, labels: {nodes: [
            {id: "LA_other", name: "epic", color: "000000", description: "Level 0: not in the model"}]}}]}}}}]' \
        >"${fixtures}/starUserModel/test-user.json"
    # The projects: NobleFactor's Triage and Schedule templates, Triage with two views; engprod's Triage project lacking
    # the Board view, and its Schedule project with an option for each of its two schedules; devlore with no project of
    # its own; a closed template. test-user's copies of Triage and Backlog, beside its own Triage project and a project
    # of no kind. Each project's options have IDs of its own.
    jq -n 'def status($id): {id: "F_\($id)_status", name: "Status", dataType: "SINGLE_SELECT",
            options: [{id: "O_\($id)_open", name: "Open", color: "GRAY", description: "The issue is open"}]};
        def title($id): {id: "F_\($id)_title", name: "Title", dataType: "TITLE"};
        def schedule($id; $options): {id: "F_\($id)_schedule", name: "Schedule", dataType: "SINGLE_SELECT",
            options: [$options[] | {id: "O_\($id)_\(.)", name: ., color: "GRAY", description: ""}]};
        def project($id; $n; $title; $template; $closed; $fields; $views): {id: $id, number: $n, title: $title,
            template: $template, closed: $closed, fields: {nodes: $fields}, views: {nodes: $views},
            shortDescription: "The \($title) project", readme: "# \($title)", public: false, teams: {nodes: []},
            repositories: {nodes: []}};
        def names($list): {nodes: [$list[] | {name: .}]};
        def missing_area: {name: "Missing Area", number: 2, layout: "TABLE_LAYOUT", filter: "-has:area",
            fields: names(["Title", "Status"]), groupByFields: names([]), verticalGroupByFields: names([]),
            sortByFields: {nodes: [{direction: "DESC", field: {name: "Title"}}]}};
        def board: {name: "Board", number: 3, layout: "BOARD_LAYOUT", filter: "", fields: names(["Title"]),
            groupByFields: names([]), verticalGroupByFields: names(["Status"]), sortByFields: {nodes: []}};
        [{data: {organization: {projectsV2: {nodes: [
            project("PVT_triage_engprod"; 5; "Triage: engprod"; false; false; [status("PVT_triage_engprod"),
                title("PVT_triage_engprod")]; [missing_area]),
            project("PVT_template_old"; 7; "Old"; true; true; []; []),
            project("PVT_schedule_engprod"; 12; "Schedule: engprod"; false; false; [status("PVT_schedule_engprod"),
                schedule("PVT_schedule_engprod"; ["s1", "s2"]), title("PVT_schedule_engprod")]; []),
            project("PVT_template_triage"; 23; "Triage"; true; false; [status("PVT_template_triage"),
                title("PVT_template_triage")]; [missing_area, board]),
            project("PVT_template_schedule"; 24; "Schedule"; true; false; [status("PVT_template_schedule"),
                schedule("PVT_template_schedule"; ["placeholder"]), title("PVT_template_schedule")]; [])]}}}}]' \
        >"${fixtures}/starProjects/NobleFactor.json"
    jq -n 'def project($id; $n; $title): {id: $id, number: $n, title: $title, template: false, closed: false,
            fields: {nodes: []}, views: {nodes: []}};
        [{data: {user: {projectsV2: {nodes: [project("PVT_copy_triage"; 4; "Triage"), project("PVT_copy_backlog"; 5; "Backlog"),
            project("PVT_triage_user"; 9; "Triage: test-user"), project("PVT_notes"; 10; "Notes")]}}}}]' \
        >"${fixtures}/starProjects/test-user.json"

    # The Triage projects and their rows: Triage: engprod holds NobleFactor/alpha#7 and one closed issue.
    local status_field='{id: "F_status", name: "Status", options: [{id: "o_open", name: "Open"}, {id: "o_closed", name: "Closed"}]}'
    jq -n "[{data: {organization: {projectsV2: {nodes: [{id: \"PVT_triage_engprod\", number: 5, title: \"Triage: engprod\",
        fields: {nodes: [${status_field}]}}]}}}}]" >"${fixtures}/starTriage/NobleFactor/engprod.json"
    jq -n "[{data: {organization: {projectsV2: {nodes: [{id: \"PVT_triage_devlore\", number: 6, title: \"Triage: devlore\",
        fields: {nodes: [${status_field}]}}]}}}}]" >"${fixtures}/starTriage/NobleFactor/devlore.json"
    jq -n "[{data: {user: {projectsV2: {nodes: [{id: \"PVT_triage_user\", number: 9, title: \"Triage: test-user\",
        fields: {nodes: [${status_field}]}}]}}}}]" >"${fixtures}/starTriage/test-user/test-user.json"
    jq -n 'def content($n; $state; $type): {number: $n, title: "Issue \($n)", url: "https://github.com/NobleFactor/alpha/issues/\($n)",
            state: $state, issueType: {name: $type}, labels: {nodes: []}, repository: {nameWithOwner: "NobleFactor/alpha"}};
        [{data: {node: {items: {pageInfo: {hasNextPage: false, endCursor: null}, nodes: [
        {id: "PVTI_PVT_triage_engprod", content: content(7; "OPEN"; "Feature"), status: {name: "Open"}},
        {id: "PVTI_closed", content: content(6; "CLOSED"; "Task"), status: {name: "Closed"}}]}}}}]' \
        >"${fixtures}/starTriageItems/PVT_triage_engprod.json"
    jq -n '[{data: {node: {items: {pageInfo: {hasNextPage: false, endCursor: null}, nodes: []}}}}]' \
        >"${fixtures}/starTriageItems/PVT_triage_devlore.json"
    jq -n '[{data: {node: {items: {pageInfo: {hasNextPage: false, endCursor: null}, nodes: []}}}}]' \
        >"${fixtures}/starTriageItems/PVT_triage_user.json"
    jq -n '[{data: {node: {comments: {nodes: []}}}}]' >"${fixtures}/starSweepComments/none.json"
}

# model_accounts gives the model commands' cases the GitHub they start from: an empty .github repository for each
# account; an App installed on NobleFactor and one on Acme, each with its public ID, which the model commands read, and
# NobleFactor's Actions variable holding its own (#688); and NobleFactor's model, as get returns it, in `model_nf` and
# in work/noblefactor.json, for star to be given. star runs with NobleFactor's ID.
#
# Returns:
#   - 0, with `model_nf` set and STAR_GITHUB_CLIENT_ID exported.
function model_accounts {
    remote NobleFactor
    remote test-user
    remote David-Noble-at-work

    export STAR_GITHUB_CLIENT_ID=Iv1.noblefactor
    printf '%s\n' '{"name":"ISSUE_TRACKING_CLIENT_ID","value":"Iv1.noblefactor","visibility":"all"}' >"${client_variable}"
    printf '%s\n' 'installation NobleFactor 2791147 noblefactor-automation' 'installation Acme 12345 acme-automation' \
        >"${run_directory}/remotes/installations"
    mkdir -p -- "${app_fixtures}"
    printf '%s\n' '[{"id":2791147,"slug":"noblefactor-automation","owner":{"login":"NobleFactor"},"client_id":"Iv1.noblefactor"}]' \
        >"${app_fixtures}/noblefactor-automation.json"
    printf '%s\n' '[{"id":12345,"slug":"acme-automation","owner":{"login":"Acme"},"client_id":"Iv1.acme"}]' \
        >"${app_fixtures}/acme-automation.json"

    run_star "${data}" github model get NobleFactor
    model_nf="${output}"
    printf '%s\n' "${model_nf}" >"${run_directory}/work/noblefactor.json"
}

# form_accounts gives the cases of star github schedule open, scenario open and issue open what they run with (#509,
# #338): a data directory, `data_new`, whose NobleFactor has a Priority issue field, which the shared fixture's lacks;
# each account's .github repository, holding its forms; a clone of NobleFactor/alpha, which `alpha` names to star; and
# task.md, a body that fills the Task form.
#
# Returns:
#   - 0, with `data_new` and `alpha` set.
function form_accounts {
    local -a schedule_textareas=("what=Deliverable" "exit=Exit criteria|- [ ] It all agrees."
        "evidence=Evidence of completion")
    local -a scenario_textareas=("goal=What the person wants to do" "walk=How to walk through it" "features=The features it uses")
    local -a task_textareas=("problem=Problem" "solution?=Solution, if known" "questions?=Outstanding questions"
        "evidence=Evidence of completion")
    local -a feature_textareas=("delivers=What it delivers" "evidence=Evidence of completion")
    local -a epic_textareas=("owns=What it owns" "evidence=Evidence of completion")

    data_new="${run_directory}/data-new"
    make_extension "${data_new}"
    jq '.[0].data.organization.issueFields.nodes += [{__typename: "IssueFieldSingleSelect", name: "Priority", dataType: "SINGLE_SELECT",
            id: "IF_priority", fullDatabaseId: "74", description: "How soon", visibility: "ALL",
            options: [{id: "o_urgent", databaseId: 741, name: "Urgent", color: "PINK", description: "", priority: 1},
                {id: "o_high_priority", databaseId: 742, name: "High", color: "RED", description: "", priority: 2},
                {id: "o_medium_priority", databaseId: 743, name: "Medium", color: "YELLOW", description: "", priority: 3},
                {id: "o_low_priority", databaseId: 744, name: "Low", color: "GREEN", description: "", priority: 4}]}]' \
        "${run_directory}/fixtures/starOrganizationModel/NobleFactor.json" | override "${data_new}" starOrganizationModel/NobleFactor.json
    repository NobleFactor/.github \
        ".github/ISSUE_TEMPLATE/schedule.yml=$(issue_form Schedule 'type: Schedule' "${schedule_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/scenario.yml=$(issue_form Scenario 'type: Scenario' "${scenario_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/task.yml=$(issue_form Task 'type: Task' "${task_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/bug.yml=$(issue_form Bug 'type: Bug' "${task_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/feature.yml=$(issue_form Feature 'type: Feature' "${feature_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/epic.yml=$(issue_form Epic 'type: Epic' "${epic_textareas[@]}")"
    repository test-user/.github \
        ".github/ISSUE_TEMPLATE/schedule.yml=$(issue_form Schedule $'labels:\n- schedule' "${schedule_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/scenario.yml=$(issue_form Scenario $'labels:\n- scenario' "${scenario_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/task.yml=$(issue_form Task $'labels:\n- task' "${task_textareas[@]}")" \
        ".github/ISSUE_TEMPLATE/epic.yml=$(issue_form Epic $'labels:\n- epic' "${epic_textareas[@]}")"

    git init --quiet --initial-branch=main "${run_directory}/clone-alpha"
    git -C "${run_directory}/clone-alpha" remote add origin https://github.com/NobleFactor/alpha.git
    alpha=(--directory "${run_directory}/clone-alpha")
    printf '### Problem\n\nIt is missing.\n\n### Evidence of completion\n\nA case.\n\n%s' "${documents_table}" >"${run_directory}/task.md"
}

# report_cases ends a test: it says how many cases passed, or how many failed.
#
# Returns:
#   - 0 when every case passed; otherwise it does not return: the test exits with 70, EX_SOFTWARE.
function report_cases {
    ((failures == 0)) || error $EX_SOFTWARE "${failures} of the ${case_count} cases failed"
    success "every one of the ${case_count} cases passed"
}

######
# Main
######

case_count=0
failures=0
run_directory=""
output="" errors="" status=0 quiet="--silent"

# The day the suite began, in UTC: the day the stand-in for date gives star, and the day the cases expect it to write.
today="$(date -u +%Y-%m-%d)"

Set-Traps cleanup
run_directory="$(mktemp -d)"
mkdir -p -- "${run_directory}"/{work,cache,config,state-home,home,remotes}
cache_home="${run_directory}/cache"
git config --file "${run_directory}/home/.gitconfig" user.name "Test Owner"
git config --file "${run_directory}/home/.gitconfig" user.email "owner@example.com"
git config --file "${run_directory}/home/.gitconfig" init.defaultBranch main
write_stand_in
write_fixtures
get_yaml=""

data="${run_directory}/data"
make_extension "${data}"

# The jq that finds one issue's record in the report's output, or one issue's entry in the sweep's.
declare -r record='def record($k): first(.[] | select(.issue == $k));'
declare -r entry='def entry($k): first(.[] | select(.issue == $k and (.action == "added" or .action == "in-triage")));
    def absent($k): [.[] | select(.issue == $k and .faults != [])] | length == 0;'
declare -r faulted='def faulted($k; $rule): [entry($k).faults[].rule] | index($rule) != null;'
# told is what the last run commented on NobleFactor/alpha#7, which is in Triage already (#746).
declare -r told='def told: [$calls[] | select(index("s=I_NobleFactor_alpha_7") != null) | .[]
    | select(startswith("b=")) | .[2:]];'

# The writes a run made: REST calls with -X, GraphQL mutations, secrets set, repositories made, and pull requests
# opened, edited, commented on and merged.
declare -r writes='def writes: [$calls[] | select((.[0:2] | IN(["secret", "set"], ["repo", "create"], ["pr", "create"],
        ["pr", "edit"], ["pr", "comment"], ["pr", "merge"])) or (index("-X") != null)
    or any(.[]; type == "string" and test("^query=\\s*mutation")))];
def wrote($pattern): any(writes[]; any(.[]; type == "string" and test($pattern)));
def count($pattern): [writes[] | select(any(.[]; type == "string" and test($pattern)))] | length;
def before($first; $second): [writes[] | any(.[]; type == "string" and test($first))] as $a
    | [writes[] | any(.[]; type == "string" and test($second))] as $b
    | ($a | index(true)) != null and ($b | index(true)) != null and ($a | index(true)) < ($b | index(true));'

# The extension's model references, and where the stand-in's GitHub keeps NobleFactor's Actions variable and each App.
declare -r reference="${data}/devlore/star/extensions/${extension_name}/reference"
declare -r client_variable="${run_directory}/remotes/client-variable-NobleFactor.json"
declare -r app_fixtures="${run_directory}/fixtures/rest/apps"

# The Triage workflow templates, as each account's .github repository holds one: an organization's signs in with a
# GitHub App, through two organization secrets; a user account's with a classic token in a repository secret.
org_template=$'name: Triage\nclient-id: ${{ vars.ISSUE_TRACKING_CLIENT_ID }}\nAPP_ID: ${{ secrets.NOBLEFACTOR_AUTOMATION_APP_ID }}\nkey: ${{ secrets.NOBLEFACTOR_AUTOMATION_APP_PRIVATE_KEY }}\nowner: ${{ github.repository_owner }}'
user_template=$'name: Triage\ntoken: ${{ secrets.ADD_TO_PROJECT_PAT }}'

# The day of the week of a date written YYYY-MM-DD, Sunday 0 to Saturday 6, as GitHub numbers an Iteration field's
# start day, Monday 1: Sakamoto's method, which needs no strptime.
declare -r weekday='def weekday: capture("^(?<y>[0-9]{4})-(?<m>[0-9]{2})-(?<d>[0-9]{2})$") | map_values(tonumber)
    | (if .m < 3 then .y - 1 else .y end) as $y
    | ($y + ($y / 4 | floor) - ($y / 100 | floor) + ($y / 400 | floor) + [0, 3, 2, 5, 0, 3, 5, 1, 4, 6, 2, 4][.m - 1] + .d) % 7;'

# The jq for issue move's worlds: the amendment lines of an issue, each whole; whether a run wrote nothing; and the
# steps of base_world's schedule s1, each issue with its step.
declare -r amendments='def amendments($id): .issues[$id].body | split("\n") | index("## Amendments") as $at
    | .[($at + 1):] | reduce .[] as $line ([]; if ($line | startswith("- ")) then . + [$line]
        elif ($line | startswith("  ")) and length > 0 then .[:-1] + [.[-1] + " " + ($line | ltrimstr("  "))] else . end);'
declare -r no_writes='([$calls[] | select(any(.[]; type == "string" and test("mutation star")))] | length) == 0'
declare -r s1_rows='[.projects.PVT_s_eng.items[] | select(.values.Schedule == "s1" and .values.Step != null) | [.content, .values.Step]]'

# The jq that says whether calls came in an order: each [operation, argument] pair names the first call whose query
# names the operation and that was given the argument, and each such call comes after the one before it.
declare -r in_order='def call_at($op; $arg): [to_entries[] | select(any(.value[]; type == "string" and startswith("query=")
        and contains($op)) and any(.value[]; . == $arg)) | .key][0];
    def in_order($pairs): . as $calls | [$pairs[] | . as $p | $calls | call_at($p[0]; $p[1])]
        | all(.[]; . != null) and . == sort and (unique | length) == length;'

# The jq that builds the section star github plan link writes in an issue (#557).
declare -r plan_library='
    def link($repo; $path): "https://github.com/\($repo)/blob/main/\($path)";
    def plan_row($repo; $path): "| Plan | [\($path)](\(link($repo; $path))) |";
    def alpha($path): plan_row("NobleFactor/alpha"; $path);
    def table($hashes; $rows; $eol): ([$hashes + " Plan and design documents", "", "| Kind | Document |", "| --- | --- |"] + $rows) | join($eol);
    def section($rows): table("##"; $rows; "\n");
    def body($k): .issues[$k].body;
    def placeholder: "| Plan | Not yet opened |";
'

# What the cases of issue reopen and issue open add to the world: #60, a feature, and #61, its epic, both closed or both
# open; and the documents table a form's body ends in.
declare -r closed_parents='.issues.I_alpha_60 = {id: "I_alpha_60", repo: "NobleFactor/alpha", number: 60, title: "a feature",
        state: "CLOSED", type: "Feature", labels: [], assignees: [], blockedBy: [], body: "", parent: "I_alpha_61"}
    | .issues.I_alpha_61 = {id: "I_alpha_61", repo: "NobleFactor/alpha", number: 61, title: "an epic", state: "CLOSED",
        type: "Epic", labels: [], assignees: [], blockedBy: [], body: ""}'
declare -r open_world="${closed_parents}"' | .issues.I_alpha_60.state = "OPEN" | .issues.I_alpha_61.state = "OPEN"'
declare -r documents_table=$'### Plan and design documents\n\n| Kind | Document |\n| --- | --- |\n| Plan | Not yet opened |\n'
