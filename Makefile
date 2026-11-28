.PHONY: build test vet fmt clean

BINARY := tokcount

build:
	go build -o bin/$(BINARY) ./cmd/$(BINARY)

test:
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin/
