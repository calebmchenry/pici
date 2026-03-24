# Sprint 001 Merge Notes

## Draft Strengths

### Claude Draft
- Best embed strategy: `web/embed.go` with `//go:embed dist/*` keeps embedding self-contained
- Most detailed implementation plan with clear phases
- Includes Makefile, pici.schema.json, CLAUDE.md, version ldflags
- Technology rationale table is excellent reference material
- Strong DoD with `go vet` and version flag verification

### Codex Draft
- Best scope discipline: explicit out-of-scope list prevents creep
- Shared sentinel error pattern (`errors.go`) for consistent stub behavior
- Flag signatures defined upfront for all subcommands
- Most thorough risk and security sections (5 risks, 5 security constraints)
- Forward-looking open questions about committed assets and schema timing

### Gemini Draft
- Good instinct for keeping scope lean
- CGO avoidance called out as a security/distribution constraint
- Makefile included for developer ergonomics

## Valid Critiques Accepted

- **Gemini's embed strategy is broken** (all three critiques caught this) — `//go:embed` cannot use `..` paths. Using Claude's `web/embed.go` pattern instead.
- **Stubs should exit non-zero** (Claude critique) — exit 0 for unimplemented commands is misleading in scripts. All stubs exit 1 with message to stderr.
- **`annotate` should be partially functional** (Codex critique, confirmed in interview) — it serves the embedded placeholder page to prove the pipeline end-to-end.
- **Need Makefile** (Claude critique of Codex) — two-step build must be wired into a single command.
- **Need PR-level CI** (Claude critique) — not just release workflow. Confirmed in interview.
- **Don't commit generated assets** (Gemini critique of Codex, confirmed in interview) — use .gitkeep or go:generate instead.
- **npm over pnpm** (Claude critique of Gemini, confirmed in interview) — fewer tools to install.
- **Pin Go version** (Claude critique) — specify Go 1.22+ in go.mod and docs.
- **Include pici.schema.json** (Codex critique of Gemini, confirmed in interview) — seed treats it as first-class.

## Critiques Rejected

- **Codex's `errors.go`** — premature abstraction for placeholder stubs that will all be replaced. Each command can use a simple print+exit pattern.
- **Codex's committed assets strategy** — user confirmed gitignoring dist is preferred.
- **Codex's `internal/webui/static/` output path** — while technically sound, it couples Vite output to Go package internals. Claude's `web/embed.go` + `web/dist/` is cleaner.
- **Go 1.22+ for enhanced routing** — we don't need it yet in this sprint, but it's a reasonable forward-looking floor. Accepted as baseline.

## Interview Refinements Applied

1. `annotate` is partially functional (starts HTTP server with embedded placeholder)
2. npm as package manager
3. Don't commit dist/, gitignore it
4. Module path: `github.com/calebmchenry/pici`
5. Both PR CI and release workflows included
6. Full pici.schema.json included
