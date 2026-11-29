// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/command"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// Interface Guard: Claude satisfies Host.
var _ Host = (*Claude)(nil)

const (
	// claudeCreateTimeout bounds claude --bg when it creates a session.
	claudeCreateTimeout = 120 * time.Second

	// claudeDiscoveryInterval is the wait between the inventories that look for a session claude has just created.
	claudeDiscoveryInterval = 250 * time.Millisecond

	// claudeDiscoveryPolls is the number of inventories that look for a session claude has just created.
	claudeDiscoveryPolls = 40

	// claudeResumeTimeout bounds claude --bg when it resumes a session in the background.
	claudeResumeTimeout = 90 * time.Second
)

var (
	// claudeCwdTerm marks a transcript line that may record the session's working directory.
	claudeCwdTerm = []byte(`"cwd"`)

	// claudeMarkerTerm marks a transcript line that may carry an assignment marker.
	claudeMarkerTerm = []byte("NobleFactor role assignment")

	// claudePID matches the process ID line that claude daemon status prints while the daemon runs.
	claudePID = regexp.MustCompile(`(?m)^pid:\s*[1-9][0-9]*`)

	// claudeTitleTerm marks a transcript line that may set the session's custom title.
	claudeTitleTerm = []byte(`"custom-title"`)
)

// Claude adapts Claude Code: its daemon, its background agents, its live sessions and its session transcripts.
type Claude struct {
	base
}

// region EXPORTED METHODS

// region Behaviors

// Attach returns the command that attaches a terminal to the record's session through its background agent.
//
// A session that no background agent runs is resumed in the background first, unless an interactive process holds
// it. The inventory is taken again before and after the resume, so a race with another terminal is detected rather
// than duplicated.
//
// Parameters:
//   - record: the session record
//   - row: the session's inventory row
//
// Returns:
//   - []string: the attach command line, binary first
//   - error: non-nil when an interactive process holds the session, the resume fails, or the result is ambiguous
func (c *Claude) Attach(record *state.Record, row Row) ([]string, error) {

	if row.BackgroundID != "" {
		return []string{c.binary, "attach", row.BackgroundID}, nil
	}
	if row.Foreground {
		return nil, errors.New("this role already has a foreground Claude session; run /bg there, then rerun this " +
			"launcher (no copy was created)")
	}

	records, err := c.Inventory()
	if err != nil {
		return nil, err
	}
	current := records[record.SessionID]
	if current.BackgroundID != "" {
		return []string{c.binary, "attach", current.BackgroundID}, nil
	}
	if current.Foreground {
		return nil, errors.New("the existing Claude session became active in another terminal; background it with " +
			"/bg before attaching")
	}

	if _, err := command.Output(record.Directory, claudeResumeTimeout, c.binary, "--bg", "--resume",
		record.SessionID, "--name", record.Title); err != nil {
		return nil, err
	}
	after, err := c.Inventory()
	if err != nil {
		return nil, err
	}
	resumed := after[record.SessionID]
	if resumed.BackgroundID == "" {
		return nil, errors.New("the original Claude session ID did not resume; inspect the saved session before " +
			"continuing")
	}
	if matching := Assigned(after, c.config.Schedule, c.config.Role); len(matching) != 1 ||
		matching[0] != record.SessionID {
		return nil, errors.New("a duplicate Claude assignment appeared after the resume; resolve it before attaching")
	}

	return []string{c.binary, "attach", resumed.BackgroundID}, nil
}

// Create creates the record's session as a background agent with the initialization prompt, then looks for it in the
// inventory, which the marker that opens its first message makes findable.
//
// Parameters:
//   - record: the session record being created
//   - path: the record's file
//
// Returns:
//   - error: non-nil when claude --bg fails, or the new session is not found exactly once
func (c *Claude) Create(record *state.Record, path string) error {

	prompt, err := c.initialize(record, path)
	if err != nil {
		return err
	}
	requested, err := newUUID()
	if err != nil {
		return err
	}
	record.RequestedSessionID = requested
	if err := record.Save(path); err != nil {
		return err
	}

	arguments := []string{"--bg", "--name", record.Title, "--session-id", requested}
	if c.config.Model != "" {
		arguments = append(arguments, "--model", c.config.Model)
	}
	arguments = append(arguments, prompt)
	output, err := command.Output(c.config.Directory, claudeCreateTimeout, c.binary, arguments...)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "initialization.stdout"), []byte(output),
		0o600); err != nil {
		return err
	}

	for range claudeDiscoveryPolls {
		records, err := c.Inventory()
		if err != nil {
			return err
		}
		matches := Assigned(records, c.config.Schedule, c.config.Role)
		if len(matches) > 1 {
			return errors.New("multiple Claude assignments appeared; no further agent will be created")
		}
		if len(matches) == 1 {
			return c.remember(record, path, matches[0])
		}
		time.Sleep(claudeDiscoveryInterval)
	}

	return errors.New("the new Claude session ID is not discoverable; inspect the saved creation intent before " +
		"retrying")
}

