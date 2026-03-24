# Sprint 001: Project Skeleton

## Overview

Bootstrap the Pici repository from zero to a buildable, runnable skeleton. After this sprint, `make build` produces a single `pici` binary that parses subcommands, serves an embedded "Hello Pici" web page via the `annotate` command, and stubs out the remaining commands. No feature logic is implemented — the goal is to lock in directory layout, build toolchain, embed pipeline, and release config so that all future sprints build on a stable foundation.

This sprint also establishes project conventions (`CLAUDE.md`), the JSON Schema for `.pici.json` files, and CI/CD workflows for both pull requests and tagged releases.

## Use Cases

1. **Build and run:** `make build && ./pici --help` shows the four subcommands with descriptions.
2. **Subcommand stubs:** `pici validate`, `pici cat`, `pici upgrade` each print "not yet implemented" to stderr and exit 1.
3. **Serve embedded app:** `pici annotate` starts a local HTTP server on `localhost:8080` serving an embedded "Hello Pici" placeholder page — proving the embed pipeline end-to-end.
4. **Frontend dev loop:** `cd web && npm run dev` starts Vite's dev server with HMR for future frontend work.
5. **Release dry-run:** `goreleaser check` validates the release config.
6. **Schema reference:** AI agents and editors can read `pici.schema.json` for autocomplete and format understanding.

## Architecture

### Technology Choices

| Decision | Choice | Rationale |
|---|---|---|
| CLI framework | **Cobra** | Standard for Go CLIs. Auto-generated help, shell completions, flag parsing. The four subcommands map directly to Cobra commands. |
| Frontend framework | **Preact** | ~3 KB gzipped, React-compatible API. The annotation UI has enough interactive state to justify a framework over vanilla JS. |
| Frontend build tool | **Vite** | Fast HMR dev server, esbuild under the hood, first-class Preact support via `@preact/preset-vite`. |
| Frontend language | **TypeScript** | Catches coordinate math bugs at compile time. Minimal overhead with Vite's native TS support. |
| CSS approach | **Plain CSS** | No Tailwind, no CSS-in-JS. A small embedded app doesn't need a CSS framework. |
| Package manager | **npm** | Ships with Node.js — zero extra installation. For ~5 frontend deps, simplicity wins. |
| Go version | **1.22+** | Forward-looking baseline. Enhanced `net/http` routing patterns, `slices`/`maps` stdlib packages. |
| Release tooling | **GoReleaser** | Proven for cross-platform Go binaries. Config-as-code, GitHub Releases integration, checksums. |
| Build orchestration | **Makefile** | Orchestrates the two-step build (frontend then Go). `make build` is the single canonical command. |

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
      root.go                   # Root command, global flags (--version)
      annotate.go               # Starts HTTP server with embedded frontend
      validate.go               # Stub: "not yet implemented"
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

  .github/
    workflows/
      ci.yml                    # PR-level: build, test, vet, goreleaser check
      release.yml               # Tag-triggered: GoReleaser publish
```

### Embed Strategy

Go's `//go:embed` directive can only reference files in the same directory or subdirectories. The cleanest pattern:

- `web/embed.go` declares `//go:embed dist/*` and exports an `embed.FS` variable.
- `internal/server/server.go` imports `github.com/calebmchenry/pici/web` to access the embedded filesystem.
- Uses `io/fs.Sub` to strip the `dist/` prefix when serving.

This keeps embedding self-contained in the `web` package.

### Fresh Clone Bootstrap

Since `web/dist/` is gitignored, `go build` will fail on a fresh clone without the frontend build. Mitigation:

- A `web/dist/.gitkeep` file is committed so the directory exists.
- A minimal `web/dist/index.html` placeholder is committed (just "run make build").
- `make build` is documented as the canonical build command in CLAUDE.md and README.
- CI always runs `make build`, never bare `go build`.

### Build Flow

```
make build
  └─ npm run --prefix web build       # Vite builds web/src → web/dist
  └─ go build -ldflags "..." ./cmd/pici  # Go compiles + embeds web/dist
```

## Implementation

### Phase 1: Repository Init (~10%)

**Files:**
- `.gitignore` — Go binaries, `web/node_modules/`, `web/dist/` (except .gitkeep), `.DS_Store`
- `go.mod` — `module github.com/calebmchenry/pici`, Go 1.22
- `CLAUDE.md` — Build commands, test commands, project conventions

**Tasks:**
- [ ] `git init`
- [ ] Create `.gitignore`
- [ ] `go mod init github.com/calebmchenry/pici`
- [ ] Create `CLAUDE.md` with build/test/lint commands and conventions

### Phase 2: Frontend Scaffold (~20%)

**Files:**
- `web/package.json` — Preact, Vite, TypeScript dependencies
- `web/vite.config.ts` — `build.outDir: "dist"`, `build.emptyOutDir: true`, `base: "./"` (relative paths for embedded serving)
- `web/tsconfig.json` — Preact JSX config
- `web/index.html` — Vite entrypoint
- `web/src/main.tsx` — Preact mount point
- `web/src/app.tsx` — "Hello Pici" placeholder component
- `web/src/style.css` — Dark background, centered text, minimal shell
- `web/dist/.gitkeep` — Ensures directory exists on clone

