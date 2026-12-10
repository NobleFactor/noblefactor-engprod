// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// testHarness provides isolated disposable Git repositories, linked worktrees, SSH transport push counting,
// mock gh & make commands, and optional real Home/common/.local/bin/git-close-branch execution.
type testHarness struct {
	t            *testing.T
	root         string
	originBare   string
	mainClone    string
	topicWT      string
	peerWT       string
	stateDir     string
	mockStateDir string
	binDir       string
	repoRoot     string
	branch       string
	target       string
	realGit      string
}

func newTestHarness(t *testing.T, useRealCloseBranch bool) *testHarness {

	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell mock gh/ssh integration harness runs on Unix; unit tests run on every OS")
	}

	root := t.TempDir()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("git not found on PATH: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	repoRoot := filepath.Clean(filepath.Join(cwd, "..", "..", ".."))

	h := &testHarness{
		t:            t,
		root:         root,
		originBare:   filepath.Join(root, "origin.git"),
		mainClone:    filepath.Join(root, "noblefactor-engprod"),
		topicWT:      filepath.Join(root, "noblefactor-engprod.644-design-control-plane"),
		peerWT:       filepath.Join(root, "noblefactor-engprod.700-peer"),
		stateDir:     filepath.Join(root, "owner-state"),
		mockStateDir: filepath.Join(root, "mock-state"),
		binDir:       filepath.Join(root, "bin"),
		repoRoot:     repoRoot,
		branch:       "doc/644-design-control-plane",
		target:       "develop",
		realGit:      realGit,
	}

	for _, d := range []string{h.stateDir, h.mockStateDir, h.binDir} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	h.installMocks(useRealCloseBranch)
	h.initRepos()
	h.configureEnv()

	return h
}

func (h *testHarness) configureEnv() {

	h.t.Helper()
	pathParts := []string{h.binDir}
	if _, err := os.Stat(filepath.Join(h.repoRoot, "Home", "common", ".local", "bin", "git-close-branch")); err == nil {
		pathParts = append(pathParts, filepath.Join(h.repoRoot, "Home", "common", ".local", "bin"))
	}
	pathParts = append(pathParts, os.Getenv("PATH"))

	h.t.Setenv("PATH", strings.Join(pathParts, string(os.PathListSeparator)))
	h.t.Setenv("XDG_DATA_HOME", filepath.Join(h.repoRoot, "Home", "common", ".local", "share"))
	h.t.Setenv("GIT_SSH_COMMAND", filepath.Join(h.binDir, "mock-ssh"))
	h.t.Setenv("TEST_REAL_GIT", h.realGit)
	h.t.Setenv("TEST_ORIGIN_BARE", h.originBare)
	h.t.Setenv("TEST_MOCK_STATE", h.mockStateDir)
	h.t.Setenv("GIT_DELIVER_PR_STATE_DIR", h.stateDir)
	h.t.Setenv("GIT_DELIVER_PR_BUDGET_SECONDS", "4")
	h.t.Setenv("GIT_DELIVER_PR_FIRST_NAP_SECONDS", "1")
	h.t.Setenv("GIT_DELIVER_PR_POLL_NAP_SECONDS", "1")
	h.t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	h.t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	h.t.Setenv("GIT_AUTHOR_NAME", "Test Owner")
	h.t.Setenv("GIT_AUTHOR_EMAIL", "owner@example.com")
	h.t.Setenv("GIT_COMMITTER_NAME", "Test Owner")
	h.t.Setenv("GIT_COMMITTER_EMAIL", "owner@example.com")
}

func (h *testHarness) writeExec(name, body string) {

	h.t.Helper()
	p := filepath.Join(h.binDir, name)
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		h.t.Fatalf("write mock %s: %v", name, err)
	}
}

func (h *testHarness) installMocks(useRealCloseBranch bool) {

	h.t.Helper()

	h.writeExec("mock-ssh", `#!/usr/bin/env bash
set -euo pipefail
while (($# > 0)); do
    case "$1" in
        -o|-p|-i|-l|-F) shift 2 ;;
        -*) shift ;;
        *) break ;;
    esac
done
host="${1:-}"
cmd="${2:-}"
[[ "${host}" == "git@github.com" ]] || { echo "mock-ssh refused host: ${host}" >&2; exit 95; }
verb="${cmd%% *}"
arg="${cmd#* }"
arg="${arg#\'}" ; arg="${arg%\'}" ; arg="${arg#\"}" ; arg="${arg%\"}" ; arg="${arg#/}"
[[ "${arg}" == "NobleFactor/noblefactor-engprod.git" || "${arg}" == "NobleFactor/noblefactor-engprod" ]] || {
    echo "mock-ssh refused repo: ${arg}" >&2
    exit 95
}
case "${verb}" in
    git-upload-pack)
        if [[ -n "${TEST_MOCK_STATE:-}" && -f "${TEST_MOCK_STATE}/pause_first_upload_pack_once" ]]; then
            rm -f "${TEST_MOCK_STATE}/pause_first_upload_pack_once"
            touch "${TEST_MOCK_STATE}/upload_pack_paused"
            for _ in $(seq 1 400); do
                [[ -f "${TEST_MOCK_STATE}/resume_upload_pack" ]] && break
                sleep 0.02
            done
        fi
        if [[ -n "${TEST_MOCK_STATE:-}" && -f "${TEST_MOCK_STATE}/fail_next_upload_pack" ]]; then
            rm -f "${TEST_MOCK_STATE}/fail_next_upload_pack"
            echo "simulated post-delete readback failure" >&2
            exit 128
        fi
        exec "${TEST_REAL_GIT}" upload-pack "${TEST_ORIGIN_BARE}"
        ;;
    git-receive-pack)
        if [[ -n "${TEST_MOCK_STATE:-}" && -d "${TEST_MOCK_STATE}" ]]; then
            pc=0
            if [[ -f "${TEST_MOCK_STATE}/push_count" ]]; then read -r pc <"${TEST_MOCK_STATE}/push_count"; fi
            printf '%s\n' $((pc + 1)) >"${TEST_MOCK_STATE}/push_count"
            if [[ -f "${TEST_MOCK_STATE}/fail_ls_remote_after_push_once" ]]; then
                rm -f "${TEST_MOCK_STATE}/fail_ls_remote_after_push_once"
                printf '1\n' >"${TEST_MOCK_STATE}/fail_next_upload_pack"
            fi
            if [[ -f "${TEST_MOCK_STATE}/drop_push_ack_once" ]]; then
                rm -f "${TEST_MOCK_STATE}/drop_push_ack_once"
                "${TEST_REAL_GIT}" receive-pack "${TEST_ORIGIN_BARE}"
                echo "simulated lost push acknowledgment" >&2
                exit 128
            fi
        fi
        exec "${TEST_REAL_GIT}" receive-pack "${TEST_ORIGIN_BARE}"
        ;;
    *)
        echo "mock-ssh refused verb: ${verb}" >&2
        exit 95
        ;;
esac
`)

	if !useRealCloseBranch {
		h.writeExec("git-close-branch", `#!/usr/bin/env bash
set -euo pipefail
cc=0
if [[ -f "${TEST_MOCK_STATE}/close_branch_count" ]]; then read -r cc <"${TEST_MOCK_STATE}/close_branch_count"; fi
printf '%s\n' $((cc + 1)) >"${TEST_MOCK_STATE}/close_branch_count"
printf '%s\n' "$*" >>"${TEST_MOCK_STATE}/close_branch_args.log"
if [[ -f "${TEST_MOCK_STATE}/close_branch_exit75" ]]; then
    IFS='|' read -r wt br <"${TEST_MOCK_STATE}/close_branch_exit75" || true
    if [[ -d "${wt}" ]]; then "${TEST_REAL_GIT}" worktree remove "${wt}"; fi
    "${TEST_REAL_GIT}" branch -D "${br}"
    exit 75
fi
exit 0
`)
	}

	h.writeExec("gh", `#!/usr/bin/env bash
set -euo pipefail
state="${TEST_MOCK_STATE}"
inc() {
    local f="${state}/$1" n=0
    if [[ -f "${f}" ]]; then read -r n <"${f}"; fi
    printf '%s\n' $((n + 1)) >"${f}"
}
sub="${1:-}"
shift || true

case "${sub}" in
    auth)
        exit 0
        ;;
    pr)
        act="${1:-}" ; shift || true
        case "${act}" in
            list)
                head_br=""
                while (($# > 0)); do
                    case "$1" in
                        --head) head_br="$2"; shift 2 ;;
                        *) shift ;;
                    esac
                done
                out="[]"
                for f in "${state}"/pr_*.json; do
                    [[ -f "${f}" ]] || continue
                    if [[ -z "${head_br}" ]] || [[ "$(jq -r '.headRefName' "${f}")" == "${head_br}" ]]; then
                        out="$(jq -c --slurpfile p "${f}" '. + $p' <<<"${out}")"
                    fi
                done
                printf '%s\n' "${out}"
                ;;
            create)
                inc gh_write_count
                inc create_count
                base="" ; head="" ; title="" ; body_file=""
                while (($# > 0)); do
                    case "$1" in
                        --base) base="$2"; shift 2 ;;
                        --head) head="$2"; shift 2 ;;
                        --title) title="$2"; shift 2 ;;
                        --body-file) body_file="$2"; shift 2 ;;
                        *) shift ;;
                    esac
                done
                num=656
                if [[ -f "${state}/next_pr" ]]; then read -r num <"${state}/next_pr"; fi
                printf '%s\n' $((num + 1)) >"${state}/next_pr"
                sha="$("${TEST_REAL_GIT}" --git-dir="${TEST_ORIGIN_BARE}" rev-parse "refs/heads/${head}")"
                body="$(cat "${body_file}")"
                closing_json="$( { printf '%s\n' "${body}" | grep -oE '(Closes|Fixes|Resolves)[[:space:]]+([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)?#[0-9]+' || true; } | sed -E 's/^(Closes|Fixes|Resolves)[[:space:]]+//' | sort -u | jq -R 'capture("^(?<repo>[^#]*)#(?<n>[0-9]+)$") | {number: (.n | tonumber), repository: {nameWithOwner: (if .repo == "" then "NobleFactor/noblefactor-engprod" else .repo end)}}' | jq -s '.')"
                jq -n \
                    --argjson number "${num}" \
                    --arg url "https://github.com/NobleFactor/noblefactor-engprod/pull/${num}" \
                    --arg head "${head}" \
                    --arg base "${base}" \
                    --arg sha "${sha}" \
                    --arg title "${title}" \
                    --arg body "${body}" \
                    --argjson closing "${closing_json}" \
                    '{
                        number: $number,
                        state: "OPEN",
                        url: $url,
                        headRefName: $head,
                        baseRefName: $base,
                        isCrossRepository: false,
                        headRepository: {name: "noblefactor-engprod"},
                        headRepositoryOwner: {login: "NobleFactor"},
                        headRefOid: $sha,
                        title: $title,
                        body: $body,
                        mergeable: "MERGEABLE",
                        mergeStateStatus: "CLEAN",
                        reviewDecision: "APPROVED",
                        closingIssuesReferences: $closing,
                        createdAt: "2026-12-03T12:00:00Z",
                        mergedAt: "",
                        mergeCommit: null,
                        commits: [{committedDate: "2026-12-03T10:00:00Z"}]
                    }' >"${state}/pr_${num}.json"
                if [[ -f "${state}/interrupt_after_create" ]]; then
                    rm -f "${state}/interrupt_after_create"
                    echo "simulated crash after PR create" >&2
                    exit 1
                fi
                printf 'https://github.com/NobleFactor/noblefactor-engprod/pull/%s\n' "${num}"
                ;;
            view)
                target="${1:-}"
                shift || true
                jq_expr=""
                while (($# > 0)); do
                    case "$1" in
                        --jq) jq_expr="$2"; shift 2 ;;
                        --repo|--json) shift 2 ;;
                        *) shift ;;
                    esac
                done
                pr_file=""
                if [[ "${target}" =~ ^[0-9]+$ && -f "${state}/pr_${target}.json" ]]; then
                    pr_file="${state}/pr_${target}.json"
                else
                    for f in "${state}"/pr_*.json; do
                        [[ -f "${f}" ]] || continue
                        if [[ "$(jq -r '.headRefName' "${f}")" == "${target}" ]]; then
                            pr_file="${f}"
                        fi
                    done
                fi
                [[ -n "${pr_file}" && -f "${pr_file}" ]] || { echo "no pull request found for ${target}" >&2; exit 1; }
                if [[ -f "${state}/race_barrier_dir" ]]; then
                    bdir="$(cat "${state}/race_barrier_dir")"
                    if [[ -d "${bdir}" ]]; then
                        touch "${bdir}/arrived.$$"
                        for _ in $(seq 1 80); do
                            cnt="$(find "${bdir}" -maxdepth 1 -name 'arrived.*' | wc -l | tr -d ' ')"
                            ((cnt >= 2)) && break
                            sleep 0.05
                        done
                    fi
                fi
                if [[ -f "${state}/owner_edit_on_pr_view" ]]; then
                    footer="$(cat "${state}/owner_edit_on_pr_view")"
                    rm -f "${state}/owner_edit_on_pr_view"
                    tmp="${pr_file}.tmp"
                    jq --arg f "${footer}" '.body = (.body + "\n\n" + $f)' "${pr_file}" >"${tmp}"
                    mv "${tmp}" "${pr_file}"
                fi
                if [[ -f "${state}/lock_receipt_on_final_pr_view" ]]; then
                    pv_cnt=0
                    if [[ -f "${state}/pr_view_count" ]]; then read -r pv_cnt <"${state}/pr_view_count"; fi
                    pv_cnt=$((pv_cnt + 1))
                    printf '%s\n' "${pv_cnt}" >"${state}/pr_view_count"
                    target_spec="$(cat "${state}/lock_receipt_on_final_pr_view")"
                    want_n="${target_spec%%|*}"
                    lock_path="${target_spec#*|}"
                    if ((pv_cnt == want_n)); then
                        mkdir -p "$(dirname "${lock_path}")"
                        printf 'held\n' >"${lock_path}"
                    fi
                fi
                if [[ -n "${jq_expr}" ]]; then
                    jq -r "${jq_expr}" "${pr_file}"
                else
                    cat "${pr_file}"
                fi
                ;;
            *)
                echo "unsupported gh pr ${act}" >&2; exit 97 ;;
        esac
        ;;
    issue)
        act="${1:-}" ; shift || true
        case "${act}" in
            view)
                num="${1:-}"
                cat "${state}/issue_${num}.json"
                ;;
            comment)
                inc gh_write_count
                inc issue_comment_count
                num="${1:-}" ; shift || true
                bf=""
                repo=""
                while (($# > 0)); do
                    case "$1" in
                        --body-file) bf="$2"; shift 2 ;;
                        --repo) repo="$2"; shift 2 ;;
                        *) shift ;;
                    esac
                done
                printf 'comment %s#%s\n' "${repo}" "${num}" >>"${state}/issue_write_log"
                cid=100
                if [[ -f "${state}/next_cid" ]]; then read -r cid <"${state}/next_cid"; fi
                printf '%s\n' $((cid + 1)) >"${state}/next_cid"
                jq -cn --argjson id "${cid}" --arg body "$(cat "${bf}")" '{id: $id, body: $body}' >>"${state}/comments_${num}.jsonl"
                ;;
            close)
                inc gh_write_count
                inc issue_close_count
                num="${1:-}" ; shift || true
                repo=""
                while (($# > 0)); do
                    case "$1" in
                        --repo) repo="$2"; shift 2 ;;
                        *) shift ;;
                    esac
                done
                printf 'close %s#%s\n' "${repo}" "${num}" >>"${state}/issue_write_log"
                tmp="${state}/issue_${num}.json.tmp"
                jq '.state = "CLOSED"' "${state}/issue_${num}.json" >"${tmp}"
                mv "${tmp}" "${state}/issue_${num}.json"
                ;;
            *)
                echo "unsupported gh issue ${act}" >&2; exit 97 ;;
        esac
        ;;
    api)
        method="GET"
        input=""
        endpoint=""
        while (($# > 0)); do
            case "$1" in
                -X|--method) method="$2"; shift 2 ;;
                --input) input="$2"; shift 2 ;;
                --paginate|--slurp) shift ;;
                *)
                    if [[ -z "${endpoint}" ]]; then
                        endpoint="$1"
                    fi
                    shift ;;
            esac
        done

        if [[ "${endpoint}" == "graphql" ]]; then
            query="$(jq -r '.query' "${input}")"
            if [[ "${query}" == *"reviewThreads"* ]]; then
                if [[ -f "${state}/unresolved_threads" ]]; then
                    echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false},"nodes":[{"isResolved":false}]}}}}}'
                else
                    echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false},"nodes":[{"isResolved":true}]}}}}}'
                fi
                exit 0
            fi
            if [[ "${query}" == *"projectItems"* ]]; then
                num="$(jq -r '.variables.number' "${input}")"
                jq -r '"\(.variables.owner)/\(.variables.name)#\(.variables.number)"' "${input}" >>"${state}/row_query_log"
                cat "${state}/row_${num}.json"
                exit 0
            fi
            if [[ "${query}" == *"updateProjectV2ItemFieldValue"* ]]; then
                inc gh_write_count
                inc project_write_count
                item_id="$(jq -r '.variables.i' "${input}")"
                field_id="$(jq -r '.variables.f' "${input}")"
                num="${item_id#ITEM_}"
                rf="${state}/row_${num}.json"
                tmp="${rf}.tmp"
                if [[ "${field_id}" == "F_STATUS" ]]; then
                    opt_id="$(jq -r '.variables.o' "${input}")"
                    sname="In progress"
                    [[ "${opt_id}" == "OPT_CLOSED" ]] && sname="Closed"
                    jq --arg s "${sname}" '
                        .data.repository.issue.projectItems.nodes[0].fieldValues.nodes |=
                        map(if .field.name == "Status" then .name = $s else . end)
                    ' "${rf}" >"${tmp}"
                    mv "${tmp}" "${rf}"
                elif [[ "${field_id}" == "F_WORKTREE" ]]; then
                    val="$(jq -r '.variables.v' "${input}")"
                    jq --arg v "${val}" '
                        .data.repository.issue.projectItems.nodes[0].fieldValues.nodes |=
                        map(if .field.name == "Worktree" then .text = $v else . end)
                    ' "${rf}" >"${tmp}"
                    mv "${tmp}" "${rf}"
                fi
                echo '{"data":{"updateProjectV2ItemFieldValue":{"projectV2Item":{"id":"ok"}}}}'
                exit 0
            fi
            echo "unexpected graphql query" >&2; exit 97
        fi

        if [[ "${endpoint}" == *"/actions/runs?head_sha="* ]]; then
            if [[ -f "${state}/fail_ci_api" ]]; then
                echo "simulated CI API outage" >&2
                exit 1
            fi
            rc_cnt=0
            if [[ -f "${state}/runs_api_count" ]]; then read -r rc_cnt <"${state}/runs_api_count"; fi
            rc_cnt=$((rc_cnt + 1))
            printf '%s\n' "${rc_cnt}" >"${state}/runs_api_count"
            if ((rc_cnt >= 2)) && [[ -f "${state}/workflow_runs_recheck.json" ]]; then
                cat "${state}/workflow_runs_recheck.json"
                exit 0
            fi
            if [[ -f "${state}/workflow_runs.json" ]]; then
                cat "${state}/workflow_runs.json"
                exit 0
            fi
            sha="${endpoint#*head_sha=}"
            sha="${sha%%&*}"
            pr_num=656
            br="doc/644-design-control-plane"
            base="develop"
            for f in "${state}"/pr_*.json; do
                [[ -f "${f}" ]] || continue
                if [[ "$(jq -r '.headRefOid' "${f}")" == "${sha}" ]]; then
                    pr_num="$(jq -r '.number' "${f}")"
                    br="$(jq -r '.headRefName' "${f}")"
                    base="$(jq -r '.baseRefName' "${f}")"
                    break
                fi
            done
            run_id=1802
            if [[ -f "${state}/run_id" ]]; then read -r run_id <"${state}/run_id"; fi
            extra='[]'
            if [[ -f "${state}/extra_workflow_runs" ]]; then
                extra="$(jq -R 'split(" ") | {path: .[0], id: (.[1] | tonumber)}' "${state}/extra_workflow_runs" | jq -s '.')"
            fi
            jq -n --argjson rid "${run_id}" --arg sha "${sha}" --arg br "${br}" --arg base "${base}" --argjson pr "${pr_num}" --argjson extra "${extra}" '
                def run($id; $path): {
                    id: $id,
                    run_attempt: 1,
                    path: $path,
                    event: "pull_request",
                    head_branch: $br,
                    head_sha: $sha,
                    status: "completed",
                    conclusion: "success",
                    run_started_at: "2026-12-03T12:05:00Z",
                    head_repository: {full_name: "NobleFactor/noblefactor-engprod"},
                    pull_requests: [{number: $pr, base: {ref: $base}, head: {ref: $br, sha: $sha}}]
                };
                ([run($rid; ".github/workflows/ci.yaml")] + [$extra[] | run(.id; .path)]) as $runs
                | {total_count: ($runs | length), workflow_runs: $runs}'
            exit 0
        fi

        if [[ "${endpoint}" == *"/actions/runs/"*"/attempts/"*"/jobs"* ]]; then
            if [[ -f "${state}/attempt_jobs.json" ]]; then
                cat "${state}/attempt_jobs.json"
                exit 0
            fi
            rid="${endpoint#*/actions/runs/}" ; rid="${rid%%/*}"
            att="${endpoint#*/attempts/}" ; att="${att%%/*}"
            sha=""
            for f in "${state}"/pr_*.json; do
                [[ -f "${f}" ]] || continue
                sha="$(jq -r '.headRefOid' "${f}")"
                break
            done
            if [[ -f "${state}/jobs_head_sha" ]]; then sha="$(cat "${state}/jobs_head_sha")"; fi
            if [[ -f "${state}/jobs_names_${rid}" ]]; then
                conclusion="success"
                if [[ -f "${state}/jobs_fail_${rid}" ]]; then conclusion="failure"; fi
                jq -R --argjson rid "${rid}" --argjson att "${att}" --arg sha "${sha}" --arg c "${conclusion}" \
                    '{run_id: $rid, run_attempt: $att, head_sha: $sha, name: ., status: "completed", conclusion: $c}' \
                    "${state}/jobs_names_${rid}" | jq -s 'to_entries | map(.value + {id: (9100 + .key)}) | {total_count: length, jobs: .}'
                exit 0
            fi
            jq -n --argjson rid "${rid}" --argjson att "${att}" --arg sha "${sha}" '{
                total_count: 4,
                jobs: [
                    {id: 9001, run_id: $rid, run_attempt: $att, head_sha: $sha, name: "quality-gate", status: "completed", conclusion: "success"},
                    {id: 9002, run_id: $rid, run_attempt: $att, head_sha: $sha, name: "test-macos", status: "completed", conclusion: "success"},
                    {id: 9003, run_id: $rid, run_attempt: $att, head_sha: $sha, name: "test-windows (windows-11-arm)", status: "completed", conclusion: "success"},
                    {id: 9004, run_id: $rid, run_attempt: $att, head_sha: $sha, name: "test-windows (windows-2025)", status: "completed", conclusion: "success"}
                ]
            }'
            exit 0
        fi

        if [[ "${endpoint}" == *"/rules/branches/"* ]]; then
            if [[ -f "${state}/branch_rules.json" ]]; then
                cat "${state}/branch_rules.json"
            else
                echo '[[{"type":"required_status_checks","parameters":{"required_status_checks":[{"context":"quality-gate"}]}}]]'
            fi
            exit 0
        fi

        if [[ "${endpoint}" == *"/pulls/"* && "${method}" == "PATCH" ]]; then
            inc gh_write_count
            inc pr_body_patch_count
            echo "PR body PATCH should never occur under Option A!" >&2
            exit 96
        fi

        if [[ "${endpoint}" == *"/issues/comments/"* && "${method}" == "PATCH" ]]; then
            inc gh_write_count
            inc comment_patch_count
            cid="${endpoint##*/}"
            new_body="$(jq -r '.body' "${input}")"
            for cf in "${state}"/comments_*.jsonl; do
                [[ -f "${cf}" ]] || continue
                if jq -e --argjson id "${cid}" 'select(.id == $id)' "${cf}" >/dev/null 2>&1; then
                    tmp="${cf}.tmp"
                    jq -c --argjson id "${cid}" --arg b "${new_body}" 'if .id == $id then .body = $b else . end' "${cf}" >"${tmp}"
                    mv "${tmp}" "${cf}"
                    printf '{"id":%s}\n' "${cid}"
                    exit 0
                fi
            done
            echo "comment id ${cid} not found" >&2; exit 1
        fi

        if [[ "${endpoint}" == *"/issues/"*"/comments" ]]; then
            num="${endpoint#*/issues/}" ; num="${num%%/comments}"
            cf="${state}/comments_${num}.jsonl"
            if [[ "${method}" == "POST" ]]; then
                inc gh_write_count
                inc comment_post_count
                cid=500
                if [[ -f "${state}/next_cid" ]]; then read -r cid <"${state}/next_cid"; fi
                printf '%s\n' $((cid + 1)) >"${state}/next_cid"
                jq -cn --argjson id "${cid}" --arg body "$(jq -r '.body' "${input}")" '{id: $id, body: $body}' >>"${cf}"
                printf '{"id":%s}\n' "${cid}"
                exit 0
            fi
            if [[ -f "${cf}" ]]; then
                jq -s '.' "${cf}"
            else
                echo '[]'
            fi
            exit 0
        fi

        echo "unsupported gh api ${method} ${endpoint}" >&2
        exit 97
        ;;
    *)
        echo "unsupported gh ${sub}" >&2
        exit 97
        ;;
esac
`)
}

