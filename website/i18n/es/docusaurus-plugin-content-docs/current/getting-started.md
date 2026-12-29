---
slug: /
---

# Primeros pasos

Seriema es una plataforma de guardias de código abierto: equipos, turnos, escalado y alertas, todo configurado desde la interfaz web.

:::warning Versión inicial
Esta versión solo gestiona personas y equipos. Las alertas llegan en próximas versiones, y la primera no tendrá llamadas, SMS ni notificaciones push, así que una alerta de madrugada puede no despertar a nadie.
:::

## Cómo ejecutarlo

Necesitas Docker con Compose.

```bash
docker compose up -d --build
```

Abre http://localhost:8080 y crea el primer administrador. Hasta entonces, cualquiera que llegue al servidor puede crearlo, así que hazlo antes de exponer Seriema en la red.

## Configuración

| Variable | Significado |
|---|---|
| `SERIEMA_DATABASE_URL` | Conexión con Postgres (obligatoria) |
| `SERIEMA_ADDR` | Dirección de escucha, `:8080` por defecto |
| `SERIEMA_DEFAULT_LANGUAGE` | Idioma de las cuentas nuevas cuando no se elige ninguno: `en`, `pt-BR` o `es` |
| `SERIEMA_SECURE_COOKIES` | Mantén `true` detrás de HTTPS. El Compose incluido usa `false` para HTTP local |
| `SERIEMA_SECRET_KEY` | Cifra los secretos de los proveedores: `openssl rand -base64 32` |
| `POSTGRES_PASSWORD` | Contraseña de la base de datos usada por Compose. Cámbiala en producción |
