---
title: Serviços e integrações
description: "Alertmanager, Grafana e chaves."
sidebar:
  order: 7
---

Em **Configurações → Integrações**, crie um serviço e uma chave para ele. A chave aparece uma única vez.

![Serviços com chaves e heartbeats](../../../../assets/screens/pt-br/integrations.png)

## Serviços de todos os times

Para o que todo mundo usa, como um banco de dados ou a rede, escolha **Todos os times** como o time do novo serviço.

- Sem política de escalonamento, todos que estão de plantão em todas as escalas de todos os times são avisados uma vez, ao mesmo tempo.
- Para chamar só algumas pessoas, escolha uma política de qualquer time.
- Qualquer pessoa que faça parte de um time pode reconhecer, fechar, comentar e escalar os alertas dele.
- Se o time dono da política for excluído, o serviço continua e volta a chamar todos os plantonistas.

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
