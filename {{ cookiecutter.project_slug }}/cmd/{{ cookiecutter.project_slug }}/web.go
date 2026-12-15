package main

import (
	"bytes"
	"embed"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:dist
var buildFS embed.FS

// spaHandler serves the embedded SvelteKit SPA. index.html is loaded once at
// startup; missing build output returns a clear message instead of a broken
// shell.
func spaHandler() http.Handler {
	files, err := fs.Sub(buildFS, "dist")
	if err != nil {
		panic(err)
	}
	index, indexErr := fs.ReadFile(files, "index.html")
	if indexErr != nil || len(index) == 0 {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, "<!doctype html><html><body><h1>Frontend not built</h1><p>Run <code>just frontend-build</code>.</p></body></html>")
		})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if clean == "" || clean == "." || clean == "index.html" {
			serveBytes(w, r, "index.html", "text/html; charset=utf-8", index, "no-cache")
			return
		}
		if data, err := fs.ReadFile(files, clean); err == nil {
			cache := "no-cache"
			if strings.HasPrefix(r.URL.Path, "/_app/") || strings.HasPrefix(r.URL.Path, "/assets/") {
				cache = "public, max-age=31536000, immutable"
			}
			contentType := mime.TypeByExtension(path.Ext(clean))
			if contentType == "" {
				contentType = http.DetectContentType(data)
			}
			serveBytes(w, r, clean, contentType, data, cache)
			return
		}

		// Client-side routes fall back to the SPA shell; asset-like paths and
		// non-HTML requests return a real 404.
		if !strings.Contains(r.URL.Path, ".") && acceptsHTML(r) {
			serveBytes(w, r, "index.html", "text/html; charset=utf-8", index, "no-cache")
			return
		}
		http.NotFound(w, r)
	})
}

func serveBytes(w http.ResponseWriter, r *http.Request, name, contentType string, data []byte, cache string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", cache)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

func acceptsHTML(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	return accept == "" || strings.Contains(accept, "text/html")
}
