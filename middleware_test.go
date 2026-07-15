package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLoggingMiddleware_StatusCapture(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"200 OK", http.StatusOK},
		{"404 Not Found", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			})

			handler := LoggingMiddleware(inner)
			req := httptest.NewRequest("GET", "/test", nil)
			w := httptest.NewRecorder()

			log.SetOutput(&bytes.Buffer{})
			defer log.SetOutput(os.Stderr)

			handler.ServeHTTP(w, req)

			if w.Code != tt.statusCode {
				t.Errorf("got status %d, want %d", w.Code, tt.statusCode)
			}
		})
	}
}

func TestLoggingMiddleware_LogOutput(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := LoggingMiddleware(inner)
	req := httptest.NewRequest("GET", "/hello", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	output := buf.String()
	for _, want := range []string{"GET", "/hello", "200"} {
		if !strings.Contains(output, want) {
			t.Errorf("log output %q does not contain %q", output, want)
		}
	}
}

func TestStatusRecorder_DefaultStatus(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}

	rec.Write([]byte("body"))

	if rec.statusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.statusCode, http.StatusOK)
	}
}

func TestStatusRecorder_ExplicitStatus(t *testing.T) {
	w := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}

	rec.WriteHeader(http.StatusNotFound)

	if rec.statusCode != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rec.statusCode, http.StatusNotFound)
	}
	if w.Code != http.StatusNotFound {
		t.Errorf("underlying writer got status %d, want %d", w.Code, http.StatusNotFound)
	}
}
