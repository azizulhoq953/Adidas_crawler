.PHONY: build test run clean

BINARY_NAME=adidas-crawler

build:
	go build -o $(BINARY_NAME) ./cmd/crawler/main.go

test:
	go test ./...

run: build
	./$(BINARY_NAME) -limit=250 -workers=1

clean:
	rm -f $(BINARY_NAME)
