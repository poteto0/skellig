package skellig

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"

	"github.com/poteto0/skellig/h"
)

// AssetsPrefix is the URL path the files skellig builds are served under.
const AssetsPrefix = "/_skellig/"

// LoaderPath is the URL of the script that hydrates islands.
const LoaderPath = AssetsPrefix + "loader.js"

// IslandsPrefix is the URL path the island modules are served under.
const IslandsPrefix = AssetsPrefix + "islands/"

// IslandPath is the URL of the module built from islands/<name>.{ts,tsx,js,jsx}.
func IslandPath(name string) string { return IslandsPrefix + name + ".js" }

// Strategy is when an island loads its JavaScript.
type Strategy string

const (
	// Load hydrates as soon as the page loads. It is the default.
	Load Strategy = "load"
	// Idle hydrates when the browser is idle.
	Idle Strategy = "idle"
	// Visible hydrates when the island scrolls into view.
	Visible Strategy = "visible"
)

// Hydrate sets when an island loads. Pass it among the children of Island.
func Hydrate(s Strategy) h.Node { return h.Attr("hydrate", string(s)) }

// Loader is the <script> that hydrates the islands of the page. Put it in
// the <head>.
func Loader() h.Node {
	return h.Script(h.Type("module"), h.Src(LoaderPath))
}

// Props are the props of an island. Any value encoding/json takes works.
type Props map[string]any

var islandName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type island struct {
	name     string
	props    any
	children []h.Node
}

// Island places the island built from islands/<name>.* on the page. The
// children are the HTML shown before the JavaScript loads, and may include
// Hydrate. In the browser, the module's mount(el, props) is called with the
// <skellig-island> element.
func Island(name string, props any, children ...h.Node) h.Node {
	return island{name: name, props: props, children: children}
}

func (i island) Render(w io.Writer) error {
	if !islandName.MatchString(i.name) {
		return fmt.Errorf("skellig: island name %q must match %s", i.name, islandName)
	}
	props, err := json.Marshal(i.props)
	if err != nil {
		return fmt.Errorf("skellig: props of island %s: %w", i.name, err)
	}
	children := append([]h.Node{
		h.Attr("name", i.name),
		h.Src(IslandPath(i.name)),
		h.Attr("props", string(props)),
	}, i.children...)
	return h.El("skellig-island", children...).Render(w)
}
