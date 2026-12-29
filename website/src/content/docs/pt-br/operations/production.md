---
title: Rodando em produção
description: "Backup, atualização e monitoramento."
sidebar:
  order: 1
---

## Lista de conferência

- HTTPS na frente, com `SERIEMA_SECURE_COOKIES=true`.
- `SERIEMA_SECRET_KEY` e a senha do banco guardadas em lugar seguro.
- Um backup do banco que você já restaurou ao menos uma vez.
- Algo de fora do Seriema vigiando o Seriema.
- Pelo menos duas pessoas como administradoras.

## Backup

Com Compose:

```bash
docker compose exec -T postgres pg_dump -U seriema seriema | gzip > seriema.sql.gz
```

Para restaurar em uma instalação vazia:

```bash
docker compose up -d postgres
```

```bash
gunzip -c seriema.sql.gz | docker compose exec -T postgres psql -U seriema seriema
```

```bash
docker compose up -d
```

Com o Postgres do chart:

```bash
kubectl -n seriema exec seriema-postgres-0 -- pg_dump -U seriema seriema | gzip > seriema.sql.gz
```

Sem a mesma `SERIEMA_SECRET_KEY`, o backup não recupera os segredos dos providers.

## Atualizar

Faça o backup antes; o banco é migrado quando a versão nova sobe.

Com Compose, mude a versão da imagem no `docker-compose.yml` (ou `SERIEMA_IMAGE` no `.env`) e rode:

```bash
docker compose pull && docker compose up -d
```

Com Helm, mantendo o seu arquivo de valores:

```bash
helm upgrade seriema oci://ghcr.io/seriemahq/charts/seriema --version NOVA_VERSAO -n seriema -f values.yaml
```

## Monitoramento

- `/healthz` responde 503 quando há mensagem esperando há mais de 5 minutos. Aponte um monitor externo para ele.
- `SERIEMA_METRICS_ADDR` (por exemplo `:9090`) serve métricas Prometheus em `/metrics`. Não exponha à internet. No
  chart, use `metrics.enabled` e `metrics.serviceMonitor.enabled`.

## Várias instâncias

Mais de uma instância pode usar o mesmo banco: cada trabalho é pego por uma só. Os limites contra tentativas
repetidas de login e enxurradas de alertas são contados por instância.
