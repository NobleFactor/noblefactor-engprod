// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

// Package host adapts the agent hosts, Antigravity (agy), Claude Code (claude), Codex (codex) and opencode (opencode),
// to the launcher's one contract: probe and start the host's daemon, inventory its native sessions, create a role
// session once, and return the command that attaches a terminal to it.
package host

import (
	"fmt"
	"os/exec"
	"slices"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// The daemon states State reports.
const (
	Absent  = "absent"  // the daemon is not running and can be started
	Running = "running" // the daemon is running
)

var (
	// Names lists the hosts New adapts.
	Names = []string{"agy", "claude", "codex", "opencode"}
)

// Host is one agent host's adapter.
type Host interface {
	// Attach returns the command line that attaches a terminal to the record's native session, binary first.
	Attach(record *state.Record, row Row) ([]string, error)

	// Binary returns the path of the host's binary.
	Binary() string

	// Close releases any connection to the host's daemon.
	Close() error

	// Create creates the record's native session, sends its initialization prompt and saves the session's ID in the
	// record at path.
	Create(record *state.Record, path string) error

	// Inventory returns the host's native sessions keyed by canonical session ID.
	Inventory() (map[string]Row, error)

	// Start starts the host's daemon; stateDir holds the per-host launcher state, logs among it.
	Start(stateDir string) error

	// State reports whether the host's daemon is Running or Absent.
	State() (string, error)
}

// region EXPORTED FUNCTIONS

// Assigned returns the IDs of the sessions assigned to a schedule and role.
//
// Parameters:
//   - records: a host's inventory
//   - schedule: schedule key
//   - role: role key
//
// Returns:
//   - []string: the assigned session IDs, sorted
func Assigned(records map[string]Row, schedule string, role assignment.Role) []string {

	var identities []string
	for identity, row := range records {
		if row.AssignedTo(schedule, role) {
			identities = append(identities, identity)
		}
	}
	slices.Sort(identities)

	return identities
}

// New returns the adapter for the named host, with the host's binary resolved on PATH.
//
// Parameters:
//   - name: agy, claude, codex or opencode
//   - config: the launch options the adapter reads
//
// Returns:
//   - Host: the adapter
//   - error: non-nil when the name is not a host or the host's binary is not on PATH
func New(name string, config Config) (Host, error) {

	if !slices.Contains(Names, name) {
		return nil, fmt.Errorf("unknown host: %s", name)
	}
	binary, err := exec.LookPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s is not on PATH", name)
	}

	shared := base{binary: binary, config: config}
	switch name {
	case "agy":
		return &Agy{base: shared}, nil
	case "claude":
		return &Claude{base: shared}, nil
	case "codex":
		return &Codex{base: shared}, nil
	default:
		return &Opencode{base: shared, server: opencodeServer}, nil
	}
}

// endregion

// region SUPPORTING TYPES

// Config carries the launch options every host adapter reads.
type Config struct {
	Directory string          // working directory for a new session, and the default for a session that records none
	Handbook  string          // published shared handbook directory
	Model     string          // model for a new session; empty for the host's default; opencode's is provider/model
	Role      assignment.Role // role key
	Schedule  string          // schedule key
	Workspace string          // workspace root: working directory of host commands and home of prototype records
}

// Row describes one native session as a host's inventory reports it.
type Row struct {
	Archived     bool                   // codex and opencode: the session is archived
	Assignment   *assignment.Assignment // what the session's title or initialization marker names; nil when neither does
	BackgroundID string                 // claude: the background agent that runs the session; empty when none does
	Cwd          string                 // working directory the session records; empty when unknown
	Foreground   bool                   // claude: a live interactive process holds the session
	Title        string                 // native session title; empty when it has none
}

// AssignedTo reports whether the session is assigned to a schedule and role.
//
// Parameters:
//   - schedule: schedule key, compared without regard to case
//   - role: role key
//
// Returns:
//   - bool: true when the session's assignment names both
func (r Row) AssignedTo(schedule string, role assignment.Role) bool {

	return r.Assignment != nil && r.Assignment.Names(schedule, role)
}

// endregion
