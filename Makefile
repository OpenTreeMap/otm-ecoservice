.PHONY: test clean build release check-go

GO ?= go
GO_VERSION := 1.26.5
GO_MAJOR_MINOR := 1.26

check-go:
	@$(GO) version | grep 'go$(GO_MAJOR_MINOR)' >/dev/null || \
		( echo "Go $(GO_MAJOR_MINOR).x required (tested with $(GO_VERSION))" >&2; exit 1 )

test: check-go
	$(GO) test ./...

clean:
	rm -rf build/ dist/ ecoservice.tar.gz

build: check-go
	mkdir -p build
	$(GO) build -o build/ecobenefits .

release: build
	rm -rf dist/ecoservice
	mkdir -p dist/ecoservice
	cp build/ecobenefits dist/ecoservice/
	cp -r data dist/ecoservice/
	tar czf ecoservice.tar.gz -C dist ecoservice
