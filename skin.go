package main

import (
	"database/sql"
	"errors"
)

type Tier struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Skin struct {
	ID    int     `json:"id"`
	UUID  string  `json:"uuid"`
	Name  string  `json:"name"`
	Image *string `json:"image"`
	Video *string `json:"video"`
	Tier  *Tier   `json:"tier"`
}

var ErrSkinNotFound = errors.New("スキンが見つかりません")

func scanSkins(rows *sql.Rows) ([]Skin, error) {
	defer rows.Close()

	skins := []Skin{}
	for rows.Next() {
		var s Skin
		var tierName, tierColor *string
		if err := rows.Scan(&s.ID, &s.UUID, &s.Name, &s.Image, &s.Video,
			&tierName, &tierColor); err != nil {
			return nil, err
		}
		if tierName != nil && tierColor != nil {
			s.Tier = &Tier{Name: *tierName, Color: *tierColor}
		}
		skins = append(skins, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return skins, nil
}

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
	return scanSkins(rows)
}

func findSkin(db *sql.DB, id int) (Skin, error) {
	var s Skin
	var tierName, tierColor *string
	err := db.QueryRow(`
		SELECT s.id, s.uuid, s.name, s.image, s.video,
		       t.display_name, t.color
		FROM skins s
		LEFT JOIN tiers t ON s.tier_id = t.id
		WHERE s.id = ?`, id).
		Scan(&s.ID, &s.UUID, &s.Name, &s.Image, &s.Video, &tierName, &tierColor)

	if errors.Is(err, sql.ErrNoRows) {
		return Skin{}, ErrSkinNotFound
	}
	if err != nil {
		return Skin{}, err
	}
	if tierName != nil && tierColor != nil {
		s.Tier = &Tier{Name: *tierName, Color: *tierColor}
	}
	return s, nil
}
