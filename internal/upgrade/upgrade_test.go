package upgrade

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIsNewer(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
		wantErr bool
	}{
		{name: "equal", current: "v1.2.3", latest: "v1.2.3", want: false},
		{name: "latest newer", current: "v1.2.3", latest: "v1.3.0", want: true},
		{name: "current newer", current: "v1.3.0", latest: "v1.2.3", want: false},
		{name: "no prefix", current: "1.2.3", latest: "1.2.4", want: true},
		{name: "invalid current", current: "dev", latest: "v1.2.4", wantErr: true},
		{name: "invalid latest", current: "v1.2.3", latest: "banana", wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsNewer(tt.current, tt.latest)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("IsNewer(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
			}
		})
	}
}

func TestAssetName(t *testing.T) {
	tests := []struct {
		goos   string
		goarch string
		want   string
	}{
		{goos: "darwin", goarch: "arm64", want: "pici_darwin_arm64.tar.gz"},
		{goos: "linux", goarch: "amd64", want: "pici_linux_amd64.tar.gz"},
		{goos: "windows", goarch: "amd64", want: "pici_windows_amd64.zip"},
	}

	for _, tt := range tests {
		got := AssetName(tt.goos, tt.goarch)
		if got != tt.want {
			t.Fatalf("AssetName(%q, %q) = %q, want %q", tt.goos, tt.goarch, got, tt.want)
		}
	}
}

