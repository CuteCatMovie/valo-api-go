package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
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
