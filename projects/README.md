# Projects — build these after finishing 01–12

A ladder of projects, easiest → hardest. Each one maps to a tool you'd recognize
from the Java world, and each is chosen to exercise a specific Go skill. Build
them roughly in order; every project assumes you've done the ones above it.

For each project: start with the **MVP**, get it running, then do the milestones.
Resist adding features before the previous milestone works end to end.

---

## 1. CLI task tracker  🟢 beginner
**Java equivalent:** a small Picocli/args4j command-line app.
**You'll practice:** structs, slices, JSON files, flags, error handling.

A `todo` command that stores tasks in a JSON file.

- **MVP:** `todo add "buy milk"`, `todo list`, `todo done 2`. Persist to `~/.todo.json`.
- **M2:** add `--priority`, `--due` flags using the `flag` package.
- **M3:** colored output + filtering (`todo list --pending`).
- **Stretch:** swap `flag` for [`cobra`](https://github.com/spf13/cobra) (the CLI
  framework behind kubectl/docker) to learn the ecosystem standard.

---

## 2. Concurrent worker-pool job queue  🟢→🟡 **(recommended first real build)**
**Java equivalent:** `ThreadPoolExecutor` / Quartz / Spring `@Async`.
**You'll practice:** goroutines, channels, `sync.WaitGroup`, `context`, graceful shutdown.

A library + demo where N workers pull jobs from a queue, with retries and backoff.
This is the single best project for *getting* Go. Build directly on chapter 08.

- **MVP:** submit `Job`s to a channel; a pool of workers processes them and
  returns results on a results channel. Print a summary.
- **M2:** add **retries with exponential backoff** for jobs that return an error.
- **M3:** add **graceful shutdown** via `context.Context` — finish in-flight jobs,
  reject new ones, exit cleanly on Ctrl+C (`os/signal`).
- **M4:** add a **rate limiter** (`time.Ticker` or `golang.org/x/time/rate`).
- **Stretch:** expose it as an HTTP API (`POST /jobs`) using chapter 10.

---

## 3. In-memory cache with TTL + a TCP server  🟡 intermediate
**Java equivalent:** Ehcache / a mini Redis.
**You'll practice:** maps + mutexes, background goroutines, `net` (raw TCP), protocols.

- **MVP:** a `Cache` type with `Set(key, val, ttl)`, `Get`, `Delete`, guarded by a
  `sync.RWMutex`. Unit-test it (chapter 11).
- **M2:** a background goroutine that evicts expired keys periodically.
- **M3:** wrap it in a **TCP server** (`net.Listen`) speaking a simple text protocol:
  `SET foo bar 60`, `GET foo`. Handle each connection in its own goroutine.
- **M4:** add **LRU eviction** with a max size (container/list + map).
- **Stretch:** make it a tiny Redis clone — support `INCR`, `TTL`, `DEL`.

---

## 4. URL shortener (REST API + Postgres)  🟡 intermediate
**Java equivalent:** a Spring Boot CRUD service.
**You'll practice:** `net/http`, JSON, `database/sql`, migrations, config, layering.

The most directly job-relevant project — it mirrors everyday backend Java work.

- **MVP:** `POST /shorten {"url":"..."}` returns a short code; `GET /{code}`
  redirects. In-memory store first (build on chapter 10).
- **M2:** persist to **Postgres** via `database/sql` + the `pgx` driver. Add a
  migration (raw SQL or [`golang-migrate`](https://github.com/golang-migrate/migrate)).
- **M3:** adopt the `cmd/ + internal/` layout from chapter 12 (handler/store/config layers).
- **M4:** add **config via env vars**, structured logging (`log/slog`), and a `/health` endpoint.
- **M5:** add tests with `httptest` and a test database.
- **Stretch:** Dockerize it; add click-count analytics.

---

## 5. HTTP load balancer / reverse proxy  🟠 advanced
**Java equivalent:** something you'd build on Netty.
**You'll practice:** `net/http/httputil`, concurrency, health checks, algorithms.

- **MVP:** round-robin proxy in front of 2–3 backend servers using
  `httputil.NewSingleHostReverseProxy`.
- **M2:** periodic **health checks**; skip unhealthy backends.
- **M3:** swap algorithms (least-connections, weighted) behind an interface (chapter 06).
- **Stretch:** add metrics + a `/stats` page.

---

## 6. Key-value database with a write-ahead log  🔴 ambitious
**Java equivalent:** an embedded store like MapDB / a teaching RocksDB.
**You'll practice:** file I/O, encoding, durability, indexing, recovery.

The "I really understand systems now" project. Take your time.

- **MVP:** append every `SET`/`DEL` to a **write-ahead log** file; rebuild an
  in-memory index on startup by replaying the log.
- **M2:** **compaction** — periodically rewrite the log dropping dead entries.
- **M3:** add a simple on-disk index so the dataset can exceed RAM.
- **Stretch:** explore an **LSM-tree** or **B-tree** design; add basic transactions.

---

## How to work on a project

```bash
mkdir -p ~/projects/jobqueue && cd ~/projects/jobqueue
go mod init github.com/you/jobqueue      # see chapter 12
# write cmd/main.go, build it up milestone by milestone
go run . ; go test ./... ; go vet ./... ; gofmt -w .
```

Commit after each milestone. When stuck, the Go compiler + `go vet` + the
`-race` detector are your best teachers. Have fun — and ask me to scaffold any
of these into a starter repo when you're ready.
