package client

import (
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type GuildTag struct {
	Tag       string `json:"tag"`
	Badge     int    `json:"badge"`
	Primary   string `json:"badge_color_primary"`
	Secondary string `json:"badge_color_secondary"`
}

func (c *Client) GuildTag(id discord.GuildID) (out GuildTag, err error) {
	err = c.RequestJSON(&out, "GET", api.EndpointGuilds+id.String()+"/profile")
	return out, err
}

func (c *Client) SaveGuildTag(id discord.GuildID, t *GuildTag) error {
	body := map[string]any{"tag": nil}
	if t != nil {
		body = map[string]any{"tag": t.Tag, "badge": t.Badge, "badge_color_primary": nilIfEmpty(t.Primary), "badge_color_secondary": nilIfEmpty(t.Secondary)}
	}
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String()+"/profile", httputil.WithJSONBody(body))
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (c *Client) TagAdopted(id discord.GuildID) bool {
	var me struct {
		Primary struct {
			Guild   string `json:"identity_guild_id"`
			Enabled bool   `json:"identity_enabled"`
		} `json:"primary_guild"`
	}
	return c.RequestJSON(&me, "GET", api.EndpointMe) == nil && me.Primary.Enabled && me.Primary.Guild == id.String()
}

func (c *Client) AdoptTag(id discord.GuildID) error {
	return c.FastRequest("PUT", api.Endpoint+"users/@me/clan", httputil.WithJSONBody(map[string]any{"identity_guild_id": id.String(), "identity_enabled": true}))
}

type Widget struct {
	Enabled bool   `json:"enabled"`
	Channel string `json:"channel_id"`
}

func (c *Client) Widget(id discord.GuildID) (out Widget, err error) {
	err = c.RequestJSON(&out, "GET", api.EndpointGuilds+id.String()+"/widget")
	return out, err
}

func (c *Client) SetWidget(id discord.GuildID, w Widget) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String()+"/widget", httputil.WithJSONBody(map[string]any{"enabled": w.Enabled, "channel_id": nilIfEmpty(w.Channel)}))
}
