package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/poteto0/skellig"

	"github.com/poteto0/skellig/_examples/counter/pages"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", skellig.Page(pages.Home))
	mux.Handle("GET /posts/{slug}", skellig.Page(pages.Post))
	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "hello from Go")
	})

	// locally a net/http server on :8080, on Workers the fetch handler
	if err := skellig.Run(mux); err != nil {
		log.Fatal(err)
	}
}