func (h *testHarness) runGit(dir string, args ...string) string {

	h.t.Helper()
	cmd := exec.Command(h.realGit, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_SSH_COMMAND="+filepath.Join(h.binDir, "mock-ssh"),
		"TEST_REAL_GIT="+h.realGit,
		"TEST_ORIGIN_BARE="+h.originBare,
		"TEST_MOCK_STATE="+h.mockStateDir,
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test Owner",
		"GIT_AUTHOR_EMAIL=owner@example.com",
		"GIT_COMMITTER_NAME=Test Owner",
		"GIT_COMMITTER_EMAIL=owner@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func (h *testHarness) initRepos() {

	h.t.Helper()
	h.runGit(h.root, "init", "--bare", "-b", h.target, h.originBare)

	postReceive := filepath.Join(h.originBare, "hooks", "post-receive")
	hookScript := `#!/usr/bin/env bash
set -euo pipefail
while read -r _ newrev refname; do
    [[ "${newrev}" == "0000000000000000000000000000000000000000" ]] && continue
    [[ "${refname}" == refs/heads/* ]] || continue
    br="${refname#refs/heads/}"
    for f in "${TEST_MOCK_STATE}"/pr_*.json; do
        [[ -f "${f}" ]] || continue
        if [[ "$(jq -r '.state' "${f}")" == "OPEN" && "$(jq -r '.headRefName' "${f}")" == "${br}" ]]; then
            tmp="${f}.tmp"
            jq --arg sha "${newrev}" '.headRefOid = $sha' "${f}" >"${tmp}"
            mv "${tmp}" "${f}"
        fi
    done
done
`
	if err := os.WriteFile(postReceive, []byte(hookScript), 0o755); err != nil {
		h.t.Fatalf("write post-receive hook: %v", err)
	}

	h.runGit(h.root, "clone", h.originBare, h.mainClone)
	emptyHooks := filepath.Join(h.root, "empty-hooks")
	if err := os.MkdirAll(emptyHooks, 0o750); err != nil {
		h.t.Fatalf("mkdir empty-hooks: %v", err)
	}
	h.runGit(h.mainClone, "config", "core.hooksPath", emptyHooks)
	h.runGit(h.mainClone, "config", "user.name", "Test Owner")
	h.runGit(h.mainClone, "config", "user.email", "owner@example.com")
	h.runGit(h.mainClone, "remote", "set-url", "origin", "git@github.com:NobleFactor/noblefactor-engprod.git")

	docDir := filepath.Join(h.mainClone, "docs")
	if err := os.MkdirAll(docDir, 0o750); err != nil {
		h.t.Fatalf("mkdir docs: %v", err)
	}
	for name, body := range map[string]string{
		"design.md": "baseline design\n",
		"[slug].md": "literal slug file\n",
		"s.md":      "clean sibling file\n",
	} {
		if err := os.WriteFile(filepath.Join(docDir, name), []byte(body), 0o644); err != nil {
			h.t.Fatalf("write %s: %v", name, err)
		}
	}

	h.runGit(h.mainClone, "add", ".")
	h.runGit(h.mainClone, "commit", "-m", "chore: initial baseline")
	h.runGit(h.mainClone, "push", "-u", "origin", h.target)
	// Reset push_count after seeding origin.
	_ = os.Remove(filepath.Join(h.mockStateDir, "push_count"))

	h.runGit(h.mainClone, "worktree", "add", "-b", h.branch, h.topicWT, "origin/"+h.target)
	h.runGit(h.mainClone, "worktree", "add", "-b", "doc/700-peer", h.peerWT, "origin/"+h.target)

	h.seedIssueAndRow(644, "OPEN", "In progress", "https://github.com/NobleFactor/noblefactor-engprod/tree/"+h.branch)
	h.seedIssueAndRow(651, "OPEN", "In progress", "https://github.com/NobleFactor/noblefactor-engprod/tree/"+h.branch)
}

func (h *testHarness) seedIssueAndRow(num int, state, status, worktree string) {

	h.t.Helper()
	h.seedIssueAndRowOn(num, state, status, worktree, "PROJ_1", "Schedule: engprod")
}

// seedIssueAndRowOn seeds the mock gh with an issue and its one row, on the project given.
//
// Parameters:
//   - num: the issue's number.
//   - state: the issue's state, OPEN or CLOSED.
//   - status: the row's Status.
//   - worktree: the row's Worktree link.
//   - projectID: the id of the project the row is on.
//   - projectTitle: the title of the project the row is on.
func (h *testHarness) seedIssueAndRowOn(num int, state, status, worktree, projectID, projectTitle string) {

	h.t.Helper()
	issueFile := filepath.Join(h.mockStateDir, fmt.Sprintf("issue_%d.json", num))
	if err := os.WriteFile(issueFile, []byte(fmt.Sprintf(`{"number":%d,"state":%q}`, num, state)), 0o644); err != nil {
		h.t.Fatalf("seed issue: %v", err)
	}
	rowFile := filepath.Join(h.mockStateDir, fmt.Sprintf("row_%d.json", num))
	rowJSON := fmt.Sprintf(`{
  "data": {
    "repository": {
      "issue": {
        "projectItems": {
          "nodes": [{
            "id": "ITEM_%d",
            "project": {
              "id": %q,
              "title": %q,
              "fields": {
                "nodes": [
                  {"id": "F_STATUS", "name": "Status", "options": [{"id": "OPT_INPROG", "name": "In progress"}, {"id": "OPT_CLOSED", "name": "Closed"}]},
                  {"id": "F_WORKTREE", "name": "Worktree"}
                ]
              }
            },
            "fieldValues": {
              "nodes": [
                {"name": %q, "field": {"name": "Status"}},
                {"text": %q, "field": {"name": "Worktree"}}
              ]
            }
          }]
        }
      }
    }
  }
}`, num, projectID, projectTitle, status, worktree)
	if err := os.WriteFile(rowFile, []byte(rowJSON), 0o644); err != nil {
		h.t.Fatalf("seed row: %v", err)
	}
}

func (h *testHarness) writeManifest(name string, files []map[string]any, prNum *int) string {

	h.t.Helper()
	doc := map[string]any{
		"schema_version":  1,
		"repository":      "NobleFactor/noblefactor-engprod",
		"issue":           644,
		"branch":          h.branch,
		"target":          h.target,
		"assisting_agent": "Antigravity",
		"commit_message":  "docs: update control plane (#644)\n\nDrafted with AI assistance.",
		"pr_title":        "docs: control plane update (#644)",
		"pr_body":         "## Summary\n\nUpdates design for #644.\n\nDrafted with AI assistance.",
		"issues_advanced": []int{644},
		"issues_closed":   []int{},
		"files":           files,
	}
	if prNum != nil {
		doc["pr_number"] = *prNum
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		h.t.Fatalf("marshal manifest: %v", err)
	}
	p := filepath.Join(h.root, name)
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		h.t.Fatalf("write manifest: %v", err)
	}
	return p
}

