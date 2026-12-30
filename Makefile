.PHONY: test vet build cross-build api-surface api-check bench

test:
	go test -race -v ./...

vet:
	go vet ./...

build:
	go build ./...

cross-build:
	GOOS=windows GOARCH=amd64 go build ./...

api-surface:
	go run ./cmd/apisurface

api-check:
	go run ./cmd/apisurface --check

bench:
	go test -bench=. -benchmem ./parity
