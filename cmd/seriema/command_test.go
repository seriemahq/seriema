package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func TestAccountsFromTheCommandLine(t *testing.T) {
	pool := dbtest.New(t)
	url := "postgres://seriema:seriema@localhost:5433/seriema?sslmode=disable&search_path=" +
		pool.Config().ConnConfig.RuntimeParams["search_path"]
	env := func(k string) string {
		if k == "SERIEMA_DATABASE_URL" {
			return url
		}
		return ""
	}
	ctx := context.Background()
	run := func(password, name string, args ...string) error {
		return admin(ctx, name, args, strings.NewReader(password+"\n"), env)
	}
	if err := run("short", "add-user", "--name", "Ana", "--email", "ana@x.test"); err == nil {
		t.Fatal("short password accepted")
	}
	if err := run("long-enough-1", "add-user", "--name", "Ana", "--email", "ana@x.test", "--admin"); err != nil {
		t.Fatal(err)
	}
	if err := run("another-long-2", "set-password", "--email", "ana@x.test"); err != nil {
		t.Fatal(err)
	}
	if err := run("", "password-login", "on"); err != nil {
		t.Fatal(err)
	}
}

func TestHealthcheck(t *testing.T) {
	status := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	addr := strings.TrimPrefix(srv.URL, "http://")
	if err := healthcheck(addr); err != nil {
		t.Fatal(err)
	}
	status = 500
	if healthcheck(addr) == nil {
		t.Fatal("a failing server passed")
	}
}
