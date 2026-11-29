// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/command"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/host"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

const (
	// createdAtLayout formats a record's creation time as Python's datetime.isoformat does, with microseconds.
	createdAtLayout = "2006-01-02T15:04:05.000000-07:00"

	// daemonPollInterval is the wait between the probes of a starting daemon.
	daemonPollInterval = 200 * time.Millisecond

	// daemonPolls is the number of probes of a starting daemon before the launch gives up.
	daemonPolls = 50

	// starTimeout bounds star github schedule get.
	starTimeout = 90 * time.Second
)

// launcher carries one launch through daemon readiness, session choice, creation and attachment.
type launcher struct {
	host    host.Host // the requested host's adapter
	options options   // the parsed command-line options
}

// region UNEXPORTED METHODS

// region Behaviors

// Fallible actions

// adopt takes an existing native session as the role's session: it keeps the session's title when that has the
// session-title form, builds one otherwise, and saves the record.
//
// Parameters:
//   - paths: the role's state locations
//   - records: the host's inventory
//   - saved: the role's saved record; nil when none is saved
//   - identity: the session's ID
//
// Returns:
//   - *state.Record: the saved record
//   - host.Row: the session's inventory row
//   - error: non-nil when a title is needed and none can be resolved, or the record cannot be saved
func (l *launcher) adopt(paths sessionPaths, records map[string]host.Row, saved *state.Record,
	identity string) (*state.Record, host.Row, error) {

	row := records[identity]
	title := row.Title
	if !assignment.IsTitle(title) {
		label, err := l.scheduleLabel(records, saved)
		if err != nil {
			return nil, host.Row{}, err
		}
		title = assignment.Title(l.options.schedule, label, l.options.role)
	}

	record := saved
	if record == nil {
		record = &state.Record{Host: l.options.host, Schedule: l.options.schedule, Role: l.options.role, Title: title,
			State: "adopted"}
	}
	record.SessionID = identity
	record.Title = title
	record.Directory = cmp.Or(record.Directory, row.Cwd, l.options.directory)
	if err := record.Save(paths.record); err != nil {
		return nil, host.Row{}, err
	}

	return record, row, nil
}

// check prints the daemon's state and the role session's identity as JSON, changing nothing.
//
// Parameters:
//   - paths: the role's state locations
//
// Returns:
//   - error: non-nil when the daemon cannot be probed, the record or inventory cannot be read, or the session choice
//     is ambiguous
func (l *launcher) check(paths sessionPaths) error {

	daemon, err := l.host.State()
	if err != nil {
		return err
	}
	saved, err := state.Load(paths.record)
	if err != nil {
		return err
	}
	if daemon != host.Running {
		report := absentReport{Action: "start daemon, then inspect native sessions", Daemon: daemon,
			Host: l.options.host, Role: l.options.role.Name(), Schedule: l.options.schedule}
		if saved != nil && saved.SessionID != "" {
			report.SessionID = &saved.SessionID
		}
		return printJSON(report)
	}

	records, err := l.host.Inventory()
	if err != nil {
		return err
	}
	identity, err := chooseSession(records, saved, l.options.schedule, l.options.role)
	if err != nil {
		return err
	}

	report := runningReport{Action: "create once, then attach", Daemon: daemon, Host: l.options.host,
		Role: l.options.role.Name(), Schedule: l.options.schedule}
	if identity != "" {
		name := records[identity].Title
		report.Action, report.Name, report.SessionID = "attach existing", &name, &identity
	}

	return printJSON(report)
}

