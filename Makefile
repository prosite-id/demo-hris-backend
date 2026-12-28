.PHONY: vet test build ci run

vet:
	go vet ./...

test:
	go test ./...

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o .preview/server .

ci: vet test build

run:
	go run .
