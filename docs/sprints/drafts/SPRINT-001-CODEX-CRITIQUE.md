# Sprint 001 Draft Critique

This critique evaluates both draft sprints against the stated intent in `SPRINT-001-INTENT.md` and the product constraints in `@SEED.md`. The main criteria are:

- alignment with the narrow "skeleton only" sprint scope,
- technical correctness of the proposed scaffold,
- completeness of risk analysis,
- coverage of obvious edge cases,
- and whether the Definition of Done is specific enough to verify the sprint actually worked.

## Claude Draft

### Strengths

- The draft is the more actionable of the two. The phased implementation plan, file summary, and explicit build flow make it easy to execute from a greenfield repository.
- It handles the most important technical constraint correctly: `go:embed` placement. Putting the embed directive in `web/embed.go` and serving it from another package is the safest pattern here.
- It is well aligned with the seed's preferred stack: Go CLI, embedded frontend, `net/http`, Preact, Vite, and GoReleaser.
- It includes `pici.schema.json`, which is explicitly called for in `@SEED.md`. Even if the schema stays minimal in Sprint 001, including the artifact now is directionally correct.
- The risk section is materially stronger than Gemini's. In particular, it notices the stale-frontend-artifact problem, which is a real issue in embed-based builds.
- It also does a better job of thinking about developer workflow, not just code layout. The Makefile, dev server, smoke tests, and version wiring are all reasonable forward-looking choices.

### Weaknesses

- The draft is internally inconsistent about `annotate`. Early sections say every subcommand should print "not yet implemented" and exit non-zero, but later sections say `annotate` should start an HTTP server and serve the placeholder page. Those outcomes conflict. The draft should make `annotate` the one partially functional command and keep `validate`, `cat`, and `upgrade` as pure stubs.
- A few items look over-scoped for a first scaffold sprint:
  - a potentially full `pici.schema.json`,
  - version ldflag wiring,
  - a `--verbose` global flag,
  - `go vet` in the DoD,
  - and process-oriented requirements like an initial commit.
  These are good additions if intentionally included, but they are not necessary to prove the skeleton works.
- The choice of Go 1.22+ is justified using enhanced routing, but the sprint does not appear to need that feature yet. If the version floor stays, the draft should frame it as a deliberate forward-looking baseline rather than a strict technical requirement for Sprint 001.
- The build verification story is slightly muddy. The intent uses `go build ./...`, while the draft treats `make build` as canonical and also references `go build ./cmd/pici`. Those are not the same verification step and should be separated clearly.

### Gaps In Risk Analysis

- The biggest missing risk is the clean-clone bootstrap problem. `//go:embed dist/*` fails when `web/dist/` does not exist or matches nothing. The draft hints at this in the open questions, but it does not choose a mitigation. That needs to move from "question" to "decision."
- The draft does not call out lockfile/reproducibility risk strongly enough. It uses `npm install`, but CI/release paths should usually use `npm ci` so the embedded assets are reproducible.
- Developer-environment friction is noted in the dependencies section, but it should also appear in the risk section. `make`, Node, and GoReleaser availability vary across platforms, especially for Windows contributors.
- If `annotate` starts a local server in this sprint, port collision is an obvious failure mode and should be acknowledged.

### Missing Edge Cases

- `pici annotate` with no arguments should default to the current directory per `@SEED.md`. The draft mentions an optional positional argument but does not make the default behavior part of verification.
- `annotate` should at least parse file input and directory input cleanly, even if the directory tree UI is deferred.
- Exit-code behavior is not settled. If `annotate` serves a page, it cannot also behave like the other stub commands.
- The critical integration path is the embedded binary serving the placeholder app, not just `npm run dev`. The draft includes both, but the DoD should make the embedded path the primary proof.

### Definition Of Done Completeness

- This is the more complete DoD overall, but it should be tightened.
- Replace the blanket rule about every subcommand printing "not yet implemented" with command-specific outcomes.
- Add an explicit item for `go build ./...` if that remains part of the intent's success criteria.
- If `pici.schema.json` stays in scope, the DoD should verify not just that the file exists, but that it is included in release packaging.
- "Initial commit exists" is not a strong acceptance criterion unless source-control setup itself is being treated as a deliverable.

### Constructive Revision

- Resolve `annotate` behavior explicitly.
- Decide the `web/dist` bootstrap strategy now.
- Separate minimum scaffold requirements from optional conventions so the sprint does not quietly grow.

