.PHONY: all build test coverage clean run dbuild drun

SRCHOME=./cmd

TAG=v2.0.0
METRIC_PORT=8081
TARGET_ARCH=linux/amd64,linux/arm64
CONFIG_PATH=./cmd/config.yaml
ENV_PATH=./cmd/.env
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
DOCKER_BUILD=docker buildx build
DOCKER_RUN=docker run
DOCKER_REGISTRY=a41ventures
DOCKER_IMAGE=external-ethereum-watcher

BINARY_NAME=ethereum-watcher
BIN=cmd


all: test build

build:
	$(GOBUILD) -o $(BIN)/$(BINARY_NAME) -v $(SRCHOME)

test:
	$(GOTEST) -v ./...

coverage:
	$(GOTEST) -v ./... -coverprofile=./cover.out -covermode=atomic -coverpkg=./...

clean:
	$(GOCLEAN) -cache
	rm -f $(BIN)/$(BINARY_NAME)

run:
	CONFIG_PATH=$(CONFIG_PATH) ENV_PATH=$(ENV_PATH) $(GORUN) $(SRCHOME)/main.go

dbuild:
	$(DOCKER_BUILD) --platform $(TARGET_ARCH) -t $(DOCKER_IMAGE):$(TAG) . --load

drun:
	$(DOCKER_RUN) -p $(METRIC_PORT):$(METRIC_PORT) $(DOCKER_IMAGE):$(TAG)

dpush:
	$(DOCKER_BUILD) --platform $(TARGET_ARCH) -t $(DOCKER_REGISTRY)/$(DOCKER_IMAGE):$(TAG) . --push