// Inventory returns Claude Code's sessions: those its transcripts record, updated by its live interactive sessions
// and by its background agents.
//
// Returns:
//   - map[string]Row: the sessions keyed by canonical session ID
//   - error: non-nil when a transcript, a live-session file or the agent inventory cannot be read
func (c *Claude) Inventory() (map[string]Row, error) {

	home, err := claudeHome()
	if err != nil {
		return nil, err
	}

	records := map[string]Row{}
	transcripts, err := filepath.Glob(filepath.Join(home, "projects", "*", "*.jsonl"))
	if err != nil {
		return nil, err
	}
	for _, path := range transcripts {
		identity, err := uuidText(strings.TrimSuffix(filepath.Base(path), ".jsonl"))
		if err != nil {
			continue
		}
		row, err := c.readTranscript(path)
		if err != nil {
			return nil, err
		}
		records[identity] = row
	}

	if err := readLiveSessions(home, records); err != nil {
		return nil, err
	}
	if err := c.readAgents(records); err != nil {
		return nil, err
	}

	return records, nil
}

// Start starts claude daemon run in its own session, detached from the launcher, logging to daemon-start.log.
//
// Parameters:
//   - stateDir: the per-host state directory that holds the log
//
// Returns:
//   - error: non-nil when the log cannot be opened or the daemon cannot be started
func (c *Claude) Start(stateDir string) error {

	log, err := os.OpenFile(filepath.Join(stateDir, "daemon-start.log"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()

	daemon := exec.Command(c.binary, "daemon", "run")
	daemon.Dir = c.config.Directory
	daemon.Stdout = log
	daemon.Stderr = log
	daemon.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := daemon.Start(); err != nil {
		return err
	}

	return daemon.Process.Release()
}

// State reports whether Claude Code's daemon is running.
//
// Returns:
//   - string: Running or Absent
//   - error: non-nil when the status command fails, reports a permission failure, or reports a state that is neither
func (c *Claude) State() (string, error) {

	result, err := command.Run(c.config.Workspace, command.DefaultTimeout, c.binary, "daemon", "status")
	if err != nil {
		return "", err
	}
	text := result.Text()
	if permissionFailure(text) {
		return "", errors.New(text)
	}
	if result.ExitCode == 0 && claudePID.MatchString(text) {
		return Running, nil
	}
	if result.ExitCode == 1 && strings.HasPrefix(strings.TrimLeftFunc(text, assignment.IsSpace), "not running") {
		return Absent, nil
	}

	return "", fmt.Errorf("unknown Claude daemon state:\n%s", text)
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// readAgents updates records from claude agents --json --all: each agent's title and directory, and the agent ID of
// each session a background agent runs.
//
// Parameters:
//   - records: the sessions read so far, updated in place
//
// Returns:
//   - error: non-nil when the agent inventory cannot be read or names a session ID that is not a UUID
func (c *Claude) readAgents(records map[string]Row) error {

	output, err := command.Output(c.config.Workspace, command.DefaultTimeout, c.binary, "agents", "--json", "--all")
	if err != nil {
		return err
	}
	var agents []claudeAgent
	if err := json.Unmarshal([]byte(output), &agents); err != nil {
		return fmt.Errorf("unexpected Claude agent inventory: %w", err)
	}

	for _, agent := range agents {
		identity, err := uuidText(agent.SessionID)
		if err != nil {
			return err
		}
		row := records[identity]
		row.Title = cmp.Or(agent.Name, row.Title)
		row.Cwd = cmp.Or(agent.Cwd, row.Cwd)
		row.BackgroundID = ""
		if agent.Kind == "background" {
			row.BackgroundID = agent.ID
		}
		if parsed, ok := assignment.ParseTitle(row.Title); ok {
			row.Assignment = &parsed
		}
		records[identity] = row
	}

	return nil
}

// readTranscript reads a session's title, first working directory and assignment marker from its transcript.
//
// Only lines that can carry one of the three are decoded; a line that does not decode, as the final line of a
// transcript being written can, is skipped.
//
// Parameters:
//   - path: the transcript, one JSON event per line
//
// Returns:
//   - Row: the session's row; its directory is the launch directory when the transcript records none
//   - error: non-nil when the transcript cannot be read or carries a malformed marker
func (c *Claude) readTranscript(path string) (Row, error) {

	file, err := os.Open(path)
	if err != nil {
		return Row{}, err
	}
	defer file.Close()

	var cwd, title string
	var marked *assignment.Assignment
	reader := bufio.NewReader(file)
	for {
		line, readErr := reader.ReadBytes('\n')
		hasTitle, hasMarker := bytes.Contains(line, claudeTitleTerm), bytes.Contains(line, claudeMarkerTerm)
		wantsCwd := cwd == "" && bytes.Contains(line, claudeCwdTerm)
		var event transcriptEvent
		if (hasTitle || hasMarker || wantsCwd) && json.Unmarshal(line, &event) == nil {
			cwd = cmp.Or(cwd, event.Cwd)
			if event.Type == "custom-title" {
				title = event.CustomTitle
			}
			if event.Type == "user" {
				found, ok, err := assignment.ParseMarker(messageText(event.Message.Content))
				if err != nil {
					return Row{}, err
				}
				if ok {
					marked = &found
				}
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return Row{}, readErr
		}
	}

	named := marked
	if parsed, ok := assignment.ParseTitle(title); ok {
		named = &parsed
	}
	return Row{Assignment: named, Cwd: cmp.Or(cwd, c.config.Directory), Title: title}, nil
}

// endregion

// endregion

// region SUPPORTING TYPES

// claudeAgent is one entry of claude agents --json --all.
type claudeAgent struct {
	Cwd       string `json:"cwd"`       // working directory
	ID        string `json:"id"`        // agent ID, which claude attach takes
	Kind      string `json:"kind"`      // "background" for a background agent
	Name      string `json:"name"`      // session title
	SessionID string `json:"sessionId"` // native session ID
}

// claudeSession is one live-session file in Claude Code's sessions directory.
type claudeSession struct {
	Cwd       string `json:"cwd"`       // working directory
	Name      string `json:"name"`      // session title
	PID       int    `json:"pid"`       // process that holds the session; zero when unrecorded
	SessionID string `json:"sessionId"` // native session ID
}

// transcriptEvent is the part of one transcript line that the inventory reads.
type transcriptEvent struct {
	CustomTitle string `json:"customTitle"` // the title a custom-title event sets
	Cwd         string `json:"cwd"`         // the working directory the event records
	Message     struct {
		Content json.RawMessage `json:"content"` // a string, or a list of content blocks
	} `json:"message"` // the message a user event carries
	Type string `json:"type"` // the event's type: custom-title, user, and others
}

// endregion

// region HELPER FUNCTIONS

// claudeHome returns Claude Code's configuration directory: $CLAUDE_CONFIG_DIR when set, otherwise ~/.claude.
//
// Returns:
//   - string: the configuration directory
//   - error: non-nil when the variable is unset and the home directory is unknown
func claudeHome() (string, error) {

	if configured, ok := os.LookupEnv("CLAUDE_CONFIG_DIR"); ok {
		return configured, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".claude"), nil
}

// isAlive reports whether a process exists, as sending it signal 0 tells.
//
// Parameters:
//   - pid: the process ID
//
// Returns:
//   - bool: true when the process exists, including one the launcher may not signal
//   - error: non-nil when the probe fails for another reason
func isAlive(pid int) (bool, error) {

	err := syscall.Kill(pid, 0)
	switch {
	case err == nil, errors.Is(err, syscall.EPERM):
		return true, nil
	case errors.Is(err, syscall.ESRCH):
		return false, nil
	}

	return false, err
}

// messageText returns a transcript message's text: its content when that is a string, or the text of its content
// blocks joined by newlines when it is a list.
//
// Parameters:
//   - content: the message's content
//
// Returns:
//   - string: the message's text; empty when the content is neither
func messageText(content json.RawMessage) string {

	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var blocks []json.RawMessage
	if json.Unmarshal(content, &blocks) != nil {
		return ""
	}

	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		var fields map[string]json.RawMessage
		if json.Unmarshal(block, &fields) != nil || fields == nil {
			continue
		}
		var part string
		_ = json.Unmarshal(fields["text"], &part)
		parts = append(parts, part)
	}

	return strings.Join(parts, "\n")
}

// readLiveSessions updates records from Claude Code's live-session files: each live session's title and directory,
// marked as held by an interactive process. A file whose process has exited is skipped.
//
// Parameters:
//   - home: Claude Code's configuration directory
//   - records: the sessions read so far, updated in place
//
// Returns:
//   - error: non-nil when a live-session file cannot be read or parsed, or its process cannot be probed
func readLiveSessions(home string, records map[string]Row) error {

	paths, err := filepath.Glob(filepath.Join(home, "sessions", "*.json"))
	if err != nil {
		return err
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var session claudeSession
		if err := json.Unmarshal(data, &session); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		identity, err := uuidText(session.SessionID)
		if err != nil {
			return err
		}
		if session.PID != 0 {
			alive, err := isAlive(session.PID)
			if err != nil {
				return err
			}
			if !alive {
				continue
			}
		}

		row := records[identity]
		row.Title = cmp.Or(session.Name, row.Title)
		row.Cwd = cmp.Or(session.Cwd, row.Cwd)
		if parsed, ok := assignment.ParseTitle(row.Title); ok {
			row.Assignment = &parsed
		}
		row.Foreground = true
		records[identity] = row
	}

	return nil
}

// endregion
