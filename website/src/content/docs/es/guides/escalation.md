---
title: Políticas de escalamiento
description: "A quién se llama, y cuándo."
sidebar:
  order: 3
---

## Crear una política

Abre el equipo y ve a **Políticas → Nueva política**. Una política es una lista de pasos. Cada paso dice a quién
llamar y cuántos minutos esperar hasta el siguiente. Puede repetirse hasta 9 veces.

![Políticas de un equipo](../../../../assets/screens/es/policies.png)

Un paso puede llamar a:

- quien esté de guardia en un **turno**, o en una de sus rotaciones;
- una **persona**;
- un **canal** (Slack, Telegram, Discord, Rocket.Chat, Teams o webhook).

Después elige la política de cada servicio en **Configuración → Integraciones**. Un servicio sin política avisa, una
vez, a quien esté de guardia en todos los turnos del equipo. Un equipo sin turnos no recibe ningún aviso.

## Reconocer, cerrar, escalar

Reconocer o cerrar detiene el escalamiento y cancela lo que no se había enviado. **Escalar ahora** adelanta el
siguiente paso.