**Tasks:**
- [ ] Create `web/package.json` with dependencies
- [ ] Create Vite, TypeScript, and Preact config files
- [ ] Create placeholder Preact app (dark theme, "Hello Pici")
- [ ] Run `npm install` to generate `package-lock.json`
- [ ] Run `npm run build` to verify `web/dist/` output
- [ ] Commit a minimal `web/dist/index.html` placeholder for fresh clones

### Phase 3: Go CLI Scaffold (~25%)

**Files:**
- `internal/version/version.go` — Exports `Version`, `Commit`, `Date` (set via `-ldflags`, default `"dev"`)
- `internal/cli/root.go` — Cobra root command with `--version` flag, `Use: "pici"`
- `internal/cli/annotate.go` — Subcommand with `--port` and `--out` flags, optional `[file|dir]` arg, starts HTTP server
- `internal/cli/validate.go` — Requires `<file>` arg, prints stub message, exits 1
- `internal/cli/cat.go` — Requires `<file>` arg, prints stub message, exits 1
- `internal/cli/upgrade.go` — No args, prints stub message, exits 1
- `cmd/pici/main.go` — Calls `cli.Execute()`

**Tasks:**
- [ ] `go get github.com/spf13/cobra`
- [ ] Create version package with ldflags vars
- [ ] Create root command with `--version`
- [ ] Create `annotate` subcommand with `--port`, `--out` flags and optional positional arg (defaults to `.`)
- [ ] Create `validate`, `cat`, `upgrade` stubs (print "not yet implemented" to stderr, exit 1)
- [ ] Create `cmd/pici/main.go` entrypoint

### Phase 4: Embed + Server (~15%)

**Files:**
- `web/embed.go` — `//go:embed dist/*` exporting `DistFS embed.FS`
- `internal/server/server.go` — `func Start(port int) error` serves `web.DistFS` via `http.FileServer`, binds to `localhost` only

**Tasks:**
- [ ] Create `web/embed.go` with embed directive
- [ ] Create `internal/server/server.go` with localhost-only HTTP file server
- [ ] Wire server into `annotate` command (start server, print URL, block until interrupted)

### Phase 5: Schema + Build + Release Config (~20%)

**Files:**
- `pici.schema.json` — Full JSON Schema matching `@SEED.md` spec
- `Makefile` — Targets: `build`, `dev`, `test`, `lint`, `clean`
- `.goreleaser.yaml` — Darwin/Linux/Windows on amd64/arm64, ldflags, before hooks for `npm run build`, checksums
- `.github/workflows/ci.yml` — On PR: `make build`, `go test`, `go vet`, `goreleaser check`
- `.github/workflows/release.yml` — On tag push: GoReleaser publish

**Tasks:**
- [ ] Create `pici.schema.json` with full schema (image, width, height, annotations array with id/x/y/comment, $schema field)
- [ ] Create `Makefile` with build/dev/test/lint/clean targets
- [ ] Create `.goreleaser.yaml` with cross-platform config and npm build hook
- [ ] Create `.github/workflows/ci.yml` for PR validation
- [ ] Create `.github/workflows/release.yml` for tag-triggered releases

### Phase 6: Tests + Verification (~10%)

**Files:**
- `internal/cli/cli_test.go` — Tests subcommand registration, argument parsing, stub behavior
- `internal/server/server_test.go` — Tests embedded file server serves index page

**Tasks:**
- [ ] Create CLI tests: root help output lists all subcommands, each subcommand parses its flags, stubs exit non-zero
- [ ] Create server test: starts server, fetches index, asserts 200 response
- [ ] Verify: `make build`, `go test ./...`, `go vet ./...`, `goreleaser check`

## Files Summary

| File | Action | Purpose |
|------|--------|---------|
| `.gitignore` | Create | Ignore binaries, node_modules, dist (except .gitkeep), OS files |
| `CLAUDE.md` | Create | Project conventions and build instructions |
| `Makefile` | Create | Build orchestration (frontend + Go) |
| `.goreleaser.yaml` | Create | Cross-platform release config |
| `go.mod` / `go.sum` | Create | Go module definition and dependency lock |
| `pici.schema.json` | Create | JSON Schema for `.pici.json` format |
| `cmd/pici/main.go` | Create | CLI entrypoint |
| `internal/cli/root.go` | Create | Cobra root command + `--version` flag |
| `internal/cli/annotate.go` | Create | Annotate command — starts embedded web server |
| `internal/cli/validate.go` | Create | Validate subcommand stub |
| `internal/cli/cat.go` | Create | Cat subcommand stub |
| `internal/cli/upgrade.go` | Create | Upgrade subcommand stub |
| `internal/cli/cli_test.go` | Create | CLI smoke tests |
| `internal/version/version.go` | Create | Build-time version variables |
| `internal/server/server.go` | Create | HTTP server serving embedded frontend |
| `internal/server/server_test.go` | Create | Server smoke test |
| `web/embed.go` | Create | Go embed directive for dist/ |
| `web/package.json` | Create | Frontend dependencies |
| `web/package-lock.json` | Create | Dependency lock file |
| `web/vite.config.ts` | Create | Vite build config |
| `web/tsconfig.json` | Create | TypeScript config for Preact |
| `web/index.html` | Create | Vite HTML entrypoint |
| `web/src/main.tsx` | Create | Preact mount point |
| `web/src/app.tsx` | Create | Placeholder "Hello Pici" component |
| `web/src/style.css` | Create | Minimal dark-theme base styles |
| `web/dist/.gitkeep` | Create | Ensures dist/ exists on fresh clone |
| `.github/workflows/ci.yml` | Create | PR-level CI (build, test, vet, goreleaser check) |
| `.github/workflows/release.yml` | Create | Tag-triggered GoReleaser release |

