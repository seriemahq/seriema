# Seriema

[Português](README.pt-BR.md) · [Español](README.es.md)

Open source on-call platform: teams, schedules, escalation and alerts, configured in the web interface.

## Quick start

```bash
docker compose up -d --build
```

Open http://localhost:8080 and create the first administrator before exposing the server to a network.

## Status

Early development. People, teams, schedules with rotations and overrides, the on-call view personal iCal feeds, provider settings and alert intake from Alertmanager and Grafana work today. **It does not notify anyone yet.** The first alerting releases will have no phone calls, SMS or push notifications, so an alert at night may not wake anyone.

Documentation: [getting started](website/docs/getting-started.md). Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache-2.0](LICENSE)