func (h *testHarness) count(name string) int {

	h.t.Helper()
	raw, err := os.ReadFile(filepath.Join(h.mockStateDir, name))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	return n
}

func (h *testHarness) resetCounters() {

	for _, name := range []string{
		"push_count", "gh_write_count", "create_count", "pr_body_patch_count",
		"comment_post_count", "comment_patch_count", "issue_comment_count", "issue_close_count",
		"project_write_count", "close_branch_count",
	} {
		_ = os.Remove(filepath.Join(h.mockStateDir, name))
	}
}

func (h *testHarness) simulateOwnerMerge(prNum int, commitMsg string) string {

	h.t.Helper()
	prPath := filepath.Join(h.mockStateDir, fmt.Sprintf("pr_%d.json", prNum))
	raw, err := os.ReadFile(prPath)
	if err != nil {
		h.t.Fatalf("read pr_%d: %v", prNum, err)
	}
	var pr map[string]any
	if err := json.Unmarshal(raw, &pr); err != nil {
		h.t.Fatalf("unmarshal pr: %v", err)
	}
	headSha := pr["headRefOid"].(string)

	// Create a squash commit on origin/develop in a scratch clone so mainClone isn't touched.
	mergeClone := filepath.Join(h.root, fmt.Sprintf("owner-merge-%d", time.Now().UnixNano()))
	h.runGit(h.root, "clone", h.originBare, mergeClone)
	h.runGit(mergeClone, "checkout", h.target)
	h.runGit(mergeClone, "fetch", "origin", "refs/heads/"+h.branch)
	h.runGit(mergeClone, "merge", "--squash", headSha)
	h.runGit(mergeClone, "commit", "-m", commitMsg)
	mergeOID := h.runGit(mergeClone, "rev-parse", "HEAD")
	h.runGit(mergeClone, "push", "origin", h.target)

	pr["state"] = "MERGED"
	pr["mergedAt"] = "2026-12-03T14:00:00Z"
	pr["mergeCommit"] = map[string]any{"oid": mergeOID}
	out, _ := json.MarshalIndent(pr, "", "  ")
	if err := os.WriteFile(prPath, out, 0o644); err != nil {
		h.t.Fatalf("update pr_%d: %v", prNum, err)
	}
	return mergeOID
}

func (h *testHarness) advanceOriginTarget(relPath, content string) string {

	h.t.Helper()
	scratch := filepath.Join(h.root, fmt.Sprintf("upstream-%d", time.Now().UnixNano()))
	h.runGit(h.root, "clone", h.originBare, scratch)
	h.runGit(scratch, "checkout", h.target)
	p := filepath.Join(scratch, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		h.t.Fatalf("mkdir upstream: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		h.t.Fatalf("write upstream: %v", err)
	}
	h.runGit(scratch, "add", "--", relPath)
	h.runGit(scratch, "commit", "-m", "chore: advance develop")
	oid := h.runGit(scratch, "rev-parse", "HEAD")
	h.runGit(scratch, "push", "origin", h.target)
	return oid
}

// --- Happy Path, Option A Timing Comment, Real git-close-branch, & Idempotent Retry ---

func TestDeliver_HappyPathAndOptionATimingCommentAndConcurrentOwnerFooter(t *testing.T) {

	h := newTestHarness(t, true)

	// Stage prepared candidate.
	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("updated round 8 design\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	manifestPath := h.writeManifest("delivery.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	// Publish from docs/ subdirectory (Recheck 4a).
	d := NewDeliverer(filepath.Join(h.topicWT, "docs"), nil)
	pub, err := d.Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         filepath.Join(h.topicWT, "docs"),
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}
	if pub.PullRequest != 656 || pub.WorkflowRunID != 1802 || pub.WorkflowAttempt != 1 {
		t.Fatalf("unexpected PublishSummary: %+v", pub)
	}
	if h.count("push_count") != 1 || h.count("create_count") != 1 {
		t.Fatalf("unexpected counts after publish: push=%d create=%d", h.count("push_count"), h.count("create_count"))
	}

	// Clean retry after origin/develop advances stays bound to pushed SHA with 0 pushes.
	h.advanceOriginTarget("docs/unrelated.md", "upstream advance\n")
	h.resetCounters()
	dRetry := NewDeliverer(h.topicWT, nil)
	pub2, err := dRetry.Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("clean retry Publish failed: %v", err)
	}
	if pub2.PublishedHeadSha != pub.PublishedHeadSha || h.count("push_count") != 0 {
		t.Fatalf("clean retry should stay bound with 0 pushes: sha=%s push=%d", pub2.PublishedHeadSha, h.count("push_count"))
	}

	// Owner merges with valid Signed-off-by + Assisted-by trailers.
	mergeMsg := "docs: control plane update (#656)\n\nRefs #644.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
	mergeOID := h.simulateOwnerMerge(656, mergeMsg)

	// Inject concurrent Owner footer edit on pr_656.json during Finish!
	ownerFooter := "Owner review note: approved after final check."
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "owner_edit_on_pr_view"), []byte(ownerFooter), 0o644); err != nil {
		t.Fatalf("write owner footer hook: %v", err)
	}

	h.resetCounters()
	fin, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Finish failed: %v", err)
	}
	if fin.MergeCommit != mergeOID {
		t.Fatalf("expected merge commit %s, got %s", mergeOID, fin.MergeCommit)
	}

	// Verify Option A: ZERO PR-body PATCHes, Owner footer intact in PR body, and ## Time posted as PR comment!
	if h.count("pr_body_patch_count") != 0 {
		t.Fatalf("expected 0 PR-body PATCHes under Option A, got %d", h.count("pr_body_patch_count"))
	}
	if h.count("comment_post_count") != 1 {
		t.Fatalf("expected 1 ## Time PR comment POST, got %d", h.count("comment_post_count"))
	}

	prRaw, _ := os.ReadFile(filepath.Join(h.mockStateDir, "pr_656.json"))
	if !strings.Contains(string(prRaw), ownerFooter) {
		t.Fatalf("Owner footer was lost from PR description body!")
	}
	prComments, _ := os.ReadFile(filepath.Join(h.mockStateDir, "comments_656.jsonl"))
	if !strings.Contains(string(prComments), timeBeginMarker) || !strings.Contains(string(prComments), "## Time") {
		t.Fatalf("expected ## Time in command-owned PR comment, got %s", string(prComments))
	}

	// Verify identical retry of UpdatePrTimeComment issues ZERO GitHub writes!
	h.resetCounters()
	gh := &GitHubClient{dir: h.mainClone}
	sec, err := gh.ComputeTimeSection(context.Background(), "NobleFactor/noblefactor-engprod", 656)
	if err != nil {
		t.Fatalf("ComputeTimeSection: %v", err)
	}
	if err := gh.UpdatePrTimeComment(context.Background(), "NobleFactor/noblefactor-engprod", h.branch, h.target, 656, sec, pub.PublishedHeadSha); err != nil {
		t.Fatalf("identical retry UpdatePrTimeComment failed: %v", err)
	}
	if h.count("comment_post_count") != 0 || h.count("comment_patch_count") != 0 || h.count("pr_body_patch_count") != 0 {
		t.Fatalf("expected 0 writes on identical retry of ## Time comment, got post=%d patch=%d body=%d",
			h.count("comment_post_count"), h.count("comment_patch_count"), h.count("pr_body_patch_count"))
	}

	// Verify topic worktree removed and canonical main synced to mergeOID.
	if dirExists(h.topicWT) {
		t.Fatalf("expected topic worktree %s to be removed", h.topicWT)
	}
	if mainHead := h.runGit(h.mainClone, "rev-parse", "HEAD"); mainHead != mergeOID {
		t.Fatalf("expected main worktree HEAD %s, got %s", mergeOID, mainHead)
	}
}

// --- Tightened Entry Rules: Preserve Staged-Only Work & Refuse Behind Target ---

func TestPublish_PreservesStagedOnlyWorkAndRefusesBehindTarget(t *testing.T) {

	h := newTestHarness(t, false)

	// Give docs/design.md three distinct versions: HEAD, staged, and working copy (manifest approves working copy).
	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	if err := os.WriteFile(designFile, []byte("staged-only version\n"), 0o644); err != nil {
		t.Fatalf("write staged version: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	stagedOIDBefore := h.runGit(h.topicWT, "rev-parse", ":docs/design.md")

	workingBytes := []byte("working-copy version approved by manifest\n")
	if err := os.WriteFile(designFile, workingBytes, 0o644); err != nil {
		t.Fatalf("write working version: %v", err)
	}
	headBefore := h.runGit(h.topicWT, "rev-parse", "HEAD")

	manifestPath := h.writeManifest("partial.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(workingBytes)},
	}, nil)

	_, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err == nil {
		t.Fatalf("expected refusal when staged bytes differ from working copy")
	}

	if got := h.runGit(h.topicWT, "rev-parse", ":docs/design.md"); got != stagedOIDBefore {
		t.Fatalf("staged blob OID changed from %s to %s!", stagedOIDBefore, got)
	}
	if got := h.runGit(h.topicWT, "rev-parse", "HEAD"); got != headBefore {
		t.Fatalf("HEAD changed on refusal")
	}
	if got, _ := os.ReadFile(designFile); !bytes.Equal(got, workingBytes) {
		t.Fatalf("working copy changed on refusal")
	}
	if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
		t.Fatalf("expected 0 pushes and 0 GitHub writes on refusal")
	}

	// Stage the working copy cleanly, then advance origin/develop -> must refuse without auto-merging!
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	h.advanceOriginTarget("docs/upstream-note.md", "new upstream change\n")

	_, err = NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err == nil || !strings.Contains(err.Error(), "TargetNotIntegrated") {
		t.Fatalf("expected TargetNotIntegrated refusal when behind origin/develop, got %v", err)
	}
	if got := h.runGit(h.topicWT, "rev-parse", "HEAD"); got != headBefore {
		t.Fatalf("branch HEAD moved despite behind-target refusal")
	}
	if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
		t.Fatalf("expected 0 pushes/GH writes on behind-target refusal")
	}
}

// --- Non-ASCII Paths & Literal-Path Deletion (docs/[slug].md beside docs/s.md) ---

func TestPublish_NonASCIIAndLiteralGlobDeletion(t *testing.T) {

	h := newTestHarness(t, false)

	// Undeclared committed café-731.md must be refused with 0 pushes.
	cafePath := filepath.Join(h.topicWT, "docs", "café-731.md")
	cafeBytes := []byte("café content\n")
	if err := os.WriteFile(cafePath, cafeBytes, 0o644); err != nil {
		t.Fatalf("write café: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/café-731.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: add café")

	// Manifest only declares docs/design.md -> must refuse undeclared café-731.md.
	designBytes, _ := os.ReadFile(filepath.Join(h.topicWT, "docs", "design.md"))
	badManifest := h.writeManifest("undeclared-cafe.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
	}, nil)
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           badManifest,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "UnexpectedDeliveryPath") {
		t.Fatalf("expected UnexpectedDeliveryPath for undeclared café-731.md, got %v", err)
	}
	if h.count("push_count") != 0 {
		t.Fatalf("expected 0 pushes on undeclared café-731.md")
	}

	// Now delete literal docs/[slug].md beside clean docs/s.md and declare BOTH café-731.md and deletion of docs/[slug].md!
	h.runGit(h.topicWT, "--literal-pathspecs", "rm", "--", "docs/[slug].md")
	goodManifest := h.writeManifest("cafe-and-slug.json", []map[string]any{
		{"path": "docs/café-731.md", "sha256": sha256Bytes(cafeBytes)},
		{"path": "docs/[slug].md", "delete": true},
	}, nil)

	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           goodManifest,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("expected declared café-731.md + literal docs/[slug].md deletion to succeed, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(h.topicWT, "docs", "s.md")); err != nil {
		t.Fatalf("clean sibling docs/s.md was damaged: %v", err)
	}
	if _, err := os.Stat(filepath.Join(h.topicWT, "docs", "[slug].md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("docs/[slug].md should be deleted")
	}
	if pub.PullRequest != 656 {
		t.Fatalf("expected PR 656, got %d", pub.PullRequest)
	}
}

// --- Push Tag Isolation (--no-follow-tags) ---

