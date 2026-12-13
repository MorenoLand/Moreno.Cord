package client

import (
	"net/url"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type ProfileTrait struct {
	Label     string `json:"label"`
	Position  int    `json:"position"`
	EmojiID   string `json:"emoji_id,omitempty"`
	EmojiName string `json:"emoji_name,omitempty"`
	Animated  bool   `json:"emoji_animated,omitempty"`
}

type GuildProfile struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Icon        string         `json:"icon_hash"`
	Banner      string         `json:"custom_banner_hash"`
	Brand       string         `json:"brand_color_primary"`
	Visibility  int            `json:"visibility"`
	Traits      []ProfileTrait `json:"traits"`
	Games       []string       `json:"game_application_ids"`
	Features    []string       `json:"features"`
	Members     int            `json:"member_count"`
	Online      int            `json:"online_count"`
}

type Game struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func (g Game) IconURL() string {
	if g.Icon == "" {
		return ""
	}
	return cdn + "app-icons/" + g.ID + "/" + g.Icon + ".png?size=64"
}

func (c *Client) GuildProfile(id discord.GuildID) (out GuildProfile, err error) {
	err = c.RequestJSON(&out, "GET", api.EndpointGuilds+id.String()+"/profile?with_counts=true")
	return out, err
}

func (c *Client) SaveGuildProfile(id discord.GuildID, change map[string]any) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String()+"/profile", httputil.WithJSONBody(change))
}

func (c *Client) GamesByID(ids []string) (out []Game) {
	if len(ids) > 0 {
		c.RequestJSON(&out, "GET", api.Endpoint+"applications/public?"+url.Values{"application_ids": ids}.Encode())
	}
	return out
}

func (c *Client) SearchGames(query string) (out []Game) {
	c.RequestJSON(&out, "GET", api.Endpoint+"games/autocomplete?"+url.Values{"q": {query}, "filter_group": {"default"}}.Encode())
	return out
}

func (c *Client) TopGames(id discord.GuildID) (ids []string) {
	var body struct {
		Top []struct {
			ID    string  `json:"game_application_id"`
			Score float64 `json:"activity_score"`
		} `json:"top_games"`
	}
	if c.RequestJSON(&body, "GET", api.EndpointGuilds+id.String()+"/top-games") == nil {
		for _, g := range body.Top {
			ids = append(ids, g.ID)
		}
	}
	return ids
}
