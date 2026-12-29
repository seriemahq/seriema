---
title: Alertas
description: "La lista, la pantalla de la alerta y la limpieza."
sidebar:
  order: 5
---

![Lista de alertas](../../../../assets/screens/es/alerts.png)

Una alerta está **abierta**, **reconocida** o **cerrada**, con prioridad de P1 a P5. Filtra por estado y actúa sobre
varias a la vez.

## La pantalla de la alerta

![Alerta con playbook, gráficos y cronología](../../../../assets/screens/es/alert.png)

Muestra lo que está pendiente, el playbook y los gráficos, los detalles, a quién se avisó y una cronología donde los
implicados pueden comentar.

El playbook y el gráfico llegan como anotaciones de la alerta: `runbook_url` y `dashboard_url`. Los enlaces de panel
y dashboard de Grafana se leen solos. Al abrir una alerta a mano, completa los dos campos.

## Ruido

Marca una alerta como ruido (quizá o sí) para revisar después qué reglas hay que ajustar.

## Limpieza automática

En **Configuración → General**, elige tras cuántos días se cierran las alertas sin actividad y se borran las
cerradas.
