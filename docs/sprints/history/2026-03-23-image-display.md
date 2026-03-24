# Sprint 002: Core Annotation Workflow

## Committed Hashes

These are the exact backlog items from `docs/drafts/current-item.md` contracted for delivery:

- `#image-display`
- `#click-to-annotate`
- `#comment-editing`
- `#auto-save`
- `#load-existing`
- `#stale-dimensions`

## Overview

Deliver the end-to-end single-image annotation workflow. After this sprint, `pici annotate <image>` opens a web UI where the user can view the image, click to place numbered markers, write comments, delete annotations, and have everything auto-saved to a `.pici.json` file. Reopening the same image loads existing annotations. If image dimensions have changed since the last annotation session, the UI warns the user.

Scope is explicitly **single-image only**. Directory mode, zoom/pan, keyboard shortcuts, `--out` flag behavior, and sidebar are deferred.

## Architecture

### New Package: `internal/annotations`

Isolates all annotation file I/O from HTTP concerns.

- **`annotations.go`** — Types: `File` (mirrors `.pici.json` schema), `Annotation`. Functions: `Load(path string) (*File, error)`, `Save(path string, file *File) error`.
- `Load` reads and unmarshals an existing `.pici.json`. Returns a zero-value `File` with empty annotations if the file does not exist. Returns an error for malformed JSON.
- `Save` writes atomically (temp file + `os.Rename`) to prevent corruption on crash. Always includes the `$schema` field.
- **`path.go`** — `AnnotationPath(imagePath string) string` computes `<image-name>.pici.json` alongside the image. `RelativeImagePath(jsonPath, imagePath string) string` computes the relative `image` field value.
- **`dimensions.go`** — `ImageDimensions(imagePath string) (width, height int, err error)` reads image headers (png/jpg/gif/webp via `image.DecodeConfig`). Used to populate `width`/`height` on save and detect staleness on load.

### Server Changes: `internal/server`

Refactor `server.go` to add API routes while preserving embedded static file serving and localhost-only binding.

**New signature:** `Start(port int, target string) error` — `target` is the resolved absolute image path.

