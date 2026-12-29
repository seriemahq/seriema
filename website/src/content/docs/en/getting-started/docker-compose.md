---
title: Install with Docker Compose
description: "Run Seriema on one server."
sidebar:
  order: 2
---

## Requirements

A Linux server (or any machine) with Docker and the Compose plugin. The image is published for `amd64` and `arm64`.

## Install from the published image

Download the files of the [latest release](https://github.com/seriemahq/seriema/releases/latest) into an empty
directory:

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/docker-compose.yml
```

```bash
curl -fsSL https://github.com/seriemahq/seriema/releases/latest/download/env.example -o .env
```

Edit `.env` and set the two required values:

```bash
openssl rand -hex 24
```

That is `POSTGRES_PASSWORD`. And the key that encrypts the provider secrets:

```bash
openssl rand -base64 32
```

That is `SERIEMA_SECRET_KEY`. Then start it:

```bash
docker compose up -d
```

Open http://localhost:8080 and [create the first administrator](/en/getting-started/first-steps/).

:::caution
Until the first administrator exists, anyone who reaches the server can create it. The Compose file listens only on
`127.0.0.1` for that reason.
:::

## HTTPS

Chat buttons do not need it, but phone calls, SMS replies, sign-in with another service and links in messages need a
public address. Point a domain to the server, open ports 80 and 443, download the two extra files and set
`SERIEMA_DOMAIN` and `SERIEMA_SECURE_COOKIES=true` in `.env`:

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/docker-compose.tls.yml
```

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/Caddyfile
```

```bash
docker compose -f docker-compose.yml -f docker-compose.tls.yml up -d
```

Caddy obtains and renews the certificate. If you already have a reverse proxy, leave these files out and forward to
`127.0.0.1:8080`.

## Build from the source

```bash
git clone https://github.com/seriemahq/seriema.git
```

```bash
cd seriema && docker compose up -d --build
```
