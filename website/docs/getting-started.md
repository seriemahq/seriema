---
slug: /
---

# Getting started

Seriema is an open source on-call platform: teams, schedules, escalation and alerts, all configured in the web interface.

:::warning Early release
This version manages people and teams only. Alerting arrives in later releases, and the first of them will not include phone calls, SMS or push notifications, so an alert at night may not wake anyone.
:::

## Run it

You need Docker with Compose.

```bash
docker compose up -d --build
```

Open http://localhost:8080 and create the first administrator. Until you do, anyone who can reach the server can create it, so finish this step before exposing Seriema to a network.

## Configuration

| Variable | Meaning |
|---|---|
| `SERIEMA_DATABASE_URL` | Postgres connection string (required) |
| `SERIEMA_ADDR` | Listen address, `:8080` by default |
| `SERIEMA_DEFAULT_LANGUAGE` | Language of new accounts when none is chosen: `en`, `pt-BR` or `es` |
| `SERIEMA_SECURE_COOKIES` | Keep `true` behind HTTPS. The bundled Compose file sets `false` for local HTTP |
| `SERIEMA_SECRET_KEY` | Encrypts provider secrets: `openssl rand -base64 32` |
| `POSTGRES_PASSWORD` | Database password used by Compose. Change it in production |
