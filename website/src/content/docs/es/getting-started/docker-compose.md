---
title: Instalar con Docker Compose
description: "Ejecuta Seriema en un servidor."
sidebar:
  order: 2
---

## Requisitos

Un servidor Linux (o cualquier máquina) con Docker y el plugin Compose. La imagen se publica para `amd64` y `arm64`.

## Instalar desde la imagen publicada

Descarga los archivos de la [última release](https://github.com/seriemahq/seriema/releases/latest) en un directorio
vacío:

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/docker-compose.yml
```

```bash
curl -fsSL https://github.com/seriemahq/seriema/releases/latest/download/env.example -o .env
```

Edita `.env` y completa los dos valores obligatorios:

```bash
openssl rand -hex 24
```

Ese es `POSTGRES_PASSWORD`. Y la clave que cifra los secretos de los proveedores:

```bash
openssl rand -base64 32
```

Esa es `SERIEMA_SECRET_KEY`. Luego arráncalo:

```bash
docker compose up -d
```

Abre http://localhost:8080 y [crea el primer administrador](/es/getting-started/first-steps/).

:::caution
Mientras no exista el primer administrador, cualquiera que alcance el servidor puede crearlo. Por eso el archivo
Compose solo escucha en `127.0.0.1`.
:::

## HTTPS

Los botones de chat no lo necesitan, pero las llamadas, las respuestas por SMS, el acceso con otro servicio y los
enlaces de los mensajes requieren una dirección pública. Apunta un dominio al servidor, abre los puertos 80 y 443,
descarga los dos archivos extra y define `SERIEMA_DOMAIN` y `SERIEMA_SECURE_COOKIES=true` en `.env`:

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/docker-compose.tls.yml
```

```bash
curl -fsSLO https://github.com/seriemahq/seriema/releases/latest/download/Caddyfile
```

```bash
docker compose -f docker-compose.yml -f docker-compose.tls.yml up -d
```

Caddy obtiene y renueva el certificado. Si ya tienes un proxy inverso, no uses estos archivos y reenvía a
`127.0.0.1:8080`.

## Compilar desde el código

```bash
git clone https://github.com/seriemahq/seriema.git
```

```bash
cd seriema && docker compose up -d --build
```
