// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/state"
)

// Interface Guard: Opencode satisfies Host.
var _ Host = (*Opencode)(nil)

const (
	// opencodeHostname is the interface the opencode server listens on: the loopback interface only.
	opencodeHostname = "127.0.0.1"

	// opencodePageSize is the number of sessions one page of the listing asks for, opencode's own default.
	opencodePageSize = "100"

	// opencodePort is the opencode server's port, the one opencode's own attach example names.
	opencodePort = "4096"

	// opencodeProbeTimeout bounds one health probe. A request that reaches opencode in the instant it opens its port is
	// never answered, so a probe must give up quickly and leave the next one to try a new connection.
	opencodeProbeTimeout = 2 * time.Second

	// opencodeReadyInterval is the wait between the health probes of a starting server.
	opencodeReadyInterval = 200 * time.Millisecond

	// opencodeReadyTimeout is how long Start waits for a new server to answer a health probe.
	opencodeReadyTimeout = 30 * time.Second

	// opencodeServer is the base URL of the opencode server the launcher starts and attaches through.
	opencodeServer = "http://" + opencodeHostname + ":" + opencodePort

	// opencodeTimeout bounds each request to the opencode server other than a health probe.
	opencodeTimeout = 30 * time.Second
)

var (
	// opencodeSessionID matches the session IDs opencode issues, such as ses_de00aaf27ffe8RpWBmE0TluTAc.
	opencodeSessionID = regexp.MustCompile(`^ses_[0-9A-Za-z]+$`)
)

// Opencode adapts opencode: its headless server, reached over HTTP on the loopback interface.
//
// When OPENCODE_SERVER_PASSWORD is set, the server that opencode serve starts requires it, and the launcher's requests
// and opencode attach send it, with the user name from OPENCODE_SERVER_USERNAME or opencode. When it is unset, the
// server is unsecured, as opencode warns.
type Opencode struct {
	base
	server string // the server's base URL
}

// region EXPORTED METHODS

// region Behaviors

// Attach returns the command that attaches a terminal to the record's session through the server, renaming the
// session to the record's title when its title differs.
//
// Parameters:
//   - record: the session record
//   - row: the session's inventory row
//
// Returns:
//   - []string: the attach command line, binary first
//   - error: non-nil when the session is archived or cannot be renamed
func (o *Opencode) Attach(record *state.Record, row Row) ([]string, error) {

	if row.Archived {
		return nil, errors.New("the assigned opencode session is archived; recover that session before creating a " +
			"replacement")
	}
	if row.Title != record.Title {
		rename := opencodeTitle{Title: record.Title}
		if err := o.request(http.MethodPatch, "/session/"+url.PathEscape(record.SessionID),
			opencodeDirectory(cmp.Or(row.Cwd, record.Directory)), rename, nil); err != nil {
			return nil, err
		}
	}

	return []string{o.binary, "attach", o.server, "--dir", record.Directory, "--session", record.SessionID}, nil
}

// Create creates the record's session on the server, titled with the record's title, and sends the initialization
// prompt without waiting for the reply; the attached view then joins the running session.
//
// The session ID is saved as soon as the server reports it, so an interrupted creation keeps it.
//
// Parameters:
//   - record: the session record being created
//   - path: the record's file
//
// Returns:
//   - error: non-nil when the model is not named provider/model, a request fails, the server reports a session ID
//     opencode does not issue, or the record cannot be saved
func (o *Opencode) Create(record *state.Record, path string) error {

	model, err := opencodeModelFor(o.config.Model)
	if err != nil {
		return err
	}
	prompt, err := o.initialize(record, path)
	if err != nil {
		return err
	}

	options := opencodeSessionOptions{Title: record.Title}
	if model != nil {
		options.Model = &opencodeSessionModel{ID: model.ModelID, ProviderID: model.ProviderID}
	}
	query := opencodeDirectory(o.config.Directory)
	var created opencodeSession
	if err := o.request(http.MethodPost, "/session", query, options, &created); err != nil {
		return err
	}
	if !opencodeSessionID.MatchString(created.ID) {
		return fmt.Errorf("opencode reported an unexpected session ID: %q", created.ID)
	}
	record.SessionID = created.ID
	if err := record.Save(path); err != nil {
		return err
	}

	message := opencodePrompt{Model: model, Parts: []opencodePart{{Text: prompt, Type: "text"}}}
	return o.request(http.MethodPost, "/session/"+url.PathEscape(record.SessionID)+"/prompt_async", query, message,
		nil)
}

