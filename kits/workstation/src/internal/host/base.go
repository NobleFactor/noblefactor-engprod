// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"os"
	"path/filepath"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// base holds what every host adapter shares: its resolved binary and the launch options.
type base struct {
	binary string // path of the host's binary
	config Config // launch options
}

// region EXPORTED METHODS

// region State management

// Binary returns the path of the host's binary.
//
// Returns:
//   - string: the binary's path, as PATH resolved it
func (b *base) Binary() string {

	return b.binary
}

// endregion

// region Behaviors

// Close releases nothing; only the Codex adapter holds a connection to its daemon.
//
// Returns:
//   - error: always nil
func (b *base) Close() error {

	return nil
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// initialize builds the initialization prompt, records the request in the record at path and writes the prompt to
// assignment.txt beside the record.
//
// Parameters:
//   - record: the session record being created
//   - path: the record's file
//
// Returns:
//   - string: the initialization prompt
//   - error: non-nil when a shared role resource cannot be read or a file cannot be written
func (b *base) initialize(record *state.Record, path string) (string, error) {

	prompt, sources, err := assignment.Prompt(b.config.Handbook, b.config.Schedule, b.config.Role, record.Title)
	if err != nil {
		return "", err
	}
	record.Sources = sources
	record.RequestedModel = b.config.Model
	if err := record.Save(path); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "assignment.txt"), []byte(prompt), 0o600); err != nil {
		return "", err
	}

	return prompt, nil
}

// remember saves a native session ID, in canonical form, in the record at path.
//
// Parameters:
//   - record: the session record
//   - path: the record's file
//   - identity: the native session ID, as the host reported it
//
// Returns:
//   - error: non-nil when the ID is not a UUID or the record cannot be saved
func (b *base) remember(record *state.Record, path string, identity string) error {

	canonical, err := uuidText(identity)
	if err != nil {
		return err
	}
	record.SessionID = canonical

	return record.Save(path)
}

// endregion

// endregion
