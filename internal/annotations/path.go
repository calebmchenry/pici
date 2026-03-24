package annotations

import (
	"path/filepath"
	"strings"
)

func AnnotationPath(imagePath string) string {
	return imagePath + ".pici.json"
}

func OutputAnnotationPath(imagePath string, outDir string) string {
	if outDir == "" {
		return AnnotationPath(imagePath)
	}

	normalized := filepath.Clean(filepath.FromSlash(imagePath))
	if filepath.IsAbs(normalized) {
		normalized = filepath.Base(normalized)
	}
	return filepath.Join(outDir, normalized+".pici.json")
}

func IsSupportedImageExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return true
	default:
		return false
	}
}

func RelativeImagePath(jsonPath, imagePath string) string {
	rel, err := filepath.Rel(filepath.Dir(jsonPath), imagePath)
	if err != nil {
		return filepath.Base(imagePath)
	}

	return filepath.ToSlash(rel)
}

func ResolveImagePath(jsonPath, relativeImage string) string {
	normalized := filepath.FromSlash(relativeImage)
	if filepath.IsAbs(normalized) {
		return filepath.Clean(normalized)
	}

	return filepath.Clean(filepath.Join(filepath.Dir(jsonPath), normalized))
}
