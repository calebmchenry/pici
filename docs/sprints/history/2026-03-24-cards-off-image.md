# Sprint 017: Cards-Off-Image Constrained Layout Hardening

## Overview

Sprint 016 shipped cards-off-image layout with desktop gutter placement and stacked mobile fallback. However, `layoutCommentCards()` still falls back to `placeStackedOutsideImage()` (`web/src/lib/commentLayout.ts:279-303`), which places cards to the right of `canvasBounds` without bounds checking. Combined with the media-query-only stacking decision in `web/src/app.tsx:44-49`, this can push cards off-screen on wide-but-cramped viewports — violating `docs/INTENT.md:64`.

This sprint makes desktop layout failure explicit, introduces geometry-driven forced stacked mode, and promotes stacked CSS rules so they work independent of the `960px` breakpoint.

## Committed Hashes

These are the backlog hashes from `docs/backlog.md` this sprint delivers (hardening/refinement of already-shipped features):

- `#cards-off-image` (`docs/backlog.md:39`) — Cards never render outside canvas bounds; forced stacked fallback when gutters are insufficient.
- `#zoom-controls-off-image` (`docs/backlog.md:29`) — Zoom controls remain off-image in desktop mode and are hidden in forced stacked mode.

Regression guard (not a separately addressed item):
- `#hide-markers-with-comments` (`docs/backlog.md:30`) — Marker visibility must survive layout-mode transitions.

## Files to Modify

| File | Scope |
|---|---|
| `web/src/lib/commentLayout.ts:279-303,305-349` | Remove `placeStackedOutsideImage`. Change `layoutCommentCards` to return `null` when no bounded layout is possible. |
| `web/src/lib/commentLayout.test.ts:54-105` | Update fallback test to expect `null`. Add bounded-placement and zero-gutter tests. |
| `web/src/app.tsx:44-49,78-83,191-214,537-568` | Add `forcedStackedLayout` state. Compute `effectiveStackedLayout`. Consume layout engine `null` result. |
| `web/src/components/ImageCanvas.tsx:56-60,276-289` | Switch zoom/chrome to `effectiveStackedLayout` instead of raw breakpoint boolean. |
| `web/src/style.css:267-283,646-708` | Promote `.floating-card-layer-stacked` and stacked card rules out of `@media (max-width: 960px)` so they activate by class. Keep media query as one trigger. |
| `web/src/app.test.tsx:169-255,455-515,708-873` | Add constrained-desktop, forced-stacked recovery, zoom-control, and marker-visibility regression tests. |

## Implementation Steps

### Phase 1: Layout Engine Contract

1. **Remove `placeStackedOutsideImage`** in `web/src/lib/commentLayout.ts:279-303`. This function unconditionally places cards outside `canvasBounds` — delete it.

2. **Update `layoutCommentCards`** (`web/src/lib/commentLayout.ts:305-349`):
   - Return type: `Record<string, PositionedCard> | null`.
   - If all cards can be placed within `canvasBounds` and outside `imageRect`, return the placement map.
   - If any card cannot be placed within bounds, return `null` (atomic failure — no partial placement).

3. **Update `web/src/lib/commentLayout.test.ts`**:
   - Change the existing fallback test (`54-105`) to expect `null` instead of off-canvas positions.
   - Add test: when every gutter is too small, `layoutCommentCards` returns `null`.
   - Add test: when placement succeeds, every card is inside `canvasBounds` and outside `imageRect`.
   - Add test: zero-gutter canvas (`canvasBounds === imageRect`) returns `null`.

### Phase 2: App State — Forced Stacked Layout

4. **Add state in `web/src/app.tsx`** (near line 83):
   ```ts
   const [forcedStackedLayout, setForcedStackedLayout] = useState(false);
   const effectiveStackedLayout = isStackedLayout || forcedStackedLayout;
   ```
   - Rename existing `isStackedLayout` to `viewportStackedLayout` where clarity helps, but `effectiveStackedLayout` is the value passed to child components and used for rendering decisions.

5. **Update layout effect** (`web/src/app.tsx:537-568`):
   - Only run desktop layout when `viewportStackedLayout` is false.
   - If `layoutCommentCards` returns `null`, call `setForcedStackedLayout(true)` and clear `cardLayout`.
   - If `layoutCommentCards` returns a valid placement, call `setForcedStackedLayout(false)` and update `cardLayout`.
   - On every run of the effect (including after resize), re-attempt desktop layout before deciding — this is the recovery path. `forcedStackedLayout` is reset to `false` when bounded placement succeeds again.

