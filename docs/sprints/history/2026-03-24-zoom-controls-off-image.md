# Sprint 016: Cards-Off-Image Layout & Canvas Chrome

## Overview

Move comment cards and zoom controls out of the image viewport so they no longer overlay the picture. Hide markers together with comments when visibility is toggled off, keeping only the active/pending marker visible until its focus lifecycle ends. This sprint closes the three remaining backlog items and includes a minor nudge boundary fix cherry-picked from the polish draft.

## Committed Hashes

| Hash | Backlog Item | Source |
|------|-------------|--------|
| `#zoom-controls-off-image` | Move zoom controls off the image into surrounding canvas chrome | `docs/backlog.md:29` |
| `#hide-markers-with-comments` | Hide markers when comments hidden; active marker stays visible until focus ends | `docs/backlog.md:30` |
| `#cards-off-image` | Comment cards must not overlap the displayed image | `docs/backlog.md:39` |

Additionally, a bugfix from the Gemini draft is included:
- **Nudge boundary fix**: Clamp `nudge` output to `width - 1` / `height - 1` to prevent invalid coordinates.

## Files to Modify

| File | Change |
|------|--------|
| `web/src/lib/coordinates.ts` | Fix `nudge` to clamp to `max - 1` instead of `max`. |
| `web/src/lib/coordinates.test.ts` | Add test that nudge at boundary returns `width - 1` / `height - 1`. |
| `web/src/app.tsx` | Replace `imageBounds` state with a geometry object (canvas bounds + image rect). Derive marker visibility from `commentsVisible` + active/pending/newest state. Pass new geometry contract to `ImageCanvas`. Update layout effect to use rendered image geometry for anchor positions. |
| `web/src/components/ImageCanvas.tsx` | Report rendered image geometry relative to canvas wrapper. Move card layer out of `.image-stage` into a sibling overlay. Relocate `<ZoomControls>` outside the image viewport. Hide settled markers when `commentsVisible` is false (keep active/pending/newest visible). |
| `web/src/lib/commentLayout.ts` | Redesign `layoutCommentCards` to accept canvas bounds + image rect. Place cards in gutter space outside the image. Fallback order: right → left → top → bottom → stacked. No returned card rectangle may intersect `imageRect`. |
| `web/src/lib/commentLayout.test.ts` | Replace "inside image bounds" assumptions with "outside image rect" assertions. Add gutter fallback and no-intersection coverage. |
| `web/src/style.css` | Rework desktop canvas layout so cards and controls live in surrounding gutter/chrome. Remove inverse-zoom card transform (`scale(calc(1 / var(--zoom-scale, 1)))`). Preserve stacked mobile fallback. |
| `web/src/app.test.tsx` | Extend image-geometry test helpers. Add tests for: card placement outside image, marker visibility toggle, active-marker exception, zoom controls outside viewport. |

## Implementation Steps

### Phase 0: Nudge Boundary Fix

1. In `web/src/lib/coordinates.ts`, update `nudge` to clamp X to `[0, width - 1]` and Y to `[0, height - 1]`.
2. Add a test in `web/src/lib/coordinates.test.ts` confirming nudge at the right/bottom edge returns valid coordinates.

### Phase 1: Geometry Contract

1. Replace `imageBounds` state in `web/src/app.tsx` with a geometry object containing:
   - `imageRect`: rendered image position/size relative to the canvas root.
   - `canvasBounds`: full canvas wrapper bounds available for card placement.
2. Update `ImageCanvasProps` and the measurement logic in `web/src/components/ImageCanvas.tsx` so the component reports rendered geometry (not just `offsetWidth`/`offsetHeight`).
3. Geometry updates must fire on zoom, pan, resize, and image switch — not just on initial load.

### Phase 2: Move Cards Outside the Image

1. Redesign `layoutCommentCards` in `web/src/lib/commentLayout.ts`:
   - Accept marker anchors in canvas coordinates, `imageRect`, `canvasBounds`, measured card sizes, and gap settings.
   - Place cards in the nearest gutter outside the image. Fallback order: right → left → top → bottom → stacked.
   - Invariant: no card rectangle intersects `imageRect`.
   - When multiple markers cluster on one edge, stack their cards vertically in the gutter.
2. Move the floating card layer out of `.image-stage` in `ImageCanvas.tsx` into a sibling overlay at the canvas root level.
3. Update the layout effect in `web/src/app.tsx` so anchor positions use `imageRect` geometry.
4. Remove the inverse-zoom card transform from CSS and any `--zoom-scale` plumbing that is no longer needed.
5. Force a layout size cache refresh after repositioning context changes.

### Phase 3: Move Zoom Controls Off the Image