// create creates the role's native session once: it saves the intent before any native call, creates and
// initializes the session, and confirms that the inventory finds it as the role's only session.
//
// Parameters:
//   - paths: the role's state locations
//   - records: the host's inventory
//   - saved: the role's saved record; nil when none is saved
//
// Returns:
//   - *state.Record: the saved record, its state ready
//   - host.Row: the new session's inventory row
//   - error: non-nil when no title can be resolved, the creation fails, or the new session is not found exactly once
func (l *launcher) create(paths sessionPaths, records map[string]host.Row,
	saved *state.Record) (*state.Record, host.Row, error) {

	label, err := l.scheduleLabel(records, saved)
	if err != nil {
		return nil, host.Row{}, err
	}
	if label == "" {
		return nil, host.Row{}, errors.New("the Schedule has no usable title")
	}

	createdAt := time.Now().UTC().Format(createdAtLayout)
	record := &state.Record{CreatedAt: &createdAt, Directory: l.options.directory, Host: l.options.host,
		Role: l.options.role, Schedule: l.options.schedule, State: "creating",
		Title: assignment.Title(l.options.schedule, label, l.options.role)}
	if err := record.Save(paths.record); err != nil {
		return nil, host.Row{}, err
	}

	fmt.Printf("Creating %s\n", record.Title)
	if err := l.host.Create(record, paths.record); err != nil {
		return nil, host.Row{}, err
	}
	record.State = "ready"
	if err := record.Save(paths.record); err != nil {
		return nil, host.Row{}, err
	}

	records, err = l.host.Inventory()
	if err != nil {
		return nil, host.Row{}, err
	}
	row, ok := records[record.SessionID]
	if !ok {
		return nil, host.Row{}, errors.New("the new native session is not discoverable; its ID is saved and no " +
			"replacement will be created")
	}
	if _, err := chooseSession(records, record, l.options.schedule, l.options.role); err != nil {
		return nil, host.Row{}, err
	}

	return record, row, nil
}

// ensureDaemon starts the host's daemon unless it is running and waits until it is, holding the per-host lock so
// concurrent launches start it once.
//
// Parameters:
//   - base: the per-host state directory, which holds the lock and the daemon's start log
//
// Returns:
//   - error: non-nil when the daemon cannot be probed or started, or does not become ready
func (l *launcher) ensureDaemon(base string) error {

	lock, err := state.Acquire(filepath.Join(base, "daemon-start.lock"))
	if err != nil {
		return err
	}
	defer lock.Release()

	daemon, err := l.host.State()
	if err != nil {
		return err
	}
	if daemon == host.Running {
		return nil
	}

	fmt.Printf("Starting %s daemon.\n", l.options.host)
	if err := l.host.Start(base); err != nil {
		return err
	}
	for range daemonPolls {
		daemon, err := l.host.State()
		if err != nil {
			return err
		}
		if daemon == host.Running {
			return nil
		}
		time.Sleep(daemonPollInterval)
	}

	return errors.New("the daemon did not become ready; no agent was created")
}

// prepare chooses, adopts or creates the role's session and returns the command that attaches to it, holding the
// role's creation lock so that concurrent launches create one session.
//
// Parameters:
//   - paths: the role's state locations
//
// Returns:
//   - *state.Record: the role's saved record
//   - []string: the attach command line, binary first
//   - error: non-nil when the session choice is ambiguous, adoption or creation fails, the session's directory is
//     gone, or the host cannot attach
func (l *launcher) prepare(paths sessionPaths) (*state.Record, []string, error) {

	lock, err := state.Acquire(filepath.Join(paths.dir, "creation.lock"))
	if err != nil {
		return nil, nil, err
	}
	defer lock.Release()

	saved, err := state.Load(paths.record)
	if err != nil {
		return nil, nil, err
	}
	records, err := l.host.Inventory()
	if err != nil {
		return nil, nil, err
	}
	identity, err := chooseSession(records, saved, l.options.schedule, l.options.role)
	if err != nil {
		return nil, nil, err
	}

	var record *state.Record
	var row host.Row
	if identity != "" {
		record, row, err = l.adopt(paths, records, saved, identity)
	} else {
		record, row, err = l.create(paths, records, saved)
	}
	if err != nil {
		return nil, nil, err
	}

	if !isDirectory(record.Directory) {
		return nil, nil, fmt.Errorf("the original session directory is unavailable; recover it without creating a "+
			"replacement: %s", record.Directory)
	}
	argv, err := l.host.Attach(record, row)
	if err != nil {
		return nil, nil, err
	}

	fmt.Printf("Attaching %s\nNative session: %s\n", record.Title, record.SessionID)
	return record, argv, nil
}

