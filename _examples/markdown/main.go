package main

import (
	"log"
	"net/http"

	"github.com/poteto0/skellig"

	"github.com/poteto0/skellig/_examples/markdown/pages"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", skellig.Page(pages.Index))
	mux.Handle("GET /posts/{slug...}", skellig.Page(pages.Post))
	if err := skellig.Run(mux); err != nil {
		log.Fatal(err)
	}
}
