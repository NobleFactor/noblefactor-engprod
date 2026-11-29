// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
)

// testSchedule is the schedule key the tests assign.
const testSchedule = "NobleFactor/noblefactor-engprod#551"

// openAgyIndex creates an empty agy conversation index under a temporary home directory, which becomes $HOME for the
// test, and returns the index.
//
// Parameters:
//   - t: the test
//
// Returns:
//   - *sql.DB: the open index, closed when the test ends
func openAgyIndex(t *testing.T) *sql.DB {

	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	data := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(data, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	index, err := sql.Open("sqlite", filepath.Join(data, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = index.Close() })
	for _, statement := range []string{
		`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, workspace_uris TEXT, ` +
			`parent_conversation_id TEXT)`,
		`CREATE VIRTUAL TABLE conversations_fts USING fts5(conversation_id, chunk_index, user_body)`,
	} {
		if _, err := index.Exec(statement); err != nil {
			t.Fatalf("Exec(%q): %v", statement, err)
		}
	}

	return index
}

// insert runs one INSERT on an index, failing the test when it fails.
//
// Parameters:
//   - t: the test
//   - index: the index
//   - statement: the INSERT statement
//   - values: its parameters
func insert(t *testing.T, index *sql.DB, statement string, values ...any) {

	t.Helper()
	if _, err := index.Exec(statement, values...); err != nil {
		t.Fatalf("Exec(%q): %v", statement, err)
	}
}

// --- Agy.Inventory ---

func TestAgyInventory_ReadsTitlesMarkersAndWorkspaces(t *testing.T) {

	index := openAgyIndex(t)
	summary := `INSERT INTO conversation_summaries VALUES (?, ?, ?, ?)`
	chunk := `INSERT INTO conversations_fts VALUES (?, ?, ?)`
	insert(t, index, summary, "11111111-1111-4111-8111-111111111111",
		"NobleFactor/noblefactor-engprod #551 | Schedule: engineering handbook | Compliance auditor",
		`["file:///work/My%20Dir"]`, nil)
	insert(t, index, summary, "22222222-2222-4222-8222-222222222222", "Untitled", nil, nil)
	insert(t, index, chunk, "22222222-2222-4222-8222-222222222222", "10", "a later chunk")
	insert(t, index, chunk, "22222222-2222-4222-8222-222222222222", "2",
		"  "+assignment.Marker(testSchedule, assignment.Reviewer)+"\nOwner: the owner")
	insert(t, index, summary, "33333333-3333-4333-8333-333333333333", "A child", nil,
		"11111111-1111-4111-8111-111111111111")
	insert(t, index, summary, "{44444444-4444-4444-8444-44444444444A}", "Something else", "[]", nil)

	agy := &Agy{base: base{config: Config{Directory: "/launch", Role: assignment.Auditor, Schedule: testSchedule,
		Workspace: t.TempDir()}}}
	records, err := agy.Inventory()
	if err != nil {
		t.Fatalf("Inventory: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("records = %+v; want three top-level conversations", records)
	}
	titled := records["11111111-1111-4111-8111-111111111111"]
	if !titled.AssignedTo(testSchedule, assignment.Auditor) ||
		titled.Assignment.Label != "Schedule: engineering handbook" || titled.Cwd != "/work/My Dir" {
		t.Errorf("titled conversation = %+v", titled)
	}
	marked := records["22222222-2222-4222-8222-222222222222"]
	if !marked.AssignedTo(testSchedule, assignment.Reviewer) || marked.Cwd != "/launch" {
		t.Errorf("marked conversation = %+v", marked)
	}
	other, ok := records["44444444-4444-4444-8444-44444444444a"]
	if !ok || other.Assignment != nil || other.Cwd != "/launch" {
		t.Errorf("unassigned conversation = %+v, %v", other, ok)
	}
}

func TestAgyInventory_ImportsPrototypeRecords(t *testing.T) {

	index := openAgyIndex(t)
	insert(t, index, `INSERT INTO conversation_summaries VALUES (?, ?, ?, ?)`,
		"55555555-5555-4555-8555-555555555555", "Untitled", nil, nil)
	workspace := t.TempDir()
	legacy := filepath.Join(workspace, "scratch", "agy-sessions", "551", "planner")
	if err := os.MkdirAll(legacy, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	record := `{"conversation_id": "55555555-5555-4555-8555-555555555555", "schedule": "` + testSchedule + `", ` +
		`"role": "Planner", "requested_title": "NobleFactor/noblefactor-engprod #551 | Schedule: engineering ` +
		`handbook | Planner"}`
	if err := os.WriteFile(filepath.Join(legacy, "session.json"), []byte(record), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	agy := &Agy{base: base{config: Config{Directory: "/launch", Role: assignment.Auditor, Schedule: testSchedule,
		Workspace: workspace}}}
	records, err := agy.Inventory()
	if err != nil {
		t.Fatalf("Inventory: %v", err)
	}
	row := records["55555555-5555-4555-8555-555555555555"]
	if !row.AssignedTo(testSchedule, assignment.Planner) || row.Assignment.Label != "Schedule: engineering handbook" {
		t.Errorf("imported conversation = %+v", row)
	}
}

func TestAgyInventory_RejectsAPrototypeSessionMissingFromTheIndex(t *testing.T) {

	openAgyIndex(t)
	workspace := t.TempDir()
	legacy := filepath.Join(workspace, "scratch", "agy-sessions")
	if err := os.MkdirAll(legacy, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	record := `{"conversation_id": "66666666-6666-4666-8666-666666666666", "schedule": "` + testSchedule + `", ` +
		`"role": "Compliance auditor"}`
	if err := os.WriteFile(filepath.Join(legacy, "session.json"), []byte(record), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	agy := &Agy{base: base{config: Config{Role: assignment.Auditor, Schedule: testSchedule, Workspace: workspace}}}
	if _, err := agy.Inventory(); err == nil || !strings.Contains(err.Error(), "missing from the native index") {
		t.Errorf("Inventory error = %v; want the missing-session error", err)
	}
}

func TestAgyInventory_RejectsHistoryWithoutItsIndex(t *testing.T) {

	home := t.TempDir()
	t.Setenv("HOME", home)
	conversations := filepath.Join(home, ".gemini", "antigravity-cli", "conversations")
	if err := os.MkdirAll(conversations, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(conversations, "one.db"), nil, 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	agy := &Agy{base: base{config: Config{Workspace: t.TempDir()}}}
	if _, err := agy.Inventory(); err == nil {
		t.Errorf("Inventory succeeded with history but no index")
	}
}

func TestAgyInventory_ReturnsNothingWithoutHistory(t *testing.T) {

	t.Setenv("HOME", t.TempDir())
	agy := &Agy{base: base{config: Config{Workspace: t.TempDir()}}}
	records, err := agy.Inventory()
	if err != nil || len(records) != 0 {
		t.Errorf("Inventory = %+v, %v; want nothing", records, err)
	}
}

// --- uuidText ---

func TestUUIDText_AcceptsPythonSpellings(t *testing.T) {

	want := "01a219e1-234b-7b12-97de-729191d2f449"
	for _, value := range []string{want, strings.ToUpper(want), "{" + want + "}", "urn:uuid:" + want,
		strings.ReplaceAll(want, "-", "")} {
		if got, err := uuidText(value); err != nil || got != want {
			t.Errorf("uuidText(%q) = %q, %v; want %q", value, got, err, want)
		}
	}
}

func TestUUIDText_RejectsOtherValues(t *testing.T) {

	for _, value := range []string{"", "not-a-uuid", "01a219e1-234b-7b12-97de-729191d2f44",
		"01a219e1-234b-7b12-97de-729191d2f4490"} {
		if got, err := uuidText(value); err == nil {
			t.Errorf("uuidText(%q) = %q; want an error", value, got)
		}
	}
}

// --- newUUID ---

func TestNewUUID_ReturnsACanonicalVersion4UUID(t *testing.T) {

	value, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID: %v", err)
	}
	if canonical, err := uuidText(value); err != nil || canonical != value || value[14] != '4' ||
		!strings.ContainsRune("89ab", rune(value[19])) {
		t.Errorf("newUUID = %q", value)
	}
}
