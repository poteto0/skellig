// Package content embeds the Markdown of the site.
package content

import "embed"

//go:embed posts
var FS embed.FS
