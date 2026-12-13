# Project Walkthroughs — CloudSEK Interview

**For:** Vinit Chokshi (SDE-1 Backend), Node.js/JS + tech stack focus

---

## How to Use This Document

Vinit will likely ask: *"Walk me through your projects."* For each project, have ready:
1. **What it does** (1 sentence)
2. **The problem you were solving** (why it exists)
3. **One specific design decision** (depth over breadth)
4. **What you'd do differently** (shows growth)

Then pivot: *"Here's how this maps to what you do at CloudSEK..."*

---

# 1. Machina — Asynchronous Job Execution Engine

**Module:** `github.com/ri5hii/Machina`
**Go:** 1.25.7, ~2,415 LOC across 20 files
**Deps:** `golang.org/x/sync` (errgroup)
**Version:** v0.4

---

## One-Liner

> "Machina is a bounded, concurrent job execution engine with a pluggable job profile system — submit jobs via HTTP/CLI, get back an ID, poll for results. Worker pool, bounded queue, interface-based profiles."

## The Problem

Most job queue libraries are either too opinionated (Celery, BullMQ) or couple submission with execution. Machina decouples them: submit is async, execution is in a worker pool, and the job type system is purely interface-based — no base struct, no codegen, just Go interfaces.

## Architecture

```
Client ──POST /jobs──► API ──► Engine ──► Queue (chan) ──► Worker Pool
                            │                              ├─ SingleRunJob
                            │                              └─ BatchProcessingJob
                            └──► Store (in-memory, RWMutex)
                                    └─ pending → running → completed/failed
```

## Key Design Decisions

### 1. Interface-Based Job Profiles (not a base type)

```go
// Both interfaces — not a base struct
type SingleRunJob interface {
    Run(ctx context.Context) (any, error)
}

type BatchProcessingJob interface {
    Scan() []Item
    ChunkSize() int
    RunBatch(ctx context.Context, items []Item) (any, error)
    Aggregate(partials []any) (any, error)
}
```

The worker uses a **type-switch** to detect which profile a job implements:

```go
switch j := submission.Job.(type) {
case jobs.BatchProcessingJob:
    return executeBatch(ctx, j, ...)
case jobs.SingleRunJob:
    return j.Run(ctx)
}
```

**Why this matters:** Adding a new profile (e.g., `RetryableJob`) means defining a new interface and adding one `case` — no base struct changes, no codegen. Go's structural typing handles it.

**Interview angle:** "This is similar to how Node.js stream types work — Readable/Writable/Transform/Duplex are interfaces you implement, not classes you extend."

### 2. Bounded Queue with Non-Blocking Enqueue

```go
select {
case eng.queue <- jobs.JobSubmission{JobID: id, Job: job}:
    return id, nil
default:
    return "", fmt.Errorf("queue is full — %d capacity", cap(eng.queue))
}
```

**Why this matters:** No unbounded growth. If all workers are busy and the queue is full, the caller gets immediate 503 instead of blocking indefinitely. This is essential for production systems.

**Interview angle:** "In Node.js, you'd use a library like Bull or BullMQ for this, or implement backpressure manually with a bounded array + EventEmitter. The principle is the same."

### 3. Batch Fan-Out with errgroup

```go
func executeBatch(ctx context.Context, job jobs.BatchProcessingJob, ...) (any, error) {
    items := job.Scan()
    chunks := partition(items, job.ChunkSize())
    partials := make([]any, len(chunks))

    errGroup, errGroupCtx := errgroup.WithContext(ctx)
    for i, chunk := range chunks {
        i, chunk := i, chunk  // capture loop vars
        errGroup.Go(func() error {
            partial, err := job.RunBatch(errGroupCtx, chunk)
            if err == nil {
                partials[i] = partial
            }
            return err
        })
    }
    if err := errGroup.Wait(); err != nil {
        return nil, fmt.Errorf("batch failed: %w", err)
    }
    return job.Aggregate(partials)
}
```

**Why this matters:** The job declares `ChunkSize()` — the engine owns parallelism. First error cancels all other chunks via context propagation (errgroup does this automatically). The pre-allocated `partials` slice means each goroutine writes to its own index — no mutex needed.

