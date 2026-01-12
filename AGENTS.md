# AGENTS.md - inpupser

Raylib-based fullscreen template app in Go. Uses raylib-go bindings with platform-specific
resolution detection (macOS via CGo, Linux via Wayland).

## Build Commands

```bash
# Build
go build -o bin/inpupser ./cmd/inpupser

# Run
go run ./cmd/inpupser

# Build for specific platform
GOOS=darwin go build ./cmd/inpupser   # macOS
GOOS=linux go build ./cmd/inpupser    # Linux

# Clean build artifacts
rm -rf bin/*
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run single test file
go test -v ./internal/actor/actor_test.go

# Run single test function
go test -v -run TestFunctionName ./internal/actor

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...

# Race detection
go test -race ./...
```

Note: No tests currently exist in this codebase. When adding tests, follow Go conventions:
- Place `*_test.go` files alongside the code they test
- Use `testing` package standard patterns

## Linting

No linter config exists. Recommended commands:

```bash
# Format code
go fmt ./...
gofmt -s -w .

# Vet for common errors
go vet ./...

# If golangci-lint installed
golangci-lint run
```

## Dependencies

```bash
# Download deps
go mod download

# Tidy deps
go mod tidy

# Update deps
go get -u ./...
```

## Project Structure

```
cmd/inpupser/main.go      # Entry point
internal/
  actor/
    actor.go              # Actor interface + ActorRequest
    collectionactor.go    # Composite pattern
    fetchactor.go         # HTTP demo actor
    testactor.go          # Rendering test actor
  render/render.go        # Main render loop
  resolution/
    resolution.go         # Platform router
    resolution_darwin.go  # macOS CGo resolution
    resolution_wayland.go # Linux Wayland resolution
```

## Code Style

### Imports
- Group: stdlib first, blank line, then external packages
- Alias raylib: `rl "github.com/gen2brain/raylib-go/raylib"`
- Sort alphabetically within groups

```go
import (
    "fmt"
    "log"

    rl "github.com/gen2brain/raylib-go/raylib"
    "github.com/mopore/go_playground/raylib/fstemplate/internal/actor"
)
```

### Naming
- Types/Interfaces: PascalCase (`FetchActor`, `Actor`, `ActorRequest`)
- Exported funcs: PascalCase (`NewTestActor`, `RenderLoop`)
- Unexported funcs: camelCase (`fetchBaselTemp`, `readPlatformResolution`)
- Constants: camelCase for package-private (`hintText`, `circleRadius`)
- Interfaces: descriptive nouns or `-er` suffix when appropriate

### Constructors
- Pattern: `NewXxx() *Xxx`
- Return pointer receiver types
- Initialize with struct literal

```go
func NewFetchActor() *FetchActor {
    a := &FetchActor{
        text:      hintText,
        bgResults: make(chan backgroundResult, 4),
    }
    return a
}
```

### Error Handling
- `panic()` for unrecoverable errors (platform detection, invalid resolution)
- `log.Println()` for non-fatal/recoverable errors
- Channel-based error propagation for goroutines
- Wrap errors with context using `fmt.Errorf()`

```go
if renderWidth == 0 || monWidth == 0 {
    errMsg := fmt.Sprintf("resolution: could not get a valid reading...")
    panic(errMsg)
}
```

### Concurrency
- Use `runtime.LockOSThread()` in main for raylib (required)
- Buffered channels for background results
- Non-blocking select with default for polling

```go
select {
case r := <-a.bgResults:
    // handle result
default:
    // no result yet
}
```

### Build Tags
- Use new-style tags: `//go:build darwin` or `//go:build linux`
- Place at top of file before package declaration

### Actor Pattern
All actors implement this interface lifecycle:
```go
type Actor interface {
    Init(w int32, h int32)
    ReadInput()
    UpdateState() []ActorRequest
    Render(w int32, h int32)
}
```

## Platform Notes

### macOS (darwin)
- Uses CGo with CoreGraphics/AppKit frameworks
- Handles HiDPI/Retina scaling via backingScaleFactor
- Build requires Xcode command line tools

### Linux (Wayland)
- Uses raylib's DPI detection
- Handles Gnome scaling (tested with Gnome 49+)
- May need additional packages for raylib deps

## Formatting

- No trailing whitespace
- Single blank line between functions
- Opening brace on same line as declaration
- Use `go fmt` before committing
