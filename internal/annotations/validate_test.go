package annotations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadStrictMissingReturnsError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing.pici.json")
	if _, err := LoadStrict(path); err == nil {
		t.Fatal("expected error for missing file")
	} else if !strings.Contains(err.Error(), "read annotation file") {
		t.Fatalf("expected read annotation file error, got %v", err)
	}
}

func TestLoadStrictMalformedReturnsError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "broken.pici.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed file: %v", err)
	}

	if _, err := LoadStrict(path); err == nil {
		t.Fatal("expected parse error")
	} else if !strings.Contains(err.Error(), "parse annotation file") {
		t.Fatalf("expected parse annotation file error, got %v", err)
	}
}

func TestValidateValidFileHasNoIssues(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 16, 12); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:  "photo.png",
		Width:  16,
		Height: 12,
		Annotations: []Annotation{
			{ID: "a1", X: 4, Y: 6, Comment: "note"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 0 {
		t.Fatalf("expected no errors, got %#v", result.Errors)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("expected no warnings, got %#v", result.Warnings)
	}
}

func TestValidateMissingRequiredFieldReportsSchemaError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing-image.pici.json")
	contents := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "width": 10,
  "height": 10,
  "annotations": []
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	result := Validate(path)
	if !hasIssue(result.Errors, "$", "missing property 'image'") {
		t.Fatalf("expected missing image schema error, got %#v", result.Errors)
	}
}

func TestValidateWrongTypeReportsSchemaError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "wrong-type.pici.json")
	contents := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "photo.png",
  "width": "wide",
  "height": 10,
  "annotations": []
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	result := Validate(path)
	if !hasIssue(result.Errors, "width", "got string, want integer") {
		t.Fatalf("expected width type error, got %#v", result.Errors)
	}
}

func TestValidateImageNotFound(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing-image.pici.json")
	contents := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "missing.png",
  "width": 10,
  "height": 10,
  "annotations": []
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	result := Validate(path)
	if !hasIssue(result.Errors, "image", "cannot read image") {
		t.Fatalf("expected image read error, got %#v", result.Errors)
	}
}

func TestValidateRejectsNonImageFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not an image"), 0o644); err != nil {
		t.Fatalf("write text file: %v", err)
	}

	path := filepath.Join(dir, "annotations.pici.json")
	contents := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "notes.txt",
  "width": 10,
  "height": 10,
  "annotations": []
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	result := Validate(path)
	if !hasIssue(result.Errors, "image", "decode image config") {
		t.Fatalf("expected decode image error, got %#v", result.Errors)
	}
}

func TestValidateRejectsOutOfBoundsCoordinates(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 12, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:  "photo.png",
		Width:  12,
		Height: 9,
		Annotations: []Annotation{
			{ID: "a1", X: 12, Y: 3, Comment: "x out"},
			{ID: "a2", X: 4, Y: 9, Comment: "y out"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "annotations[0].x", `annotation "a1" x=12`) {
		t.Fatalf("expected x bounds error, got %#v", result.Errors)
	}
	if !hasIssue(result.Errors, "annotations[1].y", `annotation "a2" y=9`) {
		t.Fatalf("expected y bounds error, got %#v", result.Errors)
	}
}

func TestValidateNegativeCoordinateFailsSchemaValidation(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "negative-coordinate.pici.json")
	contents := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "photo.png",
  "width": 10,
  "height": 10,
  "annotations": [
    {"id": "a1", "x": -1, "y": 0, "comment": "bad"}
  ]
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	result := Validate(path)
	if !hasIssue(result.Errors, "annotations[0].x", "minimum") {
		t.Fatalf("expected minimum schema error, got %#v", result.Errors)
	}
}

func TestValidateAllowsEmptyAnnotations(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 10, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:       "photo.png",
		Width:       10,
		Height:      10,
		Annotations: []Annotation{},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 0 {
		t.Fatalf("expected no errors, got %#v", result.Errors)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("expected no warnings, got %#v", result.Warnings)
	}
}

func TestValidateCoordinateAtExactBoundsFails(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 8); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:  "photo.png",
		Width:  15,
		Height: 8,
		Annotations: []Annotation{
			{ID: "a1", X: 15, Y: 7, Comment: "x boundary"},
			{ID: "a2", X: 3, Y: 8, Comment: "y boundary"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "annotations[0].x", "must be less than width 15") {
		t.Fatalf("expected x boundary error, got %#v", result.Errors)
	}
	if !hasIssue(result.Errors, "annotations[1].y", "must be less than height 8") {
		t.Fatalf("expected y boundary error, got %#v", result.Errors)
	}
}

func TestValidateDimensionMismatchReturnsWarning(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 20, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:  "photo.png",
		Width:  10,
		Height: 8,
		Annotations: []Annotation{
			{ID: "a1", X: 5, Y: 4, Comment: "still in stored bounds"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 0 {
		t.Fatalf("expected no hard errors, got %#v", result.Errors)
	}
	if !hasIssue(result.Warnings, "dimensions", "stored dimensions 10x8 differ from image dimensions 20x10") {
		t.Fatalf("expected dimension mismatch warning, got %#v", result.Warnings)
	}
}

func TestEmbeddedSchemaIsParseable(t *testing.T) {
	t.Parallel()

	schema, err := validationSchema()
	if err != nil {
		t.Fatalf("expected embedded schema to compile: %v", err)
	}
	if schema == nil {
		t.Fatal("expected non-nil compiled schema")
	}
}

func hasIssue(issues []ValidationError, field string, messageContains string) bool {
	for _, issue := range issues {
		if issue.Field != field {
			continue
		}
		if strings.Contains(issue.Message, messageContains) {
			return true
		}
	}

	return false
}