**Edge case discussed:** "What if a chunk panics?" → `SafeExecute` wraps in `defer recover()`, converts panic to error, marks job failed, worker goroutine survives.

**Interview angle:** "This maps to Promise.allSettled in Node.js — fan out work, collect results, handle partial failures. errgroup.WithContext is like an AbortController that propagates the first error."

### 4. In-Memory Store with RWMutex

```go
type JobStore struct {
    mutex     sync.RWMutex
    jobRecord map[string]*JobRecord  // map[id]
}

func (s *JobStore) Get(id string) (*JobRecord, bool) {
    s.mutex.RLock()
    defer s.mutex.RUnlock()
    rec, ok := s.jobRecord[id]
    return rec, ok
}
```

**Why this matters:** Reads (`RLock`) don't block other reads — only writes (`Lock`) block. For a job queue where status polling is the most frequent operation, this matters.

**What's missing:** No persistence. In production, you'd swap in a PostgreSQL/Redis backend behind the same interface.

**Interview angle:** "The store interface is analogous to a Map in Node.js protected by a mutex — or you'd use `async-mutex` or just serialize through the event loop."

### 5. Graceful Shutdown via Signal + Context

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
<-ctx.Done()

// 1. Stop accepting new requests
server.Shutdown(ctx)
// 2. Close queue (via sync.Once)
close(eng.queue)
// 3. Wait for workers to finish current jobs
workerPool.Wait()
// 4. Mark engine as shutdown
eng.status.Store(Shutdown)
```

**Why this matters:** Jobs in flight finish. Channel close is protected by `sync.Once` (safe against multiple SIGTERMs). Workers draining the queue see zero-value `JobSubmission` and exit their loop.

**Interview angle:** "In Node.js, you'd listen for `process.on('SIGTERM')`, call `server.close()`, then drain your worker queue before exiting."

### Go's Async Model

Go achieves concurrency through goroutines — lightweight, user-space threads that are M:N scheduled. This means thousands of goroutines can be multiplexed onto a handful of OS threads by the Go runtime scheduler using the M:P:G model — M being OS threads, P being logical processors, G being goroutines. Unlike Node.js's single-threaded event loop where you yield cooperatively via callbacks or async/await, Go's scheduler handles preemptive scheduling of goroutines automatically. A goroutine blocks only on channel operations, system calls, or synchronization primitives — otherwise the scheduler transparently continues executing other goroutines on the available OS threads.

Goroutines communicate via channels, which implement the CSP model. A channel is a typed conduit — you send a value of a specific type on one end and receive it on the other. By default, channels are synchronous: a send blocks until a receive is ready and vice versa. A buffered channel decouples the two — the send blocks only when the buffer is full. This is the foundation of Machina's worker pool.

### Worker Pool Architecture

Machina's worker pool is a fixed set of goroutines pulling jobs from a single buffered channel:

```go
queue := make(chan JobSubmission, queueSize)
```

Workers are started at init time as goroutines, each running a loop that ranges over the queue channel:

```go
for submission := range queue {
    SafeExecute(ctx, submission)
}
```

The worker count is configurable and the pool size never changes at runtime — this is intentional to keep resource usage predictable.

### Backpressure via Bounded Queue

When a job is submitted, the engine attempts a non-blocking send using a select statement with a default case:

```go
select {
case queue <- submission:
    return id, nil
default:
    return "", fmt.Errorf("queue is full")
}
```

If the queue is at capacity, the caller gets an immediate rejection instead of blocking indefinitely. This provides backpressure — the system tells the caller "I'm busy, try again later" rather than unboundedly growing memory. In Machina, the queue size and worker count are configurable at startup, making it adaptable to different workloads.

### Safe Execution with Panic Recovery

Each job execution is wrapped in a deferred recover so that a single panicking job doesn't tear down a worker goroutine:

```go
func (pool *WorkerPool) SafeExecute(submission JobSubmission, workerID int) (result any, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("job panicked: %v", r)
        }
    }()
    // Execute based on profile type...
}
```

The worker goroutine survives and continues processing the queue.

### Batch Processing with errgroup

For batch jobs, Machina partitions items into chunks and processes them in parallel using Go's errgroup:

```go
errGroup, errGroupCtx := errgroup.WithContext(ctx)
for i, chunk := range chunks {
    i, chunk := i, chunk
    errGroup.Go(func() error {
        partial, err := job.RunBatch(errGroupCtx, chunk)
        if err == nil {
            partials[i] = partial
        }
        return err
    })
}
err = errGroup.Wait()
```

errgroup propagates the first error: when any chunk fails, the derived context cancels, signalling all other in-flight chunks to stop. Partial results from successful chunks are still collected. This maps to Promise.allSettled with an AbortController in Node.js.

### Graceful Shutdown

Shutdown follows a strict sequence: a SIGINT or SIGTERM triggers a NotifyContext, the HTTP server stops accepting new requests, the queue channel is closed via sync.Once (guarding against duplicate signals), workers drain remaining jobs, and WaitGroup blocks until all workers finish. The engine atomically transitions its lifecycle state via atomic.Value so that in-flight submissions during shutdown are rejected cleanly.

---

## What You'd Do Differently

1. **Replace in-memory store with PostgreSQL** — now it's ephemeral
2. **Add job priorities** — currently FIFO only
3. **Extract worker pool into a standalone package** — not tied to Machina
4. **Add middleware chain** for auth, logging, rate limiting

---

## Machina → Node.js Translation

| Machina (Go) | Node.js equivalent |
|---|---|
| Bounded `chan` + `select default` | Bull/BullMQ queue with `LIMIT` + backpressure |
| `errgroup` fan-out | `Promise.allSettled()` with `AbortController` |
| `type-switch` on interface | Duck-typing / `typeof` checks |
| `SafeExecute` + `defer recover()` | `try/catch` wrapping each worker |
| `sync.RWMutex` | `async-mutex` or event-loop serialization |
| `signal.NotifyContext` | `process.on('SIGTERM')` |
| `sync.Once` close channel | `once()` from `lodash` or boolean guard |

---

---

# 2. Peony — Cognitive Holding Space (CLI)

**Module:** `github.com/ri5hii/peony`
**Go:** 1.25.6, ~2,772 LOC across 9 files
**Deps:** `modernc.org/sqlite` (pure-Go, CGo-free SQLite)
**Version:** v0.4

---

## One-Liner

> "Peony is a CLI tool for capturing, deferring, and tending half-formed thoughts — think of it as an event-sourced notepad with a time-aware settling mechanic."

## The Problem

Task managers assume you know what to do. Notes apps assume you'll organize. Peony sits in the middle: it's for thoughts that aren't ready to be tasks or notes yet. The core idea: **capture → let settle → tend → evolve or release**, enforced by a configurable waiting period (default 18h).

## Architecture

```
User Terminal
    │
    ├─ add "idea"    → SQLite: thoughts + events append
    ├─ view          → paginated list (LIMIT/OFFSET)
    ├─ tend <id>     → open $EDITOR → transition state
    ├─ evolve <id>   → mark as evolved (terminal)
    └─ release <id>  → delete + reindex IDs

