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

func TestValidateDuplicateIDsFails(t *testing.T) {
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
			{ID: "dup01", X: 2, Y: 3, Comment: "first"},
			{ID: "dup01", X: 6, Y: 7, Comment: "second"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "annotations[1].id", `duplicate annotation ID "dup01"`) {
		t.Fatalf("expected duplicate id error, got %#v", result.Errors)
	}
	if !hasIssue(result.Errors, "annotations[1].id", "first seen at annotations[0]") {
		t.Fatalf("expected duplicate id error to reference first index, got %#v", result.Errors)
	}
}

func TestValidateMultipleDuplicateGroups(t *testing.T) {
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
			{ID: "a1b2c3", X: 1, Y: 1, Comment: "one"},
			{ID: "a1b2c3", X: 2, Y: 2, Comment: "two"},
			{ID: "deadbeef", X: 3, Y: 3, Comment: "three"},
			{ID: "deadbeef", X: 4, Y: 4, Comment: "four"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 2 {
		t.Fatalf("expected two duplicate id errors, got %#v", result.Errors)
	}
	if !hasIssue(result.Errors, "annotations[1].id", `duplicate annotation ID "a1b2c3"`) {
		t.Fatalf("expected first duplicate id error, got %#v", result.Errors)
	}
	if !hasIssue(result.Errors, "annotations[3].id", `duplicate annotation ID "deadbeef"`) {
		t.Fatalf("expected second duplicate id error, got %#v", result.Errors)
	}
}

func TestValidateMixedUUIDAndShortIDsPasses(t *testing.T) {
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
			{ID: "550e8400-e29b-41d4-a716-446655440000", X: 3, Y: 4, Comment: "legacy id"},
			{ID: "a1b2c3", X: 5, Y: 6, Comment: "short id"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 0 {
		t.Fatalf("expected no errors, got %#v", result.Errors)
	}
}

func TestValidateUniqueIDsPasses(t *testing.T) {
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
			{ID: "000001", X: 1, Y: 2, Comment: "one"},
			{ID: "000002", X: 3, Y: 4, Comment: "two"},
			{ID: "000003", X: 5, Y: 6, Comment: "three"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 0 {
		t.Fatalf("expected no errors, got %#v", result.Errors)
	}
}

func TestValidateZeroAnnotationsPasses(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 16, 12); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:       "photo.png",
		Width:       16,
		Height:      12,
		Annotations: []Annotation{},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if len(result.Errors) != 0 {
		t.Fatalf("expected no errors, got %#v", result.Errors)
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

func TestValidateNegativeX(t *testing.T) {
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
			{ID: "a1", X: -1, Y: 3, Comment: "x negative"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "annotations[0].x", "") {
		t.Fatalf("expected negative x error, got %#v", result.Errors)
	}
}

func TestValidateNegativeY(t *testing.T) {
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
			{ID: "a1", X: 3, Y: -5, Comment: "y negative"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "annotations[0].y", "") {
		t.Fatalf("expected negative y error, got %#v", result.Errors)
	}
}

func TestValidateNegativeXAndY(t *testing.T) {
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
			{ID: "a1", X: -1, Y: -5, Comment: "both negative"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "annotations[0].x", "") {
		t.Fatalf("expected negative x error, got %#v", result.Errors)
	}
	if !hasIssue(result.Errors, "annotations[0].y", "") {
		t.Fatalf("expected negative y error, got %#v", result.Errors)
	}
}

func TestValidateZeroWidth(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 12, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:  "photo.png",
		Width:  0,
		Height: 9,
		Annotations: []Annotation{
			{ID: "a1", X: 2, Y: 3, Comment: "zero width"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "width", "") {
		t.Fatalf("expected zero width error, got %#v", result.Errors)
	}
}

func TestValidateNegativeHeight(t *testing.T) {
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
		Height: -1,
		Annotations: []Annotation{
			{ID: "a1", X: 2, Y: 3, Comment: "negative height"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "height", "") {
		t.Fatalf("expected negative height error, got %#v", result.Errors)
	}
}

func TestValidateZeroDimensionsSkipsCoordinateCheck(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 12, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	jsonPath := AnnotationPath(imagePath)
	if err := Save(jsonPath, &File{
		Image:  "photo.png",
		Width:  0,
		Height: 9,
		Annotations: []Annotation{
			{ID: "a1", X: 999, Y: 999, Comment: "would be out of bounds"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	result := Validate(jsonPath)
	if !hasIssue(result.Errors, "width", "") {
		t.Fatalf("expected width error, got %#v", result.Errors)
	}
	if hasIssue(result.Errors, "annotations[0].x", "") {
		t.Fatalf("expected no coordinate x error when dimensions are invalid, got %#v", result.Errors)
	}
	if hasIssue(result.Errors, "annotations[0].y", "") {
		t.Fatalf("expected no coordinate y error when dimensions are invalid, got %#v", result.Errors)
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

func TestValidateFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 16, 12); err != nil {
		t.Fatalf("write image: %v", err)
	}

	tests := []struct {
		name         string
		file         *File
		wantErrors   []ValidationError
		wantWarnings []ValidationError
	}{
		{
			name: "allows empty annotations",
			file: &File{
				Image:       "photo.png",
				Width:       16,
				Height:      12,
				Annotations: []Annotation{},
			},
		},
		{
			name: "rejects duplicate ids",
			file: &File{
				Image:  "photo.png",
				Width:  16,
				Height: 12,
				Annotations: []Annotation{
					{ID: "dup01", X: 1, Y: 1, Comment: "first"},
					{ID: "dup01", X: 2, Y: 2, Comment: "second"},
				},
			},
			wantErrors: []ValidationError{
				{Field: "annotations[1].id", Message: `duplicate annotation ID "dup01"`},
			},
		},
		{
			name: "rejects negative coordinates",
			file: &File{
				Image:  "photo.png",
				Width:  16,
				Height: 12,
				Annotations: []Annotation{
					{ID: "a1", X: -1, Y: -2, Comment: "negative"},
				},
			},
			wantErrors: []ValidationError{
				{Field: "annotations[0].x", Message: "must not be negative"},
				{Field: "annotations[0].y", Message: "must not be negative"},
			},
		},
		{
			name: "rejects out of bounds coordinates",
			file: &File{
				Image:  "photo.png",
				Width:  16,
				Height: 12,
				Annotations: []Annotation{
					{ID: "a1", X: 16, Y: 12, Comment: "boundary"},
				},
			},
			wantErrors: []ValidationError{
				{Field: "annotations[0].x", Message: "must be less than width 16"},
				{Field: "annotations[0].y", Message: "must be less than height 12"},
			},
		},
		{
			name: "rejects zero and negative dimensions",
			file: &File{
				Image:  "photo.png",
				Width:  0,
				Height: -1,
				Annotations: []Annotation{
					{ID: "a1", X: 2, Y: 3, Comment: "invalid dimensions"},
				},
			},
			wantErrors: []ValidationError{
				{Field: "width", Message: "width must be positive"},
				{Field: "height", Message: "height must be positive"},
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := ValidateFile(tc.file, imagePath)
			if len(result.Errors) != len(tc.wantErrors) {
				t.Fatalf("expected %d errors, got %#v", len(tc.wantErrors), result.Errors)
			}
			for _, want := range tc.wantErrors {
				if !hasIssue(result.Errors, want.Field, want.Message) {
					t.Fatalf("expected error %q containing %q, got %#v", want.Field, want.Message, result.Errors)
				}
			}
			if len(result.Warnings) != len(tc.wantWarnings) {
				t.Fatalf("expected %d warnings, got %#v", len(tc.wantWarnings), result.Warnings)
			}
		})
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
