package chat

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
)

func TestSlackEnvelope(t *testing.T) {
	raw := `{"type":"interactive","envelope_id":"e1","payload":{"type":"block_actions","user":{"id":"U1"},
		"channel":{"id":"C1"},"message":{"ts":"1.2"},"response_url":"https://hooks.slack.com/x",
		"actions":[{"action_id":"ack","value":"n1"}]}}`
	env, press, reply, err := parseSlack([]byte(raw))
	if err != nil || env != "e1" || reply != "https://hooks.slack.com/x" || *press != (Press{"slack", "U1", "C1/1.2", "n1", "ack"}) {
		t.Fatal(env, press, reply, err)
	}
	if _, press, _, _ := parseSlack([]byte(`{"type":"hello"}`)); press != nil {
		t.Fatal("hello is not a press")
	}
}

func TestSlackSessionAcknowledgesAndHandlesAPress(t *testing.T) {
	acked := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		send := func(s string) { _ = conn.Write(r.Context(), websocket.MessageText, []byte(s)) }
		send(`{"type":"hello"}`)
		send(`{"type":"interactive","envelope_id":"e1","payload":{"type":"block_actions","user":{"id":"U1"},
			"channel":{"id":"C1"},"message":{"ts":"1.2"},"actions":[{"action_id":"close","value":"n1"}]}}`)
		_, data, _ := conn.Read(r.Context())
		acked <- string(data)
		send(`{"type":"disconnect"}`)
		_, _, _ = conn.Read(r.Context())
	}))
	defer server.Close()
	var got Press
	err := session(context.Background(),
		func(context.Context) (string, error) { return "ws" + strings.TrimPrefix(server.URL, "http"), nil },
		func(_ context.Context, p Press) string { got = p; return "ok" })
	if !errors.Is(err, errReconnect) {
		t.Fatal(err)
	}
	if got != (Press{"slack", "U1", "C1/1.2", "n1", "close"}) || <-acked != `{"envelope_id":"e1"}` {
		t.Fatalf("press = %+v", got)
	}
}
