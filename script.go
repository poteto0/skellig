package skellig

import (
	"fmt"
	"io"

	"github.com/poteto0/skellig/h"
)

// ScriptsPrefix is the URL path the script modules are served under.
const ScriptsPrefix = AssetsPrefix + "scripts/"

// ScriptPath is the URL of the module built from _skellig/scripts/<name>.{ts,tsx,js,jsx}.
func ScriptPath(name string) string { return ScriptsPrefix + name + ".js" }

type script struct {
	name  string
	attrs []h.Node
}

// Script is the <script> of the module built from _skellig/scripts/<name>.*, with
// attrs added to it. A module script runs after the document is parsed, like
// defer. The output may import shared chunks, so it must be loaded as a module.
func Script(name string, attrs ...h.Node) h.Node {
	return script{name: name, attrs: attrs}
}

func (s script) Render(w io.Writer) error {
	if !entryName.MatchString(s.name) {
		return fmt.Errorf("skellig: script name %q must match %s", s.name, entryName)
	}
	attrs := append([]h.Node{h.Type("module"), h.Src(ScriptPath(s.name))}, s.attrs...)
	return h.Script(attrs...).Render(w)
}