6. **Forced-stacked lifecycle rules**:
   - **Sets**: when `layoutCommentCards` returns `null` and `viewportStackedLayout` is false.
   - **Clears**: when `layoutCommentCards` returns a valid placement on a subsequent run (geometry changed via resize, card deletion, or image switch).
   - **Empty state**: when `cardsInView.length === 0`, the layout effect short-circuits — `forcedStackedLayout` should remain at its current value (no flicker).
   - **Image switch**: `resetPerImageState` should clear `forcedStackedLayout` to `false` so the new image gets a fresh layout attempt.
   - **Sticky behavior**: the forced-stacked decision is made once per layout pass. It does not flicker because recovery only happens when a full layout pass succeeds.

### Phase 3: Component & CSS Updates

7. **Update `web/src/components/ImageCanvas.tsx:56-60,276-289`**:
   - Use `effectiveStackedLayout` (passed as `isStackedLayout` prop) for `zoomEnabled`, root classes, floating-card-layer classes, and zoom-control rendering.
   - No logic changes needed if the app already passes a single boolean — just ensure it's the effective value, not the raw breakpoint.

8. **Promote stacked CSS rules in `web/src/style.css`**:
   - Move `.floating-card-layer-stacked` rules and `.comment-card` stacked variants out of `@media (max-width: 960px)` block (`646-708`).
   - These rules should apply whenever the `.floating-card-layer-stacked` class is present, regardless of viewport width.
   - Keep the `@media (max-width: 960px)` query as one way to trigger the stacked class (via the `viewportStackedLayout` state), but it's no longer the only trigger.
   - Remove the fixed `20rem` right-padding desktop gutter assumption (`267-283`) when forced stacked mode is active — use the `.floating-card-layer-stacked` class to override it.

### Phase 4: Tests

9. **Update `web/src/app.test.tsx`**:
   - **Constrained desktop**: `matchMedia` returns false (wide viewport) but canvas is too narrow for cards — verify forced stacked mode activates.
   - **Recovery**: after forced stacked mode, resize canvas larger — verify desktop layout resumes.
   - **Zero annotations after forced stacked**: delete all cards while in forced stacked mode — verify no crash or flicker.
   - **Zoom controls**: verify zoom controls are visible in desktop mode, hidden in forced stacked mode.
   - **Marker visibility**: toggle hide-comments, then trigger layout mode change — verify markers re-hide correctly after transition.
   - **Image switch**: switch images while in forced stacked mode — verify fresh layout attempt on new image.

### Phase 5: Verification

10. Run all verification commands per `CLAUDE.md`:
    ```
    npm run --prefix web test
    npm run --prefix web build
    make test
    make build
    ```

## Definition of Done

- [ ] `layoutCommentCards` returns `Record<string, PositionedCard> | null` — `null` means no bounded layout possible.
- [ ] `placeStackedOutsideImage` is removed.
- [ ] Cards never render outside `canvasBounds` in desktop mode.
- [ ] No desktop card overlaps the rendered `imageRect`.
- [ ] Forced stacked mode activates when gutters are insufficient, even on viewports wider than `960px`.
- [ ] Forced stacked mode clears when geometry permits desktop layout (resize larger, card deletion, image switch).
- [ ] `resetPerImageState` clears `forcedStackedLayout` to `false`.
- [ ] Zoom controls remain off-image in desktop mode; hidden in stacked/forced-stacked mode.
- [ ] Comment-visibility toggle (`#hide-markers-with-comments`) works correctly after layout-mode transitions.
- [ ] Existing mobile stacked behavior (`@media max-width: 960px`) remains intact.
- [ ] No new external dependencies introduced.
- [ ] `npm run --prefix web test` passes.
- [ ] `npm run --prefix web build` succeeds.
- [ ] `make test` passes.
- [ ] `make build` succeeds.

## Risks

| Risk | Mitigation |
|---|---|
| Layout flickers near the gutter-size cutoff between desktop and stacked. | Forced-stacked is sticky per layout pass. Recovery only happens when a full `layoutCommentCards` pass succeeds. No toggling within a single pass. |
| Zoom state resets when `effectiveStackedLayout` changes because `useZoomPan` clears state when `enabled` becomes false (`web/src/hooks/useZoomPan.ts:323-329`). | Treat forced stacked as a real mode switch. Only trigger when bounded placement genuinely fails. Test zoom state explicitly. |
| CSS specificity conflicts when promoting stacked rules out of the media query. | Promote rules using the existing `.floating-card-layer-stacked` class selector — same specificity, just no longer gated by `@media`. |
| Resize observer fires during layout computation, causing stale geometry. | The layout effect re-runs on geometry changes via its dependency array. Stale reads produce a stale decision that self-corrects on the next observer callback. |
| Tests assume media-query-only stacking and off-canvas fallback positions. | Update tests in Phase 1 (layout engine) before touching production code in Phase 2+. |
