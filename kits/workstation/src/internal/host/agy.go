// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	_ "modernc.org/sqlite" // registers the pure-Go SQLite driver that reads agy's conversation index

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/command"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// Interface Guard: Agy satisfies Host.
var _ Host = (*Agy)(nil)

const (
	// agyIndexQuery opens agy's conversation index read-only, waiting up to ten seconds for a writer's lock.
	agyIndexQuery = "mode=ro&_pragma=busy_timeout(10000)&_pragma=query_only(1)"
)

var (
	// agyAbsent matches the wording agy remote-control status uses for a daemon that is not running.
	agyAbsent = regexp.MustCompile(`(?i)(daemon|service).*(not running|not installed|not registered|not found|` +
		`stopped|inactive|unloaded|absent)|\bno\b.*\bdaemon`)

	// agyPID matches the daemon process ID that agy remote-control status prints while its daemon runs.
	agyPID = regexp.MustCompile(`Daemon pid\s*=\s*[1-9][0-9]*`)

	// agyRunning matches the daemon state that agy remote-control status prints while its daemon runs.
	agyRunning = regexp.MustCompile(`(?i)Daemon state\s*=\s*(running|active)\b`)
)

// Agy adapts the Antigravity CLI: its remote-control daemon and the conversation index it keeps in SQLite.
type Agy struct {
	base
}

// region EXPORTED METHODS

// region Behaviors

// Attach returns the command that attaches a terminal to the record's conversation through the remote-control daemon,
// renaming the conversation to the record's title when its title differs.
//
// Parameters:
//   - record: the session record
//   - row: the conversation's inventory row
//
// Returns:
//   - []string: the attach command line, binary first
//   - error: always nil
func (a *Agy) Attach(record *state.Record, row Row) ([]string, error) {

	argv := []string{a.binary, "--remote-control", "--conversation", record.SessionID}
	if row.Title != record.Title {
		argv = append(argv, "--prompt-interactive", "/rename "+record.Title)
	}

	return argv, nil
}

