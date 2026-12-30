---
title: Translating and publishing
description: "Add a language, publish a version."
sidebar:
  order: 5
---

## Add a language

English is the source. For French (`fr`):

1. Copy `web/src/locales/en.json` to `fr.json` and translate the values, keeping the keys.
2. Do the same with `internal/i18n/locales/en.json`.
3. Copy `website/src/content/docs/en/` to `fr/`, translate it and add `fr` to `locales` in `website/astro.config.mjs`.

## Publish a version

```bash
git tag v0.2.0 && git push origin v0.2.0
```

If no run starts, open **Actions → Release → Run workflow** and give the tag.

GitHub Actions runs the tests, publishes the image for `amd64` and `arm64` to `ghcr.io`, pushes the Helm chart to
`oci://ghcr.io/<owner>/charts` and creates the release with the Compose files. After the first publication, make the
two packages public in their settings on GitHub.

This documentation is published when `website/` changes on `main`. Turn it on once under **Settings → Pages →
Source: GitHub Actions**.

See [CONTRIBUTING.md](https://github.com/seriemahq/seriema/blob/main/CONTRIBUTING.md) to run the project locally.