## Gemini Draft

### Strengths

- The draft stays closer to the narrow spirit of the intent. It focuses on scaffolding, CLI stubs, frontend build output, and release tooling without adding as many extras.
- The implementation outline is easy to scan and would be quick to start from.
- It captures the major repository areas correctly at a high level: `cmd/`, `internal/cli/`, `internal/server/`, `web/`, Makefile, and GoReleaser.
- It also keeps the first sprint lightweight, which is a reasonable instinct for a brand-new project.

### Weaknesses

- The proposed embed approach is the biggest problem in either draft. `//go:embed all:../../web/dist` from `internal/server/server.go` is not a workable design because `go:embed` cannot reference parent directories with `..`. This is a blocking technical flaw for a sprint whose core promise is "single binary with embedded web assets."
- The draft chooses `pnpm` without much justification. For a tiny greenfield web scaffold, that adds an extra required tool and more setup friction than `npm`, which ships with Node.
- It leaves `pici.schema.json` as an open question even though the seed explicitly says the schema should be included in the repo and shipped with the binary.
- The testing plan is too thin. A placeholder unit test does not exercise the actual risk areas in this sprint, which are embed wiring, CLI registration, and serving the built frontend.
- It does not say enough about the frontend build details needed for embedding to work reliably, such as relative asset paths and how the `dist/` prefix is handled when serving files.
- Exit-code behavior is underspecified. Having all stub commands exit 0 may be convenient, but it also makes "not implemented" indistinguishable from success in automation.

### Gaps In Risk Analysis

- The risk section is much too shallow for the actual failure modes:
  - fresh-clone builds failing because `web/dist/` does not exist,
  - stale frontend assets being embedded into the binary,
  - extra setup friction from requiring `pnpm`,
  - Makefile portability on Windows,
  - port binding failures for the local server,
  - and omission of required repo artifacts like `pici.schema.json`.
- The draft also does not address the risk of treating `go build ./...` as proof of a runnable CLI artifact. That command is useful for compile-all validation, but it is not the same as intentionally building the `pici` binary from `./cmd/pici`.

### Missing Edge Cases

- `pici annotate` with no args defaulting to the current directory is missing.
- File-path input versus directory-path input is missing.
- The draft never clearly separates "`annotate` serves the placeholder page" from "other commands are stubs."
- The bootstrap order from a clean checkout is missing. That matters because the embed pipeline usually depends on the frontend build having already run.
- The draft does not define how the placeholder app is verified from the compiled binary rather than only from the web build itself.

### Definition Of Done Completeness

- The DoD covers the broad categories, but it is incomplete relative to the seed and intent.
- It should include `pici.schema.json` if the seed is being treated as authoritative.
- It should verify that the compiled binary serves the embedded placeholder page.
- It should specify the intended behavior of `annotate` separately from the pure stub commands.
- It should distinguish between "all packages compile" and "the runnable CLI artifact exists."
- It should say something about reproducible frontend install/build inputs, not just `pnpm run build`.

### Constructive Revision

- Replace the embed plan with a dedicated package such as `web/embed.go`.
- Either justify `pnpm` strongly or switch to `npm` to reduce setup friction.
- Pull `pici.schema.json` into Sprint 001, even if it starts as a minimal scaffold.
- Expand tests and DoD to cover the real integration points instead of a placeholder unit test.

## Overall Assessment

- Claude's draft is the stronger starting point because it understands the embed/build constraints much better and is more executable as written.
- Gemini's draft has a good instinct for keeping scope lean, but it has a blocking embed-design error and leaves too many seed requirements underspecified.
- The best merged version would keep Claude's architecture, embed strategy, and verification detail, then trim back a few nonessential extras so Sprint 001 stays focused on a buildable skeleton with an embedded placeholder app.

## Cross-Draft Recommendations

- Make `annotate` the only partially functional command in Sprint 001: it should serve the placeholder app. Keep `validate`, `cat`, and `upgrade` as stubs.
- Decide the clean-checkout embed strategy explicitly. This is the main operational trap in this sprint.
- Include `pici.schema.json` in some form, because the seed treats it as a first-class project artifact.
- Distinguish two build checks in the DoD:
  - `go build ./...` to prove packages compile,
  - and `go build ./cmd/pici` (or equivalent) to prove the runnable binary exists.
- Make the embedded-binary smoke test more important than the dev-server smoke test, because embedding is the irreversible architectural choice this sprint is supposed to validate.
