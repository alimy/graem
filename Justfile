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
    go tool mygo native build -target host

# The app icon, assets/icons/icon512@2x.png, is set in mygo.json.
package:
    go tool mygo build -o dist -platform $(go env GOOS)/$(go env GOARCH)

package-all:
    go tool mygo build -o dist -platform linux/amd64,linux/arm64,windows/amd64,darwin/universal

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
