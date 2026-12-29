---
title: Install on Kubernetes
description: "Run Seriema with Helm."
sidebar:
  order: 3
---

## Requirements

Kubernetes 1.25 or later and Helm 3.

## Install

```bash
helm install seriema oci://ghcr.io/seriemahq/charts/seriema --version 0.1.0 \
  --namespace seriema --create-namespace \
  --set config.secretKey="$(openssl rand -base64 32)" \
  --set postgresql.password="$(openssl rand -hex 24)"
```

```bash
kubectl -n seriema port-forward svc/seriema 8080:80
```

Open http://localhost:8080 and [create the first administrator](/en/getting-started/first-steps/). If the browser
does not keep you signed in over plain HTTP, add `--set config.secureCookies=false` while you try it.

:::caution
Keep both values. Upgrades need them again, and without the secret key the stored provider secrets are lost.
:::

## With your own values

Create a `values.yaml`:

```yaml
replicaCount: 2

config:
  secretKey: "paste the output of openssl rand -base64 32"
  defaultLanguage: en

postgresql:
  enabled: false
externalDatabase:
  url: postgres://seriema:password@db.example.com:5432/seriema?sslmode=require

ingress:
  enabled: true
  className: nginx
  host: oncall.example.com
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt
  tls:
    secretName: seriema-tls

podDisruptionBudget:
  enabled: true
```

```bash
helm upgrade --install seriema oci://ghcr.io/seriemahq/charts/seriema --version 0.1.0 \
  --namespace seriema --create-namespace -f values.yaml
```

## Secrets you manage yourself

To keep secrets out of values, create a Secret with `SERIEMA_SECRET_KEY` and `SERIEMA_DATABASE_URL` and set
`existingSecret`. The bundled Postgres is not used in this case.

```bash
kubectl -n seriema create secret generic seriema-config \
  --from-literal=SERIEMA_SECRET_KEY="$(openssl rand -base64 32)" \
  --from-literal=SERIEMA_DATABASE_URL='postgres://seriema:password@db:5432/seriema'
```

## The bundled database

It is a single Postgres with a volume, with no replication and no backups. It is fine to start and for small teams.
For production, prefer a managed database or a Postgres operator. Uninstalling the release keeps the volume.

All options are in the [chart reference](/en/reference/helm/).
