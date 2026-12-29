// Package skellig is an islands architecture framework. Pages are rendered on
// the server by Go functions, and only islands and scripts load JavaScript
// in the browser. The same http.Handler runs under net/http and on Cloudflare
// Workers.
package skellig

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"

	"github.com/poteto0/skellig/h"
)

// ErrNotFound makes Page answer 404.
var ErrNotFound = errors.New("skellig: not found")

// PageFunc renders the page of a request.
type PageFunc func(r *http.Request) (h.Node, error)

// Page serves fn as text/html. The page is rendered into a buffer first, so a
// render error still answers with a clean status.
func Page(fn PageFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		node, err := fn(r)
		var buf bytes.Buffer
		if err == nil {
			err = node.Render(&buf)
		}
		switch {
		case errors.Is(err, ErrNotFound):
			http.NotFound(w, r)
		case err != nil:
			slog.ErrorContext(r.Context(), "skellig: render page", "path", r.URL.Path, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		default:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if _, err := buf.WriteTo(w); err != nil {
				slog.DebugContext(r.Context(), "skellig: write page", "path", r.URL.Path, "err", err)
			}
		}
	})
}
