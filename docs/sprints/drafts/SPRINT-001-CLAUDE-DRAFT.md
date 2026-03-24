# Sprint 001 Draft: Project Skeleton

## Overview

Bootstrap the Pici repository from zero to a buildable, runnable skeleton. After this sprint, `go build` produces a single `pici` binary that parses subcommands and serves an embedded "Hello Pici" web page. No feature logic is implemented — every subcommand prints a stub message and exits. The goal is to lock in directory layout, build toolchain, and release config so that all future sprints build on a stable foundation.

## Use Cases

- **Build and run:** `go build ./cmd/pici && ./pici --help` shows the four subcommands with descriptions.
- **Subcommand stubs:** `pici annotate`, `pici validate`, `pici cat`, `pici upgrade` each print "not yet implemented" and exit 1.
- **Serve embedded app:** `pici annotate` (once implemented) will serve the web app; for now a minimal HTTP handler confirms the embed pipeline works by serving a placeholder page on `localhost:8080`.
- **Frontend dev loop:** `cd web && npm run dev` starts Vite's dev server with HMR for future frontend work.
- **Release dry-run:** `goreleaser check` validates the release config.

## Architecture

### Technology Choices

| Decision | Choice | Rationale |
|---|---|---|
| CLI framework | **Cobra** | Standard for Go CLIs. Auto-generated help, shell completions, and flag parsing. The four subcommands map directly to Cobra commands. |
| Frontend framework | **Preact** | ~3 KB gzipped, React-compatible API. The annotation UI (markers, cards, zoom/pan) has enough interactive state to justify a framework over vanilla JS. |
| Frontend build tool | **Vite** | Fast HMR dev server, uses esbuild under the hood, first-class Preact support via `@preact/preset-vite`. Build output is a static directory that Go embeds. |
| Frontend language | **TypeScript** | Catches coordinate math bugs at compile time. Minimal overhead with Vite's native TS support. |
| CSS approach | **Plain CSS** (single `style.css`) | No Tailwind, no CSS-in-JS. A small embedded app doesn't need a CSS framework. Keep the bundle tiny. |
| Package manager | **npm** | Ships with Node.js — zero extra installation. For a project with ~5 frontend deps, pnpm's disk savings are irrelevant. Fewer tools = fewer things to break. |
| Go version | **1.22+** | Required for enhanced `net/http` routing patterns (`GET /path`), plus `slices`/`maps` stdlib packages. |
| Release tooling | **GoReleaser** | Proven for cross-platform Go binaries. Config-as-code, GitHub Releases integration, checksums. |
| Build orchestration | **Makefile** | Orchestrates the two-step build (frontend then Go). `make build` is the single command that produces the final binary. Simple, universal, no extra tooling. |

### Directory Layout

```
pici/
  @SEED.md                      # Product spec (existing)
  CLAUDE.md                     # Project conventions for AI-assisted dev
  Makefile                      # Build orchestration
  .goreleaser.yaml              # Release config
  .gitignore
  go.mod
  go.sum
  pici.schema.json              # JSON Schema for .pici.json files

  cmd/
    pici/
      main.go                   # Entrypoint: wires Cobra root command

  internal/
    cli/
      root.go                   # Root command, global flags (--version, --verbose)
      annotate.go               # Stub: "not yet implemented"
      validate.go               # Stub
      cat.go                    # Stub
      upgrade.go                # Stub
    server/
      server.go                 # HTTP server: serves embedded frontend
    version/
      version.go                # Build-time version vars (set by ldflags)

  web/
    embed.go                    # //go:embed dist — exposes embed.FS for Go
    package.json
    package-lock.json
    vite.config.ts
    tsconfig.json
    index.html                  # Vite entrypoint
    src/
      main.tsx                  # Preact mount point
      app.tsx                   # Placeholder "Hello Pici" component
      style.css                 # Minimal dark-theme base styles
    dist/                       # Build output (gitignored, embedded by Go)
```

### Key Architectural Decision: Embed Location

Go's `//go:embed` directive can only reference files in the same directory or subdirectories of the source file. This means the embed directive **must** live in or above the `web/dist/` directory. The cleanest pattern:

- `web/embed.go` declares `//go:embed dist/*` and exports an `embed.FS` variable.
- `internal/server/server.go` imports `pici/web` to access the embedded filesystem.
- No hacks with root-level embed files or path gymnastics.

