# Acceso y administración

## Entrar con otro servicio

En Configuración, Acceso, active **OpenID Connect** (Okta, Keycloak, Google, Microsoft y otros) o **GitHub**.

1. Defina la dirección pública en Configuración, General.
2. En el proveedor, cree una aplicación y registre la dirección de retorno que muestra la pantalla.
3. Pegue el client ID y el secret y guarde. Hace falta `SERIEMA_SECRET_KEY`.

Las personas se reconocen por el correo verificado en el proveedor. Solo se crean cuentas nuevas si activa esa opción;
en GitHub además exige una lista de usuarios u organizaciones.

Con un proveedor activo, se puede desactivar el inicio de sesión con contraseña. Para reactivarlo desde el servidor:

```bash
docker compose exec seriema /seriema password-login on
```

## Línea de comandos

```bash
docker compose exec -it seriema /seriema add-user --name "Ana Souza" --email ana@example.com --admin
```

```bash
docker compose exec -it seriema /seriema set-password --email ana@example.com
```

La contraseña se lee de la entrada estándar y se ve mientras la escribe.

## Sesiones, mensajes e informes

Cada persona ve y cierra sus sesiones en su perfil. Los administradores ven cada mensaje enviado, y por qué falló uno,
en Configuración, Mensajes. La vista general muestra el tiempo hasta reconocer, el tiempo hasta cerrar y las
escaladas, y exporta las alertas en CSV.
