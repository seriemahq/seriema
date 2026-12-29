---
slug: /
---

# Primeiros passos

O Seriema é uma plataforma de plantão open source: times, escalas, escalonamento e alertas, tudo configurado pela interface web.

:::warning Versão inicial
Esta versão gerencia apenas pessoas e times. Os alertas chegam nas próximas versões, e a primeira delas não terá ligação, SMS nem notificação push, então um alerta de madrugada pode não acordar ninguém.
:::

## Como executar

Você precisa do Docker com Compose.

```bash
docker compose up -d --build
```

Abra http://localhost:8080 e crie o primeiro administrador. Até lá, qualquer pessoa que alcance o servidor pode criá-lo, então faça isso antes de expor o Seriema na rede.

## Configuração

| Variável | Significado |
|---|---|
| `SERIEMA_DATABASE_URL` | Conexão com o Postgres (obrigatória) |
| `SERIEMA_ADDR` | Endereço de escuta, `:8080` por padrão |
| `SERIEMA_DEFAULT_LANGUAGE` | Idioma das contas novas quando nenhum é escolhido: `en`, `pt-BR` ou `es` |
| `SERIEMA_SECURE_COOKIES` | Mantenha `true` atrás de HTTPS. O Compose incluído usa `false` para HTTP local |
| `SERIEMA_SECRET_KEY` | Cifra os segredos dos providers: `openssl rand -base64 32` |
| `POSTGRES_PASSWORD` | Senha do banco usada pelo Compose. Troque em produção |
