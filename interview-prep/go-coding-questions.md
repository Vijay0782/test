# Go Coding Questions — CloudSEK Interview

**Audience:** peer-tech (Vinit Chokshi, SDE-1 Backend)
**Read time:** ~25 min
**Difficulty:** Intern / Early Career
**Theme:** Practical backend patterns (what they actually use at CloudSEK)

---

## Section 0: Setting Up a Simple REST API

### Q0: Build a basic HTTP server with CRUD routes

**Prompt:** Write a minimal REST API server in Go that manages a list of items. It should support:
- `GET /items` — list all items
- `POST /items` — create an item (accept JSON body with `name` field)
- `GET /items/{id}` — get one item by ID
- `PUT /items/{id}` — update an item
- `DELETE /items/{id}` — delete an item

Use an in-memory store, return appropriate HTTP status codes, and handle errors properly.

**Solution:**

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "strings"
    "sync"
    "time"
)

// Item represents a resource in our store
type Item struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    CreatedAt time.Time `json:"created_at"`
}

// Store is an in-memory, thread-safe repository
type Store struct {
    mu     sync.RWMutex
    items  map[int]Item
    nextID int
}

func NewStore() *Store {
    return &Store{
        items:  make(map[int]Item),
        nextID: 1,
    }
}

func (s *Store) Create(name string) Item {
    s.mu.Lock()
    defer s.mu.Unlock()
    item := Item{
        ID:        s.nextID,
        Name:      name,
        CreatedAt: time.Now().UTC(),
    }
    s.items[item.ID] = item
    s.nextID++
    return item
}

func (s *Store) GetAll() []Item {
    s.mu.RLock()
    defer s.mu.RUnlock()
    result := make([]Item, 0, len(s.items))
    for _, item := range s.items {
        result = append(result, item)
    }
    return result
}

func (s *Store) GetByID(id int) (Item, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    item, ok := s.items[id]
    return item, ok
}

func (s *Store) Update(id int, name string) (Item, bool) {
    s.mu.Lock()
    defer s.mu.Unlock()
    item, ok := s.items[id]
    if !ok {
        return Item{}, false
    }
    item.Name = name
    s.items[id] = item
    return item, true
}

func (s *Store) Delete(id int) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    _, ok := s.items[id]
    if ok {
        delete(s.items, id)
    }
    return ok
}

// --- HTTP Handlers ---

type Server struct {
    store *Store
    mux   *http.ServeMux
}

func NewServer(store *Store) *Server {
    s := &Server{
        store: store,
        mux:   http.NewServeMux(),
    }
    s.registerRoutes()
    return s
}

func (s *Server) registerRoutes() {
    s.mux.HandleFunc("GET /items", s.handleListItems)
    s.mux.HandleFunc("POST /items", s.handleCreateItem)
    s.mux.HandleFunc("GET /items/{id}", s.handleGetItem)
    s.mux.HandleFunc("PUT /items/{id}", s.handleUpdateItem)
    s.mux.HandleFunc("DELETE /items/{id}", s.handleDeleteItem)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    s.mux.ServeHTTP(w, r)
}

// Helpers

func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
    writeJSON(w, status, map[string]string{"error": msg})
}

// Handlers

