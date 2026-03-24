# Sprint 023: Hardening & AI-Ready Output

## Overview

The backlog is 100% complete. `docs/drafts/current-item.md` does not exist, so this sprint proposes net-new hardening work rather than delivering a scoped backlog slice.

Three correctness gaps exist in shipped behavior, and one output-format gap limits AI-agent utility. This sprint fixes all four:

1. `pici annotate --out <dir>` rejects a missing directory, blocking the normal first-run case.
2. `annotations.Save` uses a bare `os.Rename` that fails on Windows when the destination already exists.
3. Read-only canvas states still show editable affordances (crosshair cursor, "Click anywhere..." prompt, functioning edit shortcuts).
4. `pici cat` has no structured output format for AI agent consumption — only plain text.

## Committed Hashes

- `#annotate-outdir-autocreate` — Accept a missing `--out` directory instead of rejecting it; let `annotations.Save` create it lazily on first save.
- `#annotations-save-replace-windows` — Replace the bare `os.Rename` overwrite with a platform-specific helper; Windows gets backup/rollback semantics.
- `#readonly-canvas-affordances` — Gate all edit affordances (cursor, empty-state prompt, click-to-annotate, delete, nudge) behind `canEdit`.
- `#cat-markdown` — Add `--format text|markdown` flag to `pici cat`; Markdown produces a GFM table of annotations.

## Files to Modify

| File | Existing Lines | Change |
|------|----------------|--------|
| `internal/cli/annotate.go` | 171-193 | `resolveOutputDirectory`: return `absOutDir` on `os.ErrNotExist` instead of erroring. Keep rejection for other `os.Stat` errors and existing non-directory paths. |
| `internal/cli/cli_test.go` | 893-973 | Replace `TestAnnotateOutDirMustExist` with acceptance test; add existing-file rejection test. |
| `internal/annotations/annotations.go` | 57-109 | Extract `os.Rename` at line 103 into `replaceAnnotationFile(tmp, dst)`. Keep temp cleanup and `MkdirAll`. |
| `internal/annotations/annotations_test.go` | 133-276 | Add `TestSaveOverwritesExistingFile`. Keep `TestSaveUsesAtomicWritePattern` and `TestSaveCreatesMissingParentDirectories` green. |
| `internal/annotations/replace_unix.go` | new | `replaceAnnotationFile` — `os.Rename` (current behavior). |
| `internal/annotations/replace_windows.go` | new | `replaceAnnotationFile` — backup/rollback following `internal/upgrade/replace_windows.go:10-31`. |
| `web/src/app.tsx` | 317-322, 889 | Change `emptyStateVisible` to `canEdit && annotations.length === 0`. Thread `editable={canEdit}` into `ImageCanvas`. |
| `web/src/components/ImageCanvas.tsx` | 25-44, 200-205, 274-276 | Add `editable` prop. Suppress `handleImageClick` when false. Gate crosshair class and empty-state block on `editable`. |
| `web/src/hooks/useZoomPan.ts` | 394 | Default `cursorMode` to `"grab"` instead of `"crosshair"` when an `editable` flag is false. |
| `web/src/style.css` | 331-340 | Add neutral fallback cursor class for non-edit viewport states. |
| `web/src/app.test.tsx` | 1200-1265 | Read-only regressions: no empty-state prompt, no crosshair, click is no-op, Delete/nudge are no-ops. |
| `internal/cli/cat.go` | 12-56 | Add `--format` flag (`text` default, `markdown`). Implement `renderMarkdown` producing a GFM table. |

## Implementation Steps

### Phase 1: `#annotate-outdir-autocreate`

1. In `internal/cli/annotate.go:182-184`, change the `os.ErrNotExist` branch to return `absOutDir, nil` instead of an error. Directory creation stays lazy via `annotations.Save` at `annotations.go:76-78`.
2. Update `internal/cli/cli_test.go`:
   - Replace `TestAnnotateOutDirMustExist` with `TestAnnotateOutDirAcceptsMissing` — verify the missing path is forwarded into `server.SessionOptions.OutDir`.
   - Add `TestAnnotateOutDirRejectsExistingFile` — verify `--out` pointing at a regular file still errors before server startup.

### Phase 2: `#annotations-save-replace-windows`

1. Extract the rename at `annotations.go:103` into `replaceAnnotationFile(tmpPath, finalPath string) error`.
2. Create `internal/annotations/replace_unix.go` (build tag `//go:build !windows`): single `os.Rename` call.
3. Create `internal/annotations/replace_windows.go` (build tag `//go:build windows`): backup/rollback matching `internal/upgrade/replace_windows.go:10-31`:
   - Remove stale `.old` backup if present.
   - Rename existing destination to `.old`.
   - Rename temp file into place.
   - On failure: rollback `.old` to destination.
   - On success: remove `.old`.
4. Keep existing `cleanupTemp` defer in `Save` at `annotations.go:85-89`.
5. Add `TestSaveOverwritesExistingFile` to `annotations_test.go`: save twice to same path, assert second payload on disk and no leftover temp files.

### Phase 3: `#readonly-canvas-affordances`

