package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
)

func main() {

	port := os.Getenv("PORT")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, %q", html.EscapeString(r.URL.Path))
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Server is healthy")
	})

	if port == "" {
		port = "8081"
	}

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
