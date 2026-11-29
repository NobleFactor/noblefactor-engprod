// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// testSessionID is a session ID in the form opencode issues.
const testSessionID = "ses_de00aaf27ffe8RpWBmE0TluTAc"

// opencodeAgainst starts a test server that answers with handler and returns an adapter whose requests go to it.
//
// Parameters:
//   - t: the test
//   - config: the adapter's launch options
//   - handler: the test server's handler
//
// Returns:
//   - *Opencode: the adapter; its test server is closed when the test ends
func opencodeAgainst(t *testing.T, config Config, handler http.HandlerFunc) *Opencode {

	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &Opencode{base: base{binary: "/bin/opencode", config: config}, server: server.URL}
}

// decodeBody decodes a test request's JSON body, failing the test when it does not decode.
//
// Parameters:
//   - t: the test
//   - r: the request
//   - value: where the body is decoded
func decodeBody(t *testing.T, r *http.Request, value any) {

	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(value); err != nil {
		t.Errorf("decode %s %s: %v", r.Method, r.URL.Path, err)
	}
}

// writeHandbook writes a handbook that holds the commandments and a role's page, and returns its directory.
//
// Parameters:
//   - t: the test
//   - role: the role whose page the handbook holds
//
// Returns:
//   - string: the handbook directory
func writeHandbook(t *testing.T, role assignment.Role) string {

	t.Helper()
	handbook := t.TempDir()
	agents := filepath.Join(handbook, "agents")
	if err := os.MkdirAll(agents, 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	for _, page := range []string{"commandments.md", role.Page()} {
		if err := os.WriteFile(filepath.Join(agents, page), []byte("# "+page+"\n"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	return handbook
}

// --- New ---

func TestNew_AdaptsOpencodeThroughItsServer(t *testing.T) {

	directory := t.TempDir()
	binary := filepath.Join(directory, "opencode")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv("PATH", directory)

	adapter, err := New("opencode", Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	opencode, ok := adapter.(*Opencode)
	if !ok || opencode.Binary() != binary || opencode.server != "http://127.0.0.1:4096" {
		t.Errorf("New(opencode) = %#v", adapter)
	}
}

// --- Opencode.Attach ---

func TestOpencodeAttach_RenamesADriftedTitleAndAttachesThroughTheServer(t *testing.T) {

	title := assignment.Title(testSchedule, "engineering handbook", assignment.Planner)
	var renamed atomic.Bool
	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, r *http.Request) {
		var rename opencodeTitle
		decodeBody(t, r, &rename)
		if r.Method != http.MethodPatch || r.URL.Path != "/session/"+testSessionID ||
			r.URL.Query().Get("directory") != "/work/a" || rename.Title != title {
			t.Errorf("request = %s %s, body %+v", r.Method, r.URL, rename)
		}
		renamed.Store(true)
		_, _ = io.WriteString(w, `{"id":"`+testSessionID+`"}`)
	})

	record := &state.Record{Directory: "/work/a", SessionID: testSessionID, Title: title}
	argv, err := opencode.Attach(record, Row{Cwd: "/work/a", Title: "Renamed in the TUI"})
	if err != nil {
		t.Fatalf("Attach: %v", err)
	}
	want := []string{"/bin/opencode", "attach", opencode.server, "--dir", "/work/a", "--session", testSessionID}
	if !slices.Equal(argv, want) || !renamed.Load() {
		t.Errorf("Attach = %q, renamed %v; want %q, renamed", argv, renamed.Load(), want)
	}
}

func TestOpencodeAttach_KeepsAMatchingTitle(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
	})

	record := &state.Record{Directory: "/work/a", SessionID: testSessionID, Title: "Same"}
	if _, err := opencode.Attach(record, Row{Title: "Same"}); err != nil {
		t.Errorf("Attach: %v", err)
	}
}

func TestOpencodeAttach_RejectsAnArchivedSession(t *testing.T) {

	opencode := &Opencode{}
	if _, err := opencode.Attach(&state.Record{SessionID: testSessionID}, Row{Archived: true}); err == nil ||
		!strings.Contains(err.Error(), "archived") {
		t.Errorf("Attach error = %v; want the archived-session error", err)
	}
}

// --- Opencode.Create ---

func TestOpencodeCreate_CreatesTheSessionAndSendsTheInitializationPrompt(t *testing.T) {

	title := assignment.Title(testSchedule, "engineering handbook", assignment.Designer)
	var prompted atomic.Bool
	config := Config{Directory: "/work/a", Handbook: writeHandbook(t, assignment.Designer), Model: "openai/gpt-5.1",
		Role: assignment.Designer, Schedule: testSchedule}
	opencode := opencodeAgainst(t, config, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Query().Get("directory") != "/work/a" {
			t.Errorf("request = %s %s", r.Method, r.URL)
		}
		switch r.URL.Path {
		case "/session":
			var options opencodeSessionOptions
			decodeBody(t, r, &options)
			if options.Title != title || options.Model == nil || options.Model.ProviderID != "openai" ||
				options.Model.ID != "gpt-5.1" {
				t.Errorf("session options = %+v", options)
			}
			_, _ = io.WriteString(w, `{"id":"`+testSessionID+`","directory":"/work/a"}`)
		case "/session/" + testSessionID + "/prompt_async":
			var prompt opencodePrompt
			decodeBody(t, r, &prompt)
			marker := assignment.Marker(testSchedule, assignment.Designer)
			if len(prompt.Parts) != 1 || prompt.Parts[0].Type != "text" ||
				!strings.HasPrefix(prompt.Parts[0].Text, marker) || prompt.Model == nil ||
				prompt.Model.ProviderID != "openai" || prompt.Model.ModelID != "gpt-5.1" {
				t.Errorf("prompt = %+v", prompt)
			}
			prompted.Store(true)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
	})

	path := filepath.Join(t.TempDir(), "session.json")
	record := &state.Record{Title: title}
	if err := opencode.Create(record, path); err != nil {
		t.Fatalf("Create: %v", err)
	}
	saved, err := state.Load(path)
	if err != nil || saved == nil || saved.SessionID != testSessionID || saved.RequestedModel != "openai/gpt-5.1" ||
		len(saved.Sources) != 2 {
		t.Errorf("saved record = %+v, %v", saved, err)
	}
	if !prompted.Load() {
		t.Errorf("Create did not send the initialization prompt")
	}
}

func TestOpencodeCreate_RejectsAModelThatNamesNoProvider(t *testing.T) {

	var requests atomic.Int32
	opencode := opencodeAgainst(t, Config{Model: "gpt-5.1"}, func(_ http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
	})

	err := opencode.Create(&state.Record{}, filepath.Join(t.TempDir(), "session.json"))
	if err == nil || !strings.Contains(err.Error(), "provider/model") || requests.Load() != 0 {
		t.Errorf("Create error = %v after %d requests; want the provider/model error before any", err,
			requests.Load())
	}
}

func TestOpencodeCreate_RejectsASessionIDOpencodeDoesNotIssue(t *testing.T) {

	config := Config{Handbook: writeHandbook(t, assignment.Coder), Role: assignment.Coder, Schedule: testSchedule}
	opencode := opencodeAgainst(t, config, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"id":"../escape"}`)
	})

	path := filepath.Join(t.TempDir(), "session.json")
	if err := opencode.Create(&state.Record{Title: "T"}, path); err == nil ||
		!strings.Contains(err.Error(), "unexpected session ID") {
		t.Errorf("Create error = %v; want the unexpected-ID error", err)
	}
}

// --- Opencode.Inventory ---

func TestOpencodeInventory_ReadsTitlesDirectoriesAndArchivedSessions(t *testing.T) {

	title := assignment.Title(testSchedule, "engineering handbook", assignment.Designer)
	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.URL.Path != "/experimental/session" || query.Get("archived") != "true" || query.Get("roots") != "true" ||
			query.Get("limit") != "100" || query.Has("cursor") {
			t.Errorf("request = %s", r.URL)
		}
		_, _ = io.WriteString(w, `[`+
			`{"id":"ses_1A","title":"`+title+`","directory":"/work/a","time":{"created":1}},`+
			`{"id":"ses_2B","title":"Untitled","directory":"/work/b","time":{"created":1,"archived":2}},`+
			`{"id":"ses_3C","title":"A child","directory":"/work/a","parentID":"ses_1A","time":{"created":1}}]`)
	})

	records, err := opencode.Inventory()
	if err != nil {
		t.Fatalf("Inventory: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %+v; want the two top-level sessions", records)
	}
	if titled := records["ses_1A"]; !titled.AssignedTo(testSchedule, assignment.Designer) || titled.Archived ||
		titled.Assignment.Label != "engineering handbook" || titled.Cwd != "/work/a" {
		t.Errorf("titled session = %+v", titled)
	}
	if archived := records["ses_2B"]; archived.Assignment != nil || !archived.Archived || archived.Cwd != "/work/b" {
		t.Errorf("archived session = %+v", archived)
	}
}

func TestOpencodeInventory_ReadsEveryPage(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, r *http.Request) {
		switch cursor := r.URL.Query().Get("cursor"); cursor {
		case "":
			w.Header().Set("X-Next-Cursor", "200")
			_, _ = io.WriteString(w, `[{"id":"ses_new","title":"Newer","directory":"/work","time":{"updated":300}}]`)
		case "200":
			_, _ = io.WriteString(w, `[{"id":"ses_old","title":"Older","directory":"/work","time":{"updated":100}}]`)
		default:
			t.Errorf("unexpected cursor %q", cursor)
		}
	})

	records, err := opencode.Inventory()
	if err != nil {
		t.Fatalf("Inventory: %v", err)
	}
	if _, newer := records["ses_new"]; !newer || len(records) != 2 {
		t.Errorf("records = %+v; want the sessions on both pages", records)
	}
	if _, older := records["ses_old"]; !older {
		t.Errorf("records = %+v; want the session on the second page", records)
	}
}

func TestOpencodeInventory_RejectsARepeatedCursor(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Next-Cursor", "5")
		_, _ = io.WriteString(w, `[{"id":"ses_same","title":"T","directory":"/work"}]`)
	})

	if _, err := opencode.Inventory(); err == nil || !strings.Contains(err.Error(), "repeated a cursor") {
		t.Errorf("Inventory error = %v; want the repeated-cursor error", err)
	}
}

func TestOpencodeInventory_RejectsASessionIDOpencodeDoesNotIssue(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `[{"id":"../escape","title":"T","directory":"/work"}]`)
	})

	if _, err := opencode.Inventory(); err == nil || !strings.Contains(err.Error(), "unexpected session ID") {
		t.Errorf("Inventory error = %v; want the unexpected-ID error", err)
	}
}

// --- Opencode.State ---

func TestOpencodeState_ReportsARunningServer(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/global/health" {
			t.Errorf("request = %s %s", r.Method, r.URL)
		}
		_, _ = io.WriteString(w, `{"healthy":true,"version":"1.19.6"}`)
	})

	if daemon, err := opencode.State(); err != nil || daemon != Running {
		t.Errorf("State = %q, %v; want running", daemon, err)
	}
}

func TestOpencodeState_ReportsAnAbsentServer(t *testing.T) {

	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close()

	opencode := &Opencode{server: address}
	if daemon, err := opencode.State(); err != nil || daemon != Absent {
		t.Errorf("State = %q, %v; want absent", daemon, err)
	}
}

func TestOpencodeState_RejectsAnotherServiceOnThePort(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	if daemon, err := opencode.State(); err == nil {
		t.Errorf("State = %q; want an error for a port that no opencode server answers", daemon)
	}
}

func TestOpencodeState_SendsTheServerPassword(t *testing.T) {

	t.Setenv("OPENCODE_SERVER_PASSWORD", "secret")
	t.Setenv("OPENCODE_SERVER_USERNAME", "")
	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, r *http.Request) {
		if user, password, ok := r.BasicAuth(); !ok || user != "opencode" || password != "secret" {
			t.Errorf("basic auth = %q, %q, %v; want opencode, secret", user, password, ok)
		}
		_, _ = io.WriteString(w, `{"healthy":true,"version":"1.19.6"}`)
	})

	if _, err := opencode.State(); err != nil {
		t.Errorf("State: %v", err)
	}
}

// --- Opencode.awaitHealth ---

func TestOpencodeAwaitHealth_RetriesAProbeTheServerNeverAnswers(t *testing.T) {

	release := make(chan struct{})
	var requests atomic.Int32
	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			<-release
			return
		}
		_, _ = io.WriteString(w, `{"healthy":true,"version":"1.19.6"}`)
	})
	defer close(release)

	if err := opencode.awaitHealth(10 * time.Second); err != nil || requests.Load() < 2 {
		t.Errorf("awaitHealth = %v after %d requests; want success on a later probe", err, requests.Load())
	}
}

func TestOpencodeAwaitHealth_GivesUpAtItsLimit(t *testing.T) {

	opencode := opencodeAgainst(t, Config{}, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})

	if err := opencode.awaitHealth(300 * time.Millisecond); err == nil ||
		!strings.Contains(err.Error(), "did not answer") {
		t.Errorf("awaitHealth error = %v; want the did-not-answer error", err)
	}
}
