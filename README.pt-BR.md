<img src="website/src/assets/logo.svg" width="96" alt="">

# Seriema

[English](README.md) · [Español](README.es.md)

Plataforma de plantão open source: times, escalas, escalonamento e alertas, configurados pela interface web.

## Início rápido

Instale em um servidor com [Docker Compose](deploy/compose/docker-compose.yml) ou no Kubernetes com o [chart Helm](charts/seriema/README.md).

Para rodar a partir do código:

```bash
docker compose up -d --build
```

Abra http://localhost:8080 e crie o primeiro administrador antes de expor o servidor na rede.

## Situação

Primeira release, 0.1.0. Times, escalas, escalonamento, alertas do Alertmanager, Grafana e webhook genérico, heartbeats, avisos por e-mail, chat, SMS e ligação, login com OpenID Connect ou GitHub e relatórios. **Ainda não há notificação push nem recebimento de alerta por e-mail.** O projeto não passou por uma revisão de segurança independente.

Documentação: [https://seriemahq.github.io/seriema](https://seriemahq.github.io/seriema/pt-br/), com o código em [website/](website/). Mudanças: [CHANGELOG.md](CHANGELOG.md). Para contribuir: [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

[Apache-2.0](LICENSE)
