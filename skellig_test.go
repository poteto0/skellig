package skellig_test

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/poteto0/skellig"
	"github.com/poteto0/skellig/h"
)

func get(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

type failing struct{}

func (failing) Render(io.Writer) error { return errors.New("boom") }

func TestPage(t *testing.T) {
	tests := []struct {
		name     string
		fn       skellig.PageFunc
		wantCode int
		wantBody string
	}{
		{"renders html", func(*http.Request) (h.Node, error) { return h.P(h.Text("hi")), nil }, 200, "<p>hi</p>"},
		{"not found", func(*http.Request) (h.Node, error) { return nil, skellig.ErrNotFound }, 404, "404 page not found\n"},
		{"wrapped not found", func(*http.Request) (h.Node, error) {
			return nil, errors.Join(errors.New("no post"), skellig.ErrNotFound)
		}, 404, "404 page not found\n"},
		{"page error", func(*http.Request) (h.Node, error) { return nil, errors.New("db down") }, 500, "Internal Server Error\n"},
		{"render error leaves no partial html", func(*http.Request) (h.Node, error) {
			return h.Div(h.Text("partial"), failing{}), nil
		}, 500, "Internal Server Error\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, skellig.Page(tt.fn), http.MethodGet, "/")
			if rec.Code != tt.wantCode || rec.Body.String() != tt.wantBody {
				t.Errorf("got %d %q, want %d %q", rec.Code, rec.Body.String(), tt.wantCode, tt.wantBody)
			}
			if tt.wantCode == 200 && rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func renderString(n h.Node) (string, error) {
	var b strings.Builder
	err := n.Render(&b)
	return b.String(), err
}

func TestIsland(t *testing.T) {
	got, err := renderString(skellig.Island("Counter", skellig.Props{"start": 3, "label": `<"x">`},
		skellig.Hydrate(skellig.Visible),
		h.Button(h.Text("3")),
	))
	if err != nil {
		t.Fatal(err)
	}
	want := `<skellig-island name="Counter" src="/_skellig/islands/Counter.js" ` +
		`props="{&#34;label&#34;:&#34;\u003c\&#34;x\&#34;\u003e&#34;,&#34;start&#34;:3}" hydrate="visible">` +
		`<button>3</button></skellig-island>`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestIslandErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		island h.Node
		want   string
	}{
		{"path in name", skellig.Island("../x", nil), "must match"},
		{"empty name", skellig.Island("", nil), "must match"},
		{"props json fails", skellig.Island("Chan", skellig.Props{"c": make(chan int)}), "props of island Chan"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := renderString(tc.island); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestScript(t *testing.T) {
	got, err := renderString(skellig.Script("menu", h.Attr("data-x", "1")))
	if err != nil {
		t.Fatal(err)
	}
	if want := `<script type="module" src="/_skellig/scripts/menu.js" data-x="1"></script>`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestScriptErrors(t *testing.T) {
	for _, name := range []string{"", "../x", "a/b", "menu.js"} {
		if _, err := renderString(skellig.Script(name)); err == nil || !strings.Contains(err.Error(), "script name") {
			t.Errorf("Script(%q): err = %v, want a script name error", name, err)
		}
	}
}

func TestLoader(t *testing.T) {
	got, _ := renderString(skellig.Loader())
	if want := `<script type="module" src="/_skellig/loader.js"></script>`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestAssetsFirst(t *testing.T) {
	assets := fstest.MapFS{
		"style.css":                {Data: []byte("body{}")},
		"_skellig/islands/Head.js": {Data: []byte("export{}")},
	}
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "app "+r.Method+" "+r.URL.Path)
	})
	handler := skellig.AssetsFirst(assets, app)
	for _, tc := range []struct{ method, path, want string }{
		{"GET", "/style.css", "body{}"},
		{"GET", "/_skellig/islands/Head.js", "export{}"},
		{"HEAD", "/style.css", ""},
		{"GET", "/", "app GET /"},
		{"GET", "/_skellig", "app GET /_skellig"},
		{"GET", "/missing.js", "app GET /missing.js"},
		{"POST", "/style.css", "app POST /style.css"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := get(t, handler, tc.method, tc.path)
			if rec.Code != 200 || rec.Body.String() != tc.want {
				t.Errorf("got %d %q, want 200 %q", rec.Code, rec.Body.String(), tc.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	_ = l.Close()
	assets := t.TempDir()
	if err := os.WriteFile(filepath.Join(assets, "robots.txt"), []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PORT", port)
	t.Setenv("SKELLIG_ASSETS", assets)
	app := skellig.Page(func(*http.Request) (h.Node, error) { return h.P(h.Text("app")), nil })
	go func() { _ = skellig.Run(app) }() // serves until the test binary exits

	base := "http://127.0.0.1:" + port
	var resp *http.Response
	for range 100 {
		if resp, err = http.Get(base + "/robots.txt"); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	if body, _ := io.ReadAll(resp.Body); string(body) != "ok" {
		t.Errorf("/robots.txt = %q, want the asset", body)
	}
	_ = resp.Body.Close()
	resp, err = http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	if body, _ := io.ReadAll(resp.Body); string(body) != "<p>app</p>" {
		t.Errorf("/ = %q, want the app", body)
	}
	_ = resp.Body.Close()
}
