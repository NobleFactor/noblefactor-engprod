# shellcheck shell=bash

# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Noble Factor. All rights reserved.

# Workflow.bash - What the tests of a GitHub workflow's steps share: a step's script, taken from the workflow's file, so
# that a test runs what GitHub runs.

# step_script prints the script of a workflow's step: the block under its run key, its indentation removed.
#
# Parameters:
#   - `$1`: the workflow's file.
#   - `$2`: the step's name.
#
# Returns:
#   - 0, the script printed, or nothing when the workflow has no such step.
function step_script {
    awk -v name="$2" '
        !found && index($0, "- name: ") && substr($0, index($0, "- name: ") + 8) == name { found = 1; next }
        found && !body && /^ +- / { exit }
        found && !body && /^ +run: \|$/ { body = 1; next }
        body {
            if ($0 ~ /^[[:space:]]*$/) { print ""; next }
            match($0, /^ */)
            if (!width) width = RLENGTH
            if (RLENGTH < width) exit
            print substr($0, width + 1)
        }' "$1"
}
