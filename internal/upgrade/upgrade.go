package upgrade

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	defaultRepoOwner = "calebmchenry"
	defaultRepoName  = "pici"
	checksumsName    = "checksums.txt"
)

var (
	githubAPIBaseURL = "https://api.github.com"
	osExecutable     = os.Executable
	evalSymlinks     = filepath.EvalSymlinks
	runtimeGOOS      = runtime.GOOS
	runtimeGOARCH    = runtime.GOARCH
)

type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func LatestRelease(ctx context.Context, client *http.Client, owner, repo string) (*Release, error) {
	if client == nil {
		client = http.DefaultClient
	}

	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/repos/%s/%s/releases/latest", strings.TrimSuffix(githubAPIBaseURL, "/"), owner, repo)
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build latest release request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	setGitHubAuth(req)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = resp.Status
		}
		return nil, fmt.Errorf("get latest release failed (%s): %s", resp.Status, message)
	}

	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("decode latest release response: %w", err)
	}
	if release.TagName == "" {
		return nil, errors.New("latest release response missing tag_name")
	}

	return &release, nil
}

func IsNewer(current, latest string) (bool, error) {
	normalizedCurrent, err := normalizeSemver(current)
	if err != nil {
		return false, fmt.Errorf("parse current version %q: %w", current, err)
	}

	normalizedLatest, err := normalizeSemver(latest)
	if err != nil {
		return false, fmt.Errorf("parse latest version %q: %w", latest, err)
	}

	return semver.Compare(normalizedLatest, normalizedCurrent) > 0, nil
}

func AssetName(goos, goarch string) string {
	extension := "tar.gz"
	if goos == "windows" {
		extension = "zip"
	}

	return fmt.Sprintf("pici_%s_%s.%s", goos, goarch, extension)
}

func FindAsset(assets []Asset, goos, goarch string) (*Asset, error) {
	expectedName := AssetName(goos, goarch)
	for i := range assets {
		if assets[i].Name == expectedName {
			return &assets[i], nil
		}
	}

	return nil, fmt.Errorf("release does not include asset %q for %s/%s", expectedName, goos, goarch)
}

func DownloadAndVerify(ctx context.Context, client *http.Client, archiveURL, checksumsURL, expectedName string) (archivePath string, err error) {
	if client == nil {
		client = http.DefaultClient
	}

	downloadCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	tempDir, err := os.MkdirTemp("", "pici-upgrade-*")
	if err != nil {
		return "", fmt.Errorf("create temp directory: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tempDir)
		}
	}()

	archivePath = filepath.Join(tempDir, expectedName)
	if err := downloadFile(downloadCtx, client, archiveURL, archivePath); err != nil {
		return "", err
	}

	checksumsPath := filepath.Join(tempDir, checksumsName)
	if err := downloadFile(downloadCtx, client, checksumsURL, checksumsPath); err != nil {
		return "", err
	}

	expectedChecksum, err := checksumFromFile(checksumsPath, expectedName)
	if err != nil {
		return "", err
	}

	actualChecksum, err := checksumForPath(archivePath)
	if err != nil {
		return "", err
	}

	if !strings.EqualFold(expectedChecksum, actualChecksum) {
		return "", fmt.Errorf("checksum mismatch for %s: expected %s, got %s", expectedName, expectedChecksum, actualChecksum)
	}

	cleanup = false
	return archivePath, nil
}

func Extract(archivePath, goos string) (string, error) {
	expectedBinaryName := binaryName(goos)

	switch {
	case strings.HasSuffix(archivePath, ".tar.gz"):
		return extractTarGz(archivePath, expectedBinaryName)
	case strings.HasSuffix(archivePath, ".zip"):
		return extractZip(archivePath, expectedBinaryName)
	default:
		return "", fmt.Errorf("unsupported archive format: %s", archivePath)
	}
}

func ReplaceBinary(newBinary, currentBinary string) error {
	return replaceBinary(newBinary, currentBinary)
}

