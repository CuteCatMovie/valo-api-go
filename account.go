package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
)

type Account struct {
	ID          int    `json:"accountId"`
	RiotName    string `json:"riotName"`
	AccessToken string `json:"accessToken,omitempty"`
}

var ErrUnauthorized = errors.New("認証が必要です")

func newAccessToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func createAccount(db *sql.DB, riotName string) (Account, error) {
	token, err := newAccessToken()
	if err != nil {
		return Account{}, err
	}

	res, err := db.Exec(`
		INSERT INTO accounts (access_token, riot_name)
		VALUES (?, ?)`, token, riotName)
	if err != nil {
		return Account{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return Account{}, err
	}

	return Account{
		ID:          int(id),
		RiotName:    riotName,
		AccessToken: token,
	}, nil
}

func findAccountByToken(db *sql.DB, token string) (Account, error) {
	var a Account
	err := db.QueryRow(`
		SELECT id, riot_name FROM accounts WHERE access_token = ?`, token).
		Scan(&a.ID, &a.RiotName)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrUnauthorized
	}
	if err != nil {
		return Account{}, err
	}
	return a, nil
}
