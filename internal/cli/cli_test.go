package cli

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/calebmchenry/pici/internal/server"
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

func TestValidateCommandDirectoryAllValid(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	firstPath := writeCLIAnnotationFixture(t, root, "alpha.png", []annotations.Annotation{
		{ID: "a1", X: 1, Y: 2, Comment: "alpha"},
	})
	secondPath := writeCLIAnnotationFixture(t, root, "nested/bravo.png", []annotations.Annotation{
		{ID: "b1", X: 3, Y: 4, Comment: "bravo"},
	})

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "validate", root)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedFirstHeader := "# " + filepath.ToSlash(firstPath)
	expectedSecondHeader := "# " + filepath.ToSlash(secondPath)
	if !strings.Contains(stdout, expectedFirstHeader) || !strings.Contains(stdout, expectedSecondHeader) {
		t.Fatalf("expected headers for both files\ngot:\n%s", stdout)
	}
	if strings.Count(stdout, "valid") != 2 {
		t.Fatalf("expected two valid lines, got output:\n%s", stdout)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestValidateCommandDirectoryContinuesAfterInvalidFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	validPath := writeCLIAnnotationFixture(t, root, "alpha.png", []annotations.Annotation{
		{ID: "a1", X: 1, Y: 2, Comment: "alpha"},
	})
	invalidPath := filepath.Join(root, "broken.pici.json")
	invalidJSON := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "missing.png",
  "width": "wide",
  "height": 6,
  "annotations": []
}`
	if err := os.WriteFile(invalidPath, []byte(invalidJSON), 0o644); err != nil {
		t.Fatalf("write invalid annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "validate", root)
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}

	if !strings.Contains(stdout, "# "+filepath.ToSlash(validPath)) || !strings.Contains(stdout, "# "+filepath.ToSlash(invalidPath)) {
		t.Fatalf("expected output to include both headers\ngot:\n%s", stdout)
	}
	if !strings.Contains(stdout, "valid") {
		t.Fatalf("expected valid file to still be reported, got:\n%s", stdout)
	}
	if !strings.Contains(stderr, "width") {
		t.Fatalf("expected width validation error, got %q", stderr)
	}
}

func TestValidateCommandDirectoryNoAnnotationFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := writeCLIImage(filepath.Join(root, "photo.png")); err != nil {
		t.Fatalf("write image: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "validate", root)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if strings.TrimSpace(stdout) != "no .pici.json files found" {
		t.Fatalf("unexpected stdout %q", strings.TrimSpace(stdout))
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestValidateCommandMixedFileAndDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeCLIAnnotationFixture(t, root, "alpha.png", []annotations.Annotation{
		{ID: "a1", X: 1, Y: 2, Comment: "alpha"},
	})

	invalidPath := filepath.Join(t.TempDir(), "invalid.pici.json")
	invalidJSON := `{
  "$schema": "https://github.com/calebmchenry/pici/blob/main/pici.schema.json",
  "image": "photo.png",
  "width": "wide",
  "height": 6,
  "annotations": []
}`
	if err := os.WriteFile(invalidPath, []byte(invalidJSON), 0o644); err != nil {
		t.Fatalf("write invalid annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "validate", invalidPath, root)
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}
	if !strings.Contains(stdout, "valid") {
		t.Fatalf("expected valid file in directory to still be processed, got:\n%s", stdout)
	}
	if !strings.Contains(stderr, "width") {
		t.Fatalf("expected invalid file error, got %q", stderr)
	}
}

func TestValidateCommandDirectoryPermissionDeniedWarning(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("permission denied walk behavior is platform-specific")
	}

	root := t.TempDir()
	writeCLIAnnotationFixture(t, root, "alpha.png", []annotations.Annotation{
		{ID: "a1", X: 1, Y: 2, Comment: "alpha"},
	})

	lockedDir := filepath.Join(root, "locked")
	if err := os.MkdirAll(lockedDir, 0o755); err != nil {
		t.Fatalf("create locked dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(lockedDir, "hidden.png")); err != nil {
		t.Fatalf("write hidden image: %v", err)
	}
	if err := os.Chmod(lockedDir, 0o000); err != nil {
		t.Skipf("unable to enforce permission denied directory: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(lockedDir, 0o755)
	})

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "validate", root)
	if err != nil {
		t.Fatalf("expected no error despite permission denied child dir, got %v", err)
	}
	if !strings.Contains(stderr, "warning: skipping") {
		t.Fatalf("expected permission warning, got %q", stderr)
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

func TestCatMarkdownFormat(t *testing.T) {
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
			{ID: "a1", X: 1, Y: 2, Comment: "first"},
			{ID: "a2", X: 4, Y: 5, Comment: "second line\nnext"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "cat", "--format", "markdown", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.Join([]string{
		"# Annotations: " + filepath.ToSlash(jsonPath),
		"",
		"| # | ID | X | Y | Comment |",
		"|---|---|---|---|---|",
		"| 1 | a1 | 1 | 2 | first |",
		"| 2 | a2 | 4 | 5 | second line<br>next |",
		"",
	}, "\n")
	if stdout != expected {
		t.Fatalf("unexpected markdown cat output\ngot:\n%q\nwant:\n%q", stdout, expected)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestCatMarkdownEmptyAnnotations(t *testing.T) {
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
	stdout, stderr, err := executeCommand(cmd, "cat", "--format", "markdown", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expected := strings.Join([]string{
		"# Annotations: " + filepath.ToSlash(jsonPath),
		"",
		"| # | ID | X | Y | Comment |",
		"|---|---|---|---|---|",
		"",
	}, "\n")
	if stdout != expected {
		t.Fatalf("unexpected markdown cat output\ngot:\n%q\nwant:\n%q", stdout, expected)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestCatMarkdownEscapesPipes(t *testing.T) {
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
			{ID: "a1", X: 1, Y: 2, Comment: "left|right"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, _, err := executeCommand(cmd, "cat", "--format", "markdown", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(stdout, "| 1 | a1 | 1 | 2 | left\\|right |") {
		t.Fatalf("expected pipe escaping in markdown output, got:\n%s", stdout)
	}
}

func TestCatInvalidFormat(t *testing.T) {
	t.Parallel()

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "cat", "--format", "bogus", "ignored.pici.json")
	if err == nil {
		t.Fatal("expected invalid format error")
	}
	if !strings.Contains(err.Error(), "unsupported format") {
		t.Fatalf("expected unsupported format error, got %v", err)
	}
}

func TestCatDefaultFormatUnchanged(t *testing.T) {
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
			{ID: "a1", X: 1, Y: 2, Comment: "default output"},
		},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	cmd := NewRootCommand()
	defaultStdout, defaultStderr, err := executeCommand(cmd, "cat", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	cmd = NewRootCommand()
	textStdout, textStderr, err := executeCommand(cmd, "cat", "--format", "text", jsonPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if defaultStdout != textStdout {
		t.Fatalf("expected default text output to remain unchanged\ndefault:\n%q\ntext:\n%q", defaultStdout, textStdout)
	}
	if strings.TrimSpace(defaultStderr) != strings.TrimSpace(textStderr) {
		t.Fatalf("expected matching stderr output\ndefault: %q\ntext: %q", defaultStderr, textStderr)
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

func TestCatCommandDirectoryOutputsHeadersInSortedOrder(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	firstPath := writeCLIAnnotationFixture(t, root, "b.png", []annotations.Annotation{
		{ID: "b1", X: 2, Y: 3, Comment: "bravo"},
	})
	secondPath := writeCLIAnnotationFixture(t, root, "a.png", []annotations.Annotation{
		{ID: "a1", X: 1, Y: 2, Comment: "alpha"},
	})

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "cat", root)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	firstHeader := "# " + filepath.ToSlash(secondPath)
	secondHeader := "# " + filepath.ToSlash(firstPath)
	firstIndex := strings.Index(stdout, firstHeader)
	secondIndex := strings.Index(stdout, secondHeader)
	if firstIndex == -1 || secondIndex == -1 {
		t.Fatalf("expected both headers in output, got:\n%s", stdout)
	}
	if firstIndex >= secondIndex {
		t.Fatalf("expected sorted header order, got:\n%s", stdout)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestCatCommandDirectoryNoAnnotationFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := writeCLIImage(filepath.Join(root, "photo.png")); err != nil {
		t.Fatalf("write image: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "cat", root)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if strings.TrimSpace(stdout) != "no .pici.json files found" {
		t.Fatalf("unexpected stdout %q", strings.TrimSpace(stdout))
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestCatCommandMixedFileAndDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeCLIAnnotationFixture(t, root, "alpha.png", []annotations.Annotation{
		{ID: "a1", X: 1, Y: 2, Comment: "alpha"},
	})

	invalidPath := filepath.Join(t.TempDir(), "invalid.pici.json")
	if err := os.WriteFile(invalidPath, []byte("{not-json"), 0o644); err != nil {
		t.Fatalf("write invalid annotation file: %v", err)
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "cat", invalidPath, root)
	if !errors.Is(err, errCommandFailed) {
		t.Fatalf("expected errCommandFailed, got %v", err)
	}
	if !strings.Contains(stdout, "Image: alpha.png") {
		t.Fatalf("expected directory file output to still be printed, got:\n%s", stdout)
	}
	if !strings.Contains(stderr, "parse annotation file") {
		t.Fatalf("expected parse error for invalid file, got %q", stderr)
	}
}

func TestAnnotateWithNonexistentPath(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		t.Fatal("startServer should not be called for missing target")
		return nil
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		t.Fatal("createListener should not be called for missing target")
		return nil, nil
	}

	missingPath := filepath.Join(t.TempDir(), "missing.png")

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate", missingPath)
	if err == nil {
		t.Fatal("expected error for missing annotate target")
	}
	if !strings.Contains(err.Error(), "target does not exist") {
		t.Fatalf("expected missing-target error, got %v", err)
	}
}

func TestAnnotateWithUnsupportedFileType(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		t.Fatal("startServer should not be called for unsupported file type")
		return nil
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		t.Fatal("createListener should not be called for unsupported file type")
		return nil, nil
	}

	filePath := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(filePath, []byte("not-an-image"), 0o644); err != nil {
		t.Fatalf("write unsupported file: %v", err)
	}

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate", filePath)
	if err == nil {
		t.Fatal("expected error for unsupported file type")
	}
	if !strings.Contains(err.Error(), "unsupported image type") {
		t.Fatalf("expected unsupported-type error, got %v", err)
	}
}

func TestAnnotateNoArgs(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	dir := t.TempDir()
	if err := writeCLIImage(filepath.Join(dir, "b.png")); err != nil {
		t.Fatalf("write image b.png: %v", err)
	}
	if err := writeCLIImage(filepath.Join(dir, "a.png")); err != nil {
		t.Fatalf("write image a.png: %v", err)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("resolve abs dir: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	var gotListenNetwork string
	var gotListenAddress string
	createListener = func(network string, address string) (net.Listener, error) {
		gotListenNetwork = network
		gotListenAddress = address
		return listener, nil
	}

	var gotOptions server.SessionOptions
	startServer = func(gotListener net.Listener, options server.SessionOptions) error {
		if gotListener != listener {
			t.Fatal("expected annotate command to pass the created listener to startServer")
		}
		gotOptions = options
		return nil
	}

	stdout, stderr, err := withWorkingDirectory(absDir, func() (string, string, error) {
		cmd := NewRootCommand()
		return executeCommand(cmd, "annotate")
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotListenNetwork != "tcp" {
		t.Fatalf("expected listen network tcp, got %q", gotListenNetwork)
	}
	if gotListenAddress != "localhost:8080" {
		t.Fatalf("expected listen address localhost:8080, got %q", gotListenAddress)
	}
	if !listener.closed {
		t.Fatal("expected listener to be closed after command returns")
	}
	if gotOptions.Mode != "directory" {
		t.Fatalf("expected directory mode, got %q", gotOptions.Mode)
	}
	assertSamePath(t, absDir, gotOptions.RootDir)
	assertSamePath(t, filepath.Join(absDir, "a.png"), gotOptions.Target)
	if !reflect.DeepEqual(gotOptions.Images, []string{"a.png", "b.png"}) {
		t.Fatalf("expected sorted image list, got %#v", gotOptions.Images)
	}
	if !strings.Contains(stdout, "http://localhost:8080") {
		t.Fatalf("expected localhost URL in output, got %q", stdout)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateWithDirectory(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	root := t.TempDir()
	targetDir := filepath.Join(root, "images")
	if err := os.Mkdir(targetDir, 0o755); err != nil {
		t.Fatalf("create images dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(targetDir, "photo.png")); err != nil {
		t.Fatalf("write image: %v", err)
	}
	absTargetDir, err := filepath.Abs(targetDir)
	if err != nil {
		t.Fatalf("resolve abs target dir: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	var gotListenAddress string
	createListener = func(_ string, address string) (net.Listener, error) {
		gotListenAddress = address
		return listener, nil
	}

	var gotOptions server.SessionOptions
	startServer = func(_ net.Listener, options server.SessionOptions) error {
		gotOptions = options
		return nil
	}

	cmd := NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", targetDir)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if gotListenAddress != "localhost:8080" {
		t.Fatalf("expected listen address localhost:8080, got %q", gotListenAddress)
	}

	if gotOptions.Mode != "directory" {
		t.Fatalf("expected directory mode, got %q", gotOptions.Mode)
	}
	assertSamePath(t, absTargetDir, gotOptions.RootDir)
	assertSamePath(t, filepath.Join(absTargetDir, "photo.png"), gotOptions.Target)
	if !reflect.DeepEqual(gotOptions.Images, []string{"photo.png"}) {
		t.Fatalf("unexpected images: %#v", gotOptions.Images)
	}
}

func TestAnnotateWithDirectoryNoImages(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		t.Fatal("startServer should not be called when no images are found")
		return nil
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		t.Fatal("createListener should not be called when no images are found")
		return nil, nil
	}

	dir := filepath.Join(t.TempDir(), "empty")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("create empty dir: %v", err)
	}

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate", dir)
	if err == nil {
		t.Fatal("expected error for empty directory")
	}
	if !strings.Contains(err.Error(), "no supported images found in directory") {
		t.Fatalf("expected empty directory error, got %v", err)
	}
	if !strings.Contains(err.Error(), "supported extensions") {
		t.Fatalf("expected supported extension list in error, got %v", err)
	}
}

func TestDiscoverDirectoryImagesRecursive(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := writeCLIImage(filepath.Join(root, "root.png")); err != nil {
		t.Fatalf("write root image: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "sub", "deep"), 0o755); err != nil {
		t.Fatalf("create nested dirs: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, "sub", "nested.jpg")); err != nil {
		t.Fatalf("write nested image: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, "sub", "deep", "deep.webp")); err != nil {
		t.Fatalf("write deep image: %v", err)
	}

	got, err := discoverDirectoryImages(root, "")
	if err != nil {
		t.Fatalf("discover images: %v", err)
	}

	want := []string{"root.png", "sub/deep/deep.webp", "sub/nested.jpg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("recursive discovery mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestDiscoverDirectoryImagesSkipsHiddenSymlinkNodeModulesAndOutDir(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	outDir := filepath.Join(root, "annotations")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("create out dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, "visible.png")); err != nil {
		t.Fatalf("write visible image: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".hidden"), 0o755); err != nil {
		t.Fatalf("create hidden dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, ".hidden", "secret.png")); err != nil {
		t.Fatalf("write hidden image: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "node_modules"), 0o755); err != nil {
		t.Fatalf("create node_modules: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, "node_modules", "module.png")); err != nil {
		t.Fatalf("write node_modules image: %v", err)
	}
	if err := writeCLIImage(filepath.Join(outDir, "out.png")); err != nil {
		t.Fatalf("write out-dir image: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatalf("create sub dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, "sub", "keep.png")); err != nil {
		t.Fatalf("write kept image: %v", err)
	}

	symlinkTarget := filepath.Join(root, "symlink-target.png")
	if err := writeCLIImage(symlinkTarget); err != nil {
		t.Fatalf("write symlink target image: %v", err)
	}
	if err := os.Symlink(symlinkTarget, filepath.Join(root, "symlink.png")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	got, err := discoverDirectoryImages(root, outDir)
	if err != nil {
		t.Fatalf("discover images: %v", err)
	}

	want := []string{"sub/keep.png", "symlink-target.png", "visible.png"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("skip rules mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestDiscoverDirectoryImagesRespectsMaxDepth(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	withinDepthDir := root
	for i := 0; i < 9; i++ {
		withinDepthDir = filepath.Join(withinDepthDir, fmt.Sprintf("a%d", i))
		if err := os.Mkdir(withinDepthDir, 0o755); err != nil {
			t.Fatalf("create within-depth dir: %v", err)
		}
	}
	if err := writeCLIImage(filepath.Join(withinDepthDir, "allowed.png")); err != nil {
		t.Fatalf("write allowed image: %v", err)
	}

	beyondDepthDir := filepath.Join(withinDepthDir, "too-deep")
	if err := os.Mkdir(beyondDepthDir, 0o755); err != nil {
		t.Fatalf("create beyond-depth dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(beyondDepthDir, "blocked.png")); err != nil {
		t.Fatalf("write blocked image: %v", err)
	}

	got, err := discoverDirectoryImages(root, "")
	if err != nil {
		t.Fatalf("discover images: %v", err)
	}

	want := []string{
		"a0/a1/a2/a3/a4/a5/a6/a7/a8/allowed.png",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("max depth mismatch\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestAnnotateWithDirectoryOnlyNestedImages(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatalf("create nested dir: %v", err)
	}
	if err := writeCLIImage(filepath.Join(root, "sub", "nested.png")); err != nil {
		t.Fatalf("write nested image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	var gotOptions server.SessionOptions
	startServer = func(_ net.Listener, options server.SessionOptions) error {
		gotOptions = options
		return nil
	}

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate", root)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotOptions.Mode != "directory" {
		t.Fatalf("expected directory mode, got %q", gotOptions.Mode)
	}
	if !reflect.DeepEqual(gotOptions.Images, []string{"sub/nested.png"}) {
		t.Fatalf("expected nested image listing, got %#v", gotOptions.Images)
	}
	assertSamePath(t, filepath.Join(root, "sub", "nested.png"), gotOptions.Target)
}

func TestAnnotateOutDirFlag(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	outDir := filepath.Join(dir, "annotations")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}
	if err := os.Mkdir(outDir, 0o755); err != nil {
		t.Fatalf("create out dir: %v", err)
	}
	absOutDir, err := filepath.Abs(outDir)
	if err != nil {
		t.Fatalf("resolve abs out dir: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	var gotOptions server.SessionOptions
	startServer = func(_ net.Listener, options server.SessionOptions) error {
		gotOptions = options
		return nil
	}

	cmd := NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", "--out", outDir, target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertSamePath(t, absOutDir, gotOptions.OutDir)
}

func TestAnnotateOutDirAcceptsMissing(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}
	missingOutDir := filepath.Join(dir, "missing", "nested")
	absMissingOutDir, err := filepath.Abs(missingOutDir)
	if err != nil {
		t.Fatalf("resolve abs out dir: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	var gotOptions server.SessionOptions
	startServer = func(_ net.Listener, options server.SessionOptions) error {
		gotOptions = options
		return nil
	}

	cmd := NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", "--out", missingOutDir, target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertSamePath(t, absMissingOutDir, gotOptions.OutDir)
}

func TestAnnotateOutDirRejectsExistingFile(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		t.Fatal("startServer should not be called for invalid --out")
		return nil
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		t.Fatal("createListener should not be called for invalid --out")
		return nil, nil
	}

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}
	outPath := filepath.Join(dir, "annotations.json")
	if err := os.WriteFile(outPath, []byte("not-a-directory"), 0o644); err != nil {
		t.Fatalf("write out file: %v", err)
	}

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate", "--out", outPath, target)
	if err == nil {
		t.Fatal("expected out-dir validation error")
	}
	if !strings.Contains(err.Error(), "out path must be a directory") {
		t.Fatalf("expected out-dir error, got %v", err)
	}
}

func TestAnnotateFileStillWorks(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		t.Fatalf("resolve abs target: %v", err)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("resolve abs dir: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	var gotOptions server.SessionOptions
	startServer = func(_ net.Listener, options server.SessionOptions) error {
		gotOptions = options
		return nil
	}

	cmd := NewRootCommand()
	_, _, err = executeCommand(cmd, "annotate", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotOptions.Mode != "file" {
		t.Fatalf("expected file mode, got %q", gotOptions.Mode)
	}
	assertSamePath(t, absDir, gotOptions.RootDir)
	assertSamePath(t, absTarget, gotOptions.Target)
	if len(gotOptions.Images) != 0 {
		t.Fatalf("expected no image listing in file mode, got %#v", gotOptions.Images)
	}
}

func TestAnnotateAcceptsPortZero(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	openBrowser = func(string) error { return nil }

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 43123},
	}
	var gotListenAddress string
	createListener = func(_ string, address string) (net.Listener, error) {
		gotListenAddress = address
		return listener, nil
	}

	var gotListener net.Listener
	startServer = func(providedListener net.Listener, _ server.SessionOptions) error {
		gotListener = providedListener
		return nil
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "annotate", "--port", "0", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if gotListenAddress != "localhost:0" {
		t.Fatalf("expected listen address localhost:0, got %q", gotListenAddress)
	}
	if gotListener != listener {
		t.Fatal("expected startServer to receive the listener created by createListener")
	}
	if !strings.Contains(stdout, "http://localhost:43123") {
		t.Fatalf("expected resolved random port in output, got %q", stdout)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateAutoOpenDirectoryMode(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	configureAutoOpenEnvForTest(t)

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		return nil
	}

	var openedURL string
	openBrowser = func(url string) error {
		openedURL = url
		return nil
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "annotate", dir)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if openedURL != "http://localhost:8080" {
		t.Fatalf("expected auto-open URL to use resolved port, got %q", openedURL)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateAutoOpenFileMode(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	configureAutoOpenEnvForTest(t)

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		return nil
	}

	var openedURL string
	openBrowser = func(url string) error {
		openedURL = url
		return nil
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "annotate", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if openedURL != "http://localhost:8080" {
		t.Fatalf("expected auto-open URL to use resolved port, got %q", openedURL)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateNoOpenSuppressesAutoOpen(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	configureAutoOpenEnvForTest(t)

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		return nil
	}

	calls := 0
	openBrowser = func(_ string) error {
		calls++
		return nil
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "annotate", "--no-open", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if calls != 0 {
		t.Fatalf("expected --no-open to suppress auto-open, got %d calls", calls)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateAutoOpenUsesResolvedPortForPortZero(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	configureAutoOpenEnvForTest(t)

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 43123},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		return nil
	}

	var openedURL string
	openBrowser = func(url string) error {
		openedURL = url
		return nil
	}

	cmd := NewRootCommand()
	_, _, err := executeCommand(cmd, "annotate", "--port", "0", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if openedURL != "http://localhost:43123" {
		t.Fatalf("expected auto-open URL to use listener port, got %q", openedURL)
	}
}

func TestAnnotateAutoOpenFailureWarnsAndContinues(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	configureAutoOpenEnvForTest(t)

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	serverStarted := false
	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		serverStarted = true
		return nil
	}

	openBrowser = func(string) error {
		return errors.New("launcher unavailable")
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "annotate", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !serverStarted {
		t.Fatal("expected server to start even when browser launch fails")
	}
	if !strings.Contains(stderr, "Warning: could not open browser") {
		t.Fatalf("expected launch warning in stderr, got %q", stderr)
	}
	if !strings.Contains(stderr, "launcher unavailable") {
		t.Fatalf("expected underlying launch error in stderr, got %q", stderr)
	}
}

func TestAnnotateAutoOpenSuppressedByCI(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if runtime.GOOS == "linux" {
		t.Setenv("DISPLAY", ":0")
	}
	t.Setenv("CI", "1")

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		return nil
	}

	calls := 0
	openBrowser = func(_ string) error {
		calls++
		return nil
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "annotate", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if calls != 0 {
		t.Fatalf("expected CI to suppress auto-open, got %d calls", calls)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateAutoOpenSuppressedByPiciNoOpen(t *testing.T) {
	originalStartServer := startServer
	originalCreateListener := createListener
	originalOpenBrowser := openBrowser
	t.Cleanup(func() {
		startServer = originalStartServer
		createListener = originalCreateListener
		openBrowser = originalOpenBrowser
	})
	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if runtime.GOOS == "linux" {
		t.Setenv("DISPLAY", ":0")
	}
	t.Setenv("PICI_NO_OPEN", "1")

	dir := t.TempDir()
	target := filepath.Join(dir, "photo.png")
	if err := writeCLIImage(target); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener := &testListener{
		addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
	}
	createListener = func(_ string, _ string) (net.Listener, error) {
		return listener, nil
	}

	startServer = func(_ net.Listener, _ server.SessionOptions) error {
		return nil
	}

	calls := 0
	openBrowser = func(_ string) error {
		calls++
		return nil
	}

	cmd := NewRootCommand()
	_, stderr, err := executeCommand(cmd, "annotate", target)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if calls != 0 {
		t.Fatalf("expected PICI_NO_OPEN=1 to suppress auto-open, got %d calls", calls)
	}
	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}

func TestAnnotateHelpIncludesNoOpenFlag(t *testing.T) {
	cmd := NewRootCommand()
	stdout, _, err := executeCommand(cmd, "annotate", "--help")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(stdout, "--no-open") {
		t.Fatalf("expected --no-open flag in help output, got %q", stdout)
	}
}

func configureAutoOpenEnvForTest(t *testing.T) {
	t.Helper()

	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if runtime.GOOS == "linux" {
		t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	}
}

type testListener struct {
	addr   net.Addr
	closed bool
}

func (listener *testListener) Accept() (net.Conn, error) {
	return nil, errors.New("not implemented")
}

func (listener *testListener) Close() error {
	listener.closed = true
	return nil
}

func (listener *testListener) Addr() net.Addr {
	return listener.addr
}

func withWorkingDirectory(dir string, fn func() (string, string, error)) (string, string, error) {
	originalDir, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	if err := os.Chdir(dir); err != nil {
		return "", "", err
	}
	defer func() {
		_ = os.Chdir(originalDir)
	}()

	return fn()
}

func assertSamePath(t *testing.T, want string, got string) {
	t.Helper()

	wantResolved, err := filepath.EvalSymlinks(want)
	if err != nil {
		wantResolved = filepath.Clean(want)
	}
	gotResolved, err := filepath.EvalSymlinks(got)
	if err != nil {
		gotResolved = filepath.Clean(got)
	}
	if wantResolved != gotResolved {
		t.Fatalf("expected path %q, got %q", want, got)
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

func writeCLIAnnotationFixture(
	t *testing.T,
	root string,
	relativeImagePath string,
	annotationsList []annotations.Annotation,
) string {
	t.Helper()

	imagePath := filepath.Join(root, filepath.FromSlash(relativeImagePath))
	if err := os.MkdirAll(filepath.Dir(imagePath), 0o755); err != nil {
		t.Fatalf("create image fixture directory: %v", err)
	}
	if err := writeCLIImage(imagePath); err != nil {
		t.Fatalf("write image fixture: %v", err)
	}

	annotationPath := annotations.AnnotationPath(imagePath)
	if err := annotations.Save(annotationPath, &annotations.File{
		Image:       filepath.Base(imagePath),
		Width:       8,
		Height:      6,
		Annotations: annotationsList,
	}); err != nil {
		t.Fatalf("save annotation fixture: %v", err)
	}

	return annotationPath
}
