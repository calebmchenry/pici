# Sprint 018: Input Validation Hardening & Request Safety

## Overview

The entire `docs/backlog.md` is complete — every documented feature has shipped. The drafts (`codex-draft.md`) and all three critiques (`claude-critique.md`, `codex-critique.md`, `gemini-critique.md`) converge on the same finding: `docs/drafts/current-item.md` never existed because the backlog picker had no unfinished item to select.

Rather than invent scope, this sprint addresses **real hardening gaps** identified by codebase analysis — specifically, server-side input validation holes and a missing request-body size limit that all three critiques flagged as the kind of work a "post-completion" sprint should deliver.

## Committed Hashes

No new backlog hashes — all items in `docs/backlog.md:7-49` are already complete. This sprint is a **hardening pass** on shipped features. The work touches validation and server surfaces that underpin these delivered items:

- `#cards-off-image` (`docs/backlog.md:39`) — coordinate validation consistency
- `#zoom-controls-off-image` (`docs/backlog.md:29`) — regression guard
- `#hide-markers-with-comments` (`docs/backlog.md:30`) — regression guard

**Backlog status:** All 22 items checked. No `current-item.md` exists or is needed for this hardening sprint.

## Files to Modify

| File | Change |
|------|--------|
| `internal/annotations/validate.go` | Add negative coordinate validation (`x < 0`, `y < 0`). Add `width <= 0` / `height <= 0` rejection. |
| `internal/annotations/validate_test.go` | Add test cases for negative coordinates, zero/negative dimensions. |
| `internal/server/server.go` | Add `http.MaxBytesReader` on the `/api/annotations` PUT handler. |
| `internal/server/server_test.go` | Add test for oversized request body rejection. |

## Implementation Steps

### Phase 1: Negative Coordinate Validation

**Problem:** `validate.go:142-155` checks `x >= width` and `y >= height` (upper bounds) but never checks `x < 0` or `y < 0`. The frontend clamps to `[0, width-1]` in `web/src/lib/coordinates.ts:40-71`, but server-side validation should not rely on the frontend for correctness.

1. In `internal/annotations/validate.go`, inside the annotation loop at line 142, add checks before the existing upper-bound checks:

   ```go
   if annotation.X < 0 {
       result.Errors = append(result.Errors, ValidationError{
           Field:   fmt.Sprintf("annotations[%d].x", i),
           Message: fmt.Sprintf("annotation %q x=%d must not be negative", annotationLabel(annotation, i), annotation.X),
       })
   }
   if annotation.Y < 0 {
       result.Errors = append(result.Errors, ValidationError{
           Field:   fmt.Sprintf("annotations[%d].y", i),
           Message: fmt.Sprintf("annotation %q y=%d must not be negative", annotationLabel(annotation, i), annotation.Y),
       })
   }
   ```

2. Add tests in `internal/annotations/validate_test.go`:
   - **`TestValidateNegativeX`**: annotation with `x: -1` → error on `annotations[0].x`.
   - **`TestValidateNegativeY`**: annotation with `y: -5` → error on `annotations[0].y`.
   - **`TestValidateNegativeXAndY`**: both negative → two errors.
   - Verify existing positive-coordinate tests still pass.

### Phase 2: Zero/Negative Dimension Validation

**Problem:** `validate.go` validates coordinates against `width`/`height` but never checks that dimensions themselves are positive. A file with `width: 0` would make all coordinate checks vacuously pass.

1. In `internal/annotations/validate.go`, after the `LoadStrict` call and duplicate-ID check (around line 110), add:

   ```go
   if file.Width <= 0 {
       result.Errors = append(result.Errors, ValidationError{
           Field:   "width",
           Message: fmt.Sprintf("width must be positive, got %d", file.Width),
       })
   }
   if file.Height <= 0 {
       result.Errors = append(result.Errors, ValidationError{
           Field:   "height",
           Message: fmt.Sprintf("height must be positive, got %d", file.Height),
       })
   }
   if len(result.Errors) > 0 {
       return result
   }
   ```

2. Add tests:
   - **`TestValidateZeroWidth`**: `width: 0` → error on `width`.
   - **`TestValidateNegativeHeight`**: `height: -1` → error on `height`.
   - **`TestValidateZeroDimensionsSkipsCoordinateCheck`**: `width: 0` with annotations → only dimension error, no coordinate errors (early return).

### Phase 3: Request Body Size Limit

**Problem:** `server.go:222` decodes the request body with no size limit. A client can POST an arbitrarily large JSON payload to `/api/annotations`, exhausting server memory.

1. In `internal/server/server.go`, at the top of the `MethodPut` case (line 218), wrap the request body:

   ```go
   const maxBodySize = 10 << 20 // 10 MB
   r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
   ```

2. The existing `json.NewDecoder(r.Body).Decode()` call will return an error when the limit is exceeded, and the existing error handling at line 222-226 will return a 400.

3. Add test in `internal/server/server_test.go`:
   - **`TestAnnotationsPutBodyTooLarge`**: send a PUT with a body exceeding 10 MB → expect `400` status.
   - **`TestAnnotationsPutNormalSize`**: send a PUT with a reasonable body → expect `200` (regression check).

### Phase 4: Verification

Run all verification commands per `CLAUDE.md`:

```
make test
make build
go vet ./...
```

## Tests Needed

| Test | File | Validates |
|------|------|-----------|
| `TestValidateNegativeX` | `internal/annotations/validate_test.go` | `x < 0` rejected |
| `TestValidateNegativeY` | `internal/annotations/validate_test.go` | `y < 0` rejected |
| `TestValidateNegativeXAndY` | `internal/annotations/validate_test.go` | Both negative → two errors |
| `TestValidateZeroWidth` | `internal/annotations/validate_test.go` | `width: 0` rejected |
| `TestValidateNegativeHeight` | `internal/annotations/validate_test.go` | `height: -1` rejected |
| `TestValidateZeroDimensionsSkipsCoordinateCheck` | `internal/annotations/validate_test.go` | Early return before coordinate checks |
| `TestAnnotationsPutBodyTooLarge` | `internal/server/server_test.go` | 10 MB limit enforced |
| `TestAnnotationsPutNormalSize` | `internal/server/server_test.go` | Normal payloads still accepted |

## Definition of Done

- [ ] `pici validate` rejects annotations with negative `x` or `y` coordinates.
- [ ] `pici validate` rejects files with `width <= 0` or `height <= 0`.
- [ ] Zero-dimension files do not produce misleading coordinate errors (early return).
- [ ] The `/api/annotations` PUT endpoint rejects request bodies over 10 MB with a `400` status.
- [ ] Normal-sized annotation saves continue to work.
- [ ] All 8 new tests pass.
- [ ] All existing tests continue to pass.
- [ ] `make test` passes.
- [ ] `make build` succeeds.
- [ ] `go vet ./...` reports no issues.
- [ ] No new external dependencies introduced.

## Risks

| Risk | Mitigation |
|------|------------|
| Negative coordinate check breaks existing files with `uint`-typed fields | Verify the `Annotation` struct uses `int` (signed). If fields are `uint`, negative values are impossible at the Go level and the check is unnecessary — remove it and rely on the JSON schema `minimum: 0` constraint instead. |
| 10 MB body limit too small for images with thousands of annotations | 10 MB allows ~50,000 annotations at ~200 bytes each. Adjust if real usage requires more, but this is a safe default. |
| Dimension validation rejects files saved by older versions | Existing files always have positive dimensions (set from real images). This only catches corruption or hand-edited files. |
