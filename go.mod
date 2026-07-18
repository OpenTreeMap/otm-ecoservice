module github.com/OpenTreeMap/otm-ecoservice

go 1.26.0

toolchain go1.26.5

require (
	github.com/lib/pq v0.0.0
	github.com/ungerik/go-rest v0.0.0
)

replace github.com/lib/pq => ./Godeps/_workspace/src/github.com/lib/pq

replace github.com/ungerik/go-rest => ./Godeps/_workspace/src/github.com/ungerik/go-rest