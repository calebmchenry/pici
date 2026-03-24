package annotations

import (
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadExisting(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "image.png.pici.json")
	contents := `{
  "$schema": "https://example.com/schema.json",
  "image": "image.png",
  "width": 100,
  "height": 60,
  "annotations": [{"id":"a1","x":12,"y":24,"comment":"note"}]
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("load annotation file: %v", err)
	}

	want := &File{
		Schema: "https://example.com/schema.json",
		Image:  "image.png",
		Width:  100,
		Height: 60,
		Annotations: []Annotation{
			{ID: "a1", X: 12, Y: 24, Comment: "note"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("load mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestLoadMissingReturnsEmpty(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "missing.pici.json")

	got, err := Load(path)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil file")
	}
	if got.Annotations == nil {
		t.Fatal("expected empty annotation slice, got nil")
	}
	if len(got.Annotations) != 0 {
		t.Fatalf("expected 0 annotations, got %d", len(got.Annotations))
	}
}

func TestLoadMalformedReturnsError(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "broken.pici.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed file: %v", err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected error for malformed json")
	}
}

func TestTryLoadMalformedReturnsEmptyFileAndError(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "broken.pici.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed file: %v", err)
	}

	got, loadError := TryLoad(path)
	if got == nil {
		t.Fatal("expected non-nil file")
	}
	if loadError == "" {
		t.Fatal("expected load error")
	}
	if got.Width != 0 || got.Height != 0 {
		t.Fatalf("expected zero dimensions on failure, got %dx%d", got.Width, got.Height)
	}
	if got.Annotations == nil {
		t.Fatal("expected empty annotation slice, got nil")
	}
	if len(got.Annotations) != 0 {
		t.Fatalf("expected no annotations on failure, got %d", len(got.Annotations))
	}
}

func TestTryLoadMissingReturnsNoError(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "missing.pici.json")

	got, loadError := TryLoad(path)
	if got == nil {
		t.Fatal("expected non-nil file")
	}
	if loadError != "" {
		t.Fatalf("expected no error for missing file, got %q", loadError)
	}
	if got.Annotations == nil {
		t.Fatal("expected empty annotation slice, got nil")
	}
	if len(got.Annotations) != 0 {
		t.Fatalf("expected no annotations for missing file, got %d", len(got.Annotations))
	}
}

func TestSaveAndRoundTrip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "target.png.pici.json")

	in := &File{
		Image:  "target.png",
		Width:  320,
		Height: 200,
		Annotations: []Annotation{
			{ID: "n1", X: 5, Y: 6, Comment: "one"},
			{ID: "n2", X: 7, Y: 8, Comment: ""},
		},
	}
	if err := Save(path, in); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}

	var decoded File
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal saved file: %v", err)
	}
	if decoded.Schema != SchemaURL {
		t.Fatalf("expected schema %q, got %q", SchemaURL, decoded.Schema)
	}
	if !reflect.DeepEqual(decoded.Annotations, in.Annotations) {
		t.Fatalf("saved annotations mismatch\ngot:  %#v\nwant: %#v", decoded.Annotations, in.Annotations)
	}

	roundTrip, err := Load(path)
	if err != nil {
		t.Fatalf("load saved file: %v", err)
	}
	if !reflect.DeepEqual(roundTrip, &decoded) {
		t.Fatalf("round trip mismatch\ngot:  %#v\nwant: %#v", roundTrip, decoded)
	}
}

func TestSaveUsesAtomicWritePattern(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "target.png.pici.json")
	file := &File{
		Image:       "target.png",
		Width:       10,
		Height:      10,
		Annotations: []Annotation{},
	}

	if err := Save(path, file); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected annotation file to exist, got %v", err)
	}

	tempMatches, err := filepath.Glob(filepath.Join(dir, "target.png.pici.json.tmp-*"))
	if err != nil {
		t.Fatalf("glob temp files: %v", err)
	}
	if len(tempMatches) != 0 {
		t.Fatalf("expected temp files to be cleaned up, found %v", tempMatches)
	}
}

func TestSaveOverwritesExistingFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "target.png.pici.json")

	first := &File{
		Image:  "target.png",
		Width:  10,
		Height: 10,
		Annotations: []Annotation{
			{ID: "a1", X: 1, Y: 1, Comment: "first"},
		},
	}
	if err := Save(path, first); err != nil {
		t.Fatalf("save first annotation file: %v", err)
	}

	second := &File{
		Image:  "target.png",
		Width:  20,
		Height: 20,
		Annotations: []Annotation{
			{ID: "b1", X: 2, Y: 3, Comment: "second"},
		},
	}
	if err := Save(path, second); err != nil {
		t.Fatalf("save second annotation file: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("load overwritten file: %v", err)
	}

	want := &File{
		Schema:      SchemaURL,
		Image:       second.Image,
		Width:       second.Width,
		Height:      second.Height,
		Annotations: second.Annotations,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("overwrite mismatch\ngot:  %#v\nwant: %#v", got, want)
	}

	tempMatches, err := filepath.Glob(filepath.Join(dir, "target.png.pici.json.tmp-*"))
	if err != nil {
		t.Fatalf("glob temp files: %v", err)
	}
	if len(tempMatches) != 0 {
		t.Fatalf("expected temp files to be cleaned up, found %v", tempMatches)
	}
}

func TestAnnotationPath(t *testing.T) {
	t.Parallel()

	imagePath := filepath.Join("/tmp", "photo.jpg")
	want := filepath.Join("/tmp", "photo.jpg.pici.json")
	if got := AnnotationPath(imagePath); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestOutputAnnotationPathEmpty(t *testing.T) {
	t.Parallel()

	imagePath := filepath.Join("/tmp", "photo.jpg")
	want := AnnotationPath(imagePath)
	if got := OutputAnnotationPath(imagePath, ""); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestOutputAnnotationPathSet(t *testing.T) {
	t.Parallel()

	imagePath := filepath.Join("/tmp", "photo.jpg")
	outDir := filepath.Join("/tmp", "annotations")
	want := filepath.Join(outDir, "photo.jpg.pici.json")
	if got := OutputAnnotationPath(imagePath, outDir); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestOutputAnnotationPathNestedRelativePath(t *testing.T) {
	t.Parallel()

	outDir := filepath.Join("/tmp", "annotations")
	want := filepath.Join(outDir, "sub", "dir", "img.png.pici.json")
	if got := OutputAnnotationPath(filepath.Join("sub", "dir", "img.png"), outDir); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestOutputAnnotationPathAvoidsBasenameCollisions(t *testing.T) {
	t.Parallel()

	outDir := filepath.Join("/tmp", "annotations")
	first := OutputAnnotationPath(filepath.Join("cats", "cover.png"), outDir)
	second := OutputAnnotationPath(filepath.Join("dogs", "cover.png"), outDir)
	if first == second {
		t.Fatalf("expected unique output paths for nested images, got %q", first)
	}
}

func TestSaveCreatesMissingParentDirectories(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "annotations", "target.png.pici.json")

	if err := Save(path, &File{
		Image:       "../../target.png",
		Width:       10,
		Height:      10,
		Annotations: []Annotation{},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected annotation file to exist, got %v", err)
	}
}

func TestRelativeImagePath(t *testing.T) {
	t.Parallel()

	colocatedJSON := filepath.Join("/tmp", "photo.jpg.pici.json")
	colocatedImage := filepath.Join("/tmp", "photo.jpg")
	if got := RelativeImagePath(colocatedJSON, colocatedImage); got != "photo.jpg" {
		t.Fatalf("expected colocated relative path %q, got %q", "photo.jpg", got)
	}

	nestedJSON := filepath.Join("/tmp", "annotations", "photo.jpg.pici.json")
	nestedImage := filepath.Join("/tmp", "images", "photo.jpg")
	if got := RelativeImagePath(nestedJSON, nestedImage); got != "../images/photo.jpg" {
		t.Fatalf("expected nested relative path %q, got %q", "../images/photo.jpg", got)
	}
}

func TestResolveImagePath(t *testing.T) {
	t.Parallel()

	colocatedJSON := filepath.Join("/tmp", "photo.jpg.pici.json")
	if got := ResolveImagePath(colocatedJSON, "photo.jpg"); got != filepath.Join("/tmp", "photo.jpg") {
		t.Fatalf("expected colocated image path %q, got %q", filepath.Join("/tmp", "photo.jpg"), got)
	}

	nestedJSON := filepath.Join("/tmp", "annotations", "photo.jpg.pici.json")
	if got := ResolveImagePath(nestedJSON, "../images/photo.jpg"); got != filepath.Join("/tmp", "images", "photo.jpg") {
		t.Fatalf("expected nested image path %q, got %q", filepath.Join("/tmp", "images", "photo.jpg"), got)
	}
}

func TestImageDimensionsPNGAndJPEG(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	pngPath := filepath.Join(dir, "img.png")
	if err := writePNG(pngPath, 40, 25); err != nil {
		t.Fatalf("write png: %v", err)
	}
	w, h, err := ImageDimensions(pngPath)
	if err != nil {
		t.Fatalf("read png dimensions: %v", err)
	}
	if w != 40 || h != 25 {
		t.Fatalf("expected 40x25, got %dx%d", w, h)
	}

	jpegPath := filepath.Join(dir, "img.jpg")
	if err := writeJPEG(jpegPath, 18, 12); err != nil {
		t.Fatalf("write jpeg: %v", err)
	}
	w, h, err = ImageDimensions(jpegPath)
	if err != nil {
		t.Fatalf("read jpeg dimensions: %v", err)
	}
	if w != 18 || h != 12 {
		t.Fatalf("expected 18x12, got %dx%d", w, h)
	}
}

func writePNG(path string, width int, height int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	img := sampleImage(width, height)
	return png.Encode(file, img)
}

func writeJPEG(path string, width int, height int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	img := sampleImage(width, height)
	return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
}

func sampleImage(width int, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fill := color.RGBA{R: 220, G: 150, B: 90, A: 255}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fill)
		}
	}
	return img
}
