all: test build

BIN=grun
BUILD=./build/$(BIN)
SRC=./src

build:
	cd $(SRC) && go build -o ../$(BUILD) -v -ldflags "-w -s"

test:
	cd $(SRC) && grc go test -v ./...

clean:
	go clean $(SRC)
	rm -f $(BUILD)

run: build
	$(BUILD) $(ARGS)

install:
	cd $(SRC) && go install

lint:
	cd $(SRC) && staticcheck ./...

.PHONY: all build test clean run deps install lint
