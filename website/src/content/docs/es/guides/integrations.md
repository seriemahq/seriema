---
title: Servicios e integraciones
description: "Alertmanager, Grafana y claves."
sidebar:
  order: 7
---

En **Configuración → Integraciones**, crea un servicio y una clave para él. La clave se muestra una sola vez.

![Servicios con sus claves y heartbeats](../../../../assets/screens/es/integrations.png)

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

Crea un contact point de tipo **Webhook** con la dirección `https://oncall.example.com/api/ingest/grafana`, esquema
`Bearer` en Authorization Header y la clave como credencial.

## Otras herramientas

Consulta la [referencia de la API](/es/reference/api/).
