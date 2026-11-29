// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package assignment

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testSchedule is the schedule key the tests assign.
const testSchedule = "NobleFactor/noblefactor-engprod#551"

// writeHandbook writes a handbook that holds the commandments and the coder page into a temporary directory.
//
// Parameters:
//   - t: the test
//
// Returns:
//   - string: the handbook directory
func writeHandbook(t *testing.T) string {

	t.Helper()
	handbook := t.TempDir()
	agents := filepath.Join(handbook, "agents")
	if err := os.MkdirAll(agents, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	for _, page := range []string{commandmentsPage, Coder.Page()} {
		if err := os.WriteFile(filepath.Join(agents, page), []byte("# "+page+"\n"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	return handbook
}

// --- ParseRole ---

func TestParseRole_AcceptsEverySpelling(t *testing.T) {

	for value, want := range map[string]Role{
		"designer": Designer, "Planner": Planner, " CODER ": Coder, "reviewer": Reviewer, "auditor": Auditor,
		"Compliance auditor": Auditor, "compliance_auditor": Auditor, "compliance-auditor": Auditor,
		"Compliance auditor": Auditor, "Compliance\vauditor": Auditor, "\x1cplanner　": Planner,
	} {
		got, err := ParseRole(value)
		if err != nil || got != want {
			t.Errorf("ParseRole(%q) = %q, %v; want %q", value, got, err, want)
		}
	}
}

func TestParseRole_RejectsUnknownRoles(t *testing.T) {

	for _, value := range []string{"", "boss", "code r", "compliance"} {
		if got, err := ParseRole(value); err == nil {
			t.Errorf("ParseRole(%q) = %q; want an error", value, got)
		}
	}
}

// --- ParseSchedule ---

func TestParseSchedule_NormalizesKeysAndIssueURLs(t *testing.T) {

	for _, value := range []string{
		testSchedule,
		"  NobleFactor/noblefactor-engprod #551 ",
		"NobleFactor/noblefactor-engprod #551",
		"https://github.com/NobleFactor/noblefactor-engprod/issues/551",
		"https://github.com/NobleFactor/noblefactor-engprod/issues/551/",
	} {
		got, err := ParseSchedule(value)
		if err != nil || got != testSchedule {
			t.Errorf("ParseSchedule(%q) = %q, %v; want %q", value, got, err, testSchedule)
		}
	}
}

func TestParseSchedule_RejectsMalformedValues(t *testing.T) {

	for _, value := range []string{
		"", "noblefactor-engprod#551", "NobleFactor/noblefactor-engprod", "NobleFactor/noblefactor-engprod#0",
		"../noblefactor-engprod#1", "NobleFactor/..#1", "a/b/c#1",
		"https://github.com/NobleFactor/noblefactor-engprod/pull/551",
	} {
		if got, err := ParseSchedule(value); err == nil {
			t.Errorf("ParseSchedule(%q) = %q; want an error", value, got)
		}
	}
}

// --- ParseTitle ---

func TestParseTitle_ReadsSessionTitles(t *testing.T) {

	got, ok := ParseTitle("NobleFactor/noblefactor-engprod#551 | Schedule: engineering handbook | Compliance auditor")
	want := Assignment{Schedule: testSchedule, Role: Auditor, Label: "Schedule: engineering handbook"}
	if !ok || got != want {
		t.Errorf("ParseTitle = %+v, %v; want %+v", got, ok, want)
	}
}

func TestParseTitle_ReadsTheFormWithASpaceBeforeTheNumber(t *testing.T) {

	got, ok := ParseTitle("NobleFactor/noblefactor-engprod #551 | Schedule: engineering handbook | Coder")
	want := Assignment{Schedule: testSchedule, Role: Coder, Label: "Schedule: engineering handbook"}
	if !ok || got != want {
		t.Errorf("ParseTitle = %+v, %v; want %+v", got, ok, want)
	}
}

func TestParseTitle_ReadsTheTitleExactlyAsWritten(t *testing.T) {

	for _, title := range []string{
		"engineering handbook",
		"  devlore release ",
		"Schedule: engineering handbook",
		"devlore | release",
	} {
		got, ok := ParseTitle(Title(testSchedule, title, Planner))
		if want := (Assignment{Schedule: testSchedule, Role: Planner, Label: title}); !ok || got != want {
			t.Errorf("ParseTitle(Title(%q)) = %+v, %v; want %+v", title, got, ok, want)
		}
	}
}

func TestParseTitle_SplitsOnlyWhereTitleSeparates(t *testing.T) {

	title := "NobleFactor/noblefactor-engprod#551 | Schedule: engineering handbook | Coder"
	if got, ok := ParseTitle(title); ok {
		t.Errorf("ParseTitle(%q) = %+v; want no assignment: only \" | \" separates a title's parts", title, got)
	}
}

func TestParseTitle_ReadsLegacyTitles(t *testing.T) {

	got, ok := ParseTitle("NobleFactor/noblefactor-engprod#551 | Reviewer: engineering handbook")
	want := Assignment{Schedule: testSchedule, Role: Reviewer, Label: "engineering handbook"}
	if !ok || got != want {
		t.Errorf("ParseTitle = %+v, %v; want %+v", got, ok, want)
	}
}

func TestParseTitle_RejectsOtherTitles(t *testing.T) {

	unknownRole := "NobleFactor/noblefactor-engprod#551 | Schedule: engineering handbook | Boss"
	for _, title := range []string{"", "Fix the build", unknownRole} {
		if got, ok := ParseTitle(title); ok {
			t.Errorf("ParseTitle(%q) = %+v; want no assignment", title, got)
		}
	}
	if !IsTitle(unknownRole) {
		t.Errorf("IsTitle(%q) = false; want true, whatever the role", unknownRole)
	}
}

// --- Title ---

func TestTitle_WritesTheTitleAsGiven(t *testing.T) {

	const schedule = "NobleFactor/noblefactor-engprod#551"
	for title, want := range map[string]string{
		"Schedule: engineering handbook": schedule + " | Schedule: engineering handbook | Coder",
		"engineering handbook":           schedule + " | engineering handbook | Coder",
	} {
		if got := Title(testSchedule, title, Coder); got != want {
			t.Errorf("Title(%q) = %q; want %q", title, got, want)
		}
	}
}

func TestTitle_RoundTripsThroughParseTitle(t *testing.T) {

	for _, role := range []Role{Designer, Planner, Coder, Reviewer, Auditor} {
		got, ok := ParseTitle(Title(testSchedule, "Schedule: engineering handbook", role))
		if !ok || got != (Assignment{Schedule: testSchedule, Role: role, Label: "Schedule: engineering handbook"}) {
			t.Errorf("ParseTitle(Title(%q)) = %+v, %v", role, got, ok)
		}
	}
}

// --- ParseMarker ---

func TestParseMarker_ReadsTheMarkerThatOpensAPrompt(t *testing.T) {

	got, ok, err := ParseMarker(Marker(testSchedule, Reviewer) + "\n\nOwner: the owner")
	if err != nil || !ok || got != (Assignment{Schedule: testSchedule, Role: Reviewer}) {
		t.Errorf("ParseMarker = %+v, %v, %v", got, ok, err)
	}
}

func TestParseMarker_IgnoresTextWithoutAMarker(t *testing.T) {

	if got, ok, err := ParseMarker("Hello\n" + Marker(testSchedule, Coder)); ok || err != nil {
		t.Errorf("ParseMarker = %+v, %v, %v; want no marker", got, ok, err)
	}
}

func TestParseMarker_RejectsAMalformedMarker(t *testing.T) {

	if _, _, err := ParseMarker("NobleFactor role assignment\nschedule: nonsense\nrole: coder\n"); err == nil {
		t.Errorf("ParseMarker accepted a marker with a malformed schedule")
	}
}

// --- Prompt ---

func TestPrompt_OpensWithTheMarkerAndRecordsItsSources(t *testing.T) {

	handbook := writeHandbook(t)
	prompt, sources, err := Prompt(handbook, testSchedule, Coder, "the title")
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}

	if got, ok, err := ParseMarker(prompt); err != nil || !ok || got.Role != Coder {
		t.Errorf("ParseMarker(prompt) = %+v, %v, %v", got, ok, err)
	}
	if !strings.HasPrefix(prompt, Marker(testSchedule, Coder)+"\n\nOwner: David Noble\nSession name: the title\n\n") {
		t.Errorf("prompt opens with %q", prompt[:min(len(prompt), 160)])
	}
	if len(sources) != 2 {
		t.Fatalf("sources = %+v; want two", sources)
	}
	for index, page := range []string{commandmentsPage, Coder.Page()} {
		digest := sha256.Sum256([]byte("# " + page + "\n"))
		want := Source{Source: filepath.Join(handbook, "agents", page), SHA256: hex.EncodeToString(digest[:])}
		if sources[index] != want {
			t.Errorf("sources[%d] = %+v; want %+v", index, sources[index], want)
		}
		if !strings.Contains(prompt, "Shared role resource: "+want.Source+"\n\n# "+page+"\n") {
			t.Errorf("prompt does not include %s", page)
		}
	}
}

func TestPrompt_FailsWhenAResourceIsMissing(t *testing.T) {

	if _, _, err := Prompt(t.TempDir(), testSchedule, Coder, "the title"); err == nil {
		t.Errorf("Prompt succeeded without a handbook")
	}
}
