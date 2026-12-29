---
title: Turnos
description: "Rotaciones, cambios, calendarios y avisos."
sidebar:
  order: 2
---

Un turno dice quién está de guardia y cuándo. Se crea en **Equipos → tu equipo → Turnos**.

![Vista semanal con rotación diaria](../../../../assets/screens/es/schedule.png)

## Capas y rotaciones

Una **capa** rota a las personas en orden: cada N horas, a diario, semanal o mensualmente. Las capas se suman, así
que dos capas son dos personas de guardia. Las **franjas horarias** limitan una capa a días y horas. Los relevos
siguen la zona horaria del turno, incluido el horario de verano.

## Cambios y turnos temporales

Un **cambio** permite cubrir, sumar o retirar a alguien durante un periodo. Un **turno temporal** sustituye las
rotaciones de un periodo por guardias explícitas, para un festivo o un evento.

## Quién está de guardia

La pantalla **Guardia** muestra todos los turnos: filtra por equipo o nombre, oculta, pliega y reordena.

![La pantalla de guardia](../../../../assets/screens/es/on-call.png)

## Calendario

**Suscribirse**, en un turno, da una dirección para Google Calendar, Outlook o cualquier app que lea iCal, con
recordatorio y, si quieres, los turnos de todos. El perfil tiene además un enlace solo con tus guardias. Quien tenga
un enlace puede leerlo; revócalo cuando quieras.

## Avisos

La pestaña **Avisos** anuncia quién está de guardia en cada relevo o a una hora fija, y puede mantener un grupo de
usuarios de Slack igual a quien esté de guardia. El bot de Slack necesita el permiso `usergroups:write`.

![Pestaña de avisos de un turno](../../../../assets/screens/es/notices.png)
