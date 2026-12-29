# Seriema documentation site

A static site made with [Astro Starlight](https://starlight.astro.build), in English, Spanish and Brazilian Portuguese.

```bash
yarn install
```

```bash
yarn dev
```

Pages live in `src/content/docs/<lang>/`, with the same file names in `en`, `es` and `pt-br`; `yarn check-translations`
fails when one is missing. Screenshots are in `src/assets/screens/<lang>/`.

[`docs.yml`](../.github/workflows/docs.yml) publishes the site to GitHub Pages when something in `website/` changes on
`main`. Turn it on once: **Settings → Pages → Source: GitHub Actions**.
