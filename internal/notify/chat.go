package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Button struct{ Label, Action, ID string }

var slackUpdateURL = "https://slack.com/api/chat.update"

func telegramMarkup(buttons []Button) any {
	row := []map[string]string{}
	for _, b := range buttons {
		row = append(row, map[string]string{"text": b.Label, "callback_data": b.Action + ":" + b.ID})
	}
	return map[string]any{"inline_keyboard": [][]map[string]string{row}}
}

func slackPayload(channel string, m Message) map[string]any {
	text := "*" + m.Subject + "*\n" + m.Text
	p := map[string]any{"channel": channel, "text": text}
	blocks := []any{map[string]any{"type": "section", "text": map[string]string{"type": "mrkdwn", "text": text}}}
	if len(m.Buttons) > 0 {
		var els []any
		for _, b := range m.Buttons {
			els = append(els, map[string]any{"type": "button", "action_id": b.Action, "value": b.ID,
				"text": map[string]string{"type": "plain_text", "text": b.Label}})
		}
		blocks = append(blocks, map[string]any{"type": "actions", "elements": els})
	}
	p["blocks"] = blocks // always sent, so that an edit can remove the buttons
	return p
}

type telegramResult struct {
	OK     bool `json:"ok"`
	Result struct {
		MessageID int64 `json:"message_id"`
		Chat      struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"result"`
	Description string `json:"description"`
}

func telegramCall(ctx context.Context, token, method string, payload any) (telegramResult, error) {
	var res telegramResult
	out, err := post(ctx, telegramURL+"/bot"+token+"/"+method, payload, nil)
	// The URL carries the token, so it is dropped from network errors.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return res, urlErr.Err
	}
	_ = json.Unmarshal(out, &res)
	if err != nil && res.Description != "" {
		return res, fmt.Errorf("telegram: %s", res.Description)
	}
	return res, err
}

func slackCall(ctx context.Context, target, token string, payload any) (channel, ts string, err error) {
	out, err := post(ctx, target, payload, func(h http.Header, _ []byte) { h.Set("Authorization", "Bearer "+token) })
	if err != nil {
		return "", "", err
	}
	var res struct {
		OK                 bool
		Error, Channel, TS string
	}
	if err := json.Unmarshal(out, &res); err != nil || !res.OK {
		return "", "", fmt.Errorf("slack: %s", res.Error)
	}
	return res.Channel, res.TS, nil
}

// Edit replaces the text and buttons of a message already posted.
func Edit(ctx context.Context, kind, secret, ref string, m Message) error {
	chat, id, ok := strings.Cut(ref, "/")
	if !ok {
		return ErrInvalid
	}
	switch kind {
	case "telegram":
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return ErrInvalid
		}
		p := map[string]any{"chat_id": chat, "message_id": n, "text": m.Subject + "\n" + m.Text}
		if len(m.Buttons) > 0 {
			p["reply_markup"] = telegramMarkup(m.Buttons)
		}
		_, err = telegramCall(ctx, secret, "editMessageText", p)
		return err
	case "slack":
		p := slackPayload(chat, m)
		p["ts"] = id
		_, _, err := slackCall(ctx, slackUpdateURL, secret, p)
		return err
	}
	return ErrInvalid
}
