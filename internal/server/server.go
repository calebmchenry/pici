package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/calebmchenry/pici/internal/annotations"
	"github.com/calebmchenry/pici/web"
)

var listenAndServe = func(server *http.Server) error {
	return server.ListenAndServe()
}

func Handler(target string) (http.Handler, error) {
	distFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return nil, fmt.Errorf("failed to access embedded dist assets: %w", err)
	}

	annotationPath := annotations.AnnotationPath(target)
	staticHandler := http.FileServer(http.FS(distFS))
	mux := http.NewServeMux()

	mux.HandleFunc("/api/image", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/image" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, r.Method, http.MethodGet)
			return
		}
		http.ServeFile(w, r, target)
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

		width, height, err := annotations.ImageDimensions(target)
		if err != nil {
			writeServerError(w, fmt.Errorf("read image dimensions: %w", err))
			return
		}

		loaded, err := annotations.Load(annotationPath)
		if err != nil {
			writeServerError(w, fmt.Errorf("load annotations: %w", err))
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"image":        filepath.Base(target),
			"width":        width,
			"height":       height,
			"storedWidth":  loaded.Width,
			"storedHeight": loaded.Height,
		})
	})

	mux.HandleFunc("/api/annotations", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/annotations" {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			loaded, err := annotations.Load(annotationPath)
			if err != nil {
				writeServerError(w, fmt.Errorf("load annotations: %w", err))
				return
			}

			writeJSON(w, http.StatusOK, map[string]any{
				"annotations": loaded.Annotations,
			})
		case http.MethodPut:
			var payload struct {
				Annotations []annotations.Annotation `json:"annotations"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{
					"error": fmt.Sprintf("invalid request body: %v", err),
				})
				return
			}

			width, height, err := annotations.ImageDimensions(target)
			if err != nil {
				writeServerError(w, fmt.Errorf("read image dimensions: %w", err))
				return
			}

			file := &annotations.File{
				Image:       annotations.RelativeImagePath(annotationPath, target),
				Width:       width,
				Height:      height,
				Annotations: payload.Annotations,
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

func Start(port int, target string) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %d", port)
	}

	h, err := Handler(target)
	if err != nil {
		return err
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	server := &http.Server{
		Addr:    addr,
		Handler: h,
	}

	return listenAndServe(server)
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