func TestFindAsset(t *testing.T) {
	assets := []Asset{
		{Name: "pici_linux_amd64.tar.gz", BrowserDownloadURL: "https://example.com/linux"},
		{Name: "pici_darwin_arm64.tar.gz", BrowserDownloadURL: "https://example.com/darwin"},
	}

	asset, err := FindAsset(assets, "linux", "amd64")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if asset.BrowserDownloadURL != "https://example.com/linux" {
		t.Fatalf("unexpected asset: %+v", asset)
	}

	_, err = FindAsset(assets, "windows", "arm64")
	if err == nil {
		t.Fatal("expected missing asset error")
	}
	if !strings.Contains(err.Error(), "pici_windows_arm64.zip") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLatestRelease(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/repos/acme/pici/releases/latest" {
				http.NotFound(w, r)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"tag_name":"v1.2.3","assets":[{"name":"pici_linux_amd64.tar.gz","browser_download_url":"https://example.com/asset"}]}`)
		}))
		defer server.Close()

		originalBaseURL := githubAPIBaseURL
		githubAPIBaseURL = server.URL
		t.Cleanup(func() {
			githubAPIBaseURL = originalBaseURL
		})

		release, err := LatestRelease(context.Background(), server.Client(), "acme", "pici")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if release.TagName != "v1.2.3" {
			t.Fatalf("unexpected tag: %q", release.TagName)
		}
		if len(release.Assets) != 1 || release.Assets[0].Name != "pici_linux_amd64.tar.gz" {
			t.Fatalf("unexpected assets: %+v", release.Assets)
		}
	})

	t.Run("non-200", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "rate limited", http.StatusForbidden)
		}))
		defer server.Close()

		originalBaseURL := githubAPIBaseURL
		githubAPIBaseURL = server.URL
		t.Cleanup(func() {
			githubAPIBaseURL = originalBaseURL
		})

		_, err := LatestRelease(context.Background(), server.Client(), "acme", "pici")
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "403") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestDownloadAndVerify(t *testing.T) {
	expectedName := "pici_linux_amd64.tar.gz"
	archiveBytes := tarGzFixture(t, map[string][]byte{"pici": []byte("linux-binary")})
	archiveChecksum := sha256Hex(archiveBytes)
	checksums := fmt.Sprintf("%s  %s\n", archiveChecksum, expectedName)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/archive":
			_, _ = w.Write(archiveBytes)
		case "/checksums":
			_, _ = w.Write([]byte(checksums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	archivePath, err := DownloadAndVerify(context.Background(), server.Client(), server.URL+"/archive", server.URL+"/checksums", expectedName)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.RemoveAll(filepath.Dir(archivePath))

	gotArchive, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatalf("read archive: %v", err)
	}
	if !bytes.Equal(gotArchive, archiveBytes) {
		t.Fatalf("archive bytes mismatch")
	}
}

func TestDownloadAndVerifyChecksumMismatch(t *testing.T) {
	expectedName := "pici_linux_amd64.tar.gz"
	archiveBytes := tarGzFixture(t, map[string][]byte{"pici": []byte("linux-binary")})
	checksums := fmt.Sprintf("%s  %s\n", strings.Repeat("0", 64), expectedName)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/archive":
			_, _ = w.Write(archiveBytes)
		case "/checksums":
			_, _ = w.Write([]byte(checksums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	_, err := DownloadAndVerify(context.Background(), server.Client(), server.URL+"/archive", server.URL+"/checksums", expectedName)
	if err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExtractTarGz(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "pici_linux_amd64.tar.gz")
	archiveBytes := tarGzFixture(t, map[string][]byte{"pici": []byte("tar-binary")})
	if err := os.WriteFile(archivePath, archiveBytes, 0o644); err != nil {
		t.Fatalf("write archive: %v", err)
	}

	extractedPath, err := Extract(archivePath, "linux")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(extractedPath)
	if err != nil {
		t.Fatalf("read extracted binary: %v", err)
	}
	if string(content) != "tar-binary" {
		t.Fatalf("unexpected extracted content: %q", content)
	}
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "pici_windows_amd64.zip")
	archiveBytes := zipFixture(t, map[string][]byte{"pici.exe": []byte("zip-binary")})
	if err := os.WriteFile(archivePath, archiveBytes, 0o644); err != nil {
		t.Fatalf("write archive: %v", err)
	}

	extractedPath, err := Extract(archivePath, "windows")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(extractedPath)
	if err != nil {
		t.Fatalf("read extracted binary: %v", err)
	}
	if string(content) != "zip-binary" {
		t.Fatalf("unexpected extracted content: %q", content)
	}
}

func TestReplaceBinary(t *testing.T) {
	dir := t.TempDir()
	currentBinary := filepath.Join(dir, binaryName(runtime.GOOS))
	newBinary := filepath.Join(dir, "new-binary")

	if err := os.WriteFile(currentBinary, []byte("old-binary"), 0o751); err != nil {
		t.Fatalf("write current binary: %v", err)
	}
	if err := os.WriteFile(newBinary, []byte("new-binary"), 0o700); err != nil {
		t.Fatalf("write new binary: %v", err)
	}

	if err := ReplaceBinary(newBinary, currentBinary); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(currentBinary)
	if err != nil {
		t.Fatalf("read replaced binary: %v", err)
	}
	if string(content) != "new-binary" {
		t.Fatalf("unexpected binary content: %q", content)
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(currentBinary)
		if err != nil {
			t.Fatalf("stat replaced binary: %v", err)
		}
		if info.Mode().Perm() != 0o751 {
			t.Fatalf("expected preserved mode 0751, got %o", info.Mode().Perm())
		}
	}
}

func TestReplaceBinaryPermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission semantics differ on windows")
	}

	dir := t.TempDir()
	currentBinary := filepath.Join(dir, "pici")
	newBinary := filepath.Join(t.TempDir(), "new-binary")

	if err := os.WriteFile(currentBinary, []byte("old-binary"), 0o755); err != nil {
		t.Fatalf("write current binary: %v", err)
	}
	if err := os.WriteFile(newBinary, []byte("new-binary"), 0o755); err != nil {
		t.Fatalf("write new binary: %v", err)
	}

	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatalf("chmod test dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(dir, 0o755)
	})

	err := ReplaceBinary(newBinary, currentBinary)
	if err == nil {
		t.Skip("could not reproduce permission denied in this environment")
	}
	if !strings.Contains(err.Error(), dir) {
		t.Fatalf("expected error to reference target directory, got %v", err)
	}
}

func TestRunAlreadyUpToDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/calebmchenry/pici/releases/latest" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"tag_name":"v1.2.3","assets":[]}`)
	}))
	defer server.Close()

	originalBaseURL := githubAPIBaseURL
	githubAPIBaseURL = server.URL
	t.Cleanup(func() {
		githubAPIBaseURL = originalBaseURL
	})

	originalExecutable := osExecutable
	osExecutable = func() (string, error) {
		return "", errors.New("osExecutable should not be called when already up to date")
	}
	t.Cleanup(func() {
		osExecutable = originalExecutable
	})

	message, err := Run(context.Background(), server.Client(), "v1.2.3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if message != "Already up to date (v1.2.3)" {
		t.Fatalf("unexpected message: %q", message)
	}
}

