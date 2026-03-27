# pici

A CLI tool for annotating images and managing annotation files.

## `.pici.json` File Format

Annotations are stored in `.pici.json` files alongside their images (e.g. `photo.png` → `photo.png.pici.json`). The format is validated against [`pici.schema.json`](pici.schema.json).

### Example

```json
{
  "$schema": "https://raw.githubusercontent.com/calebmchenry/pici/main/pici.schema.json",
  "image": "sample.png",
  "width": 800,
  "height": 600,
  "annotations": [
    {
      "id": "13f0c8f3-3863-46a9-9daa-3e564c6d99ed",
      "x": 240,
      "y": 239,
      "comment": "This is a test comment"
    },
    {
      "id": "a1b2c3",
      "x": 560,
      "y": 360,
      "comment": ""
    }
  ]
}
```

### Top-level fields

| Field | Type | Description |
|---|---|---|
| `$schema` | string | Schema URL for editor tooling and validation. |
| `image` | string | Relative path from this `.pici.json` file to the image. |
| `width` | integer | Image width in pixels at the time annotations were recorded. |
| `height` | integer | Image height in pixels at the time annotations were recorded. |
| `annotations` | array | Ordered list of annotation objects (may be empty). |

### Annotation object

| Field | Type | Description |
|---|---|---|
| `id` | string | Stable unique identifier for this annotation (UUID or short hex string). |
| `x` | integer | X coordinate in the original image space, 0-indexed from the left edge. |
| `y` | integer | Y coordinate in the original image space, 0-indexed from the top edge. |
| `comment` | string | User-authored text attached to this annotation (may be empty). |

### Coordinate system

Coordinates use the top-left corner as the origin `(0, 0)`. `x` increases to the right, `y` increases downward. Both are in the image's original pixel space — they do not change if the image is displayed at a different size.

### Width and height

`width` and `height` record the image dimensions at annotation time. A mismatch between these values and the current image dimensions on disk is reported as a warning by `pici validate` but does not invalidate the file.

### File placement

By default, pici saves annotation files next to the image:

```
photos/
  vacation.png
  vacation.png.pici.json
```

Use the `--out` flag to write annotation files to a separate directory instead, preserving the relative path structure.

## Development

```sh
make build   # build frontend + Go binary
make test    # run all tests
make lint    # run go vet
make dev     # start frontend dev server
```
