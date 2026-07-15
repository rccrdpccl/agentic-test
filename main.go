package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from agentic-test!")
}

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
