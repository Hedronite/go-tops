module github.com/example/service-a/tools

go 1.27.5

tool github.com/Hedronite/go-tops/cmd/gotops

require (
	github.com/Hedronite/go-tops v0.2.1 // indirect
	github.com/aclements/go-moremath v0.0.0-20210112150236-f10218a38794 // indirect
	github.com/google/go-licenses/v2 v2.0.1 // indirect
	golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c // indirect
	golang.org/x/vuln v1.9.0 // indirect
	gotest.tools/gotestsum v1.13.0 // indirect
)

// Added by gotops init: the kit's tool pins (GO_TOPS.md §10).
tool (
	github.com/google/go-licenses/v2
	golang.org/x/vuln/cmd/govulncheck
	gotest.tools/gotestsum
)

// Added by gotops init: the kit's tool pins (GO_TOPS.md §10).
tool golang.org/x/perf/cmd/benchstat
