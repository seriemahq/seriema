---
title: Heartbeats y mantenimiento
description: "Vigila tareas y silencia servicios."
sidebar:
  order: 8
---

## Heartbeats

Para una tarea que debe ejecutarse con regularidad, crea un heartbeat en el servicio y llama a su dirección al final
de cada ejecución. Si calla más del límite, se abre una alerta; la siguiente llamada la cierra.

```bash
curl -fsS https://oncall.example.com/api/heartbeat/hb_...
```

En el crontab:

```bash
0 3 * * * /usr/local/bin/backup && curl -fsS https://oncall.example.com/api/heartbeat/hb_...
```

## Modo mantenimiento

Actívalo por 1, 2 o 4 horas en un servicio. Las alertas se siguen registrando, pero no se avisa a nadie hasta que
termine; las que sigan abiertas comienzan el escalamiento desde el primer paso.
