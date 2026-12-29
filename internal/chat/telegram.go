package chat

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/notify"
)

type TelegramAPI interface {
	Updates(ctx context.Context, offset int64) ([]notify.TelegramUpdate, error)
	Answer(ctx context.Context, callbackID, text string) error
}

// Telegram long-polls for button presses until ctx ends.
func Telegram(ctx context.Context, api TelegramAPI, handle func(context.Context, Press) string) error {
	var offset int64
	for ctx.Err() == nil {
		updates, err := api.Updates(ctx, offset)
		if err != nil {
			log.Printf("telegram updates: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(15 * time.Second):
			}
			continue
		}
		for _, u := range updates {
			offset = u.ID + 1
			action, id, ok := strings.Cut(u.Data, ":")
			if !ok || u.CallbackID == "" {
				continue
			}
			reply := handle(ctx, Press{Provider: "telegram", User: u.From, Ref: u.Ref, ID: id, Action: action})
			if err := api.Answer(ctx, u.CallbackID, reply); err != nil {
				log.Printf("telegram answer: %v", err)
			}
		}
	}
	return ctx.Err()
}

type telegramAPI struct{ token string }

// TelegramBot talks to Telegram as the bot with this token.
func TelegramBot(token string) TelegramAPI { return telegramAPI{token} }

func (a telegramAPI) Updates(ctx context.Context, offset int64) ([]notify.TelegramUpdate, error) {
	return notify.TelegramUpdates(ctx, a.token, offset)
}

func (a telegramAPI) Answer(ctx context.Context, callbackID, text string) error {
	return notify.TelegramAnswer(ctx, a.token, callbackID, text)
}
