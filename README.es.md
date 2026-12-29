# Seriema

[English](README.md) · [Português](README.pt-BR.md)

Plataforma de guardias de código abierto: equipos, turnos, escalado y alertas, configurados desde la interfaz web.

## Inicio rápido

```bash
docker compose up -d --build
```

Abre http://localhost:8080 y crea el primer administrador antes de exponer el servidor en la red.

## Estado

Desarrollo inicial. Personas, equipos, turnos con rotación y cambios puntuales, la vista de guardia el calendario iCal personal, la configuración de proveedores y la recepción de alertas de Alertmanager y Grafana ya funcionan. **Todavía no avisa a nadie.** Las primeras versiones con alertas no tendrán llamadas, SMS ni notificaciones push, así que una alerta de madrugada puede no despertar a nadie.

Documentación: [primeros pasos](website/i18n/es/docusaurus-plugin-content-docs/current/getting-started.md). Para contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Licencia

[Apache-2.0](LICENSE)
