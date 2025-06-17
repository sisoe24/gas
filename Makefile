all: test build

BIN=grun
BUILD=./build/$(BIN)

build:
	go build -o $(BUILD) -v -ldflags "-w -s"

test:
	go test -v ./... -shuffle on -count=2

clean:
	go clean
	rm -f $(BUILD)

run: build
	$(BUILD) $(ARGS)

install:
	go install

lint:
	staticcheck ./...

.PHONY: all build test clean run deps install lint
