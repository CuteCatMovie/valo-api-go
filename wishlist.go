package main

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
)

var ErrAlreadyWished = errors.New("既に登録されています")

func addWishlist(db *sql.DB, accountID, skinID int) error {
	_, err := db.Exec(`
		INSERT INTO wishlists (account_id, skin_id)
		VALUES (?, ?)`, accountID, skinID)

	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1062:
			return ErrAlreadyWished
		case 1452:
			return ErrSkinNotFound
		}
	}
	return err
}
