# Contributing to Seriema

## Requirements

Go 1.26, Node.js 22 or later, yarn (not npm) and Docker with Compose.

## Run locally

```bash
docker compose -f docker-compose.dev.yml up -d --wait
```

```bash
SERIEMA_DATABASE_URL='postgres://seriema:seriema@localhost:5433/seriema?sslmode=disable' SERIEMA_SECURE_COOKIES=false go run ./cmd/seriema
```

```bash
cd web && yarn && yarn dev
```

## Test

Go tests use the development database.

```bash
go test ./...
```

```bash
cd web && yarn test && yarn build
```

The end-to-end test needs an empty installation. **This deletes the data of the local Compose stack.**

```bash
docker compose down -v && docker compose up -d --build --wait
```

```bash
cd web && yarn playwright install chromium && yarn playwright test
```

The documentation site:

```bash
cd website && yarn && yarn check-translations && yarn build
```

## Publish a version

Set the same version in `charts/seriema/Chart.yaml`, `deploy/compose/docker-compose.yml` and the documentation,
update the changelog and push a tag:

```bash
git tag v0.2.0 && git push origin v0.2.0
```

If no run starts, open **Actions → Release → Run workflow** and give the tag.

## Rules

- No hard-coded user-visible strings. Every key exists in `en`, `pt-BR` and `es`.
- Documentation changes are made in the three languages.
- Code, comments and commit messages are in English.
