package main

import "errors"

type Skin struct {
	ID    int
	Name  string
	Price int
	Image string
}

var ErrSkinNotFound = errors.New("スキンが見つかりません")

func allSkins() []Skin {
	return []Skin{
		{Name: "ナノマイト ファントム", Price: 1275, Image: ""},
		{Name: "ゼロファング ゴースト", Price: 1775, Image: ""},
	}
}

func findSkin(i int) (Skin, error) {
	skins := allSkins()
	if i < 0 || i >= len(skins) {
		return Skin{}, ErrSkinNotFound
	}
	return skins[i], nil
}
