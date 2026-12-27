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
	srv := &server{db: db}
	http.HandleFunc("GET /", srv.rootHandler)
	http.HandleFunc("GET /health", srv.healthHandler)
	http.HandleFunc("GET /skins", srv.skinsHandler)
	http.HandleFunc("GET /skins/{id}", srv.skinHandler)
	http.HandleFunc("POST /accounts", srv.accountsHandler)
	http.HandleFunc("GET /wishlists", srv.wishlistsHandler)
	http.HandleFunc("POST /wishlists", srv.createWishlistHandler)
	http.HandleFunc("DELETE /wishlists/skins/{skinId}", srv.deleteWishlistHandler)
	ln, err := net.Listen("tcp", ":8080")
	if err := fetchSkinCatalog(db); err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", ln.Addr())
	log.Fatal(http.Serve(ln, nil))
}
