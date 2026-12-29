---
title: Configuração
description: "Variáveis de ambiente."
sidebar:
  order: 1
---

| Variável | Padrão | Significado |
|---|---|---|
| `SERIEMA_DATABASE_URL` | | Conexão com o Postgres. Obrigatória. Postgres 18 |
| `SERIEMA_SECRET_KEY` | | 32 bytes em base64. Cifra os segredos dos providers e assina os links das mensagens |
| `SERIEMA_ADDR` | `:8080` | Endereço de escuta |
| `SERIEMA_SECURE_COOKIES` | `true` | `false` só em HTTP puro |
| `SERIEMA_DEFAULT_LANGUAGE` | `en` | `en`, `pt-BR` ou `es` |
| `SERIEMA_METRICS_ADDR` | vazio | Endereço do `/metrics`; vazio desliga |

Só os arquivos Compose leem: `POSTGRES_PASSWORD`, `SERIEMA_IMAGE`, `SERIEMA_BIND`, `SERIEMA_PORT` e
`SERIEMA_DOMAIN`.

Todo o resto é configurado pela interface web.
