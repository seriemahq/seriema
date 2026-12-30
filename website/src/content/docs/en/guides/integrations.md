---
title: Services and integrations
description: "Alertmanager, Grafana and keys."
sidebar:
  order: 7
---

In **Settings → Integrations**, create a service and a key for it. The key is shown only once.

![Services with their keys and heartbeats](../../../../assets/screens/en/integrations.png)

## Services of all teams

For what everyone depends on, such as a database or the network, choose **All teams** as the team of the new service.

- Without an escalation policy, everyone on call in every schedule of every team is notified once, at the same time.
- To call only some people, choose a policy of any team.
- Anyone who belongs to a team can acknowledge, close, comment on and escalate its alerts.
- If the team that owns the policy is deleted, the service stays and goes back to calling everyone on call.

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
