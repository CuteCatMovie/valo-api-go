package main

import (
	"database/sql"
	"errors"
)

type Skin struct {
	ID        int     `json:"id"`
	UUID      string  `json:"uuid"`
	Name      string  `json:"name"`
	Image     *string `json:"image"`
	Video     *string `json:"video"`
	TierName  *string `json:"tierName"`
	TierColor *string `json:"tierColor"`
}

var ErrSkinNotFound = errors.New("スキンが見つかりません")

func allSkins(db *sql.DB) ([]Skin, error) {
	rows, err := db.Query(`
		SELECT s.id, s.uuid, s.name, s.image, s.video,
		t.display_name, t.color
		FROM skins s
		LEFT JOIN tiers t ON s.tier_id = t.id
		ORDER BY s.id
		LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skins := []Skin{}
	for rows.Next() {
		var s Skin
		if err := rows.Scan(&s.ID, &s.UUID, &s.Name, &s.Image, &s.Video,
			&s.TierName, &s.TierColor); err != nil {
			return nil, err
		}
		skins = append(skins, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return skins, nil
}

func findSkin(db *sql.DB, id int) (Skin, error) {
	var s Skin
	err := db.QueryRow(`
		SELECT s.id, s.uuid, s.name, s.image, s.video,
		       t.display_name, t.color
		FROM skins s
		LEFT JOIN tiers t ON s.tier_id = t.id
		WHERE s.id = ?`, id).
		Scan(&s.ID, &s.UUID, &s.Name, &s.Image, &s.Video, &s.TierName, &s.TierColor)

	if errors.Is(err, sql.ErrNoRows) {
		return Skin{}, ErrSkinNotFound
	}
	if err != nil {
		return Skin{}, err
	}
	return s, nil
}
