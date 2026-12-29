package chat

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/coder/websocket"
	"github.com/seriemahq/seriema/internal/notify"
)

var errReconnect = errors.New("slack asked to reconnect")

func parseSlack(data []byte) (envelope string, press *Press, responseURL string, err error) {
	var m struct {
		Type     string `json:"type"`
		Envelope string `json:"envelope_id"`
		Payload  struct {
			Type        string              `json:"type"`
			User        struct{ ID string } `json:"user"`
			Channel     struct{ ID string } `json:"channel"`
			Message     struct{ TS string } `json:"message"`
			ResponseURL string              `json:"response_url"`
			Actions     []struct {
				ID    string `json:"action_id"`
				Value string `json:"value"`
			} `json:"actions"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return "", nil, "", err
	}
	if m.Type == "disconnect" {
		return "", nil, "", errReconnect
	}
	p := m.Payload
	if m.Type != "interactive" || p.Type != "block_actions" || len(p.Actions) == 0 {
		return m.Envelope, nil, "", nil
	}
	return m.Envelope, &Press{Provider: "slack", User: p.User.ID, Ref: p.Channel.ID + "/" + p.Message.TS,
		ID: p.Actions[0].Value, Action: p.Actions[0].ID}, p.ResponseURL, nil
}

// Slack keeps a socket open and reconnects until ctx ends.
func Slack(ctx context.Context, appToken string, handle func(context.Context, Press) string) error {
	for ctx.Err() == nil {
		open := func(ctx context.Context) (string, error) { return notify.SlackSocket(ctx, appToken) }
		if err := session(ctx, open, handle); err != nil && !errors.Is(err, errReconnect) && ctx.Err() == nil {
			log.Printf("slack socket: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(15 * time.Second):
			}
		}
	}
	return ctx.Err()
}

func session(ctx context.Context, open func(context.Context) (string, error), handle func(context.Context, Press) string) error {
	url, err := open(ctx)
	if err != nil {
		return err
	}
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return errors.New("cannot open the socket") // the URL carries a ticket
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		envelope, press, responseURL, err := parseSlack(data)
		if err != nil {
			return err
		}
		if envelope == "" {
			continue
		}
		// Slack wants the envelope back within three seconds, before any work.
		ack, _ := json.Marshal(map[string]string{"envelope_id": envelope})
		if err := conn.Write(ctx, websocket.MessageText, ack); err != nil {
			return err
		}
		if press != nil {
			if err := notify.SlackReply(ctx, responseURL, handle(ctx, *press)); err != nil {
				log.Printf("slack reply: %v", err)
			}
		}
	}
}