func TestRunPermissionDeniedBeforeDownload(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission semantics differ on windows")
	}

	targetGOOS := "linux"
	targetGOARCH := "amd64"
	assetName := AssetName(targetGOOS, targetGOARCH)
	downloadRequests := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/calebmchenry/pici/releases/latest":
			w.Header().Set("Content-Type", "application/json")
			release := Release{
				TagName: "v1.2.3",
				Assets: []Asset{
					{Name: assetName, BrowserDownloadURL: "http://" + r.Host + "/downloads/" + assetName},
					{Name: checksumsName, BrowserDownloadURL: "http://" + r.Host + "/downloads/" + checksumsName},
				},
			}
			if err := json.NewEncoder(w).Encode(release); err != nil {
				t.Fatalf("encode release response: %v", err)
			}
		case "/downloads/" + assetName, "/downloads/" + checksumsName:
			downloadRequests++
			_, _ = w.Write([]byte("unused"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	binDir := filepath.Join(t.TempDir(), "bin")
	if err := os.Mkdir(binDir, 0o755); err != nil {
		t.Fatalf("create bin dir: %v", err)
	}
	currentBinary := filepath.Join(binDir, "pici")
	if err := os.WriteFile(currentBinary, []byte("old-binary"), 0o755); err != nil {
		t.Fatalf("write current binary: %v", err)
	}
	if err := os.Chmod(binDir, 0o555); err != nil {
		t.Fatalf("chmod bin dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(binDir, 0o755)
	})

	originalBaseURL := githubAPIBaseURL
	originalExecutable := osExecutable
	originalEvalSymlinks := evalSymlinks
	originalGOOS := runtimeGOOS
	originalGOARCH := runtimeGOARCH

	githubAPIBaseURL = server.URL
	osExecutable = func() (string, error) { return currentBinary, nil }
	evalSymlinks = func(path string) (string, error) { return path, nil }
	runtimeGOOS = targetGOOS
	runtimeGOARCH = targetGOARCH
	t.Cleanup(func() {
		githubAPIBaseURL = originalBaseURL
		osExecutable = originalExecutable
		evalSymlinks = originalEvalSymlinks
		runtimeGOOS = originalGOOS
		runtimeGOARCH = originalGOARCH
	})

	_, err := Run(context.Background(), server.Client(), "v1.0.0")
	if err == nil {
		t.Skip("could not reproduce permission denied in this environment")
	}
	if !strings.Contains(err.Error(), "not writable") {
		t.Fatalf("expected writable error, got %v", err)
	}
	if downloadRequests != 0 {
		t.Fatalf("expected no download requests, got %d", downloadRequests)
	}
}

func TestRunDevBuild(t *testing.T) {
	message, replaced := runUpgradeScenario(t, "dev", "v1.2.3")
	if !strings.Contains(message, "Warning: current version \"dev\"") {
		t.Fatalf("expected warning in message, got %q", message)
	}
	if !strings.Contains(message, "Upgraded pici from dev to v1.2.3") {
		t.Fatalf("unexpected message: %q", message)
	}
	if replaced != "replacement-binary" {
		t.Fatalf("unexpected replaced content: %q", replaced)
	}
}

func TestRunUpgradeSuccess(t *testing.T) {
	message, replaced := runUpgradeScenario(t, "v1.0.0", "v1.2.3")
	if message != "Upgraded pici from v1.0.0 to v1.2.3" {
		t.Fatalf("unexpected message: %q", message)
	}
	if replaced != "replacement-binary" {
		t.Fatalf("unexpected replaced content: %q", replaced)
	}
}

func runUpgradeScenario(t *testing.T, currentVersion, latestVersion string) (message string, replacedContent string) {
	t.Helper()

	targetGOOS := "linux"
	targetGOARCH := "amd64"
	assetName := AssetName(targetGOOS, targetGOARCH)
	archiveBytes := tarGzFixture(t, map[string][]byte{"pici": []byte("replacement-binary")})
	checksumsBytes := []byte(fmt.Sprintf("%s  %s\n", sha256Hex(archiveBytes), assetName))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/calebmchenry/pici/releases/latest":
			w.Header().Set("Content-Type", "application/json")
			release := Release{
				TagName: latestVersion,
				Assets: []Asset{
					{Name: assetName, BrowserDownloadURL: "http://" + r.Host + "/downloads/" + assetName},
					{Name: checksumsName, BrowserDownloadURL: "http://" + r.Host + "/downloads/" + checksumsName},
				},
			}
			if err := json.NewEncoder(w).Encode(release); err != nil {
				t.Fatalf("encode release response: %v", err)
			}
		case "/downloads/" + assetName:
			_, _ = w.Write(archiveBytes)
		case "/downloads/" + checksumsName:
			_, _ = w.Write(checksumsBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	currentBinary := filepath.Join(t.TempDir(), "pici-current")
	if err := os.WriteFile(currentBinary, []byte("old-binary"), 0o755); err != nil {
		t.Fatalf("write current binary: %v", err)
	}

	originalBaseURL := githubAPIBaseURL
	originalExecutable := osExecutable
	originalEvalSymlinks := evalSymlinks
	originalGOOS := runtimeGOOS
	originalGOARCH := runtimeGOARCH

	githubAPIBaseURL = server.URL
	osExecutable = func() (string, error) { return currentBinary, nil }
	evalSymlinks = func(path string) (string, error) { return path, nil }
	runtimeGOOS = targetGOOS
	runtimeGOARCH = targetGOARCH
	t.Cleanup(func() {
		githubAPIBaseURL = originalBaseURL
		osExecutable = originalExecutable
		evalSymlinks = originalEvalSymlinks
		runtimeGOOS = originalGOOS
		runtimeGOARCH = originalGOARCH
	})

	message, err := Run(context.Background(), server.Client(), currentVersion)
	if err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}

	replacedBytes, err := os.ReadFile(currentBinary)
	if err != nil {
		t.Fatalf("read replaced binary: %v", err)
	}

	return message, string(replacedBytes)
}

func tarGzFixture(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	buffer := &bytes.Buffer{}
	gzipWriter := gzip.NewWriter(buffer)
	tarWriter := tar.NewWriter(gzipWriter)

	for name, content := range files {
		header := &tar.Header{
			Name: name,
			Mode: 0o755,
			Size: int64(len(content)),
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatalf("write tar header: %v", err)
		}
		if _, err := tarWriter.Write(content); err != nil {
			t.Fatalf("write tar content: %v", err)
		}
	}

	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close tar writer: %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("close gzip writer: %v", err)
	}

	return buffer.Bytes()
}

func zipFixture(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	buffer := &bytes.Buffer{}
	zipWriter := zip.NewWriter(buffer)

	for name, content := range files {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(0o755)
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := writer.Write(content); err != nil {
			t.Fatalf("write zip content: %v", err)
		}
	}

	if err := zipWriter.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}

	return buffer.Bytes()
}

func sha256Hex(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
