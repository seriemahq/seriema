---
title: Command line
description: "Commands of the server program."
sidebar:
  order: 3
---

The server program also has commands for whoever has access to the machine.

| Command | What it does |
|---|---|
| `serve` | Runs the server (the default) |
| `version` | Prints the version |
| `healthcheck` | Succeeds when the local server answers |
| `add-user --name N --email E [--admin]` | Creates an account |
| `set-password --email E` | Replaces a password and ends that person's sessions |
| `password-login on` | Turns the password form back on |

The password is read from standard input, or from `SERIEMA_PASSWORD`. It shows as you type.

With Compose:

```bash
docker compose exec -it seriema /seriema add-user --name "Ana Souza" --email ana@example.com --admin
```

On Kubernetes:

```bash
kubectl -n seriema exec -it deploy/seriema -- /seriema set-password --email ana@example.com
```
