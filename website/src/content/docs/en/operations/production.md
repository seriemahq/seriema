---
title: Running in production
description: "Backup, upgrade and monitoring."
sidebar:
  order: 1
---

## Checklist

- HTTPS in front, with `SERIEMA_SECURE_COOKIES=true`.
- `SERIEMA_SECRET_KEY` and the database password kept somewhere safe.
- A database backup that you have restored at least once.
- Something outside Seriema watching Seriema.
- At least two people with administrator role.

## Backup

With Compose:

```bash
docker compose exec -T postgres pg_dump -U seriema seriema | gzip > seriema.sql.gz
```

To restore into an empty installation:

```bash
docker compose up -d postgres
```

```bash
gunzip -c seriema.sql.gz | docker compose exec -T postgres psql -U seriema seriema
```

```bash
docker compose up -d
```

With the bundled Postgres of the chart:

```bash
kubectl -n seriema exec seriema-postgres-0 -- pg_dump -U seriema seriema | gzip > seriema.sql.gz
```

The backup is useless for the provider secrets without the same `SERIEMA_SECRET_KEY`.

## Upgrade

Back up first; the database is migrated when the new version starts.

With Compose, change the version of the image in `docker-compose.yml` (or `SERIEMA_IMAGE` in `.env`), then:

```bash
docker compose pull && docker compose up -d
```

With Helm, keeping your values file:

```bash
helm upgrade seriema oci://ghcr.io/seriemahq/charts/seriema --version NEW_VERSION -n seriema -f values.yaml
```

## Monitoring

- `/healthz` answers 503 when a message has been waiting for more than 5 minutes. Point an external monitor at it.
- `SERIEMA_METRICS_ADDR` (for example `:9090`) serves Prometheus metrics on `/metrics`. Do not expose it to the
  internet. In the chart, use `metrics.enabled` and `metrics.serviceMonitor.enabled`.

## Several instances

More than one instance can share the database: each piece of work is claimed by only one. The limits against
repeated sign-ins and alert floods are counted per instance.