// run performs the launch: under --check it inspects; otherwise it readies the daemon, prepares the session and
// replaces the launcher with the host's attach command, in the session's directory.
//
// Returns:
//   - error: non-nil when any step fails; on success run does not return
func (l *launcher) run() error {

	paths := l.paths()
	if l.options.check {
		return l.check(paths)
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("run this launcher in an interactive terminal; use --check for inspection")
	}
	if !isDirectory(l.options.directory) {
		return fmt.Errorf("working directory is unavailable: %s", l.options.directory)
	}

	if err := l.ensureDaemon(paths.base); err != nil {
		return err
	}
	record, argv, err := l.prepare(paths)
	if err != nil {
		return err
	}

	if err := l.host.Close(); err != nil {
		return err
	}
	if err := os.Chdir(record.Directory); err != nil {
		return err
	}

	return syscall.Exec(l.host.Binary(), argv, os.Environ())
}

// scheduleLabel resolves the Schedule's title for a session title, exactly as written, nothing added to it or taken
// from it: from --schedule-title, the saved record's title, another role's session on the Schedule, or, last, the title
// of the Schedule's issue, from star github schedule get.
//
// Parameters:
//   - records: the host's inventory
//   - saved: the role's saved record; nil when none is saved
//
// Returns:
//   - string: the Schedule's title, which may be empty
//   - error: non-nil when star is needed and is not on PATH, fails, or does not report the Schedule exactly once
func (l *launcher) scheduleLabel(records map[string]host.Row, saved *state.Record) (string, error) {

	if l.options.scheduleTitle != "" {
		return l.options.scheduleTitle, nil
	}
	if saved != nil && saved.Title != "" {
		if parsed, ok := assignment.ParseTitle(saved.Title); ok {
			return parsed.Label, nil
		}
	}

	var labels []string
	for _, row := range records {
		if row.Assignment != nil && strings.EqualFold(row.Assignment.Schedule, l.options.schedule) &&
			row.Assignment.Label != "" {
			labels = append(labels, row.Assignment.Label)
		}
	}
	if len(labels) > 0 {
		return slices.Min(labels), nil
	}

	star, err := exec.LookPath("star")
	if err != nil {
		return "", errors.New("star is required to resolve a new Schedule's name, or pass --schedule-title")
	}
	output, err := command.Output(l.options.workspace, starTimeout, star, "github", "schedule", "get",
		l.options.schedule, "--silent", "--output", "json")
	if err != nil {
		return "", err
	}
	var rows []scheduleRow
	if err := json.Unmarshal([]byte(output), &rows); err != nil {
		return "", fmt.Errorf("unexpected schedule get response: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(row scheduleRow) bool {
		return !strings.EqualFold(row.Issue, l.options.schedule) || row.Type != "Schedule"
	})
	if len(rows) != 1 {
		return "", errors.New("the requested issue is not the unique Schedule row")
	}

	return rows[0].Title, nil
}

// Actions

// paths locates the launcher state for the requested host, Schedule and role.
//
// Returns:
//   - sessionPaths: the per-host directory, the role's directory and the role's record
func (l *launcher) paths() sessionPaths {

	repository, number := assignment.SplitSchedule(l.options.schedule)
	base := filepath.Join(l.options.workspace, "scratch", "role-sessions", l.options.host)
	dir := filepath.Join(base, strings.ToLower(repository), number, string(l.options.role))

	return sessionPaths{base: base, dir: dir, record: filepath.Join(dir, "session.json")}
}

// endregion

// endregion

