# Sprint 001: Project Skeleton

## Overview
This sprint covers the initial scaffolding and project skeleton for Pici, a CLI tool and embedded web app for annotating images with JSON metadata. The goal is to establish the architectural foundation, build tooling, and directory structure. No actual feature implementation is included in this sprint. The focus is strictly on setting up the Go CLI framework, the frontend web app build pipeline, and the release configuration.

## Use Cases
- Developer can build the CLI and see a list of available subcommands (`annotate`, `validate`, `cat`, `upgrade`).
- Each subcommand executes without error, displaying a placeholder message.
- Developer can build the frontend web app, resulting in static assets ready for Go `embed`.
- CI/CD can validate the GoReleaser configuration for cross-platform builds.
- Tests can run successfully, even if they are currently just placeholders.

## Architecture

We will adopt the following opinionated technology choices:

- **CLI Framework:** **Cobra** (`github.com/spf13/cobra`). It provides a robust, scalable structure for subcommands, flag parsing, and help text generation, making it the industry standard for Go CLIs.
- **Frontend Stack:** **Preact** with **Vite** and **TypeScript**. Preact is extremely lightweight and fast, fitting the requirement for a small, embedded web app perfectly. Vite offers a rapid development experience and simple build configuration for generating static assets.
- **Package Manager:** **pnpm** for fast, space-efficient frontend dependency management.
- **Directory Layout:**
  - `cmd/pici/`: Contains the main application entry point.
  - `internal/cli/`: Contains Cobra command definitions.
  - `internal/server/`: Contains the `net/http` server and Go `embed` configuration.
  - `web/`: Contains the Preact frontend codebase.
  - `web/dist/`: The output directory for Vite builds, to be embedded by Go.
- **Embedding:** Go's `embed` package will read files from `web/dist/` and serve them via `net/http` during local annotation.
- **Releases:** **GoReleaser** will handle building cross-platform binaries triggered by GitHub tags.

## Implementation Steps

1. **Initialize Project:**
   - Initialize git repository and set up `.gitignore` for Go and Node.js.
   - Run `go mod init github.com/username/pici` (or appropriate module path).
2. **Directory Scaffolding:**
   - Create `cmd/pici/`, `internal/cli/`, and `internal/server/` directories.
3. **Scaffold CLI:**
   - Set up the Cobra root command in `internal/cli/root.go`.
   - Add subcommands: `annotate`, `validate`, `cat`, `upgrade`, hooking them to print placeholder text.
   - Create `cmd/pici/main.go` to execute the root command.
4. **Scaffold Frontend:**
   - Initialize the web app in `web/` using `pnpm create vite . --template preact-ts`.
   - Update `vite.config.ts` to build output to `web/dist/`.
5. **Configure Embedding & Server:**
   - Create `internal/server/server.go` with an `//go:embed all:../../web/dist` directive.
   - Set up a basic `http.FileServer` to serve the embedded assets.
6. **GoReleaser Setup:**
   - Create a basic `.goreleaser.yaml` to configure cross-platform builds.
7. **Developer Ergonomics:**
   - Add a `Makefile` with targets like `make build`, `make web`, `make run`, and `make test`.
8. **Initial Tests:**
   - Add a basic placeholder unit test in Go to verify the test infrastructure is working.

## Files Summary
- `go.mod`, `go.sum`: Go module definitions.
- `cmd/pici/main.go`: Application entry point.
- `internal/cli/root.go`: Cobra root command definition.
- `internal/cli/annotate.go`: Stub for the annotate command.
- `internal/cli/validate.go`: Stub for the validate command.
- `internal/cli/cat.go`: Stub for the cat command.
- `internal/cli/upgrade.go`: Stub for the upgrade command.
- `internal/server/server.go`: HTTP server and Go `embed` filesystem setup.
- `web/package.json`, `web/vite.config.ts`: Frontend build configuration.
- `web/src/*`: Scaffolded Preact application.
- `.goreleaser.yaml`: GoReleaser configuration.
- `Makefile`: Developer command aliases.
- `.gitignore`: Ignored files for Go, Node, and OS-specific artifacts.

## Definition of Done
- `go build ./...` successfully compiles the `pici` binary.
- Running `pici` or `pici --help` displays help text with all planned subcommands.
- Executing any subcommand prints a placeholder message and exits with code 0.
- `pnpm run build` within the `web/` directory successfully builds static assets to `web/dist/`.
- Running the `annotate` subcommand starts a local server that serves the Preact placeholder app.
- `goreleaser check` completes without errors, validating the release config.
- `go test ./...` executes and passes.
- The project is a valid Git repository with a complete `.gitignore`.

## Risks
- **Pathing for Embed:** Misconfiguration of the `//go:embed` path relative to the `web/dist` directory might cause build failures or missing assets at runtime.
- **GoReleaser Targets:** Ensuring the correct OS and architecture pairs are targeted in `.goreleaser.yaml` without overcomplicating the build matrix.

## Security
- Avoid CGO dependencies to ensure binaries remain statically linked and easily distributable.
- The default HTTP server should bind to `localhost` (127.0.0.1) to prevent exposing the local filesystem or annotation server to the network unless specifically overridden.

## Dependencies
- Go 1.21+
- Node.js (v18+) & pnpm
- `github.com/spf13/cobra`
- Vite & Preact (npm ecosystem)
- GoReleaser (for validation)

## Open Questions
- Will the `upgrade` command fetch from GitHub Releases, or should we anticipate a custom distribution server?
- Do we want to include a basic GitHub Actions workflow for CI in this sprint, or defer it to when tests have real coverage?
- Should the JSON Schema (`pici.schema.json`) be scaffolded in this sprint or deferred until Sprint 002?
