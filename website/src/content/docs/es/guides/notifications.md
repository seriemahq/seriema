---
title: Cómo se avisa a cada persona
description: "Contactos, reglas y respuestas."
sidebar:
  order: 4
---

Cada persona decide cómo recibir avisos, en su **Perfil**.

![Perfil con contactos y reglas](../../../../assets/screens/es/profile.png)

1. Añade un contacto: correo, Telegram, Slack o un móvil para SMS y llamadas (con Twilio).
2. Escribe el código recibido para verificarlo.
3. Crea reglas, como «Telegram al instante, llamada a los 5 minutos».

Sin reglas, las alertas van al correo de la cuenta.

## Enlaces, botones y respuestas

- Cada mensaje lleva un enlace que reconoce o cierra sin iniciar sesión, durante 24 horas. No lo reenvíes.
- **Botones en Slack y Telegram:** actívalos en el proveedor. No hace falta dirección pública.
- **SMS:** responde con el número del mensaje seguido de `a` (reconocer) o `c` (cerrar). `STOP` detiene los envíos y
  `START` los reanuda.
- **Llamada:** pulsa `4` para reconocer, `6` para cerrar, `9` para no recibir más llamadas en ese número.

El botón solo funciona para quien verificó esa cuenta y puede actuar sobre la alerta.
