# Adding a language

English is the source. To add a language such as French (`fr`):

1. Copy `web/src/locales/en.json` to `fr.json` and translate the values. Keep the keys.
2. Copy `internal/i18n/locales/en.json` to `fr.json` and translate the values.
3. Copy the pages in `website/docs/` to `website/i18n/fr/docusaurus-plugin-content-docs/current/` and translate them.
4. Add `fr` to `locales` in `website/docusaurus.config.ts`.

The interface lists the new language by itself. Check your work:

```bash
cd web && yarn test
```

```bash
go test ./internal/i18n/
```

```bash
cd website && node check-i18n.mjs
```
