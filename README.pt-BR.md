# Seriema

[English](README.md) · [Español](README.es.md)

Plataforma de plantão open source: times, escalas, escalonamento e alertas, configurados pela interface web.

## Início rápido

```bash
docker compose up -d --build
```

Abra http://localhost:8080 e crie o primeiro administrador antes de expor o servidor na rede.

## Situação

Em desenvolvimento inicial. Já funcionam: pessoas, times, escalas com rodízios e trocas, a tela de plantão, calendários iCal pessoais, recebimento de alertas do Alertmanager e do Grafana, políticas de escalonamento e avisos pelos providers configurados. **Ainda não há ligação, SMS nem notificação push, então um alerta de madrugada pode não acordar ninguém.**

Documentação: [primeiros passos](website/i18n/pt-BR/docusaurus-plugin-content-docs/current/getting-started.md). Para contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

[Apache-2.0](LICENSE)
