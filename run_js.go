//go:build js && wasm

package skellig

import (
	"net/http"

	workers "github.com/syumai/workers-go"
)

// Run serves app as the fetch handler of the Worker. Static assets are served
// by Workers before the request reaches app.
func Run(app http.Handler) error {
	workers.Serve(app)
	return nil
}
