# Providers and alerts

:::warning
Seriema receives alerts and shows them. To notify people, link an [escalation policy](./escalation.md) to the service.
:::

## Secret key

Provider passwords and tokens are stored encrypted. Create the key once and keep it:

```bash
openssl rand -base64 32
```

Set it as `SERIEMA_SECRET_KEY` (in `.env` when you use Compose). If it is lost, enter the secrets again.

## Providers

Administrators configure them in **Settings > Providers** and check each with **Send test**.

| Provider | What you need |
|---|---|
| Slack | A bot token with `chat:write`; invite the bot to the channel |
| Telegram | The bot token from @BotFather and the chat ID |
| SMTP | Server, port, encryption, sender and, if required, user and password |
| Resend | An API key and a sender on a domain verified in Resend |
| Discord | The channel webhook URL (Edit channel > Integrations > Webhooks) |
| Rocket.Chat | The URL of an incoming webhook integration |
| Teams | The URL of the "When a Teams webhook request is received" workflow |
| Webhook | An address and a signing key. Each call carries `X-Seriema-Signature: sha256=<HMAC of the body>` |

## Services and API keys

In **Settings > Integrations**, create a service owned by a team, then a key for it. The key is shown only once.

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

Add a **Webhook** contact point with the address `https://oncall.example.com/api/ingest/grafana`, Authorization Header scheme `Bearer` and the key as credentials.

### Anything else

```bash
curl -X POST https://oncall.example.com/api/ingest/generic \
  -H 'Authorization: Bearer srm_...' \
  -d '{"status":"firing","dedupKey":"disk-db01","title":"Disk full","priority":2}'
```

Send `"status":"resolved"` with the same `dedupKey` to close the alert.

## Priority

The `severity` label sets it: `critical` P1, `error` P2, `warning` P3, `info` P4. Without the label, P3.

## Playbooks and graphs

The alert screen shows the playbook and the graphs in front. Send them as annotations of the alert rule:
`runbook_url` for the playbook and `dashboard_url` for the graph. Grafana panel and dashboard links are read on
their own. In the generic webhook, send them inside `annotations`.