SQLite Database (~/.local/share/peony/peony.db)
    ├─ thoughts (id, content, current_state, ...)
    ├─ events (id, thought_id, kind, previous_state, next_state, note)
    └─ schema_migrations (version)
```

## Key Design Decisions

### 1. Append-Only Event Log with Snapshot

Two tables: `thoughts` (current state) + `events` (every transition):

```go
type Event struct {
    ID            int64
    ThoughtID     int64
    Kind          string     // "captured", "tended", "evolved", "released"
    At            time.Time
    PreviousState *State     // nullable (capture has no previous)
    NextState     *State
    Note          *string    // optional reflection note
}
```

**Why not just store the current state?** Auditability. You can replay any thought's entire lifecycle. The `current_state` on `thoughts` is a read-model optimization — avoids replaying events on every read.

**Interview angle:** "This is a miniature event-sourcing / CQRS pattern. CloudSEK's XVigil platform monitors threat signals — event sourcing maps directly to how you'd track threat lifecycle: detected → analyzed → escalated → resolved."

### 2. Time-Based Eligibility (not push-based)

```go
// eligibility_at = now + SettleDuration (18h default)
INSERT INTO thoughts (eligibility_at, ...) VALUES (datetime('now', '+18 hours'), ...)

// Query for tend-eligible thoughts:
SELECT ... FROM thoughts
WHERE current_state IN ('captured', 'resting')
  AND eligibility_at <= datetime('now')
