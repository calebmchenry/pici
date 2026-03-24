# Sprint 001 Critique

## Codex Draft

### Strengths

1. **Scope discipline is excellent.** The explicit out-of-scope list (lines 90-98) eliminates ambiguity about what this sprint does not touch. This is the single most important thing a skeleton sprint can get right, and the Codex draft nails it.

2. **The embed strategy is correct.** Building Vite output into `internal/webui/static/` instead of trying to embed from `web/dist/` avoids a real Go limitation: `//go:embed` directives cannot use `..` paths. The draft explains *why* this constraint exists and designs around it. This is a load-bearing architectural decision that will save debugging time later.

3. **Stub behavior is well-specified.** The draft defines that all subcommands share a single sentinel error or exit path (line 51), preventing each command from inventing its own placeholder behavior. This is a small detail that prevents real drift.

4. **Flag signatures are defined now.** Specifying `--out`, `--port`, and argument arities for each subcommand (lines 60-66) means the CLI contract is established even though the bodies are stubs. Future sprints can implement against a stable interface.

5. **Risk and security sections are substantive.** Five specific risks, five specific security constraints. The risk about committed assets drifting (line 167) and the security stance on `upgrade` remaining inert (lines 176-177) show genuine design thinking, not checkbox filling.

6. **Open questions are forward-looking.** Each question (lines 201-204) identifies a real decision point for the next sprint. They are scoped tightly enough to be answerable.

### Weaknesses

1. **Committing generated assets is a landmine.** The draft acknowledges the drift risk but accepts it anyway. In practice, `internal/webui/static/` will contain stale assets within a few PRs. A better approach: a build step that runs `pnpm --dir web build` before `go build`, or a CI check that verifies the committed assets match the source. Neither is proposed.

2. **No developer ergonomics tooling.** There is no Makefile, no task runner, no `go generate` directive — nothing that wires the two-step build (web then Go) into a single command. The Definition of Done requires developers to know they must run `pnpm --dir web build` separately, but nothing in the scaffold makes that obvious or automatic.

3. **No CI workflow for pull requests.** The draft includes a tag-triggered release workflow but no PR-level CI. This means `go build`, `go test`, `pnpm build`, and `goreleaser check` are all manual until someone adds a CI workflow later. For a skeleton sprint that exists to prove the build works, the build should be continuously proven.

4. **No Go version specified.** The dependencies section lists "Go toolchain" but not a minimum version. Go 1.16+ is needed for `//go:embed`, Go 1.21+ for some module behaviors. This should be pinned in `go.mod` and documented.

5. **No mention of CLAUDE.md or project conventions.** The intent (line 63) explicitly asks whether project conventions should be established in this sprint. The draft does not address this.

6. **`errors.go` may be premature.** A shared error file for placeholder stubs that will all be replaced in the next 1-2 sprints is a convention with no long-term value. A single `fmt.Fprintln(os.Stderr, "not implemented")` in each command would be simpler and equally correct.

### Gaps in Risk Analysis

- **No risk around the two-step build.** The biggest operational hazard of this layout is that `go build` will silently succeed with missing or stale web assets if the developer forgets the frontend build. This is more likely to bite contributors than any of the listed risks.
- **No mention of Node/pnpm version requirements.** pnpm is not universally installed. The draft assumes it without specifying how contributors acquire it or what version is expected.
- **No risk about CI absence.** Without PR-level CI, the skeleton's build integrity is only as good as individual developers' discipline.

### Missing Edge Cases

- What happens when `go build` runs on a fresh clone with no `internal/webui/static/` contents? Does the embed directive fail, or is there a `.gitkeep` or generated fallback?
- What exit code do stubs use? The draft says "sentinel error" but does not specify whether this is exit 0 or exit 1. The intent says "placeholder message," which is ambiguous. A stub that exits 1 is honest but may break naive scripting; a stub that exits 0 is dishonest.
- If a contributor modifies `web/src/` and runs `go test ./...` without rebuilding, will the embed test pass with stale assets? This is a false-positive path.

### Definition of Done Completeness

The DoD is strong. Every criterion is verifiable from a terminal. Two gaps:

- No criterion for `go vet ./...` or any static analysis. For a skeleton sprint that establishes conventions, lint-clean code is a reasonable baseline.
- No criterion for the README existing and containing build instructions, despite listing it in Files Summary. The README is mentioned in Implementation step 9 but not gated in the DoD.

---

## Gemini Draft

### Strengths

1. **Includes a Makefile.** This is the one thing the Codex draft misses that matters most for developer experience. `make build`, `make web`, `make test` collapse the two-step build into discoverable commands.

2. **Mentions CGO avoidance.** The security section (line 83) explicitly calls out avoiding CGO for static linking. This is a real constraint for single-binary distribution that the Codex draft omits entirely.

3. **Concise and scannable.** The draft is shorter and easier to read. For a skeleton sprint, brevity is arguably a feature — there is not much to say.

### Weaknesses

1. **The embed path is wrong.** Line 44 proposes `//go:embed all:../../web/dist`. Go's `embed` directive does not support `..` in paths — it can only embed files within or below the package directory. This is not a risk; it is a build-time error. The entire embedding strategy needs to be revised. This is the most critical issue in either draft.

2. **Scope creep in the Definition of Done.** Line 73 says the `annotate` subcommand should "start a local server that serves the Preact placeholder app." The intent explicitly states "no actual feature implementation" and "strictly scaffolding." Wiring a live HTTP server into the `annotate` command is feature work — it implies request routing, signal handling, and graceful shutdown. The annotate command should be a stub like every other command in this sprint.

