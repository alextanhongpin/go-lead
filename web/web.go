// Package web embeds the built frontend and serves it.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// dist is written by `npm run build` (make web). A checkout that has not built
// it holds only .gitkeep, so that Go code still compiles.
//
//go:embed all:dist
var dist embed.FS

const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors "

// Handler serves the built files, and index.html for every other path, because
// the browser does the routing.
//
// Only the public form pages under /f/ may be framed by other sites; framing
// the signed-in app would allow clickjacking.
func Handler() (http.Handler, error) {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	return handler(files), nil
}

func handler(files fs.FS) http.Handler {
	static := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if strings.HasPrefix(r.URL.Path, "/f/") {
			h.Set("Content-Security-Policy", csp+"*")
		} else {
			h.Set("Content-Security-Policy", csp+"'none'")
		}

		name := strings.TrimPrefix(r.URL.Path, "/")
		if info, err := fs.Stat(files, name); name != "" && err == nil && !info.IsDir() {
			if strings.HasPrefix(name, "assets/") {
				// Vite puts a content hash in these names.
				h.Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			static.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(name, "assets/") {
			http.NotFound(w, r)
			return
		}

		page, err := fs.ReadFile(files, "index.html")
		if err != nil {
			http.Error(w, "The frontend is not built. Run `make web` and rebuild the server.", http.StatusNotFound)
			return
		}
		h.Set("Cache-Control", "no-cache")
		h.Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
}
