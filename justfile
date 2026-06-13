# Default task: build the binary
default: build

# Build the golife binary
build:
    go build -o bin/golife cmd/golife/main.go

# Run the application with default settings
run: build
    ./bin/golife

# Run the application in a wrapped toroidal universe with randomized noise
run-random: build
    ./bin/golife --random --wrap

# Run the application loading a specific pattern preset or file path
run-pattern pattern: build
    ./bin/golife --pattern {{pattern}}

# Run all unit tests
test:
    go test -v ./...

# Run performance benchmarks
bench:
    go test -bench=. ./...

# Clean build artifacts
clean:
    rm -rf bin/
