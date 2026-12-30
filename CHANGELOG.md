# Changelog

## 0.2.0 — 2026-12-30

- A service can belong to all teams: by default everyone on call is notified, or a policy of any team is used.

## 0.1.0 — 2026-12-29

First release.

- People, teams and roles; interface and documentation in Portuguese, Spanish and English.
- Schedules with rotations (hourly, daily, weekly, monthly), restrictions, overrides and temporary schedules;
  iCal feeds per person and per schedule; on-call notices and Slack user group.
- Escalation policies aimed at people, schedules, single rotations and channels.
- Alerts from Alertmanager, Grafana, a generic webhook, heartbeats or by hand; acknowledge, close, escalate, comment,
  bulk actions, maintenance windows and automatic cleanup.
- Notifications by e-mail (SMTP, Resend), Slack, Telegram, Discord, Rocket.Chat, Teams, webhook, SMS and phone call
  (Twilio).
- Labels, favorites, search and configuration notices.
- Sign-in with a password, OpenID Connect or GitHub; active sessions; command line for accounts.
- Message log, alert metrics, CSV export and Prometheus metrics for the server.
- Docker Compose files (with optional HTTPS) and a Helm chart; multi-architecture image and chart published by
  GitHub Actions; `healthcheck` command; the server waits for the database on start.
- Documentation site in the three languages, published to GitHub Pages.
