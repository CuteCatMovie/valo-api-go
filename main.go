package main

import (
	"log"
	"net"
	"net/http"
)

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("connected to mysql")
	if err := fetchTiers(db); err != nil {
		log.Fatal(err)
	}
	if err := fetchTiers(db); err != nil {
		log.Fatal(err)
	}
	log.Println("tiers を取得した")
	http.HandleFunc("GET /", rootHandler)
	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /skins", skinsHandler)
	http.HandleFunc("GET /skins/{id}", skinHandler)

	ln, err := net.Listen("tcp", ":8080")
	if err := fetchSkinCatalog(db); err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", ln.Addr())
	log.Fatal(http.Serve(ln, nil))
}
