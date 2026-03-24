package server

import (
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/calebmchenry/pici/internal/annotations"
)

func TestSessionEndpointFileMode(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 25, 14); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/session")
	if err != nil {
		t.Fatalf("request /api/session: %v", err)
	}
	defer resp.Body.Close()

	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode session payload: %v", err)
	}

	if payload["mode"] != "file" {
		t.Fatalf("expected mode=file, got %#v", payload["mode"])
	}
	if payload["initialImage"] != "photo.png" {
		t.Fatalf("expected initialImage=photo.png, got %#v", payload["initialImage"])
	}
	if _, ok := payload["files"]; ok {
		t.Fatalf("expected files to be omitted in file mode, got %#v", payload["files"])
	}
}

func TestSessionEndpointDirectoryMode(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	alphaPath := filepath.Join(dir, "alpha.png")
	bravoPath := filepath.Join(dir, "bravo.png")
	if err := writePNG(alphaPath, 10, 10); err != nil {
		t.Fatalf("write alpha image: %v", err)
	}
	if err := writePNG(bravoPath, 12, 12); err != nil {
		t.Fatalf("write bravo image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  alphaPath,
		Images:  []string{"alpha.png", "bravo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/session")
	if err != nil {
		t.Fatalf("request /api/session: %v", err)
	}
	defer resp.Body.Close()

	var got struct {
		Mode         string `json:"mode"`
		InitialImage string `json:"initialImage"`
		Files        []struct {
			Name string `json:"name"`
			Path string `json:"path"`
		} `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode session payload: %v", err)
	}

	if got.Mode != "directory" {
		t.Fatalf("expected mode=directory, got %q", got.Mode)
	}
	if got.InitialImage != "alpha.png" {
		t.Fatalf("expected initialImage=alpha.png, got %q", got.InitialImage)
	}
	if len(got.Files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(got.Files))
	}
	if got.Files[0].Name != "alpha.png" || got.Files[0].Path != "alpha.png" {
		t.Fatalf("unexpected first file entry: %#v", got.Files[0])
	}
	if got.Files[1].Name != "bravo.png" || got.Files[1].Path != "bravo.png" {
		t.Fatalf("unexpected second file entry: %#v", got.Files[1])
	}
}

func TestPathAwareImageEndpoint(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	alphaPath := filepath.Join(dir, "alpha.png")
	bravoPath := filepath.Join(dir, "bravo.png")
	if err := writePNG(alphaPath, 20, 8); err != nil {
		t.Fatalf("write alpha image: %v", err)
	}
	if err := writePNG(bravoPath, 41, 17); err != nil {
		t.Fatalf("write bravo image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  alphaPath,
		Images:  []string{"alpha.png", "bravo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/image?path=bravo.png")
	if err != nil {
		t.Fatalf("request /api/image: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	config, _, err := image.DecodeConfig(resp.Body)
	if err != nil {
		t.Fatalf("decode image config: %v", err)
	}
	if config.Width != 41 || config.Height != 17 {
		t.Fatalf("expected 41x17 image, got %dx%d", config.Width, config.Height)
	}
}

func TestPathAwareImageEndpointNestedPath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	nestedDir := filepath.Join(root, "sub", "dir")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatalf("create nested dir: %v", err)
	}
	imagePath := filepath.Join(nestedDir, "nested.png")
	if err := writePNG(imagePath, 33, 21); err != nil {
		t.Fatalf("write nested image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: root,
		Target:  imagePath,
		Images:  []string{"sub/dir/nested.png"},
	})

	resp, err := http.Get(ts.URL + "/api/image?path=sub/dir/nested.png")
	if err != nil {
		t.Fatalf("request /api/image: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	config, _, err := image.DecodeConfig(resp.Body)
	if err != nil {
		t.Fatalf("decode image config: %v", err)
	}
	if config.Width != 33 || config.Height != 21 {
		t.Fatalf("expected 33x21 image, got %dx%d", config.Width, config.Height)
	}
}

func TestThumbnailEndpointReturnsResizedJPEG(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 120, 60); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/thumbnail?path=photo.png")
	if err != nil {
		t.Fatalf("request /api/thumbnail: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "image/jpeg" {
		t.Fatalf("expected image/jpeg content type, got %q", contentType)
	}
	if cacheControl := resp.Header.Get("Cache-Control"); cacheControl != "max-age=3600" {
		t.Fatalf("expected max-age=3600 cache control, got %q", cacheControl)
	}

	config, format, err := image.DecodeConfig(resp.Body)
	if err != nil {
		t.Fatalf("decode thumbnail config: %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("expected jpeg format, got %q", format)
	}
	if config.Width != 48 || config.Height != 24 {
		t.Fatalf("expected resized 48x24 thumbnail, got %dx%d", config.Width, config.Height)
	}
}

func TestThumbnailEndpointTraversalRejection(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/thumbnail?path=../etc/passwd")
	if err != nil {
		t.Fatalf("request /api/thumbnail traversal path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestThumbnailEndpointMissingFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/thumbnail?path=missing.png")
	if err != nil {
		t.Fatalf("request /api/thumbnail missing path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", resp.StatusCode)
	}
}

func TestThumbnailEndpointRejectsNonImageExtension(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}
	textPath := filepath.Join(dir, "readme.txt")
	if err := os.WriteFile(textPath, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write readme: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/thumbnail?path=readme.txt")
	if err != nil {
		t.Fatalf("request /api/thumbnail unsupported path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestThumbnailEndpointSymlinkTraversalRejection(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	outsideDir := t.TempDir()

	imagePath := filepath.Join(root, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write root image: %v", err)
	}
	outsideImage := filepath.Join(outsideDir, "outside.png")
	if err := writePNG(outsideImage, 30, 18); err != nil {
		t.Fatalf("write outside image: %v", err)
	}

	linkPath := filepath.Join(root, "escape.png")
	if err := os.Symlink(outsideImage, linkPath); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: root,
		Target:  imagePath,
		Images:  []string{"photo.png", "escape.png"},
	})

	resp, err := http.Get(ts.URL + "/api/thumbnail?path=escape.png")
	if err != nil {
		t.Fatalf("request /api/thumbnail for symlink path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestThumbnailEndpointDecodeFailureReturnsServerError(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	brokenPath := filepath.Join(dir, "broken.png")
	if err := os.WriteFile(brokenPath, []byte("not-an-image"), 0o644); err != nil {
		t.Fatalf("write broken image file: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png", "broken.png"},
	})

	resp, err := http.Get(ts.URL + "/api/thumbnail?path=broken.png")
	if err != nil {
		t.Fatalf("request /api/thumbnail broken image: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", resp.StatusCode)
	}
}

func TestPathAwareMetaEndpoint(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	alphaPath := filepath.Join(dir, "alpha.png")
	bravoPath := filepath.Join(dir, "bravo.png")
	if err := writePNG(alphaPath, 20, 8); err != nil {
		t.Fatalf("write alpha image: %v", err)
	}
	if err := writePNG(bravoPath, 44, 18); err != nil {
		t.Fatalf("write bravo image: %v", err)
	}

	if err := annotations.Save(annotations.AnnotationPath(bravoPath), &annotations.File{
		Image:       "bravo.png",
		Width:       5,
		Height:      6,
		Annotations: []annotations.Annotation{},
	}); err != nil {
		t.Fatalf("save annotations: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  alphaPath,
		Images:  []string{"alpha.png", "bravo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/meta?path=bravo.png")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got struct {
		Image        string `json:"image"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		StoredWidth  int    `json:"storedWidth"`
		StoredHeight int    `json:"storedHeight"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta payload: %v", err)
	}

	if got.Image != "bravo.png" {
		t.Fatalf("expected image=bravo.png, got %q", got.Image)
	}
	if got.Width != 44 || got.Height != 18 {
		t.Fatalf("expected width/height 44x18, got %dx%d", got.Width, got.Height)
	}
	if got.StoredWidth != 5 || got.StoredHeight != 6 {
		t.Fatalf("expected stored dimensions 5x6, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
}

func TestMetaWithMalformedAnnotationFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 37, 19); err != nil {
		t.Fatalf("write image: %v", err)
	}

	annotationPath := annotations.AnnotationPath(imagePath)
	if err := os.WriteFile(annotationPath, []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed annotation file: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got struct {
		Width               int    `json:"width"`
		Height              int    `json:"height"`
		StoredWidth         int    `json:"storedWidth"`
		StoredHeight        int    `json:"storedHeight"`
		AnnotationLoadError string `json:"annotationLoadError"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta response: %v", err)
	}

	if got.Width != 37 || got.Height != 19 {
		t.Fatalf("expected image dimensions 37x19, got %dx%d", got.Width, got.Height)
	}
	if got.StoredWidth != 0 || got.StoredHeight != 0 {
		t.Fatalf("expected stored dimensions 0x0 on annotation load failure, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
	if got.AnnotationLoadError == "" {
		t.Fatal("expected annotationLoadError for malformed annotation file")
	}
}

func TestMetaWithEmptyAnnotationFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 31, 17); err != nil {
		t.Fatalf("write image: %v", err)
	}

	annotationPath := annotations.AnnotationPath(imagePath)
	if err := os.WriteFile(annotationPath, []byte{}, 0o644); err != nil {
		t.Fatalf("write empty annotation file: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got struct {
		StoredWidth         int    `json:"storedWidth"`
		StoredHeight        int    `json:"storedHeight"`
		AnnotationLoadError string `json:"annotationLoadError"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta response: %v", err)
	}

	if got.StoredWidth != 0 || got.StoredHeight != 0 {
		t.Fatalf("expected stored dimensions 0x0 on annotation load failure, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
	if got.AnnotationLoadError == "" {
		t.Fatal("expected annotationLoadError for empty annotation file")
	}
}

func TestMetaWithWrongShapeAnnotationFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 29, 13); err != nil {
		t.Fatalf("write image: %v", err)
	}

	annotationPath := annotations.AnnotationPath(imagePath)
	if err := os.WriteFile(annotationPath, []byte("[]"), 0o644); err != nil {
		t.Fatalf("write wrong-shape annotation file: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got struct {
		StoredWidth         int    `json:"storedWidth"`
		StoredHeight        int    `json:"storedHeight"`
		AnnotationLoadError string `json:"annotationLoadError"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta response: %v", err)
	}

	if got.StoredWidth != 0 || got.StoredHeight != 0 {
		t.Fatalf("expected stored dimensions 0x0 on annotation load failure, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
	if got.AnnotationLoadError == "" {
		t.Fatal("expected annotationLoadError for wrong-shape annotation file")
	}
}

func TestMetaWithPermissionDeniedAnnotationFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission semantics differ on windows")
	}

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 23, 11); err != nil {
		t.Fatalf("write image: %v", err)
	}

	annotationPath := annotations.AnnotationPath(imagePath)
	if err := os.WriteFile(annotationPath, []byte(`{"annotations":[]}`), 0o644); err != nil {
		t.Fatalf("write annotation file: %v", err)
	}
	if err := os.Chmod(annotationPath, 0o000); err != nil {
		t.Fatalf("chmod annotation file: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(annotationPath, 0o644)
	})

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got struct {
		StoredWidth         int    `json:"storedWidth"`
		StoredHeight        int    `json:"storedHeight"`
		AnnotationLoadError string `json:"annotationLoadError"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta response: %v", err)
	}

	if got.AnnotationLoadError == "" {
		t.Skip("could not reproduce permission denied in this environment")
	}
	if !strings.Contains(strings.ToLower(got.AnnotationLoadError), "permission") {
		t.Fatalf("expected permission error, got %q", got.AnnotationLoadError)
	}
	if got.StoredWidth != 0 || got.StoredHeight != 0 {
		t.Fatalf("expected stored dimensions 0x0 on annotation load failure, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
}

func TestAnnotationsGetWithMalformedFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 37, 19); err != nil {
		t.Fatalf("write image: %v", err)
	}

	annotationPath := annotations.AnnotationPath(imagePath)
	if err := os.WriteFile(annotationPath, []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed annotation file: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/annotations")
	if err != nil {
		t.Fatalf("request /api/annotations: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got struct {
		Annotations         []annotations.Annotation `json:"annotations"`
		AnnotationLoadError string                   `json:"annotationLoadError"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode annotations response: %v", err)
	}

	if len(got.Annotations) != 0 {
		t.Fatalf("expected empty annotations on load failure, got %#v", got.Annotations)
	}
	if got.AnnotationLoadError == "" {
		t.Fatal("expected annotationLoadError for malformed annotation file")
	}
}

func TestMissingAnnotationFileNotWarning(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 37, 19); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/api/annotations")
	if err != nil {
		t.Fatalf("request /api/annotations: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var got map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode annotations response: %v", err)
	}

	rawAnnotations, ok := got["annotations"]
	if !ok {
		t.Fatalf("expected annotations field, got %#v", got)
	}

	annotationList, ok := rawAnnotations.([]any)
	if !ok {
		t.Fatalf("expected annotations to be array, got %#v", rawAnnotations)
	}
	if len(annotationList) != 0 {
		t.Fatalf("expected empty annotations for missing file, got %#v", annotationList)
	}

	if _, hasWarning := got["annotationLoadError"]; hasWarning {
		t.Fatalf("expected no annotationLoadError for missing file, got %#v", got["annotationLoadError"])
	}
}

func TestPathAwareAnnotationsGet(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	alphaPath := filepath.Join(dir, "alpha.png")
	bravoPath := filepath.Join(dir, "bravo.png")
	if err := writePNG(alphaPath, 20, 8); err != nil {
		t.Fatalf("write alpha image: %v", err)
	}
	if err := writePNG(bravoPath, 44, 18); err != nil {
		t.Fatalf("write bravo image: %v", err)
	}

	want := []annotations.Annotation{
		{ID: "b-1", X: 2, Y: 3, Comment: "bravo-note"},
	}
	if err := annotations.Save(annotations.AnnotationPath(bravoPath), &annotations.File{
		Image:       "bravo.png",
		Width:       44,
		Height:      18,
		Annotations: want,
	}); err != nil {
		t.Fatalf("save annotations: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  alphaPath,
		Images:  []string{"alpha.png", "bravo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/annotations?path=bravo.png")
	if err != nil {
		t.Fatalf("request /api/annotations: %v", err)
	}
	defer resp.Body.Close()

	var got struct {
		Annotations []annotations.Annotation `json:"annotations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode annotations payload: %v", err)
	}
	if !reflect.DeepEqual(got.Annotations, want) {
		t.Fatalf("annotations mismatch\ngot:  %#v\nwant: %#v", got.Annotations, want)
	}
}

func TestPathAwareAnnotationsPut(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	alphaPath := filepath.Join(dir, "alpha.png")
	bravoPath := filepath.Join(dir, "bravo.png")
	if err := writePNG(alphaPath, 20, 8); err != nil {
		t.Fatalf("write alpha image: %v", err)
	}
	if err := writePNG(bravoPath, 44, 18); err != nil {
		t.Fatalf("write bravo image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  alphaPath,
		Images:  []string{"alpha.png", "bravo.png"},
	})

	payload := `{"annotations":[{"id":"b-1","x":3,"y":4,"comment":"saved"}]}`
	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations?path=bravo.png", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-PICI-Request", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	stored, err := annotations.Load(annotations.AnnotationPath(bravoPath))
	if err != nil {
		t.Fatalf("load stored annotations: %v", err)
	}
	if stored.Image != "bravo.png" {
		t.Fatalf("expected relative image path bravo.png, got %q", stored.Image)
	}
	if stored.Width != 44 || stored.Height != 18 {
		t.Fatalf("expected stored dimensions 44x18, got %dx%d", stored.Width, stored.Height)
	}
	if len(stored.Annotations) != 1 || stored.Annotations[0].ID != "b-1" {
		t.Fatalf("unexpected stored annotations: %#v", stored.Annotations)
	}
}

func TestPutAnnotationsCSRFHeader(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 20, 8); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	payload := `{"annotations":[{"id":"a1","x":1,"y":2,"comment":"ok"}]}`
	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request without header: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request without header: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403 without CSRF header, got %d", resp.StatusCode)
	}

	reqWithHeader, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request with header: %v", err)
	}
	reqWithHeader.Header.Set("X-PICI-Request", "true")

	respWithHeader, err := http.DefaultClient.Do(reqWithHeader)
	if err != nil {
		t.Fatalf("send put request with header: %v", err)
	}
	defer respWithHeader.Body.Close()

	if respWithHeader.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 with CSRF header, got %d", respWithHeader.StatusCode)
	}
}

func TestPutAnnotationsValidation(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 20, 8); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	payload := `{"annotations":[{"id":"a1","x":20,"y":2,"comment":"x out of bounds"}]}`
	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("X-PICI-Request", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}

	var body struct {
		Errors []annotations.ValidationError `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode validation response: %v", err)
	}
	if !hasValidationIssue(body.Errors, "annotations[0].x", "must be less than width 20") {
		t.Fatalf("expected out-of-bounds validation error, got %#v", body.Errors)
	}
}

func TestPutAnnotationsSuccessWithHeader(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 20, 8); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	payload := `{"annotations":[{"id":"a1","x":1,"y":2,"comment":"ok"}]}`
	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("X-PICI-Request", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestAnnotationsPutBodyTooLarge(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 20, 8); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	oversizedComment := strings.Repeat("a", maxAnnotationsBodySize+1)
	payload := `{"annotations":[{"id":"a1","x":1,"y":2,"comment":"` + oversizedComment + `"}]}`

	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-PICI-Request", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestAnnotationsPutNormalSize(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 20, 8); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	payload := `{"annotations":[{"id":"a1","x":1,"y":2,"comment":"ok"}]}`

	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-PICI-Request", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestAnnotationsSaveWithOutDir(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	outDir := filepath.Join(t.TempDir(), "annotations")
	if err := os.Mkdir(outDir, 0o755); err != nil {
		t.Fatalf("create out dir: %v", err)
	}

	nestedDir := filepath.Join(root, "sub", "dir")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatalf("create nested dir: %v", err)
	}
	imagePath := filepath.Join(nestedDir, "photo.png")
	if err := writePNG(imagePath, 30, 12); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: root,
		Target:  imagePath,
		Images:  []string{"sub/dir/photo.png"},
		OutDir:  outDir,
	})

	req, err := http.NewRequest(
		http.MethodPut,
		ts.URL+"/api/annotations?path=sub/dir/photo.png",
		strings.NewReader(`{"annotations":[{"id":"n-1","x":2,"y":3,"comment":"nested"}]}`),
	)
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("X-PICI-Request", "true")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	annotationPath := filepath.Join(outDir, "sub", "dir", "photo.png.pici.json")
	if _, err := os.Stat(annotationPath); err != nil {
		t.Fatalf("expected annotation file in out dir, got %v", err)
	}

	stored, err := annotations.Load(annotationPath)
	if err != nil {
		t.Fatalf("load annotation file: %v", err)
	}
	resolvedImagePath, err := filepath.EvalSymlinks(imagePath)
	if err != nil {
		t.Fatalf("resolve image symlink path: %v", err)
	}
	wantImagePath := annotations.RelativeImagePath(annotationPath, resolvedImagePath)
	if stored.Image != wantImagePath {
		t.Fatalf("expected stored image path %q, got %q", wantImagePath, stored.Image)
	}
	if len(stored.Annotations) != 1 || stored.Annotations[0].ID != "n-1" {
		t.Fatalf("unexpected stored annotations: %#v", stored.Annotations)
	}

	getResp, err := http.Get(ts.URL + "/api/annotations?path=sub/dir/photo.png")
	if err != nil {
		t.Fatalf("request nested /api/annotations: %v", err)
	}
	defer getResp.Body.Close()

	var got struct {
		Annotations []annotations.Annotation `json:"annotations"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&got); err != nil {
		t.Fatalf("decode nested annotations response: %v", err)
	}
	if !reflect.DeepEqual(got.Annotations, stored.Annotations) {
		t.Fatalf("nested annotations mismatch\ngot:  %#v\nwant: %#v", got.Annotations, stored.Annotations)
	}
}

func TestTraversalRejection(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/image?path=../etc/passwd")
	if err != nil {
		t.Fatalf("request /api/image traversal path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestSymlinkTraversalRejection(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	outsideDir := t.TempDir()

	imagePath := filepath.Join(root, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write root image: %v", err)
	}
	outsideImage := filepath.Join(outsideDir, "outside.png")
	if err := writePNG(outsideImage, 30, 18); err != nil {
		t.Fatalf("write outside image: %v", err)
	}

	linkPath := filepath.Join(root, "escape.png")
	if err := os.Symlink(outsideImage, linkPath); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: root,
		Target:  imagePath,
		Images:  []string{"photo.png", "escape.png"},
	})

	resp, err := http.Get(ts.URL + "/api/image?path=escape.png")
	if err != nil {
		t.Fatalf("request /api/image for symlink path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestUnsupportedExtensionRejection(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 15, 9); err != nil {
		t.Fatalf("write image: %v", err)
	}
	textPath := filepath.Join(dir, "readme.txt")
	if err := os.WriteFile(textPath, []byte("hello"), 0o644); err != nil {
		t.Fatalf("write readme: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "directory",
		RootDir: dir,
		Target:  imagePath,
		Images:  []string{"photo.png"},
	})

	resp, err := http.Get(ts.URL + "/api/meta?path=readme.txt")
	if err != nil {
		t.Fatalf("request /api/meta unsupported path: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

func TestSingleFileBackwardCompatibility(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 55, 31); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	imageResp, err := http.Get(ts.URL + "/api/image")
	if err != nil {
		t.Fatalf("request /api/image: %v", err)
	}
	imageResp.Body.Close()
	if imageResp.StatusCode != http.StatusOK {
		t.Fatalf("expected /api/image status 200, got %d", imageResp.StatusCode)
	}

	metaResp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer metaResp.Body.Close()
	var metaPayload struct {
		Image string `json:"image"`
		Width int    `json:"width"`
	}
	if err := json.NewDecoder(metaResp.Body).Decode(&metaPayload); err != nil {
		t.Fatalf("decode meta payload: %v", err)
	}
	if metaPayload.Image != "scene.png" {
		t.Fatalf("expected image=scene.png, got %q", metaPayload.Image)
	}
	if metaPayload.Width != 55 {
		t.Fatalf("expected width=55, got %d", metaPayload.Width)
	}

	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(`{"annotations":[{"id":"a1","x":10,"y":20,"comment":"note"}]}`))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("X-PICI-Request", "true")
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("expected /api/annotations PUT status 200, got %d", putResp.StatusCode)
	}

	stored, err := annotations.Load(annotations.AnnotationPath(imagePath))
	if err != nil {
		t.Fatalf("load stored annotations: %v", err)
	}
	if len(stored.Annotations) != 1 || stored.Annotations[0].ID != "a1" {
		t.Fatalf("unexpected stored annotations: %#v", stored.Annotations)
	}
}

func TestHandlerStillServesStaticAssets(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 10, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	ts := newTestServer(t, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("request /: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 for static index, got %d", resp.StatusCode)
	}
}

func TestStartUsesProvidedListener(t *testing.T) {
	origServe := serve
	t.Cleanup(func() {
		serve = origServe
	})

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 10, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("create listener: %v", err)
	}
	defer listener.Close()

	var gotListener net.Listener
	serve = func(_ *http.Server, providedListener net.Listener) error {
		gotListener = providedListener
		return errors.New("stop")
	}

	err = Start(listener, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})
	if err == nil || err.Error() != "stop" {
		t.Fatalf("expected stop error, got %v", err)
	}
	if gotListener != listener {
		t.Fatal("expected Start to use the provided listener")
	}
}

func TestStartAcceptsPortZeroListener(t *testing.T) {
	origServe := serve
	t.Cleanup(func() {
		serve = origServe
	})

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 10, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("create listener: %v", err)
	}
	defer listener.Close()

	resolvedPort := listener.Addr().(*net.TCPAddr).Port
	if resolvedPort == 0 {
		t.Fatal("expected resolved listener port to be non-zero")
	}

	var gotPort int
	serve = func(_ *http.Server, providedListener net.Listener) error {
		gotPort = providedListener.Addr().(*net.TCPAddr).Port
		return errors.New("stop")
	}

	err = Start(listener, SessionOptions{
		Mode:    "file",
		RootDir: dir,
		Target:  imagePath,
	})
	if err == nil || err.Error() != "stop" {
		t.Fatalf("expected stop error, got %v", err)
	}
	if gotPort != resolvedPort {
		t.Fatalf("expected resolved port %d, got %d", resolvedPort, gotPort)
	}
}

func newTestServer(t *testing.T, options SessionOptions) *httptest.Server {
	t.Helper()

	h, err := Handler(options)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts
}

func hasValidationIssue(issues []annotations.ValidationError, field string, messageContains string) bool {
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

func writePNG(path string, width int, height int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 130, G: 160, B: 190, A: 255})
		}
	}

	return png.Encode(file, img)
}