1. In `app.tsx:889`, change `emptyStateVisible={annotations.length === 0}` to `emptyStateVisible={canEdit && annotations.length === 0}`.
2. Thread `editable={canEdit}` into the `ImageCanvas` component call.
3. In `ImageCanvas.tsx`:
   - Add `editable: boolean` to the props interface.
   - In `handleImageClick`: return early when `editable` is false.
   - In the viewport className (lines 200-205): only apply `zoom-cursor-crosshair` when `editable` is true.
   - In the empty-state block (lines 274-276): gate on `editable`.
4. In `useZoomPan.ts:394`: accept an `editable` parameter. When false, default `cursorMode` to `"grab"` instead of `"crosshair"`.
5. In `app.tsx`, suppress Delete/Backspace annotation removal and arrow-key nudge handlers when `canEdit` is false.
6. In `style.css`: ensure the non-crosshair viewport shows a default pointer cursor.
7. Extend `app.test.tsx`:
   - Annotation-load-error state hides the empty-state prompt.
   - Image-unavailable state hides the empty-state prompt.
   - Read-only canvas click does not create an annotation.
   - Delete/Backspace key in read-only mode does not remove annotations.
   - Arrow keys in read-only mode do not nudge markers.

### Phase 4: `#cat-markdown`

1. In `internal/cli/cat.go`, add a `--format` string flag with default `"text"` and allowed values `text`, `markdown`.
2. Reject unknown `--format` values with a clear error before processing files.
3. Implement `renderMarkdown` that produces a GFM table:
   ```
   # Annotations: <filename>

   | # | ID | X | Y | Comment |
   |---|-----|-----|-----|---------|
   | 1 | a1b2c3 | 120 | 340 | some comment |
   ```
4. For zero annotations, output the header and an empty table body.
5. Escape pipe characters (`|`) in comment text to prevent table breakage.
6. Add tests in `internal/cli/cli_test.go`:
   - `TestCatMarkdownFormat` — verify table structure with sample annotations.
   - `TestCatMarkdownEmptyAnnotations` — verify empty-table output.
   - `TestCatMarkdownEscapesPipes` — verify pipe characters in comments are escaped.
   - `TestCatInvalidFormat` — verify unknown format is rejected.
   - `TestCatDefaultFormatUnchanged` — verify `--format text` output matches current behavior.

## Tests

| Scope | What to verify |
|-------|---------------|
| `internal/cli/cli_test.go` | Missing `--out` dir accepted; existing file `--out` rejected; cat markdown format; cat invalid format; cat default unchanged. |
| `internal/annotations/annotations_test.go` | Overwrite existing file; temp file cleanup; missing parent dir creation still works. |
| `web/src/app.test.tsx` | Read-only: no empty-state, no crosshair, click no-op, Delete no-op, nudge no-op. Warning/error panels still render. |
| `go test ./...` | All Go tests pass. |
| `npm test --prefix web` | All frontend tests pass. |
| `make build` | Binary builds successfully. |

## Definition of Done

- [ ] Missing `--out` path no longer blocks `pici annotate`; resolved absolute path lands in `server.SessionOptions.OutDir`.
- [ ] `--out` pointing at an existing file still fails fast with a clear error.
- [ ] `annotations.Save` uses platform-specific replace: Unix uses `os.Rename`, Windows uses backup/rollback.
- [ ] Saving the same annotation file twice leaves the second payload on disk with no leftover temp files.
- [ ] Read-only canvas states do not show "Click anywhere on the image to place your first marker."
- [ ] Read-only canvas states do not show a crosshair cursor.
- [ ] Delete/Backspace and arrow-nudge keys are no-ops in read-only mode.
- [ ] Existing annotation-recovery and image-unavailable panels still render correctly.
- [ ] `pici cat --format markdown` produces a valid GFM table with escaped pipe characters.
- [ ] `pici cat --format text` output is unchanged from current behavior.
- [ ] `pici cat --format bogus` exits with a clear error.
- [ ] `go test ./...` passes.
- [ ] `npm test --prefix web` passes.
- [ ] `make build` produces a functional binary.

## Risks

| Risk | Mitigation |
|------|------------|
| Missing `--out` hides typos | Still reject existing non-directory paths. Lazy creation means save errors surface through existing handling if parents aren't writable. |
| Windows replace rollback leaves stale `.old` file | Deterministic cleanup path with deferred removal. Test overwrite behavior in `annotations_test.go`. |
| Read-only cursor changes regress normal annotate mode | Change scoped to `editable` prop gating. Existing editable-mode tests for click, zoom, and marker creation must stay green. |
| Windows overwrite not exercised in Linux CI | Build-tag split means the Unix path is tested in CI. Windows path follows the proven pattern from `internal/upgrade/replace_windows.go`. Manual Windows smoke test until CI platform expansion. |
| `--format` flag changes `cat` command interface | Default is `text`, preserving current behavior. Explicit test for default-format stability. |

## Deferred Items

The following items from the Gemini draft are deferred to future sprints:

- **`#id-format-enforcement`** — `generateID` already produces compliant 6-char hex IDs. Schema tightening is a breaking change that needs a migration story or `--strict` flag before implementation.
- **`#shortcuts-help`** — Valuable but purely additive. Needs design specs for accessibility, `Escape` precedence, and focused-input guards.
- **`#undo-redo-ui`** — Undo/redo already works via keyboard. Visual buttons need design specs for touch support, disabled states in read-only mode, and minimal-chrome alignment with INTENT.md.
