package client

import (
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
)

type Sticker struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Guild  string `json:"guild_id"`
	Format int    `json:"format_type"`
}

type StickerPack struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Cover    string    `json:"cover_sticker_id"`
	Stickers []Sticker `json:"stickers"`
}

func (c *Client) Stickers() []Sticker {
	var list []Sticker
	c.stickers.Range(func(_, v any) bool { list = append(list, v.(Sticker)); return true })
	slices.SortFunc(list, func(a, b Sticker) int { return strings.Compare(a.Name, b.Name) })
	return list
}

func (c *Client) StickerPacks() ([]StickerPack, error) {
	var out struct {
		Packs []StickerPack `json:"sticker_packs"`
	}
	err := c.RequestJSON(&out, "GET", api.Endpoint+"sticker-packs")
	return out.Packs, err
}
