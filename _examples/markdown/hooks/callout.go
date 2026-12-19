// Package hooks changes how md renders the posts.
package hooks

import (
	. "github.com/poteto0/skellig/h"
	"github.com/poteto0/skellig/md"
)

var calloutIcons = map[string]string{"note": "✏️", "warning": "🚨", "success": "✅", "quote": "❝"}

// Callout puts the icon of the callout's kind before its title.
func Callout(c md.Callout) Node {
	if icon, ok := calloutIcons[c.Kind]; ok {
		c.Title = icon + " " + c.Title
	}
	return md.DefaultCallout(c)
}
