package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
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
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(allSkins())
}

func (s *server) skinHandler(w http.ResponseWriter, r *http.Request) {
	// 1. URLから id を取る
	id := r.PathValue("id")

	// 2. 数字に変換。失敗したら 400 で return
	i, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "idが数字ではありません", http.StatusBadRequest)
		return
	}

	// 3. findSkin(i) を呼ぶ。エラーが返ったら 404 で return
	skin, err := findSkin(i)
	if err != nil {
		http.Error(w, "見つかりません", http.StatusNotFound)
		return
	}

	// 4. Content-Type を設定して skin をエンコード
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(skin)
}
