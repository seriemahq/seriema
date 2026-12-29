---
title: Linha de comando
description: "Comandos do programa do servidor."
sidebar:
  order: 3
---

O programa do servidor também tem comandos para quem tem acesso à máquina.

| Comando | O que faz |
|---|---|
| `serve` | Roda o servidor (padrão) |
| `version` | Mostra a versão |
| `healthcheck` | Termina com sucesso quando o servidor local responde |
| `add-user --name N --email E [--admin]` | Cria uma conta |
| `set-password --email E` | Troca uma senha e encerra as sessões da pessoa |
| `password-login on` | Religa o formulário de senha |

A senha é lida da entrada padrão, ou de `SERIEMA_PASSWORD`. Ela aparece enquanto você digita.

Com Compose:

```bash
docker compose exec -it seriema /seriema add-user --name "Ana Souza" --email ana@example.com --admin
```

No Kubernetes:

```bash
kubectl -n seriema exec -it deploy/seriema -- /seriema set-password --email ana@example.com
```