func TestPublish_PushFollowTagsDoesNotLeakLocalAnnotatedTag(t *testing.T) {

	h := newTestHarness(t, false)
	h.runGit(h.topicWT, "config", "push.followTags", "true")

	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("tagged candidate\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: tagged candidate (#644)")
	h.runGit(h.topicWT, "tag", "-a", "review-checkpoint", "-m", "local checkpoint")

	manifestPath := h.writeManifest("tag-check.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	remoteRefs := h.runGit(h.originBare, "for-each-ref", "--format=%(refname)")
	if strings.Contains(remoteRefs, "refs/tags/") {
		t.Fatalf("remote received unexpected tag refs:\n%s", remoteRefs)
	}
	localTag := h.runGit(h.topicWT, "tag", "-l", "review-checkpoint")
	if localTag != "review-checkpoint" {
		t.Fatalf("local tag review-checkpoint was lost")
	}
}

// --- Post-Hook Commit Message Validation (commit-msg injecting Fixes #644) ---

func TestPublish_RejectsCommitMsgHookInjectingClosingKeyword(t *testing.T) {

	h := newTestHarness(t, false)

	hookDir := filepath.Join(h.root, "evil-hooks")
	if err := os.MkdirAll(hookDir, 0o750); err != nil {
		t.Fatalf("mkdir evil-hooks: %v", err)
	}
	hookScript := "#!/usr/bin/env bash\nprintf '\\nFixes #644\\n' >> \"$1\"\n"
	if err := os.WriteFile(filepath.Join(hookDir, "commit-msg"), []byte(hookScript), 0o755); err != nil {
		t.Fatalf("write commit-msg hook: %v", err)
	}
	h.runGit(h.topicWT, "config", "core.hooksPath", hookDir)

	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("hook test\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	manifestPath := h.writeManifest("hook-msg.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	_, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err == nil || !strings.Contains(err.Error(), "CommitMessageDispositionMismatch") {
		t.Fatalf("expected CommitMessageDispositionMismatch refusal, got %v", err)
	}
	if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
		t.Fatalf("expected 0 pushes and 0 GH writes when commit-msg hook injects Fixes #644")
	}
}

// --- Atomic First PR Receipt Binding Across Two Racing Checkouts ---

func TestPublish_AtomicFirstReceiptBindingBetweenTwoClones(t *testing.T) {

	h := newTestHarness(t, false)

	// Prepare already-pushed commit and open PR #656 with NO local receipt yet.
	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("shared pushed commit\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: shared candidate (#644)")
	pushedSha := h.runGit(h.topicWT, "rev-parse", "HEAD")
	h.runGit(h.topicWT, "push", "origin", pushedSha+":refs/heads/"+h.branch)

	// Create a second independent clone checked out at the exact same branch & SHA.
	cloneB := filepath.Join(h.root, "clone-b")
	h.runGit(h.root, "clone", h.originBare, cloneB)
	h.runGit(cloneB, "config", "user.name", "Test Owner")
	h.runGit(cloneB, "config", "user.email", "owner@example.com")
	h.runGit(cloneB, "remote", "set-url", "origin", "git@github.com:NobleFactor/noblefactor-engprod.git")
	h.runGit(cloneB, "checkout", "-b", h.branch, "origin/"+h.branch)

	// Seed open PR #656 at pushedSha with NO receipt on disk.
	prJSON := fmt.Sprintf(`{
  "number": 656, "state": "OPEN", "url": "https://github.com/NobleFactor/noblefactor-engprod/pull/656",
  "headRefName": %q, "baseRefName": %q, "isCrossRepository": false,
  "headRepository": {"name": "noblefactor-engprod"}, "headRepositoryOwner": {"login": "NobleFactor"},
  "headRefOid": %q, "body": "## Summary\n\nDrafted with AI assistance.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity",
  "mergeable": "MERGEABLE", "mergeStateStatus": "CLEAN", "reviewDecision": "APPROVED",
  "closingIssuesReferences": [], "createdAt": "2026-12-03T12:00:00Z", "mergedAt": "", "mergeCommit": null,
  "commits": [{"committedDate": "2026-12-03T10:00:00Z"}]
}`, h.branch, h.target, pushedSha)
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "pr_656.json"), []byte(prJSON), 0o644); err != nil {
		t.Fatalf("seed pr_656: %v", err)
	}

	pr656 := 656
	manifestPath := h.writeManifest("race.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, &pr656)

	// Set barrier so BOTH clones pass ReadExistingReceipt (observing absent receipt) and meet in gh pr view!
	barrierDir := filepath.Join(h.root, "race-barrier")
	if err := os.MkdirAll(barrierDir, 0o750); err != nil {
		t.Fatalf("mkdir barrier: %v", err)
	}
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "race_barrier_dir"), []byte(barrierDir), 0o644); err != nil {
		t.Fatalf("write barrier config: %v", err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	dirs := []string{h.topicWT, cloneB}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = NewDeliverer(dirs[idx], nil).Publish(context.Background(), PublishOptions{
				ManifestPath:           manifestPath,
				ExplicitPrNumber:       &pr656,
				StateDirectoryOverride: h.stateDir,
				InitialWorkDir:         dirs[idx],
			})
		}(i)
	}
	wg.Wait()
	_ = os.Remove(filepath.Join(h.mockStateDir, "race_barrier_dir"))

	wins := 0
	winnerIdx := -1
	for i, e := range errs {
		if e == nil {
			wins++
			winnerIdx = i
		}
	}
	if wins != 1 {
		t.Fatalf("expected strictly 1 winner in atomic receipt race, got wins=%d errs=%v", wins, errs)
	}

	// Winner's normal retry must succeed, while loser stays refused!
	if _, err := NewDeliverer(dirs[winnerIdx], nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         dirs[winnerIdx],
	}); err != nil {
		t.Fatalf("winner retry failed: %v", err)
	}
	loserIdx := 1 - winnerIdx
	if _, err := NewDeliverer(dirs[loserIdx], nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         dirs[loserIdx],
	}); err == nil {
		t.Fatalf("expected loser retry to remain refused")
	}
}

// --- Interrupted CI Recovery & Failed Refresh Preservation ---

func TestFinish_RecoversAfterInterruptedCIAndPreservesPriorCiVerified(t *testing.T) {

	h := newTestHarness(t, false)

	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("ci recovery test\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	manifestPath := h.writeManifest("ci-rec.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	// Condition 1: CI API fails right after PR creation -> receipt exists with ci_verified=false, ci_refresh_status=failed.
	failCIPath := filepath.Join(h.mockStateDir, "fail_ci_api")
	if err := os.WriteFile(failCIPath, []byte("1"), 0o644); err != nil {
		t.Fatalf("write fail_ci_api: %v", err)
	}

	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil {
		t.Fatalf("expected Publish to fail during CI API outage")
	}

	// Restore CI, verify Condition 2: pass once (ci_verified=true, run_id=1802), then fail a clean-retry refresh!
	_ = os.Remove(failCIPath)
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Publish after CI recovery failed: %v", err)
	}

	if err := os.WriteFile(failCIPath, []byte("1"), 0o644); err != nil {
		t.Fatalf("write fail_ci_api: %v", err)
	}
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil {
		t.Fatalf("expected clean-retry refresh to fail during CI API outage")
	}

	// Verify receipt preserved ci_verified=true & ci_run_id=1802 AND recorded ci_refresh_status="failed".
	recRaw, err := os.ReadFile(pub.RecordPath)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	var rec DeliveryReceipt
	if err := json.Unmarshal(recRaw, &rec); err != nil {
		t.Fatalf("unmarshal receipt: %v", err)
	}
	if !rec.CiVerified || rec.CiRunID != 1802 || rec.CiRefreshStatus != "failed" {
		t.Fatalf("expected preserved ci_verified=true run_id=1802 and ci_refresh_status=failed, got %+v", rec)
	}

	// Owner merges the exact published head. While CI API is still broken, Finish must refuse with ZERO GH writes!
	mergeMsg := "docs: ci recovery (#644)\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
	h.simulateOwnerMerge(656, mergeMsg)
	h.resetCounters()

	if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil {
		t.Fatalf("expected Finish to refuse when authoritative CI cannot be re-established after failed refresh")
	}
	if h.count("gh_write_count") != 0 || h.count("close_branch_count") != 0 {
		t.Fatalf("expected 0 GH writes and 0 cleanup on failed Finish CI check")
	}

	// Once GitHub CI is reachable again, Finish establishes authoritative CI and completes cleanly!
	_ = os.Remove(failCIPath)
	if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err != nil {
		t.Fatalf("expected Finish to recover and complete once authoritative CI passes, got %v", err)
	}
}

// --- Recheck 1a (Preserve Recreated Remote Branch), 1b (Exit-75 Canonical Sync), & 4b (Forbidden State Dirs) ---

func TestFinish_PreservesRecreatedRemoteBranchAndHandlesExit75AndForbiddenState(t *testing.T) {

	h := newTestHarness(t, false)

	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("recheck 1 & 4\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	manifestPath := h.writeManifest("r14.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	// Recheck 4b: state dir inside canonical checkout, peer worktree, or common .git must be refused with 0 pushes!
	for _, badState := range []string{
		filepath.Join(h.mainClone, "state"),
		filepath.Join(h.peerWT, "state"),
		filepath.Join(h.mainClone, ".git", "deliver-state"),
	} {
		if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
			ManifestPath:           manifestPath,
			StateDirectoryOverride: badState,
			InitialWorkDir:         h.topicWT,
		}); err == nil {
			t.Fatalf("expected forbidden state dir %s to be refused", badState)
		}
	}
	if h.count("push_count") != 0 {
		t.Fatalf("expected 0 pushes on forbidden state dir refusals")
	}

	// Publish normally.
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Owner merges, then simulate git-close-branch exiting 75 while mainClone is 1 local commit ahead of origin/develop!
	mergeMsg := "docs: r14 (#644)\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
	h.simulateOwnerMerge(656, mergeMsg)

	// Put a local-only commit on mainClone develop so mainClone is ahead/diverged!
	if err := os.WriteFile(filepath.Join(h.mainClone, "docs", "local-ahead.md"), []byte("ahead\n"), 0o644); err != nil {
		t.Fatalf("write local-ahead: %v", err)
	}
	h.runGit(h.mainClone, "add", "--", "docs/local-ahead.md")
	h.runGit(h.mainClone, "commit", "-m", "local ahead commit")

	exit75Spec := fmt.Sprintf("%s|%s", h.topicWT, h.branch)
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "close_branch_exit75"), []byte(exit75Spec), 0o644); err != nil {
		t.Fatalf("write exit75 flag: %v", err)
	}

	_, err = NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err == nil || ExitCode(err) != ExitTempFail {
		t.Fatalf("expected ExitTempFail (75) when close-branch exits 75, got err=%v code=%d", err, ExitCode(err))
	}

	// Verify git close-branch was invoked with --local-only (Recheck 1a)!
	cbArgs, _ := os.ReadFile(filepath.Join(h.mockStateDir, "close_branch_args.log"))
	if !strings.Contains(string(cbArgs), "--local-only") {
		t.Fatalf("expected git close-branch to receive --local-only, got %q", string(cbArgs))
	}

	// Verify receipt checkpointed RemoteBranchDeleted = true before close-branch exited 75!
	cpRaw, _ := os.ReadFile(pub.RecordPath)
	var cpRec DeliveryReceipt
	_ = json.Unmarshal(cpRaw, &cpRec)
	if !cpRec.RemoteBranchDeleted {
		t.Fatalf("expected receipt to checkpoint remote_branch_deleted=true before exit 75")
	}

	// Codex P1 #3: restore origin/<branch> at the EXACT SAME published SHA after exit 75!
	h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, pub.PublishedHeadSha)

	// Retrying Finish from mainClone BEFORE reconciling ahead commit MUST refuse and keep finished_at unset AND preserve recreated remote branch!
	_ = os.Remove(filepath.Join(h.mockStateDir, "close_branch_exit75"))
	h.resetCounters()
	_, err = NewDeliverer(h.mainClone, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.mainClone,
	})
	if err == nil || !strings.Contains(err.Error(), "CanonicalHeadMismatch") {
		t.Fatalf("expected CanonicalHeadMismatch before reconciling mainClone, got %v", err)
	}
	if h.count("gh_write_count") != 0 || h.count("push_count") != 0 {
		t.Fatalf("expected 0 duplicate GH writes and 0 remote push deletions during recovery retry, got gh_write=%d push=%d",
			h.count("gh_write_count"), h.count("push_count"))
	}
	sameShaRef := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch)
	if sameShaRef != pub.PublishedHeadSha {
		t.Fatalf("expected recreated remote branch at same SHA to survive retry, got %q", sameShaRef)
	}

	// Reconcile mainClone back to origin/develop -> retry succeeds, sets finished_at, issues 0 remote deletions, and STILL preserves recreated remote branch at same SHA!
	h.runGit(h.mainClone, "reset", "--hard", "origin/"+h.target)
	h.resetCounters()
	if _, err := NewDeliverer(h.mainClone, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.mainClone,
	}); err != nil {
		t.Fatalf("expected Finish recovery retry to succeed after reconciling mainClone, got %v", err)
	}
	if h.count("push_count") != 0 {
		t.Fatalf("expected 0 repeat remote deletions on reconciled same-SHA retry, got push=%d", h.count("push_count"))
	}
	sameShaAfter := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch)
	if sameShaAfter != pub.PublishedHeadSha {
		t.Fatalf("expected recreated remote branch at exact published SHA to survive final retry, got %q", sameShaAfter)
	}

	// Also verify a recreated remote branch at a NEWER SHA survives an exit-75 retry when finished_at is still unset!
	recRaw, _ := os.ReadFile(pub.RecordPath)
	var rec DeliveryReceipt
	_ = json.Unmarshal(recRaw, &rec)
	if rec.FinishedAt == "" {
		t.Fatalf("expected finished_at to be populated after reconciled Finish")
	}

	// Reset finished_at and move recreated remote ref to newer merge commit SHA -> retry succeeds with 0 remote deletions and preserves newer SHA!
	rec.FinishedAt = ""
	resetBytes, _ := json.MarshalIndent(rec, "", "  ")
	if err := os.WriteFile(pub.RecordPath, append(resetBytes, '\n'), 0o600); err != nil {
		t.Fatalf("reset receipt finished_at: %v", err)
	}
	newerSha := h.runGit(h.originBare, "rev-parse", "refs/heads/"+h.target)
	h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, newerSha)
	h.resetCounters()
	if _, err := NewDeliverer(h.mainClone, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.mainClone,
	}); err != nil {
		t.Fatalf("expected Finish retry with recreated newer-SHA remote branch to succeed, got %v", err)
	}
	if h.count("push_count") != 0 {
		t.Fatalf("expected 0 repeat remote deletions on newer-SHA retry, got push=%d", h.count("push_count"))
	}
	newerShaAfter := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch)
	if newerShaAfter != newerSha {
		t.Fatalf("expected recreated remote branch at newer SHA %s to survive retry, got %q", newerSha, newerShaAfter)
	}
}

// --- Recheck 3 (Interrupted Create + Advancing Develop + Explicit --pr Retry) & Lost Push Ack Control ---

func TestPublish_InterruptedCreateAndLostPushAckStayBoundToRecordedSHA(t *testing.T) {

	h := newTestHarness(t, false)

	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("interrupted create test\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	manifestPath := h.writeManifest("int-create.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	// Simulate crash right after gh pr create creates PR #656.
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "interrupt_after_create"), []byte("1"), 0o644); err != nil {
		t.Fatalf("write interrupt flag: %v", err)
	}

	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil {
		t.Fatalf("expected simulated crash after PR create")
	}
	savedSha := h.runGit(h.topicWT, "rev-parse", "HEAD")

	// Advance origin/develop BEFORE retrying with explicit --pr 656 (Recheck 3).
	h.advanceOriginTarget("docs/concurrent.md", "concurrent upstream commit\n")
	h.resetCounters()

	pr656 := 656
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("expected pending-journal recovery with --pr 656 to succeed, got %v", err)
	}
	if pub.PublishedHeadSha != savedSha || h.count("push_count") != 0 || h.count("create_count") != 0 {
		t.Fatalf("expected 0 extra pushes and 0 duplicate PR creates on recovery: sha=%s push=%d create=%d",
			pub.PublishedHeadSha, h.count("push_count"), h.count("create_count"))
	}
}

// --- Lost Push Ack, Real Stash Survival, & Hook Controls ---

