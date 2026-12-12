package client

import (
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

type GuildCard struct {
	Invite
	Description string
	Traits      []string
}

func (c *Client) GuildCard(id discord.GuildID) (out GuildCard, err error) {
	var p struct {
		Name        string   `json:"name"`
		Icon        string   `json:"icon_hash"`
		Banner      string   `json:"banner_hash"`
		Description string   `json:"description"`
		Tag         string   `json:"tag"`
		Badge       string   `json:"badge_hash"`
		Games       []string `json:"game_application_ids"`
		Members     int      `json:"approximate_member_count"`
		Online      int      `json:"approximate_presence_count"`
		Traits      []struct {
			Label string `json:"label"`
			Emoji string `json:"emoji_name"`
		} `json:"traits"`
	}
	if err = c.RequestJSON(&p, "GET", api.EndpointGuilds+id.String()+"/profile?with_counts=true"); err != nil {
		return out, err
	}
	out.Guild.ID, out.Guild.Name, out.Guild.Icon, out.Guild.Banner = id, p.Name, p.Icon, p.Banner
	out.Profile.Tag, out.Profile.Badge, out.Profile.Games = p.Tag, p.Badge, p.Games
	out.Members, out.Online, out.Description = p.Members, p.Online, p.Description
	out.Icons = c.gameIcons(p.Games)
	for _, t := range p.Traits {
		out.Traits = append(out.Traits, t.Emoji+" "+t.Label)
	}
	return out, nil
}
