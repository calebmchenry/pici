package annotations

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const SchemaURL = "https://github.com/calebmchenry/pici/blob/main/pici.schema.json"

type File struct {
	Schema      string       `json:"$schema"`
	Image       string       `json:"image"`
	Width       int          `json:"width"`
	Height      int          `json:"height"`
	Annotations []Annotation `json:"annotations"`
}

type Annotation struct {
	ID      string `json:"id"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Comment string `json:"comment"`
}

func TryLoad(path string) (*File, string) {
	loaded, err := Load(path)
	if err == nil {
		return loaded, ""
	}

	return &File{Annotations: []Annotation{}}, err.Error()
}

func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &File{Annotations: []Annotation{}}, nil
	}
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

func Save(path string, file *File) error {
	if file == nil {
		return errors.New("annotation file is nil")
	}

	writeFile := *file
	writeFile.Schema = SchemaURL
	if writeFile.Annotations == nil {
		writeFile.Annotations = []Annotation{}
	}

	data, err := json.MarshalIndent(writeFile, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal annotation file: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	base := filepath.Base(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create annotation directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, base+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp annotation file: %w", err)
	}
	tmpName := tmp.Name()
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp annotation file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp annotation file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp annotation file: %w", err)
	}

	if err := replaceAnnotationFile(tmpName, path); err != nil {
		return fmt.Errorf("replace annotation file: %w", err)
	}

	cleanupTemp = false
	return nil
}
