package chat

import (
	"context"
	"testing"

	"github.com/seriemahq/seriema/internal/notify"
)

type fake struct {
	offsets []int64
	answer  string
	stop    context.CancelFunc
}

func (f *fake) Updates(_ context.Context, offset int64) ([]notify.TelegramUpdate, error) {
	f.offsets = append(f.offsets, offset)
	if len(f.offsets) == 1 {
		return []notify.TelegramUpdate{{ID: 5, CallbackID: "c", From: "111", Ref: "-42/7", Data: "ack:n1"}}, nil
	}
	f.stop()
	return nil, context.Canceled
}

func (f *fake) Answer(_ context.Context, _, text string) error { f.answer = text; return nil }

func TestTelegramLoop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fake{stop: cancel}
	var got Press
	_ = Telegram(ctx, f, func(_ context.Context, p Press) string { got = p; return "ok" })
	if got != (Press{"telegram", "111", "-42/7", "n1", "ack"}) || f.answer != "ok" || f.offsets[1] != 6 {
		t.Fatalf("%+v %q %v", got, f.answer, f.offsets)
	}
}
