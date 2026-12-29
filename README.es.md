<img src="website/src/assets/logo.svg" width="96" alt="">

# Seriema

[English](README.md) · [Português](README.pt-BR.md)

Plataforma de guardias de código abierto: equipos, turnos, escalado y alertas, configurados desde la interfaz web.

## Inicio rápido

Instálalo en un servidor con [Docker Compose](deploy/compose/docker-compose.yml) o en Kubernetes con el [chart de Helm](charts/seriema/README.md).

Para ejecutar desde el código:

```bash
docker compose up -d --build
```

Abre http://localhost:8080 y crea el primer administrador antes de exponer el servidor en la red.

## Estado

Primera versión, 0.1.0. Equipos, turnos, escalado, alertas de Alertmanager, Grafana y webhook genérico, heartbeats, avisos por correo, chat, SMS y llamada, inicio de sesión con OpenID Connect o GitHub e informes. **Todavía no hay notificaciones push ni recepción de alertas por correo.** El proyecto no ha pasado por una revisión de seguridad independiente.

Documentación: [https://seriemahq.github.io/seriema](https://seriemahq.github.io/seriema/es/), con el código en [website/](website/). Cambios: [CHANGELOG.md](CHANGELOG.md). Para contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Licencia

[Apache-2.0](LICENSE)
