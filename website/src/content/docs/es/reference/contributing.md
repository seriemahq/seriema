---
title: Traducir y publicar
description: "Añadir un idioma, publicar una versión."
sidebar:
  order: 5
---

## Añadir un idioma

El inglés es el origen. Para el francés (`fr`):

1. Copia `web/src/locales/en.json` a `fr.json` y traduce los valores, sin tocar las claves.
2. Haz lo mismo con `internal/i18n/locales/en.json`.
3. Copia `website/src/content/docs/en/` a `fr/`, tradúcelo y añade `fr` a `locales` en `website/astro.config.mjs`.

## Publicar una versión

```bash
git tag v0.2.0 && git push origin v0.2.0
```

Si no se inicia ninguna ejecución, abre **Actions → Release → Run workflow** e indica la tag.

GitHub Actions ejecuta las pruebas, publica la imagen para `amd64` y `arm64` en `ghcr.io`, envía el chart de Helm a
`oci://ghcr.io/<propietario>/charts` y crea la release con los archivos Compose. Tras la primera publicación, haz
públicos los dos paquetes en sus ajustes de GitHub.

Esta documentación se publica cuando cambia algo en `website/` en `main`. Actívalo una vez en **Settings → Pages →
Source: GitHub Actions**.

Consulta [CONTRIBUTING.md](https://github.com/seriemahq/seriema/blob/main/CONTRIBUTING.md) para ejecutar el proyecto
en local.
