# Providers e alertas

:::warning
O Seriema recebe os alertas e os mostra. Para avisar alguém, ligue uma [política de escalonamento](./escalation.md) ao serviço.
:::

## Chave de cifragem

Senhas e tokens dos providers são guardados cifrados. Gere a chave uma vez e guarde:

```bash
openssl rand -base64 32
```

Defina-a como `SERIEMA_SECRET_KEY` (no `.env`, se usar Compose). Se ela se perder, digite os segredos de novo.

## Providers

Administradores configuram em **Configurações > Providers** e conferem cada um com **Enviar teste**.

| Provider | O que é preciso |
|---|---|
| Slack | Token de bot com `chat:write`; convide o bot para o canal |
| Telegram | Token do bot (@BotFather) e o ID do chat |
| SMTP | Servidor, porta, criptografia, remetente e, se exigido, usuário e senha |
| Resend | Uma chave de API e um remetente de domínio verificado no Resend |
| Discord | A URL do webhook do canal (Editar canal > Integrações > Webhooks) |
| Rocket.Chat | A URL de uma integração de webhook de entrada |
| Teams | A URL do workflow "Quando uma solicitação de webhook do Teams é recebida" |
| Webhook | Um endereço e uma chave de assinatura. Cada chamada leva `X-Seriema-Signature: sha256=<HMAC do corpo>` |

## Serviços e chaves de API

Em **Configurações > Integrações**, crie um serviço de um time e depois uma chave para ele. A chave aparece uma única vez.

### Alertmanager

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

### Grafana

Crie um contact point do tipo **Webhook** com o endereço `https://oncall.example.com/api/ingest/grafana`, esquema `Bearer` em Authorization Header e a chave como credencial.

### Outras ferramentas

```bash
curl -X POST https://oncall.example.com/api/ingest/generic \
  -H 'Authorization: Bearer srm_...' \
  -d '{"status":"firing","dedupKey":"disk-db01","title":"Disk full","priority":2}'
```

Envie `"status":"resolved"` com o mesmo `dedupKey` para fechar o alerta.

## Prioridade

O rótulo `severity` define: `critical` P1, `error` P2, `warning` P3, `info` P4. Sem o rótulo, P3.

## Playbooks e gráficos

A tela do alerta mostra o playbook e os gráficos em destaque. Envie como anotações da regra de alerta:
`runbook_url` para o playbook e `dashboard_url` para o gráfico. Os links de painel e dashboard do Grafana são
lidos automaticamente. No webhook genérico, envie dentro de `annotations`.

## Heartbeats

Para uma rotina que precisa rodar com frequência, crie um heartbeat no serviço (Configurações, Integrações) e chame o
endereço dele no fim de cada execução. Se ficar em silêncio além do limite, um alerta abre; a chamada seguinte o fecha.

```bash
curl -fsS https://seu-endereco/api/heartbeat/hb_...
```

## Modo manutenção

Ligue por 1, 2 ou 4 horas em um serviço. Os alertas continuam sendo registrados, mas ninguém é avisado até terminar;
os que seguirem abertos começam o escalonamento do primeiro passo.

## Alertas antigos

Em Configurações, Geral, escolha depois de quantos dias os alertas parados são fechados e os fechados são apagados.

## Métricas Prometheus

Defina `SERIEMA_METRICS_ADDR`, por exemplo `:9090`, para servir `/metrics` nessa porta. Não exponha à internet.
