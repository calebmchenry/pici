package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/calebmchenry/pici/web"
	xdraw "golang.org/x/image/draw"
)

type SessionOptions struct {
	Mode    string
	RootDir string
	Target  string
	Images  []string
	OutDir  string
}

type handlerSession struct {
	options          SessionOptions
	rootRealPath     string
	initialImagePath string
}

var serve = func(server *http.Server, listener net.Listener) error {
	return server.Serve(listener)
}

const (
	maxThumbnailDimension  = 48
	maxAnnotationsBodySize = 10 << 20 // 10 MB
)

func Handler(options SessionOptions) (http.Handler, error) {
	session, err := newHandlerSession(options)
	if err != nil {
		return nil, err
	}

	distFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return nil, fmt.Errorf("failed to access embedded dist assets: %w", err)
	}

	staticHandler := http.FileServer(http.FS(distFS))
	mux := http.NewServeMux()

	mux.HandleFunc("/api/session", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/session" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, r.Method, http.MethodGet)
			return
		}

		type fileEntry struct {
			Name string `json:"name"`
			Path string `json:"path"`
		}
		type sessionResponse struct {
			Mode         string      `json:"mode"`
			InitialImage string      `json:"initialImage"`
			Files        []fileEntry `json:"files,omitempty"`
		}

		response := sessionResponse{
			Mode:         session.options.Mode,
			InitialImage: session.initialImagePath,
		}
		if response.Mode == "directory" {
			response.Files = make([]fileEntry, 0, len(session.options.Images))
			for _, path := range session.options.Images {
				response.Files = append(response.Files, fileEntry{
					Name: filepath.Base(path),
					Path: path,
				})
			}
		}

		writeJSON(w, http.StatusOK, response)
	})

	mux.HandleFunc("/api/image", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/image" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, r.Method, http.MethodGet)
			return
		}

		imagePath, _, err := session.resolveImagePath(r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		http.ServeFile(w, r, imagePath)
	})

	mux.HandleFunc("/api/thumbnail", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/thumbnail" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, r.Method, http.MethodGet)
			return
		}

		imagePath, _, err := session.resolveImagePath(r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		thumbnail, err := encodeThumbnail(imagePath, maxThumbnailDimension)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				writeJSON(w, http.StatusNotFound, map[string]string{
					"error": "image not found",
				})
				return
			}

			writeServerError(w, fmt.Errorf("build thumbnail: %w", err))
			return
		}

		w.Header().Set("Cache-Control", "max-age=3600")
		w.Header().Set("Content-Type", "image/jpeg")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(thumbnail)
	})

	mux.HandleFunc("/api/meta", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/meta" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, r.Method, http.MethodGet)
			return
		}

		imagePath, relativePath, err := session.resolveImagePath(r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		width, height, err := annotations.ImageDimensions(imagePath)
		if err != nil {
			writeServerError(w, fmt.Errorf("read image dimensions: %w", err))
			return
		}

		annotationPath := annotationPathForImage(imagePath, relativePath, session.options.OutDir)
		loaded, annotationLoadError := annotations.TryLoad(annotationPath)

		response := map[string]any{
			"image":        relativePath,
			"width":        width,
			"height":       height,
			"storedWidth":  loaded.Width,
			"storedHeight": loaded.Height,
		}
		if annotationLoadError != "" {
			response["annotationLoadError"] = annotationLoadError
		}

		writeJSON(w, http.StatusOK, response)
	})

	mux.HandleFunc("/api/annotations", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/annotations" {
			http.NotFound(w, r)
			return
		}

		imagePath, relativePath, err := session.resolveImagePath(r.URL.Query().Get("path"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}
		annotationPath := annotationPathForImage(imagePath, relativePath, session.options.OutDir)

		switch r.Method {
		case http.MethodGet:
			loaded, annotationLoadError := annotations.TryLoad(annotationPath)
			response := map[string]any{
				"annotations": loaded.Annotations,
			}
			if annotationLoadError != "" {
				response["annotationLoadError"] = annotationLoadError
			}

			writeJSON(w, http.StatusOK, response)
		case http.MethodPut:
			// Custom header blocks cross-site requests: browsers require CORS preflight
			// for non-simple headers, and this server never enables CORS.
			if r.Header.Get("X-PICI-Request") != "true" {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": "missing required X-PICI-Request header",
				})
				return
			}

			r.Body = http.MaxBytesReader(w, r.Body, maxAnnotationsBodySize)

			var payload struct {
				Annotations []annotations.Annotation `json:"annotations"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{
					"error": fmt.Sprintf("invalid request body: %v", err),
				})
				return
			}

			width, height, err := annotations.ImageDimensions(imagePath)
			if err != nil {
				writeServerError(w, fmt.Errorf("read image dimensions: %w", err))
				return
			}

			file := &annotations.File{
				Image:       annotations.RelativeImagePath(annotationPath, imagePath),
				Width:       width,
				Height:      height,
				Annotations: payload.Annotations,
			}
			validation := annotations.ValidateFile(file, imagePath)
			if len(validation.Errors) > 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{
					"errors": validation.Errors,
				})
				return
			}

			if err := annotations.Save(annotationPath, file); err != nil {
				writeServerError(w, fmt.Errorf("save annotations: %w", err))
				return
			}

			writeJSON(w, http.StatusOK, map[string]any{
				"annotations": payload.Annotations,
			})
		default:
			writeMethodNotAllowed(w, r.Method, http.MethodGet, http.MethodPut)
		}
	})

	mux.Handle("/", staticHandler)
	return mux, nil
}

func Start(listener net.Listener, options SessionOptions) error {
	if listener == nil {
		return errors.New("listener is required")
	}

	h, err := Handler(options)
	if err != nil {
		return err
	}

	server := &http.Server{
		Handler: h,
	}

	return serve(server, listener)
}

func newHandlerSession(options SessionOptions) (*handlerSession, error) {
	if options.Target == "" {
		return nil, errors.New("session target is required")
	}

	targetAbs, err := filepath.Abs(options.Target)
	if err != nil {
		return nil, fmt.Errorf("resolve target path: %w", err)
	}

	rootDir := options.RootDir
	if rootDir == "" {
		rootDir = filepath.Dir(targetAbs)
	}
	rootAbs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve root path: %w", err)
	}

	rootRealPath, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return nil, fmt.Errorf("resolve root symlink path: %w", err)
	}
	targetRealPath, err := filepath.EvalSymlinks(targetAbs)
	if err != nil {
		return nil, fmt.Errorf("resolve target symlink path: %w", err)
	}
	if !isWithinRoot(targetRealPath, rootRealPath) {
		return nil, fmt.Errorf("target must be inside root directory: %s", targetAbs)
	}

	initialImagePath, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return nil, fmt.Errorf("resolve initial image path: %w", err)
	}
	initialImagePath = filepath.ToSlash(initialImagePath)
	if initialImagePath == "." {
		initialImagePath = filepath.Base(targetAbs)
	}

	mode := options.Mode
	if mode == "" {
		mode = "file"
	}

	images := make([]string, 0, len(options.Images))
	for _, image := range options.Images {
		images = append(images, filepath.ToSlash(image))
	}

	return &handlerSession{
		options: SessionOptions{
			Mode:    mode,
			RootDir: rootAbs,
			Target:  targetAbs,
			Images:  images,
			OutDir:  options.OutDir,
		},
		rootRealPath:     rootRealPath,
		initialImagePath: initialImagePath,
	}, nil
}

func (session *handlerSession) resolveImagePath(rawPath string) (string, string, error) {
	path := strings.TrimSpace(rawPath)
	if path == "" {
		path = session.initialImagePath
	}
	if filepath.IsAbs(filepath.FromSlash(path)) {
		return "", "", errors.New("path must be relative")
	}
	if hasDotDotSegment(path) {
		return "", "", errors.New("path must not contain '..' segments")
	}

	normalized := filepath.Clean(filepath.FromSlash(path))
	if normalized == "." {
		return "", "", errors.New("path must not be empty")
	}
	if !annotations.IsSupportedImageExtension(normalized) {
		return "", "", errors.New("unsupported image extension")
	}

	resolvedAbsPath := filepath.Join(session.options.RootDir, normalized)
	resolvedAbsPath, err := filepath.Abs(resolvedAbsPath)
	if err != nil {
		return "", "", fmt.Errorf("resolve path: %w", err)
	}
	if !isWithinRoot(resolvedAbsPath, session.options.RootDir) {
		return "", "", errors.New("path escapes root directory")
	}

	resolvedRealPath, err := filepath.EvalSymlinks(resolvedAbsPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", fmt.Errorf("resolve path: %w", err)
		}
		return resolvedAbsPath, filepath.ToSlash(normalized), nil
	}
	if !isWithinRoot(resolvedRealPath, session.rootRealPath) {
		return "", "", errors.New("path escapes root directory")
	}

	return resolvedRealPath, filepath.ToSlash(normalized), nil
}

func annotationPathForImage(imagePath string, relativePath string, outDir string) string {
	if outDir == "" {
		return annotations.AnnotationPath(imagePath)
	}
	return annotations.OutputAnnotationPath(relativePath, outDir)
}

func hasDotDotSegment(path string) bool {
	normalized := strings.ReplaceAll(path, "\\", "/")
	for _, segment := range strings.Split(normalized, "/") {
		if segment == ".." {
			return true
		}
	}
	return false
}

func isWithinRoot(path string, root string) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(os.PathSeparator))
}

func writeMethodNotAllowed(w http.ResponseWriter, got string, _ ...string) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
		"error": fmt.Sprintf("method %s not allowed", got),
	})
}

func writeServerError(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusInternalServerError, map[string]string{
		"error": err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func encodeThumbnail(imagePath string, maxDimension int) ([]byte, error) {
	sourceFile, err := os.Open(imagePath)
	if err != nil {
		return nil, fmt.Errorf("open image: %w", err)
	}
	defer sourceFile.Close()

	sourceImage, _, err := image.Decode(sourceFile)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	thumbnailImage := resizeToFit(sourceImage, maxDimension)

	var output bytes.Buffer
	if err := jpeg.Encode(&output, thumbnailImage, &jpeg.Options{Quality: 82}); err != nil {
		return nil, fmt.Errorf("encode jpeg: %w", err)
	}

	return output.Bytes(), nil
}

func resizeToFit(source image.Image, maxDimension int) image.Image {
	bounds := source.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 || maxDimension <= 0 {
		return source
	}

	targetWidth, targetHeight := fitWithinMaxDimension(width, height, maxDimension)
	if targetWidth == width && targetHeight == height {
		return source
	}

	resized := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	xdraw.ApproxBiLinear.Scale(resized, resized.Bounds(), source, bounds, xdraw.Over, nil)
	return resized
}

func fitWithinMaxDimension(width int, height int, maxDimension int) (int, int) {
	longestSide := width
	if height > longestSide {
		longestSide = height
	}
	if longestSide <= maxDimension {
		return width, height
	}

	scale := float64(maxDimension) / float64(longestSide)
	scaledWidth := int(math.Round(float64(width) * scale))
	scaledHeight := int(math.Round(float64(height) * scale))
	if scaledWidth < 1 {
		scaledWidth = 1
	}
	if scaledHeight < 1 {
		scaledHeight = 1
	}

	return scaledWidth, scaledHeight
}
