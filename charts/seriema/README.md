# Seriema Helm chart

```bash
helm install seriema oci://ghcr.io/seriemahq/charts/seriema --version 0.1.0 \
  --namespace seriema --create-namespace \
  --set config.secretKey="$(openssl rand -base64 32)" \
  --set postgresql.password="$(openssl rand -hex 24)"
```

Keep both values: pass the same ones on upgrades, or create your own Secret and set `existingSecret`.
Every option is described in [values.yaml](values.yaml). The bundled Postgres has no replication and no
backups; for production use `externalDatabase.url`.
