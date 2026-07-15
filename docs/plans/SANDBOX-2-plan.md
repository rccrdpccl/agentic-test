STATUS: READY

## 1. Goal

Add HTTP request logging middleware to the `agentic-test` server. Each incoming request should be logged with its method, path, response status code, and duration. The middleware must follow the standard Go `func(http.Handler) http.Handler` pattern and wrap the existing root handler.

## 2. Context

The project is a minimal Go HTTP server with no external dependencies.

- **`main.go`** (23 lines): Registers a single inline handler on `http.DefaultServeMux` via `http.HandleFunc("/", ...)` and passes `nil` to `http.ListenAndServe`, which uses the default mux. Uses the `log` and `net/http` standard library packages.
- **`main_test.go`** (23 lines): Tests the root handler by duplicating the handler inline and using `httptest.NewRequest` / `httptest.NewRecorder`. Does not test any middleware.
- **`go.mod`**: Module `github.com/rccrdpccl/agentic-test`, Go 1.25, no external dependencies.

There is no existing middleware, no custom `http.Handler` type, and no exported handler functions. The handler is anonymous and registered directly on the default mux.

## 3. Files to Modify

- **`main.go`** — Refactor to use an explicit `http.ServeMux`, extract the root handler to a named function, create and apply the logging middleware, and pass the wrapped mux to `ListenAndServe`.
- **`main_test.go`** — Update tests to use the extracted handler function and add tests for the logging middleware.

## 4. New Files to Create

- **`middleware.go`** — Contains the `LoggingMiddleware` function and the `statusRecorder` response-writer wrapper. Separating middleware into its own file keeps `main.go` focused on wiring.
- **`middleware_test.go`** — Dedicated tests for the logging middleware (status capture, log output format, duration).

## 5. Implementation Steps

### Step 1: Create `middleware.go` with the logging middleware

Create a new file `middleware.go` in package `main` with:

1. A `statusRecorder` struct that wraps `http.ResponseWriter` to capture the status code:

```go
type statusRecorder struct {
    http.ResponseWriter
    statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
    r.statusCode = code
    r.ResponseWriter.WriteHeader(code)
}
```

2. A `LoggingMiddleware` function with the standard middleware signature:

```go
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
        next.ServeHTTP(rec, r)
        log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.statusCode, time.Since(start))
    })
}
```

Required imports: `log`, `net/http`, `time`.

### Step 2: Extract the root handler in `main.go`

Replace the anonymous handler with a named, exported function so it can be tested directly:

```go
func RootHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from agentic-test!")
}
```

### Step 3: Wire middleware in `main()`

Refactor `main()` to use an explicit `http.ServeMux` and wrap it with the middleware:

```go
func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    mux := http.NewServeMux()
    mux.HandleFunc("/", RootHandler)

    handler := LoggingMiddleware(mux)

    log.Printf("Listening on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, handler))
}
```

### Step 4: Update `main_test.go`

Update `TestRootHandler` to call `RootHandler` directly instead of duplicating the handler body:

```go
func TestRootHandler(t *testing.T) {
    req := httptest.NewRequest("GET", "/", nil)
    w := httptest.NewRecorder()
    RootHandler(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
    }
}
```

### Step 5: Create `middleware_test.go`

Add tests for the middleware:

1. **`TestLoggingMiddleware_StatusCapture`** — Wrap a handler that returns 200 and a handler that returns 404 through `LoggingMiddleware`, verify the response status codes are correctly passed through to the client.

2. **`TestLoggingMiddleware_LogOutput`** — Redirect `log` output to a `bytes.Buffer` (using `log.SetOutput`), send a request through the middleware, and verify the log line contains the method, path, and status code. Restore the default log output after the test.

3. **`TestStatusRecorder_DefaultStatus`** — Verify that `statusRecorder` defaults to 200 when `WriteHeader` is never called (handler just writes body).

4. **`TestStatusRecorder_ExplicitStatus`** — Verify that calling `WriteHeader(404)` sets `statusCode` to 404 and forwards the call to the underlying `ResponseWriter`.

## 6. Verification Criteria

1. **All tests pass**:
   ```bash
   go test ./... -v
   ```
   Expected: all tests in `main_test.go` and `middleware_test.go` pass.

2. **Manual smoke test**:
   ```bash
   go run . &
   curl -s http://localhost:8080/
   curl -s http://localhost:8080/nonexistent
   ```
   Expected: server logs lines like:
   ```
   GET / 200 150.2µs
   GET /nonexistent 200 42.1µs
   ```
   (Both return 200 because the "/" pattern matches all paths on `http.ServeMux`.)

3. **Build succeeds with no warnings**:
   ```bash
   go build ./...
   go vet ./...
   ```

4. **No external dependencies added** — `go.mod` should remain unchanged (only stdlib packages used).

## 7. Risks and Edge Cases

- **`statusRecorder` does not implement optional `http.ResponseWriter` interfaces** (`http.Flusher`, `http.Hijacker`, `http.Pusher`). For this simple project this is fine, but if WebSocket or SSE support is added later, the wrapper would need to delegate those interfaces. Document this limitation with a brief comment.
- **`WriteHeader` called multiple times**: The Go `http` spec says `WriteHeader` should only be called once. The `statusRecorder` captures the first call, which matches standard behavior. If a handler calls it twice, the second call is a no-op at the `http.ResponseWriter` level, and `statusRecorder` will record only the first status, which is correct.
- **Concurrent access**: `statusRecorder` is created per-request inside the middleware closure, so there is no shared mutable state and no race condition.
- **Log format**: The plan uses a simple space-separated format (`METHOD PATH STATUS DURATION`). If structured/JSON logging is desired, clarify before implementing. The current approach matches the existing `log.Printf` style already used in the project.
- **The `/` pattern on `http.ServeMux` matches all paths** (it's a catch-all). This means requests to `/nonexistent` will return 200, not 404. This is pre-existing behavior, not introduced by this change.