func TestDeliver_LostPushAckAndRealStashSurvivalAndHookControls(t *testing.T) {

	// 1. Lost push acknowledgment retry delivers once without duplicate push or duplicate PR.
	h := newTestHarness(t, true)
	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("lost push ack candidate\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	manifestPath := h.writeManifest("lost-ack.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	if err := os.WriteFile(filepath.Join(h.mockStateDir, "drop_push_ack_once"), []byte("1"), 0o644); err != nil {
		t.Fatalf("write drop_push_ack_once: %v", err)
	}
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil {
		t.Fatalf("expected initial push to fail with simulated lost acknowledgment")
	}
	if h.count("push_count") != 1 || h.count("create_count") != 0 {
		t.Fatalf("expected 1 push attempt and 0 PR creates on lost ack, got push=%d create=%d",
			h.count("push_count"), h.count("create_count"))
	}

	// Retry sees remote already at committed HEAD -> 0 additional pushes, 1 PR create, Ready!
	h.resetCounters()
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("retry after lost push ack failed: %v", err)
	}
	if h.count("push_count") != 0 || h.count("create_count") != 1 {
		t.Fatalf("expected 0 extra pushes and 1 PR create on retry, got push=%d create=%d",
			h.count("push_count"), h.count("create_count"))
	}

	// Create a real git stash before worktree removal, then verify it survives Finish + worktree removal!
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "s.md"), []byte("stashed side work\n"), 0o644); err != nil {
		t.Fatalf("write stashed side work: %v", err)
	}
	h.runGit(h.topicWT, "stash", "push", "-m", "preserve-side-work")

	mergeMsg := "docs: lost ack (#656)\n\nRefs #644.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
	h.simulateOwnerMerge(656, mergeMsg)

	// Recreate a newer remote branch ref right before local-only close-branch by testing Finish's lease guard
	// and real git-close-branch --local-only: first finish cleanly, verifying stash survives removal!
	if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               pub.PullRequest,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err != nil {
		t.Fatalf("Finish failed: %v", err)
	}
	if dirExists(h.topicWT) {
		t.Fatalf("topic worktree should be removed")
	}
	h.runGit(h.mainClone, "stash", "apply", "--index", "stash@{0}")
	gotStash, _ := os.ReadFile(filepath.Join(h.mainClone, "docs", "s.md"))
	if string(gotStash) != "stashed side work\n" {
		t.Fatalf("expected stashed side work to survive worktree removal, got %q", string(gotStash))
	}

	// 2. Hook controls: a failing pre-commit check, pre-commit mutating reviewed bytes, pre-commit staging extra file,
	//    post-commit untracked file.
	for _, tc := range []struct {
		name     string
		hookName string
		script   string
		want     []string
	}{
		{
			name:     "pre-commit check fails",
			hookName: "pre-commit",
			script:   "#!/usr/bin/env bash\necho 'simulated make check failure' >&2\nexit 1\n",
			want:     []string{"CommandFailed", "simulated make check failure"},
		},
		{
			name:     "pre-commit mutates bytes",
			hookName: "pre-commit",
			script:   "#!/usr/bin/env bash\nprintf 'mutated by hook\\n' > docs/design.md\ngit add -- docs/design.md\n",
			want:     []string{"FinalDeliveryMismatch", "a commit hook changed it"},
		},
		{
			name:     "pre-commit stages extra file",
			hookName: "pre-commit",
			script:   "#!/usr/bin/env bash\nprintf 'sneak\\n' > docs/sneak.md\ngit add -- docs/sneak.md\n",
			want:     []string{"FinalDeliveryMismatch", "a commit hook changed it"},
		},
		{
			name:     "post-commit leaves untracked file",
			hookName: "post-commit",
			script:   "#!/usr/bin/env bash\nprintf 'stray\\n' > docs/stray.md\n",
			want:     []string{"WorktreeDirtyAfterCommit"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hh := newTestHarness(t, false)
			hookDir := filepath.Join(hh.root, "hooks")
			if err := os.MkdirAll(hookDir, 0o750); err != nil {
				t.Fatalf("mkdir hooks: %v", err)
			}
			if err := os.WriteFile(filepath.Join(hookDir, tc.hookName), []byte(tc.script), 0o755); err != nil {
				t.Fatalf("write hook: %v", err)
			}
			hh.runGit(hh.topicWT, "config", "core.hooksPath", hookDir)

			df := filepath.Join(hh.topicWT, "docs", "design.md")
			b := []byte("reviewed bytes\n")
			if err := os.WriteFile(df, b, 0o644); err != nil {
				t.Fatalf("write design: %v", err)
			}
			hh.runGit(hh.topicWT, "add", "--", "docs/design.md")
			mp := hh.writeManifest("hook-ctrl.json", []map[string]any{
				{"path": "docs/design.md", "sha256": sha256Bytes(b)},
			}, nil)

			_, err := NewDeliverer(hh.topicWT, nil).Publish(context.Background(), PublishOptions{
				ManifestPath:           mp,
				StateDirectoryOverride: hh.stateDir,
				InitialWorkDir:         hh.topicWT,
			})
			if err == nil {
				t.Fatalf("expected refusal for %s", tc.name)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("expected the refusal for %s to contain %q, got %v", tc.name, want, err)
				}
			}
			if hh.count("push_count") != 0 || hh.count("gh_write_count") != 0 {
				t.Fatalf("expected 0 pushes/GH writes for %s, got push=%d gh=%d",
					tc.name, hh.count("push_count"), hh.count("gh_write_count"))
			}
		})
	}
}

// --- The Pre-Commit Hooks Are the Checks Before a Commit ---

func TestPublish_CommitRunsThePreCommitHooks(t *testing.T) {

	h := newTestHarness(t, false)

	marker := filepath.Join(h.root, "pre-commit-ran")
	hookDir := filepath.Join(h.root, "check-hooks")
	if err := os.MkdirAll(hookDir, 0o750); err != nil {
		t.Fatalf("mkdir hooks: %v", err)
	}
	hookScript := "#!/usr/bin/env bash\nprintf '%s\\n' \"$(git write-tree)\" >> " + strconv.Quote(marker) + "\n"
	if err := os.WriteFile(filepath.Join(hookDir, "pre-commit"), []byte(hookScript), 0o755); err != nil {
		t.Fatalf("write pre-commit hook: %v", err)
	}
	h.runGit(h.topicWT, "config", "core.hooksPath", hookDir)

	newBytes := []byte("checked by the pre-commit hook\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), newBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	stagedTree := h.runGit(h.topicWT, "write-tree")
	manifestPath := h.writeManifest("pre-commit.json", []map[string]any{{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)}}, nil)

	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Publish with a passing pre-commit hook failed: %v", err)
	}

	ran, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("the pre-commit hook did not run: %v", err)
	}
	if got := strings.TrimSpace(string(ran)); got != stagedTree {
		t.Fatalf("expected the pre-commit hook to run once, on the staged tree %s; it recorded %q", stagedTree, got)
	}
	if tree := h.runGit(h.topicWT, "rev-parse", pub.PublishedHeadSha+"^{tree}"); tree != stagedTree {
		t.Fatalf("expected the published commit to carry the checked tree %s, got %s", stagedTree, tree)
	}
}

// --- Recheck 6c (Landed Fenced Trailers) & Tampered/Duplicate Timing Comments ---

func TestFinish_RefusesLandedFencedTrailersAndTamperedTimeComments(t *testing.T) {

	h := newTestHarness(t, false)
	designFile := filepath.Join(h.topicWT, "docs", "design.md")
	newBytes := []byte("fenced trailer check\n")
	if err := os.WriteFile(designFile, newBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	manifestPath := h.writeManifest("fenced.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)},
	}, nil)

	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Land squash commit whose trailers live inside a fenced block followed by prose (Recheck 6c).
	fencedMsg := "docs: bad trailers (#644)\n\n```text\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n```\n\nTrailing prose.\n"
	h.simulateOwnerMerge(656, fencedMsg)

	// First verify MergeCommitMissing (mergeCommit not an ancestor of origin/develop) refuses with ZERO GitHub writes!
	prPath := filepath.Join(h.mockStateDir, "pr_656.json")
	savedPR, err := os.ReadFile(prPath)
	if err != nil {
		t.Fatalf("read pr_656.json: %v", err)
	}
	var prDoc map[string]any
	_ = json.Unmarshal(savedPR, &prDoc)
	// Use pub.PublishedHeadSha (a valid commit that is NOT an ancestor of origin/develop after squash-merge) to trigger MergeCommitMissing.
	prDoc["mergeCommit"] = map[string]any{"oid": pub.PublishedHeadSha}
	badMergeBytes, _ := json.MarshalIndent(prDoc, "", "  ")
	if err := os.WriteFile(prPath, badMergeBytes, 0o644); err != nil {
		t.Fatalf("write bogus mergeCommit: %v", err)
	}
	h.resetCounters()
	if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               pub.PullRequest,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "MergeCommitMissing") {
		t.Fatalf("expected MergeCommitMissing for non-ancestor merge commit, got %v", err)
	}
	if h.count("gh_write_count") != 0 || h.count("comment_post_count") != 0 || h.count("issue_comment_count") != 0 || h.count("project_write_count") != 0 || h.count("close_branch_count") != 0 {
		t.Fatalf("expected ZERO GitHub writes and 0 close-branch calls on MergeCommitMissing, got gh_write=%d comment_post=%d issue_comment=%d project_write=%d close=%d",
			h.count("gh_write_count"), h.count("comment_post_count"), h.count("issue_comment_count"), h.count("project_write_count"), h.count("close_branch_count"))
	}

	// Restore real merged PR metadata and verify TrailersMissing also executes ZERO GitHub writes!
	if err := os.WriteFile(prPath, savedPR, 0o644); err != nil {
		t.Fatalf("restore pr_656.json: %v", err)
	}
	h.resetCounters()

	if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               pub.PullRequest,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "TrailersMissing") {
		t.Fatalf("expected TrailersMissing for fenced landed trailers, got %v", err)
	}
	if h.count("gh_write_count") != 0 || h.count("comment_post_count") != 0 || h.count("issue_comment_count") != 0 || h.count("project_write_count") != 0 {
		t.Fatalf("expected ZERO GitHub writes when landed trailers are invalid, got gh_write=%d comment_post=%d issue_comment=%d project_write=%d",
			h.count("gh_write_count"), h.count("comment_post_count"), h.count("issue_comment_count"), h.count("project_write_count"))
	}
	if h.count("close_branch_count") != 0 {
		t.Fatalf("expected 0 close-branch calls when landed trailers are invalid")
	}

	// Tampered command-owned timing comment must refuse with zero comment writes.
	tampered := timeBeginMarker + "\n<!-- pr-script:time:sha256=" + strings.Repeat("0", 64) + " -->\n## Time\nmanual tamper\n" + timeEndMarker
	cf := filepath.Join(h.mockStateDir, "comments_656.jsonl")
	rawLine, _ := json.Marshal(map[string]any{"id": 777, "body": tampered})
	if err := os.WriteFile(cf, append(rawLine, '\n'), 0o644); err != nil {
		t.Fatalf("write tampered comment: %v", err)
	}
	h.resetCounters()
	gh := &GitHubClient{dir: h.topicWT}
	if err := gh.UpdatePrTimeComment(context.Background(), "NobleFactor/noblefactor-engprod", h.branch, h.target, 656, "## Time\nok", pub.PublishedHeadSha); err == nil || !strings.Contains(err.Error(), "TimeSectionModified") {
		t.Fatalf("expected TimeSectionModified refusal, got %v", err)
	}
	if h.count("comment_post_count") != 0 || h.count("comment_patch_count") != 0 {
		t.Fatalf("expected 0 comment writes on tampered timing comment")
	}
}

// --- Codex P1 #2: Staged Rename Refuses Undeclared Deletion & Preserves Index ---

func TestPublish_StagedRenameRefusesUndeclaredDeletionAndAcceptsExplicitPair(t *testing.T) {

	h := newTestHarness(t, false)
	h.runGit(h.topicWT, "mv", "docs/design.md", "docs/renamed.md")
	renamedBytes, err := os.ReadFile(filepath.Join(h.topicWT, "docs", "renamed.md"))
	if err != nil {
		t.Fatalf("read renamed.md: %v", err)
	}
	headBefore := h.runGit(h.topicWT, "rev-parse", "HEAD")
	stagedBefore := h.runGit(h.topicWT, "diff", "--cached", "--no-renames", "--name-status")

	// Declaring ONLY the destination without explicit deletion of docs/design.md MUST refuse before commit/push!
	badManifest := h.writeManifest("rename-missing-delete.json", []map[string]any{
		{"path": "docs/renamed.md", "sha256": sha256Bytes(renamedBytes)},
	}, nil)
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           badManifest,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "docs/design.md") {
		t.Fatalf("expected staged rename missing source deletion to be refused naming docs/design.md, got %v", err)
	}
	if h.runGit(h.topicWT, "rev-parse", "HEAD") != headBefore {
		t.Fatalf("expected HEAD unchanged after rename refusal")
	}
	if h.runGit(h.topicWT, "diff", "--cached", "--no-renames", "--name-status") != stagedBefore {
		t.Fatalf("expected index preserved unchanged after rename refusal")
	}
	if h.count("push_count") != 0 || h.count("create_count") != 0 {
		t.Fatalf("expected 0 pushes and 0 PR creates on rename refusal")
	}

	// Declaring ONLY the deletion of docs/design.md without the destination digest for docs/renamed.md MUST also refuse!
	missingDestManifest := h.writeManifest("rename-missing-dest.json", []map[string]any{
		{"path": "docs/design.md", "delete": true},
	}, nil)
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           missingDestManifest,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "docs/renamed.md") {
		t.Fatalf("expected staged rename missing destination digest to be refused naming docs/renamed.md, got %v", err)
	}
	if h.runGit(h.topicWT, "rev-parse", "HEAD") != headBefore {
		t.Fatalf("expected HEAD unchanged after missing-destination rename refusal")
	}
	if h.runGit(h.topicWT, "diff", "--cached", "--no-renames", "--name-status") != stagedBefore {
		t.Fatalf("expected index preserved unchanged after missing-destination rename refusal")
	}
	if h.count("push_count") != 0 || h.count("create_count") != 0 {
		t.Fatalf("expected 0 pushes and 0 PR creates on missing-destination rename refusal")
	}

	// Declaring explicit deletion of docs/design.md AND sha256 of docs/renamed.md succeeds cleanly!
	goodManifest := h.writeManifest("rename-explicit.json", []map[string]any{
		{"path": "docs/design.md", "delete": true},
		{"path": "docs/renamed.md", "sha256": sha256Bytes(renamedBytes)},
	}, nil)
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           goodManifest,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("expected explicit delete+add rename manifest to succeed, got %v", err)
	}
	if pub.PullRequest != 656 {
		t.Fatalf("expected PR #656, got %+v", pub)
	}
}

// --- Codex P0 + P1 #4: Rendered Signed-off-by + Closes, Mixed Advance/Close ---

