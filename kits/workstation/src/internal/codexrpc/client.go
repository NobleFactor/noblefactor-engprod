// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

// Package codexrpc is a minimal client for the JSON-RPC protocol of the Codex app-server daemon, carried as WebSocket
// text messages over the daemon's Unix socket.
package codexrpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// clientName identifies the launcher to the daemon.
	clientName = "noblefactor_role_launcher"

	// clientTitle is the launcher's human-readable name.
	clientTitle = "NobleFactor role launcher prototype"

	// clientVersion is the launcher's client version.
	clientVersion = "0.1.0"

	// maxMessage bounds one message from the daemon.
	maxMessage = 64 << 20

	// methodNotFound is the JSON-RPC error code with which the client refuses a request from the daemon.
	methodNotFound = -32601

	// writeBuffer sizes the WebSocket write buffer, so that a typical message leaves as one frame.
	writeBuffer = 1 << 20
)

// Client is one JSON-RPC session with the Codex app-server daemon.
type Client struct {
	conn    *websocket.Conn // WebSocket connection to the daemon
	lastID  int64           // ID of the most recent request
	timeout time.Duration   // limit on each read and each write
}

// region EXPORTED METHODS

// region Behaviors

// Close closes the connection without a closing handshake.
//
// Returns:
//   - error: non-nil when the connection cannot be closed
func (c *Client) Close() error {

	return c.conn.Close()
}

// Request sends one request and returns its result.
//
// Notifications, and responses to other requests, that arrive first are skipped. A request the daemon makes of the
// client meanwhile, an approval for one, is refused and the call fails: interaction belongs to the attached terminal.
//
// Parameters:
//   - method: the JSON-RPC method
//   - params: the method's parameters, encoded as JSON
//
// Returns:
//   - json.RawMessage: the response's result
//   - error: non-nil when the exchange fails, the response carries an error or the daemon asks for interaction
func (c *Client) Request(method string, params any) (json.RawMessage, error) {

	c.lastID++
	id := c.lastID
	if err := c.send(request{ID: id, Method: method, Params: params}); err != nil {
		return nil, err
	}

	for {
		message, err := c.receive()
		if err != nil {
			return nil, err
		}
		messageID, hasID := message["id"]
		if _, hasMethod := message["method"]; hasID && hasMethod {
			refusal := refusal{ID: messageID, Error: rpcError{Code: methodNotFound,
				Message: "Use the attached terminal for approval."}}
			if err := c.send(refusal); err != nil {
				return nil, err
			}
			return nil, errors.New("the daemon requested interaction; attach to the saved session")
		}
		if !hasID || !isID(messageID, id) {
			continue
		}
		if failure, failed := message["error"]; failed {
			return nil, fmt.Errorf("%s: %s", method, failure)
		}
		result, ok := message["result"]
		if !ok {
			return nil, fmt.Errorf("%s: the response carries no result", method)
		}
		return result, nil
	}
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// receive reads the next message from the daemon.
//
// Returns:
//   - map[string]json.RawMessage: the message's members
//   - error: non-nil when the read fails or times out, the connection closes, or the message is not a JSON object in
//     a text frame
func (c *Client) receive() (map[string]json.RawMessage, error) {

	if err := c.conn.SetReadDeadline(time.Now().Add(c.timeout)); err != nil {
		return nil, err
	}
	kind, data, err := c.conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("the Codex daemon disconnected: %w", err)
	}
	if kind != websocket.TextMessage {
		return nil, errors.New("unexpected Codex frame")
	}

	var message map[string]json.RawMessage
	if err := json.Unmarshal(data, &message); err != nil {
		return nil, fmt.Errorf("unexpected Codex message: %w", err)
	}
	return message, nil
}

// send writes one message to the daemon.
//
// Parameters:
//   - message: the message, encoded as JSON
//
// Returns:
//   - error: non-nil when the message cannot be encoded or the write fails or times out
func (c *Client) send(message any) error {

	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	if err := c.conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return err
	}

	return c.conn.WriteMessage(websocket.TextMessage, data)
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// Dial connects to the daemon's Unix socket, completes the WebSocket handshake and initializes the JSON-RPC session.
//
// Parameters:
//   - socketPath: the daemon's Unix socket, as codex app-server daemon version reports it
//   - timeout: the limit on the handshake and on each later read and write
//
// Returns:
//   - *Client: the initialized session
//   - error: non-nil when the connection, the handshake or the initialization fails
func Dial(socketPath string, timeout time.Duration) (*Client, error) {

	return connect(func(ctx context.Context) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, "unix", socketPath)
	}, timeout)
}

// endregion

// region SUPPORTING TYPES

// notification is one JSON-RPC notification.
type notification struct {
	Method string `json:"method"` // the notified method
	Params any    `json:"params"` // the method's parameters
}

// refusal is the JSON-RPC error response with which the client refuses a request from the daemon.
type refusal struct {
	ID    json.RawMessage `json:"id"`    // the refused request's ID, as the daemon sent it
	Error rpcError        `json:"error"` // why the request is refused
}

// request is one JSON-RPC request.
type request struct {
	ID     int64  `json:"id"`     // the request's ID
	Method string `json:"method"` // the requested method
	Params any    `json:"params"` // the method's parameters
}

// rpcError is a JSON-RPC error object.
type rpcError struct {
	Code    int    `json:"code"`    // the JSON-RPC error code
	Message string `json:"message"` // the error's description
}

// endregion

// region HELPER FUNCTIONS

// connect completes the WebSocket handshake over a connection that dial opens and initializes the JSON-RPC session.
//
// Parameters:
//   - dial: opens the connection to the daemon
//   - timeout: the limit on the handshake and on each later read and write
//
// Returns:
//   - *Client: the initialized session
//   - error: non-nil when the connection, the handshake or the initialization fails
func connect(dial func(context.Context) (net.Conn, error), timeout time.Duration) (*Client, error) {

	dialer := websocket.Dialer{
		HandshakeTimeout: timeout,
		NetDialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dial(ctx)
		},
		WriteBufferSize: writeBuffer,
	}
	conn, response, err := dialer.Dial("ws://localhost/", nil)
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	if err != nil {
		return nil, fmt.Errorf("the Codex WebSocket handshake failed: %w", err)
	}
	conn.SetReadLimit(maxMessage)

	client := &Client{conn: conn, timeout: timeout}
	information := map[string]any{"clientInfo": map[string]string{
		"name": clientName, "title": clientTitle, "version": clientVersion}}
	if _, err := client.Request("initialize", information); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := client.send(notification{Method: "initialized", Params: struct{}{}}); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return client, nil
}

// isID reports whether a JSON-RPC ID, as received, is the number id.
//
// Parameters:
//   - raw: the received ID
//   - id: the expected ID
//
// Returns:
//   - bool: true when raw is the number id
func isID(raw json.RawMessage, id int64) bool {

	var value int64
	return json.Unmarshal(raw, &value) == nil && value == id
}

// endregion
