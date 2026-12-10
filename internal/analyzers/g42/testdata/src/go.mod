module example.com/g42fixture

go 1.26

require go.uber.org/goleak v1.3.0

replace go.uber.org/goleak => ./goleakstub

require golang.org/x/sync v0.0.0

replace golang.org/x/sync => ./errgroupsync