3. **Stubs exit with code 0.** Line 71 says subcommands "exit with code 0." A stub that returns success is misleading. If someone scripts against `pici validate foo.json` and gets exit 0, they will believe the file is valid. The Codex draft's sentinel-error approach is more honest.

4. **No flag definitions for subcommands.** The draft registers subcommands but does not define `--out`, `--port`, or argument arities. The seed specifies these flags, and the intent's success criteria include "each subcommand is registered." Registering a command without its flags means the CLI contract is incomplete.

5. **No explicit out-of-scope list.** Without one, it is hard to hold the sprint to its boundary. The scope creep in the DoD (starting a server) is a direct consequence of this omission.

6. **Thin risk section.** Only two risks are listed, both narrowly technical (embed paths, GoReleaser targets). No risks about developer workflow, scope creep, placeholder semantics, or build pipeline fragility.

7. **Thin security section.** Only two points. No mention of upgrade command safety, no mention of shell execution avoidance, no mention of embedded assets being static-only.

8. **`web/dist/` as the output directory.** Even if the embed path were fixed (e.g., by moving the embed directive into a package under `web/`), using `web/dist/` as the embed source couples the Go build to the frontend workspace's internal output convention. The Codex approach of building into a Go package directory is more robust.

9. **Vague implementation steps.** Step 4 says "Initialize the web app using `pnpm create vite . --template preact-ts`." This creates a full Vite template with router scaffolding, demo components, and CSS modules — all of which should be stripped for a minimal shell. The draft does not mention cleaning up the template output.

10. **Go module path uses `github.com/username/pici`.** This placeholder will end up in committed code if not caught. The module path should be decided and specified.

### Gaps in Risk Analysis

- **The embed path issue is not listed as a risk — it is presented as the plan.** This is the most significant gap: the draft's core architectural decision is technically invalid.
- **No risk about committed vs. uncommitted build artifacts.** The draft does not discuss whether `web/dist/` should be committed or generated, leaving a gap that will surface on first contributor clone.
- **No risk about placeholder command semantics.** Exit code 0 for unimplemented commands is a behavior choice with consequences, but it is not discussed.
- **No risk about Makefile portability.** Make is not installed by default on Windows. For a tool targeting Darwin, Linux, and Windows, this matters.

### Missing Edge Cases

- What happens on `go build` when `web/dist/` does not exist? The embed directive will fail. The draft does not address bootstrapping.
- The DoD says `annotate` starts a server, but what port? What does it serve? What if the port is in use? These questions arise because the DoD introduced scope that the implementation steps did not fully cover.
- No argument validation is specified. `pici validate` with no arguments, or `pici cat` with two arguments — what happens?

### Definition of Done Completeness

The DoD has fewer criteria and several are weaker:

- "Running `pici` or `pici --help` displays help text with all planned subcommands" — good, matches the intent.
- "Executing any subcommand prints a placeholder message and exits with code 0" — the exit code 0 choice is questionable, and no flag/argument parsing is verified.
- "`pnpm run build` within the `web/` directory" — should specify `pnpm --dir web build` or clarify that the working directory is `web/`. Minor, but in a DoD, precision matters.
- "Running the `annotate` subcommand starts a local server" — exceeds sprint scope.
- No criterion for the embedded handler working in a Go test. The Codex draft has this; the Gemini draft does not.
- No criterion for argument validation (`annotate --port`, `validate <file>`, etc.).
- No criterion for the Makefile working.

---

## Comparative Summary

| Dimension | Codex | Gemini |
|---|---|---|
| Scope discipline | Excellent — explicit exclusions | Weak — no exclusion list, DoD leaks scope |
| Embed strategy | Correct | Broken (`..` paths in `//go:embed`) |
| CLI contract | Complete (flags + arities defined) | Incomplete (commands only, no flags) |
| Developer ergonomics | Missing (no Makefile) | Present (Makefile included) |
| Risk analysis | Substantive (5 risks) | Thin (2 risks, misses own critical bug) |
| Security | Thorough (5 constraints) | Minimal (2 points) |
| Definition of Done | Strong, verifiable | Weaker, one criterion exceeds scope |
| Conciseness | Longer but justified | Shorter but underspecified |
| CGO awareness | Not mentioned | Mentioned |
| CI coverage | Release only | Raises the question but does not include |

### Recommendation

The Codex draft should be the foundation for the final sprint document. Its embed strategy is architecturally correct where the Gemini draft's is broken, its scope discipline is tighter, and its CLI contract is more complete.

Incorporate from the Gemini draft:

1. **A Makefile** with `build`, `web`, `test`, and `clean` targets.
2. **The CGO avoidance constraint** as a security/distribution requirement.
3. **A PR-level CI workflow** (the Gemini draft raises this as an open question; promote it to an implementation step).

Address in the final draft:

1. **Pin the Go version** in dependencies and `go.mod`.
2. **Define stub exit behavior explicitly** — exit 1 with a "not implemented" message to stderr is the honest choice.
3. **Add a CI check or `go generate` step** that rebuilds web assets and verifies no diff, mitigating the committed-assets drift risk.
4. **Decide on the module path** — do not leave `github.com/username/pici` as a placeholder.
5. **Address the CLAUDE.md question** from the intent's open questions.
