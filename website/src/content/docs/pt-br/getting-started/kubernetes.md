---
title: Instalar no Kubernetes
description: "Rode o Seriema com Helm."
sidebar:
  order: 3
---

## Requisitos

Kubernetes 1.25 ou mais novo e Helm 3.

## Instalar

```bash
helm install seriema oci://ghcr.io/seriemahq/charts/seriema --version 0.1.0 \
  --namespace seriema --create-namespace \
  --set config.secretKey="$(openssl rand -base64 32)" \
  --set postgresql.password="$(openssl rand -hex 24)"
```

```bash
kubectl -n seriema port-forward svc/seriema 8080:80
```

Abra http://localhost:8080 e [crie o primeiro administrador](/pt-br/getting-started/first-steps/). Se o navegador
não mantiver o login por HTTP puro, use `--set config.secureCookies=false` enquanto experimenta.

:::caution
Guarde os dois valores. As atualizações precisam deles, e sem a chave os segredos dos providers se perdem.
:::

## Com os seus valores

Crie um `values.yaml`:

```yaml
replicaCount: 2

config:
  secretKey: "cole a saída de openssl rand -base64 32"
  defaultLanguage: pt-BR

postgresql:
  enabled: false
externalDatabase:
  url: postgres://seriema:senha@db.example.com:5432/seriema?sslmode=require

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

## Secrets gerenciados por você

Para não deixar segredos no values, crie um Secret com `SERIEMA_SECRET_KEY` e `SERIEMA_DATABASE_URL` e informe em
`existingSecret`. Nesse caso o Postgres do chart não é usado.

```bash
kubectl -n seriema create secret generic seriema-config \
  --from-literal=SERIEMA_SECRET_KEY="$(openssl rand -base64 32)" \
  --from-literal=SERIEMA_DATABASE_URL='postgres://seriema:senha@db:5432/seriema'
```

## O banco que vem junto

É um único Postgres com um volume, sem replicação e sem backup. Serve para começar e para times pequenos. Em
produção, prefira um banco gerenciado ou um operador de Postgres. Desinstalar a release mantém o volume.

Todas as opções estão na [referência do chart](/pt-br/reference/helm/).
