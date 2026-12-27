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
func listWishlists(db *sql.DB, accountID int) ([]Skin, error) {
	rows, err := db.Query(`
		SELECT s.id, s.uuid, s.name, s.image, s.video,
		       t.display_name, t.color
		FROM wishlists w
		JOIN skins s ON w.skin_id = s.id
		LEFT JOIN tiers t ON s.tier_id = t.id
		WHERE w.account_id = ?
		ORDER BY w.created_at DESC`, accountID)
	if err != nil {
		return nil, err
	}
	return scanSkins(rows)
}
func removeWishlist(db *sql.DB, accountID, skinID int) (int64, error) {
	res, err := db.Exec(`
		DELETE FROM wishlists
		WHERE account_id = ? AND skin_id = ?`, accountID, skinID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
