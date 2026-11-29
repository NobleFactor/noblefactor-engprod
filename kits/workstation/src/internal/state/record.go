// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

// Package state keeps the launcher's durable state: one session record per host, Schedule and role, replaced
// atomically, and the advisory locks that serialize daemon start and session creation.
package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
)

// Record is the launcher's saved record of one role session, kept as session.json in the role's state directory.
//
// The JSON field names are the Python prototype's, so either launcher reads a record the other wrote.
type Record struct {
	Host                 string              `json:"host"`                             // agy, claude, codex or opencode
	Schedule             string              `json:"schedule"`                         // schedule key
	Role                 assignment.Role     `json:"role"`                             // role key
	Title                string              `json:"title"`                            // exact native session title
	Directory            string              `json:"directory,omitempty"`              // session working directory
	State                string              `json:"state"`                            // creating, ready or adopted
	CreatedAt            *string             `json:"created_at"`                       // creation time; nil if adopted
	SessionID            string              `json:"session_id,omitempty"`             // native session ID
	RequestedSessionID   string              `json:"requested_session_id,omitempty"`   // ID requested of claude
	RequestedModel       string              `json:"requested_model,omitempty"`        // model requested at creation
	Model                string              `json:"model,omitempty"`                  // model codex reported
	ModelProvider        string              `json:"model_provider,omitempty"`         // provider codex reported
	InitializationTurnID string              `json:"initialization_turn_id,omitempty"` // codex initialization turn
	Sources              []assignment.Source `json:"sources,omitempty"`                // role resources sent at creation
}

// region EXPORTED METHODS

// region Behaviors

// Save replaces the record at path atomically: it writes and syncs a temporary file beside it, then renames that file
// over the record, so a reader sees the old record or the new one and never a partial one.
//
// Parameters:
//   - path: the record's file; its directory is created when missing
//
// Returns:
//   - error: non-nil when the directory, the temporary file or the rename fails
func (r *Record) Save(path string) error {

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}

	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(r); err != nil {
		return err
	}

	temporary := path + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if err := writeSynced(temporary, data.Bytes()); err != nil {
		_ = os.Remove(temporary)
		return err
	}

	return os.Rename(temporary, path)
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// Load reads the record at path.
//
// Parameters:
//   - path: the record's file
//
// Returns:
//   - *Record: the record; nil when none is saved
//   - error: non-nil when the record exists but cannot be read or parsed
func Load(path string) (*Record, error) {

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &record, nil
}

// endregion

// region HELPER FUNCTIONS

// writeSynced creates a file readable only by its owner, writes data to it and syncs it to storage.
//
// Parameters:
//   - path: the file to create; it must not exist
//   - data: the file's content
//
// Returns:
//   - error: non-nil when the file exists or cannot be created, written or synced
func writeSynced(path string, data []byte) error {

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}
	return file.Sync()
}

// endregion
