---
title: API de entrada de alertas
description: "Enviar alertas y heartbeats."
sidebar:
  order: 4
---

## Enviar alertas

`POST /api/ingest/alertmanager`, `/api/ingest/grafana` o `/api/ingest/generic`, con la cabecera
`Authorization: Bearer <clave del servicio>`.

```bash
curl -X POST https://oncall.example.com/api/ingest/generic \
  -H 'Authorization: Bearer srm_...' \
  -d '{
    "status": "firing",
    "dedupKey": "disk-db01",
    "title": "Disco lleno en db-01",
    "details": "92% en uso",
    "priority": 2,
    "url": "https://monitor.example.com/alert/1",
    "annotations": {
      "runbook_url": "https://wiki.example.com/runbooks/disk",
      "dashboard_url": "https://grafana.example.com/d/db01"
    }
  }'
```

| Campo | Significado |
|---|---|
| `status` | `firing` o `resolved`. Obligatorio |
| `dedupKey` | Mismo problema, misma clave. Obligatorio |
| `title` | Obligatorio en `firing` |
| `details`, `url` | Opcionales |
| `priority` | 1 a 5; 3 por defecto |
| `labels`, `annotations` | Pares de texto |

Envía `"status": "resolved"` con el mismo `dedupKey` para cerrar la alerta. En Alertmanager y Grafana, la etiqueta
`severity` fija la prioridad: `critical` P1, `error` P2, `warning` P3, `info` P4.

| Respuesta | Significado |
|---|---|
| `202` | Recibido |
| `400` | El cuerpo no es lo que el tipo espera |
| `401` | Clave ausente o revocada |
| `413` | Cuerpo demasiado grande |
| `429` | Demasiadas peticiones para la clave (más de 600 por minuto) |

## Heartbeats

`GET` o `POST /api/heartbeat/<token>` responde `204`.
