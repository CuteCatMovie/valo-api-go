package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("GET /", rootHandler)
	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /skins", skinsHandler)
	http.HandleFunc("GET /skins/{id}", skinHandler)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
