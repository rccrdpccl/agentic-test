STATUS: READY

## 1. Goal

Add a `/healthz` HTTP endpoint to the existing Go web server. This endpoint should return an HTTP 200 status with a body indicating the service is healthy, following the standard Kubernetes/cloud-native health check convention.

## 2. Context

The project is a minimal Go HTTP server in a single file:

- **`main.go`**: Registers a root handler (`/`) on the default `http.ServeMux` via `http.HandleFunc`, then starts the server with `http.ListenAndServe`. The handler is defined inline as an anonymous function.
- **`main_test.go`**: Tests the root handler by creating a local `http.NewServeMux()`, registering the same handler, and using `httptest.NewRequest` / `httptest.NewRecorder` to assert a 200 status code.
- **No external dependencies** — the project uses only the Go standard library (`fmt`, `log`, `net/http`, `os`).
- The handler logic is duplicated between `main.go` (registered on the default mux) and `main_test.go` (registered on a local mux). The test does not exercise the actual handler registered in `main.go`.

## 3. Files to Modify

- **`main.go`** — Register a new `/healthz` handler on the default mux alongside the existing `/` handler.
- **`main_test.go`** — Add a test for the `/healthz` endpoint to verify it returns 200 and the expected body.

## 4. New Files to Create

None.

## 5. Implementation Steps

1. **Define the healthz handler in `main.go`.**
   Add a new `http.HandleFunc("/healthz", ...)` call in `main()`, before the `log.Printf` / `http.ListenAndServe` block. The handler should:
   - Set the `Content-Type` header to `text/plain; charset=utf-8`.
   - Write HTTP 200 (the default, so no explicit `WriteHeader` needed unless we want clarity).
   - Write `"ok"` as the response body.

   ```go
   http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
       w.Header().Set("Content-Type", "text/plain; charset=utf-8")
       fmt.Fprintln(w, "ok")
   })
   ```

2. **Add `TestHealthzHandler` in `main_test.go`.**
   Follow the same pattern as `TestRootHandler`: create a local `http.ServeMux`, register the `/healthz` handler, send a GET request via `httptest`, and assert:
   - Status code is `200`.
   - Response body is `"ok\n"` (since `fmt.Fprintln` appends a newline).

   ```go
   func TestHealthzHandler(t *testing.T) {
       mux := http.NewServeMux()
       mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
           w.Header().Set("Content-Type", "text/plain; charset=utf-8")
           fmt.Fprintln(w, "ok")
       })

       req := httptest.NewRequest("GET", "/healthz", nil)
       w := httptest.NewRecorder()
       mux.ServeHTTP(w, req)

       if w.Code != http.StatusOK {
           t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
       }
       if got := w.Body.String(); got != "ok\n" {
           t.Errorf("got body %q, want %q", got, "ok\n")
       }
   }
   ```

**Optional improvement (not required by the ticket but worth noting):** The current pattern duplicates handler logic between `main.go` and tests. A cleaner approach would be to extract handlers into named functions (e.g., `rootHandler`, `healthzHandler`) and register those in both `main()` and the tests. This eliminates duplication and ensures tests exercise the actual handler code. The implementer may choose to do this if it aligns with the project's direction, but the minimal change described above is sufficient.

## 6. Verification Criteria

1. **Run the existing tests to confirm no regression:**
   ```bash
   go test ./...
   ```
   Expected: all tests pass (including the existing `TestRootHandler`).

2. **Run the new `TestHealthzHandler` specifically:**
   ```bash
   go test -run TestHealthzHandler -v ./...
   ```
   Expected: `PASS` with the test function listed.

3. **Manual smoke test:**
   ```bash
   go run . &
   curl -i http://localhost:8080/healthz
   ```
   Expected response:
   ```
   HTTP/1.1 200 OK
   Content-Type: text/plain; charset=utf-8
   
   ok
   ```

4. **Confirm the root endpoint still works:**
   ```bash
   curl http://localhost:8080/
   ```
   Expected: `Hello from agentic-test!`

## 7. Risks and Edge Cases

- **Handler duplication:** The existing test pattern duplicates handler logic rather than testing the registered handlers. The new test follows this same pattern for consistency. If the handler logic in `main.go` diverges from the test's copy, the test won't catch the bug. Consider extracting handlers into named functions as a follow-up.
- **No readiness vs. liveness distinction:** The ticket only asks for `/healthz`. In production Kubernetes setups, you'd typically have both `/healthz` (liveness) and `/readyz` (readiness). This is out of scope for the current ticket but worth considering in the future.
- **Method restriction:** The endpoint responds to all HTTP methods (GET, POST, etc.). If the implementer wants to restrict it to GET only, they'd need to check `r.Method` in the handler. This is not required by the ticket.
- **Low risk overall:** This is a straightforward additive change with no impact on existing functionality.
