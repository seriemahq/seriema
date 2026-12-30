---
title: Helm chart values
description: "Options of the chart."
sidebar:
  order: 2
---

| Value | Default | Meaning |
|---|---|---|
| `replicaCount` | `1` | Seriema pods |
| `image.repository` / `image.tag` | `ghcr.io/seriemahq/seriema` / chart version | Image |
| `config.secretKey` | | Required without `existingSecret` |
| `config.defaultLanguage` | `en` | Language of new accounts |
| `config.secureCookies` | `true` | `false` only over plain HTTP |
| `existingSecret` | | Secret with `SERIEMA_SECRET_KEY` and `SERIEMA_DATABASE_URL` |
| `postgresql.enabled` | `true` | Install the bundled Postgres |
| `postgresql.password` | | Required when enabled |
| `postgresql.storage` / `storageClass` | `8Gi` / default | Volume |
| `externalDatabase.url` | | Used when the bundled one is off |
| `service.type` / `port` | `ClusterIP` / `80` | Service |
| `ingress.enabled` / `className` / `host` / `annotations` | off | Ingress |
| `ingress.tls.enabled` / `secretName` | `true` / `seriema-tls` | TLS of the ingress |
| `metrics.enabled` / `port` | off / `9090` | Metrics port and service |
| `metrics.serviceMonitor.enabled` | `false` | For the Prometheus Operator |
| `resources` | 50m, 64Mi (limit 256Mi) | Of the Seriema pod |
| `podDisruptionBudget.enabled` | `false` | Use with two or more replicas |
| `extraEnv`, `podAnnotations`, `podLabels`, `nodeSelector`, `tolerations`, `affinity`, `topologySpreadConstraints` | | Scheduling and extras |

```bash
helm show values oci://ghcr.io/seriemahq/charts/seriema --version 0.2.0
```
