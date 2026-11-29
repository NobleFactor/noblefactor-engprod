// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package main

import (
	"errors"
	"flag"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/host"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// testSchedule is the schedule key the tests assign.
const testSchedule = "NobleFactor/noblefactor-engprod#551"

// assigned returns an inventory row whose title assigns the session to the test schedule and a role.
//
// Parameters:
//   - t: the test
//   - role: the role the title names
//
// Returns:
//   - host.Row: the row
func assigned(t *testing.T, role assignment.Role) host.Row {

	t.Helper()
	title := assignment.Title(testSchedule, "engineering handbook", role)
	named, ok := assignment.ParseTitle(title)
	if !ok {
		t.Fatalf("ParseTitle(%q) found no assignment", title)
	}

	return host.Row{Assignment: &named, Title: title}
}

// --- chooseSession ---

func TestChooseSession_ReturnsNothingForANewRole(t *testing.T) {

	records := map[string]host.Row{"a": assigned(t, assignment.Planner)}
	if identity, err := chooseSession(records, nil, testSchedule, assignment.Coder); identity != "" || err != nil {
		t.Errorf("chooseSession = %q, %v; want nothing", identity, err)
	}
}

func TestChooseSession_AdoptsTheOneAssignedSession(t *testing.T) {

	records := map[string]host.Row{"a": assigned(t, assignment.Coder), "b": assigned(t, assignment.Planner)}
	for _, schedule := range []string{testSchedule, strings.ToUpper(testSchedule)} {
		if identity, err := chooseSession(records, nil, schedule, assignment.Coder); identity != "a" || err != nil {
			t.Errorf("chooseSession(%q) = %q, %v; want a", schedule, identity, err)
		}
	}
}

func TestChooseSession_RejectsDuplicateAssignments(t *testing.T) {

	records := map[string]host.Row{"a": assigned(t, assignment.Coder), "b": assigned(t, assignment.Coder)}
	if _, err := chooseSession(records, nil, testSchedule, assignment.Coder); err == nil {
		t.Errorf("chooseSession accepted two sessions with one assignment")
	}
}

func TestChooseSession_ReturnsTheSavedSession(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: testSchedule, SessionID: "a"}
	for _, row := range []host.Row{assigned(t, assignment.Coder), {Title: "renamed by hand"}} {
		records := map[string]host.Row{"a": row}
		if identity, err := chooseSession(records, saved, testSchedule, assignment.Coder); identity != "a" ||
			err != nil {
			t.Errorf("chooseSession with %+v = %q, %v; want a", row, identity, err)
		}
	}
}

func TestChooseSession_RejectsAMissingSavedSession(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: testSchedule, SessionID: "a"}
	_, err := chooseSession(map[string]host.Row{}, saved, testSchedule, assignment.Coder)
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("chooseSession error = %v; want the missing-session error", err)
	}
}

func TestChooseSession_RejectsASecondSessionBesideTheSavedOne(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: testSchedule, SessionID: "a"}
	records := map[string]host.Row{"a": {Title: "renamed by hand"}, "b": assigned(t, assignment.Coder)}
	if _, err := chooseSession(records, saved, testSchedule, assignment.Coder); err == nil {
		t.Errorf("chooseSession accepted a second session beside the saved one")
	}
}

func TestChooseSession_RejectsASavedSessionAssignedElsewhere(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: testSchedule, SessionID: "a"}
	records := map[string]host.Row{"a": assigned(t, assignment.Planner)}
	if _, err := chooseSession(records, saved, testSchedule, assignment.Coder); err == nil {
		t.Errorf("chooseSession accepted a saved session that now names another role")
	}
}

func TestChooseSession_RejectsAnInterruptedCreation(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: testSchedule, State: "creating"}
	_, err := chooseSession(map[string]host.Row{}, saved, testSchedule, assignment.Coder)
	if err == nil || !strings.Contains(err.Error(), "interrupted creation") {
		t.Errorf("chooseSession error = %v; want the interrupted-creation error", err)
	}
}

func TestChooseSession_AdoptsTheSessionAnInterruptedCreationLeft(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: testSchedule, State: "creating"}
	records := map[string]host.Row{"a": assigned(t, assignment.Coder)}
	if identity, err := chooseSession(records, saved, testSchedule, assignment.Coder); identity != "a" || err != nil {
		t.Errorf("chooseSession = %q, %v; want a", identity, err)
	}
}

func TestChooseSession_RejectsAMismatchedSavedRecord(t *testing.T) {

	saved := &state.Record{Role: assignment.Coder, Schedule: "NobleFactor/devlore-cli#1", SessionID: "a"}
	records := map[string]host.Row{"a": assigned(t, assignment.Coder)}
	if _, err := chooseSession(records, saved, testSchedule, assignment.Coder); err == nil {
		t.Errorf("chooseSession accepted a record saved for another Schedule")
	}
}

// --- parseOptions ---

func TestParseOptions_AcceptsOpencode(t *testing.T) {

	parsed, err := parseOptions([]string{"--host=opencode", "--role=planner", "--schedule=" + testSchedule}, io.Discard)
	if err != nil || parsed.host != "opencode" || parsed.role != assignment.Planner {
		t.Errorf("parseOptions = %+v, %v; want the opencode host", parsed, err)
	}
}

func TestParseOptions_AcceptsTheWorkspaceTaskArguments(t *testing.T) {

	directory := t.TempDir()
	parsed, err := parseOptions([]string{"--directory=" + directory, "--handbook=" + directory, "--host=claude",
		"--role=Coder", "--schedule=NobleFactor/noblefactor-engprod #551"}, io.Discard)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}

	resolved, err := filepath.EvalSymlinks(directory)
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	if parsed.host != "claude" || parsed.role != assignment.Coder || parsed.schedule != testSchedule ||
		parsed.directory != resolved || parsed.handbook != resolved || parsed.check {
		t.Errorf("parseOptions = %+v", parsed)
	}
}

func TestParseOptions_RequiresHostRoleAndSchedule(t *testing.T) {

	var output strings.Builder
	_, err := parseOptions(nil, &output)
	if !errors.Is(err, errUsage) {
		t.Errorf("parseOptions error = %v; want errUsage", err)
	}
	if !strings.Contains(output.String(), "the following arguments are required: --host, --role, --schedule") {
		t.Errorf("output = %q", output.String())
	}
}

func TestParseOptions_RejectsAnUnknownHostOrRole(t *testing.T) {

	for _, argument := range []string{"--host=gemini", "--role=boss", "--schedule=551"} {
		if _, err := parseOptions([]string{argument}, io.Discard); !errors.Is(err, errUsage) {
			t.Errorf("parseOptions(%q) error = %v; want errUsage", argument, err)
		}
	}
}

func TestParseOptions_ReturnsErrHelpWithHelpThatHidesHost(t *testing.T) {

	var output strings.Builder
	_, err := parseOptions([]string{"--help"}, &output)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("parseOptions error = %v; want flag.ErrHelp", err)
	}
	if help := output.String(); !strings.Contains(help, "--schedule-title SCHEDULE_TITLE") ||
		!strings.Contains(help, "--check\n") || strings.Contains(help, "--host") {
		t.Errorf("help = %q", help)
	}
}