This keeps embedding self-contained in the `web` package — the only package that knows about the frontend build output.

### Build Flow

```
make build
  └─ npm run --prefix web build    # Vite builds web/src → web/dist
  └─ go build -ldflags "..." ./cmd/pici   # Go compiles + embeds web/dist
```

The Makefile ensures the frontend is always built before the Go binary. `go build` alone will work if `web/dist/` already exists (e.g., from a previous `npm run build`), but `make build` is the canonical command.

## Implementation

### Phase 1: Repository Init

1. `git init`, create `.gitignore` (Go binaries, `web/node_modules/`, `web/dist/`, `.DS_Store`, `*.exe`).
2. `go mod init github.com/calebmchenry/pici` (placeholder module path — update when repo is created).
3. Create `CLAUDE.md` with build commands, test commands, and project conventions.

### Phase 2: Frontend Scaffold

1. Create `web/package.json` with Preact, Vite, and TypeScript dependencies.
2. Create `web/vite.config.ts` — set `build.outDir` to `dist`, `build.emptyOutDir` to `true`, `base` to `./` (relative paths for embedded serving).
3. Create `web/index.html` as Vite entrypoint.
4. Create `web/src/main.tsx` (mounts Preact), `web/src/app.tsx` ("Hello Pici" placeholder), `web/src/style.css` (dark background, centered text).
5. Create `web/tsconfig.json` with Preact JSX config.
6. Run `npm install` to generate `package-lock.json`.
7. Run `npm run build` to produce `web/dist/`.

### Phase 3: Go CLI Scaffold

1. `go get github.com/spf13/cobra` — add Cobra dependency.
2. Create `internal/version/version.go` — exports `Version`, `Commit`, `Date` variables (set via `-ldflags` at build time, default to `"dev"`).
3. Create `internal/cli/root.go` — Cobra root command with `--version` flag, short description, and `Use: "pici"`.
4. Create `internal/cli/annotate.go` — registered as subcommand, accepts optional positional arg and `--port`/`--out` flags, prints stub message.
5. Create `internal/cli/validate.go` — accepts required file arg, prints stub.
6. Create `internal/cli/cat.go` — accepts required file arg, prints stub.
7. Create `internal/cli/upgrade.go` — no args, prints stub.
8. Create `cmd/pici/main.go` — calls `cli.Execute()`.

### Phase 4: Embed + Server

1. Create `web/embed.go` — `//go:embed dist/*` exporting `DistFS embed.FS`.
2. Create `internal/server/server.go` — `func Start(port int) error` that serves `web.DistFS` via `http.FileServer`. Uses `io/fs.Sub` to strip the `dist/` prefix.
3. Wire the server into the `annotate` command stub (start server, open message, block).

### Phase 5: Build + Release Config

1. Create `Makefile` with targets: `build` (frontend + Go), `dev` (Vite dev server), `test` (`go test ./...`), `clean` (remove `web/dist` and binary).
2. Create `.goreleaser.yaml`:
   - Builds for `linux`, `darwin`, `windows` on `amd64` and `arm64`.
   - `ldflags` to inject version, commit, date.
   - `before.hooks` to run `npm run --prefix web build` before Go compilation.
   - Archives with binary + `pici.schema.json` + `LICENSE`.
   - Checksum file, changelog generation.
3. Create `pici.schema.json` — the JSON Schema for `.pici.json` files, matching the spec in `@SEED.md`.

### Phase 6: Smoke Tests

1. Create `internal/cli/cli_test.go` — test that the root command executes without error and each subcommand is registered.
2. Create `internal/server/server_test.go` — test that the server starts and serves the index page.
3. Verify: `go test ./...`, `go build ./cmd/pici`, `goreleaser check`.

## Files Summary

