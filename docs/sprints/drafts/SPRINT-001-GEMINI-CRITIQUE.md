# Sprint 001 Drafts Critique

This document provides a comparative critique of the Claude and Codex sprint drafts for `pici` Sprint 001, evaluated against the original Seed and Intent documents.

## CLAUDE Draft Evaluation

### Strengths
- **Detailed Toolchain Rationale:** Provides an excellent, explicit table justifying technology choices (Cobra, Preact, Vite, npm, Makefile).
- **Embed Architecture:** Thoroughly explains the `//go:embed` path constraints and designs a clean solution (`web/embed.go`) to prevent fragile path gymnastics.
- **Phased Implementation:** Breaks the work down into clear, sequential phases (Repo Init -> Frontend Scaffold -> Go CLI Scaffold -> Embed -> Build -> Tests).
- **Clear File Mapping:** The "Files Summary" table makes it very easy to understand the proposed repository layout at a glance.

### Weaknesses
- **Build Tooling Dependency:** Relies heavily on `make` for orchestration. While common on Unix, this introduces friction for Windows developers who might not have GNU Make installed out of the box.
- **Node.js Requirement for Go Devs:** By relying on `make build`, any developer who just wants to work on the Go CLI is forced to have Node.js and npm installed to compile the project (unless they manually bypass the Makefile and rely on stale assets).

### Gaps in Risk Analysis
- **Makefile Cross-Platform Support:** Fails to recognize that `Makefile` scripts often require tweaks to run perfectly on Windows (e.g., path separators, `rm -rf` vs `del`).
- **Schema Validation:** Mentions `pici.schema.json` but doesn't fully address the risk of the schema falling out of sync with the actual Go structs if managed manually from day one.

### Missing Edge Cases
- **Missing Dist Directory:** If a developer runs `go build` before `npm run build` on a fresh clone, the build will fail because `web/dist` doesn't exist to satisfy the `//go:embed` directive. The draft asks an open question about adding a `.gitkeep`, but doesn't resolve it in the plan.

### Definition of Done Completeness
- Very comprehensive. It covers end-to-end builds, CLI flag verification, dev server startup, release checks, and static analysis (`go vet`). 

---

## CODEX Draft Evaluation

### Strengths
- **Boundary Separation:** Excellent architectural division (`cmd/` for entrypoint, `internal/cli/` for commands, `internal/webui/` for the embed boundary, and `web/` isolated for frontend source).
- **Frictionless Go Builds:** Makes a pragmatic (though controversial) decision to output Vite builds to `internal/webui/static/` and commit them. This completely removes the Node.js requirement for developers who only want to hack on the Go code.
- **Explicit Exclusions:** Clearly lists what is *out of scope* for the sprint, which helps prevent feature creep.

### Weaknesses
- **Committing Build Artifacts:** Committing compiled frontend assets (`internal/webui/static/`) is generally an anti-pattern. It bloats the repository, causes merge conflicts in minified code, and makes code reviews noisy.
- **Implementation Depth:** Lacks the step-by-step instructional depth found in the Claude draft, making it slightly harder to execute mechanically.

### Gaps in Risk Analysis
- **Artifact Drift:** Identifies the risk of committed assets drifting from the source code, but fails to propose a concrete mitigation (e.g., a CI step that runs the build and fails if the git tree is dirty).
- **Package Manager Consistency:** Suggests `pnpm` but doesn't address the risk of developers accidentally using `npm` or `yarn` and creating conflicting lockfiles.

### Missing Edge Cases
- **Vite Base Path:** Doesn't explicitly mention configuring Vite's base path for relative asset loading, which is crucial when serving the embedded app without a guaranteed root domain context.
- **Empty Static Directory:** If `internal/webui/static/` is accidentally cleared, the Go build will fail or embed an empty filesystem.

### Definition of Done Completeness
- Good, but misses some operational hygiene. It verifies the builds and CLI output, but lacks static analysis checks (`go vet`, `staticcheck`) and doesn't explicitly verify the GitHub Actions workflow it mandates creating.

---

## Synthesis & Recommendations for Final Plan

1. **Architecture Layout:** Adopt Codex's strict separation (`cmd/pici`, `internal/cli`, `internal/webui`, `web`), as it cleanly separates the embedded filesystem from the raw frontend source.
2. **Build Orchestration:** Adopt Claude's `Makefile` approach, but ensure it handles cross-platform edge cases, OR use a simple Go script/Taskfile to wrap the two-step build process. 
3. **Artifact Management:** **Do not** commit the compiled frontend assets as proposed by Codex. Instead, use Claude's approach of ignoring the dist directory, but add a clear `.gitkeep` and `go:generate` or pre-build step to ensure `go build` doesn't fail on a fresh clone.
4. **Toolchain:** Use `npm` (Claude) over `pnpm` (Codex) simply to reduce the number of tools required to bootstrap the repository, aligning with the project's minimalist philosophy.
