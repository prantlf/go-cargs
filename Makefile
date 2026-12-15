all: check build test cover

check:
	go vet ./...
	go fmt ./...

build:
	go build ./...

test:
	go test -race -v ./...

cover:
	go test -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html

clean:
	go clean ./...
	rm -f coverage.*

.PHONY: check build test cover clean