// region SUPPORTING TYPES

// absentReport is what --check prints when the host's daemon is not running.
type absentReport struct {
	Host      string  `json:"host"`       // agy, claude, codex or opencode
	Daemon    string  `json:"daemon"`     // the daemon's state
	Schedule  string  `json:"schedule"`   // schedule key
	Role      string  `json:"role"`       // role display name
	SessionID *string `json:"session_id"` // the saved session ID; null when none is saved
	Action    string  `json:"action"`     // what a launch would do
}

// runningReport is what --check prints when the host's daemon is running.
type runningReport struct {
	Host      string  `json:"host"`       // agy, claude, codex or opencode
	Daemon    string  `json:"daemon"`     // the daemon's state
	Schedule  string  `json:"schedule"`   // schedule key
	Role      string  `json:"role"`       // role display name
	SessionID *string `json:"session_id"` // the chosen session's ID; null when a launch would create one
	Name      *string `json:"name"`       // the chosen session's title; null when a launch would create one
	Action    string  `json:"action"`     // what a launch would do
}

// scheduleRow is the part of one star github schedule get row that the launch reads.
type scheduleRow struct {
	Issue string `json:"issue"` // the row's issue key
	Title string `json:"title"` // the issue's title
	Type  string `json:"type"`  // the issue's type: Schedule, Feature, Task and others
}

// sessionPaths locates the launcher state of one role session.
type sessionPaths struct {
	base   string // per-host state: <workspace>/scratch/role-sessions/<host>
	dir    string // per-role state: <base>/<owner>/<repository>/<number>/<role>, owner and repository lowercase
	record string // the role's record: <dir>/session.json
}

// endregion

// region HELPER FUNCTIONS

// chooseSession returns the native session that serves the role, reconciling the inventory with the saved record.
//
// The choice fails closed: two sessions with one assignment, a saved session missing from the inventory, a second
// session beside the saved one, and a recorded creation that never finished each stop the launch rather than create
// or attach to a copy.
//
// Parameters:
//   - records: the host's inventory
//   - saved: the role's saved record; nil when none is saved
//   - schedule: schedule key
//   - role: role key
//
// Returns:
//   - string: the session's ID; empty when the role has no session yet
//   - error: non-nil when the inventory and the record are ambiguous or disagree
func chooseSession(records map[string]host.Row, saved *state.Record, schedule string,
	role assignment.Role) (string, error) {

	matches := host.Assigned(records, schedule, role)
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple sessions have this Schedule and role: %s", strings.Join(matches, ", "))
	}
	if saved != nil {
		if !strings.EqualFold(saved.Schedule, schedule) || saved.Role != role {
			return "", errors.New("the saved assignment does not match the requested Schedule and role")
		}
		if identity := saved.SessionID; identity != "" {
			row, ok := records[identity]
			if !ok {
				return "", fmt.Errorf("the assigned session is missing: %s; recover it before creating a "+
					"replacement", identity)
			}
			if len(matches) == 1 && matches[0] != identity {
				return "", errors.New("a second session has this Schedule and role; resolve the duplicate before " +
					"attaching")
			}
			if row.Assignment != nil && !row.AssignedTo(schedule, role) {
				return "", errors.New("the saved session now names a different assignment")
			}
			return identity, nil
		}
		if len(matches) == 0 {
			return "", errors.New("an interrupted creation is recorded; inspect it before authorizing a replacement")
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}

	return "", nil
}

// isDirectory reports whether a path names an existing directory.
//
// Parameters:
//   - path: the path
//
// Returns:
//   - bool: true when the path exists and is a directory
func isDirectory(path string) bool {

	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// printJSON writes a value to standard output as indented JSON, without escaping HTML characters.
//
// Parameters:
//   - value: the value to write
//
// Returns:
//   - error: non-nil when the value cannot be encoded or written
func printJSON(value any) error {

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")

	return encoder.Encode(value)
}

// endregion