func TestDeliver_MixedAdvanceAndCloseIssuesWithRenderedTrailers(t *testing.T) {

	h := newTestHarness(t, true)

	// Stage a docs/design.md update.
	designBytes := []byte("mixed advance #644 and close #651\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	// Write manifest EXACTLY as guide instructs: NO Closes line in commit_message or pr_body, NO hardcoded trailers!
	manifestDoc := map[string]any{
		"schema_version":  1,
		"repository":      "NobleFactor/noblefactor-engprod",
		"issue":           644,
		"branch":          h.branch,
		"target":          h.target,
		"assisting_agent": "Antigravity",
		"commit_message":  "feat(pr-delivery): deliver #644 and #651\n\nNo closing keywords or trailers on branch commit.",
		"pr_title":        "feat(pr-delivery): land delivery tool (#644)",
		"pr_body":         "## Summary\n\nAdvances #644 and resolves companion task.\n\nWritten with AI assistance.",
		"issues_advanced": []int{644},
		"issues_closed":   []int{651},
		"files": []map[string]any{
			{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
		},
	}
	rawM, _ := json.MarshalIndent(manifestDoc, "", "  ")
	manifestPath := filepath.Join(h.root, "mixed-advance-close.json")
	if err := os.WriteFile(manifestPath, append(rawM, '\n'), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Publish with mixed advance/close failed: %v", err)
	}

	// Verify created PR body includes Closes #651., Signed-off-by: Test Owner <owner@example.com>, and Assisted-by: Antigravity!
	prRaw, err := os.ReadFile(filepath.Join(h.mockStateDir, "pr_656.json"))
	if err != nil {
		t.Fatalf("read pr_656.json: %v", err)
	}
	var prObj struct {
		Body string `json:"body"`
	}
	_ = json.Unmarshal(prRaw, &prObj)
	for _, want := range []string{
		"Closes #651.",
		"Signed-off-by: Test Owner <owner@example.com>",
		"Assisted-by: Antigravity",
	} {
		if !strings.Contains(prObj.Body, want) {
			t.Fatalf("expected created PR body to contain %q, got:\n%s", want, prObj.Body)
		}
	}

	// If someone strips Signed-off-by: from the live PR description, clean retry MUST refuse with PullRequestBodyNotReady!
	stripped := strings.Replace(prObj.Body, "Signed-off-by: Test Owner <owner@example.com>\n", "", 1)
	var prMap map[string]any
	_ = json.Unmarshal(prRaw, &prMap)
	prMap["body"] = stripped
	strippedBytes, _ := json.MarshalIndent(prMap, "", "  ")
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "pr_656.json"), strippedBytes, 0o644)

	pr656 := pub.PullRequest
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "Signed-off-by") {
		t.Fatalf("expected live PR missing Signed-off-by to be refused, got %v", err)
	}

	// Restore valid live PR body, Owner squash-merges PR #656, then finish!
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "pr_656.json"), prRaw, 0o644)
	h.simulateOwnerMerge(656, "feat(pr-delivery): land delivery tool (#656)\n\n"+prObj.Body+"\n")

	// Finish certifies the merged head's CI and records both issues on the Schedule project it is given!
	fin, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		ScheduleProject:        "Schedule: engprod",
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Finish post-merge failed: %v", err)
	}
	if len(fin.Steps) != 2 {
		t.Fatalf("expected 2 step results (#644 open, #651 closed), got %+v", fin.Steps)
	}
	for _, st := range fin.Steps {
		switch st.Step {
		case 644:
			if st.State != "OPEN" || st.Status != "In progress" {
				t.Fatalf("expected #644 OPEN/In progress, got %+v", st)
			}
		case 651:
			if st.State != "CLOSED" || st.Status != "Closed" {
				t.Fatalf("expected #651 CLOSED/Closed, got %+v", st)
			}
		default:
			t.Fatalf("unexpected step %+v", st)
		}
	}
}

// --- Codex P1 #6: Pinned PR Update After Integrating Advancing origin/<target> ---

func TestPublish_PinnedPrUpdateAfterTargetIntegrationAcceptsUpstreamInheritedFiles(t *testing.T) {

	h := newTestHarness(t, false)

	// 1. Initial publish opens PR #656.
	v1Bytes := []byte("v1 topic change\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v1Bytes, 0o644); err != nil {
		t.Fatalf("write v1 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	m1 := h.writeManifest("pinned-v1.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(v1Bytes)},
	}, nil)
	pub1, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m1,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("initial publish failed: %v", err)
	}

	// 2. Advance origin/develop with an unrelated file docs/upstream-only.md.
	if err := os.WriteFile(filepath.Join(h.mainClone, "docs", "upstream-only.md"), []byte("upstream only content\n"), 0o644); err != nil {
		t.Fatalf("write upstream-only.md: %v", err)
	}
	h.runGit(h.mainClone, "add", "--", "docs/upstream-only.md")
	h.runGit(h.mainClone, "commit", "-m", "docs: advance develop with upstream-only.md")
	h.runGit(h.mainClone, "push", "origin", h.target)

	// 3. Follow the prescribed guide flow: fetch + merge origin/develop into topic, stage reviewed topic edit, run publish --pr 656!
	h.runGit(h.topicWT, "fetch", "origin", h.target)
	h.runGit(h.topicWT, "merge", "--no-edit", "origin/"+h.target)

	v2Bytes := []byte("v2 topic change after integrating develop\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v2Bytes, 0o644); err != nil {
		t.Fatalf("write v2 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	pr656 := pub1.PullRequest
	m2 := h.writeManifest("pinned-v2.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(v2Bytes)},
	}, &pr656)

	pub2, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m2,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("pinned PR update after merging origin/develop failed: %v", err)
	}
	if pub2.PublishedHeadSha == pub1.PublishedHeadSha {
		t.Fatalf("expected updated commit SHA to be pushed")
	}

	// 4. Undeclared topic commit on docs/undeclared-topic.md after merging origin/develop MUST still be refused before push!
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "undeclared-topic.md"), []byte("unreviewed topic edit\n"), 0o644); err != nil {
		t.Fatalf("write undeclared-topic.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/undeclared-topic.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: undeclared topic commit")
	v3Bytes := []byte("v3 topic change\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v3Bytes, 0o644); err != nil {
		t.Fatalf("write v3 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	m3 := h.writeManifest("pinned-v3-undeclared.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(v3Bytes)},
	}, &pr656)
	h.resetCounters()
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m3,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "UnexpectedDeliveryPath") || !strings.Contains(err.Error(), "docs/undeclared-topic.md") {
		t.Fatalf("expected UnexpectedDeliveryPath naming docs/undeclared-topic.md, got %v", err)
	}
	if h.count("push_count") != 0 {
		t.Fatalf("expected 0 pushes on undeclared topic commit, got %d", h.count("push_count"))
	}

	// 5. Reset back to pub2, create a real merge conflict on docs/upstream-only.md resolved without declaring it -> MUST be refused before push!
	h.runGit(h.topicWT, "reset", "--hard", pub2.PublishedHeadSha)
	if err := os.WriteFile(filepath.Join(h.mainClone, "docs", "upstream-only.md"), []byte("upstream conflict line\n"), 0o644); err != nil {
		t.Fatalf("write upstream conflict: %v", err)
	}
	h.runGit(h.mainClone, "add", "--", "docs/upstream-only.md")
	h.runGit(h.mainClone, "commit", "-m", "docs: edit upstream-only.md on develop")
	h.runGit(h.mainClone, "push", "origin", h.target)

	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "upstream-only.md"), []byte("topic conflict line\n"), 0o644); err != nil {
		t.Fatalf("write topic conflict: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/upstream-only.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: edit upstream-only.md on topic")
	h.runGit(h.topicWT, "fetch", "origin", h.target)
	mergeCmd := exec.Command(h.realGit, "-C", h.topicWT, "merge", "--no-edit", "origin/"+h.target)
	if mergeOut, mergeErr := mergeCmd.CombinedOutput(); mergeErr == nil {
		t.Fatalf("expected merge conflict on docs/upstream-only.md, got clean merge: %s", string(mergeOut))
	}
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "upstream-only.md"), []byte("resolved conflict line\n"), 0o644); err != nil {
		t.Fatalf("resolve conflict: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/upstream-only.md")
	h.runGit(h.topicWT, "commit", "--no-edit")

	v4Bytes := []byte("v4 topic change after conflict merge\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v4Bytes, 0o644); err != nil {
		t.Fatalf("write v4 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	m4 := h.writeManifest("pinned-v4-conflict.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(v4Bytes)},
	}, &pr656)
	h.resetCounters()
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m4,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "UnexpectedDeliveryPath") || !strings.Contains(err.Error(), "docs/upstream-only.md") {
		t.Fatalf("expected UnexpectedDeliveryPath naming merge-conflict path docs/upstream-only.md, got %v", err)
	}
	if h.count("push_count") != 0 {
		t.Fatalf("expected 0 pushes on undeclared merge-conflict edit, got %d", h.count("push_count"))
	}
}

// --- Codex P1 #5: Competing Queued Run Withholds Ready & Carried-Over Rerun Passes End-to-End ---

func TestPublish_CompetingQueuedRunAndCarriedOverRerunEndToEnd(t *testing.T) {

	h := newTestHarness(t, false)
	designBytes := []byte("ci selector end-to-end\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	m := h.writeManifest("ci-rerun.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
	}, nil)

	// Commit + push first by doing a normal publish, then inject competing queued run on retry!
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("initial publish failed: %v", err)
	}

	// 1a. Inject competing queued run with EARLIER run_started_at beside completed green run -> MUST withhold Ready!
	runsQueued, _ := json.Marshal(map[string]any{
		"total_count": 2,
		"workflow_runs": []map[string]any{
			{
				"id": 2001, "run_attempt": 2, "path": ".github/workflows/ci.yaml", "event": "pull_request",
				"head_branch": h.branch, "head_sha": pub.PublishedHeadSha,
				"status": "queued", "conclusion": "", "run_started_at": "2026-12-03T12:01:00Z",
				"head_repository": map[string]any{"full_name": "NobleFactor/noblefactor-engprod"},
				"pull_requests":   []map[string]any{{"number": 656, "base": map[string]any{"ref": h.target}, "head": map[string]any{"ref": h.branch, "sha": pub.PublishedHeadSha}}},
			},
			{
				"id": 1802, "run_attempt": 1, "path": ".github/workflows/ci.yaml", "event": "pull_request",
				"head_branch": h.branch, "head_sha": pub.PublishedHeadSha,
				"status": "completed", "conclusion": "success", "run_started_at": "2026-12-03T12:05:00Z",
				"head_repository": map[string]any{"full_name": "NobleFactor/noblefactor-engprod"},
				"pull_requests":   []map[string]any{{"number": 656, "base": map[string]any{"ref": h.target}, "head": map[string]any{"ref": h.branch, "sha": pub.PublishedHeadSha}}},
			},
		},
	})
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "workflow_runs.json"), runsQueued, 0o644)
	t.Setenv("GIT_DELIVER_PR_BUDGET_SECONDS", "2")
	t.Setenv("GIT_DELIVER_PR_POLL_NAP_SECONDS", "1")
	pr656 := 656
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil {
		t.Fatalf("expected competing earlier-timestamp queued run to withhold Ready")
	}

	// 1b. Inject competing queued run ONLY on final pre-Ready recheck (ConfirmCertifiedWorkflowRuns) -> MUST refuse Ready!
	runsSingleGreen, _ := json.Marshal(map[string]any{
		"total_count": 1,
		"workflow_runs": []map[string]any{
			{
				"id": 1802, "run_attempt": 1, "path": ".github/workflows/ci.yaml", "event": "pull_request",
				"head_branch": h.branch, "head_sha": pub.PublishedHeadSha,
				"status": "completed", "conclusion": "success", "run_started_at": "2026-12-03T12:05:00Z",
				"head_repository": map[string]any{"full_name": "NobleFactor/noblefactor-engprod"},
				"pull_requests":   []map[string]any{{"number": 656, "base": map[string]any{"ref": h.target}, "head": map[string]any{"ref": h.branch, "sha": pub.PublishedHeadSha}}},
			},
		},
	})
	jobs1802, _ := json.Marshal(map[string]any{
		"total_count": 4,
		"jobs": []map[string]any{
			{"id": 8101, "run_id": 1802, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "quality-gate", "status": "completed", "conclusion": "success"},
			{"id": 8102, "run_id": 1802, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-macos", "status": "completed", "conclusion": "success"},
			{"id": 8103, "run_id": 1802, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
			{"id": 8104, "run_id": 1802, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
		},
	})
	_ = os.Remove(filepath.Join(h.mockStateDir, "runs_api_count"))
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "workflow_runs.json"), runsSingleGreen, 0o644)
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "workflow_runs_recheck.json"), runsQueued, 0o644)
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "attempt_jobs.json"), jobs1802, 0o644)
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "ChecksNotEstablished") {
		t.Fatalf("expected final pre-Ready recheck to refuse when competing queued run appears, got %v", err)
	}
	_ = os.Remove(filepath.Join(h.mockStateDir, "workflow_runs_recheck.json"))
	_ = os.Remove(filepath.Join(h.mockStateDir, "runs_api_count"))

	// 2a. Failing attempt-2 rerun (3 carried-over attempt-1 passes + 1 attempt-2 failure) -> MUST fail with ChecksFailed!
	runsFailed, _ := json.Marshal(map[string]any{
		"total_count": 1,
		"workflow_runs": []map[string]any{
			{
				"id": 2001, "run_attempt": 2, "path": ".github/workflows/ci.yaml", "event": "pull_request",
				"head_branch": h.branch, "head_sha": pub.PublishedHeadSha,
				"status": "completed", "conclusion": "failure", "run_started_at": "2026-12-03T12:08:00Z",
				"head_repository": map[string]any{"full_name": "NobleFactor/noblefactor-engprod"},
				"pull_requests":   []map[string]any{{"number": 656, "base": map[string]any{"ref": h.target}, "head": map[string]any{"ref": h.branch, "sha": pub.PublishedHeadSha}}},
			},
		},
	})
	jobsRerunFailed, _ := json.Marshal(map[string]any{
		"total_count": 4,
		"jobs": []map[string]any{
			{"id": 9101, "run_id": 2001, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "quality-gate", "status": "completed", "conclusion": "success"},
			{"id": 9102, "run_id": 2001, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-macos", "status": "completed", "conclusion": "success"},
			{"id": 9103, "run_id": 2001, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
			{"id": 9104, "run_id": 2001, "run_attempt": 2, "head_sha": pub.PublishedHeadSha, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "failure"},
		},
	})
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "workflow_runs.json"), runsFailed, 0o644)
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "attempt_jobs.json"), jobsRerunFailed, 0o644)
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "ChecksFailed") {
		t.Fatalf("expected failing rerun attempt 2 to be refused with ChecksFailed, got %v", err)
	}

	// 2b. Now complete run #2001 attempt 2 as a failed-jobs-only rerun (3 carried-over attempt-1 passes + 1 attempt-2 pass) -> MUST pass!
	runsPassed, _ := json.Marshal(map[string]any{
		"total_count": 1,
		"workflow_runs": []map[string]any{
			{
				"id": 2001, "run_attempt": 2, "path": ".github/workflows/ci.yaml", "event": "pull_request",
				"head_branch": h.branch, "head_sha": pub.PublishedHeadSha,
				"status": "completed", "conclusion": "success", "run_started_at": "2026-12-03T12:10:00Z",
				"head_repository": map[string]any{"full_name": "NobleFactor/noblefactor-engprod"},
				"pull_requests":   []map[string]any{{"number": 656, "base": map[string]any{"ref": h.target}, "head": map[string]any{"ref": h.branch, "sha": pub.PublishedHeadSha}}},
			},
		},
	})
	jobsRerun, _ := json.Marshal(map[string]any{
		"total_count": 4,
		"jobs": []map[string]any{
			{"id": 9101, "run_id": 2001, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "quality-gate", "status": "completed", "conclusion": "success"},
			{"id": 9102, "run_id": 2001, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-macos", "status": "completed", "conclusion": "success"},
			{"id": 9103, "run_id": 2001, "run_attempt": 1, "head_sha": pub.PublishedHeadSha, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
			{"id": 9104, "run_id": 2001, "run_attempt": 2, "head_sha": pub.PublishedHeadSha, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
		},
	})
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "workflow_runs.json"), runsPassed, 0o644)
	_ = os.WriteFile(filepath.Join(h.mockStateDir, "attempt_jobs.json"), jobsRerun, 0o644)

	pubRerun, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("expected failed-jobs-only rerun with carried-over attempt-1 successes to pass, got %v", err)
	}
	if pubRerun.WorkflowRunID != 2001 || pubRerun.WorkflowAttempt != 2 {
		t.Fatalf("expected run #2001 attempt 2, got %+v", pubRerun)
	}
}

