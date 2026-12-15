set shell := ["bash", "-cu"]

default: check

build:
    go build -trimpath -o bin/graem .

run:
    go run .

test:
    go test ./...

vet:
    go vet ./...

fmt:
    gofumpt -w .

fmt-check:
    test -z "$(gofumpt -l .)"

tidy:
    go mod tidy

check: fmt-check vet test build

clean:
    rm -rf bin dist build

logs:
    tail -f "${XDG_CONFIG_HOME:-$HOME/.config}/graem/logs/graem.log"
