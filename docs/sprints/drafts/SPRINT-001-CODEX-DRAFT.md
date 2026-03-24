# Sprint 001 Draft: Project Skeleton

## Overview

Sprint 001 establishes the repository shape and build pipeline for `pici` without attempting real annotation behavior. The outcome of this sprint is a boring but durable foundation: a Go CLI with registered subcommands and flag parsing, a lightweight web workspace that can compile into embeddable static assets, and release scaffolding that can produce cross-platform binaries from version tags.

This sprint is intentionally strict about scope. It does not implement image loading, annotation editing, JSON schema validation, plain-text rendering, or binary self-update behavior. It only proves that the project can compile, that the command surface is real, and that the web app and release pipeline have a place to live.

The technical choices in this draft are opinionated:

- Use `spf13/cobra` for the CLI. The project is command-oriented, and good help text, subcommand wiring, and future shell completion are worth the dependency.
- Use `Preact` with `TypeScript` and `Vite` for the frontend. It stays small, matches the seed direction, and gives a fast static build without inventing custom tooling.
- Use a top-level `web/` source workspace, but build into `internal/webui/static/` so Go can embed the final assets cleanly.
- Keep all application code under `cmd/` and `internal/`. This is an app, not a library, so there is no need for `pkg/`.
- Add `GoReleaser` and a tag-triggered GitHub Actions workflow now, even though releases remain skeletal.

## Use Cases

1. A developer clones the repo and immediately understands where CLI code, web code, and release config belong.
2. A developer runs `pici --help` and sees the final intended command surface: `annotate`, `validate`, `cat`, and `upgrade`.
3. A developer runs any subcommand with valid arguments and gets a consistent placeholder response rather than a panic, missing command, or ad hoc parser behavior.
4. A frontend change can be built into static assets that the Go binary is prepared to embed.
5. A maintainer can validate release configuration with `goreleaser check` and rely on a tag-based release workflow skeleton instead of inventing packaging later.
6. Future feature work can land into a stable directory layout without redoing the bootstrap choices in sprint 2.

## Architecture

The repository should be split into three clear layers.

- CLI entrypoint: `cmd/pici/main.go` owns process startup and exit handling.
- CLI command tree: `internal/cli/` owns Cobra commands, flag definitions, argument validation, and stub execution paths.
- Web embedding: `internal/webui/` owns the embedded static filesystem and a minimal HTTP handler package for future `annotate` integration.

The frontend source should live in `web/` as an isolated workspace:

- `web/src/` contains the Preact application shell.
- `web/index.html`, `web/vite.config.ts`, `web/tsconfig.json`, and `web/package.json` define the build.
- Vite outputs compiled assets into `internal/webui/static/`.

That output path is deliberate. Go's `embed` patterns must be relative to the package directory and cannot reach upward with `..`, so the embeddable assets need to end up under the Go package that serves them. Building from `web/` into `internal/webui/static/` preserves a clean source layout without fighting `embed`.

For this sprint, the generated static assets should be committed. That keeps `go build ./...` working on a fresh clone without forcing every contributor or CI job to run Node first. The cost is some generated files in git, but for a tiny embedded UI skeleton that tradeoff is acceptable.

The command behavior should also be explicit:

- `annotate` accepts zero or one path argument, plus `--out` and `--port`, normalizes defaults, and returns a structured "not implemented" result.
- `validate` accepts exactly one file path and returns a structured "not implemented" result.
- `cat` accepts exactly one file path and returns a structured "not implemented" result.
- `upgrade` accepts no arguments and returns a structured "not implemented" result.

All stubbed commands should share a single sentinel error or exit path so the CLI does not fragment into command-specific placeholder behavior.

## Implementation

1. Initialize the Go module and create `cmd/pici/main.go` with a single root execution path that converts command errors into stable exit codes.
2. Add Cobra-based commands under `internal/cli/`:
   - `root.go` for the root command and global metadata.
   - `annotate.go`, `validate.go`, `cat.go`, and `upgrade.go` for subcommands.
   - `errors.go` for shared placeholder errors and exit code mapping.
3. Define final flag and argument signatures now, even though the bodies are stubs:
   - `annotate [file|dir]`
   - `annotate --out <dir>`
   - `annotate --port <n>`
   - `validate <file>`
   - `cat <file>`
   - `upgrade`
4. Add `internal/webui/` with:
   - `embed.go` for `go:embed` wiring.
   - `handler.go` for a minimal static file handler.
   - `static/` for compiled frontend assets.
5. Create the frontend workspace in `web/` using `Preact`, `TypeScript`, and `Vite`:
   - A single placeholder page is enough.
   - No router, component library, CSS framework, or state library should be introduced in this sprint.
   - Styling should nod to the seed's dark, image-first UI direction, but only at the level of a minimal shell.
