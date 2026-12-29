---
title: Configuration
description: "Environment variables."
sidebar:
  order: 1
---

| Variable | Default | Meaning |
|---|---|---|
| `SERIEMA_DATABASE_URL` | | Postgres connection string. Required. Postgres 18 |
| `SERIEMA_SECRET_KEY` | | 32 bytes in base64. Encrypts provider secrets and signs message links |
| `SERIEMA_ADDR` | `:8080` | Listen address |
| `SERIEMA_SECURE_COOKIES` | `true` | `false` only over plain HTTP |
| `SERIEMA_DEFAULT_LANGUAGE` | `en` | `en`, `pt-BR` or `es` |
| `SERIEMA_METRICS_ADDR` | empty | Address for `/metrics`; empty turns it off |

Only the Compose files read: `POSTGRES_PASSWORD`, `SERIEMA_IMAGE`, `SERIEMA_BIND`, `SERIEMA_PORT` and
`SERIEMA_DOMAIN`.

Everything else is configured in the web interface.
