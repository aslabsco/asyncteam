.PHONY: build test run clean

BINARY_NAME=asyncteam
MAIN_PATH=./cmd/asyncteam

build:
	go build -o $(BINARY_NAME) $(MAIN_PATH)

test:
	go test -race ./...

run: build
	./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME) asyncteam.db
