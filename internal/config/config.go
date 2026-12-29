// Package config reads Seriema settings from the environment.
package config

import "errors"

type Config struct {
	Addr            string
	DatabaseURL     string
	DefaultLanguage string
	SecureCookies   bool
}

func Load(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:            or(getenv("SERIEMA_ADDR"), ":8080"),
		DatabaseURL:     getenv("SERIEMA_DATABASE_URL"),
		DefaultLanguage: or(getenv("SERIEMA_DEFAULT_LANGUAGE"), "en"),
		SecureCookies:   getenv("SERIEMA_SECURE_COOKIES") != "false",
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("SERIEMA_DATABASE_URL is required")
	}
	return c, nil
}

func or(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
