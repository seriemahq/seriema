package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/config"
	"github.com/seriemahq/seriema/internal/db"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/settings"
)

const usage = `usage: seriema [command]

  serve                          run the server (the default)
  version                        print the version
  healthcheck                    exit 0 when the local server answers
  add-user --name N --email E [--admin]
                                 create an account
  set-password --email E         replace a password and end that person's sessions
  password-login on              turn the password form back on

The password is read from standard input, or from SERIEMA_PASSWORD.`

func command(args []string) error {
	name := "serve"
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	switch name {
	case "serve":
		return run()
	case "healthcheck":
		return healthcheck(os.Getenv("SERIEMA_ADDR"))
	case "version":
		fmt.Println(version)
		return nil
	case "add-user", "set-password", "password-login":
		return admin(context.Background(), name, args, os.Stdin, os.Getenv)
	}
	return errors.New(usage)
}

// healthcheck lets a container test itself; the image has no shell or curl.
func healthcheck(addr string) error {
	if addr == "" {
		addr = ":8080"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	client := &http.Client{Timeout: 4 * time.Second}
	res, err := client.Get("http://" + net.JoinHostPort(host, port) + "/api/status")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answered %d", res.StatusCode)
	}
	return nil
}

// admin is what someone with access to the server can do without signing in.
func admin(ctx context.Context, name string, args []string, stdin io.Reader, getenv func(string) string) error {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	person := flags.String("name", "", "full name")
	email := flags.String("email", "", "e-mail address")
	isAdmin := flags.Bool("admin", false, "make the account an administrator")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	store, err := settings.NewStore(pool, cfg.SecretKey)
	if err != nil {
		return err
	}
	if name == "password-login" {
		if flags.Arg(0) != "on" {
			return errors.New(usage)
		}
		return store.SetPasswordLogin(ctx, true)
	}
	if a, err := mail.ParseAddress(*email); err != nil || a.Address != *email {
		return errors.New("--email must be an e-mail address")
	}
	password := getenv("SERIEMA_PASSWORD")
	if password == "" {
		fmt.Fprint(os.Stderr, "Password: ")
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		password = strings.TrimRight(line, "\r\n")
	}
	if len(password) < 10 {
		return errors.New("the password needs at least 10 characters")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	dir := directory.NewStore(pool)
	if name == "set-password" {
		id, _, _, err := dir.Credentials(ctx, *email)
		if err != nil {
			return fmt.Errorf("no account with that e-mail: %w", err)
		}
		if err := dir.SetPassword(ctx, id, id, hash); err != nil {
			return err
		}
		return auth.NewSessions(pool, 0).DeleteByUser(ctx, id)
	}
	if strings.TrimSpace(*person) == "" {
		return errors.New("--name is required")
	}
	general, err := store.General(ctx)
	if err != nil {
		return err
	}
	role, lang := "member", general.Language
	if *isAdmin {
		role = "admin"
	}
	if lang == "" {
		lang = cfg.DefaultLanguage
	}
	_, err = dir.Register(ctx, directory.NewUser{Name: strings.TrimSpace(*person), Email: *email, PasswordHash: hash,
		Role: role, Language: lang, Timezone: general.Timezone})
	return err
}
