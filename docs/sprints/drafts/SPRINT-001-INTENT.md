# Sprint 001 Intent: Project Skeleton

## Seed

Skeleton of the tool: basic web app config (no actual features) and CLI skeleton with no actual implementation.

## Context

- **Greenfield project** — only `@SEED.md` exists, no code, no git repo initialized
- **Pici** is a Go CLI + embedded web app for annotating images with JSON metadata for AI agent consumption
- Technology stack: Go CLI, `embed` package for bundling frontend, `net/http` server, Preact or vanilla JS frontend, GoReleaser for cross-platform releases
- Sprint scope is deliberately narrow: project scaffolding, CLI argument parsing stubs, web app build tooling — no feature implementation
- No existing conventions — this sprint establishes them

## Recent Sprint Context

No prior sprints. This is the first sprint for a new project.

## Relevant Codebase Areas

- `@SEED.md` — the only existing file, contains the full product spec
- Everything else will be created in this sprint

## Constraints

- Go for the CLI, with `embed` for bundling the frontend into a single binary
- Frontend should use a lightweight framework (Preact preferred per seed) or vanilla JS
- The web app must be embeddable — build output goes to a directory that Go's `embed` can reference
- GoReleaser for cross-platform binary builds, triggered by version tags
- No actual feature implementation — this sprint is strictly scaffolding

## Success Criteria

1. `go build ./...` succeeds and produces a `pici` binary
2. Running `pici` shows help text with the subcommands (`annotate`, `validate`, `cat`, `upgrade`)
3. Each subcommand is registered and prints a placeholder message (e.g., "not yet implemented")
4. The web app build toolchain (npm/pnpm install + build) produces output that Go can embed
5. The local dev server can serve the embedded web app (even if it's just a blank page or "Hello Pici")
6. GoReleaser config exists and can be validated with `goreleaser check`
7. `go test ./...` passes (even if tests are minimal/empty)
8. Project has a sensible directory structure that scales for the full product

## Verification Strategy

- **Build verification**: `go build ./...` exits 0
- **CLI smoke test**: `pici --help` shows subcommands; each subcommand runs without panic
- **Web app build**: `npm run build` (or equivalent) produces files in the embed directory
- **GoReleaser**: `goreleaser check` passes
- **Tests**: `go test ./...` passes

## Uncertainty Assessment

- Correctness uncertainty: **Low** — this is scaffolding, not logic
- Scope uncertainty: **Low** — "skeleton with no implementation" is well-bounded
- Architecture uncertainty: **Medium** — directory structure, build tooling choices, and how Go embeds the frontend need deliberate decisions that will persist through the project

## Open Questions

1. Should the frontend use Preact, vanilla JS, or another lightweight option? What build tool (Vite, esbuild, etc.)?
2. What Go CLI framework — cobra, urfave/cli, or stdlib `flag`?
3. What directory layout? Monorepo with `cmd/`, `internal/`, `web/` or something flatter?
4. Should we initialize git and set up `.gitignore` as part of this sprint?
5. Should `CLAUDE.md` / project conventions be established in this sprint?
6. Package manager for frontend — npm, pnpm, or yarn?
