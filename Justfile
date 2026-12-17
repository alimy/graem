set shell := ["bash", "-cu"]

default: check

build: native
    go build -trimpath -o bin/graem .
    cp .mygo/native/$(go env GOOS)-$(go env GOARCH)/*tlottie* bin/ 2>/dev/null || true

run: native
    go run .

test: native
    go test ./...

native:
    mygo native build -target host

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
    rm -rf bin dist build .mygo

logs:
    tail -f "${XDG_CONFIG_HOME:-$HOME/.config}/graem/logs/graem.log"