func Run(ctx context.Context, client *http.Client, currentVersion string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}

	release, err := LatestRelease(ctx, client, defaultRepoOwner, defaultRepoName)
	if err != nil {
		return "", err
	}

	latestVersion, err := normalizeSemver(release.TagName)
	if err != nil {
		return "", fmt.Errorf("latest release tag %q is invalid: %w", release.TagName, err)
	}

	fromVersion := strings.TrimSpace(currentVersion)
	warningMessage := ""
	if normalizedCurrent, ok := normalizeSemverIfValid(currentVersion); ok {
		isNewer, err := IsNewer(normalizedCurrent, latestVersion)
		if err != nil {
			return "", err
		}
		if !isNewer {
			return fmt.Sprintf("Already up to date (%s)", latestVersion), nil
		}
		fromVersion = normalizedCurrent
	} else {
		if fromVersion == "" {
			fromVersion = "unknown"
		}
		warningMessage = fmt.Sprintf("Warning: current version %q is not a semantic release; installing latest stable release.\n", currentVersion)
	}

	executablePath, err := osExecutable()
	if err != nil {
		return "", fmt.Errorf("resolve current executable path: %w", err)
	}

	targetPath, err := evalSymlinks(executablePath)
	if err != nil {
		return "", fmt.Errorf("resolve symlink for executable %s: %w", executablePath, err)
	}

	if err := ensureWritable(filepath.Dir(targetPath)); err != nil {
		return "", fmt.Errorf("target directory is not writable (%s): %w", filepath.Dir(targetPath), err)
	}

	archiveAsset, err := FindAsset(release.Assets, runtimeGOOS, runtimeGOARCH)
	if err != nil {
		return "", err
	}

	checksumsAsset, err := findAssetByName(release.Assets, checksumsName)
	if err != nil {
		return "", err
	}

	archivePath, err := DownloadAndVerify(ctx, client, archiveAsset.BrowserDownloadURL, checksumsAsset.BrowserDownloadURL, archiveAsset.Name)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = os.RemoveAll(filepath.Dir(archivePath))
	}()

	newBinaryPath, err := Extract(archivePath, runtimeGOOS)
	if err != nil {
		return "", err
	}

	if err := ReplaceBinary(newBinaryPath, targetPath); err != nil {
		return "", fmt.Errorf("replace current binary: %w", err)
	}

	message := fmt.Sprintf("Upgraded pici from %s to %s", fromVersion, latestVersion)
	if warningMessage != "" {
		return warningMessage + message, nil
	}

	return message, nil
}

func setGitHubAuth(req *http.Request) {
	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	if token == "" {
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
}

func normalizeSemver(version string) (string, error) {
	v := strings.TrimSpace(version)
	if v == "" {
		return "", errors.New("version is empty")
	}
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	if !semver.IsValid(v) {
		return "", fmt.Errorf("invalid semantic version %q", version)
	}
	return v, nil
}

func normalizeSemverIfValid(version string) (string, bool) {
	normalized := strings.TrimSpace(version)
	if normalized == "" {
		return "", false
	}
	if !strings.HasPrefix(normalized, "v") {
		normalized = "v" + normalized
	}
	if !semver.IsValid(normalized) {
		return "", false
	}
	return normalized, true
}

func findAssetByName(assets []Asset, name string) (*Asset, error) {
	for i := range assets {
		if assets[i].Name == name {
			return &assets[i], nil
		}
	}
	return nil, fmt.Errorf("release does not include required asset %q", name)
}

func ensureWritable(dir string) error {
	file, err := os.CreateTemp(dir, ".pici-writable-*")
	if err != nil {
		return err
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Remove(name); err != nil {
		return err
	}
	return nil
}

func downloadFile(ctx context.Context, client *http.Client, fileURL, destinationPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return fmt.Errorf("build download request for %s: %w", fileURL, err)
	}
	setGitHubAuth(req)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", fileURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = resp.Status
		}
		return fmt.Errorf("download %s failed (%s): %s", path.Base(fileURL), resp.Status, message)
	}

	file, err := os.Create(destinationPath)
	if err != nil {
		return fmt.Errorf("create %s: %w", destinationPath, err)
	}

	if _, err := io.Copy(file, resp.Body); err != nil {
		_ = file.Close()
		return fmt.Errorf("write %s: %w", destinationPath, err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close %s: %w", destinationPath, err)
	}

	return nil
}

