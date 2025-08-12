APP_ENV = dev
APP_NAME = kratos-pkg-example
GOOS = linux
GOARCH = amd64
VERSION = $(shell git describe --tags --always)

.PHONY: generate
# go generate
generate:
	go mod tidy
	go get github.com/google/wire/cmd/wire@v0.6.0
	go generate -tags=wireinject ./...
	go mod tidy

.PHONY: build
# go build
build:
	mkdir -p bin/ \
	&& CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} \
	go build -ldflags "-X main.Version=${VERSION}" -o ./bin/binary ./cmd/${APP_NAME}

.PHONY: run
# go run
run:
	VERSION=${VERSION} go run ./cmd/${APP_NAME}
