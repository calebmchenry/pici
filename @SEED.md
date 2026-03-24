🍝📸 Pici

A CLI tool for annotating images for AI agent consumption.

The name "pici" looks like "pic" (as in picture) but is actually an Italian pasta dish — so this CLI serves up annotated pictures for AI agents to consume.

Pici produces JSON files that pair an image with a list of annotations, each containing a coordinate on the image and a comment.

Binaries should be released on GitHub, triggered by version tags.

```json
{
  "image": "./relative/path/to/image.png",
  "width": 1920,
  "height": 1080,
  "annotations": [
    { "id": "a1b2c3", "x": 120, "y": 340, "comment": "some comment about this location" },
    { "id": "d4e5f6", "x": 500, "y": 80, "comment": "some other comment" }
  ]
}
```

- `image` - Relative path from the JSON file to the image. Keeps things portable.
- `width`/`height` - Image dimensions at the time of annotation, so coordinates are unambiguous.
- `id` - Short unique ID per annotation for stable references.

The annotation file should be saved alongside the image as `<image-name>.pici.json`.

## CLI

`pici annotate [file|dir]` - Opens the image in a locally served web app where comments can be added. If a directory is provided, it should open with a tree view of images in that directory. With no arguments, defaults to the current directory.

- `--out <dir>` - Directory where `.pici.json` files are saved. Defaults to alongside the source image.
- `--port <n>` - Port for the local web server.

`pici validate <file>` - Validates a single `.pici.json` file against the JSON Schema. Checks that all required properties exist, that the referenced image resolves, and that all annotation coordinates are within the image bounds. Returns a non-zero exit code on failure so it can be used in CI or git hooks.

`pici cat <file>` - Dumps annotations to stdout in a plain text format for quick inspection or piping into AI agent prompts.

`pici upgrade` - Upgrades to the latest binary.

## Annotating Web App

### Behavior

Clicking on the image adds a marker, and a comment card appears near the marker where the user can write a comment. Comments should be editable. Saving should happen automatically with a debounce on change, and there should be a "Saving..." indicator to confirm writes.

The image should support zoom and pan for working with large images or small details. Coordinates should always be stored in original image space, not the zoomed view.

There should be an icon for toggling comment visibility.

Keyboard shortcuts: `Escape` to cancel a marker being placed, `Delete`/`Backspace` to remove a selected annotation, arrow keys to nudge a marker by a pixel.

When opening an image that already has annotations, the existing `.pici.json` should be loaded. If the image dimensions have changed since the last annotation, the app should warn the user that coordinates may be stale.

If the app is opened pointing to a directory, a slim sidebar on the left shows the image list with thumbnails and filenames. Otherwise, the sidebar is hidden.

### Look and Feel

**Layout:** Dark UI with a neutral background (dark gray, not pure black) so the image is the focal point. The image sits centered on a canvas area. Minimal chrome — no heavy toolbars. The save indicator and comment visibility toggle float in a small top bar or corner.

**Markers:** Small numbered circles on the image (colored dot with "1", "2", "3"). A subtle pulse animation when a new marker is placed to confirm the click registered. Selected marker gets a highlight ring. Hovering a marker highlights its corresponding comment card and vice versa.

**Comment cards:** Minimal cards — just the text and a small delete icon, no heavy borders or shadows. Cards float near their marker but reflow to avoid overlapping each other or going off-screen. The active/editing card gets a subtle border color change.

**Color:** A single accent color for markers and interactive elements — a warm orange or coral that stands out on both light and dark images and nods to the pasta theme without being gimmicky.

**Motion:** Smooth transitions throughout — markers and cards animate in rather than popping. The overall feel should be a lightweight design tool, not a developer utility.

**Prior art:** Figma and Google Docs commenting systems are good references.

## JSON Schema

A `pici.schema.json` file should be included in the repo and shipped with the binary. It formally defines the `.pici.json` format.

- `pici validate` uses it internally for validation.
- Generated `.pici.json` files should include a `"$schema"` field pointing to the schema, giving editors like VS Code autocomplete and inline validation.
- AI agents can read the schema to understand the format without needing documentation.

## Technology

The CLI is written in **Go**. The web app is bundled into the binary at compile time using Go's `embed` package, so the entire tool ships as a single binary with no runtime dependencies. The local web server uses Go's `net/http`. The web app frontend uses a lightweight framework (e.g., Preact) or vanilla JS. Cross-platform binaries are built with GoReleaser, triggered by version tags in CI.
