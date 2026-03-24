package annotations

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/calebmchenry/pici/internal/schema"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationResult struct {
	Errors   []ValidationError `json:"errors"`
	Warnings []ValidationError `json:"warnings"`
}

func (r ValidationResult) IsValid() bool {
	return len(r.Errors) == 0
}

var (
	validationSchemaOnce sync.Once
	cachedSchema         *jsonschema.Schema
	cachedSchemaErr      error
	validationPrinter    = message.NewPrinter(language.English)
)

func LoadStrict(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read annotation file: %w", err)
	}

	var file File
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse annotation file: %w", err)
	}
	if file.Annotations == nil {
		file.Annotations = []Annotation{}
	}

	return &file, nil
}

func Validate(path string) ValidationResult {
	result := ValidationResult{
		Errors:   []ValidationError{},
		Warnings: []ValidationError{},
	}

	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$",
			Message: fmt.Sprintf("read annotation file: %v", err),
		})
		return result
	}

	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$",
			Message: fmt.Sprintf("parse annotation file: %v", err),
		})
		return result
	}

	schema, err := validationSchema()
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$schema",
			Message: fmt.Sprintf("load embedded schema: %v", err),
		})
		return result
	}

	if err := schema.Validate(instance); err != nil {
		result.Errors = append(result.Errors, schemaValidationErrors(err)...)
		return result
	}

	file, err := LoadStrict(path)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$",
			Message: err.Error(),
		})
		return result
	}

	imagePath := ResolveImagePath(path, file.Image)
	return ValidateFile(file, imagePath)
}

func ValidateFile(file *File, imagePath string) ValidationResult {
	result := ValidationResult{
		Errors:   []ValidationError{},
		Warnings: []ValidationError{},
	}

	if file == nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$",
			Message: "annotation file is nil",
		})
		return result
	}

	seenIDs := make(map[string]int, len(file.Annotations))
	for i, annotation := range file.Annotations {
		if firstSeenIndex, ok := seenIDs[annotation.ID]; ok {
			result.Errors = append(result.Errors, ValidationError{
				Field:   fmt.Sprintf("annotations[%d].id", i),
				Message: fmt.Sprintf("duplicate annotation ID %q (first seen at annotations[%d])", annotation.ID, firstSeenIndex),
			})
			continue
		}

		seenIDs[annotation.ID] = i
	}
	if len(result.Errors) > 0 {
		return result
	}
	if file.Width <= 0 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "width",
			Message: fmt.Sprintf("width must be positive, got %d", file.Width),
		})
	}
	if file.Height <= 0 {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "height",
			Message: fmt.Sprintf("height must be positive, got %d", file.Height),
		})
	}
	if len(result.Errors) > 0 {
		return result
	}
	actualWidth, actualHeight, err := ImageDimensions(imagePath)
	if err != nil {
		result.Errors = append(result.Errors, ValidationError{
			Field:   "image",
			Message: fmt.Sprintf("cannot read image %q: %v", imagePath, err),
		})
		return result
	}

	if actualWidth != file.Width || actualHeight != file.Height {
		result.Warnings = append(result.Warnings, ValidationError{
			Field: "dimensions",
			Message: fmt.Sprintf(
				"stored dimensions %dx%d differ from image dimensions %dx%d",
				file.Width,
				file.Height,
				actualWidth,
				actualHeight,
			),
		})
	}

	for i, annotation := range file.Annotations {
		if annotation.X < 0 {
			result.Errors = append(result.Errors, ValidationError{
				Field:   fmt.Sprintf("annotations[%d].x", i),
				Message: fmt.Sprintf("annotation %q x=%d must not be negative", annotationLabel(annotation, i), annotation.X),
			})
		}
		if annotation.Y < 0 {
			result.Errors = append(result.Errors, ValidationError{
				Field:   fmt.Sprintf("annotations[%d].y", i),
				Message: fmt.Sprintf("annotation %q y=%d must not be negative", annotationLabel(annotation, i), annotation.Y),
			})
		}
		if annotation.X >= file.Width {
			result.Errors = append(result.Errors, ValidationError{
				Field:   fmt.Sprintf("annotations[%d].x", i),
				Message: fmt.Sprintf("annotation %q x=%d must be less than width %d", annotationLabel(annotation, i), annotation.X, file.Width),
			})
		}
		if annotation.Y >= file.Height {
			result.Errors = append(result.Errors, ValidationError{
				Field:   fmt.Sprintf("annotations[%d].y", i),
				Message: fmt.Sprintf("annotation %q y=%d must be less than height %d", annotationLabel(annotation, i), annotation.Y, file.Height),
			})
		}
	}

	return result
}

func validationSchema() (*jsonschema.Schema, error) {
	validationSchemaOnce.Do(func() {
		if len(schema.SchemaJSON) == 0 {
			cachedSchemaErr = errors.New("embedded schema is empty")
			return
		}

		schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema.SchemaJSON))
		if err != nil {
			cachedSchemaErr = fmt.Errorf("parse embedded schema: %w", err)
			return
		}

		compiler := jsonschema.NewCompiler()
		if err := compiler.AddResource(SchemaURL, schemaDoc); err != nil {
			cachedSchemaErr = fmt.Errorf("register embedded schema: %w", err)
			return
		}

		cachedSchema, cachedSchemaErr = compiler.Compile(SchemaURL)
		if cachedSchemaErr != nil {
			cachedSchemaErr = fmt.Errorf("compile embedded schema: %w", cachedSchemaErr)
		}
	})

	return cachedSchema, cachedSchemaErr
}

func schemaValidationErrors(err error) []ValidationError {
	var validationErr *jsonschema.ValidationError
	if !errors.As(err, &validationErr) {
		return []ValidationError{{
			Field:   "$",
			Message: err.Error(),
		}}
	}

	issues := collectSchemaValidationErrors(validationErr)
	if len(issues) == 0 {
		return []ValidationError{{
			Field:   "$",
			Message: validationErr.Error(),
		}}
	}

	return issues
}

func collectSchemaValidationErrors(validationErr *jsonschema.ValidationError) []ValidationError {
	if validationErr == nil {
		return nil
	}
	if len(validationErr.Causes) == 0 {
		message := validationErr.ErrorKind.LocalizedString(validationPrinter)
		if message == "" {
			message = validationErr.Error()
		}

		return []ValidationError{{
			Field:   instanceLocationToField(validationErr.InstanceLocation),
			Message: message,
		}}
	}

	var issues []ValidationError
	for _, cause := range validationErr.Causes {
		issues = append(issues, collectSchemaValidationErrors(cause)...)
	}

	return issues
}

func instanceLocationToField(instanceLocation []string) string {
	if len(instanceLocation) == 0 {
		return "$"
	}

	field := ""
	for _, part := range instanceLocation {
		if index, err := strconv.Atoi(part); err == nil {
			field += fmt.Sprintf("[%d]", index)
			continue
		}

		if field == "" {
			field = part
			continue
		}
		field += "." + part
	}

	if field == "" {
		return "$"
	}

	return field
}

func annotationLabel(annotation Annotation, index int) string {
	if annotation.ID != "" {
		return annotation.ID
	}

	return strconv.Itoa(index)
}