func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
    items := s.store.GetAll()
    if items == nil {
        items = []Item{} // return [] not null
    }
    writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateItem(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Name string `json:"name"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON")
        return
    }
    if strings.TrimSpace(req.Name) == "" {
        writeError(w, http.StatusUnprocessableEntity, "name is required")
        return
    }
    item := s.store.Create(strings.TrimSpace(req.Name))
    writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleGetItem(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        writeError(w, http.StatusBadRequest, "invalid id")
        return
    }
    item, ok := s.store.GetByID(id)
    if !ok {
        writeError(w, http.StatusNotFound, "item not found")
        return
    }
    writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleUpdateItem(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        writeError(w, http.StatusBadRequest, "invalid id")
        return
    }

    var req struct {
        Name string `json:"name"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid JSON")
        return
    }
    if strings.TrimSpace(req.Name) == "" {
        writeError(w, http.StatusUnprocessableEntity, "name is required")
        return
    }

    item, ok := s.store.Update(id, strings.TrimSpace(req.Name))
    if !ok {
        writeError(w, http.StatusNotFound, "item not found")
        return
    }
    writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        writeError(w, http.StatusBadRequest, "invalid id")
        return
    }
    if !s.store.Delete(id) {
        writeError(w, http.StatusNotFound, "item not found")
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

// --- Entrypoint ---

func main() {
    store := NewStore()
    server := NewServer(store)

    addr := ":8080"
    log.Printf("listening on %s", addr)
    log.Fatal(http.ListenAndServe(addr, server))
}
```

**Key points to discuss:**
- **Go 1.22+ enhanced ServeMux** — method-based routing (`"GET /items/{id}"`) and `r.PathValue("id")` for path parameters. No external router needed.
- **RWMutex** — reads (`RLock`) don't block other reads; writes (`Lock`) block everything. Appropriate here because GET/list (reads) are far more frequent than POST/PUT/DELETE (writes).
- **`[]Item{}` vs `nil`** — returning an empty slice instead of nil ensures JSON is `[]` not `null`.
- **Status codes** — `201 Created`, `204 No Content`, `400 Bad Request`, `404 Not Found`, `422 Unprocessable Entity`.
- **`TrimSpace` validation** — checks for whitespace-only names. A real app would use a validation library.
- **`NewServer` receiving `*Store`** — dependency injection without a framework. Store can be swapped for a database-backed implementation.

**Variations to expect:**
- "Add a `limit` and `offset` query parameter to GET /items"
- "Add a `search` query parameter that filters by name"
- "Replace the in-memory store with a PostgreSQL database"
- "Add a middleware that logs every request"

**Interview angle:** "This is the foundation of any Go backend service. The pattern — handler → validate → store → respond — is the same one used in production services. In Node.js, you'd use Express.js with the same separation: routes → middleware → controller → model."

---

## Section 1: Concurrency (Highest Probability)

### Q1: Worker Pool — Process N jobs with M workers

**Prompt:** Write a function that takes a slice of jobs and a worker count, processes them concurrently, and returns results. Workers should be bounded (M workers regardless of N jobs).

```go
// Job is any function that takes an int and returns a result or error
type Job func(id int) (result string, err error)

func RunWorkerPool(jobs []Job, workerCount int) []Result {
    // TODO
}

type Result struct {
    Index int
    Value string
    Err   error
}
```

**Solution:**

```go
func RunWorkerPool(jobs []Job, workerCount int) []Result {
    results := make([]Result, len(jobs))
    jobCh := make(chan int, len(jobs))
    resultCh := make(chan Result, len(jobs))

    // Enqueue all job indices
    for i := range jobs {
        jobCh <- i
    }
    close(jobCh)

    // Start workers
    var wg sync.WaitGroup
    for w := 0; w < workerCount; w++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for idx := range jobCh {
                value, err := jobs[idx]()
                resultCh <- Result{Index: idx, Value: value, Err: err}
            }
        }()
    }

    // Close result channel when all workers finish
    go func() {
        wg.Wait()
        close(resultCh)
    }()

    // Collect results (guaranteed order via index)
    for r := range resultCh {
        results[r.Index] = r
    }

    return results
}
```

**Key points to discuss:**
- Why close `jobCh` before starting workers? (range over channel stops cleanly)
- Why a separate goroutine to close `resultCh`? (ensures main goroutine blocks until all workers done)
- Why `results[r.Index]` for ordering? (fan-out preserves result-to-job mapping)
- What happens if a job panics? (worker goroutine dies, reducing capacity — discuss `defer recover()`)

**Interview angle:** "This is the core of Machina's worker pool. In Node.js, you'd use a library like Bull or implement it with worker_threads. The pattern is the same — bounded goroutines = bounded worker threads."

### Q2: Spot the Race — Concurrent Map Access

**Prompt:** What's wrong with this code? Fix it.

```go
type Cache struct {
    items map[string]int
}

func (c *Cache) Increment(key string) {
    c.items[key]++
}

func (c *Cache) Get(key string) int {
    return c.items[key]
}

