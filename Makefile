.PHONY: build run test clean

BINARY=taskflow
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/taskflow/

run:
	go run ./cmd/taskflow/

test:
	go test -v -race ./...

clean:
	rm -rf $(BUILD_DIR)
