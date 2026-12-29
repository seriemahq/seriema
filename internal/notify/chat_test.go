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

func TestTelegramUpdates(t *testing.T) {
	telegramURL = server(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"ok":true,"result":[{"update_id":5,"callback_query":{"id":"c","data":"ack:n1",
			"from":{"id":111},"message":{"message_id":7,"chat":{"id":-42}}}}]}`)
	})
	got, err := TelegramUpdates(ctx, "123:token", 0)
	if err != nil || len(got) != 1 || got[0] != (TelegramUpdate{ID: 5, CallbackID: "c", From: "111", Ref: "-42/7", Data: "ack:n1"}) {
		t.Fatalf("%+v %v", got, err)
	}
	telegramURL = "http://127.0.0.1:1"
	if _, err := TelegramUpdates(ctx, "123:token", 0); err == nil || strings.Contains(err.Error(), "token") {
		t.Fatalf("err = %v", err)
	}
}
