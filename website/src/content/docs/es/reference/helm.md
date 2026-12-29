---
title: Valores del chart de Helm
description: "Opciones del chart."
sidebar:
  order: 2
---

| Valor | Por defecto | Significado |
|---|---|---|
| `replicaCount` | `1` | Pods de Seriema |
| `image.repository` / `image.tag` | `ghcr.io/seriemahq/seriema` / versión del chart | Imagen |
| `config.secretKey` | | Obligatorio sin `existingSecret` |
| `config.defaultLanguage` | `en` | Idioma de las cuentas nuevas |
| `config.secureCookies` | `true` | `false` solo con HTTP simple |
| `existingSecret` | | Secret con `SERIEMA_SECRET_KEY` y `SERIEMA_DATABASE_URL` |
| `postgresql.enabled` | `true` | Instala el Postgres del chart |
| `postgresql.password` | | Obligatorio si está activo |
| `postgresql.storage` / `storageClass` | `8Gi` / por defecto | Volumen |
| `externalDatabase.url` | | Se usa con el del chart apagado |
| `service.type` / `port` | `ClusterIP` / `80` | Service |
| `ingress.enabled` / `className` / `host` / `annotations` | apagado | Ingress |
| `ingress.tls.enabled` / `secretName` | `true` / `seriema-tls` | TLS del ingress |
| `metrics.enabled` / `port` | apagado / `9090` | Puerto y service de métricas |
| `metrics.serviceMonitor.enabled` | `false` | Para Prometheus Operator |
| `resources` | 50m, 64Mi (límite 256Mi) | Del pod de Seriema |
| `podDisruptionBudget.enabled` | `false` | Úsalo con dos o más réplicas |
| `extraEnv`, `podAnnotations`, `podLabels`, `nodeSelector`, `tolerations`, `affinity`, `topologySpreadConstraints` | | Planificación y extras |

```bash
helm show values oci://ghcr.io/seriemahq/charts/seriema --version 0.1.0
```
