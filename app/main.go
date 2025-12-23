package main

import (
	"fmt"
	"log"
	"net/http"
)

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func config(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "edge config version=1")
}

func metrics(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "edge_requests_total 42")
}

func main() {
	http.HandleFunc("/healthz", health)
	http.HandleFunc("/api/config", config)
	http.HandleFunc("/metrics", metrics)

	log.Println("Starting Edge Control API on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

