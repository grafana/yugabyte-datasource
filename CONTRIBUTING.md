# Contributing to the Yugabyte data source

Thank you for contributing to the Yugabyte data source plugin for Grafana.

## Prerequisites

- Go (see `go.mod`)
- Mage
- Node.js and npm (see `package.json`)

## Development

### Frontend

```bash
npm install
npm run dev
npm run build
npm run test:ci
npm run typecheck
npm run lint
npm run spellcheck
```

### Backend

```bash
mage -v
go test ./...
```

## Datasource configuration schema

The plugin's declarative datasource configuration schema lives in `pkg/schema/dsconfig.json` and is validated and compiled into SDK artifacts using [`github.com/grafana/dsconfig/schema`](https://github.com/grafana/dsconfig/tree/main/schema).

Whenever you add, rename, or remove settings in `pkg/settings.go`, `pkg/driver.go`, or `src/components/ConfigEditor.tsx`:

1. Update `pkg/schema/dsconfig.json` (and `yugabyteJSONData` / `SecureKeys` / `SettingsExamples` in `pkg/schema/dsconfig_test.go` as needed).
2. Regenerate the derived artifacts (`schema.gen.json`, `settings.gen.json`, and `settings.examples.gen.json`):

   ```bash
   go generate ./pkg/schema/...
   ```

3. Run the schema conformance tests to verify the schema and generated artifacts are valid and in sync:

   ```bash
   go test -v ./pkg/schema/...
   ```

The webpack build (`npm run build`) automatically packages `dsconfig.json` and the generated `v0alpha1` schema artifacts into `dist/schema/`.
