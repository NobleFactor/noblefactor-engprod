// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
)

// prototypeRecord is a record as the Python prototype writes it, nulls included.
const prototypeRecord = `{
  "host": "codex",
  "schedule": "NobleFactor/noblefactor-engprod#551",
  "role": "reviewer",
  "title": "NobleFactor/noblefactor-engprod #551 | Schedule: engineering handbook | Reviewer",
  "directory": "/home/agent/Workspace/NobleFactor",
  "state": "ready",
  "created_at": "2026-11-26T22:01:54.755417+00:00",
  "sources": [
    {
      "source": "/home/agent/Workspace/NobleFactor/noblefactor-engprod/docs/engineering/agents/commandments.md",
      "sha256": "593717fe8c8957e491ddd727946ad4e222304efdbd44ee3668054ff4502889ce"
    }
  ],
  "requested_model": null,
  "model": "gpt-6.1-sol",
  "model_provider": "openai",
  "session_id": "01a219e1-234b-7b12-97de-729191d2f449",
  "initialization_turn_id": "01a219e1-2769-7c40-af5b-21890d35ab73"
}
`

// recordPath returns the path of a record in a temporary state directory that does not exist yet.
//
// Parameters:
//   - t: the test
//
// Returns:
//   - string: the record's path
func recordPath(t *testing.T) string {

	t.Helper()
	return filepath.Join(t.TempDir(), "noblefactor", "noblefactor-engprod", "551", "coder", "session.json")
}

// --- Save ---

func TestSave_WritesAPrivateRecordThatLoadReads(t *testing.T) {

	path := recordPath(t)
	created := "2026-11-27T00:00:00.000000+00:00"
	record := &Record{CreatedAt: &created, Host: "claude", Role: assignment.Coder,
		Schedule: "NobleFactor/noblefactor-engprod#551", State: "creating", Title: "design & plan"}
	if err := record.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o; want 600", mode)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(data), `"title": "design & plan"`) || !strings.HasSuffix(string(data), "}\n") {
		t.Errorf("record text = %s", data)
	}
	if leftovers, _ := filepath.Glob(path + ".*.tmp"); len(leftovers) > 0 {
		t.Errorf("temporary files remain: %v", leftovers)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Title != record.Title || loaded.Role != record.Role || loaded.CreatedAt == nil ||
		*loaded.CreatedAt != created {
		t.Errorf("Load = %+v; want %+v", loaded, record)
	}
}

// --- Load ---

func TestLoad_ReturnsNilWhenNoRecordIsSaved(t *testing.T) {

	record, err := Load(recordPath(t))
	if record != nil || err != nil {
		t.Errorf("Load = %+v, %v; want nil, nil", record, err)
	}
}

func TestLoad_ReadsAPrototypeRecord(t *testing.T) {

	path := recordPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(prototypeRecord), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	record, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if record.Role != assignment.Reviewer || record.SessionID != "01a219e1-234b-7b12-97de-729191d2f449" ||
		record.RequestedModel != "" || record.Model != "gpt-6.1-sol" || len(record.Sources) != 1 ||
		record.InitializationTurnID != "01a219e1-2769-7c40-af5b-21890d35ab73" {
		t.Errorf("Load = %+v", record)
	}
}

// --- Acquire ---

func TestAcquire_CreatesTheLockFileAndItsDirectory(t *testing.T) {

	path := filepath.Join(t.TempDir(), "claude", "daemon-start.lock")
	lock, err := Acquire(path)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("Stat: %v", err)
	}
	if err := lock.Release(); err != nil {
		t.Errorf("Release: %v", err)
	}
}

func TestAcquire_BlocksUntilTheHolderReleases(t *testing.T) {

	path := filepath.Join(t.TempDir(), "creation.lock")
	first, err := Acquire(path)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}

	acquired := make(chan *Lock, 1)
	go func() {
		second, err := Acquire(path)
		if err != nil {
			t.Errorf("second Acquire: %v", err)
		}
		acquired <- second
	}()

	select {
	case <-acquired:
		t.Fatalf("a second Acquire succeeded while the lock was held")
	case <-time.After(200 * time.Millisecond):
	}
	if err := first.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	select {
	case second := <-acquired:
		if second != nil {
			_ = second.Release()
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the second Acquire did not succeed after Release")
	}
}
