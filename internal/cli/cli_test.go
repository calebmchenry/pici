package cli

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/spf13/cobra"
)

func executeCommand(cmd *cobra.Command, args ...string) (string, string, error) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestRootHelpListsSubcommands(t *testing.T) {
	cmd := NewRootCommand()
	stdout, _, err := executeCommand(cmd, "--help")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for _, subcommand := range []string{"annotate", "validate", "cat", "upgrade"} {
		if !strings.Contains(stdout, subcommand) {
			t.Fatalf("expected help output to contain %q", subcommand)
		}
	}
}

func TestUpgradeSuccess(t *testing.T) {
	originalRunUpgrade := runUpgrade
	t.Cleanup(func() {
		runUpgrade = originalRunUpgrade
	})

	runUpgrade = func(cmd *cobra.Command) error {
		fmt.Fprintln(cmd.OutOrStdout(), "Upgraded pici from v1.0.0 to v1.1.0")
		return nil
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "upgrade")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(stdout, "Upgraded pici from v1.0.0 to v1.1.0") {
		t.Fatalf("expected success message in stdout, got %q", stdout)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestUpgradeFailure(t *testing.T) {
	originalRunUpgrade := runUpgrade
	t.Cleanup(func() {
		runUpgrade = originalRunUpgrade
	})

	runUpgrade = func(cmd *cobra.Command) error {
		fmt.Fprintln(cmd.ErrOrStderr(), "upgrade failed")
		return errCommandFailed
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "upgrade")
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}
	if !strings.Contains(stderr, "upgrade failed") {
		t.Fatalf("expected stderr to contain upgrade failure message, got %q", stderr)
	}
}

func TestValidateCommandValidFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(imagePath); err != nil {
		t.Fatalf("write image: %v", err)
	}
	jsonPath := annotations.AnnotationPath(imagePath)
	if err := annotations.Save(jsonPath, &annotations.File{
		Image:  "photo.png",
		Width:  8,
		Height: 6,
		Annotations: []annotations.Annotation{
			{ID: "a1", X: 1, Y: 2, Comment: "note"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "validate", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(stdout, "valid") {
		t.Fatalf("expected stdout to contain valid, got %q", stdout)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestValidateCommandInvalidFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "invalid.pici.json")
	contents := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "photo.png",
  "width": "wide",
  "height": 6,
  "annotations": []
}`
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "validate", path)
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}
	if !strings.Contains(stderr, "width") {
		t.Fatalf("expected stderr to contain width error, got %q", stderr)
	}
}

func TestValidateCommandMissingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing.pici.json")
	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "validate", path)
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}
	if !strings.Contains(stderr, "read annotation file") {
		t.Fatalf("expected stderr to contain read error, got %q", stderr)
	}
}

func TestCatCommandValidFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(imagePath); err != nil {
		t.Fatalf("write image: %v", err)
	}
	jsonPath := annotations.AnnotationPath(imagePath)
	if err := annotations.Save(jsonPath, &annotations.File{
		Image:  "photo.png",
		Width:  8,
		Height: 6,
		Annotations: []annotations.Annotation{
			{ID: "a1", X: 1, Y: 2, Comment: "first line\nsecond line"},
			{ID: "a2", X: 4, Y: 5, Comment: "second"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "cat", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.Join([]string{
		"Image: photo.png",
		"Dimensions: 8x6",
		"",
		`[a1] (1, 2) first line\nsecond line`,
		"[a2] (4, 5) second",
		"",
	}, "\n")
	if stdout != expected {
		t.Fatalf("unexpected cat output\ngot:\n%q\nwant:\n%q", stdout, expected)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestCatCommandZeroAnnotations(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(imagePath); err != nil {
		t.Fatalf("write image: %v", err)
	}
	jsonPath := annotations.AnnotationPath(imagePath)
	if err := annotations.Save(jsonPath, &annotations.File{
		Image:       "photo.png",
		Width:       8,
		Height:      6,
		Annotations: []annotations.Annotation{},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "cat", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := "Image: photo.png\nDimensions: 8x6\n"
	if stdout != expected {
		t.Fatalf("unexpected cat output\ngot:\n%q\nwant:\n%q", stdout, expected)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestCatCommandMissingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing.pici.json")
	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "cat", path)
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}
	if !strings.Contains(stderr, "read annotation file") {
		t.Fatalf("expected stderr to contain read error, got %q", stderr)
	}
}

func TestAnnotateResolvesTargetAndParsesFlags(t *testing.T) {
	originalStartServer := startServer
	t.Cleanup(func() {
		startServer = originalStartServer
	})

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write test image: %v", err)
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		t.Fatalf("resolve absolute image path: %v", err)
	}

	var gotPort int
	var gotTarget string
	startServer = func(port int, target string) error {
		gotPort = port
		gotTarget = target
		return nil
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "annotate", "--port", "9090", "--out", "./out", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotPort != 9090 {
		t.Fatalf("expected port 9090, got %d", gotPort)
	}
	if gotTarget != absTarget {
		t.Fatalf("expected target %q, got %q", absTarget, gotTarget)
	}

	if !strings.Contains(stdout, "http://localhost:9090") {
		t.Fatalf("expected annotate output to include localhost URL, got %q", stdout)
	}

	if !strings.Contains(stdout, absTarget) {
		t.Fatalf("expected annotate output to include resolved target path, got %q", stdout)
	}

	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateRejectsInvalidTargetPath(t *testing.T) {
	originalStartServer := startServer
	t.Cleanup(func() {
		startServer = originalStartServer
	})

	startServer = func(_ int, _ string) error {
		t.Fatal("startServer should not be called for invalid inputs")
		return nil
	}

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate")
	if err == nil {
		t.Fatal("expected error for missing image argument")
	}
	if !strings.Contains(err.Error(), "accepts 1 arg") {
		t.Fatalf("expected exact arg error, got %v", err)
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.png")
	cmd = NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", missing)
	if err == nil {
		t.Fatal("expected missing file error")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected missing file message, got %v", err)
	}

	subdir := filepath.Join(dir, "images")
	if err := os.Mkdir(subdir, 0o755); err != nil {
		t.Fatalf("create test directory: %v", err)
	}

	cmd = NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", subdir)
	if err == nil {
		t.Fatal("expected directory target error")
	}
	if !strings.Contains(err.Error(), "got directory") {
		t.Fatalf("expected directory error, got %v", err)
	}

	textPath := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(textPath, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write text file: %v", err)
	}

	cmd = NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", textPath)
	if err == nil {
		t.Fatal("expected unsupported file extension error")
	}
	if !strings.Contains(err.Error(), "unsupported image type") {
		t.Fatalf("expected unsupported image error, got %v", err)
	}
}

func writeCLIImage(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	img := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 120, B: 80, A: 255})
		}
	}

	return png.Encode(file, img)
}
