---
title: API de entrada de alertas
description: "Enviar alertas e heartbeats."
sidebar:
  order: 4
---

## Enviar alertas

`POST /api/ingest/alertmanager`, `/api/ingest/grafana` ou `/api/ingest/generic`, com o cabeçalho
`Authorization: Bearer <chave do serviço>`.

```bash
curl -X POST https://oncall.example.com/api/ingest/generic \
  -H 'Authorization: Bearer srm_...' \
  -d '{
    "status": "firing",
    "dedupKey": "disk-db01",
    "title": "Disco cheio em db-01",
    "details": "92% de uso",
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
| `status` | `firing` ou `resolved`. Obrigatório |
| `dedupKey` | Mesmo problema, mesma chave. Obrigatório |
| `title` | Obrigatório em `firing` |
| `details`, `url` | Opcionais |
| `priority` | 1 a 5; 3 por padrão |
| `labels`, `annotations` | Pares de texto |

Envie `"status": "resolved"` com o mesmo `dedupKey` para fechar o alerta. No Alertmanager e no Grafana, o rótulo
`severity` define a prioridade: `critical` P1, `error` P2, `warning` P3, `info` P4.

| Resposta | Significado |
|---|---|
| `202` | Recebido |
| `400` | O corpo não é o que o tipo espera |
| `401` | Chave ausente ou revogada |
| `413` | Corpo grande demais |
| `429` | Requisições demais para a chave (mais de 600 por minuto) |

## Heartbeats

`GET` ou `POST /api/heartbeat/<token>` responde `204`.
