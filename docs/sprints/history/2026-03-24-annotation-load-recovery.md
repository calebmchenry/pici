# Sprint 021: Annotation Load Recovery

## Overview

A malformed or unreadable `.pici.json` file currently crashes the entire UI. `annotations.Load()` failures in both `/api/meta` and `/api/annotations` return 500s, and the frontend's `Promise.all()` in `loadImageData()` sends the user to a fatal error panel with no way to view the image. This sprint makes annotation-load failures non-fatal: the image stays visible in read-only mode with a warning, preventing accidental overwrites of broken files.

## Committed Hashes

All documented backlog items in `docs/backlog.md` are complete. This sprint is a **hardening pass** on shipped behavior. The following backlog items are directly affected by the bug being fixed:

- `Image display` (backlog line 15)
- `Load existing annotations` (backlog line 19)
- `Stale dimension warning` (backlog line 20)

Tracking IDs for this sprint:
- `#annotation-load-recovery`
- `#annotation-parse-error-readonly`

## Files to Modify

| File | Change |
|------|--------|
| `internal/annotations/annotations.go` | New `TryLoad()` function returning loaded file + optional error string |
| `internal/server/server.go` | Use `TryLoad()` in `/api/meta` and `GET /api/annotations`; return `annotationLoadError` field instead of 500 |
| `internal/server/server_test.go` | Tests for malformed, empty, wrong-shape, and permission-denied `.pici.json` |
| `web/src/types.ts` | Add `annotationLoadError?: string` to `Meta` |
| `web/src/lib/api.ts` | Add `annotationLoadError?: string` to `AnnotationsResponse` |
| `web/src/app.tsx` | Split `loadError` into `fatalLoadError` + `annotationLoadError`; render image in warning mode |
| `web/src/app.test.tsx` | Tests for recovery rendering, read-only enforcement, and image-switch clearing |

## Implementation Steps

### Phase 1: Non-Fatal Annotation Loading on the Server

1. **Add `TryLoad()` to `internal/annotations/annotations.go`** — wraps `Load()` and returns `(*File, string)` where the string is an optional human-readable error. On parse/read failure, returns an empty `File` (zero-value dimensions, empty annotations slice) plus the error message. On success or file-not-found, returns the loaded file and `""`. This keeps `Load()` unchanged for callers that need strict behavior (e.g., `pici validate`).

2. **Update `/api/meta` handler in `internal/server/server.go:179-184`** — replace `annotations.Load()` with `annotations.TryLoad()`. Always return `200` with image dimensions. Include `annotationLoadError` in the JSON response when non-empty. Set `storedWidth: 0, storedHeight: 0` on failure (this naturally suppresses the stale-dimension warning via the existing guard at `app.tsx:377`).

3. **Update `GET /api/annotations` handler in `internal/server/server.go:211-216`** — same pattern: use `TryLoad()`, return `annotations: []` plus `annotationLoadError` when non-empty.

4. **Preserve existing error behavior** for:
   - Invalid `path` parameter → still 400
   - Image dimension read failures → still 500
   - `PUT /api/annotations` save failures → still 400/500
   - File-not-found → still treated as empty (no warning), editable

### Phase 2: Frontend Contract Changes

1. **`web/src/types.ts`** — add `annotationLoadError?: string` to `Meta`.
2. **`web/src/lib/api.ts`** — add `annotationLoadError?: string` to `AnnotationsResponse`.

### Phase 3: Split Error States in the App

1. **Replace `loadError` state** in `app.tsx:69` with two states:
   - `fatalLoadError: string | null` — meta/session fetch failed entirely
   - `annotationLoadError: string | null` — annotation file is broken but image is fine

2. **Update `resetPerImageState()`** (`app.tsx:112-133`) — clear both error states.

3. **Update `loadImageData()`** (`app.tsx:135-159`) — keep `Promise.all()` but handle the result differently:
   - If either fetch throws (network error, non-200), set `fatalLoadError`
   - If both succeed but either response carries `annotationLoadError`, store that warning separately
   - Set `meta`, `annotations`, and `didLoadInitialData` on success regardless of warning

4. **Update `canEdit`** (`app.tsx:309`) — require `fatalLoadError === null && annotationLoadError === null`.

5. **Update all `loadError` references** — replace with `fatalLoadError` where they gate fatal-path rendering.

