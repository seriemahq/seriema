---
title: Serviços e integrações
description: "Alertmanager, Grafana e chaves."
sidebar:
  order: 7
---

Em **Configurações → Integrações**, crie um serviço e uma chave para ele. A chave aparece uma única vez.

![Serviços com chaves e heartbeats](../../../../assets/screens/pt-br/integrations.png)

## Alertmanager

```yaml
receivers:
  - name: seriema
    webhook_configs:
      - url: https://oncall.example.com/api/ingest/alertmanager
        send_resolved: true
        http_config:
          authorization:
            credentials: srm_...
```

## Grafana

Crie um contact point do tipo **Webhook** com o endereço `https://oncall.example.com/api/ingest/grafana`, esquema
`Bearer` em Authorization Header e a chave como credencial.

## Outras ferramentas

Veja a [referência da API](/pt-br/reference/api/).