**Routes:**

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/api/image` | Serves the target image file with correct MIME type (`http.ServeFile`). |
| `GET` | `/api/meta` | Returns `{"image": "<basename>", "width": N, "height": N, "storedWidth": N, "storedHeight": N}`. Current dimensions from disk; stored dimensions from existing `.pici.json` (0 if none). Frontend compares to detect staleness. |
| `GET` | `/api/annotations` | Returns `{"annotations": [...]}` from the existing `.pici.json`, or `{"annotations": []}` if none exists. Always the same shape. |
| `PUT` | `/api/annotations` | Accepts `{"annotations": [...]}`. Server rebuilds the full `File` struct (computing `image`, `width`, `height`, `$schema` from current state) and calls `annotations.Save`. Returns `200` on success, `500` with `{"error": "..."}` on failure. |
| `GET` | `/*` | Embedded static frontend (existing behavior). |

The server must **not** serve arbitrary files — `/api/image` serves only the resolved target image.

### CLI Changes: `internal/cli/annotate.go`

- Resolve the `target` argument to an absolute path. Validate it exists and is a supported image file (png/jpg/gif/webp).
- Pass `target` to `server.Start(port, target)`.
- The `--out` flag remains accepted and parsed but unused this sprint.

### Frontend: `web/src/`

Replace the placeholder app with the annotation editor. Keep the component count small but extract testable logic into separate modules.

**Files:**

| File | Purpose |
|------|---------|
| `web/src/app.tsx` | Root component. Fetches `/api/meta` and `/api/annotations` on mount. Renders `ImageCanvas` and `CommentPanel`. Manages annotation state. |
| `web/src/components/ImageCanvas.tsx` | Renders the image, numbered markers, and handles click-to-annotate. Converts click coordinates to original image space. |
| `web/src/components/CommentCard.tsx` | Single annotation card: editable text input, delete button, number label. |
| `web/src/components/CommentPanel.tsx` | Right-side panel listing all `CommentCard`s. |
| `web/src/components/SaveIndicator.tsx` | Displays "Saved", "Saving...", or "Error saving" status. |
| `web/src/components/StaleWarning.tsx` | Dismissable banner when stored dimensions differ from current. |
| `web/src/hooks/useAutoSave.ts` | Debounced save hook. Arms only after initial load completes (no spurious rewrite). Fires `PUT /api/annotations` after 800ms of inactivity. Tracks save status. |
| `web/src/lib/coordinates.ts` | `clickToImageCoords(clickX, clickY, renderedRect, naturalWidth, naturalHeight) => {x, y}`. Pure function, unit-testable. |
| `web/src/lib/api.ts` | Typed fetch wrappers for `/api/meta`, `/api/annotations` (GET and PUT). |
| `web/src/types.ts` | `Annotation`, `Meta`, `SaveStatus` TypeScript interfaces. |
| `web/src/style.css` | Dark theme styles, marker appearance, card layout, animations. |

**Coordinate mapping:** `x = Math.round((clickX - rect.left) / rect.width * naturalWidth)`, same for `y`. Coordinates are integers in original image space per schema.

**ID generation:** `crypto.randomUUID()` for new annotations. Existing annotations keep their IDs across load/save cycles.

**Delete:** Each `CommentCard` has a delete icon. Removing an annotation from state triggers auto-save. No new API route needed — `PUT` replaces the full array.

**Marker numbering:** Markers display 1-based index matching their array position. Re-numbered on delete.

### Vite Dev Proxy: `web/vite.config.ts`

Add a proxy so `npm run dev` forwards API calls to the Go server:

```ts
server: {
  proxy: {
    "/api": "http://localhost:8080"
  }
}
```

## Implementation Phases

### Phase 1: Backend — `internal/annotations` package

1. Create `internal/annotations/annotations.go` with `File`, `Annotation` types, `Load`, `Save`.
2. Create `internal/annotations/path.go` with path computation.
3. Create `internal/annotations/dimensions.go` with `ImageDimensions`.
4. Write tests in `internal/annotations/annotations_test.go`: load existing, load missing, load malformed, save + read back, atomic write, relative path computation, dimension reading.

### Phase 2: Backend — Server API routes

1. Refactor `internal/server/server.go`: change `Start` to accept `target string`, set up `http.ServeMux` with API routes + static fallback.
2. Implement `GET /api/image`, `GET /api/meta`, `GET /api/annotations`, `PUT /api/annotations`.
3. Update `internal/cli/annotate.go` to resolve target path and pass to server.
4. Write tests in `internal/server/server_test.go`: each API route (happy path + error), static serving still works, image path traversal blocked, localhost binding preserved.

### Phase 3: Frontend — Core UI

1. Create `types.ts`, `lib/api.ts`, `lib/coordinates.ts`.
2. Create `ImageCanvas`, `CommentCard`, `CommentPanel`, `SaveIndicator`, `StaleWarning` components.
3. Rewrite `app.tsx` to wire everything together.
4. Update `style.css` with dark theme, marker styles (warm orange/coral numbered circles), card styles, pulse animation on new markers, smooth transitions.
5. Add Vite proxy config.

### Phase 4: Frontend — Auto-save & Polish

1. Create `hooks/useAutoSave.ts` with debounce logic, load guard, save status tracking.
2. Wire auto-save into `app.tsx`.
3. Handle save errors: display error state in `SaveIndicator`, do not silently lose data.
4. Handle empty-comment annotations: allow them (comment is an empty string, not invalid per schema).
5. Clicks outside the image (but inside the canvas wrapper) are ignored — only clicks within the `<img>` element register.

## Edge Cases & Rules

- **Initial load must not trigger auto-save.** The auto-save hook arms only after the first user-driven change.
- **No `.pici.json` exists:** `/api/annotations` returns `{"annotations": []}`. First save creates the file.
- **Malformed `.pici.json`:** Server returns `500` with error message. Frontend shows an error state and blocks editing.
- **Save failure (disk full, permissions):** `PUT` returns `500`. Frontend shows "Error saving" in the save indicator. No silent data loss.
- **Image deleted while server running:** `/api/image` returns `404`. Frontend shows the image-unavailable state.
- **Clicks outside image:** Ignored. Only clicks on the `<img>` element itself create annotations.
- **MIME types:** `/api/image` uses `http.ServeFile` which auto-detects content type.
- **`$schema` field:** Always written in saved `.pici.json`. Value: `"https://github.com/calebmchenry/pici/blob/main/pici.schema.json"`.
- **`image` field:** Relative path from the JSON file to the image (just the basename when they are co-located).
- **Localhost-only binding:** `127.0.0.1` must remain the bind address. Any server refactoring must preserve this.

## Testing Strategy

### Go Tests (`go test ./...`)

| Test | File |
|------|------|
| Load existing `.pici.json` | `internal/annotations/annotations_test.go` |
| Load missing file (returns empty) | `internal/annotations/annotations_test.go` |
| Load malformed JSON (returns error) | `internal/annotations/annotations_test.go` |
| Save + read back round-trip | `internal/annotations/annotations_test.go` |
| Atomic write (temp + rename) | `internal/annotations/annotations_test.go` |
| Annotation path computation | `internal/annotations/annotations_test.go` |
| Relative image path computation | `internal/annotations/annotations_test.go` |
| Image dimension reading (png, jpg) | `internal/annotations/annotations_test.go` |
| `GET /api/image` serves correct file | `internal/server/server_test.go` |
| `GET /api/meta` returns dimensions | `internal/server/server_test.go` |
| `GET /api/annotations` with/without existing file | `internal/server/server_test.go` |
| `PUT /api/annotations` saves and returns 200 | `internal/server/server_test.go` |
| Static assets still served | `internal/server/server_test.go` |
| Server binds to localhost only | `internal/server/server_test.go` |
| CLI resolves target and rejects invalid paths | `internal/cli/cli_test.go` |

### Frontend (Manual Verification)

The repo has no frontend test harness. Adding one is out of scope for this sprint. The following are verified manually:

- [ ] Image loads and displays centered on dark background
- [ ] Clicking image places a numbered marker and opens a comment card
- [ ] Editing comment text triggers auto-save after ~800ms
- [ ] "Saving..." indicator appears during save, "Saved" after
- [ ] Reload page — existing annotations load correctly
- [ ] Change image dimensions, reload — stale warning banner appears
- [ ] Delete an annotation via card delete button — auto-saves
- [ ] Markers renumber after deletion
- [ ] Clicks outside image do not create annotations

**Note:** `lib/coordinates.ts` is a pure function suitable for future unit testing when a JS test runner is added.

## Files Summary

| File | Action | Purpose |
|------|--------|---------|
| `internal/annotations/annotations.go` | Create | Types + Load/Save logic |
| `internal/annotations/path.go` | Create | Annotation file path + relative image path |
| `internal/annotations/dimensions.go` | Create | Image dimension reading |
| `internal/annotations/annotations_test.go` | Create | Annotation package tests |
| `internal/server/server.go` | Modify | Add API routes, accept target param |
| `internal/server/server_test.go` | Modify | Add API route tests |
| `internal/cli/annotate.go` | Modify | Resolve target path, pass to server |
| `internal/cli/cli_test.go` | Modify | Update for new annotate behavior |
| `web/vite.config.ts` | Modify | Add dev proxy for `/api` |
| `web/src/types.ts` | Create | TypeScript interfaces |
| `web/src/lib/api.ts` | Create | Fetch wrappers |
| `web/src/lib/coordinates.ts` | Create | Coordinate mapping utility |
| `web/src/hooks/useAutoSave.ts` | Create | Debounced auto-save hook |
| `web/src/components/ImageCanvas.tsx` | Create | Image + marker rendering |
| `web/src/components/CommentCard.tsx` | Create | Single annotation card |
| `web/src/components/CommentPanel.tsx` | Create | Card list panel |
| `web/src/components/SaveIndicator.tsx` | Create | Save status display |
| `web/src/components/StaleWarning.tsx` | Create | Dimension mismatch warning |
| `web/src/app.tsx` | Modify | Full annotation editor |
| `web/src/style.css` | Modify | Dark theme, markers, cards, animations |

## Definition of Done

- [ ] `make build` succeeds (frontend + Go)
- [ ] `go test ./...` passes with all new tests
- [ ] `go vet ./...` reports no issues
- [ ] `pici annotate <image.png>` opens the annotation UI serving the specified image
- [ ] Image displays centered on a dark canvas background (`#image-display`)
- [ ] Clicking the image places a numbered marker and opens a comment card (`#click-to-annotate`)
- [ ] Comment text is editable; delete button removes the annotation (`#comment-editing`)
- [ ] Annotations auto-save with debounce; "Saving..."/"Saved" indicator visible (`#auto-save`)
- [ ] Reopening an annotated image loads and displays existing annotations (`#load-existing`)
- [ ] Stale dimension warning appears when image dimensions differ from stored values (`#stale-dimensions`)
- [ ] Saved `.pici.json` conforms to `pici.schema.json` (includes `$schema`, `image`, `width`, `height`, and valid annotations)
- [ ] `image` field contains the correct relative path from the JSON file to the image
- [ ] Coordinates are stored as integers in original image space
- [ ] Auto-save does not fire during initial annotation load
- [ ] Server binds to `127.0.0.1` only
- [ ] Save errors surface visibly in the UI
- [ ] No `.pici.json` on first open — UI starts with empty annotations, first edit creates the file

## Risks & Mitigations

| Risk | Mitigation |
|------|------------|
| Coordinate mapping drift between rendered and natural image size | Pure function in `coordinates.ts` with explicit formula; manual test with known image dimensions |
| Auto-save race (rapid edits during pending save) | Client-side debounce resets timer on each change; server writes are atomic so partial state cannot persist |
| Spurious save on initial load | Auto-save hook arms only after first user mutation, not on data fetch |
| Server refactor breaks static file serving | Existing server test updated to verify static serving still works |
| Vite proxy misconfiguration breaks dev workflow | Proxy config is minimal (`/api` → localhost:8080); verified manually in Phase 3 |

## Out of Scope

- Directory mode / sidebar
- Zoom and pan
- Keyboard shortcuts (Escape, Delete, arrow nudge)
- `--out` flag behavior
- Marker selection / highlight ring / hover cross-highlighting
- Toggle comment visibility
- Card reflow / overlap avoidance
- Pulse animation refinement beyond basic CSS
- Frontend test harness (JS test runner)
- `pici validate` / `pici cat` implementation
