package settings

import (
	"context"
	"errors"
	"testing"

	"github.com/seriemahq/seriema/internal/notify"
)

func TestSlackButtonsNeedTheAppToken(t *testing.T) {
	ctx := context.Background()
	s, ana := newStore(t)
	c := notify.Config{Buttons: true}
	if err := s.SaveProvider(ctx, ana, "slack", true, c, "xoxb-1"); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("saved without app token: %v", err)
	}
	if err := s.SaveAppToken(ctx, ana, "xoxb-wrong"); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if err := s.SaveAppToken(ctx, ana, "xapp-1-abc"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProvider(ctx, ana, "slack", true, c, "xoxb-1"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Listeners(ctx)
	if err != nil || len(got) != 1 || got[0] != (Listener{Kind: "slack", Token: "xoxb-1", AppToken: "xapp-1-abc"}) {
		t.Fatalf("listeners = %v %v", got, err)
	}
	list, _ := s.Providers(ctx)
	if !list[0].HasAppToken {
		t.Fatal("HasAppToken")
	}
}
