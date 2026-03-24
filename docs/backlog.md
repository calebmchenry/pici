# Backlog

Unimplemented features from [INTENT.md](./INTENT.md).

## CLI

- [x] **`pici validate <file>`** — Validate a `.pici.json` file against the JSON Schema. Check that required properties exist, the referenced image resolves, and all annotation coordinates are within image bounds. Non-zero exit on failure for CI/hook use.
- [x] **`pici cat <file>`** — Dump annotations to stdout in plain text for quick inspection or piping into AI agent prompts.
- [x] **`pici upgrade`** — Self-upgrade to the latest binary from GitHub releases.
- [x] **`pici annotate` directory mode** — When given a directory, open with a sidebar tree view of images in that directory. Default to current directory when no arguments are given.
- [x] **`pici annotate --out <dir>`** — Save `.pici.json` files to a specified output directory instead of alongside the source image.

## Web App — Core

- [x] **Image display** — Load and render the target image centered on a dark canvas background.
- [x] **Click to annotate** — Clicking on the image places a marker and opens a comment card.
- [x] **Comment editing** — Comment cards with editable text, minimal styling (no heavy borders/shadows).
- [x] **Auto-save with debounce** — Persist annotations automatically on change with a "Saving..." indicator.
- [x] **Load existing annotations** — When opening an image that already has a `.pici.json`, load and display existing annotations.
- [x] **Stale dimension warning** — Warn the user if image dimensions have changed since the last annotation.

## Web App — Interaction

- [x] **Zoom and pan** — Support zoom/pan for large images or small details. Store coordinates in original image space.
- [x] **Marker selection** — Selected marker gets a highlight ring. Hovering a marker highlights its comment card and vice versa.
- [x] **Keyboard shortcuts** — `Escape` to cancel placement, `Delete`/`Backspace` to remove selected annotation, arrow keys to nudge by 1px.
- [x] **Toggle comment visibility** — Icon/button to show/hide all comment cards.
- [x] **Delete annotation** — Small delete icon on each comment card.
- [x] `#zoom-controls-off-image` **Zoom controls outside image** — Move zoom controls off the image. They should live in the surrounding canvas/toolbar area, not overlay the picture.
- [x] `#hide-markers-with-comments` **Hide markers when comments hidden** — The toggle comment visibility button should also hide markers. A freshly placed marker should remain visible until it loses focus, then disappear if the hide toggle is active.

## Web App — Look & Feel

- [x] **Dark UI** — Neutral dark gray background, minimal chrome, no heavy toolbars.
- [x] **Numbered markers** — Small numbered circles (colored dot with 1, 2, 3) in warm orange/coral accent.
- [x] **Pulse animation** — Subtle pulse when a new marker is placed.
- [x] **Smooth transitions** — Markers and cards animate in; overall feel of a lightweight design tool.
- [x] **Card reflow** — Comment cards float near their marker but reflow to avoid overlap and off-screen clipping.
- [x] `#cards-off-image` **Cards outside image** — Comment cards must not overlap the displayed image. Position cards in the surrounding canvas area outside the image bounds.
- [x] **Directory sidebar** — Slim left sidebar with image thumbnails and filenames when opened on a directory.

## Schema & Data

- [x] **`$schema` field in output** — Generated `.pici.json` files include a `"$schema"` field pointing to the schema for editor autocomplete/validation.
- [x] **Schema bundled in binary** — Ship `pici.schema.json` with the binary so `validate` can use it without network access.

## Release & Distribution

- [x] **GoReleaser CI** — Cross-platform binaries built and published to GitHub on version tags.
