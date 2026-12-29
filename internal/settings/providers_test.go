package settings

import (
	"context"
	"errors"
	"testing"

	"github.com/seriemahq/seriema/internal/notify"
)

func TestSecretIsKeptUntilTheDestinationChanges(t *testing.T) {
	s, actor := newStore(t)
	ctx := context.Background()
	cfg := notify.Config{URL: "https://hooks.example.com/a"}
	save := func(c notify.Config, secret string) error {
		return s.SaveProvider(ctx, actor, "webhook", true, c, secret)
	}
	if err := save(cfg, ""); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("first save without secret: %v", err)
	}
	if err := save(cfg, "k1"); err != nil {
		t.Fatal(err)
	}
	if err := save(cfg, ""); err != nil {
		t.Fatal("same destination should keep the secret:", err)
	}
	if err := save(notify.Config{URL: "https://evil.example.com"}, ""); !errors.Is(err, ErrSecretRequired) {
		t.Fatalf("new destination kept the secret: %v", err)
	}
	list, err := s.Providers(ctx)
	if err != nil || len(list) != 8 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	for _, p := range list {
		if p.Kind == "webhook" && (!p.HasSecret || !p.Enabled || p.Config != cfg) {
			t.Fatalf("webhook = %+v", p)
		}
	}
}

func TestSavingSecretsNeedsAKey(t *testing.T) {
	s, actor := newStore(t)
	s.box = nil
	err := s.SaveProvider(context.Background(), actor, "slack", true, notify.Config{}, "xoxb")
	if !errors.Is(err, ErrNoSecretKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestResendCanBeSaved(t *testing.T) {
	s, actor := newStore(t)
	err := s.SaveProvider(context.Background(), actor, "resend", true, notify.Config{From: "a@example.com"}, "re_123456789")
	if err != nil {
		t.Fatal(err)
	}
}

func TestChatProvidersKeepTheAddressSecret(t *testing.T) {
	s, actor := newStore(t)
	ctx := context.Background()
	save := func(kind, secret string) error {
		return s.SaveProvider(ctx, actor, kind, true, notify.Config{}, secret)
	}
	for _, kind := range []string{"discord", "rocketchat", "teams"} {
		if err := save(kind, "not a url"); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", kind, err)
		}
		if err := save(kind, "https://chat.example.com/hooks/abc"); err != nil {
			t.Errorf("%s: %v", kind, err)
		}
		if err := save(kind, ""); err != nil {
			t.Errorf("%s should keep the address: %v", kind, err)
		}
	}
}
