// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package codexrpc

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// serve starts a WebSocket server that passes each JSON-RPC message it receives to handle, and returns a dial
// function that connects to it.
//
// Parameters:
//   - t: the test
//   - handle: answers one message on the connection it arrived on
//
// Returns:
//   - func(context.Context) (net.Conn, error): opens a connection to the server
func serve(t *testing.T, handle func(*websocket.Conn, map[string]json.RawMessage)) func(context.Context) (net.Conn,
	error) {

	t.Helper()
	var upgrader websocket.Upgrader
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		conn, err := upgrader.Upgrade(writer, request, nil)
		if err != nil {
			t.Errorf("Upgrade: %v", err)
			return
		}
		defer conn.Close()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var message map[string]json.RawMessage
			if err := json.Unmarshal(data, &message); err != nil {
				t.Errorf("Unmarshal: %v", err)
				return
			}
			handle(conn, message)
		}
	}))
	t.Cleanup(server.Close)

	address := server.Listener.Addr().String()
	return func(ctx context.Context) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, "tcp", address)
	}
}

// reply writes one JSON-RPC message to a connection.
//
// Parameters:
//   - t: the test
//   - conn: the connection
//   - message: the message's JSON text
func reply(t *testing.T, conn *websocket.Conn, message string) {

	t.Helper()
	if err := conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
		t.Errorf("WriteMessage: %v", err)
	}
}

// --- Request ---

func TestRequest_ReturnsTheResultAfterSkippingOtherMessages(t *testing.T) {

	dial := serve(t, func(conn *websocket.Conn, message map[string]json.RawMessage) {
		id := string(message["id"])
		switch string(message["method"]) {
		case `"initialize"`:
			reply(t, conn, `{"id":`+id+`,"result":{}}`)
		case `"thread/list"`:
			reply(t, conn, `{"method":"thread/started","params":{}}`)
			reply(t, conn, `{"id":999,"result":{"other":true}}`)
			reply(t, conn, `{"id":`+id+`,"result":{"data":[],"nextCursor":null}}`)
		}
	})
	client, err := connect(dial, 5*time.Second)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Close()

	result, err := client.Request("thread/list", map[string]any{"limit": 1})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if string(result) != `{"data":[],"nextCursor":null}` {
		t.Errorf("result = %s", result)
	}
}

func TestRequest_ReportsAnErrorResponse(t *testing.T) {

	dial := serve(t, func(conn *websocket.Conn, message map[string]json.RawMessage) {
		id := string(message["id"])
		switch string(message["method"]) {
		case `"initialize"`:
			reply(t, conn, `{"id":`+id+`,"result":{}}`)
		case `"thread/start"`:
			reply(t, conn, `{"id":`+id+`,"error":{"code":-32602,"message":"no such model"}}`)
		}
	})
	client, err := connect(dial, 5*time.Second)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Close()

	_, err = client.Request("thread/start", map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "thread/start") || !strings.Contains(err.Error(), "no such model") {
		t.Errorf("Request error = %v; want the method and the daemon's message", err)
	}
}

func TestRequest_RefusesARequestFromTheDaemon(t *testing.T) {

	refused := make(chan map[string]json.RawMessage, 1)
	dial := serve(t, func(conn *websocket.Conn, message map[string]json.RawMessage) {
		id := string(message["id"])
		switch string(message["method"]) {
		case `"initialize"`:
			reply(t, conn, `{"id":`+id+`,"result":{}}`)
		case `"turn/start"`:
			reply(t, conn, `{"id":"approval-1","method":"item/commandExecution/requestApproval","params":{}}`)
		case "":
			refused <- message
		}
	})
	client, err := connect(dial, 5*time.Second)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer client.Close()

	if _, err := client.Request("turn/start", map[string]any{}); err == nil {
		t.Fatalf("Request succeeded; want the interaction error")
	}
	select {
	case message := <-refused:
		var failure rpcError
		if err := json.Unmarshal(message["error"], &failure); err != nil || failure.Code != methodNotFound ||
			string(message["id"]) != `"approval-1"` {
			t.Errorf("refusal = %v, error %+v (%v)", message, failure, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the daemon received no refusal")
	}
}
