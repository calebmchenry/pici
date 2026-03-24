# Sprint 020: Autosave Flush Safety & Validation Error Surfacing

## Committed Hashes

No active hashes exist in `docs/drafts/current-item.md` (file not present). The backlog at `docs/backlog.md` is fully checked off. This sprint hardens previously completed backlog items:

- **`Auto-save with debounce`** (`docs/backlog.md:18`)
- **`Load existing annotations`** (`docs/backlog.md:19`)

Tracking IDs:
- `#autosave-flush-inflight`
- `#save-validation-surface`

## Overview

Two concrete frontend gaps exist against the behavior promised in `docs/INTENT.md:46-56`:

1. **In-flight flush race.** `flush()` at `useAutoSave.ts:122-124` calls `saveNow(false)`. When an in-flight save exists (`inFlightRef.current` is set), `saveNow(false)` awaits it and returns its result — but never re-checks `dirtyRef.current` (the `force && ...` guard at line 83 requires `force === true`). Edits made during the in-flight window are silently dropped on image switch.

2. **Structured validation errors lost.** `server.go:257-259` returns `{"errors": [{"field":"...","message":"..."}]}` on invalid saves, but `putAnnotations` in `api.ts:62-72` only reads `payload.error` (a plain string). Structured errors collapse to the generic `request failed (400)` fallback before reaching `SaveIndicator`.

This is a frontend-only hardening sprint. Backend validation at `server.go:255-260` and its tests at `server_test.go:614-639` remain unchanged.

## Files to Modify

| File | Change |
|------|--------|
| `web/src/hooks/useAutoSave.ts` | Fix `flush()` to guarantee the latest dirty snapshot is persisted before resolving. |
| `web/src/lib/api.ts` | Unify error parsing to handle both `{error}` and `{errors:[{field,message}]}` shapes. |
| `web/src/hooks/useAutoSave.test.tsx` | Add race-condition regression tests for flush. |
| `web/src/app.test.tsx` | Add app-level tests for in-flight switch and validation error surfacing. |

## Phase 1: Fix `flush()` for the In-Flight Race (`#autosave-flush-inflight`)

### The Fix

Change `flush()` at `useAutoSave.ts:122-124` from `saveNow(false)` to `saveNow(true)`.

**Why this works:** `saveNow(true)` hits the in-flight guard at line 81-86 and, after awaiting the in-flight promise, re-checks `dirtyRef.current`. If still dirty (edits arrived during the in-flight save), it recurses. This is the exact behavior `retry()` already uses.

**Why it's safe:** The initial dirty guard at line 77-78 uses `!force && !dirtyRef.current`, so `force=true` skips it. But `flush()` is only called during image switch when the caller expects persistence of the current state. If nothing is dirty, the in-flight await returns and `dirtyRef.current` is false, so the recursion at line 83 doesn't fire. No unnecessary duplicate saves.

### Implementation

1. In `useAutoSave.ts:122-124`, change `flush()` to call `saveNow(true)` instead of `saveNow(false)`.
2. Verify that `clearPendingSave()` still runs before `saveNow(true)` to cancel any debounce timer.
3. No changes to `app.tsx` — it already awaits `autoSave.flush()` at lines 331-350 before resetting per-image state.

### Tests (`useAutoSave.test.tsx`)

Add these cases using deferred promises and fake timers (matching existing patterns at lines 149-200):

1. **Flush re-saves after in-flight completes with pending edits:** Start save → edit again → call `flush()` → assert a second PUT fires with the latest snapshot before `flush()` resolves `true`.
2. **Flush when clean is a fast no-op:** Call `flush()` with no pending edits and no in-flight save → assert it resolves `true` immediately with zero PUTs.
3. **Flush when clean but in-flight exists:** Start save (no new edits) → call `flush()` → assert it awaits the in-flight save and resolves with its result, no second PUT.

## Phase 2: Surface Structured Validation Errors (`#save-validation-surface`)

### The Fix

Unify the duplicated error-parsing logic in `api.ts` (lines 11-25 and 62-72) into a single helper that handles both error payload shapes:

