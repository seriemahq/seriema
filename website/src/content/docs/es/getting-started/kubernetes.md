---
title: Instalar en Kubernetes
description: "Ejecuta Seriema con Helm."
sidebar:
  order: 3
---

## Requisitos

Kubernetes 1.25 o posterior y Helm 3.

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

Abre http://localhost:8080 y [crea el primer administrador](/es/getting-started/first-steps/). Si el navegador no
mantiene la sesión por HTTP simple, usa `--set config.secureCookies=false` mientras pruebas.

:::caution
Guarda los dos valores. Las actualizaciones los necesitan, y sin la clave se pierden los secretos de los proveedores.
:::

## Con tus valores

Crea un `values.yaml`:

```yaml
replicaCount: 2

config:
  secretKey: "pega la salida de openssl rand -base64 32"
  defaultLanguage: es

postgresql:
  enabled: false
externalDatabase:
  url: postgres://seriema:clave@db.example.com:5432/seriema?sslmode=require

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

## Secrets que gestionas tú

Para no dejar secretos en los valores, crea un Secret con `SERIEMA_SECRET_KEY` y `SERIEMA_DATABASE_URL` e indícalo
en `existingSecret`. En ese caso no se usa el Postgres del chart.

```bash
kubectl -n seriema create secret generic seriema-config \
  --from-literal=SERIEMA_SECRET_KEY="$(openssl rand -base64 32)" \
  --from-literal=SERIEMA_DATABASE_URL='postgres://seriema:clave@db:5432/seriema'
```

## La base incluida

Es un único Postgres con un volumen, sin replicación ni copias de seguridad. Sirve para empezar y para equipos
pequeños. En producción, prefiere una base gestionada o un operador de Postgres. Desinstalar la release conserva el
volumen.

Todas las opciones están en la [referencia del chart](/es/reference/helm/).
