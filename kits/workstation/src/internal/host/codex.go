// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/codexrpc"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/command"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// Interface Guard: Codex satisfies Host.
var _ Host = (*Codex)(nil)

const (
	// codexPageSize is the number of threads one thread/list request asks for.
	codexPageSize = 100

	// codexRPCTimeout bounds each read and write on the daemon connection.
	codexRPCTimeout = 30 * time.Second
)

var (
	// codexAbsent matches the wording codex app-server daemon version uses when no daemon answers.
	codexAbsent = regexp.MustCompile(`(?i)no such file|connection refused|daemon.*not running|not installed`)

	// codexSourceKinds lists every thread source thread/list reports.
	codexSourceKinds = []string{"cli", "vscode", "exec", "appServer", "unknown"}

	// codexStopped lists the statuses codex app-server daemon version reports for a daemon that is not running.
	codexStopped = []string{"stopped", "notRunning", "not_running", "notInstalled", "not_installed"}
)

// Codex adapts the Codex CLI: its app-server daemon, reached over JSON-RPC on the daemon's Unix socket.
type Codex struct {
	base
	client  *codexrpc.Client // connection to the daemon; nil until first used
	version codexVersion     // the daemon's most recent version report
}

// region EXPORTED METHODS

// region Behaviors

// Attach returns the command that attaches a terminal to the record's thread through the daemon, renaming the thread
// to the record's title when its title differs.
//
// Parameters:
//   - record: the session record
//   - row: the thread's inventory row
//
// Returns:
//   - []string: the attach command line, binary first
//   - error: non-nil when the thread is archived or cannot be renamed
func (c *Codex) Attach(record *state.Record, row Row) ([]string, error) {

	if row.Archived {
		return nil, errors.New("the assigned Codex session is archived; recover that session before creating a " +
			"replacement")
	}
	if row.Title != record.Title {
		name := codexThreadName{Name: record.Title, ThreadID: record.SessionID}
		if err := c.request("thread/name/set", name, nil); err != nil {
			return nil, err
		}
	}

	return []string{c.binary, "--remote", "unix://" + c.version.SocketPath, "--cd", record.Directory, "resume",
		record.SessionID}, nil
}

// Close closes the connection to the daemon, if one is open.
//
// Returns:
//   - error: non-nil when the connection cannot be closed
func (c *Codex) Close() error {

	if c.client == nil {
		return nil
	}
	err := c.client.Close()
	c.client = nil

	return err
}

// Create starts the record's thread on the daemon, names it with the record's title and starts the initialization
// turn; the attached view then joins that running thread.
//
// Parameters:
//   - record: the session record being created
//   - path: the record's file
//
// Returns:
//   - error: non-nil when a daemon request fails or the record cannot be saved
func (c *Codex) Create(record *state.Record, path string) error {

	prompt, err := c.initialize(record, path)
	if err != nil {
		return err
	}

	var started codexThreadStart
	options := codexThreadOptions{Cwd: c.config.Directory, Ephemeral: false, Model: c.config.Model}
	if err := c.request("thread/start", options, &started); err != nil {
		return err
	}
	record.Model = started.Model
	record.ModelProvider = started.ModelProvider
	if err := c.remember(record, path, started.Thread.ID); err != nil {
		return err
	}

	name := codexThreadName{Name: record.Title, ThreadID: record.SessionID}
	if err := c.request("thread/name/set", name, nil); err != nil {
		return err
	}
	var turn codexTurnStart
	input := codexTurnOptions{Input: []codexInput{{Text: prompt, TextElements: []any{}, Type: "text"}},
		ThreadID: record.SessionID}
	if err := c.request("turn/start", input, &turn); err != nil {
		return err
	}
	record.InitializationTurnID = turn.Turn.ID

	return record.Save(path)
}

// Inventory returns the daemon's threads, active and archived, read page by page.
//
// Returns:
//   - map[string]Row: the threads keyed by canonical thread ID
//   - error: non-nil when a request fails, a thread ID is not a UUID, or pagination repeats a cursor
func (c *Codex) Inventory() (map[string]Row, error) {

	records := map[string]Row{}
	for _, archived := range []bool{false, true} {
		cursor := ""
		seen := map[string]bool{}
		for {
			list := codexThreadList{Archived: archived, Cursor: cursor, Limit: codexPageSize,
				ModelProviders: []string{}, SourceKinds: codexSourceKinds}
			var page codexThreadPage
			if err := c.request("thread/list", list, &page); err != nil {
				return nil, err
			}
			for _, thread := range page.Data {
				identity, err := uuidText(thread.ID)
				if err != nil {
					return nil, err
				}
				var named *assignment.Assignment
				if parsed, ok := assignment.ParseTitle(thread.Name); ok {
					named = &parsed
				}
				records[identity] = Row{Archived: archived, Assignment: named, Cwd: thread.Cwd, Title: thread.Name}
			}

			cursor = page.NextCursor
			if cursor == "" {
				break
			}
			if seen[cursor] {
				return nil, errors.New("codex pagination repeated a cursor; the inventory is incomplete")
			}
			seen[cursor] = true
		}
	}

	return records, nil
}

