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
