module github.com/example/kit/tools

go 1.26.0

tool (
	github.com/fzipp/gocyclo/cmd/gocyclo
	github.com/google/go-licenses/v2
	github.com/unbound-force/gaze/cmd/gaze
	golang.org/x/exp/cmd/apidiff
	golang.org/x/exp/cmd/gorelease
	golang.org/x/vuln/cmd/govulncheck
	gotest.tools/gotestsum
)

require (
	github.com/google/go-licenses/v2 v2.0.1 // indirect
	github.com/fzipp/gocyclo v0.6.0 // indirect
	github.com/unbound-force/gaze v1.9.0 // indirect
	golang.org/x/exp v0.0.0-20261206190424-7640f1e0f9bf // indirect
	golang.org/x/vuln v1.9.0 // indirect
	gotest.tools/gotestsum v1.13.0 // indirect
)
