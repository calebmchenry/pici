package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/calebmchenry/pici/internal/annotations"
)

func TestHandlerServesImage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "photo.png")
	if err := writePNG(imagePath, 25, 14); err != nil {
		t.Fatalf("write image: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/image")
	if err != nil {
		t.Fatalf("request /api/image: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/png") {
		t.Fatalf("expected image/png content type, got %q", resp.Header.Get("Content-Type"))
	}
}

func TestHandlerImagePathTraversalBlocked(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	targetPath := filepath.Join(dir, "target.txt")
	secretPath := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(targetPath, []byte("target"), 0o644); err != nil {
		t.Fatalf("write target: %v", err)
	}
	if err := os.WriteFile(secretPath, []byte("secret"), 0o644); err != nil {
		t.Fatalf("write secret: %v", err)
	}

	h, err := Handler(targetPath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/image?path=../secret.txt")
	if err != nil {
		t.Fatalf("request /api/image: %v", err)
	}
	defer resp.Body.Close()

	body := new(bytes.Buffer)
	if _, err := body.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read body: %v", err)
	}

	if body.String() != "target" {
		t.Fatalf("expected locked target image content, got %q", body.String())
	}
}

func TestHandlerMetaReturnsDimensionsAndStoredValues(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 40, 22); err != nil {
		t.Fatalf("write image: %v", err)
	}

	filePath := annotations.AnnotationPath(imagePath)
	if err := annotations.Save(filePath, &annotations.File{
		Image:       "scene.png",
		Width:       10,
		Height:      8,
		Annotations: []annotations.Annotation{},
	}); err != nil {
		t.Fatalf("save annotation file: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got struct {
		Image        string `json:"image"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		StoredWidth  int    `json:"storedWidth"`
		StoredHeight int    `json:"storedHeight"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta: %v", err)
	}

	if got.Image != "scene.png" {
		t.Fatalf("expected image basename scene.png, got %q", got.Image)
	}
	if got.Width != 40 || got.Height != 22 {
		t.Fatalf("expected 40x22, got %dx%d", got.Width, got.Height)
	}
	if got.StoredWidth != 10 || got.StoredHeight != 8 {
		t.Fatalf("expected stored dimensions 10x8, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
}

func TestHandlerMetaWithoutStoredFileReturnsZeroStoredDimensions(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 30, 12); err != nil {
		t.Fatalf("write image: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	var got struct {
		StoredWidth  int `json:"storedWidth"`
		StoredHeight int `json:"storedHeight"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode meta: %v", err)
	}

	if got.StoredWidth != 0 || got.StoredHeight != 0 {
		t.Fatalf("expected stored dimensions 0x0, got %dx%d", got.StoredWidth, got.StoredHeight)
	}
}

func TestHandlerMetaReturns500ForMalformedAnnotationFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 30, 12); err != nil {
		t.Fatalf("write image: %v", err)
	}
	if err := os.WriteFile(annotations.AnnotationPath(imagePath), []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed annotations: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatalf("request /api/meta: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}

func TestHandlerAnnotationsGetWithAndWithoutFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 20, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/annotations")
	if err != nil {
		t.Fatalf("request /api/annotations: %v", err)
	}
	defer resp.Body.Close()

	var empty struct {
		Annotations []annotations.Annotation `json:"annotations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&empty); err != nil {
		t.Fatalf("decode empty annotations: %v", err)
	}
	if len(empty.Annotations) != 0 {
		t.Fatalf("expected 0 annotations, got %d", len(empty.Annotations))
	}

	want := []annotations.Annotation{
		{ID: "a1", X: 3, Y: 4, Comment: "first"},
	}
	if err := annotations.Save(annotations.AnnotationPath(imagePath), &annotations.File{
		Image:       "scene.png",
		Width:       20,
		Height:      10,
		Annotations: want,
	}); err != nil {
		t.Fatalf("save annotations: %v", err)
	}

	resp, err = http.Get(ts.URL + "/api/annotations")
	if err != nil {
		t.Fatalf("request /api/annotations: %v", err)
	}
	defer resp.Body.Close()

	var got struct {
		Annotations []annotations.Annotation `json:"annotations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode annotations: %v", err)
	}

	if !reflect.DeepEqual(got.Annotations, want) {
		t.Fatalf("annotations mismatch\ngot:  %#v\nwant: %#v", got.Annotations, want)
	}
}

func TestHandlerAnnotationsPutSaves(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 55, 31); err != nil {
		t.Fatalf("write image: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	payload := `{"annotations":[{"id":"a1","x":10,"y":20,"comment":"note"}]}`
	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	stored, err := annotations.Load(annotations.AnnotationPath(imagePath))
	if err != nil {
		t.Fatalf("load stored annotations: %v", err)
	}

	if stored.Schema != annotations.SchemaURL {
		t.Fatalf("expected schema %q, got %q", annotations.SchemaURL, stored.Schema)
	}
	if stored.Image != "scene.png" {
		t.Fatalf("expected relative image path scene.png, got %q", stored.Image)
	}
	if stored.Width != 55 || stored.Height != 31 {
		t.Fatalf("expected stored dimensions 55x31, got %dx%d", stored.Width, stored.Height)
	}
	if len(stored.Annotations) != 1 || stored.Annotations[0].ID != "a1" {
		t.Fatalf("unexpected stored annotations: %#v", stored.Annotations)
	}
}

func TestHandlerAnnotationsPutReturns500WhenImageMissing(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 10, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	if err := os.Remove(imagePath); err != nil {
		t.Fatalf("remove image: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	req, err := http.NewRequest(http.MethodPut, ts.URL+"/api/annotations", strings.NewReader(`{"annotations":[]}`))
	if err != nil {
		t.Fatalf("create put request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send put request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}

func TestHandlerStillServesStaticAssets(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	imagePath := filepath.Join(dir, "scene.png")
	if err := writePNG(imagePath, 10, 10); err != nil {
		t.Fatalf("write image: %v", err)
	}

	h, err := Handler(imagePath)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("request /: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 for static index, got %d", resp.StatusCode)
	}
}

func TestStartBindsToLocalhostOnly(t *testing.T) {
	origListenAndServe := listenAndServe
	t.Cleanup(func() {
		listenAndServe = origListenAndServe
	})

	var gotAddr string
	listenAndServe = func(server *http.Server) error {
		gotAddr = server.Addr
		return errors.New("stop")
	}

	err := Start(8087, "/tmp/example.png")
	if err == nil || err.Error() != "stop" {
		t.Fatalf("expected stop error, got %v", err)
	}
	if gotAddr != "127.0.0.1:8087" {
		t.Fatalf("expected localhost bind, got %q", gotAddr)
	}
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
