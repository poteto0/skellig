// Package client holds the browser side of skellig, which the CLI writes into
// the built assets.
package client

import _ "embed"

// Loader is the script served at skellig.LoaderPath.
//
//go:embed loader.js
var Loader []byte
