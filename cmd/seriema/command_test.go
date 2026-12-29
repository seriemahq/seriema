package main

import (
	"context"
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