1. Render `<ZoomControls>` outside the image viewport — in canvas chrome adjacent to the image.
2. Rework CSS so zoom controls are positioned in the canvas toolbar/gutter, not absolutely overlaying the image.
3. Verify keyboard zoom shortcuts (`+`, `-`, `0`) still work unchanged.

### Phase 4: Hide Markers With Comments

1. Derive marker visibility from `commentsVisible` plus active state:
   - When `commentsVisible` is false, hide all settled markers.
   - Keep visible: the currently selected annotation, the pending placement, and the newest annotation still in its "just placed" lifecycle.
   - Once that marker loses focus (Escape, click elsewhere, replacement), it disappears too.
2. Hidden markers must also be non-interactive (no pointer events, not keyboard-focusable).
3. **Product decision**: When comments are hidden and the user clicks to place a new annotation, the active marker and its card remain visible. Comments do not auto-unhide. When the marker loses focus, both marker and card disappear if the toggle is still off.

### Phase 5: Cleanup & Stacked Layout Verification

1. Confirm the stacked/mobile fallback (`readStackedLayout()` and responsive CSS rules) still works correctly after the layout refactor. No changes should be needed — the stacked layout is already independent — but verify with a manual check and test.
2. Ensure pointer events pass through the card overlay layer to the image for pan/zoom when not clicking on a card.

## Tests Needed

| Area | Test Case | File |
|------|-----------|------|
| Coordinates | `nudge` at boundary returns `width - 1` / `height - 1` | `web/src/lib/coordinates.test.ts` |
| Layout engine | Cards render outside the image rect, never intersecting it | `web/src/lib/commentLayout.test.ts` |
| Layout engine | Gutter fallback order: right → left → top → bottom → stacked | `web/src/lib/commentLayout.test.ts` |
| Layout engine | Multiple markers on one edge stack vertically in gutter | `web/src/lib/commentLayout.test.ts` |
| App geometry | Geometry updates after zoom/pan, not just initial load | `web/src/app.test.tsx` |
| App placement | Card renders outside image after placing a marker on a zoomed image | `web/src/app.test.tsx` |
| App visibility | Hiding comments hides both cards and settled markers | `web/src/app.test.tsx` |
| App visibility | Active/pending/newest marker stays visible while comments hidden | `web/src/app.test.tsx` |
| App visibility | Active marker disappears after Escape when comments hidden | `web/src/app.test.tsx` |
| App visibility | Hidden markers are non-interactive (no pointer events) | `web/src/app.test.tsx` |
| App controls | Zoom buttons rendered outside `.zoom-viewport`, still functional | `web/src/app.test.tsx` |
| Mobile | Stacked layout still works after refactor | `web/src/app.test.tsx` |

## Definition of Done

- [ ] Comment cards do not overlap the displayed image on desktop; they occupy surrounding canvas gutter space.
- [ ] Zoom controls are rendered outside the image viewport and still work via buttons and keyboard shortcuts (`+`, `-`, `0`).
- [ ] Toggling comment visibility hides both cards and settled markers.
- [ ] Active/pending/newest markers remain visible while comments are hidden, then disappear when focus ends.
- [ ] Hidden markers are non-interactive (no pointer events, not focusable).
- [ ] `nudge` clamps to `width - 1` / `height - 1` (no invalid boundary coordinates).
- [ ] Stacked/mobile layout is unaffected and still usable.
- [ ] Pointer events pass through the card layer to the image for pan/zoom.
- [ ] All existing behaviors from `docs/INTENT.md` remain intact: add marker, edit comment, autosave, hover/selection sync, zoom/pan, keyboard delete/nudge, directory mode.
- [ ] `npm run --prefix web test`, `npm run --prefix web build`, `make test`, and `make build` all pass.

## Risks

| Risk | Mitigation |
|------|-----------|
| **Geometry drift during zoom/pan** — current measurement only tracks image size, not rendered position after transforms. | Measure rendered image rect relative to canvas wrapper whenever zoom/pan state changes, not just on load/resize. |
| **No gutter space on narrow desktop widths** — very wide images or small windows leave no side gutters. | Define explicit fallback order (right → left → top → bottom → stacked). Test the fallback chain. |
| **Stale card measurements after positioning context change** — `ResizeObserver` cache reflects old overlay model. | Clear and recompute cached card sizes when the card layer's positioning context changes. |
| **Marker visibility state fragmentation** — visibility depends on `commentsVisible`, `selectedAnnotationId`, `pendingPlacementId`, `newestAnnotationId`. | Centralize marker visibility in one derived helper function before rendering. |
| **Pointer event interception** — card overlay layer may block pan/zoom gestures on the image. | Set `pointer-events: none` on the overlay, `pointer-events: auto` on individual cards. |
| **Performance during frequent relayout** — zoom/pan triggers geometry updates which trigger card relayout. | Throttle or debounce layout recalculation. Profile to stay under 16ms per frame. |
