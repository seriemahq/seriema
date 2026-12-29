---
title: Escalado y avisos
---

# Escalado y avisos

Una alerta avisa a quien está de guardia y sube de nivel hasta que alguien la reconozca.

:::warning
Todavía no hay llamadas ni SMS. Una alerta de madrugada puede no despertar a nadie.
:::

## Antes de empezar

La **Vista general** muestra quién está de guardia y las cifras de alertas. Quien administra ve ahí también lo que falta configurar.

1. En **Configuración > Providers**, active al menos un proveedor y envíe una prueba. Quien no tiene
   reglas recibe el aviso en el correo de su cuenta, lo que requiere SMTP o Resend.
2. En **Configuración > General**, complete la **URL pública**. Sin ella, los mensajes van sin enlace.

## Crear una política

Abra el equipo y vaya a **Políticas > Nueva política**. Una política es una lista de pasos. Cada paso
indica a quién avisar (un turno, una persona o un canal) y cuántos minutos esperar hasta el siguiente.
La política puede repetirse hasta 9 veces.

Luego, en **Configuración > Integraciones**, elija la política de cada servicio. Un servicio sin política
avisa, una vez, a quien está de guardia en todos los turnos del equipo. Si el equipo no tiene turnos, no
avisa a nadie.

## Cómo se avisa a cada persona

En **Perfil**, agregue contactos (correo, Telegram o Slack), verifique cada uno con el código recibido y
cree reglas como "Telegram de inmediato, correo tras 5 minutos".

## Reconocer, cerrar, escalar

Use el enlace del mensaje o la página de la alerta. Reconocer o cerrar detiene el escalado y cancela lo
que aún no se envió. El enlace vale 24 horas, sin iniciar sesión, así que no lo reenvíe.
**Escalar ahora** adelanta el siguiente paso. **Nueva alerta** abre una a mano, útil para probar una
política.

## Botones en Telegram y Slack

En **Configuración > Providers**, active **Botones de reconocer y cerrar** en Telegram o Slack. El mensaje
cambia cuando la alerta se reconoce o se cierra. No se necesita una URL pública.

- **Slack:** active Socket Mode e Interactivity en la app, cree un token de app con `connections:write` y
  péguelo en el mismo cuadro.
- **Telegram:** el bot no puede tener webhook ni ser leído por otro sistema.

El botón solo funciona para quien registró y verificó esa cuenta en su **Perfil** y es administrador, del
equipo del servicio o recibió el aviso. En Telegram, el ID de su chat privado con el bot es su propio ID.

## Cuando un envío falla

Se reintenta a los 30 segundos, 2, 10 y 30 minutos. La página de la alerta muestra a quién se avisó y qué
falló. `/healthz` falla cuando un mensaje lleva más de 5 minutos esperando.

## SMS y llamadas

Active **Twilio** en Configuración, Providers, con el Account SID, el Auth Token y un número. Después, cada persona
registra su móvil en el Perfil, lo verifica y crea una regla, por ejemplo un SMS al momento y una llamada cinco minutos después.

Con la URL pública indicada en General, se puede responder:

- **SMS:** responda con el número del mensaje seguido de `a` para reconocer o `c` para cerrar. En la consola de
  Twilio, apunte el webhook de mensaje entrante del número a `https://su-direccion/api/twilio/sms`.
- **Llamada:** marque `4` para reconocer, `6` para cerrar o `9` para no recibir más llamadas en ese número.
- `STOP` detiene los SMS y `START` los reactiva.

Sin la URL pública, los mensajes y llamadas salen, pero no se pueden responder. Twilio cobra por ambos.
