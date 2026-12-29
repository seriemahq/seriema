---
title: Services and integrations
description: "Alertmanager, Grafana and keys."
sidebar:
  order: 7
---

In **Settings → Integrations**, create a service and a key for it. The key is shown only once.

![Services with their keys and heartbeats](../../../../assets/screens/en/integrations.png)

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

Add a **Webhook** contact point with the address `https://oncall.example.com/api/ingest/grafana`, Authorization
Header scheme `Bearer` and the key as credentials.

## Anything else

See the [API reference](/en/reference/api/).