func checksumFromFile(checksumsPath, expectedName string) (string, error) {
	checksumsFile, err := os.Open(checksumsPath)
	if err != nil {
		return "", fmt.Errorf("open checksums file %s: %w", checksumsPath, err)
	}
	defer checksumsFile.Close()

	scanner := bufio.NewScanner(checksumsFile)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		checksum := fields[0]
		fileName := strings.TrimPrefix(fields[len(fields)-1], "*")
		if fileName != expectedName {
			continue
		}

		if _, err := hex.DecodeString(checksum); err != nil {
			return "", fmt.Errorf("invalid checksum for %s in %s", expectedName, checksumsPath)
		}

		return strings.ToLower(checksum), nil
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read checksums file %s: %w", checksumsPath, err)
	}

	return "", fmt.Errorf("checksum for %s not found in %s", expectedName, checksumsPath)
}

func checksumForPath(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func binaryName(goos string) string {
	if goos == "windows" {
		return "pici.exe"
	}
	return "pici"
}

func extractTarGz(archivePath, expectedBinaryName string) (string, error) {
	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return "", fmt.Errorf("open archive %s: %w", archivePath, err)
	}
	defer archiveFile.Close()

	gzipReader, err := gzip.NewReader(archiveFile)
	if err != nil {
		return "", fmt.Errorf("open gzip stream for %s: %w", archivePath, err)
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("read tar archive %s: %w", archivePath, err)
		}

		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			continue
		}
		if filepath.Base(header.Name) != expectedBinaryName {
			continue
		}

		mode := header.FileInfo().Mode().Perm()
		return writeExtractedBinary(filepath.Dir(archivePath), tarReader, mode)
	}

	return "", fmt.Errorf("binary %s not found in archive %s", expectedBinaryName, archivePath)
}

func extractZip(archivePath, expectedBinaryName string) (string, error) {
	zipReader, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", fmt.Errorf("open zip archive %s: %w", archivePath, err)
	}
	defer zipReader.Close()

	for _, zipFile := range zipReader.File {
		if zipFile.FileInfo().IsDir() {
			continue
		}
		if filepath.Base(zipFile.Name) != expectedBinaryName {
			continue
		}

		archiveEntryReader, err := zipFile.Open()
		if err != nil {
			return "", fmt.Errorf("open zip entry %s: %w", zipFile.Name, err)
		}

		mode := zipFile.Mode().Perm()
		extractedPath, writeErr := writeExtractedBinary(filepath.Dir(archivePath), archiveEntryReader, mode)
		closeErr := archiveEntryReader.Close()
		if writeErr != nil {
			return "", writeErr
		}
		if closeErr != nil {
			return "", fmt.Errorf("close zip entry %s: %w", zipFile.Name, closeErr)
		}

		return extractedPath, nil
	}

	return "", fmt.Errorf("binary %s not found in archive %s", expectedBinaryName, archivePath)
}

func writeExtractedBinary(destinationDir string, source io.Reader, mode os.FileMode) (string, error) {
	extractedFile, err := os.CreateTemp(destinationDir, "pici-extracted-*")
	if err != nil {
		return "", fmt.Errorf("create extracted binary in %s: %w", destinationDir, err)
	}

	extractedPath := extractedFile.Name()
	if _, err := io.Copy(extractedFile, source); err != nil {
		_ = extractedFile.Close()
		_ = os.Remove(extractedPath)
		return "", fmt.Errorf("write extracted binary %s: %w", extractedPath, err)
	}

	if err := extractedFile.Close(); err != nil {
		_ = os.Remove(extractedPath)
		return "", fmt.Errorf("close extracted binary %s: %w", extractedPath, err)
	}

	if mode == 0 {
		mode = 0o755
	}
	if err := os.Chmod(extractedPath, mode); err != nil {
		_ = os.Remove(extractedPath)
		return "", fmt.Errorf("set mode on extracted binary %s: %w", extractedPath, err)
	}

	return extractedPath, nil
}
