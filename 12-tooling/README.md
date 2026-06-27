# 12 — Tooling, Modules & Project Layout

No `.go` file to run here — this chapter is about the toolchain and how real Go
projects are organized. Coming from Java, this replaces Maven/Gradle, `pom.xml`,
and the `src/main/java` layout.

## Modules (`go mod`) — your build/dependency manager

A **module** is a collection of packages versioned together. It's defined by a
`go.mod` file at the repo root (this repo already has one).

```bash
go mod init github.com/you/myapp   # create go.mod for a new project
go get github.com/some/dep@v1.2.3  # add a dependency (writes go.mod + go.sum)
go get -u ./...                    # upgrade dependencies
go mod tidy                        # add missing + remove unused deps (run often!)
go mod download                    # download deps without building
```

- **`go.mod`** = your `pom.xml` / `build.gradle` — module name, Go version, deps.
- **`go.sum`** = lockfile with checksums (commit it).
- Dependencies are cached globally and fetched on demand. No "fat jars."

## Packages

- A **package** = all `.go` files in one directory. The directory name and the
  `package` line usually match.
- **Exported vs unexported is by CASE**, not keywords:
  - `Capitalized` = exported (public outside the package).
  - `lowercase` = unexported (package-private).
  - JAVA: there's no `public`/`private` keyword — capitalization IS the access modifier.
- Import with the full module path: `import "github.com/you/myapp/internal/store"`.
- `import "fmt"` etc. pull from the standard library.

## The everyday commands

```bash
go run ./path/to/pkg   # compile + run (no binary left behind)
go build ./...         # compile everything; produces binaries for main packages
go build -o app ./cmd/app   # build a named binary
go install ./cmd/app   # build + put binary in $GOPATH/bin (on your PATH)
go test ./...          # run all tests in the module
go vet ./...           # report suspicious constructs (free bug-catching)
gofmt -w .             # auto-format all code (Go has ONE canonical style)
go fmt ./...           # same, module-aware wrapper
go doc fmt.Println     # read docs in the terminal
go clean -cache        # clear build cache if things get weird
```

> **Formatting is not optional in Go culture.** `gofmt` decides style; nobody argues
> about it. Configure your editor to run `gofmt`/`goimports` on save.

Useful extra tools to install once you're comfortable:

```bash
go install golang.org/x/tools/cmd/goimports@latest   # auto-manage imports
go install honnef.co/go/tools/cmd/staticcheck@latest # stronger linter
```

## Recommended project layout (for the projects/ folder)

The community convention for a non-trivial app:

```
myapp/
├── go.mod
├── go.sum
├── cmd/                      # entry points — one folder per binary
│   └── server/
│       └── main.go           # thin: wire things up, call into internal/
├── internal/                 # private packages — NOT importable by other modules
│   ├── store/                # data access
│   │   └── store.go
│   ├── handler/              # http handlers
│   │   └── handler.go
│   └── config/
│       └── config.go
├── pkg/                      # (optional) libraries meant to be imported by others
└── README.md
```

Key ideas:
- **`cmd/<name>/main.go`** stays tiny. Real logic lives in packages.
- **`internal/`** is special: the Go toolchain forbids importing it from outside
  your module. Great for keeping your guts private.
- Start flat (one `main.go`) and grow into this only when it earns its keep.
  Don't over-engineer a 200-line program into 10 packages.

## The `-race` detector (you'll love this)

Go ships a built-in data race detector. Use it whenever you write concurrent code:

```bash
go run -race ./08-concurrency
go test -race ./...
```

It catches the bugs that are nearly impossible to find by reading code.

---

Next stop: [`../projects/README.md`](../projects/README.md) — pick a project and build it.