// Inventory returns the server's top-level sessions in every project, archived ones included, read page by page.
//
// It reads opencode's experimental cross-project listing, because the stable listing covers a single project and role
// sessions may sit in different repositories. The listing runs newest first, and each page's x-next-cursor header names
// where the next one starts: the update time of the page's last session. A session's assignment comes from its title.
//
// Returns:
//   - map[string]Row: the sessions keyed by session ID
//   - error: non-nil when a page cannot be read, a session ID is not one opencode issues, or a cursor repeats
func (o *Opencode) Inventory() (map[string]Row, error) {

	records := map[string]Row{}
	cursor := ""
	seen := map[string]bool{}
	for {
		query := url.Values{"archived": {"true"}, "limit": {opencodePageSize}, "roots": {"true"}}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		var page []opencodeSession
		header, err := o.exchange(opencodeTimeout, http.MethodGet, "/experimental/session", query, nil, &page)
		if err != nil {
			return nil, err
		}
		for _, session := range page {
			if session.ParentID != "" {
				continue
			}
			if !opencodeSessionID.MatchString(session.ID) {
				return nil, fmt.Errorf("opencode reported an unexpected session ID: %q", session.ID)
			}
			var named *assignment.Assignment
			if parsed, ok := assignment.ParseTitle(session.Title); ok {
				named = &parsed
			}
			records[session.ID] = Row{Archived: session.Time.Archived != 0, Assignment: named,
				Cwd: session.Directory, Title: session.Title}
		}

		cursor = header.Get("X-Next-Cursor")
		if cursor == "" || len(page) == 0 {
			break
		}
		if seen[cursor] {
			return nil, errors.New("opencode pagination repeated a cursor; the inventory is incomplete")
		}
		seen[cursor] = true
	}

	return records, nil
}

// Start starts opencode serve on the loopback interface in its own session, detached from the launcher, logging to
// daemon-start.log, and waits until the server answers a health probe.
//
// Parameters:
//   - stateDir: the per-host state directory that holds the log
//
// Returns:
//   - error: non-nil when the log cannot be opened, the server cannot be started, or it does not answer in time
func (o *Opencode) Start(stateDir string) error {

	log, err := os.OpenFile(filepath.Join(stateDir, "daemon-start.log"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()

	server := exec.Command(o.binary, "serve", "--hostname", opencodeHostname, "--port", opencodePort)
	server.Dir = o.config.Workspace
	server.Stdout = log
	server.Stderr = log
	server.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := server.Start(); err != nil {
		return err
	}
	if err := server.Process.Release(); err != nil {
		return err
	}

	return o.awaitHealth(opencodeReadyTimeout)
}

// State reports whether the opencode server is running, from the health report on its port.
//
// Returns:
//   - string: Running or Absent
//   - error: non-nil when the port answers with anything but a healthy opencode server, or does not answer in time
func (o *Opencode) State() (string, error) {

	var health opencodeHealth
	_, err := o.exchange(opencodeProbeTimeout, http.MethodGet, "/global/health", nil, nil, &health)
	if errors.Is(err, syscall.ECONNREFUSED) {
		return Absent, nil
	}
	if err != nil {
		return "", fmt.Errorf("unknown opencode server state: %w", err)
	}
	if !health.Healthy {
		return "", fmt.Errorf("the opencode server at %s reports itself unhealthy", o.server)
	}

	return Running, nil
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// awaitHealth waits until the server answers a health probe, retrying a probe that fails or goes unanswered.
//
// Each probe has its own short limit, because opencode never answers a request that reaches it in the instant it opens
// its port; the next probe then opens a new connection.
//
// Parameters:
//   - limit: how long to keep probing
//
// Returns:
//   - error: non-nil when no probe succeeds within the limit
func (o *Opencode) awaitHealth(limit time.Duration) error {

	deadline := time.Now().Add(limit)
	for {
		var health opencodeHealth
		_, err := o.exchange(opencodeProbeTimeout, http.MethodGet, "/global/health", nil, nil, &health)
		if err == nil && health.Healthy {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the opencode server at %s did not answer within %s; see daemon-start.log", o.server,
				limit)
		}
		time.Sleep(opencodeReadyInterval)
	}
}

// exchange sends one request to the opencode server within a time limit and decodes its JSON reply, sending the server
// password when OPENCODE_SERVER_PASSWORD names one.
//
// Parameters:
//   - limit: the time limit for the whole exchange
//   - method: the HTTP method
//   - path: the endpoint's path
//   - query: the query parameters; nil for none
//   - body: the request's JSON body; nil for none
//   - result: where the reply is decoded; nil to discard it
//
// Returns:
//   - http.Header: the reply's headers; nil on error
//   - error: non-nil when the request cannot be sent or is not answered within the limit, the server answers with an
//     error status, or the reply does not decode
func (o *Opencode) exchange(limit time.Duration, method string, path string, query url.Values, body any,
	result any) (http.Header, error) {

	address := o.server + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(data)
	}

	call, err := http.NewRequest(method, address, payload)
	if err != nil {
		return nil, err
	}
	if body != nil {
		call.Header.Set("Content-Type", "application/json")
	}
	if password := os.Getenv("OPENCODE_SERVER_PASSWORD"); password != "" {
		call.SetBasicAuth(cmp.Or(os.Getenv("OPENCODE_SERVER_USERNAME"), "opencode"), password)
	}

	client := http.Client{Timeout: limit}
	response, err := client.Do(call)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	reply, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("opencode %s %s: %s: %s", method, path, response.Status,
			strings.TrimSpace(string(reply)))
	}
	if result != nil && len(reply) > 0 {
		if err := json.Unmarshal(reply, result); err != nil {
			return nil, fmt.Errorf("opencode %s %s: unexpected reply: %w", method, path, err)
		}
	}

	return response.Header, nil
}