```

**Why this matters:** No cron, no goroutines, no push notifications. The user polls, the system responds. This is the "time-aware, not time-driven" philosophy.

**Interview angle:** "For a job queue, you'd use a similar pattern — poll for eligible jobs with `WHERE scheduled_at <= NOW()` instead of running a scheduler."

### 3. ID Reindexing with FK Deferral

```go
func (s *Store) ReindexThoughtIDs() error {
    // Phase 1: Map old IDs → negative temp IDs
    UPDATE thoughts SET id = -id;
    // Phase 2: Assign new sequential IDs
    UPDATE thoughts SET id = (SELECT COUNT(*) FROM thoughts t2 WHERE t2.id <= -thoughts.id);
    // Phase 3: Update events.thought_id references
    // Uses PRAGMA defer_foreign_keys = ON
}
```

**Why this matters:** Releasing a thought leaves a gap in auto-increment IDs. Reindexing makes IDs dense again. The two-phase negative-ID approach avoids FK violations during the swap.

**Interview angle:** "This is a niche problem — you'd only care about DENSE IDs if users reference them directly (like Peony does in CLI). Most systems just live with gaps."

### 4. Editor Integration via Temp Files

```go
func OpenEditorWithTemplate(content, note string) (*string, *string, error) {
    file, _ := os.CreateTemp("", "peonyTend.txt")
    defer os.Remove(file.Name())

    template := fmt.Sprintf("--- content ---\n%s\n--- note ---\n%s", content, note)
    file.WriteString(template)
    file.Close()

    // Launch $EDITOR with --wait
    cmd := exec.Command(editor, "--wait", file.Name())
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Run()

    // Parse result
    return parseSections(file.Name())
}
```

**Why this matters:** Users get their native editing experience (vim, neovim, VSCode) instead of forced inline input. The `--- content ---` / `--- note ---` delimiter is a simple protocol.

### 5. Change Detection via File-Based IPC

```go
func DidCountTendChange(newCount int) bool {
    data, _ := os.ReadFile("/tmp/peony_last_tendReady_count")
    lastCount, _ := strconv.Atoi(string(data))
    if newCount != lastCount {
        os.WriteFile("/tmp/peony_last_tendReady_count", []byte(strconv.Itoa(newCount)), 0644)
        return true
    }
    return false
}
```

**Why this matters:** Without this, every `peony view` would print "N thoughts feel ready" even if nothing changed. The temp file tracks the last known count between CLI invocations.

**Fragile but pragmatic:** Temp file can be deleted, corrupted, or stale on multi-user systems. In production, you'd use a proper state file or DB.

### 6. Layered Pagination (known code smell)

Every list command (`view`, `tend`, `evolve`) duplicates the same `[n]ext`, `[p]rev`, `[q]uit` loop. This is a refactoring opportunity — extract into a shared `Paginator` type.

---

## What You'd Do Differently

1. **Extract pagination into a reusable component** — 3 copies of the same loop
2. **Add a SQLite CHECK constraint on `current_state`** — currently accepts any string
3. **Make `events` the source of truth, not `thoughts`** — full event sourcing
4. **Add `-json` flag** for piping into other tools

---

## Peony → Node.js Translation

| Peony (Go/SQLite) | Node.js equivalent |
|---|---|
| `modernc.org/sqlite` | `better-sqlite3` or `sql.js` |
| `database/sql` + prepared stmts | `node-postgres` or `knex` query builder |
| `sync.Once` config load | `let config; export getConfig = () => config ??= load()` |
| `sql.NullString` pattern | `result ?? null` |
| Event sourcing pattern | EventEmitter + append-only file/log |
| CLI with `flag` package | `commander` or `yargs` |

---

---

# 3. ChaoSwap — Terminal Chess Variant (TUI)

**Module:** `github.com/ri5hii/ChaoSwap`
**Go:** 1.25.6, ~3,000+ LOC
**Deps:** `github.com/charmbracelet/bubbletea` (TUI framework)
**Current:** Normal chess engine fully implemented, Chaos variant engine is a stub

---

## One-Liner

> "ChaoSwap is a terminal-based chess variant where instead of a normal move, you can spend your turn swapping two of your own pieces randomly."

## Architecture

```
main.go ──► Bubble Tea Program
    │
    ├── Model (state)
    │   ├── board *BoardState (engine)
    │   ├── mode string (normal/chaos)
    │   ├── input string (move notation buffer)
    │   ├── moveLog []MoveRecord
    │   └── awaitingPromotion bool
    │
    ├── Update (event reducer)
    │   ├── handleMoveInput()   → ApplyMoveNotation()
    │   ├── handleCommand()     → :help, :quit
    │   └── handlePromotionSelection()
    │
    └── View (render)
        ├── renderBoard()       → ASCII grid
        └── renderMoveLog()     → side-by-side move history
