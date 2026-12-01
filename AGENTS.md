# Repository Guidelines

## Project Structure & Module Organization

This repository is a collection of small, standalone Go command-line tools. Each tool lives in its own top-level directory with an independent Go module:

```
gotools/
└── rename/            # Batch filename string-replacement tool
    ├── go.mod         # Module definition (module rename)
    ├── main.go        # Single-file CLI implementation
    └── rename-tool    # Compiled binary (do not commit)
```

New tools should follow the same pattern: one directory per tool, its own `go.mod`, and a `main` package. Keep tools self-contained with zero or minimal third-party dependencies.

## Build, Test, and Development Commands

All commands run from within a tool's directory (e.g., `rename/`):

```bash
go build -o rename-tool .   # Compile the tool
go vet ./...                # Static analysis
go test ./...               # Run tests
gofmt -w .                  # Format all Go files
```

On this machine, the Go toolchain is at `/Users/ikkag/Development/go/bin/` if `go` is not on `PATH`.

## Coding Style & Naming Conventions

- Format all code with `gofmt` before committing; run `go vet` to catch common issues.
- Use standard Go naming: `PascalCase` for exported identifiers, `camelCase` otherwise, short lowercase package names.
- Prefer the standard library; flag-based CLIs use the `flag` package with lowercase flag names (e.g., `-dir`, `-from`, `-dry`).
- Keep CLIs non-destructive by default: provide a `-dry` (dry-run) mode and never overwrite existing files silently.
- Comments may be written in Chinese or English; keep them concise and explain intent.

## Testing Guidelines

- Use Go's built-in `testing` package; name test files `*_test.go` and functions `TestXxx`.
- For CLI tools, prefer table-driven tests on pure logic (e.g., name-matching/replacement), and use `t.TempDir()` for filesystem operations.
- Run `go test ./...` from the tool's directory before submitting changes.

## Commit & Pull Request Guidelines

No Git history exists yet; adopt these conventions going forward:

- Use short, imperative commit messages, optionally prefixed with the tool name (e.g., `rename: add -interval rate limiting`).
- Keep each commit focused on a single tool or change.
- PRs should describe the change, show example command output for CLI behavior changes, and confirm `go vet` and `go test` pass.
