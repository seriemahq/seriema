package notify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestButtonsAndEdit(t *testing.T) {
	var path string
	var body map[string]any
	telegramURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		path, body = r.URL.Path, map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"ok":true,"result":{"message_id":7,"chat":{"id":-42}}}`)
	})
	m := msg
	m.Buttons = []Button{{Label: "Ack", Action: "ack", ID: "n1"}}
	ref, err := Post(ctx, "telegram", Config{}, "123:token", m)
	if err != nil || ref != "-42/7" {
		t.Fatalf("ref = %q %v", ref, err)
	}
	if !strings.Contains(fmt.Sprint(body["reply_markup"]), "ack:n1") {
		t.Fatalf("body = %v", body)
	}
	if err := Edit(ctx, "telegram", "123:token", ref, Message{Subject: "Closed"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, "/editMessageText") || body["chat_id"] != "-42" || body["message_id"] != float64(7) || body["reply_markup"] != nil {
		t.Fatalf("%s %v", path, body)
	}

	slackURL = server(t, func(w http.ResponseWriter, r *http.Request) {
		body = map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"ok":true,"channel":"C1","ts":"1.2"}`)
	})
	if ref, err = Post(ctx, "slack", Config{}, "xoxb-1", m); err != nil || ref != "C1/1.2" {
		t.Fatalf("ref = %q %v", ref, err)
	}
	if !strings.Contains(fmt.Sprint(body["blocks"]), "value:n1") {
		t.Fatalf("body = %v", body)
	}
}
