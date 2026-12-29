package settings

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/seriemahq/seriema/internal/dbtest"
)

var key = bytes.Repeat([]byte{7}, 32)

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	pool := dbtest.New(t)
	s, err := NewStore(pool, key)
	if err != nil {
		t.Fatal(err)
	}
	var actor string
	if err := pool.QueryRow(context.Background(), `INSERT INTO users (name, email, password_hash, role, language, timezone)
		VALUES ('Ana', 'ana@x.test', 'x', 'admin', 'en', 'UTC') RETURNING id`).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	return s, actor
}

func TestBoxBindsTheSecretToItsOwner(t *testing.T) {
	b, err := newBox(key)
	if err != nil {
		t.Fatal(err)
	}
	sealed := b.seal([]byte("xoxb-1"), "slack")
	if bytes.Contains(sealed, []byte("xoxb-1")) {
		t.Fatal("secret stored in clear")
	}
	if got, err := b.open(sealed, "slack"); err != nil || string(got) != "xoxb-1" {
		t.Fatalf("open = %q, %v", got, err)
	}
	if _, err := b.open(sealed, "telegram"); err == nil {
		t.Fatal("opened another provider's secret")
	}
}

func TestGeneral(t *testing.T) {
	s, actor := newStore(t)
	ctx := context.Background()
	g, err := s.General(ctx)
	if err != nil || g.Organization != "Seriema" || g.Timezone != "UTC" || g.Language != "" {
		t.Fatalf("defaults = %+v, %v", g, err)
	}
	want := General{Organization: "Acme", PublicURL: "https://oncall.example.com", Language: "es", Timezone: "America/Lima"}
	if err := s.SaveGeneral(ctx, actor, want); err != nil {
		t.Fatal(err)
	}
	got, _ := s.General(ctx)
	if len(got.Limits) == 0 {
		t.Fatal("limits should come with their defaults")
	}
	got.Limits = nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	for _, bad := range []General{
		{Organization: " ", Timezone: "UTC"},
		{Organization: "A", Timezone: "Mars/Base"},
		{Organization: "A", Timezone: "UTC", PublicURL: "javascript:alert(1)"},
	} {
		if err := s.SaveGeneral(ctx, actor, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: err = %v", bad, err)
		}
	}
}
