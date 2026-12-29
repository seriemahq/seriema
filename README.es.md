# Seriema

[English](README.md) · [Português](README.pt-BR.md)

Plataforma de guardias de código abierto: equipos, turnos, escalado y alertas, configurados desde la interfaz web.

## Inicio rápido

```bash
docker compose up -d --build
```

Abre http://localhost:8080 y crea el primer administrador antes de exponer el servidor en la red.

## Estado

Primera versión, 0.1.0. Equipos, turnos, escalado, alertas de Alertmanager, Grafana y webhook genérico, heartbeats, avisos por correo, chat, SMS y llamada, inicio de sesión con OpenID Connect o GitHub e informes. **Todavía no hay notificaciones push ni recepción de alertas por correo.** El proyecto no ha pasado por una revisión de seguridad independiente.

Documentación: [primeros pasos](website/i18n/es/docusaurus-plugin-content-docs/current/getting-started.md), [acceso y administración](website/i18n/es/docusaurus-plugin-content-docs/current/access.md). Cambios: [CHANGELOG.md](CHANGELOG.md). Para contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Licencia

[Apache-2.0](LICENSE)
