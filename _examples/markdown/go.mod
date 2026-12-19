module github.com/poteto0/skellig/_examples/markdown

go 1.26

require github.com/poteto0/skellig v0.0.0

require (
	github.com/evanw/esbuild v0.28.2 // indirect
	github.com/syumai/workers-go v0.36.0 // indirect
	github.com/yuin/goldmark v1.8.7 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sys v0.0.0-20220715151400-c0bba94af5f8 // indirect
)

replace github.com/poteto0/skellig => ../..

tool github.com/poteto0/skellig/cmd/skellig
