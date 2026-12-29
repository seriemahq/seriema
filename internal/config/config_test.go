package config

import "testing"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"SERIEMA_DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Addr: ":8080", DatabaseURL: "postgres://x", DefaultLanguage: "en", SecureCookies: true}
	if c != want {
		t.Fatalf("got %+v, want %+v", c, want)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Fatal("expected error")
	}
}
