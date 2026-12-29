# Seriema

[Português](README.pt-BR.md) · [Español](README.es.md)

Open source on-call platform: teams, schedules, escalation and alerts, configured in the web interface.

## Quick start

```bash
docker compose up -d --build
```

Open http://localhost:8080 and create the first administrator before exposing the server to a network.

## Status

First release, 0.1.0. Teams, schedules, escalation, alerts from Alertmanager, Grafana and a generic webhook,
heartbeats, notifications by e-mail, chat, SMS and phone call, sign-in with OpenID Connect or GitHub, and reports.
**There are no push notifications, and no alert intake by e-mail yet.** It has not had an independent security review.

Documentation: [getting started](website/docs/getting-started.md), [access and administration](website/docs/access.md).
Changes: [CHANGELOG.md](CHANGELOG.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache-2.0](LICENSE)
