BINARY = coffee_shop

all: build

build:
	go build -o $(BINARY) .

run:
	go run .

tidy:
	go mod tidy

clean:
	rm -f $(BINARY)

.PHONY: all build run tidy clean
