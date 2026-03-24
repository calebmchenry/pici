# Sprint 019: Autosave Transition Safety & Server-Side Validation

## Overview

The backlog is fully delivered. This sprint hardens two areas where the current implementation has real gaps:

1. **Autosave transition safety** — Dirty edits are silently dropped when switching images in directory mode. `useAutoSave.ts:15-18` resets state on `resetKey` change, and `app.tsx:287-296` resets per-image state before any flush can happen. The existing test at `app.test.tsx:1380-1407` explicitly asserts zero PUTs on image switch — codifying the data-loss behavior.

2. **Server-side validation** — `PUT /api/annotations` at `server.go:221-253` saves annotations without running any of the validation logic from `validate.go:56-185`. Invalid data (negative coordinates, duplicate IDs) can be persisted. Additionally, the server accepts PUTs without origin verification, making it vulnerable to CSRF from malicious pages targeting `localhost`.

These concerns are orthogonal — autosave is frontend-only, validation/CSRF is backend-focused with a one-line frontend change. They share only `api.ts`, where the CSRF header should land first since the flush logic builds on a working save path.

## Committed Hashes

No active hashes exist in `docs/drafts/current-item.md` (file not present). The backlog at `docs/backlog.md` is fully checked off. This sprint hardens previously completed, unhashed backlog items:

- **`Auto-save with debounce`** (`docs/backlog.md:18`) — fixing silent data loss on image transition
- **`Load existing annotations`** (`docs/backlog.md:19`) — ensuring annotations survive directory navigation

Tracking IDs for this sprint:
- `#autosave-flush-on-switch`
- `#autosave-retry-surface`
- `#server-side-validation`
- `#csrf-header`

## Files to Modify

| File | Change |
|------|--------|
| `internal/annotations/validate.go` | Extract `ValidateFile(*File, string) ValidationResult` from `Validate()`, preserving duplicate ID checks, dimension checks, and coordinate bounds checks. |
| `internal/server/server.go:221-253` | Add CSRF header check (`X-PICI-Request: true`) on PUT returning 403. Call `ValidateFile` before save returning 400 with structured errors. |
| `internal/server/server_test.go` | Add tests for CSRF rejection, validation rejection, and success with both header and valid data. |
| `internal/annotations/validate_test.go` | Add direct `ValidateFile` tests: empty annotations, duplicate IDs, out-of-bounds coordinates, zero/negative dimensions. |
| `web/src/lib/api.ts:52-59` | Add `"X-PICI-Request": "true"` header to `putAnnotations` fetch call. |
| `web/src/hooks/useAutoSave.ts` | Replace status-only return with a controller exposing `status`, `flush()`, `retry()`, and dirty-state tracking. Add 5s flush timeout. Keep 800ms debounce. |
| `web/src/hooks/useAutoSave.test.tsx` (new) | Hook-level tests for flush serialization, retry-after-error, dirty-state tracking, timeout behavior. |
| `web/src/app.tsx:287-299` | Replace `handleImageSelect` with async `selectImageWithFlush`: flush if dirty → on failure stay on current image and show retry → on success reset and load next image. |
| `web/src/app.tsx:632-650` | Route `[`/`]` bracket navigation through the same flush-before-switch path. |
| `web/src/app.tsx:598-694` | Register `beforeunload` listener when autosave is dirty or in-flight. |
| `web/src/components/SaveIndicator.tsx` | Extend from static text to status surface with `role="status"`, error detail, and retry button. |
| `web/src/style.css` | Add error/retry styling in the top bar area. |
| `web/src/app.test.tsx:1380-1408` | Replace zero-PUT assertion with flush-before-switch coverage. |
| `web/src/app.test.tsx` | Add tests for flush failure blocking navigation, retry UI, beforeunload guard, rapid A→B→C navigation. |

## Implementation

### Phase 1: Server-Side Validation & CSRF (backend)

**Step 1 — Extract `ValidateFile`** in `internal/annotations/validate.go`.

Move semantic checks (duplicate IDs, positive dimensions, coordinate bounds) into `ValidateFile(file *File, imagePath string) ValidationResult`. The existing `Validate(path string)` calls `ValidateFile` after loading the file and resolving the image path. Schema validation stays in `Validate` only (the server already has a parsed struct).

**Step 2 — CSRF header check** in `internal/server/server.go`.

Before processing PUT body, check for `X-PICI-Request: true` header. Return 403 with `{"error": "missing required X-PICI-Request header"}` if absent. Add a code comment explaining why this works: SOP prevents cross-origin requests from setting custom headers without CORS preflight, and this server does not enable CORS.

**Step 3 — Server-side validation on PUT** in `internal/server/server.go`.

After decoding the payload and reading image dimensions, call `annotations.ValidateFile(&file, imagePath)`. If result has errors, return 400 with `{"errors": [...]}` containing the structured `ValidationError` array. This uses the same error types as CLI validation.

**Step 4 — Frontend header** in `web/src/lib/api.ts:55`.

Add `"X-PICI-Request": "true"` to the headers object in `putAnnotations`.

**Step 5 — Backend tests.**

- `validate_test.go`: `TestValidateFile` with cases for valid data, empty annotations (should pass), duplicate IDs, negative coordinates, out-of-bounds coordinates, zero width/height.
- `server_test.go`: `TestPutAnnotationsCSRFHeader` (missing → 403, present → not 403), `TestPutAnnotationsValidation` (out-of-bounds → 400 with structured errors), `TestPutAnnotationsSuccessWithHeader` (header + valid data → 200). Preserve existing `MaxBytesReader` tests at `server_test.go:550-610`.

