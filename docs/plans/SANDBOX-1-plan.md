STATUS: READY

## 1. Goal

Add a `GET /healthz` endpoint to the HTTP server that returns HTTP 200 with a JSON body `{"status":"ok"}`. This is a standard health-check route used by orchestrators (Kubernetes, load balancers) to determine whether the service is ready to receive traffic.

## 2. Context

The project is a minimal Go HTTP server with a single source file and test file:

- **`main.go`** — Uses `net/http.HandleFunc` to register a root handler on the default `http.DefaultServeMux`, then calls `http.ListenAndServe`. The handler logic is defined inline as an anonymous function (line 16). The server listens on the port from `$PORT` or defaults to `8080`.
- **`main_test.go`** — Tests the root handler by creating a local `http.NewServeMux()`, registering the same handler, and asserting a 200 status code via `httptest`.
- **`go.mod`** — Module `github.com/rccrdpccl/agentic-test`, Go 1.25, no external dependencies.

The codebase currently registers handlers as anonymous functions directly in `main()` and in test setup. There is no shared handler variable or router abstraction.

## 3. Files to Modify

- **`main.go`** — Register a new `/healthz` handler alongside the existing `/` handler, and extract handlers into named functions so both production code and tests reference the same logic.
- **`main_test.go`** — Add a test for the `/healthz` endpoint and refactor existing tests to use the extracted handler functions.

## 4. New Files to Create

None.

## 5. Implementation Steps

1. **Extract the root handler into a named function in `main.go`.**
   Create a package-level function so tests can reference the same handler without duplicating the logic:
   ```go
   func rootHandler(w http.ResponseWriter, r *http.Request) {
       fmt.Fprintln(w, "Hello from agentic-test!")
   }
   ```

2. **Add a `healthzHandler` function in `main.go`.**
   ```go
   func healthzHandler(w http.ResponseWriter, r *http.Request) {
       w.Header().Set("Content-Type", "application/json")
       w.WriteHeader(http.StatusOK)
       fmt.Fprintln(w, `{"status":"ok"}`)
   }
   ```

3. **Update `main()` to register both handlers.**
   Replace the inline anonymous function on line 16 with:
   ```go
   http.HandleFunc("/", rootHandler)
   http.HandleFunc("/healthz", healthzHandler)
   ```

4. **Refactor `TestRootHandler` in `main_test.go`.**
   Instead of re-declaring an anonymous handler, register `rootHandler` on the test mux:
   ```go
   mux.HandleFunc("/", rootHandler)
   ```

5. **Add `TestHealthzHandler` in `main_test.go`.**
   ```go
   func TestHealthzHandler(t *testing.T) {
       mux := http.NewServeMux()
       mux.HandleFunc("/healthz", healthzHandler)

       req := httptest.NewRequest("GET", "/healthz", nil)
       w := httptest.NewRecorder()
       mux.ServeHTTP(w, req)

       if w.Code != http.StatusOK {
           t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
       }

       contentType := w.Header().Get("Content-Type")
       if contentType != "application/json" {
           t.Errorf("got Content-Type %q, want %q", contentType, "application/json")
       }

       expected := `{"status":"ok"}`
       got := strings.TrimSpace(w.Body.String())
       if got != expected {
           t.Errorf("got body %q, want %q", got, expected)
       }
   }
   ```
   This requires adding `"strings"` to the import block in `main_test.go`.

## 6. Verification Criteria

- **`go build ./...`** compiles without errors.
- **`go vet ./...`** reports no issues.
- **`go test ./...`** passes, including both `TestRootHandler` and `TestHealthzHandler`.
- **Manual smoke test**: run `go run .`, then:
  - `curl http://localhost:8080/healthz` returns HTTP 200 with `Content-Type: application/json` and body `{"status":"ok"}`.
  - `curl http://localhost:8080/` still returns `Hello from agentic-test!` (no regression).

## 7. Risks and Edge Cases

- **Trailing-slash routing**: Go's `net/http` default mux treats `/healthz` and `/healthz/` differently. The ticket asks for `/healthz` only; `/healthz/` will fall through to the root handler and return the root response. This is standard behavior and unlikely to matter, but if strict matching is needed, a note should be added.
- **No dependency on external state**: The health endpoint returns a static `{"status":"ok"}`. If deeper health checks (database connectivity, downstream services) are needed later, the handler can be extended, but for this ticket a static response is appropriate.
- **No `encoding/json` usage**: The response is a static string, so `encoding/json` marshaling is unnecessary overhead. If the response body grows more complex in the future, switch to `json.NewEncoder(w).Encode(...)`.
