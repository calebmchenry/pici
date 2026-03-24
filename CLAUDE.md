# CLAUDE.md

## Project

- Module path: `github.com/calebmchenry/pici`
- Language/runtime: Go 1.22+, Node.js 18+
- CLI framework: Cobra
- Frontend: Preact + Vite + TypeScript (`npm`, not `pnpm`)

## Canonical Commands

- Build binary (frontend + Go): `make build`
- Frontend dev server: `make dev` or `npm run --prefix web dev`
- Tests: `make test` or `go test ./...`
- Lint: `make lint` or `go vet ./...`
- Release config validation: `goreleaser check`

## Conventions

- Always use `make build` for a complete build; it rebuilds `web/dist` before `go build`.
- Keep embedding isolated to `web/embed.go` using `//go:embed dist/*`.
- Stub commands must print `not yet implemented` to `stderr` and exit with status `1`.
- Embedded HTTP server must bind to localhost only.
- Avoid CGO dependencies (`CGO_ENABLED=0` in builds/releases).
- Use `npm` with committed `package-lock.json` for reproducible frontend installs.