6. Configure Vite to emit into `../internal/webui/static/` and document that this directory is generated from the `web/` workspace.
7. Add release scaffolding:
   - `.goreleaser.yaml` for Darwin, Linux, and Windows builds.
   - A checksum artifact.
   - A GitHub Actions workflow triggered by version tags that runs GoReleaser.
8. Add minimal tests:
   - CLI tests that assert subcommands are registered and argument validation is enforced.
   - A web handler test that confirms the embedded index responds successfully.
9. Add repository hygiene files needed for the scaffold to feel real:
   - `.gitignore`
   - `README.md` with local build commands
   - `.github/workflows/release.yml` for tag-triggered releases

The following items are explicitly out of scope:

- Image discovery or directory walking
- Annotation data models
- Autosave or persistence
- JSON schema authoring or validation logic
- Browser auto-open behavior
- Actual upgrade/download logic
- Thumbnail generation
- Zoom, pan, markers, comments, or keyboard shortcuts

## Files Summary

The initial file layout should look like this:

```text
cmd/
  pici/
    main.go

internal/
  cli/
    root.go
    annotate.go
    validate.go
    cat.go
    upgrade.go
    errors.go
  webui/
    embed.go
    handler.go
    static/

web/
  package.json
  tsconfig.json
  vite.config.ts
  index.html
  src/
    main.tsx
    App.tsx
    styles.css

.github/
  workflows/
    release.yml

.goreleaser.yaml
.gitignore
README.md
go.mod
go.sum
```

Purpose by area:

- `cmd/pici/` keeps the binary entrypoint thin.
- `internal/cli/` holds the full command surface and keeps future business logic out of `main.go`.
- `internal/webui/` is the Go-facing boundary for embedded frontend assets.
- `web/` is the frontend source workspace and nothing else.
- `.goreleaser.yaml` and `.github/workflows/release.yml` define the release path from tag to binaries.

## Definition of Done

- `go build ./...` succeeds from the repository root.
- `go test ./...` succeeds from the repository root.
- `pici --help` lists `annotate`, `validate`, `cat`, and `upgrade`.
- `pici annotate . --out ./out --port 4173` parses correctly and exits with the agreed placeholder behavior.
- `pici validate example.pici.json` parses correctly and exits with the agreed placeholder behavior.
- `pici cat example.pici.json` parses correctly and exits with the agreed placeholder behavior.
- `pici upgrade` parses correctly and exits with the agreed placeholder behavior.
- `pnpm --dir web install` and `pnpm --dir web build` succeed.
- The web build emits assets into `internal/webui/static/`.
- The embedded web handler can serve the placeholder frontend in a Go test.
- `goreleaser check` succeeds.
- A tag-triggered GitHub Actions release workflow exists in the repo, even if it is not exercised in this sprint.

## Risks

- Committing generated frontend assets keeps the Go build simple, but it creates a risk that source and built output drift apart if contributors forget to rebuild before merging.
- Cobra is the right ergonomic choice for this command tree, but it is heavier than hand-rolled parsing and slightly raises the dependency surface of an otherwise small tool.
- The directory layout assumes the web app remains an embedded companion to the CLI. If the product later becomes a standalone hosted app, this structure will need revision.
- Placeholder commands can mislead users if their help text is vague. The stub status needs to be obvious in command output and README language.
- Adding GoReleaser now is useful, but release automation can create false confidence if signing, notarization, and upgrade trust are not addressed in later sprints.

## Security

- The scaffolded web handler should be local-only when it is eventually wired into `annotate`; no binding to `0.0.0.0` by default.
- `upgrade` must remain a stub in this sprint. Shipping remote download or replacement logic without a trust model, checksum verification, and signing strategy is not acceptable.
- The sprint should not add shell execution based on CLI arguments. Path handling remains internal and inert.
- Embedded assets should be served as static files only. There is no server-side template rendering, plugin loading, or arbitrary script execution.
- Release artifacts should include checksums from day one, even before stronger signing or notarization is added.

## Dependencies

- Go toolchain for the CLI and embedded server packages
- `github.com/spf13/cobra` for command structure and help output
- Node.js LTS for frontend builds
- `pnpm` as the package manager for the `web/` workspace
- `preact`, `typescript`, and `vite` for the frontend shell
- `goreleaser` for packaging and release metadata
- GitHub Actions for tag-triggered release execution

Non-dependencies, by design:

- No CSS framework
- No SPA router
- No global state library
- No browser automation package
- No upgrade library yet

## Open Questions

1. Should the committed `internal/webui/static/` output remain a temporary bootstrap convenience, or should the project require a frontend build before `go build` once the UI becomes non-trivial?
2. Should the JSON schema file be introduced in Sprint 002 alongside real validation logic, or should a placeholder schema land earlier so the repository shape matches the seed immediately?
3. Do we want release hardening in the next sprint to include code signing and macOS notarization, or is checksum-only delivery sufficient until `upgrade` becomes real?
4. Should the future `annotate` command own browser-launch behavior itself, or should it print a localhost URL and let the user decide how to open it?