// Create creates the record's conversation by running the initialization prompt through agy --print.
//
// agy's stream-json output is copied to initialization.ndjson and its standard error to initialization.stderr beside
// the record. The conversation ID is saved as soon as an event names it, so an interrupted creation keeps it.
//
// Parameters:
//   - record: the session record being created
//   - path: the record's file
//
// Returns:
//   - error: non-nil when agy fails or ends without a conversation ID and a successful result
func (a *Agy) Create(record *state.Record, path string) error {

	prompt, err := a.initialize(record, path)
	if err != nil {
		return err
	}
	arguments := []string{"--output-format", "stream-json", "--print", prompt}
	if a.config.Model != "" {
		arguments = append(arguments, "--model", a.config.Model)
	}

	directory := filepath.Dir(path)
	events, err := os.OpenFile(filepath.Join(directory, "initialization.ndjson"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
		0o600)
	if err != nil {
		return err
	}
	defer events.Close()
	diagnostics, err := os.OpenFile(filepath.Join(directory, "initialization.stderr"),
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer diagnostics.Close()

	process := exec.Command(a.binary, arguments...)
	process.Dir = a.config.Directory
	process.Stdin = os.Stdin
	process.Stderr = diagnostics
	stdout, err := process.StdoutPipe()
	if err != nil {
		return err
	}
	if err := process.Start(); err != nil {
		return err
	}

	result, err := a.follow(stdout, events, record, path)
	if err != nil {
		_ = process.Process.Kill()
		_ = process.Wait()
		return err
	}
	waitErr := process.Wait()
	var exitError *exec.ExitError
	if waitErr != nil && !errors.As(waitErr, &exitError) {
		return waitErr
	}

	status, _ := result["status"].(string)
	if waitErr != nil || record.SessionID == "" || status != "SUCCESS" {
		return fmt.Errorf("agy initialization did not finish; its identity and logs are preserved in %s", directory)
	}
	return nil
}

// Inventory returns agy's top-level conversations, read from its conversation index.
//
// A conversation's assignment comes from its title or, failing that, from the marker that opens its first message.
// Records the earlier agy-only prototype saved under scratch/agy-sessions add the assignments they name.
//
// Returns:
//   - map[string]Row: the conversations keyed by canonical conversation ID
//   - error: non-nil when the index cannot be read, conversation history exists without it, or a record names a
//     conversation that is missing from it
func (a *Agy) Inventory() (map[string]Row, error) {

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	data := filepath.Join(home, ".gemini", "antigravity-cli")
	database := filepath.Join(data, "conversation_summaries.db")
	if _, err := os.Stat(database); errors.Is(err, os.ErrNotExist) {
		histories, err := filepath.Glob(filepath.Join(data, "conversations", "*.db"))
		if err != nil {
			return nil, err
		}
		if len(histories) > 0 {
			return nil, errors.New("agy history exists without its summary index; recover the index before " +
				"creating a session")
		}
		return map[string]Row{}, nil
	} else if err != nil {
		return nil, err
	}

	records, err := a.readIndex(database)
	if err != nil {
		return nil, err
	}
	if err := a.importLegacy(records); err != nil {
		return nil, err
	}

	return records, nil
}

// Start starts agy's remote-control daemon.
//
// Returns:
//   - error: non-nil when agy remote-control start fails
func (a *Agy) Start(_ string) error {

	_, err := command.Output(a.config.Workspace, command.DefaultTimeout, a.binary, "remote-control", "start")
	return err
}

// State reports whether agy's remote-control daemon is running.
//
// Returns:
//   - string: Running or Absent
//   - error: non-nil when the status command fails, reports a permission failure, or reports a state that is neither
func (a *Agy) State() (string, error) {

	result, err := command.Run(a.config.Workspace, command.DefaultTimeout, a.binary, "remote-control", "status")
	if err != nil {
		return "", err
	}
	text := result.Text()
	if permissionFailure(text) {
		return "", errors.New(text)
	}
	if result.ExitCode == 0 && agyRunning.MatchString(text) && agyPID.MatchString(text) {
		return Running, nil
	}
	if agyAbsent.MatchString(text) {
		return Absent, nil
	}

	return "", fmt.Errorf("unknown agy daemon state:\n%s", text)
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// follow copies agy's stream-json output to the event log line by line, saves the conversation ID from the first
// event that names one, and returns the payload of the result event.
//
// Parameters:
//   - stdout: agy's standard output
//   - events: the event log
//   - record: the session record being created
//   - path: the record's file
//
// Returns:
//   - map[string]any: the result event's payload; nil when no result event arrived
//   - error: non-nil when the output cannot be read or logged, or the conversation ID cannot be saved
func (a *Agy) follow(stdout io.Reader, events io.Writer, record *state.Record, path string) (map[string]any, error) {

	var result map[string]any
	reader := bufio.NewReader(stdout)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			if _, err := events.Write(line); err != nil {
				return nil, err
			}
			var event map[string]any
			if json.Unmarshal(line, &event) == nil {
				nested, _ := event["result"].(map[string]any)
				identity, _ := event["conversation_id"].(string)
				if identity == "" {
					identity, _ = nested["conversation_id"].(string)
				}
				if identity != "" && record.SessionID == "" {
					if err := a.remember(record, path, identity); err != nil {
						return nil, err
					}
				}
				if event["event"] == "result" {
					result = nested
				}
			}
		}
		if errors.Is(readErr, io.EOF) {
			return result, nil
		}
		if readErr != nil {
			return nil, readErr
		}
	}
}

// importLegacy adds to records the assignments that the earlier agy-only prototype saved under scratch/agy-sessions.
//
// Parameters:
//   - records: the conversations read from agy's index, updated in place
//
// Returns:
//   - error: non-nil when a saved record cannot be read or names this launch's assignment for a conversation that is
//     missing from the index
func (a *Agy) importLegacy(records map[string]Row) error {

	root := filepath.Join(a.config.Workspace, "scratch", "agy-sessions")
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // like the prototype's glob, the walk skips what it cannot read
		}
		if entry.IsDir() || entry.Name() != "session.json" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var saved legacyRecord
		if err := json.Unmarshal(data, &saved); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if saved.ConversationID == "" {
			return nil
		}

		row, known := records[saved.ConversationID]
		if !known {
			if !strings.EqualFold(saved.Schedule, a.config.Schedule) {
				return nil
			}
			role, err := assignment.ParseRole(saved.Role)
			if err != nil {
				return err
			}
			if role == a.config.Role {
				return fmt.Errorf("the previous launcher recorded a session that is missing from the native index: %s",
					saved.ConversationID)
			}
			return nil
		}

		schedule, err := assignment.ParseSchedule(saved.Schedule)
		if err != nil {
			return err
		}
		role, err := assignment.ParseRole(saved.Role)
		if err != nil {
			return err
		}
		label := ""
		if parsed, ok := assignment.ParseTitle(saved.RequestedTitle); ok {
			label = parsed.Label
		}
		row.Assignment = &assignment.Assignment{Schedule: schedule, Role: role, Label: label}
		records[saved.ConversationID] = row

		return nil
	})
}

