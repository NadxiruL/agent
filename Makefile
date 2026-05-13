TAG     ?= $(shell git describe --tags --always)
VERSION := $(shell echo "$(TAG)" | sed 's/^v//')

.PHONY: build-linux build-arm build-all package-deb-amd64 package-deb-arm64 package-all test clean

build-linux:
	mkdir -p dist
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.AgentVersion=$(VERSION)" -o dist/agent-linux-amd64 .

build-arm:
	mkdir -p dist
	GOOS=linux GOARCH=arm64 go build -ldflags="-X main.AgentVersion=$(VERSION)" -o dist/agent-linux-arm64 .

build-all: build-linux build-arm

package-deb-amd64: build-linux
	cp dist/agent-linux-amd64 dist/agent
	ARCH=amd64 VERSION=$(VERSION) nfpm package --config nfpm.yaml --packager deb --target dist/awanpanel-agent_$(VERSION)_amd64.deb
	rm dist/agent

package-deb-arm64: build-arm
	cp dist/agent-linux-arm64 dist/agent
	ARCH=arm64 VERSION=$(VERSION) nfpm package --config nfpm.yaml --packager deb --target dist/awanpanel-agent_$(VERSION)_arm64.deb
	rm dist/agent

package-all: package-deb-amd64 package-deb-arm64

test:
	go test ./...

clean:
	rm -rf dist/