// Called concurrently:
cache := &Cache{items: make(map[string]int)}
for i := 0; i < 100; i++ {
    go func() {
        cache.Increment("counter")
    }()
}
```

**Problem:** Concurrent writes to `map` without synchronization — data race. Go maps are not safe for concurrent read+write (even reads with writes).

**Fix — RWMutex:**

```go
type Cache struct {
    mu    sync.RWMutex
    items map[string]int
}

func (c *Cache) Increment(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items[key]++
}

func (c *Cache) Get(key string) int {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.items[key]
}
```

**More idiomatic fix — `sync.Map` (for high-contention read-heavy):**

```go
type Cache struct {
    items sync.Map
}

func (c *Cache) Increment(key string) {
    val, _ := c.items.LoadOrStore(key, 0)
    c.items.Store(key, val.(int) + 1)
}

func (c *Cache) Get(key string) int {
    val, ok := c.items.Load(key)
    if !ok {
        return 0
    }
    return val.(int)
}
```

**Key points:**
- `RWMutex`: Reads (`RLock`) don't block other reads. Writes (`Lock`) block everything.
- `sync.Map`: Optimized for write-once-read-many patterns. Not a drop-in replacement.
- Machina's `JobStore` uses `RWMutex` for the same reason (frequent status polling).

**Interview angle:** "In Node.js, you don't have this problem because the single-threaded event loop serializes all access. But you still need to think about it if you use worker_threads or shared memory."

### Q3: Fan-Out with Error Handling

**Prompt:** Write a function that fetches data from N sources concurrently. If any source fails, cancel all in-flight requests and return the first error. If all succeed, return all results.

```go
func FetchAll(ctx context.Context, urls []string) ([]string, error) {
    // TODO
}
```

**Solution:**

```go
func FetchAll(ctx context.Context, urls []string) ([]string, error) {
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()  // ensure cleanup on all paths

    results := make([]string, len(urls))
    errCh := make(chan error, len(urls))

    var wg sync.WaitGroup
    for i, url := range urls {
        wg.Add(1)
        go func(i int, url string) {
            defer wg.Done()
            data, err := fetch(ctx, url)
            if err != nil {
                errCh <- fmt.Errorf("url %s: %w", url, err)
                return
            }
            results[i] = data
        }(i, url)
    }

    wg.Wait()
    close(errCh)

    // Return first error
    for err := range errCh {
        if err != nil {
            return nil, err
        }
    }

    return results, nil
}

func fetch(ctx context.Context, url string) (string, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    // ... read body
}
```

**Key points:**
- `context.WithCancel`: If one fetch fails, cancel propagates to all others.
- `defer cancel()`: Ensures context is cleaned up regardless of success/failure.
- Buffered `errCh`: Prevents goroutine leak (senders don't block if nobody reads).

**Interview angle:** "This is exactly what Go's `errgroup` does — Machina uses it for batch job fan-out. In Node.js, you'd use `Promise.allSettled` with an `AbortController`, or libraries like `p-map` with concurrency control."

---

## Section 2: HTTP / REST API

### Q4: Simple HTTP Server with Rate Limiting Middleware

**Prompt:** Write an HTTP server with a rate limiter that allows 10 requests per second per IP.

```go
func rateLimitMiddleware(next http.Handler) http.Handler {
    // TODO
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /health", healthHandler)
    // Apply rate limiter
    http.ListenAndServe(":8080", rateLimitMiddleware(mux))
}
```

**Solution — Token Bucket:**

```go
type RateLimiter struct {
    mu       sync.Mutex
    visitors map[string]*Visitors
}

type Visitors struct {
    tokens    int
    lastSeen  time.Time
}

func NewRateLimiter() *RateLimiter {
    rl := &RateLimiter{visitors: make(map[string]*Visitors)}
    // Background cleanup every minute
    go func() {
        for {
            time.Sleep(time.Minute)
            rl.mu.Lock()
            for ip, v := range rl.visitors {
                if time.Since(v.lastSeen) > time.Minute {
                    delete(rl.visitors, ip)
                }
            }
            rl.mu.Unlock()
        }
    }()
    return rl
}

