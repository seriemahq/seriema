---
title: Proveedores
description: "Los canales por los que salen los mensajes."
sidebar:
  order: 6
---

Los administradores los configuran en **Configuración → Proveedores** y comprueban cada uno con **Enviar prueba**.
Los secretos se guardan cifrados con `SERIEMA_SECRET_KEY`.

![Tarjetas de los proveedores](../../../../assets/screens/es/providers.png)

| Proveedor | Qué hace falta |
|---|---|
| SMTP | Servidor, puerto, cifrado, remitente y, si se exige, usuario y contraseña |
| Resend | Clave de API y remitente de un dominio verificado |
| Slack | Token de bot con `chat:write`; invita al bot al canal |
| Telegram | Token del bot (@BotFather) y el ID del chat |
| Discord | URL del webhook del canal |
| Rocket.Chat | URL de una integración de webhook entrante |
| Teams | URL del flujo «Cuando se recibe una solicitud de webhook de Teams» |
| Webhook | Dirección y clave de firma; las llamadas llevan `X-Seriema-Signature: sha256=<HMAC del cuerpo>` |
| Twilio | Account SID, Auth Token y un número. Cobra por SMS y llamadas |

Para los botones de Slack, activa Socket Mode e Interactivity y crea un token de app con `connections:write`. Para
responder por SMS, apunta el webhook de mensaje entrante del número a `https://tu-direccion/api/twilio/sms`.