// --- Additional Finding #1: Contended Final Receipt Lock Honors Publish Budget ---

func TestPublish_ContendedFinalReceiptLockHonorsShortBudget(t *testing.T) {

	h := newTestHarness(t, false)
	designBytes := []byte("contended final receipt lock test\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	m := h.writeManifest("lock-budget.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
	}, nil)

	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("initial publish failed: %v", err)
	}

	// On a clean --pr 656 retry, gh pr view runs 4 times (preView, livePR, readyPR, finalPR).
	// Create the receipt lock right on the 4th gh pr view so the final WriteReceiptAtomic(readyCtx, ...) hits contention!
	lockPath := pub.RecordPath + ".lock"
	t.Cleanup(func() { _ = os.Remove(lockPath) })
	_ = os.Remove(filepath.Join(h.mockStateDir, "pr_view_count"))
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "lock_receipt_on_final_pr_view"), []byte("4|"+lockPath), 0o644); err != nil {
		t.Fatalf("write lock hook: %v", err)
	}

	t.Setenv("GIT_DELIVER_PR_BUDGET_SECONDS", "2")
	t.Setenv("GIT_DELIVER_PR_POLL_NAP_SECONDS", "1")
	pr656 := pub.PullRequest

	start := time.Now()
	_, err = NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "DeadlineExceeded") || ExitCode(err) != ExitError {
		t.Fatalf("expected DeadlineExceeded (ExitError) when final receipt lock outlives short budget, got err=%v code=%d (elapsed=%v)", err, ExitCode(err), elapsed)
	}
	if elapsed >= 5*time.Second {
		t.Fatalf("expected final receipt lock contention to abort at the 2s publish budget rather than waiting for 10s lock timeout, elapsed=%v", elapsed)
	}
}

// --- Codex Recheck P1 #1: Intermediate Newly Outgoing Commits Enforce Path Scope ---

func TestPublish_IntermediateOutgoingCommitsEnforcePathScope(t *testing.T) {

	h := newTestHarness(t, false)

	// Seed a pinned PR #656 whose ALREADY-REACHABLE history includes a historical add+delete of docs/local-notes.md!
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "local-notes.md"), []byte("historical pinned notes\n"), 0o644); err != nil {
		t.Fatalf("write historical local-notes.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/local-notes.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: add historical local-notes before pinned PR")
	h.runGit(h.topicWT, "rm", "--", "docs/local-notes.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: remove historical local-notes before pinned PR")
	v1Bytes := []byte("pinned v1 design\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v1Bytes, 0o644); err != nil {
		t.Fatalf("write v1 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: pinned v1 design")
	pinnedHead := h.runGit(h.topicWT, "rev-parse", "HEAD")

	// Push pinnedHead directly to origin/<branch> and seed open PR #656 at pinnedHead so docs/local-notes.md history is already on the pinned PR.
	h.runGit(h.topicWT, "push", "origin", pinnedHead+":refs/heads/"+h.branch)
	prBody := "## Summary\n\nPinned PR.\n\nWritten with AI assistance.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity"
	prJSON, _ := json.Marshal(map[string]any{
		"number":                  656,
		"state":                   "OPEN",
		"url":                     "https://github.com/NobleFactor/noblefactor-engprod/pull/656",
		"title":                   "docs: pinned v1 (#644)",
		"body":                    prBody,
		"headRefName":             h.branch,
		"baseRefName":             h.target,
		"headRefOid":              pinnedHead,
		"isCrossRepository":       false,
		"headRepository":          map[string]any{"name": "noblefactor-engprod"},
		"headRepositoryOwner":     map[string]any{"login": "NobleFactor"},
		"mergeable":               "MERGEABLE",
		"mergeStateStatus":        "CLEAN",
		"reviewDecision":          "APPROVED",
		"closingIssuesReferences": []any{},
	})
	if err := os.WriteFile(filepath.Join(h.mockStateDir, "pr_656.json"), prJSON, 0o644); err != nil {
		t.Fatalf("seed pinned pr_656.json: %v", err)
	}

	// Advance origin/develop with historical add+delete of docs/local-notes.md PLUS an unchanged docs/upstream-only.md.
	if err := os.WriteFile(filepath.Join(h.mainClone, "docs", "local-notes.md"), []byte("historical upstream notes\n"), 0o644); err != nil {
		t.Fatalf("write upstream local-notes.md: %v", err)
	}
	h.runGit(h.mainClone, "add", "--", "docs/local-notes.md")
	h.runGit(h.mainClone, "commit", "-m", "docs: upstream add local-notes")
	h.runGit(h.mainClone, "rm", "--", "docs/local-notes.md")
	h.runGit(h.mainClone, "commit", "-m", "docs: upstream remove local-notes")
	if err := os.WriteFile(filepath.Join(h.mainClone, "docs", "upstream-only.md"), []byte("upstream inherited file\n"), 0o644); err != nil {
		t.Fatalf("write upstream-only.md: %v", err)
	}
	h.runGit(h.mainClone, "add", "--", "docs/upstream-only.md")
	h.runGit(h.mainClone, "commit", "-m", "docs: upstream add upstream-only")
	h.runGit(h.mainClone, "push", "origin", h.target)

	// Integrate origin/develop cleanly onto topic branch first.
	h.runGit(h.topicWT, "fetch", "origin", h.target)
	h.runGit(h.topicWT, "merge", "--no-edit", "origin/"+h.target)
	cleanMergedHead := h.runGit(h.topicWT, "rev-parse", "HEAD")

	// 1. Codex repro: commit docs/working-notes.md, remove it in a second commit, stage ONLY docs/design.md!
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "working-notes.md"), []byte("private working notes\n"), 0o644); err != nil {
		t.Fatalf("write working-notes.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/working-notes.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: add working notes")
	h.runGit(h.topicWT, "rm", "--", "docs/working-notes.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: remove working notes")
	headBeforeRefusal := h.runGit(h.topicWT, "rev-parse", "HEAD")

	v2Bytes := []byte("v2 design after working-notes add+remove\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v2Bytes, 0o644); err != nil {
		t.Fatalf("write v2 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	stagedBefore := h.runGit(h.topicWT, "diff", "--cached", "--no-renames", "--name-status")

	pr656 := 656
	m2 := h.writeManifest("intermediate-working-notes.json", []map[string]any{
		{"path": "docs/design.md", "sha256": sha256Bytes(v2Bytes)},
	}, &pr656)
	h.resetCounters()

	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m2,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "UnexpectedDeliveryPath") || !strings.Contains(err.Error(), "docs/working-notes.md") {
		t.Fatalf("expected UnexpectedDeliveryPath naming docs/working-notes.md, got %v", err)
	}
	if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
		t.Fatalf("expected 0 pushes and 0 GH writes on intermediate undeclared file refusal, got push=%d gh=%d",
			h.count("push_count"), h.count("gh_write_count"))
	}
	if remoteHead := h.runGit(h.originBare, "rev-parse", "refs/heads/"+h.branch); remoteHead != pinnedHead {
		t.Fatalf("expected remote PR head to stay at original OID %s, got %s", pinnedHead, remoteHead)
	}
	if h.runGit(h.topicWT, "rev-parse", "HEAD") != headBeforeRefusal {
		t.Fatalf("expected local HEAD to stay untouched on pre-commit outgoing history refusal")
	}
	if h.runGit(h.topicWT, "diff", "--cached", "--no-renames", "--name-status") != stagedBefore {
		t.Fatalf("expected staged index to stay untouched on outgoing history refusal")
	}

	// 2. Evil merge: sneak docs/working-notes.md into a target-integration merge commit, then delete it in the next commit -> MUST refuse before push!
	h.runGit(h.topicWT, "reset", "--hard", pinnedHead)
	h.runGit(h.topicWT, "merge", "--no-commit", "--no-ff", "origin/"+h.target)
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "working-notes.md"), []byte("evil merge notes\n"), 0o644); err != nil {
		t.Fatalf("write evil merge working-notes.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/working-notes.md")
	h.runGit(h.topicWT, "commit", "--no-edit")
	h.runGit(h.topicWT, "rm", "--", "docs/working-notes.md")
	h.runGit(h.topicWT, "commit", "-m", "docs: remove evil merge working-notes")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v2Bytes, 0o644); err != nil {
		t.Fatalf("write v2 design after evil merge: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	h.resetCounters()
	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m2,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err == nil || !strings.Contains(err.Error(), "UnexpectedDeliveryPath") || !strings.Contains(err.Error(), "docs/working-notes.md") {
		t.Fatalf("expected evil merge carrying docs/working-notes.md to be refused, got %v", err)
	}
	if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
		t.Fatalf("expected 0 pushes and 0 GH writes on evil merge refusal, got push=%d gh=%d",
			h.count("push_count"), h.count("gh_write_count"))
	}
	if remoteHead := h.runGit(h.originBare, "rev-parse", "refs/heads/"+h.branch); remoteHead != pinnedHead {
		t.Fatalf("expected remote PR head to stay at %s after evil merge refusal, got %s", pinnedHead, remoteHead)
	}

	// 3. Clean target-integration merge on top of pinned PR (with historical docs/local-notes.md add+delete in BOTH pinned PR and target, plus unchanged docs/upstream-only.md) MUST pass!
	h.runGit(h.topicWT, "reset", "--hard", cleanMergedHead)
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), v2Bytes, 0o644); err != nil {
		t.Fatalf("write clean v2 design: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	h.resetCounters()
	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           m2,
		ExplicitPrNumber:       &pr656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("expected clean target-integrated pinned update with historical add+delete outside delivery to succeed, got %v", err)
	}
	if pub.PublishedHeadSha == pinnedHead || h.count("push_count") != 1 {
		t.Fatalf("expected 1 push advancing remote PR head past %s, got sha=%s push=%d",
			pinnedHead, pub.PublishedHeadSha, h.count("push_count"))
	}
}

// --- Codex Recheck P1 #2: Write-Ahead Delete Intent Protects Recreated Remote Branch Across Lost Ack & Failed Readback ---

func TestFinish_UncertainRemoteDeletePreservesRecreatedBranchAcrossLostAckAndReadbackFailure(t *testing.T) {

	faultModes := []struct {
		name     string
		flagFile string
	}{
		{name: "lost_acknowledgment", flagFile: "drop_push_ack_once"},
		{name: "failed_post_delete_readback", flagFile: "fail_ls_remote_after_push_once"},
	}

	retryOutcomes := []string{
		"ref_absent_completes_checkpoint",
		"ref_restored_at_published_sha_preserved",
		"ref_restored_at_newer_sha_preserved",
	}

	for _, fault := range faultModes {
		for _, outcome := range retryOutcomes {
			t.Run(fault.name+"/"+outcome, func(t *testing.T) {
				h := newTestHarness(t, false)
				designBytes := []byte("uncertain remote delete test " + fault.name + " " + outcome + "\n")
				if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
					t.Fatalf("write design: %v", err)
				}
				h.runGit(h.topicWT, "add", "--", "docs/design.md")
				manifestPath := h.writeManifest("uncertain-del.json", []map[string]any{
					{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
				}, nil)

				pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
					ManifestPath:           manifestPath,
					StateDirectoryOverride: h.stateDir,
					InitialWorkDir:         h.topicWT,
				})
				if err != nil {
					t.Fatalf("Publish failed: %v", err)
				}

				mergeMsg := "docs: uncertain delete test (#656)\n\nRefs #644.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
				h.simulateOwnerMerge(656, mergeMsg)

				// Arm the fault for the first Finish attempt so remote deletion takes effect on originBare while Finish fails before confirming completion.
				h.resetCounters()
				if err := os.WriteFile(filepath.Join(h.mockStateDir, fault.flagFile), []byte("1\n"), 0o644); err != nil {
					t.Fatalf("write fault flag %s: %v", fault.flagFile, err)
				}

				if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
					PrNumber:               656,
					ScheduleProject:        "Schedule: engprod",
					StateDirectoryOverride: h.stateDir,
					InitialWorkDir:         h.topicWT,
				}); err == nil {
					t.Fatalf("expected first Finish attempt under %s to fail", fault.name)
				}
				if h.count("push_count") != 1 {
					t.Fatalf("expected exactly 1 remote delete push on initial attempt, got %d", h.count("push_count"))
				}

				// Confirm write-ahead intent persisted before the push and remote_branch_deleted is still false.
				rawRec, err := os.ReadFile(pub.RecordPath)
				if err != nil {
					t.Fatalf("read receipt after uncertain delete: %v", err)
				}
				var rec DeliveryReceipt
				if err := json.Unmarshal(rawRec, &rec); err != nil {
					t.Fatalf("unmarshal receipt: %v", err)
				}
				if !rec.RemoteBranchDeleteAttempted || rec.RemoteBranchDeleted || rec.FinishedAt != "" {
					t.Fatalf("expected remote_branch_delete_attempted=true, remote_branch_deleted=false, finished_at='', got %+v", rec)
				}

				// Verify the remote ref really was deleted on originBare during attempt 1.
				if chk := exec.Command(h.realGit, "-C", h.originBare, "rev-parse", "--verify", "--quiet", "refs/heads/"+h.branch); chk.Run() == nil {
					t.Fatalf("expected bare remote ref to have been deleted by first attempt under %s", fault.name)
				}

				switch outcome {
				case "ref_absent_completes_checkpoint":
					h.resetCounters()
					fin, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
						PrNumber:               656,
						ScheduleProject:        "Schedule: engprod",
						StateDirectoryOverride: h.stateDir,
						InitialWorkDir:         h.topicWT,
					})
					if err != nil {
						t.Fatalf("expected retry with absent remote ref to complete checkpoint and finish cleanly, got %v", err)
					}
					if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
						t.Fatalf("expected 0 further delete pushes and 0 duplicate GH writes, got push=%d gh=%d",
							h.count("push_count"), h.count("gh_write_count"))
					}
					rawAfter, _ := os.ReadFile(pub.RecordPath)
					var afterRec DeliveryReceipt
					_ = json.Unmarshal(rawAfter, &afterRec)
					if !afterRec.RemoteBranchDeleted || afterRec.FinishedAt == "" || fin.PullRequest != 656 {
						t.Fatalf("expected checkpoint completed and finished_at set, got rec=%+v fin=%+v", afterRec, fin)
					}

				case "ref_restored_at_published_sha_preserved":
					h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, pub.PublishedHeadSha)
					h.resetCounters()
					_, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
						PrNumber:               656,
						ScheduleProject:        "Schedule: engprod",
						StateDirectoryOverride: h.stateDir,
						InitialWorkDir:         h.topicWT,
					})
					if err == nil || !strings.Contains(err.Error(), "RemoteBranchDeleteUncertain") {
						t.Fatalf("expected RemoteBranchDeleteUncertain when restored at published SHA, got %v", err)
					}
					if h.count("push_count") != 0 || h.count("gh_write_count") != 0 || h.count("close_branch_count") != 0 {
						t.Fatalf("expected 0 further delete pushes, 0 GH writes, and 0 close-branch calls, got push=%d gh=%d close=%d",
							h.count("push_count"), h.count("gh_write_count"), h.count("close_branch_count"))
					}
					if gotRef := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch); gotRef != pub.PublishedHeadSha {
						t.Fatalf("expected recreated remote branch at published SHA %s to survive, got %q", pub.PublishedHeadSha, gotRef)
					}

					// After Owner inspects and manually removes origin/<branch>, retrying Finish completes cleanly with 0 pushes!
					h.runGit(h.originBare, "update-ref", "-d", "refs/heads/"+h.branch)
					h.resetCounters()
					if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
						PrNumber:               656,
						ScheduleProject:        "Schedule: engprod",
						StateDirectoryOverride: h.stateDir,
						InitialWorkDir:         h.topicWT,
					}); err != nil {
						t.Fatalf("expected Finish retry after Owner manual ref removal to succeed, got %v", err)
					}
					if h.count("push_count") != 0 || h.count("gh_write_count") != 0 {
						t.Fatalf("expected 0 pushes and 0 GH writes after manual ref removal, got push=%d gh=%d",
							h.count("push_count"), h.count("gh_write_count"))
					}

				case "ref_restored_at_newer_sha_preserved":
					newerSha := h.runGit(h.originBare, "rev-parse", "refs/heads/"+h.target)
					h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, newerSha)
					h.resetCounters()
					_, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
						PrNumber:               656,
						ScheduleProject:        "Schedule: engprod",
						StateDirectoryOverride: h.stateDir,
						InitialWorkDir:         h.topicWT,
					})
					if err == nil || !strings.Contains(err.Error(), "RemoteBranchDeleteUncertain") || !strings.Contains(err.Error(), newerSha) {
						t.Fatalf("expected RemoteBranchDeleteUncertain naming newer SHA %s, got %v", newerSha, err)
					}
					if h.count("push_count") != 0 || h.count("gh_write_count") != 0 || h.count("close_branch_count") != 0 {
						t.Fatalf("expected 0 further delete pushes, 0 GH writes, and 0 close-branch calls, got push=%d gh=%d close=%d",
							h.count("push_count"), h.count("gh_write_count"), h.count("close_branch_count"))
					}
					if gotRef := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch); gotRef != newerSha {
						t.Fatalf("expected recreated remote branch at newer SHA %s to survive, got %q", newerSha, gotRef)
					}
				}
			})
		}
	}
}

