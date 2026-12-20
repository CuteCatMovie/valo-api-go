package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type tiersResponse struct {
	Status int `json:"status"`
	Data   []struct {
		UUID           string `json:"uuid"`
		DisplayName    string `json:"displayName"`
		DevName        string `json:"devName"`
		Rank           int    `json:"rank"`
		HighlightColor string `json:"highlightColor"`
		DisplayIcon    string `json:"displayIcon"`
	} `json:"data"`
}

func fetchTiers(db *sql.DB) error {
	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Get("https://valorant-api.com/v1/contenttiers?language=ja-JP")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("contenttiers: ステータス %d", resp.StatusCode)
	}

	var body tiersResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}

	for _, t := range body.Data {
		_, err := db.Exec(`
			INSERT INTO tiers (uuid, name, display_name, tier_rank, color, icon)
			VALUES (?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				name = VALUES(name),
				display_name = VALUES(display_name),
				tier_rank = VALUES(tier_rank),
				color = VALUES(color),
				icon = VALUES(icon)`,
			t.UUID, t.DevName, t.DisplayName, t.Rank, t.HighlightColor, t.DisplayIcon)
		if err != nil {
			return err
		}
	}

	return nil
}

type skinsResponse struct {
	Data []struct {
		UUID            string  `json:"uuid"`
		DisplayName     string  `json:"displayName"`
		ContentTierUUID *string `json:"contentTierUuid"`
		DisplayIcon     *string `json:"displayIcon"`
		Chromas         []struct {
			UUID          string  `json:"uuid"`
			DisplayName   string  `json:"displayName"`
			FullRender    *string `json:"fullRender"`
			Swatch        *string `json:"swatch"`
			StreamedVideo *string `json:"streamedVideo"`
		} `json:"chromas"`
		Levels []struct {
			UUID          string  `json:"uuid"`
			DisplayName   string  `json:"displayName"`
			StreamedVideo *string `json:"streamedVideo"`
		} `json:"levels"`
	} `json:"data"`
}

func loadTierIDs(db *sql.DB) (map[string]int, error) {
	rows, err := db.Query("SELECT uuid, id FROM tiers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := map[string]int{}
	for rows.Next() {
		var uuid string
		var id int
		if err := rows.Scan(&uuid, &id); err != nil {
			return nil, err
		}
		ids[uuid] = id
	}
	return ids, rows.Err()
}

func fetchSkinCatalog(db *sql.DB) error {
	tierIDs, err := loadTierIDs(db)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get("https://valorant-api.com/v1/weapons/skins?language=ja-JP")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("weapons/skins: ステータス %d", resp.StatusCode)
	}

	var body skinsResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, s := range body.Data {
		var tierID *int
		if s.ContentTierUUID != nil {
			if id, ok := tierIDs[*s.ContentTierUUID]; ok {
				tierID = &id
			}
		}

		var video *string
		if len(s.Levels) > 0 {
			video = s.Levels[0].StreamedVideo
		}

		res, err := tx.Exec(`
			INSERT INTO skins (uuid, name, image, video, tier_id)
			VALUES (?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				id = LAST_INSERT_ID(id),
				name = VALUES(name),
				image = VALUES(image),
				video = VALUES(video),
				tier_id = VALUES(tier_id)`,
			s.UUID, s.DisplayName, s.DisplayIcon, video, tierID)
		if err != nil {
			return err
		}

		skinID, err := res.LastInsertId()
		if err != nil {
			return err
		}

		if _, err := tx.Exec("DELETE FROM skin_levels WHERE skin_id = ?", skinID); err != nil {
			return err
		}
		for i, l := range s.Levels {
			if _, err := tx.Exec(`
				INSERT INTO skin_levels (uuid, skin_id, level_no, name, video)
				VALUES (?, ?, ?, ?, ?)`,
				l.UUID, skinID, i+1, l.DisplayName, l.StreamedVideo); err != nil {
				return err
			}
		}

		if _, err := tx.Exec("DELETE FROM skin_chromas WHERE skin_id = ?", skinID); err != nil {
			return err
		}
		for _, c := range s.Chromas {
			if _, err := tx.Exec(`
				INSERT INTO skin_chromas (uuid, skin_id, name, image, swatch, video)
				VALUES (?, ?, ?, ?, ?, ?)`,
				c.UUID, skinID, c.DisplayName, c.FullRender, c.Swatch, c.StreamedVideo); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("skins: %d件", len(body.Data))
	return nil
}
