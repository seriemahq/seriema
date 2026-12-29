---
title: Alert intake API
description: "Sending alerts and heartbeats."
sidebar:
  order: 4
---

## Sending alerts

`POST /api/ingest/alertmanager`, `/api/ingest/grafana` or `/api/ingest/generic`, with the header
`Authorization: Bearer <service key>`.

```bash
curl -X POST https://oncall.example.com/api/ingest/generic \
  -H 'Authorization: Bearer srm_...' \
  -d '{
    "status": "firing",
    "dedupKey": "disk-db01",
    "title": "Disk full on db-01",
    "details": "92% used",
    "priority": 2,
    "url": "https://monitor.example.com/alert/1",
    "annotations": {
      "runbook_url": "https://wiki.example.com/runbooks/disk",
      "dashboard_url": "https://grafana.example.com/d/db01"
    }
  }'
```

| Field | Meaning |
|---|---|
| `status` | `firing` or `resolved`. Required |
| `dedupKey` | Same problem, same key. Required |
| `title` | Required when firing |
| `details`, `url` | Optional |
| `priority` | 1 to 5; 3 by default |
| `labels`, `annotations` | Text pairs |

Send `"status": "resolved"` with the same `dedupKey` to close the alert. In Alertmanager and Grafana, the `severity`
label sets the priority: `critical` P1, `error` P2, `warning` P3, `info` P4.

| Answer | Meaning |
|---|---|
| `202` | Received |
| `400` | The body is not what the kind expects |
| `401` | Missing or revoked key |
| `413` | Body too large |
| `429` | Too many requests for this key (more than 600 a minute) |

## Heartbeats

`GET` or `POST /api/heartbeat/<token>` answers `204`.
