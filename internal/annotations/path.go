package annotations

import "path/filepath"

func AnnotationPath(imagePath string) string {
	return imagePath + ".pici.json"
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