## Definition of Done

- [ ] `make build` succeeds end-to-end (frontend build + Go build) and produces a `pici` binary
- [ ] `go build ./...` succeeds (all packages compile)
- [ ] `./pici --help` displays all four subcommands (`annotate`, `validate`, `cat`, `upgrade`) with descriptions
- [ ] `./pici --version` prints a version string
- [ ] `pici validate <file>`, `pici cat <file>`, `pici upgrade` each print "not yet implemented" to stderr and exit 1
- [ ] `pici annotate` starts a local HTTP server on localhost and serves the embedded "Hello Pici" page
- [ ] `pici annotate --port 9090` respects the port flag
- [ ] `pici annotate` with no args defaults to current directory (argument parsed, even if unused)
- [ ] `cd web && npm install && npm run build` produces static files in `web/dist/`
- [ ] `cd web && npm run dev` starts a Vite dev server
- [ ] The compiled `pici` binary serves the embedded placeholder page (not just npm dev server)
- [ ] `goreleaser check` passes
- [ ] `go test ./...` passes
- [ ] `go vet ./...` reports no issues
- [ ] `pici.schema.json` exists and is valid JSON Schema
- [ ] `.github/workflows/ci.yml` and `release.yml` exist with correct triggers
- [ ] `CLAUDE.md` exists with build, test, and lint commands
- [ ] No CGO dependencies — binary is statically linked

## Risks & Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| `go build` fails on fresh clone (no `web/dist/`) | High | Medium | Commit `.gitkeep` + minimal placeholder in dist/. Document `make build` as canonical. CI uses `make build`. |
| Stale embedded assets (developer forgets frontend rebuild) | Medium | Medium | Makefile always rebuilds frontend. CI runs `make build` from clean state. |
| CGO dependency breaks cross-compilation | Low | High | Cobra and stdlib are pure Go. Vet new deps for CGO. Document constraint in CLAUDE.md. |
| Makefile not available on Windows | Medium | Low | Document WSL or `mingw32-make` alternative. Consider `go:generate` as future fallback. |
| Port 8080 already in use when running `annotate` | Medium | Low | `--port` flag provides escape hatch. Print clear error message on bind failure. |
| npm lockfile inconsistency across Node versions | Low | Low | Pin Node version range in `package.json` engines field. CI uses `npm ci` for reproducible installs. |

## Security Considerations

- Embedded HTTP server binds to `localhost` (127.0.0.1) only — no external network exposure
- `upgrade` command remains a pure stub — no remote download or binary replacement without a trust model
- No shell execution based on CLI arguments — path handling is internal and inert
- Embedded assets served as static files only — no server-side template rendering or dynamic execution
- Avoid CGO dependencies for static linking and clean cross-compilation
- Go and npm dependencies pinned to exact versions in lock files
- Release artifacts include checksums from day one

## Dependencies

- **Go 1.22+** — enhanced routing, modern stdlib
- **Node.js 18+** — for npm and Vite (LTS)
- **npm** — ships with Node.js
- **GoReleaser** — for release config validation and publishing
- **GNU Make** — build orchestration (macOS/Linux default; Windows via WSL)
- **`github.com/spf13/cobra`** — CLI framework

**Explicitly not added:**
- No CSS framework
- No SPA router
- No global state library
- No browser automation
- No upgrade/download library

## Out of Scope

The following are explicitly deferred to future sprints:

- Image discovery or directory walking
- Annotation data models or persistence
- Autosave / debounce logic
- JSON schema validation logic (schema file exists but `validate` is a stub)
- Browser auto-open behavior
- Actual upgrade/download logic
- Thumbnail generation
- Zoom, pan, markers, comments, or keyboard shortcuts
- `cat` output formatting
- Directory tree sidebar

## Open Questions

1. **LICENSE file:** Should MIT license be included? GoReleaser archives typically bundle it. Low effort, but not addressed in seed.
2. **README scope:** Should a README with usage instructions be included in this sprint, or is CLAUDE.md sufficient until the tool has real features?
3. **CI Node version matrix:** Should CI test against multiple Node versions, or just pin to LTS?
4. **Release signing:** macOS notarization and code signing are future concerns — when should they be addressed?
