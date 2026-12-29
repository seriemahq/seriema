---
title: En producción
description: "Copias, actualización y monitoreo."
sidebar:
  order: 1
---

## Lista de comprobación

- HTTPS delante, con `SERIEMA_SECURE_COOKIES=true`.
- `SERIEMA_SECRET_KEY` y la contraseña de la base guardadas en lugar seguro.
- Una copia de la base que hayas restaurado al menos una vez.
- Algo externo a Seriema vigilando a Seriema.
- Al menos dos personas administradoras.

## Copia de seguridad

Con Compose:

```bash
docker compose exec -T postgres pg_dump -U seriema seriema | gzip > seriema.sql.gz
```

Para restaurar en una instalación vacía:

```bash
docker compose up -d postgres
```

```bash
gunzip -c seriema.sql.gz | docker compose exec -T postgres psql -U seriema seriema
```

```bash
docker compose up -d
```

Con el Postgres del chart:

```bash
kubectl -n seriema exec seriema-postgres-0 -- pg_dump -U seriema seriema | gzip > seriema.sql.gz
```

Sin la misma `SERIEMA_SECRET_KEY`, la copia no recupera los secretos de los proveedores.

## Actualizar

Haz antes la copia; la base se migra cuando arranca la versión nueva.

Con Compose, cambia la versión de la imagen en `docker-compose.yml` (o `SERIEMA_IMAGE` en `.env`) y ejecuta:

```bash
docker compose pull && docker compose up -d
```

Con Helm, conservando tu archivo de valores:

```bash
helm upgrade seriema oci://ghcr.io/seriemahq/charts/seriema --version NUEVA_VERSION -n seriema -f values.yaml
```

## Monitoreo

- `/healthz` responde 503 cuando un mensaje lleva más de 5 minutos esperando. Apunta un monitor externo a él.
- `SERIEMA_METRICS_ADDR` (por ejemplo `:9090`) sirve métricas de Prometheus en `/metrics`. No lo expongas a
  internet. En el chart, usa `metrics.enabled` y `metrics.serviceMonitor.enabled`.

## Varias instancias

Más de una instancia puede compartir la base: cada trabajo lo toma una sola. Los límites contra intentos repetidos
de acceso y avalanchas de alertas se cuentan por instancia.