### Phase 4: Warning UI

1. **Fatal error panel** (`app.tsx:838-843`) — render only when `fatalLoadError` is set. Update copy to "Unable to load image data" (not just "annotations", since it covers session/meta failures too).

2. **Annotation warning panel** — when `annotationLoadError` is set and `meta` exists, render a non-fatal warning above the workspace: "Existing annotations could not be loaded. The file may be malformed. Editing is disabled to prevent data loss." The image and workspace remain visible below.

3. **Stale warning suppression** — no change needed. The existing guard at `app.tsx:377` (`storedWidth <= 0 || storedHeight <= 0`) handles this because `TryLoad()` returns zero dimensions on failure.

4. **Read-only enforcement** — `canEdit` already gates: canvas click placement, delete shortcuts, arrow-key nudging, comment editing, and autosave flush. Verify no mutation path bypasses `canEdit`.

### Phase 5: Tests

**Server tests** (`internal/server/server_test.go`):

| Test | Assertion |
|------|-----------|
| `TestMetaWithMalformedAnnotationFile` | Malformed JSON → 200 with real dimensions, `storedWidth=0`, `storedHeight=0`, `annotationLoadError` present |
| `TestMetaWithEmptyAnnotationFile` | 0-byte file → 200 with `annotationLoadError` present |
| `TestMetaWithWrongShapeAnnotationFile` | Valid JSON, wrong structure (e.g. `[]`) → 200 with `annotationLoadError` present |
| `TestAnnotationsGetWithMalformedFile` | Malformed JSON → 200, `annotations: []`, `annotationLoadError` present |
| `TestMissingAnnotationFileNotWarning` | File doesn't exist → 200, `annotations: []`, no `annotationLoadError` |

**Frontend tests** (`web/src/app.test.tsx`):

| Test | Assertion |
|------|-----------|
| `renders image with warning when annotations cannot be parsed` | Image visible, warning panel visible, no textarea editable |
| `disables all editing while annotationLoadError is present` | Canvas clicks don't create markers, delete key is inert |
| `does not fire PUT while annotationLoadError is present` | No save requests attempted |
| `stale dimension warning hidden during annotation recovery` | Warning not rendered when `storedWidth=0` |
| `clears warning after switching to healthy image` | Navigate from broken → healthy: warning gone, editing re-enabled |
| `missing annotation file does not trigger warning` | File-not-found → no warning, editing works |

## Definition of Done

- [ ] `annotations.TryLoad()` exists and returns non-fatal errors as strings
- [ ] `/api/meta` returns 200 with `annotationLoadError` when annotation file is malformed/unreadable
- [ ] `/api/annotations` GET returns 200 with empty annotations + `annotationLoadError` when file is malformed
- [ ] Missing annotation file still returns no warning and allows editing (regression guard)
- [ ] Frontend splits fatal load errors from annotation-load warnings
- [ ] Image renders when only annotations fail to load
- [ ] Warning panel displays for broken annotation files (distinct from fatal error panel)
- [ ] All mutation paths blocked when `annotationLoadError` is present (editing, deleting, nudging, saving)
- [ ] No save (`PUT /api/annotations`) attempted while annotation warning is active
- [ ] Stale-dimension warning suppressed during recovery (via `storedWidth=0, storedHeight=0`)
- [ ] Switching to a healthy image clears the warning and re-enables editing
- [ ] `go test ./...` passes
- [ ] `npm test --prefix web` passes
- [ ] `make lint` passes
- [ ] `make build` succeeds

## Risks

| Risk | Mitigation |
|------|------------|
| Returning 200 with empty annotations could let the app overwrite a broken file on save | `canEdit` is false when `annotationLoadError` is set; autosave won't flush; cover with a test asserting no PUT is fired |
| Downgrading all `annotations.Load` errors could hide real issues | Only `TryLoad()` downgrades; `Load()` is unchanged for strict callers like `pici validate`. Permission errors and parse errors are both reported in the warning string |
| Meta and annotations endpoints could disagree about warning state | Both use the same `TryLoad()` call pattern with the same file path |
| Warning persists across image switches | `resetPerImageState()` clears `annotationLoadError`; async state writes gated by `loadRequestIdRef` |
| Fatal error copy ("Unable to load annotations") is too narrow after split | Update copy to "Unable to load image data" to cover session/meta failures |
