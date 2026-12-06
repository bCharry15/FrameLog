package webui

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func NewHandler(directory string) http.Handler {
	files := os.DirFS(directory)
	fileServer := http.FileServer(http.FS(files))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Unknown API routes must never return the Vue application.
		if r.URL.Path == "/api" ||
			strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		if r.Method != http.MethodGet &&
			r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		filename := strings.TrimPrefix(
			path.Clean("/"+r.URL.Path),
			"/",
		)

		if filename == "" {
			filename = "index.html"
		}

		info, err := fs.Stat(files, filename)

		if err == nil && !info.IsDir() {
			if filename == "index.html" {
				w.Header().Set("Cache-Control", "no-cache")
			}

			fileServer.ServeHTTP(w, r)
			return
		}

		// Missing assets should return 404 rather than HTML.
		if path.Ext(filename) != "" {
			http.NotFound(w, r)
			return
		}

		// Vue Router handles routes such as /movies/272.
		w.Header().Set("Cache-Control", "no-cache")

		http.ServeFile(
			w,
			r,
			filepath.Join(directory, "index.html"),
		)
	})
}
