# Testing & CI

## 1. Local Verification

Run from the repository root:

```bash
make vet       # go vet ./...
make test      # go test -v ./...
make build     # go build -o bin/fulgur .
make pr-check  # vet + test + build
```

## 2. CI Workflows (`.github/workflows/`)

- **`ci.yaml`**: runs on every PR and push to `main`. Blocks committed `.env` files, runs `go vet ./...`, `go test -v ./...`, `go build`, and validates Writerside XML configs and `ds.tree` coverage.
- **`build-docs.yaml`**: compiles `spec/docs/Writerside/ds` with `JetBrains/writerside-github-action@v4`, checks links/health with `writerside-checker-action@v1`, and deploys to GitHub Pages.

## 3. Writing Tests

- Place unit tests next to the package (`*_test.go`).
- Use `t.TempDir()` for filesystem checks and scaffolds so tests stay isolated and deterministic.
- Verify MCP protocol behavior (`initialize`, ignored notifications, `tools/list`, `tools/call`) directly against `Server.ServeStdio`.