// Start starts the Codex app-server daemon.
//
// Returns:
//   - error: non-nil when codex app-server daemon start fails
func (c *Codex) Start(_ string) error {

	_, err := command.Output(c.config.Workspace, command.DefaultTimeout, c.binary, "app-server", "daemon", "start")
	return err
}

// State reports whether the Codex app-server daemon is running, keeping its version report, which names its socket.
//
// Returns:
//   - string: Running or Absent
//   - error: non-nil when the version command fails, reports a permission failure, or reports a state that is neither
func (c *Codex) State() (string, error) {

	result, err := command.Run(c.config.Workspace, command.DefaultTimeout, c.binary, "app-server", "daemon", "version")
	if err != nil {
		return "", err
	}
	text := result.Text()
	if permissionFailure(text) {
		return "", errors.New(text)
	}
	if result.ExitCode == 0 {
		var version codexVersion
		if err := json.Unmarshal([]byte(result.Stdout), &version); err != nil {
			return "", fmt.Errorf("unexpected Codex daemon version report: %w", err)
		}
		c.version = version
		if version.Status == "running" {
			return Running, nil
		}
		if slices.Contains(codexStopped, version.Status) {
			return Absent, nil
		}
	}
	if codexAbsent.MatchString(text) {
		return Absent, nil
	}

	return "", fmt.Errorf("unknown Codex daemon state:\n%s", text)
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// request sends one JSON-RPC request to the daemon, connecting first when needed, and decodes its result.
//
// Parameters:
//   - method: the JSON-RPC method
//   - params: the method's parameters
//   - result: where the result is decoded; nil to discard it
//
// Returns:
//   - error: non-nil when the daemon's socket is unknown, the request fails, or the result does not decode
func (c *Codex) request(method string, params any, result any) error {

	if c.client == nil {
		if c.version.SocketPath == "" {
			return errors.New("the Codex daemon reported no socket path")
		}
		client, err := codexrpc.Dial(c.version.SocketPath, codexRPCTimeout)
		if err != nil {
			return err
		}
		c.client = client
	}

	raw, err := c.client.Request(method, params)
	if err != nil {
		return err
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return fmt.Errorf("%s: unexpected result: %w", method, err)
	}

	return nil
}

// endregion

// endregion

// region SUPPORTING TYPES

// codexInput is one item of a turn's input.
type codexInput struct {
	Text         string `json:"text"`          // the item's text
	TextElements []any  `json:"text_elements"` // rich-text elements; none
	Type         string `json:"type"`          // "text"
}

// codexThread is one thread that thread/list reports.
type codexThread struct {
	Cwd  string `json:"cwd"`  // working directory
	ID   string `json:"id"`   // thread ID
	Name string `json:"name"` // thread title
}

// codexThreadList is the parameters of thread/list.
type codexThreadList struct {
	Archived       bool     `json:"archived"`         // list archived threads instead of active ones
	Cursor         string   `json:"cursor,omitempty"` // where the page starts; empty for the first page
	Limit          int      `json:"limit"`            // page size
	ModelProviders []string `json:"modelProviders"`   // providers to list; empty for all
	SourceKinds    []string `json:"sourceKinds"`      // thread sources to list
}

// codexThreadName is the parameters of thread/name/set.
type codexThreadName struct {
	Name     string `json:"name"`     // the thread's new title
	ThreadID string `json:"threadId"` // thread ID
}

// codexThreadOptions is the parameters of thread/start.
type codexThreadOptions struct {
	Cwd       string `json:"cwd"`             // working directory
	Ephemeral bool   `json:"ephemeral"`       // false: the thread persists
	Model     string `json:"model,omitempty"` // model; empty for the daemon's default
}

// codexThreadPage is one page of thread/list results.
type codexThreadPage struct {
	Data       []codexThread `json:"data"`       // the page's threads
	NextCursor string        `json:"nextCursor"` // where the next page starts; empty after the last
}

// codexThreadStart is the result of thread/start.
type codexThreadStart struct {
	Model         string `json:"model"`         // model the thread uses
	ModelProvider string `json:"modelProvider"` // provider of that model
	Thread        struct {
		ID string `json:"id"` // thread ID
	} `json:"thread"` // the started thread
}

// codexTurnOptions is the parameters of turn/start.
type codexTurnOptions struct {
	Input    []codexInput `json:"input"`    // the turn's input
	ThreadID string       `json:"threadId"` // thread ID
}

// codexTurnStart is the result of turn/start.
type codexTurnStart struct {
	Turn struct {
		ID string `json:"id"` // turn ID
	} `json:"turn"` // the started turn
}

// codexVersion is the daemon state that codex app-server daemon version reports.
type codexVersion struct {
	SocketPath string `json:"socketPath"` // the daemon's Unix socket
	Status     string `json:"status"`     // running, stopped, notRunning, notInstalled, and spellings of those
}

// endregion
