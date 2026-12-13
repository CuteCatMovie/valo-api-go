package main

import (
	"log"
	"net/http"
	"net"
)

func main() {
	http.HandleFunc("GET /", rootHandler)
	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /skins", skinsHandler)
	http.HandleFunc("GET /skins/{id}", skinHandler)

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", ln.Addr())
	log.Fatal(http.Serve(ln, nil))
}