```

## Key Design Decisions

### 1. Elm Architecture (MVU via Bubble Tea)

```
Model ──► Update (on Msg) ──► View (from Model)
   ▲                              │
   └──────────────────────────────┘
```

Model is the single source of truth. Update returns a new model. View renders from model. This makes the entire app deterministic — given the same model + message, you always get the same output.

**Interview angle:** "This is like Redux in the React ecosystem — single store, dispatched actions, pure reducers."

### 2. MakeMove / TryMove / UndoMove (Three Pillars of Move Execution)

```go
// MakeMove: validates everything including king safety
func (b *BoardState) MakeMove(piece Piece, from, to Square, promo PieceType) (*Undo, error)

// TryMove: applies move WITHOUT king safety check (for probing)
func (b *BoardState) TryMove(piece Piece, from, to Square, promo PieceType) (*Undo, error)

// UndoMove: restores board + castling + en passant + side to move
func UndoMove(board *BoardState, undo Undo)
```

**Why two variants?** `IsCheckMate` and `IsStaleMate` need to test candidate moves without committing to them. If they called `MakeMove`, the king safety check would cause infinite recursion (checking a move to see if it resolves check calls `InCheck` which...). `TryMove` + `UndoMove` breaks this cycle.

```go
func (b *BoardState) IsCheckMate() (bool, error) {
    if !inCheck { return false, nil }
    candidates := b.AppendPseudoLegalMovesForSide(nil, b.SideToMove)
    for _, c := range candidates {
        undo, err := b.TryMove(piece, c.From, c.To, c.Promotion)
        // If any candidate resolves check → not mate
        if !inCheckAfter {
            return false, nil
        }
        UndoMove(b, *undo)
    }
    return true, nil
}
```

### 3. Pseudo-Legal → Legal Move Generation

Two-phase approach:
1. `AppendPseudoLegalMovesForSide()` — generates all moves that obey piece movement rules, ignoring pins and king safety
2. `IsMoveLegal()` — applies `TryMove` + `InCheck` to filter

**Why?** Performance. Stalemate/mate detection iterates all candidates and checks each with `IsMoveLegal`. If generation already filtered pins, you'd have to do the work twice.

### 4. Castling Rights as Irreversible Bitmask

```go
const (
    WhiteKingSide  = 1 << 0
    WhiteQueenSide = 1 << 1
    BlackKingSide  = 1 << 2
    BlackQueenSide = 1 << 3
)

