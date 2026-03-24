# Sprint 022: Directory Sidebar Hardening & Dead Code Removal

## Committed Hashes

- `#sidebar-active-path-guard`
- `#sidebar-thumbnail-fallback`
- `#remove-orphan-comment-panel`

> **Note:** The backlog (`docs/backlog.md`) is 100% complete. No `docs/drafts/current-item.md` exists. This sprint hardens already-shipped features: `pici annotate` directory mode, directory sidebar, and cards-off-image layout.

## Overview

Three concrete gaps in shipped behavior:

1. **Active image disappears from sidebar.** `toggleFolder` (line 192–202) and `setFolderExpanded` (line 173–190) can collapse ancestor folders of the active image. The `useEffect` at line 106–124 only auto-expands ancestors on `currentPath` change — it doesn't prevent manual collapse.
2. **No thumbnail error fallback.** The `<img>` at line 410–415 has no `onError` handler. Failed thumbnails show browser broken-image chrome.
3. **Dead `CommentPanel.tsx`.** Imported nowhere — orphaned pre-overlay code.

## Files to Modify

| File | Change |
|------|--------|
| `web/src/components/DirectorySidebar.tsx` | Add `canCollapse` guard, thumbnail fallback component |
| `web/src/components/DirectorySidebar.test.tsx` | New tests for guard, keyboard, fallback |
| `web/src/app.test.tsx` | App-level regression for nested active path |
| `web/src/style.css` | Fallback tile class sharing `.sidebar-thumbnail` geometry |
| `web/src/components/CommentPanel.tsx` | Delete |

## Phase 1: Active-Path Collapse Guard (`#sidebar-active-path-guard`)

### Implementation

1. **Extract `canCollapse` predicate.** Derive a memoized `protectedFolders: Set<string>` from `ancestorFolders(props.currentPath)` using `useMemo`. Define `canCollapse(path) => !protectedFolders.has(path)`.

2. **Guard `toggleFolder` (line 192–202).** This is the path used by folder button `onClick` (line 351–354) and `activateItem` → `Enter`/`Space` (line 217–227). Add early return when `!canCollapse(folderPath)`.

3. **Guard `setFolderExpanded` (line 173–190).** This is the path used by `ArrowLeft` (line 298–300). When `expanded === false` and `!canCollapse(folderPath)`, return `current` unchanged.

4. **UX decision:** Protected folders silently ignore collapse — no visual feedback. This is intentional: the guard is narrow (only ancestors of the active image) and users rarely try to collapse the folder they're working in. Non-protected folders collapse normally.

### Tests (`DirectorySidebar.test.tsx`)

| Test | Description |
|------|-------------|
| Click protected ancestor | Clicking a parent folder of active `sub/deep/charlie.png` does not hide the active file |
| Click grandparent | Collapsing a folder 3+ levels up from active image is also a no-op |
| `ArrowLeft` on protected ancestor | Keyboard collapse is a no-op on protected folders |
| `Enter`/`Space` on protected folder | Toggle via `activateItem` is a no-op on protected folders |
| Non-protected folders collapse | Folders not in the active path still expand/collapse normally |
| Re-collapse after path change | After switching `currentPath` to `alpha.png`, previously protected nested folder can collapse again |

### App-level regression (`app.test.tsx`)

One thin test: select a nested image in directory mode, verify it remains visible in the sidebar after selection changes.

## Phase 2: Thumbnail Error Fallback (`#sidebar-thumbnail-fallback`)

### Implementation

1. **Replace raw `<img>` at line 410–415** with a small `ThumbnailImage` component that tracks load failure per file path via local state.

2. **On `onError`:** swap to a fallback `<div>` with class `sidebar-thumbnail sidebar-thumbnail-fallback` — a neutral gray rectangle (`background: #333`) matching the existing 24×24 footprint and border from `.sidebar-thumbnail` (line 141–149). No icon needed.

3. **Accessibility:** Add `aria-hidden="true"` to both the `<img>` and the fallback `<div>`. The file button text is already the accessible label for the row.

4. **CSS addition** in `style.css` after line 149:
   ```css
   .sidebar-thumbnail-fallback {
     display: block;
   }
   ```
   The existing `.sidebar-thumbnail` class already provides width, height, border-radius, background, and border — the fallback inherits all of it.

5. **No retry mechanism.** If a thumbnail fails, the fallback is permanent for that render cycle. This is acceptable — transient failures are rare in a localhost tool and a page refresh recovers.

### Tests (`DirectorySidebar.test.tsx`)

| Test | Description |
|------|-------------|
| Thumbnail success | `<img>` renders with correct `src` URL |
| Thumbnail error fallback | Firing `error` event on `<img>` swaps to fallback `<div>` |
| Fallback preserves selection | After error fallback, clicking the file row still calls `onSelect` |

## Phase 3: Remove Orphaned CommentPanel (`#remove-orphan-comment-panel`)

1. Delete `web/src/components/CommentPanel.tsx` (lines 1–45).
2. No replacement needed — live rendering uses `app.tsx:762–803` and `ImageCanvas.tsx:279–281`.
3. Verified: no imports of `CommentPanel` exist outside its own file.

## Definition of Done

- [ ] `canCollapse` guard prevents collapsing ancestor folders of the active image via click, `ArrowLeft`, `Enter`, and `Space`
- [ ] Non-protected folders expand and collapse normally
- [ ] Guard uses a memoized `protectedFolders` set derived from `currentPath`
- [ ] Failed thumbnail loads render a stable fallback tile matching the 24×24 sidebar geometry
- [ ] Fallback tile and thumbnail `<img>` both have `aria-hidden="true"`
- [ ] `web/src/components/CommentPanel.tsx` is deleted
- [ ] All new sidebar component tests pass
- [ ] App-level directory-mode regression test passes
- [ ] `npm test --prefix web` passes
- [ ] `go test ./...` passes
- [ ] `make build` succeeds

## Risks

| Risk | Mitigation |
|------|------------|
| Silent no-op on protected folder clicks could confuse users | Guard is narrow — only ancestors of active image. Non-protected folders work normally. Test coverage proves both paths. |
| Thumbnail fallback could cause layout jitter | Reuses identical `.sidebar-thumbnail` footprint (24×24, border, background). |
| Deleting `CommentPanel.tsx` could break a stale import | Grep confirms zero external imports. `npm test` and `make build` are required gates. |
