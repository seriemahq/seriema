// Package config reads Seriema settings from the environment.
package config

import (
	"encoding/base64"
	"errors"
)

type Config struct {
	Addr            string
	MetricsAddr     string // empty turns the metrics off
	DatabaseURL     string
	DefaultLanguage string
	SecureCookies   bool
	SecretKey       []byte
}

func Load(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:            or(getenv("SERIEMA_ADDR"), ":8080"),
		MetricsAddr:     getenv("SERIEMA_METRICS_ADDR"),
		DatabaseURL:     getenv("SERIEMA_DATABASE_URL"),
		DefaultLanguage: or(getenv("SERIEMA_DEFAULT_LANGUAGE"), "en"),
		SecureCookies:   getenv("SERIEMA_SECURE_COOKIES") != "false",
	}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("SERIEMA_DATABASE_URL is required")
	}
	if raw := getenv("SERIEMA_SECRET_KEY"); raw != "" {
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(key) != 32 {
			return Config{}, errors.New("SERIEMA_SECRET_KEY must be 32 bytes in base64 (openssl rand -base64 32)")
		}
		c.SecretKey = key
	}
	return c, nil
}

func or(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
