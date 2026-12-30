<img src="website/src/assets/logo.svg" width="96" alt="">

# Seriema

[Português](README.pt-BR.md) · [Español](README.es.md)

Open source on-call platform: teams, schedules, escalation and alerts, configured in the web interface.

## Quick start

Install on a server with [Docker Compose](deploy/compose/docker-compose.yml) or on Kubernetes with the [Helm chart](charts/seriema/README.md).

To run from the source:

```bash
docker compose up -d --build
```

Open http://localhost:8080 and create the first administrator before exposing the server to a network.

## Status

Current release, 0.2.0. Teams, schedules, escalation, alerts from Alertmanager, Grafana and a generic webhook,
heartbeats, notifications by e-mail, chat, SMS and phone call, sign-in with OpenID Connect or GitHub, and reports.
**There are no push notifications, and no alert intake by e-mail yet.** It has not had an independent security review.

Documentation: [https://seriemahq.github.io/seriema](https://seriemahq.github.io/seriema/en/), with its source in [website/](website/).
Changes: [CHANGELOG.md](CHANGELOG.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache-2.0](LICENSE)