func (rl *RateLimiter) Allow(ip string) bool {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    v, exists := rl.visitors[ip]
    if !exists {
        rl.visitors[ip] = &Visitors{tokens: 9, lastSeen: time.Now()}
        return true  // first request allowed, 9 remaining
    }

    // Refill tokens based on elapsed time
    elapsed := time.Since(v.lastSeen)
    v.tokens += int(elapsed.Seconds() * 10)  // 10 tokens/sec
    if v.tokens > 10 {
        v.tokens = 10
    }
    v.lastSeen = time.Now()

    if v.tokens > 0 {
        v.tokens--
        return true
    }
    return false
}

func rateLimitMiddleware(next http.Handler) http.Handler {
    rl := NewRateLimiter()
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ip := r.RemoteAddr
        if !rl.Allow(ip) {
            http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

**Key points to discuss:**
- Token bucket vs sliding window — token bucket allows bursts (up to bucket size) but averages out.
- Why background cleanup? — memory leak prevention (stale visitors accumulate).
- Why `sync.Mutex` instead of `sync.RWMutex`? — writes are frequent (every request updates `lastSeen` + `tokens`).

**Interview angle:** "In Node.js, you'd use `express-rate-limit` middleware or implement a similar pattern with an in-memory Map + setInterval cleanup. The concept is identical."

### Q5: JSON Handler with Validation

**Prompt:** Write a handler that accepts a JSON body, validates required fields, and returns appropriate status codes.

```go
type JobRequest struct {
    Type    string         `json:"type"`
    Payload map[string]any `json:"payload"`
    Priority int          `json:"priority"`
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
    // TODO:
    // 1. Validate Content-Type is application/json
    // 2. Decode JSON, return 400 on malformed
    // 3. Validate Type is non-empty, return 422 with field error
    // 4. Validate Priority is 1-5 if provided
    // 5. Return 202 with job ID
}
```

**Solution:**

```go
func submitHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
        return
    }

    // Validate Content-Type
    ct := r.Header.Get("Content-Type")
    if !strings.HasPrefix(ct, "application/json") {
        writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{
            "error": "content-type must be application/json",
        })
        return
    }

    // Limit body size
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
    defer r.Body.Close()

    var req JobRequest
    dec := json.NewDecoder(r.Body)
    dec.DisallowUnknownFields()  // reject unknown fields
    if err := dec.Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{
            "error": "malformed JSON: " + err.Error(),
        })
        return
    }

    // Validation
    type fieldError struct {
        Field string `json:"field"`
        Error string `json:"error"`
    }
    var errors []fieldError

    if strings.TrimSpace(req.Type) == "" {
        errors = append(errors, fieldError{"type", "type is required"})
    }
    if req.Priority < 1 || req.Priority > 5 {
        errors = append(errors, fieldError{"priority", "priority must be 1-5"})
    }

    if len(errors) > 0 {
        writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
            "error":  "validation failed",
            "fields": errors,
        })
        return
    }

    // Submit job (from Machina pattern)
    id := fmt.Sprintf("%d", time.Now().UnixNano())
    writeJSON(w, http.StatusAccepted, map[string]string{
        "id":     id,
        "status": "pending",
        "type":   req.Type,
    })
}

func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}
```

**Key points:**
- `DisallowUnknownFields`: Catches typos in JSON field names (defensive).
- `http.MaxBytesReader`: Prevents memory exhaustion from large bodies.
- UnprocessableEntity (422) for validation errors vs BadRequest (400) for malformed JSON.
- `writeJSON` helper — consistent JSON responses throughout the API.

**Interview angle:** "Machina's submit handler follows this exact pattern — decode, validate, queue, return. In Express.js, you'd use the `express.json()` middleware and `express-validator` for schema validation."

### Q6: Design a Job Submission + Status Polling API

**Prompt:** Implement a handler that accepts a job, queues it, returns a 202 with a tracking ID. Plus a handler to poll for status.

```go
// In-memory job store (simplified from Machina)
type JobRecord struct {
    ID        string
    Status    string    // pending, running, completed, failed
    Result    string
    CreatedAt time.Time
}

type JobHandler struct {
    mu    sync.RWMutex
    jobs  map[string]*JobRecord
}

func (h *JobHandler) Submit(w http.ResponseWriter, r *http.Request) {
    // Accept JSON, create job with ID "pending", return 202
}

func (h *JobHandler) Status(w http.ResponseWriter, r *http.Request) {
    // Extract ID from path, look up in store, return status
}
```

**Solution:**

```go
// Using Go 1.22+ enhanced ServeMux
mux.HandleFunc("POST /jobs", h.Submit)
mux.HandleFunc("GET /jobs/{id}", h.Status)

func (h *JobHandler) Submit(w http.ResponseWriter, r *http.Request) {
    id := fmt.Sprintf("%d", time.Now().UnixNano())

    h.mu.Lock()
    h.jobs[id] = &JobRecord{
        ID:        id,
        Status:    "pending",
        CreatedAt: time.Now().UTC(),
    }
    h.mu.Unlock()

    // Simulate async processing
    go func() {
        time.Sleep(2 * time.Second)  // simulate work
        h.mu.Lock()
        h.jobs[id].Status = "completed"
        h.jobs[id].Result = "processed"
        h.mu.Unlock()
    }()

    writeJSON(w, http.StatusAccepted, map[string]any{
        "id":     id,
        "status": "pending",
    })
}

func (h *JobHandler) Status(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")

    h.mu.RLock()
    rec, ok := h.jobs[id]
    h.mu.RUnlock()

    if !ok {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
        return
    }

    resp := map[string]any{
        "id":         rec.ID,
        "status":     rec.Status,
        "created_at": rec.CreatedAt,
    }
    if rec.Status == "completed" {
        resp["result"] = rec.Result
    }

    writeJSON(w, http.StatusOK, resp)
}
```

**Key points:**
- `RWMutex`: Status polling (read) doesn't block other polls — only submissions (write) block.
- `r.PathValue("id")`: Go 1.22+ path parameter extraction from `{id}` pattern.
- Async goroutine simulates worker. In production, this would go through a proper worker pool (Machina).

---

## Section 3: Go Idioms & Traps

### Q7: Predict Output — nil interface vs nil pointer

**Prompt:** What's the output?

```go
type MyError struct{}

func (e *MyError) Error() string { return "my error" }

func getError() error {
    var e *MyError = nil
    return e
}

func main() {
    err := getError()
    fmt.Println(err == nil)   // ?
}
```

**Output:** `false`

**Why?** `err` is an `error` interface with type `*MyError` and value `nil`. An interface is `nil` only when **both** type and value are nil. Here the type is `*MyError`, so it's not nil.

**Fix:**

```go
func getError() error {
    return nil  // nil interface, not nil *MyError
}
```

**Lesson:** Always return `error` interface (not a typed nil pointer) from functions that can return nil.

**Interview angle:** "This is a classic Go interview question. It's why you always declare return types as `error` (the interface) and never as `*MyError`."

### Q8: Spot the Bug — Loop Variable Capture

**Prompt:** What's the output? Fix it.

```go
func main() {
    var wg sync.WaitGroup
    for i := 0; i < 3; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            fmt.Println(i)
        }()
    }
    wg.Wait()
}
```

**Output (non-deterministic):** `3 3 3` (prints the final value of `i` after all goroutines start)

**Fix — capture loop variable:**

```go
for i := 0; i < 3; i++ {
    i := i  // shadow — captures current iteration's value
    wg.Add(1)
    go func() {
        defer wg.Done()
        fmt.Println(i)
    }()
}
```

**Or pass as parameter:**

```go
go func(i int) {
    defer wg.Done()
    fmt.Println(i)
}(i)
```

**Lesson:** Before Go 1.22, the loop variable was reused across iterations. Since Go 1.22, loop variables have per-iteration scope (this bug is fixed). But for goroutines, always shadow or pass explicitly — it shows you understand the issue.

### Q9: Predict Output — Defer and Recover

**Prompt:** What's the output?

```go
func main() {
    defer func() { fmt.Println("defer 1") }()
    defer func() { fmt.Println("defer 2") }()

    panic("oh no")

    defer func() { fmt.Println("defer 3") }()
}
```

**Output:**
```
defer 2
defer 1
panic: oh no
```

**Why?** Defers run LIFO (last-in-first-out). Only defers registered BEFORE the panic execute — `defer 3` never runs because it's registered after the panic.

**With recover:**

```go
func main() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered:", r)
        }
    }()
    panic("oh no")
    fmt.Println("this never runs")
}
```

**Output:** `recovered: oh no`

**Lesson:** `recover()` only works inside a deferred function. Machina's `SafeExecute` uses this exact pattern to keep worker goroutines alive.

### Q10: Spot the Bug — Slice Append

**Prompt:** What's the output?

```go
func main() {
    s := make([]int, 3, 5)
    s[0], s[1], s[2] = 1, 2, 3
    fmt.Println(len(s), cap(s))  // 3, 5

    a := s[:2]   // [1, 2], len=2, cap=5
    b := s[1:3]  // [2, 3], len=2, cap=4

    a = append(a, 99)
    fmt.Println(s)  // ?
    fmt.Println(a)  // ?
    fmt.Println(b)  // ?
}
```

**Output:**
```
[1 2 3]  // s unchanged — a and s share backing array but a's len changed
[1 2 99]  // append wrote 99 to index 2 of the shared backing array
[99 3]   // b's view of the backing array at index 1 shows the overwrite
```

**Lesson:** Slices share backing arrays. `append` modifies the underlying array if capacity allows. This is why you NEVER return a slice from a function without documenting ownership. In Machina's `partition()` function, we re-slice without copy — it's safe only because chunks are read-only.

---

## Section 4: Data Structures

### Q11: Thread-Safe LRU Cache

**Prompt:** Implement a thread-safe LRU cache with `Get(key) (value, bool)` and `Set(key, value)`.

```go
type LRUCache struct {
    mu       sync.Mutex
    capacity int
    items    map[int]*list.Element
    order    *list.List  // doubly-linked list from container/list
}

type entry struct {
    key   int
    value int
}

func NewLRUCache(capacity int) *LRUCache {
    return &LRUCache{
        capacity: capacity,
        items:    make(map[int]*list.Element),
        order:    list.New(),
    }
}

func (c *LRUCache) Get(key int) (int, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()

    el, ok := c.items[key]
    if !ok {
        return 0, false
    }

    // Move to front (most recently used)
    c.order.MoveToFront(el)
    return el.Value.(*entry).value, true
}

func (c *LRUCache) Set(key, value int) {
    c.mu.Lock()
    defer c.mu.Unlock()

    // Update existing
    if el, ok := c.items[key]; ok {
        c.order.MoveToFront(el)
        el.Value.(*entry).value = value
        return
    }

    // Evict least recently used if at capacity
    if len(c.items) >= c.capacity {
        back := c.order.Back()
        if back != nil {
            evicted := c.order.Remove(back).(*entry)
            delete(c.items, evicted.key)
        }
    }

    // Insert new
    el := c.order.PushFront(&entry{key: key, value: value})
    c.items[key] = el
}
```

**Key points:**
- `container/list` + `map` = O(1) get, O(1) set, O(1) eviction.
- `sync.Mutex` (not RWMutex) — writes update `order` (frequent), and even reads move elements to front.
- Not using RWMutex is intentional: moving elements to front is a write, even on Get.

**Interview angle:** "In Node.js, you'd use a `Map` (which preserves insertion order) — but Map doesn't re-order on access. For a real LRU, you'd use `lru-cache` from npm. Go's `container/list` makes it easy to build yourself."

### Q12: Bounded Queue with Channels

**Prompt:** Implement a bounded queue using channels with both blocking and non-blocking enqueue.

```go
type BoundedQueue struct {
    queue chan int
}

func NewBoundedQueue(capacity int) *BoundedQueue {
    return &BoundedQueue{
        queue: make(chan int, capacity),
    }
}

// BlockingEnqueue — blocks if queue is full
func (q *BoundedQueue) BlockingEnqueue(item int) {
    q.queue <- item
}

// TryEnqueue — returns false if queue is full (non-blocking)
func (q *BoundedQueue) TryEnqueue(item int) bool {
    select {
    case q.queue <- item:
        return true
    default:
        return false
    }
}

// Dequeue — blocks if queue is empty
func (q *BoundedQueue) Dequeue() int {
    return <-q.queue
}

// TryDequeue — returns false if queue is empty
func (q *BoundedQueue) TryDequeue() (int, bool) {
    select {
    case item := <-q.queue:
        return item, true
    default:
        return 0, false
    }
}

// Close — signals no more items
func (q *BoundedQueue) Close() {
    close(q.queue)
}
```

**Key points:**
- `select default` = non-blocking send/receive (Machina's backpressure).
- Bounded channel = bounded queue + bounded memory.
- Close must be done by the producer, exactly once (use `sync.Once`).

**Interview angle:** "This is the backpressure pattern from Machina. In Node.js, you'd either use a library (`bull`, `amqplib`) or implement a bounded array with EventEmitter for push notifications."

---

## Section 5: System Design Light

### Q13: URL Shortener

**Prompt:** Design a URL shortener. Write the hash function and the handler.

```go
const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const base = len(alphabet)

// Encode a numeric ID to a short string (Base62)
func Encode(id uint64) string {
    if id == 0 {
        return string(alphabet[0])
    }
    var chars []byte
    for id > 0 {
        chars = append(chars, alphabet[id%base])
        id /= base
    }
    // Reverse
    for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
        chars[i], chars[j] = chars[j], chars[i]
    }
    return string(chars)
}

// Decode a short string back to numeric ID
func Decode(short string) uint64 {
    var id uint64
    for _, c := range short {
        id = id * base + uint64(strings.IndexByte(alphabet, byte(c)))
    }
    return id
}

// Handler
type URLShortener struct {
    mu     sync.RWMutex
    urls   map[string]string  // shortID → longURL
    nextID uint64
}

func (u *URLShortener) Shorten(w http.ResponseWriter, r *http.Request) {
    var req struct {
        URL string `json:"url"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    u.mu.Lock()
    id := u.nextID
    u.nextID++
    short := Encode(id)
    u.urls[short] = req.URL
    u.mu.Unlock()

    writeJSON(w, http.StatusCreated, map[string]string{
        "short_url": "http://short/" + short,
        "long_url":  req.URL,
    })
}

func (u *URLShortener) Redirect(w http.ResponseWriter, r *http.Request) {
    short := r.PathValue("id")

    u.mu.RLock()
    long, ok := u.urls[short]
    u.mu.RUnlock()

    if !ok {
        http.NotFound(w, r)
        return
    }
    http.Redirect(w, r, long, http.StatusMovedPermanently)
}
```

**Key points:**
- Base62 encoding gives 62^7 ≈ 3.5 trillion unique URLs for a 7-character code.
- Sequential IDs are predictable (not suitable for security — use UUIDs if privacy matters).
- `RWMutex` — redirects (reads) are far more frequent than creates (writes).

**Interview angle:** "In Node.js, you'd use Express with a route `GET /:id` for redirect, and `POST /shorten` for creation. Storage would be Redis or PostgreSQL."

### Q14: Token Bucket Rate Limiter

**Prompt:** Implement a token bucket rate limiter.

```go
type TokenBucket struct {
    mu         sync.Mutex
    capacity   int
    tokens     int
    refillRate float64  // tokens per second
    lastRefill time.Time
}

func NewTokenBucket(capacity int, refillRate float64) *TokenBucket {
    return &TokenBucket{
        capacity:   capacity,
        tokens:     capacity,
        refillRate: refillRate,
        lastRefill: time.Now(),
    }
}

func (tb *TokenBucket) Allow() bool {
    tb.mu.Lock()
    defer tb.mu.Unlock()

    // Refill based on elapsed time
    now := time.Now()
    elapsed := now.Sub(tb.lastRefill).Seconds()
    tb.tokens += int(elapsed * tb.refillRate)
    if tb.tokens > tb.capacity {
        tb.tokens = tb.capacity
    }
    tb.lastRefill = now

    if tb.tokens > 0 {
        tb.tokens--
        return true
    }
    return false
}
```

**Key points:**
- Token bucket allows **bursts** (up to capacity) while averaging to refill rate.
- Alternative: sliding window log (more accurate, more memory).
- Per-second vs per-minute: pick granularity that matches your service level.

### Q15: Web Scraper Coordinator (Relevant to CloudSEK)

**Prompt:** Design a coordinator that manages a queue of URLs to scrape, with workers, rate limiting, and deduplication.

```go
type Scraper struct {
    queue     chan string
    visited   sync.Map
    rateLimit *TokenBucket
    wg        sync.WaitGroup
}

func NewScraper(workerCount int) *Scraper {
    s := &Scraper{
        queue:     make(chan string, 100),
        rateLimit: NewTokenBucket(10, 5),  // burst 10, sustain 5/sec
    }

    for i := 0; i < workerCount; i++ {
        s.wg.Add(1)
        go s.worker(i)
    }
    return s
}

func (s *Scraper) worker(id int) {
    defer s.wg.Done()
    for url := range s.queue {
        // Rate limit
        s.rateLimit.Allow()  // blocks if needed (in production, use blocking variant)

        data, err := fetch(context.Background(), url)
        if err != nil {
            log.Printf("worker %d: %s failed: %v", id, url, err)
            continue
        }

        // Extract new URLs from page (pseudocode)
        newURLs := extractURLs(data)
        for _, nu := range newURLs {
            if _, loaded := s.visited.LoadOrStore(nu, true); !loaded {
                s.queue <- nu
            }
        }
    }
}

func (s *Scraper) Enqueue(url string) {
    s.visited.Store(url, true)
    s.queue <- url
}

func (s *Scraper) Shutdown() {
    close(s.queue)
    s.wg.Wait()
}
```

**Key points:**
- `sync.Map`: Thread-safe visited set — `LoadOrStore` atomically checks and marks.
- Bounded queue: prevents unbounded memory growth.
- Rate limiter: respects robots.txt / server capacity.

**Interview angle:** "This is relevant to CloudSEK — their XVigil platform monitors surface, deep, and dark web. A scraper like this is the data acquisition layer. The bounded queue pattern is from Machina, the dedup is from Peony's ID reindexing concept."

---

## Section 6: Code Reading

### Prompt: What does this function do?

```go
func mystery(nums []int) int {
    result := 0
    for _, n := range nums {
        result ^= n
    }
    return result
}
```

**Answer:** XOR all elements. If every number except one appears twice, this returns the unique element. Time O(n), space O(1).

### Prompt: What does this output?

```go
func main() {
    s := []int{1, 2, 3, 4, 5}
    do := func(s []int) {
        s = append(s, 6)
        s[0] = 99
    }
    do(s)
    fmt.Println(s)  // ?
}
```

**Output:** `[99 2 3 4 5]` — `s[0] = 99` modifies the shared backing array, but `append(s, 6)` creates a new backing array (capacity exceeded), so the caller's `s` doesn't see the append. If capacity was larger: `s := make([]int, 5, 10)` → output would be `[99 2 3 4 5]` (append modifies backing array but caller's len doesn't change).

### Prompt: What's the output?

```go
func main() {
    defer func() { fmt.Print(recover()) }()
    defer func() { fmt.Print(recover()) }()
    panic("A")
    panic("B")
}
```

**Output:** `A<nil>` — first `recover()` catches panic "A", second `recover()` returns nil (no active panic). Defers run LIFO, so the second `recover()` runs first, but only one panic can be active at a time.

---

## Quick Reference: Must-Know Go Patterns for the Interview

| Pattern | Where you used it | When to name-drop |
|---------|-------------------|-------------------|
| `select default` for backpressure | Machina (bounded queue) | "Reject when full instead of blocking indefinitely" |
| `sync.RWMutex` for concurrent reads | Machina (JobStore), Peony (config) | "Status polling shouldn't block other polls" |
| `errgroup` for fan-out | Machina (batch jobs) | "First error cancels all in-flight work" |
| `sync.Once` for safe single execution | Machina (close channel), Peony (config load) | "Ensures exactly-once semantics" |
| `defer recover()` for panic containment | Machina (SafeExecute) | "One bad job shouldn't crash the whole pool" |
| `context.WithCancel` for cancellation | Machina (shutdown) | "Propagate cancellation across goroutines" |
| `fmt.Errorf("...%w..."` for error wrapping | All three projects | "Preserve error chain for errors.Is/As" |
| Interface type-switch for runtime dispatch | Machina (SingleRunJob vs BatchProcessingJob) | "Extensible without modifying existing code" |
| Deferred rollback before commit | Peony (SQLite transactions) | "Never leave state corrupted on error" |
| `TryMove` + `defer UndoMove` | ChaoSwap (move legality probe) | "Test without committing, clean up with defer" |
