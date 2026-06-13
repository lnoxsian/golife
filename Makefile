.PHONY: all build run clean test bench

all: build

build:
	go build -o bin/golife cmd/golife/main.go

run: build
	./bin/golife

test:
	go test -v ./...

bench:
	go test -bench=. ./...

clean:
	rm -rf bin/
