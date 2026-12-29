---
title: Qué es Seriema
description: "Las piezas y cómo encajan."
sidebar:
  order: 1
---

Seriema es una plataforma de guardias de código abierto, alternativa a Opsgenie y GoAlert. Se ejecuta como un solo
programa con una base Postgres y se configura en la interfaz web, en español, inglés o portugués.

![Resumen con cifras de alertas, quién está de guardia y lo que falta configurar](../../../../assets/screens/es/overview.png)

## Cómo encajan las piezas

| Pieza | Qué es |
|---|---|
| **Persona** | Quien puede entrar y recibir avisos |
| **Equipo** | Un grupo de personas, con sus responsables |
| **Turno** | Quién está de guardia y cuándo, hecho de capas que rotan |
| **Política de escalamiento** | Los pasos de a quién llamar y cuánto esperar |
| **Servicio** | Algo que genera alertas, de un equipo |
| **Alerta** | Un problema que necesita a alguien, hasta reconocerse o cerrarse |

Una alerta llega a un **servicio**. La **política** del servicio llama, paso a paso, a quien está de guardia en un
**turno**, a personas concretas o a un canal. Cada **persona** recibe el aviso por los contactos y reglas que eligió.

## Roles

- **Administrador:** gestiona personas, equipos, servicios, proveedores y ajustes.
- **Responsable de equipo:** gestiona los miembros, turnos y políticas de su equipo.
- **Miembro:** ve turnos y alertas y actúa sobre las de su equipo o las que le llamaron.

## Lo que aún no hace

No hay notificaciones push ni recepción de alertas por correo. El proyecto no ha tenido una revisión de seguridad
independiente.