// --- Codex Recheck #2 P1: Two Overlapping Finish Callers Claim At Most One Remote Delete ---

func TestFinish_OverlappingCallersClaimSingleRemoteDeleteAndPreserveRecreatedBranch(t *testing.T) {

	// 1. Exact Codex repro: Caller A pauses during remote-ref lookup after GitHub bookkeeping is checkpointed;
	//    Caller B deletes the remote branch and loses acknowledgment; branch is restored at published SHA;
	//    Caller A resumes -> MUST NOT send a second delete, MUST return RemoteBranchDeleteUncertain,
	//    with exactly 1 delete across both processes, 0 GH writes, 0 cleanup calls, and restored ref intact!
	t.Run("paused_caller_resumes_after_concurrent_lost_ack_and_ref_restore", func(t *testing.T) {
		h := newTestHarness(t, false)
		designBytes := []byte("overlapping finish lost ack test\n")
		if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
			t.Fatalf("write design: %v", err)
		}
		h.runGit(h.topicWT, "add", "--", "docs/design.md")
		manifestPath := h.writeManifest("overlap-lost-ack.json", []map[string]any{
			{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
		}, nil)

		pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
			ManifestPath:           manifestPath,
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		})
		if err != nil {
			t.Fatalf("Publish failed: %v", err)
		}

		mergeMsg := "docs: overlapping finish test (#656)\n\nRefs #644.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
		h.simulateOwnerMerge(656, mergeMsg)

		// Checkpoint GitHub bookkeeping cleanly through the real Finish path by temporarily pointing origin/<branch>
		// at origin/<target> so step 3 records GitHub bookkeeping and step 4 refuses RemoteBranchAdvanced with 0 pushes.
		targetSha := h.runGit(h.originBare, "rev-parse", "refs/heads/"+h.target)
		h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, targetSha)
		if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
			PrNumber:               656,
			ScheduleProject:        "Schedule: engprod",
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		}); err == nil || !strings.Contains(err.Error(), "RemoteBranchAdvanced") {
			t.Fatalf("expected RemoteBranchAdvanced during setup checkpoint, got %v", err)
		}

		// Restore origin/<branch> to published SHA and verify receipt has github_recorded=true with both delete flags false.
		h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, pub.PublishedHeadSha)
		rawPre, _ := os.ReadFile(pub.RecordPath)
		var preRec DeliveryReceipt
		_ = json.Unmarshal(rawPre, &preRec)
		if !preRec.GitHubRecorded || !preRec.TrailersVerified || preRec.RemoteBranchDeleteAttempted || preRec.RemoteBranchDeleted {
			t.Fatalf("unexpected pre-race receipt state: %+v", preRec)
		}

		h.resetCounters()
		if err := os.WriteFile(filepath.Join(h.mockStateDir, "pause_first_upload_pack_once"), []byte("1\n"), 0o644); err != nil {
			t.Fatalf("write pause hook: %v", err)
		}

		// Start Caller A in background; it will pause inside RemoteBranchHead (git-upload-pack).
		type finishRes struct {
			err error
		}
		callerACh := make(chan finishRes, 1)
		go func() {
			_, ferr := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
				PrNumber:               656,
				ScheduleProject:        "Schedule: engprod",
				StateDirectoryOverride: h.stateDir,
				InitialWorkDir:         h.topicWT,
			})
			callerACh <- finishRes{err: ferr}
		}()

		// Wait until Caller A is paused inside git-upload-pack.
		pausedFlag := filepath.Join(h.mockStateDir, "upload_pack_paused")
		waitDeadline := time.Now().Add(5 * time.Second)
		for _, statErr := os.Stat(pausedFlag); statErr != nil; _, statErr = os.Stat(pausedFlag) {
			if time.Now().After(waitDeadline) {
				t.Fatalf("timed out waiting for Caller A to pause in git-upload-pack")
			}
			time.Sleep(15 * time.Millisecond)
		}

		// While Caller A is paused, run Caller B with a lost push acknowledgment!
		if err := os.WriteFile(filepath.Join(h.mockStateDir, "drop_push_ack_once"), []byte("1\n"), 0o644); err != nil {
			t.Fatalf("write drop_push_ack_once: %v", err)
		}
		_, errB := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
			PrNumber:               656,
			ScheduleProject:        "Schedule: engprod",
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		})
		if errB == nil {
			t.Fatalf("expected Caller B to fail with lost push acknowledgment")
		}
		if h.count("push_count") != 1 || h.count("gh_write_count") != 0 || h.count("close_branch_count") != 0 {
			t.Fatalf("expected Caller B to send 1 delete, 0 GH writes, 0 close-branch; got push=%d gh=%d close=%d",
				h.count("push_count"), h.count("gh_write_count"), h.count("close_branch_count"))
		}
		if chk := exec.Command(h.realGit, "-C", h.originBare, "rev-parse", "--verify", "--quiet", "refs/heads/"+h.branch); chk.Run() == nil {
			t.Fatalf("expected Caller B's delete push to have removed origin/%s on bare remote", h.branch)
		}

		// Restore origin/<branch> at the exact published SHA, then let Caller A resume!
		h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, pub.PublishedHeadSha)
		if err := os.WriteFile(filepath.Join(h.mockStateDir, "resume_upload_pack"), []byte("1\n"), 0o644); err != nil {
			t.Fatalf("write resume flag: %v", err)
		}

		resA := <-callerACh
		if resA.err == nil || !strings.Contains(resA.err.Error(), "RemoteBranchDeleteUncertain") {
			t.Fatalf("expected paused Caller A to return RemoteBranchDeleteUncertain, got %v", resA.err)
		}
		if h.count("push_count") != 1 {
			t.Fatalf("expected EXACTLY 1 delete push across both overlapping callers, got %d", h.count("push_count"))
		}
		if h.count("gh_write_count") != 0 || h.count("close_branch_count") != 0 {
			t.Fatalf("expected 0 GH writes and 0 close-branch calls by losing caller, got gh=%d close=%d",
				h.count("gh_write_count"), h.count("close_branch_count"))
		}
		if gotRef := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch); gotRef != pub.PublishedHeadSha {
			t.Fatalf("expected recreated remote branch to survive at %s, got %q", pub.PublishedHeadSha, gotRef)
		}
	})

	// 2. Concurrent Caller B completes remote deletion checkpoint and hits exit 75 (unfinished), branch is restored
	//    at published SHA, paused Caller A resumes -> MUST NOT send a second delete and recreated ref MUST survive!
	t.Run("paused_caller_resumes_after_concurrent_completed_checkpoint_and_exit75", func(t *testing.T) {
		h := newTestHarness(t, false)
		designBytes := []byte("overlapping finish completed checkpoint test\n")
		if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
			t.Fatalf("write design: %v", err)
		}
		h.runGit(h.topicWT, "add", "--", "docs/design.md")
		manifestPath := h.writeManifest("overlap-completed.json", []map[string]any{
			{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)},
		}, nil)

		pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
			ManifestPath:           manifestPath,
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		})
		if err != nil {
			t.Fatalf("Publish failed: %v", err)
		}

		mergeMsg := "docs: overlapping finish checkpoint test (#656)\n\nRefs #644.\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n"
		h.simulateOwnerMerge(656, mergeMsg)

		// Checkpoint GitHub bookkeeping cleanly via RemoteBranchAdvanced setup step.
		targetSha := h.runGit(h.originBare, "rev-parse", "refs/heads/"+h.target)
		h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, targetSha)
		if _, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
			PrNumber:               656,
			ScheduleProject:        "Schedule: engprod",
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		}); err == nil || !strings.Contains(err.Error(), "RemoteBranchAdvanced") {
			t.Fatalf("expected RemoteBranchAdvanced during setup checkpoint, got %v", err)
		}
		h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, pub.PublishedHeadSha)

		// Make mainClone ahead so Caller B hits exit 75 after checkpointing remote_branch_deleted=true.
		if err := os.WriteFile(filepath.Join(h.mainClone, "docs", "local-ahead-overlap.md"), []byte("ahead\n"), 0o644); err != nil {
			t.Fatalf("write local-ahead-overlap.md: %v", err)
		}
		h.runGit(h.mainClone, "add", "--", "docs/local-ahead-overlap.md")
		h.runGit(h.mainClone, "commit", "-m", "local ahead commit")

		h.resetCounters()
		if err := os.WriteFile(filepath.Join(h.mockStateDir, "pause_first_upload_pack_once"), []byte("1\n"), 0o644); err != nil {
			t.Fatalf("write pause hook: %v", err)
		}

		callerACh := make(chan error, 1)
		go func() {
			_, ferr := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
				PrNumber:               656,
				ScheduleProject:        "Schedule: engprod",
				StateDirectoryOverride: h.stateDir,
				InitialWorkDir:         h.topicWT,
			})
			callerACh <- ferr
		}()

		pausedFlag := filepath.Join(h.mockStateDir, "upload_pack_paused")
		waitDeadline := time.Now().Add(5 * time.Second)
		for _, statErr := os.Stat(pausedFlag); statErr != nil; _, statErr = os.Stat(pausedFlag) {
			if time.Now().After(waitDeadline) {
				t.Fatalf("timed out waiting for Caller A to pause")
			}
			time.Sleep(15 * time.Millisecond)
		}

		exit75Spec := fmt.Sprintf("%s|%s", h.topicWT, h.branch)
		if err := os.WriteFile(filepath.Join(h.mockStateDir, "close_branch_exit75"), []byte(exit75Spec), 0o644); err != nil {
			t.Fatalf("write exit75 flag: %v", err)
		}
		_, errB := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
			PrNumber:               656,
			ScheduleProject:        "Schedule: engprod",
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		})
		if errB == nil || ExitCode(errB) != ExitTempFail {
			t.Fatalf("expected Caller B to exit 75 after completing remote delete checkpoint, got err=%v code=%d", errB, ExitCode(errB))
		}
		_ = os.Remove(filepath.Join(h.mockStateDir, "close_branch_exit75"))

		// Restore origin/<branch> at published SHA and let Caller A resume -> MUST skip remote delete (still 1 push total) and preserve ref!
		h.runGit(h.originBare, "update-ref", "refs/heads/"+h.branch, pub.PublishedHeadSha)
		if err := os.WriteFile(filepath.Join(h.mockStateDir, "resume_upload_pack"), []byte("1\n"), 0o644); err != nil {
			t.Fatalf("write resume flag: %v", err)
		}

		errA := <-callerACh
		if errA == nil || !strings.Contains(errA.Error(), "CanonicalHeadMismatch") {
			t.Fatalf("expected Caller A to follow post-checkpoint recovery and stop at CanonicalHeadMismatch, got %v", errA)
		}
		if h.count("push_count") != 1 || h.count("gh_write_count") != 0 {
			t.Fatalf("expected 1 total delete push and 0 GH writes across both callers, got push=%d gh=%d",
				h.count("push_count"), h.count("gh_write_count"))
		}
		if gotRef := h.runGit(h.originBare, "rev-parse", "--verify", "refs/heads/"+h.branch); gotRef != pub.PublishedHeadSha {
			t.Fatalf("expected recreated remote branch at %s to survive post-checkpoint overlap, got %q", pub.PublishedHeadSha, gotRef)
		}
	})
}

// --- Cobra Root Command, Exit Codes, & Devlore Result Output Formats ---

func TestCLI_RootCommandValidationAndOutputFormats(t *testing.T) {

	// Unknown flag / missing subcommand / duplicate single flag / missing or padded --schedule-project all exit
	// ExitUsage (64), and finish refuses before it reads anything.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{args: []string{}},
		{args: []string{"bogus"}},
		{args: []string{"publish", "--manifest", "a.json", "--manifest", "b.json"}, want: "--manifest"},
		{args: []string{"publish", "--manifest", "a.json", "--bootstrap-policy", "policy.json"}, want: "unknown flag: --bootstrap-policy"},
		{args: []string{"finish"}, want: "--pr"},
		{args: []string{"finish", "--pr", "656"}, want: "finish requires --schedule-project <title>"},
		{args: []string{"finish", "--pr", "656", "--schedule-project", ""}, want: "finish requires --schedule-project <title>"},
		{args: []string{"finish", "--pr", "656", "--schedule-project", " Schedule: engprod"}, want: "finish requires --schedule-project <title>"},
		{args: []string{"finish", "--pr", "656", "--schedule-project", "Schedule: engprod", "--schedule-project", "Schedule: devlore"},
			want: "--schedule-project"},
	} {
		cmd := NewRootCmd()
		var outBuf, errBuf bytes.Buffer
		cmd.SetOut(&outBuf)
		cmd.SetErr(&errBuf)
		cmd.SetArgs(tc.args)

		err := ValidateCommandLine(cmd, tc.args)
		if err == nil {
			err = cmd.Execute()
		}
		if ExitCode(err) != ExitUsage {
			t.Fatalf("args %v: expected ExitUsage (64), got %d (err=%v)", tc.args, ExitCode(err), err)
		}
		if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("args %v: expected the usage error to contain %q, got %v", tc.args, tc.want, err)
		}
	}

	// The library refuses an empty Schedule project too, before it reads anything.
	if _, err := NewDeliverer(t.TempDir(), nil).Finish(context.Background(), FinishOptions{PrNumber: 656}); ExitCode(err) != ExitUsage ||
		!strings.Contains(err.Error(), "--schedule-project") {
		t.Fatalf("expected Finish without a Schedule project to be a usage error, got %v", err)
	}

	// `version -o yaml` renders cleanly through devlore-cli/pkg/result!
	cmd := NewRootCmd()
	var outBuf, errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"version", "-o", "yaml"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("version -o yaml failed: %v", err)
	}
	if !strings.Contains(outBuf.String(), "version:") {
		t.Fatalf("expected YAML version output, got %q", outBuf.String())
	}
}
