# Seriema

[English](README.md) · [Español](README.es.md)

Plataforma de plantão open source: times, escalas, escalonamento e alertas, configurados pela interface web.

## Início rápido

```bash
docker compose up -d --build
```

Abra http://localhost:8080 e crie o primeiro administrador antes de expor o servidor na rede.

## Situação

Primeira release, 0.1.0. Times, escalas, escalonamento, alertas do Alertmanager, Grafana e webhook genérico, heartbeats, avisos por e-mail, chat, SMS e ligação, login com OpenID Connect ou GitHub e relatórios. **Ainda não há notificação push nem recebimento de alerta por e-mail.** O projeto não passou por uma revisão de segurança independente.

Documentação: [primeiros passos](website/i18n/pt-BR/docusaurus-plugin-content-docs/current/getting-started.md), [acesso e administração](website/i18n/pt-BR/docusaurus-plugin-content-docs/current/access.md). Mudanças: [CHANGELOG.md](CHANGELOG.md). Para contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

[Apache-2.0](LICENSE)
