# Como adicionar um idioma

O inglês é a fonte. Para adicionar um idioma como o francês (`fr`):

1. Copie `web/src/locales/en.json` para `fr.json` e traduza os valores. Mantenha as chaves.
2. Copie `internal/i18n/locales/en.json` para `fr.json` e traduza os valores.
3. Copie as páginas de `website/docs/` para `website/i18n/fr/docusaurus-plugin-content-docs/current/` e traduza.
4. Adicione `fr` em `locales` no arquivo `website/docusaurus.config.ts`.

A interface passa a listar o idioma sozinha. Confira o resultado:

```bash
cd web && yarn test
```

```bash
go test ./internal/i18n/
```

```bash
cd website && node check-i18n.mjs
```
