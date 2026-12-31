.PHONY: build test lint clean bench check-openslide

build:
	go build ./...

test:
	go test -v -race ./...

lint:
	golangci-lint run

clean:
	go clean ./...

bench:
	go test -bench=. -benchmem ./...

check-openslide:
	@pkg-config --modversion openslide 2>/dev/null || \
		echo "WARNING: OpenSlide not found. Install OpenSlide 4.0+ or use Docker."
# Synthetic checkerboard slide for resampling tests (needs vips + libtiff tools)
testdata/checker.tiff:
	./scripts/make-checker-fixture.sh $@
