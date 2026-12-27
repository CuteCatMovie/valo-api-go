package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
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

type createAccountRequest struct {
	RiotName string `json:"riotName"`
}

func (s *server) accountsHandler(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSONが壊れています", http.StatusBadRequest)
		return
	}
	if req.RiotName == "" {
		http.Error(w, "riotNameが必要です", http.StatusBadRequest)
		return
	}

	a, err := createAccount(s.db, req.RiotName)
	if err != nil {
		log.Printf("createAccount: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(a)
}

func (s *server) authenticate(r *http.Request) (Account, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return Account{}, ErrUnauthorized
	}
	return findAccountByToken(s.db, token)
}

type addWishlistRequest struct {
	SkinID int `json:"skinId"`
}

func (s *server) createWishlistHandler(w http.ResponseWriter, r *http.Request) {
	a, err := s.authenticate(r)
	if errors.Is(err, ErrUnauthorized) {
		http.Error(w, "認証が必要です", http.StatusUnauthorized)
		return
	}
	if err != nil {
		log.Printf("authenticate: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	var req addWishlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSONが壊れています", http.StatusBadRequest)
		return
	}
	if req.SkinID <= 0 {
		http.Error(w, "skinIdが必要です", http.StatusBadRequest)
		return
	}

	err = addWishlist(s.db, a.ID, req.SkinID)
	if errors.Is(err, ErrAlreadyWished) {
		http.Error(w, "既に登録されています", http.StatusConflict)
		return
	}
	if errors.Is(err, ErrSkinNotFound) {
		http.Error(w, "そのスキンは存在しません", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("addWishlist: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
func (s *server) wishlistsHandler(w http.ResponseWriter, r *http.Request) {
	a, err := s.authenticate(r)
	if errors.Is(err, ErrUnauthorized) {
		http.Error(w, "認証が必要です", http.StatusUnauthorized)
		return
	}
	if err != nil {
		log.Printf("authenticate: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	skins, err := listWishlists(s.db, a.ID)
	if err != nil {
		log.Printf("listWishlists: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(skins)
}
func (s *server) deleteWishlistHandler(w http.ResponseWriter, r *http.Request) {
	a, err := s.authenticate(r)
	if errors.Is(err, ErrUnauthorized) {
		http.Error(w, "認証が必要です", http.StatusUnauthorized)
		return
	}
	if err != nil {
		log.Printf("authenticate: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}

	skinID, err := strconv.Atoi(r.PathValue("skinId"))
	if err != nil || skinID <= 0 {
		http.Error(w, "skinIdが不正です", http.StatusBadRequest)
		return
	}

	n, err := removeWishlist(s.db, a.ID, skinID)
	if err != nil {
		log.Printf("removeWishlist: %v", err)
		http.Error(w, "サーバーエラー", http.StatusInternalServerError)
		return
	}
	if n == 0 {
		log.Printf("removeWishlist: account=%d skin=%d は登録されていなかった", a.ID, skinID)
	}

	w.WriteHeader(http.StatusNoContent)
}
