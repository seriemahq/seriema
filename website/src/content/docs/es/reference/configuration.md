---
title: Configuración
description: "Variables de entorno."
sidebar:
  order: 1
---

| Variable | Por defecto | Significado |
|---|---|---|
| `SERIEMA_DATABASE_URL` | | Conexión a Postgres. Obligatoria. Postgres 18 |
| `SERIEMA_SECRET_KEY` | | 32 bytes en base64. Cifra los secretos de los proveedores y firma los enlaces |
| `SERIEMA_ADDR` | `:8080` | Dirección de escucha |
| `SERIEMA_SECURE_COOKIES` | `true` | `false` solo con HTTP simple |
| `SERIEMA_DEFAULT_LANGUAGE` | `en` | `en`, `pt-BR` o `es` |
| `SERIEMA_METRICS_ADDR` | vacío | Dirección de `/metrics`; vacío la desactiva |

Solo los archivos Compose leen: `POSTGRES_PASSWORD`, `SERIEMA_IMAGE`, `SERIEMA_BIND`, `SERIEMA_PORT` y
`SERIEMA_DOMAIN`.

Todo lo demás se configura en la interfaz web.