- `{"error": "some string"}` — from `writeServerError` (500s, generic errors)
- `{"errors": [{"field":"...","message":"..."}]}` — from `ValidateFile` (400 validation)

### Implementation

1. **Extract `parseErrorMessage(response: Response): Promise<string>`** in `api.ts`. Logic:
   - Try to parse response body as JSON.
   - If it has an `errors` array with at least one entry: format as `"field: message"` for the first error, append `" (+N more)"` if `errors.length > 1`.
   - Else if it has an `error` string: use it directly.
   - Else (non-JSON, empty errors array, or unrecognized shape): fall back to `"request failed (STATUS)"`.
2. **Refactor `readJSON<T>`** (lines 11-25) to call `parseErrorMessage`.
3. **Refactor `putAnnotations`** (lines 62-72) to call `parseErrorMessage`, eliminating the duplicated error block.
4. **Strip `annotations[N].` prefix** from field names in the formatted message for readability (the user only sees one image at a time).

### Explicitly Out of Scope

Server `warnings` array (`validate.go:23-26`) is not surfaced in this sprint. If needed, a future sprint can display warnings as non-blocking info in the save indicator.

### Tests (`app.test.tsx`)

1. **Structured validation error shown in SaveIndicator:** Mock `PUT /api/annotations` returning 400 with `{"errors":[{"field":"x","message":"must be >= 0"}]}` → assert the rendered save error contains `"x: must be >= 0"`, not `"request failed (400)"`.
2. **Multiple validation errors use (+N more) format:** Mock with 3 errors → assert first field/message shown with `"(+2 more)"` suffix.
3. **Legacy `{error}` shape still works:** Mock with `{"error":"disk full"}` → assert `"disk full"` is shown.
4. **Non-JSON error body falls back gracefully:** Mock with plain text body → assert generic `"request failed (STATUS)"`.

## Phase 3: App-Level Regression Tests

Extend `app.test.tsx` (around lines 1431-1621) with:

1. **In-flight save + image switch preserves edits:** Edit `alpha.png` → let debounced save start → edit again before first PUT resolves → click `bravo.png` → assert a second PUT for `alpha.png` carries the latest snapshot before navigation completes.
2. **Validation error blocks navigation:** Edit `alpha.png` → mock PUT returns 400 validation error → click `bravo.png` → assert navigation is blocked and error text appears in SaveIndicator.

## Definition of Done

- [ ] `flush()` calls `saveNow(true)` — edits made during an in-flight save are always persisted before `flush()` resolves
- [ ] `flush()` with no dirty state and no in-flight save resolves `true` immediately (no unnecessary PUT)
- [ ] `parseErrorMessage` in `api.ts` correctly handles: `{error}` string, `{errors:[...]}` array, empty `errors` array, and non-JSON bodies
- [ ] `putAnnotations` and `readJSON` both use the shared `parseErrorMessage` — no duplicated error-parsing code
- [ ] `SaveIndicator` displays structured validation detail (e.g. `"x: must be >= 0"`) instead of generic `"request failed (400)"`
- [ ] Hook-level tests: flush re-save race, flush-when-clean no-op, flush-awaits-inflight
- [ ] App-level tests: in-flight switch preserves edits, validation error blocks navigation, `(+N more)` formatting, legacy error shape, non-JSON fallback
- [ ] `go test ./...` passes (backend unchanged)
- [ ] `npm test --prefix web` passes
- [ ] `make build` succeeds

## Risks

| Risk | Mitigation |
|------|------------|
| `flush()` with `force=true` could trigger duplicate saves when nothing changed | The recursion at line 83 only fires when `dirtyRef.current` is still true after the in-flight save completes. Clean state = no recursion. Covered by the "flush-when-clean" test. |
| Multiple validation errors overflow the compact top-bar UI | Render only the first error plus `(+N more)` suffix. Keep `SaveIndicator` layout unchanged. |
| New in-flight tests become timing-sensitive | Use deferred promises + fake timers (existing pattern in `useAutoSave.test.tsx:149-200`). No real debounce timing. |
| `parseErrorMessage` changes could regress existing error handling | Test both `{error}` and `{errors}` shapes explicitly. Non-JSON fallback test prevents silent breakage. |
