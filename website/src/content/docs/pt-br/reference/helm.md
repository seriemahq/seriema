---
title: Valores do chart Helm
description: "Opções do chart."
sidebar:
  order: 2
---

| Valor | Padrão | Significado |
|---|---|---|
| `replicaCount` | `1` | Pods do Seriema |
| `image.repository` / `image.tag` | `ghcr.io/seriemahq/seriema` / versão do chart | Imagem |
| `config.secretKey` | | Obrigatório sem `existingSecret` |
| `config.defaultLanguage` | `en` | Idioma das contas novas |
| `config.secureCookies` | `true` | `false` só em HTTP puro |
| `existingSecret` | | Secret com `SERIEMA_SECRET_KEY` e `SERIEMA_DATABASE_URL` |
| `postgresql.enabled` | `true` | Instala o Postgres do chart |
| `postgresql.password` | | Obrigatório quando ligado |
| `postgresql.storage` / `storageClass` | `8Gi` / padrão | Volume |
| `externalDatabase.url` | | Usado com o do chart desligado |
| `service.type` / `port` | `ClusterIP` / `80` | Service |
| `ingress.enabled` / `className` / `host` / `annotations` | desligado | Ingress |
| `ingress.tls.enabled` / `secretName` | `true` / `seriema-tls` | TLS do ingress |
| `metrics.enabled` / `port` | desligado / `9090` | Porta e service de métricas |
| `metrics.serviceMonitor.enabled` | `false` | Para o Prometheus Operator |
| `resources` | 50m, 64Mi (limite 256Mi) | Do pod do Seriema |
| `podDisruptionBudget.enabled` | `false` | Use com duas ou mais réplicas |
| `extraEnv`, `podAnnotations`, `podLabels`, `nodeSelector`, `tolerations`, `affinity`, `topologySpreadConstraints` | | Agendamento e extras |

```bash
helm show values oci://ghcr.io/seriemahq/charts/seriema --version 0.2.0
```
