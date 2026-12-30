---
title: Traduzir e publicar
description: "Adicionar um idioma, publicar uma versão."
sidebar:
  order: 5
---

## Adicionar um idioma

O inglês é a origem. Para o francês (`fr`):

1. Copie `web/src/locales/en.json` para `fr.json` e traduza os valores, mantendo as chaves.
2. Faça o mesmo com `internal/i18n/locales/en.json`.
3. Copie `website/src/content/docs/en/` para `fr/`, traduza e adicione `fr` em `locales` no
   `website/astro.config.mjs`.

## Publicar uma versão

```bash
git tag v0.2.0 && git push origin v0.2.0
```

Se nenhuma execução começar, abra **Actions → Release → Run workflow** e informe a tag.

O GitHub Actions roda os testes, publica a imagem para `amd64` e `arm64` no `ghcr.io`, envia o chart Helm para
`oci://ghcr.io/<dono>/charts` e cria a release com os arquivos Compose. Depois da primeira publicação, torne os dois
pacotes públicos nas configurações deles no GitHub.

Esta documentação é publicada quando algo em `website/` muda na `main`. Ligue uma vez em **Settings → Pages →
Source: GitHub Actions**.

Veja o [CONTRIBUTING.md](https://github.com/seriemahq/seriema/blob/main/CONTRIBUTING.md) para rodar o projeto
localmente.
