# Sprint 015: Stability & Keyboard Accessibility

## Committed Hashes

The documented backlog (`docs/backlog.md`) is 100% complete. This sprint addresses post-backlog polish work inferred from `docs/INTENT.md` and codebase audit. The following identifiers scope this sprint:

- `#dead-code-cleanup` — Remove unused `printNotImplemented` function and audit `errNotImplemented` for safe removal.
- `#sidebar-keyboard-nav` — Add keyboard navigation to the directory sidebar.
- `#focus-visible-styles` — Add `:focus-visible` indicators to all interactive elements for keyboard-only users.
- `#cli-error-hardening` — Improve error messages in `pici annotate` for edge cases.

## Overview

With all INTENT.md features shipped through Sprint 014, this sprint hardens the codebase by removing dead code, adding keyboard accessibility to the directory sidebar, adding visible focus indicators for keyboard users, and tightening CLI error messages. Scope is intentionally narrow — no new features, no new tooling, no documentation files.

## Files to Modify

| File | Change |
|------|--------|
| `internal/cli/root.go` | Remove `printNotImplemented` (L58-61). Audit whether `errNotImplemented` is still returned by any command; if not, remove it and simplify `Execute()`. |
| `internal/cli/annotate.go` | Improve error message when target is an unreadable file or an empty directory. |
| `internal/cli/cli_test.go` | Add tests for `annotate` with nonexistent path, unsupported image type, and empty directory. |
| `web/src/components/DirectorySidebar.tsx` | Add keyboard navigation: Arrow Up/Down to move focus between items, Enter/Space to select/toggle, Home/End for first/last item. |
| `web/src/components/DirectorySidebar.test.tsx` | Add keyboard navigation tests: arrow movement, boundary behavior, Enter to select, focus isolation from canvas. |
| `web/src/style.css` | Add `:focus-visible` styles for `.sidebar-folder-button`, `.sidebar-file-button`, marker buttons, and top-bar controls. |

## Implementation

### Phase 1: Dead Code Cleanup (`#dead-code-cleanup`)

1. **Audit `errNotImplemented` usage.** Grep all callers. Currently only `printNotImplemented` returns it (root.go:60), and `printNotImplemented` has zero callers. Both are dead code.
2. **Remove `printNotImplemented`** (root.go:58-61).
3. **Remove `errNotImplemented`** (root.go:12) and the `errors.Is(err, errNotImplemented)` check in `Execute()` (root.go:17). The `errCommandFailed` check remains.
4. **Run `make test`** to confirm nothing breaks.

### Phase 2: CLI Error Hardening (`#cli-error-hardening`)

1. **Review `resolveSessionOptions`** in `annotate.go:105-124`. Current error messages are already decent (`"target does not exist"`, `"unsupported image type"`). Improve:
   - When a file exists but can't be read as an image, include the underlying error detail.
   - When a directory contains no images, suggest supported extensions in the error.
2. **Add CLI integration tests** in `cli_test.go`:
   - `pici annotate /nonexistent/path` → error contains "does not exist", exit non-zero.
   - `pici annotate README.md` (unsupported extension) → error contains "unsupported image type".
   - `pici annotate <empty-dir>` → error contains "no supported images found".
3. **Run `make test`.**

### Phase 3: Sidebar Keyboard Navigation (`#sidebar-keyboard-nav`)

1. **Implement roving tabindex** on `DirectorySidebar`:
   - The sidebar `<ul>` gets `role="tree"`. Folder items get `role="treeitem"`. File items get `role="treeitem"`.
   - Track a `focusedIndex` in state. The focused item gets `tabIndex={0}`, all others get `tabIndex={-1}`.
   - `ArrowDown` moves focus to next visible item. `ArrowUp` moves to previous.
   - `Enter` or `Space` on a file calls `onSelect`. On a folder, toggles expand/collapse.
   - `ArrowRight` on a collapsed folder expands it. `ArrowLeft` on an expanded folder collapses it. `ArrowLeft` on a file moves focus to its parent folder.
   - `Home` focuses first item. `End` focuses last visible item.
   - At boundaries (first/last), stop — do not wrap.
2. **Focus isolation:** Sidebar keyboard handlers use `onKeyDown` on the sidebar container, not document-level listeners. This ensures arrow keys only navigate the sidebar when it has focus, preventing conflict with the canvas annotation-nudge shortcuts in `app.tsx`.
3. **Add tests** in `DirectorySidebar.test.tsx`:
   - ArrowDown/ArrowUp cycles through visible items.
   - ArrowDown at last item stays on last item.
   - Enter on file triggers `onSelect`.
   - Enter on folder toggles expansion.
   - ArrowRight expands collapsed folder; ArrowLeft collapses expanded folder.
   - Focus does not leak to canvas handlers.

### Phase 4: Focus Visible Styles (`#focus-visible-styles`)

1. **Add `:focus-visible` rules** to `style.css` for:
   - `.sidebar-folder-button:focus-visible` and `.sidebar-file-button:focus-visible` — 2px accent outline offset.
   - Marker buttons in `ImageCanvas.tsx` — accent ring matching the selection highlight.
   - Top-bar control buttons — subtle outline.
2. **Verify visually** by tabbing through the UI in directory mode.
3. **Run `npm run --prefix web test`.**

## Tests Needed

| Area | Test | File |
|------|------|------|
| CLI | `annotate` with nonexistent path → error + exit 1 | `internal/cli/cli_test.go` |
| CLI | `annotate` with unsupported file → error + exit 1 | `internal/cli/cli_test.go` |
| CLI | `annotate` with empty directory → error + exit 1 | `internal/cli/cli_test.go` |
| Sidebar | ArrowDown/ArrowUp moves focus between visible items | `DirectorySidebar.test.tsx` |
| Sidebar | Boundary: ArrowDown at last item does not wrap | `DirectorySidebar.test.tsx` |
| Sidebar | Enter selects file, toggles folder | `DirectorySidebar.test.tsx` |
| Sidebar | ArrowRight/Left expands/collapses folders | `DirectorySidebar.test.tsx` |
| Sidebar | Arrow keys in sidebar do not trigger canvas nudge | `DirectorySidebar.test.tsx` |

## Definition of Done

- [ ] `printNotImplemented` and `errNotImplemented` are removed from `internal/cli/root.go`.
- [ ] `Execute()` no longer checks for `errNotImplemented`.
- [ ] CLI tests cover `annotate` with nonexistent path, unsupported file, and empty directory.
- [ ] Directory sidebar is navigable via keyboard (Arrow keys, Enter, Home, End).
- [ ] Sidebar arrow keys do not conflict with canvas annotation nudge when sidebar is focused.
- [ ] `:focus-visible` styles exist for sidebar buttons, marker buttons, and top-bar controls.
- [ ] `make test` passes (both `go test ./...` and `npm run --prefix web test`).
- [ ] `make build` succeeds.

## Risks

| Risk | Mitigation |
|------|------------|
| Sidebar keyboard nav conflicts with canvas arrow-key nudge shortcuts | Use component-scoped `onKeyDown` on sidebar container, not document listeners. Canvas nudge only fires when canvas has focus. |
| Roving tabindex complexity with nested tree (folders + files) | Flatten visible items into a computed list for index tracking. Only visible (expanded) items participate in arrow navigation. |
| Removing `errNotImplemented` could break if a future command uses it | Audit confirms zero callers. If a new stub command is added later, it can define its own error or reintroduce the sentinel. |
