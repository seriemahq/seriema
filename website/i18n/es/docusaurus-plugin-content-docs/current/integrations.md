# Proveedores y alertas

:::warning
Seriema recibe las alertas y las muestra. Para avisar a alguien, vincule una [política de escalado](./escalation.md) al servicio.
:::

## Clave de cifrado

Las contraseñas y tokens de los proveedores se guardan cifrados. Genere la clave una vez y consérvela:

```bash
openssl rand -base64 32
```

Defínala como `SERIEMA_SECRET_KEY` (en `.env` si usa Compose). Si se pierde, ingrese los secretos de nuevo.

## Proveedores

Los administradores los configuran en **Configuración > Proveedores** y prueban cada uno con **Enviar prueba**.

| Proveedor | Qué se necesita |
|---|---|
| Slack | Token de bot con `chat:write`; invite al bot al canal |
| Telegram | Token del bot (@BotFather) y el ID del chat |
| SMTP | Servidor, puerto, cifrado, remitente y, si se exige, usuario y contraseña |
| Resend | Una clave de API y un remitente de un dominio verificado en Resend |
| Discord | La URL del webhook del canal (Editar canal > Integraciones > Webhooks) |
| Rocket.Chat | La URL de una integración de webhook entrante |
| Teams | La URL del workflow "Cuando se recibe una solicitud de webhook de Teams" |
| Webhook | Una dirección y una clave de firma. Cada llamada lleva `X-Seriema-Signature: sha256=<HMAC del cuerpo>` |

## Servicios y claves de API

En **Configuración > Integraciones**, cree un servicio de un equipo y luego una clave. La clave se muestra una sola vez.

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

Cree un contact point de tipo **Webhook** con la dirección `https://oncall.example.com/api/ingest/grafana`, esquema `Bearer` en Authorization Header y la clave como credencial.

### Otras herramientas

```bash
curl -X POST https://oncall.example.com/api/ingest/generic \
  -H 'Authorization: Bearer srm_...' \
  -d '{"status":"firing","dedupKey":"disk-db01","title":"Disk full","priority":2}'
```

Envíe `"status":"resolved"` con el mismo `dedupKey` para cerrar la alerta.

## Prioridad

La etiqueta `severity` la define: `critical` P1, `error` P2, `warning` P3, `info` P4. Sin la etiqueta, P3.

## Playbooks y gráficos

La pantalla de la alerta muestra el playbook y los gráficos en primer plano. Envíelos como anotaciones de la
regla: `runbook_url` para el playbook y `dashboard_url` para el gráfico. Los enlaces de panel y dashboard de
Grafana se leen solos. En el webhook genérico, envíelos dentro de `annotations`.
