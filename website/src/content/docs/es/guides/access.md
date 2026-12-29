---
title: Acceso
description: "Inicio de sesión único y sesiones."
sidebar:
  order: 9
---

## Entrar con otro servicio

En **Configuración → Acceso**, activa **OpenID Connect** (Okta, Keycloak, Google, Microsoft y otros) o **GitHub**.

![Ajustes de acceso](../../../../assets/screens/es/access.png)

1. Define la dirección pública en **Configuración → General**.
2. En el proveedor, crea una aplicación y registra la dirección de retorno que muestra la pantalla.
3. Pega el client ID y el secret y guarda.

Las personas se reconocen por el correo verificado en el proveedor. Solo se crean cuentas nuevas si activas esa
opción; en GitHub además exige una lista de usuarios u organizaciones.

Con un proveedor activo se puede desactivar el acceso con contraseña. Para reactivarlo desde el servidor:

```bash
docker compose exec seriema /seriema password-login on
```

## Sesiones

Cada persona ve sus sesiones en el **Perfil** y cierra las que no reconozca. Detrás de un proxy inverso, la
dirección mostrada es la del proxy.
