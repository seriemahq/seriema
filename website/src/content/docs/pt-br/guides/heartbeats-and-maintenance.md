---
title: Heartbeats e manutenção
description: "Vigie rotinas e silencie serviços."
sidebar:
  order: 8
---

## Heartbeats

Para uma rotina que precisa rodar com frequência, crie um heartbeat no serviço e chame o endereço dele no fim de cada
execução. Se ficar em silêncio além do limite, um alerta abre; a chamada seguinte o fecha.

```bash
curl -fsS https://oncall.example.com/api/heartbeat/hb_...
```

No crontab:

```bash
0 3 * * * /usr/local/bin/backup && curl -fsS https://oncall.example.com/api/heartbeat/hb_...
```

## Modo manutenção

Ligue por 1, 2 ou 4 horas em um serviço. Os alertas continuam sendo registrados, mas ninguém é avisado até terminar;
os que seguirem abertos começam o escalonamento do primeiro passo.