// Rights can ONLY be cleared — never re-granted
board.CastlingRights &^= WhiteKingSide | WhiteQueenSide
```

**Why `&^=`?** Once castling rights are lost (king moved, rook moved, rook captured), they're gone permanently. The bitmask can only lose bits. This is important for Chaos variant because swapping a rook away from its starting square also revokes the right.

### 5. Interactive Promotion (Two-Phase)

If a pawn reaches the last rank without a promotion suffix (e.g., `e7e8` instead of `e7e8q`), the UI transitions to `awaitingPromotion` mode with `promotionFrom`/`promotionTo` stored. The next keystroke (q/r/b/n) completes the move.

---

## What You'd Do Differently

1. **Fix the Chaos stub** — the swap engine exists as a skeleton with empty function bodies
2. **Add `DrawByRepetition`** — currently a stub returning false
3. **Add game serialization** — save/load PGN
4. **Perft testing** — move generation correctness benchmark
5. **Extract the chess engine into its own module** — reusable library

---

## ChaoSwap → Node.js Translation

| ChaoSwap (Go/Bubble Tea) | Node.js equivalent |
|---|---|
| Bubble Tea MVU | React + Redux |
| `tea.Msg` interface | Redux actions |
| `Model.Update()` reducer | `reducer(state, action)` |
| `Model.View()` render | React component render |
| `type-switch` on msg type | `switch(action.type)` |
| `engine-normal` / `engine-chaos` | Strategy pattern with duck-typing |
| Bitmask castling rights | Bitwise on `number` |

---

---

# Cross-Project Themes (For the Interviewer)

These show **systematic thinking** across all three projects:

## 1. Clean Layered Architecture

Every project has strict dependency direction:
- **Machina:** `cmd → api → engine → worker → storage → jobs`
- **Peony:** `cmd → storage → core`
- **ChaoSwap:** `tui → engine` (engine never imports TUI)

**Why:** Testability, swapping implementations, reasoning about each layer independently.

## 2. Interface/Contract-First Design

- **Machina:** `SingleRunJob` / `BatchProcessingJob` interfaces
- **Peony:** `State` type + event sourcing contract
- **ChaoSwap:** Engine separated by `engine-normal` / `engine-chaos` packages

**Why:** Adding new behavior doesn't change existing code. In Machina, adding a job profile = new interface + one switch case.

## 3. Defensive Error Handling

- Error wrapping with `%w` throughout
- Deferred rollback before commit (Peony)
- `defer recover()` in worker pool (Machina)
- `TryMove` + `defer UndoMove` in chess engine (ChaoSwap)

**Pattern:** "Do the thing → if it fails, undo cleanly → return error to caller." Never leave state corrupted.

## 4. Concurrency Awareness

- **Machina:** Worker pool, bounded queue, errgroup, RWMutex
- **Peony:** `sync.Once` for config (no goroutines — CLI is naturally sequential)
- **ChaoSwap:** Bubble Tea's internal message passing (single-threaded model)

**Conscious choice:** Each project uses exactly the concurrency it needs — no more.

## 5. No External Framework Dependencies (except TUI)

- Machina: `golang.org/x/sync` only
- Peony: `modernc.org/sqlite` only
- ChaoSwap: `bubbletea` only (and that's a TUI framework, not a backend framework)

**Why:** Minimizes supply chain risk, easier to understand full codebase, forces deeper understanding of fundamentals.

---

# Interview Scripts

## If they ask: "How is this relevant to CloudSEK?"

**Machina:**
> "CloudSEK's backend stack includes both Go and Node.js. Machina's job queue architecture — bounded queue, worker pool, async execution with polling — is a pattern you'd see in any backend that processes work asynchronously. At CloudSEK, this maps to threat data acquisition pipelines: scan jobs come in, get queued, workers process them, results get stored. The interface-based job profile system means adding a new scanner type doesn't touch existing code — you just implement the interface."

**Peony:**
> "Peony's event sourcing pattern — an append-only event log with a cached read model — is relevant to how you'd track threat lifecycle events. CloudSEK's XVigil monitors threats across surface, deep, and dark web. Each detection event is immutable, each state transition is auditable, and the event history is the source of truth. The `current_state` column is just a materialized snapshot for fast reads."

**ChaoSwap:**
> "ChaosSwap shows I understand state machines, game logic, and UI separation — relevant for building interactive UIs on top of backend services. The Elm architecture (MVU) is the same pattern used by frontend teams working on CloudSEK's XVigil dashboard."

## If they ask: "Why Go and not Node.js?"

> "I chose Go because I wanted to understand concurrency at a fundamental level — goroutines, channels, the scheduler. Node.js abstracts this behind the event loop and async/await. Now that I have that foundation, I can pick up Node.js and understand exactly what the event loop is doing under the hood. The patterns transfer directly: a channel in Go is an EventEmitter in Node, a goroutine is an async function, an errgroup is Promise.allSettled."

## If they ask: "What would you build next?"

> "I'd add a PostgreSQL backend to Machina — the store interface is designed for this swap. Then I'd implement the Chaos variant engine for ChaoSwap — the contract is already designed, the normal engine is fully working, the TUI just needs the swap mechanic wired in. For Peony, I'd extract the pagination into a reusable component and add JSON output for piping."
