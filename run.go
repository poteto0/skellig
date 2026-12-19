//go:build !(js && wasm)

package skellig

import (
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
)

// Run serves app. Outside Workers it listens on $PORT (8080 by default) and,
// like the Workers static assets, answers from $SKELLIG_ASSETS (dist/assets by
// default) before app when the file exists.
func Run(app http.Handler) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dir := os.Getenv("SKELLIG_ASSETS")
	if dir == "" {
		dir = "dist/assets"
	}
	slog.Info("skellig: listening", "url", "http://localhost:"+port, "assets", dir)
	return http.ListenAndServe(":"+port, AssetsFirst(os.DirFS(dir), app)) //nolint:gosec // a dev server; Workers serves production
}

// AssetsFirst answers GET and HEAD with the file of assets at the request path
// when one exists, and passes every other request to app.
func AssetsFirst(assets fs.FS, app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
			if info, err := fs.Stat(assets, name); err == nil && !info.IsDir() {
				http.ServeFileFS(w, r, assets, name) //nolint:gosec // name is cleaned, and an fs.FS cannot open a path outside its root
				return
			}
		}
		app.ServeHTTP(w, r)
	})
}