// readIndex reads the top-level conversations from agy's conversation index.
//
// Parameters:
//   - database: the index's SQLite file
//
// Returns:
//   - map[string]Row: the conversations keyed by canonical conversation ID
//   - error: non-nil when the index cannot be queried, a conversation ID is not a UUID, or a marker or workspace URI
//     list is malformed
func (a *Agy) readIndex(database string) (map[string]Row, error) {

	source := url.URL{Scheme: "file", Path: database, RawQuery: agyIndexQuery}
	index, err := sql.Open("sqlite", source.String())
	if err != nil {
		return nil, err
	}
	defer index.Close()
	index.SetMaxOpenConns(1)

	summaries, err := readSummaries(index)
	if err != nil {
		return nil, err
	}

	records := make(map[string]Row, len(summaries))
	for _, summary := range summaries {
		if summary.parent != "" {
			continue
		}
		identity, err := uuidText(summary.id)
		if err != nil {
			return nil, err
		}

		var named *assignment.Assignment
		if parsed, ok := assignment.ParseTitle(summary.title); ok {
			named = &parsed
		} else {
			marked, found, err := firstMarker(index, identity)
			if err != nil {
				return nil, err
			}
			if found {
				named = &marked
			}
		}

		cwd, err := workspaceDirectory(summary.uris, a.config.Directory)
		if err != nil {
			return nil, err
		}
		records[identity] = Row{Assignment: named, Cwd: cwd, Title: summary.title}
	}

	return records, nil
}

// endregion

// endregion

// region SUPPORTING TYPES

// agySummary is one row of agy's conversation_summaries table.
type agySummary struct {
	id     string // conversation ID
	parent string // parent conversation ID; empty for a top-level conversation
	title  string // conversation title
	uris   string // JSON list of the conversation's workspace URIs
}

// legacyRecord is the part of an earlier agy-only prototype record that the inventory reads.
type legacyRecord struct {
	ConversationID string `json:"conversation_id"` // agy conversation ID
	RequestedTitle string `json:"requested_title"` // title the prototype requested
	Role           string `json:"role"`            // role, in any spelling ParseRole accepts
	Schedule       string `json:"schedule"`        // schedule key
}

// endregion

// region HELPER FUNCTIONS

// firstMarker returns the assignment named by the marker that opens a conversation's first message.
//
// Parameters:
//   - index: agy's conversation index
//   - identity: canonical conversation ID
//
// Returns:
//   - assignment.Assignment: the marked assignment
//   - bool: true when the first message opens with a marker
//   - error: non-nil when the index cannot be queried or the marker is malformed
func firstMarker(index *sql.DB, identity string) (assignment.Assignment, bool, error) {

	var body sql.NullString
	err := index.QueryRow(`SELECT user_body FROM conversations_fts WHERE conversation_id = ? `+
		`ORDER BY CAST(chunk_index AS INTEGER) LIMIT 1`, identity).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return assignment.Assignment{}, false, nil
	}
	if err != nil {
		return assignment.Assignment{}, false, err
	}

	return assignment.ParseMarker(strings.TrimLeftFunc(body.String, assignment.IsSpace))
}

// readSummaries reads every row of agy's conversation_summaries table.
//
// Parameters:
//   - index: agy's conversation index
//
// Returns:
//   - []agySummary: the rows, NULL columns read as empty
//   - error: non-nil when the table cannot be queried
func readSummaries(index *sql.DB) ([]agySummary, error) {

	rows, err := index.Query(`SELECT conversation_id, title, workspace_uris, parent_conversation_id ` +
		`FROM conversation_summaries`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []agySummary
	for rows.Next() {
		var id, title, uris, parent sql.NullString
		if err := rows.Scan(&id, &title, &uris, &parent); err != nil {
			return nil, err
		}
		summaries = append(summaries, agySummary{id: id.String, parent: parent.String, title: title.String,
			uris: uris.String})
	}

	return summaries, rows.Err()
}

// workspaceDirectory returns the directory named by a conversation's first workspace URI, when that is a file URI.
//
// Parameters:
//   - uris: the conversation's workspace URIs, as a JSON list; empty for none
//   - fallback: the directory to return when the first URI names none
//
// Returns:
//   - string: the directory
//   - error: non-nil when uris is not JSON
func workspaceDirectory(uris string, fallback string) (string, error) {

	if uris == "" {
		return fallback, nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(uris), &decoded); err != nil {
		return "", err
	}
	list, _ := decoded.([]any)
	if len(list) == 0 {
		return fallback, nil
	}
	first, _ := list[0].(string)
	if !strings.HasPrefix(first, "file://") {
		return fallback, nil
	}
	parsed, err := url.Parse(first)
	if err != nil {
		return fallback, nil //nolint:nilerr // a URI that does not parse names no directory
	}

	return parsed.Path, nil
}

// endregion
