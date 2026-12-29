---
title: Línea de comandos
description: "Comandos del programa del servidor."
sidebar:
  order: 3
---

El programa del servidor también tiene comandos para quien tiene acceso a la máquina.

| Comando | Qué hace |
|---|---|
| `serve` | Ejecuta el servidor (por defecto) |
| `version` | Muestra la versión |
| `healthcheck` | Termina con éxito cuando el servidor local responde |
| `add-user --name N --email E [--admin]` | Crea una cuenta |
| `set-password --email E` | Cambia una contraseña y cierra las sesiones de la persona |
| `password-login on` | Reactiva el formulario de contraseña |

La contraseña se lee de la entrada estándar, o de `SERIEMA_PASSWORD`. Se ve mientras se escribe.

Con Compose:

```bash
docker compose exec -it seriema /seriema add-user --name "Ana Souza" --email ana@example.com --admin
```

En Kubernetes:

```bash
kubectl -n seriema exec -it deploy/seriema -- /seriema set-password --email ana@example.com
```
