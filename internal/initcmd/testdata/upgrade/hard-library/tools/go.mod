module github.com/example/lib/tools

go 1.27

tool (
	github.com/google/go-licenses/v2
	golang.org/x/vuln/cmd/govulncheck
	gotest.tools/gotestsum
)

require (
	github.com/google/go-licenses/v2 v2.0.1 // indirect
	golang.org/x/vuln v1.9.0 // indirect
	gotest.tools/gotestsum v1.13.0 // indirect
)
