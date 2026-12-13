package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func openDB() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=true",
		os.Getenv("MYSQL_USER"),
		os.Getenv("MYSQL_PASSWORD"),
		os.Getenv("MYSQL_DATABASE"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
func fetchSkins(db *sql.DB) ([]Skin, error) {
	rows, err := db.Query("SELECT id, name, price, image FROM skins ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skins []Skin
	for rows.Next() {
		var s Skin
		if err := rows.Scan(&s.ID, &s.Name, &s.Price, &s.Image); err != nil {
			return nil, err
		}
		skins = append(skins, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return skins, nil
}
