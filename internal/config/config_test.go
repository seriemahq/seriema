package config

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"SERIEMA_DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Addr: ":8080", DatabaseURL: "postgres://x", DefaultLanguage: "en", SecureCookies: true}
	if !reflect.DeepEqual(c, want) {
		t.Fatalf("got %+v, want %+v", c, want)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Fatal("expected error")
	}
}

func TestSecretKey(t *testing.T) {
	load := func(key string) (Config, error) {
		return Load(func(name string) string {
			return map[string]string{"SERIEMA_DATABASE_URL": "postgres://x", "SERIEMA_SECRET_KEY": key}[name]
		})
	}
	if c, err := load(""); err != nil || c.SecretKey != nil {
		t.Fatalf("empty: %v %v", c.SecretKey, err)
	}
	if c, err := load(base64.StdEncoding.EncodeToString(make([]byte, 32))); err != nil || len(c.SecretKey) != 32 {
		t.Fatalf("valid: %v %v", c.SecretKey, err)
	}
	if _, err := load("c2hvcnQ="); err == nil {
		t.Fatal("short key accepted")
	}
}