### Phase 2: Autosave Transition Safety (frontend)

**Step 1 — Rework `useAutoSave` hook** in `web/src/hooks/useAutoSave.ts`.

Return a controller object instead of a bare `SaveStatus`:
```ts
interface AutoSaveController {
  status: SaveStatus;
  flush: () => Promise<boolean>;  // true = saved, false = failed
  retry: () => Promise<boolean>;
}
```

Internal state additions: `isDirty` flag, `latestSnapshot` ref, `inFlight` ref. Key behaviors:
- `flush()`: if dirty and not in-flight, immediately save latest snapshot with a 5s timeout. Returns success/failure.
- `retry()`: re-sends latest snapshot. Clears error on success.
- Save failure leaves hook in `"error"` status with dirty flag still set.
- Keep 800ms debounce for normal edits unchanged.
- On `resetKey` change: only reset if not dirty (if dirty, the caller should have flushed first).

**Step 2 — Gate image transitions** in `web/src/app.tsx`.

Replace `handleImageSelect` with `selectImageWithFlush`:
1. No-op if selecting the already-selected image.
2. If dirty: `await autoSave.flush()`.
3. If flush fails: stay on current image, status shows error + retry. Do **not** block indefinitely — the 5s timeout ensures the user isn't stuck.
4. If flush succeeds or not dirty: reset per-image state, load next image.

Route both sidebar clicks and `[`/`]` navigation through this same helper.

**Step 3 — Save indicator upgrade** in `web/src/components/SaveIndicator.tsx`.

- `"saved"` / `"saving"` — unchanged visual behavior.
- `"error"` — show concise error text + "Retry" button. Add `role="status"` for accessibility.
- Keep it compact to fit the existing top-bar layout.

**Step 4 — `beforeunload` guard** in `web/src/app.tsx`.

Register `beforeunload` listener when autosave reports dirty or in-flight state. Remove when clean. This is a last-resort guardrail — not the primary save mechanism.

**Step 5 — Frontend tests.**

Hook-level (`useAutoSave.test.tsx`):
- `flush()` saves immediately and resolves true on success.
- `flush()` resolves false on failure, status becomes `"error"`.
- `retry()` re-sends latest snapshot, clears error on success.
- Overlapping flush requests serialize (second waits for first).
- Flush timeout after 5s resolves false.

App-level (`app.test.tsx`):
- Editing alpha.png then clicking bravo.png issues one PUT for alpha before canvas switches.
- Failed flush keeps alpha.png selected and shows retry UI.
- Retry success clears error and allows navigation.
- Rapid A→B→C: each transition flushes the previous image.
- `beforeunload` listener is registered when dirty, removed when clean.
- Existing debounce test at `app.test.tsx:838-862` still passes.

## Definition of Done

### Server-Side Validation & CSRF
- [ ] `ValidateFile(*File, string)` exported from `internal/annotations/validate.go`; `Validate()` delegates to it.
- [ ] `PUT /api/annotations` returns 403 if `X-PICI-Request` header is missing.
- [ ] `PUT /api/annotations` returns 400 with structured `ValidationError` array for invalid annotations.
- [ ] `web/src/lib/api.ts` sends `X-PICI-Request: true` on saves.
- [ ] Automated test in `server_test.go` verifies 403 without header and 200 with header.
- [ ] Automated test in `server_test.go` verifies 400 for out-of-bounds coordinates.
- [ ] `TestValidateFile` covers empty annotations, duplicate IDs, negative/out-of-bounds coordinates.
- [ ] Existing `MaxBytesReader` and path-aware PUT tests still pass.

### Autosave Transition Safety
- [ ] Editing an image and selecting another in directory mode flushes the first image's changes before switching.
- [ ] Sidebar clicks and `[`/`]` keyboard navigation use the same flush-before-switch path.
- [ ] Failed flush keeps the current image selected and shows error + retry in the save indicator.
- [ ] Flush has a 5s timeout — does not block the user indefinitely.
- [ ] `beforeunload` fires when autosave is dirty or in-flight.
- [ ] Existing debounce test at `app.test.tsx:838-862` passes unchanged.
- [ ] Zero-PUT assertion at `app.test.tsx:1380-1408` replaced with flush-before-switch coverage.
- [ ] Hook-level tests in `useAutoSave.test.tsx` cover flush, retry, serialization, and timeout.
- [ ] Rapid A→B→C navigation test passes.

### Shared
- [ ] `make test` passes.
- [ ] `make build` succeeds.
- [ ] No regressions in existing `app.test.tsx` and `server_test.go`.

## Risks

| Risk | Mitigation |
|------|------------|
| CSRF header missing from frontend breaks all saves | Automated `server_test.go` test for header; `api.ts` change is a one-liner added in Phase 1 before any flush logic. |
| Flush-before-switch makes directory navigation feel slower | Only flush when dirty; 800ms debounce means most saves complete before the user clicks. 5s timeout prevents indefinite blocking. |
| `beforeunload` behavior varies across browsers | Treat as last-resort guardrail only. Test listener registration, not browser prompt behavior. |
| Refactoring `useAutoSave` breaks 800ms debounce | Preserve existing debounce test at `app.test.tsx:838-862` as regression guard. |
| `ValidateFile` extraction changes CLI `validate` behavior | `Validate()` delegates to `ValidateFile`; existing `validate_test.go` tests catch regressions. |
| Error/retry UI crowds the top bar | Keep copy short, reuse existing `top-bar-actions` layout, allow wrapping before collapsing other controls. |
