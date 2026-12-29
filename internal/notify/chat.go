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
	"time"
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

// Long polling holds the request open, so it needs a longer deadline than a send.
var polling = &http.Client{Timeout: 40 * time.Second, Transport: &http.Transport{DialContext: dialer.DialContext},
	CheckRedirect: client.CheckRedirect}

// TelegramUpdate is one button press.
type TelegramUpdate struct {
	ID                          int64
	CallbackID, From, Ref, Data string
}

// TelegramUpdates waits up to 25 seconds for button presses after offset.
func TelegramUpdates(ctx context.Context, token string, offset int64) ([]TelegramUpdate, error) {
	out, err := postWith(ctx, polling, telegramURL+"/bot"+token+"/getUpdates",
		map[string]any{"offset": offset, "timeout": 25, "allowed_updates": []string{"callback_query"}}, nil)
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return nil, urlErr.Err
	}
	if err != nil {
		return nil, err
	}
	var res struct {
		Result []struct {
			UpdateID int64 `json:"update_id"`
			Query    struct {
				ID   string
				Data string
				From struct{ ID int64 }
				Msg  struct {
					ID   int64 `json:"message_id"`
					Chat struct{ ID int64 }
				} `json:"message"`
			} `json:"callback_query"`
		}
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, errors.New("telegram: unreadable answer")
	}
	var list []TelegramUpdate
	for _, r := range res.Result {
		q := r.Query
		list = append(list, TelegramUpdate{ID: r.UpdateID, CallbackID: q.ID, Data: q.Data,
			From: strconv.FormatInt(q.From.ID, 10), Ref: fmt.Sprintf("%d/%d", q.Msg.Chat.ID, q.Msg.ID)})
	}
	return list, nil
}

// TelegramAnswer shows text to whoever pressed the button.
func TelegramAnswer(ctx context.Context, token, callbackID, text string) error {
	_, err := telegramCall(ctx, token, "answerCallbackQuery", map[string]any{"callback_query_id": callbackID, "text": text, "show_alert": true})
	return err
}

var (
	slackSocketURL = "https://slack.com/api/apps.connections.open"
	slackHooks     = "https://hooks.slack.com/"
)

// SlackSocket asks Slack for the address of a Socket Mode connection.
func SlackSocket(ctx context.Context, appToken string) (string, error) {
	out, err := post(ctx, slackSocketURL, map[string]string{},
		func(h http.Header, _ []byte) { h.Set("Authorization", "Bearer "+appToken) })
	if err != nil {
		return "", err
	}
	var res struct {
		OK         bool
		Error, URL string
	}
	if err := json.Unmarshal(out, &res); err != nil || !res.OK {
		return "", fmt.Errorf("slack: %s", res.Error)
	}
	return res.URL, nil
}

// SlackReply shows text only to the person who pressed the button.
func SlackReply(ctx context.Context, responseURL, text string) error {
	if !strings.HasPrefix(responseURL, slackHooks) {
		return errors.New("slack: unexpected response address")
	}
	_, err := post(ctx, responseURL, map[string]any{"response_type": "ephemeral", "replace_original": false, "text": text}, nil)
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}