| File | Purpose |
|---|---|
| `.gitignore` | Ignore binaries, node_modules, dist, OS files |
| `CLAUDE.md` | Project conventions and build instructions |
| `Makefile` | Build orchestration (frontend + Go) |
| `.goreleaser.yaml` | Cross-platform release config |
| `go.mod` / `go.sum` | Go module definition and dependency lock |
| `pici.schema.json` | JSON Schema for `.pici.json` format |
| `cmd/pici/main.go` | CLI entrypoint |
| `internal/cli/root.go` | Cobra root command + global flags |
| `internal/cli/annotate.go` | Annotate subcommand stub |
| `internal/cli/validate.go` | Validate subcommand stub |
| `internal/cli/cat.go` | Cat subcommand stub |
| `internal/cli/upgrade.go` | Upgrade subcommand stub |
| `internal/cli/cli_test.go` | CLI smoke tests |
| `internal/version/version.go` | Build-time version variables |
| `internal/server/server.go` | HTTP server serving embedded frontend |
| `internal/server/server_test.go` | Server smoke test |
| `web/embed.go` | Go embed directive for dist/ |
| `web/package.json` | Frontend dependencies |
| `web/vite.config.ts` | Vite build config (outDir, base path) |
| `web/tsconfig.json` | TypeScript config for Preact |
| `web/index.html` | Vite HTML entrypoint |
| `web/src/main.tsx` | Preact mount point |
| `web/src/app.tsx` | Placeholder "Hello Pici" component |
| `web/src/style.css` | Minimal dark-theme base styles |

## Definition of Done

- [ ] `git log` shows an initial commit with all scaffolding files.
- [ ] `make build` succeeds end-to-end (frontend build + Go build) and produces a `pici` binary.
- [ ] `./pici --help` displays all four subcommands (`annotate`, `validate`, `cat`, `upgrade`) with descriptions.
- [ ] Each subcommand prints "not yet implemented" and exits with a non-zero code.
- [ ] `./pici --version` prints a version string.
- [ ] `cd web && npm install && npm run build` produces static files in `web/dist/`.
- [ ] `cd web && npm run dev` starts a Vite dev server serving the placeholder page.
- [ ] The compiled `pici` binary can serve the embedded placeholder page on a local port.
- [ ] `goreleaser check` passes.
- [ ] `go test ./...` passes.
- [ ] `go vet ./...` reports no issues.

## Risks

- **Embed path gotcha:** `//go:embed` cannot use `..` paths or embed from outside the source file's directory tree. The `web/embed.go` pattern avoids this, but if someone moves files around without understanding the constraint, builds will break silently (embedded FS will be empty or missing files). Mitigate by documenting the constraint in `CLAUDE.md`.
- **Two-step build dependency:** `go build` will succeed even if `web/dist/` is stale or empty (Go embeds whatever is there at compile time). This could produce a binary with a broken or outdated frontend. Mitigate with the Makefile as the canonical build path and a CI step that always runs `make build`.
- **CGO and cross-compilation:** If any Go dependency pulls in CGO, GoReleaser cross-compilation breaks. Cobra and stdlib `net/http` are pure Go, so this is safe today. Watch for future deps.

## Security

- No secrets, credentials, or user data are handled in this sprint.
- The embedded HTTP server binds to `localhost` only — no external network exposure.
- Go dependencies (Cobra) and npm dependencies (Preact, Vite) should be pinned to exact versions in lock files.
- `pici.schema.json` is static and poses no injection risk.

## Dependencies

- **Go 1.22+** — for enhanced `net/http` routing and modern stdlib features.
- **Node.js 18+** — for npm and Vite. LTS version is sufficient.
- **npm** — ships with Node.js, no separate installation.
- **GoReleaser** — needed only for release config validation (`goreleaser check`), not for regular builds.
- **GNU Make** — for build orchestration. Available on macOS and Linux by default; Windows users can use WSL or `mingw32-make`.

## Open Questions

1. **Go module path:** What GitHub org/user will host the repo? The module path (`github.com/???/pici`) should be set correctly from the start since changing it later requires updating every import. Using a placeholder like `github.com/calebmchenry/pici` is fine if the org is known.
2. **CI in scope?** Should a GitHub Actions workflow (build + test on push) be included in this sprint, or deferred? It's low effort and high value, but the intent doc doesn't mention it.
3. **LICENSE file:** Should one be included? GoReleaser archives typically bundle it. MIT is the obvious choice for a dev tool.
4. **JSON Schema completeness:** Should `pici.schema.json` be a full, final schema matching `@SEED.md`, or a minimal placeholder that evolves with the implementation?
5. **`web/dist` in git:** Should a `.gitkeep` be placed in `web/dist/` so that `go build` doesn't fail on a fresh clone without running `npm run build` first? Or should `make build` be the only supported build path?
