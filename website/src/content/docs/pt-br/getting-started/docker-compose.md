---
title: Instalar com Docker Compose
description: "Rode o Seriema em um servidor."
sidebar:
  order: 2
---

## Requisitos

Um servidor Linux (ou qualquer máquina) com Docker e o plugin Compose. A imagem é publicada para `amd64` e `arm64`.

## Instalar pela imagem publicada

Baixe os arquivos da [última release](https://github.com/seriemahq/seriema/releases/latest) em um diretório vazio:

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/docker-compose.yml
```

```bash
curl -fsSL https://github.com/seriemahq/seriema/releases/latest/download/env.example -o .env
```

Edite o `.env` e preencha os dois valores obrigatórios:

```bash
openssl rand -hex 24
```

Esse é o `POSTGRES_PASSWORD`. E a chave que cifra os segredos dos providers:

```bash
openssl rand -base64 32
```

Essa é a `SERIEMA_SECRET_KEY`. Depois suba:

```bash
docker compose up -d
```

Abra http://localhost:8080 e [crie o primeiro administrador](/pt-br/getting-started/first-steps/).

:::caution
Enquanto o primeiro administrador não existir, qualquer pessoa que alcance o servidor pode criá-lo. Por isso o
arquivo Compose escuta só em `127.0.0.1`.
:::

## HTTPS

Os botões de chat não precisam, mas ligação, resposta por SMS, login com outro serviço e links nas mensagens exigem
um endereço público. Aponte um domínio para o servidor, abra as portas 80 e 443, baixe os dois arquivos extras e
defina `SERIEMA_DOMAIN` e `SERIEMA_SECURE_COOKIES=true` no `.env`:

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/docker-compose.tls.yml
```

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/Caddyfile
```

```bash
docker compose -f docker-compose.yml -f docker-compose.tls.yml up -d
```

O Caddy obtém e renova o certificado. Se você já tem um proxy reverso, deixe esses arquivos de fora e encaminhe para
`127.0.0.1:8080`.

## Compilar a partir do código

```bash
git clone https://github.com/seriemahq/seriema.git
```

```bash
cd seriema && docker compose up -d --build
```
