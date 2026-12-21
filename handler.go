package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type server struct {
	db *sql.DB
}

func (s *server) rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Go")
}

func (s *server) healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func (s *server) skinsHandler(w http.ResponseWriter, r *http.Request) {
	skins, err := allSkins(s.db)
	if err != nil {
		log.Printf("allSkins: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(skins)
}

func (s *server) skinHandler(w http.ResponseWriter, r *http.Request) {
	i, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "idが数字ではありません", http.StatusBadRequest)
		return
	}

	skin, err := findSkin(s.db, i)
	if errors.Is(err, ErrSkinNotFound) {
		http.Error(w, "見つかりません", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("findSkin(%d): %v", i, err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(skin)
}
