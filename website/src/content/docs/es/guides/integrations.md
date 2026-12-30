---
title: Servicios e integraciones
description: "Alertmanager, Grafana y claves."
sidebar:
  order: 7
---

En **Configuración → Integraciones**, crea un servicio y una clave para él. La clave se muestra una sola vez.

![Servicios con sus claves y heartbeats](../../../../assets/screens/es/integrations.png)

## Servicios de todos los equipos

Para lo que todos usan, como una base de datos o la red, elige **Todos los equipos** como equipo del nuevo servicio.

- Sin política de escalado, se avisa una vez y a la vez a todos los que están de guardia en todos los turnos de todos los equipos.
- Para llamar solo a algunas personas, elige una política de cualquier equipo.
- Cualquier persona que pertenezca a un equipo puede reconocer, cerrar, comentar y escalar sus alertas.
- Si se elimina el equipo dueño de la política, el servicio se mantiene y vuelve a llamar a todos los que están de guardia.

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