// request sends one request to the opencode server within opencodeTimeout and decodes its JSON reply.
//
// Parameters:
//   - method: the HTTP method
//   - path: the endpoint's path
//   - query: the query parameters; nil for none
//   - body: the request's JSON body; nil for none
//   - result: where the reply is decoded; nil to discard it
//
// Returns:
//   - error: non-nil when the exchange fails, as exchange reports
func (o *Opencode) request(method string, path string, query url.Values, body any, result any) error {

	_, err := o.exchange(opencodeTimeout, method, path, query, body, result)
	return err
}

// endregion

// endregion

// region SUPPORTING TYPES

// opencodeHealth is the health report the server gives.
type opencodeHealth struct {
	Healthy bool   `json:"healthy"` // true while the server serves
	Version string `json:"version"` // opencode's version
}

// opencodeModel names the model a prompt asks for.
type opencodeModel struct {
	ModelID    string `json:"modelID"`    // the model, as its provider names it
	ProviderID string `json:"providerID"` // the model's provider
}

// opencodePart is one part of a prompt.
type opencodePart struct {
	Text string `json:"text"` // the part's text
	Type string `json:"type"` // "text"
}

// opencodePrompt is the body of a session's prompt_async request.
type opencodePrompt struct {
	Model *opencodeModel `json:"model,omitempty"` // the model; nil for the session's own
	Parts []opencodePart `json:"parts"`           // the prompt
}

// opencodeSession is one session the server reports.
type opencodeSession struct {
	Directory string `json:"directory"` // working directory
	ID        string `json:"id"`        // session ID
	ParentID  string `json:"parentID"`  // the parent session; empty for a top-level session
	Time      struct {
		Archived float64 `json:"archived"` // when the session was archived, in milliseconds; zero when it is not
	} `json:"time"` // the session's timestamps
	Title string `json:"title"` // session title
}

// opencodeSessionModel names the model a new session uses.
type opencodeSessionModel struct {
	ID         string `json:"id"`         // the model, as its provider names it
	ProviderID string `json:"providerID"` // the model's provider
}

// opencodeSessionOptions is the body of a session-creation request.
type opencodeSessionOptions struct {
	Model *opencodeSessionModel `json:"model,omitempty"` // the session's model; nil for opencode's default
	Title string                `json:"title"`           // the session's title
}

// opencodeTitle is the body of a request that renames a session.
type opencodeTitle struct {
	Title string `json:"title"` // the session's new title
}

// endregion

// region HELPER FUNCTIONS

// opencodeDirectory returns the query that addresses a request to the directory a session works in.
//
// Parameters:
//   - directory: the directory; empty for the server's own
//
// Returns:
//   - url.Values: the query; nil when the directory is empty
func opencodeDirectory(directory string) url.Values {

	if directory == "" {
		return nil
	}

	return url.Values{"directory": {directory}}
}

// opencodeModelFor returns the model that a --model value names, which opencode spells provider/model.
//
// Parameters:
//   - model: the --model value; empty for opencode's default
//
// Returns:
//   - *opencodeModel: the model; nil when the value is empty
//   - error: non-nil when the value is not provider/model
func opencodeModelFor(model string) (*opencodeModel, error) {

	if model == "" {
		return nil, nil
	}
	provider, name, found := strings.Cut(model, "/")
	if !found || provider == "" || name == "" {
		return nil, fmt.Errorf("an opencode model is named provider/model, not %q", model)
	}

	return &opencodeModel{ModelID: name, ProviderID: provider}, nil
}

// endregion
