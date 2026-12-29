# Cómo añadir un idioma

El inglés es la fuente. Para añadir un idioma como el francés (`fr`):

1. Copia `web/src/locales/en.json` a `fr.json` y traduce los valores. Mantén las claves.
2. Copia `internal/i18n/locales/en.json` a `fr.json` y traduce los valores.
3. Copia las páginas de `website/docs/` a `website/i18n/fr/docusaurus-plugin-content-docs/current/` y tradúcelas.
4. Añade `fr` en `locales` en `website/docusaurus.config.ts`.

La interfaz muestra el idioma nuevo sin más cambios. Comprueba el resultado:

```bash
cd web && yarn test
```

```bash
go test ./internal/i18n/
```

```bash
cd website && node check-i18n.mjs
```
