CONTAINER_NAME ?= golang-starter
IMAGE_NAME     ?= larmic/golang-starter-example
IMAGE_TAG      ?= local
PLATFORMS      ?= linux/amd64,linux/arm64,linux/arm/v7

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

# minimum total test coverage in percent, enforced by `make coverage` (and CI)
MIN_COVERAGE ?= 80

# external url that will be called by /api/external
EXTERNAL_URL ?= https://catfact.ninja/fact

.DEFAULT_GOAL := help
.PHONY: help go-build-binary docker-build docker-buildx check tidy-check go-test coverage lint vuln go-run docker-run docker-stop

help: ## Outputs this help screen
	@grep -E '(^[a-zA-Z0-9_-]+:.*?##.*$$)|(^##)' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}{printf "\033[32m%-30s\033[0m %s\n", $$1, $$2}' | sed -e 's/\[32m##/[33m/'

## —— Build 🏗️———————————————————————————————————————————————————————————————————————————————————————————————————
go-build-binary: ## Builds binary ./bin/golang-starter for the local machine
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o ./bin/golang-starter .

docker-build: ## Builds docker image for the local platform
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE_NAME):$(IMAGE_TAG) .

docker-buildx: ## Builds multi arch docker image ($(PLATFORMS)) without loading it
	docker buildx build --platform $(PLATFORMS) --build-arg VERSION=$(VERSION) -t $(IMAGE_NAME):$(IMAGE_TAG) .

## —— Quality 👀——————————————————————————————————————————————————————————————————————————————————————————————————
check: tidy-check lint coverage ## Runs all checks that CI runs (run before every commit)

tidy-check: ## Fails if go.mod/go.sum are not tidy
	go mod tidy -diff

go-test: ## Runs tests (with race detector)
	go test -race -shuffle=on ./...

coverage: ## Runs tests and fails if total coverage is below $(MIN_COVERAGE)%
	go test -race -shuffle=on -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | awk -v min=$(MIN_COVERAGE) '/^total:/ { sub("%", "", $$3); \
		if ($$3 + 0 < min) { printf "coverage %.1f%% is below %d%%\n", $$3, min; exit 1 } \
		printf "coverage %.1f%% (min %d%%)\n", $$3, min }'

lint: ## Runs golangci-lint (https://golangci-lint.run/welcome/install/)
	golangci-lint run

vuln: ## Checks for known vulnerabilities
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

## —— Run application 🏃🏽————————————————————————————————————————————————————————————————————————————————————————
go-run: ## Runs the app locally with ${EXTERNAL_URL}
	EXTERNAL_URL=$(EXTERNAL_URL) go run -ldflags "$(LDFLAGS)" .

docker-run: ## Runs the docker image with ${EXTERNAL_URL}
	docker run -d -p 8080:8080 --rm -e EXTERNAL_URL=$(EXTERNAL_URL) --name $(CONTAINER_NAME) $(IMAGE_NAME):$(IMAGE_TAG)
	docker logs -f $(CONTAINER_NAME)

docker-stop: ## Stops the running docker container
	docker stop $(CONTAINER_NAME)
