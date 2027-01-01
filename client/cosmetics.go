package client

import (
	"encoding/json"

	"github.com/diamondburned/arikawa/v3/discord"
)

const cdn = "https://cdn.discordapp.com/"

type NameStyle struct {
	Font   int   `json:"font_id"`
	Effect int   `json:"effect_id"`
	Colors []int `json:"colors"`
}

type Look struct {
	Style                             *NameStyle
	Tag, Badge, Decoration, Nameplate string
	Guild                             discord.GuildID
}

type rawLook struct {
	ID     discord.UserID `json:"id"`
	Name   string         `json:"username"`
	Styles *NameStyle     `json:"display_name_styles"`
	Guild  *struct {
		ID      string `json:"identity_guild_id"`
		Enabled *bool  `json:"identity_enabled"`
		Tag     string `json:"tag"`
		Badge   string `json:"badge"`
	} `json:"primary_guild"`
	Decoration *struct {
		Asset string `json:"asset"`
	} `json:"avatar_decoration_data"`
	Collectibles *struct {
		Nameplate *struct {
			Asset string `json:"asset"`
		} `json:"nameplate"`
	} `json:"collectibles"`
}

func (c *Client) Look(id discord.UserID) Look {
	if l, ok := c.looks.Load(id); ok {
		return l.(Look)
	}
	return Look{}
}

func (c *Client) learn(data []byte) {
	var value any
	if json.Unmarshal(data, &value) == nil {
		c.walk(value)
	}
}

func (c *Client) walk(value any) {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			c.walk(item)
		}
	case map[string]any:
		if v["interaction_metadata"] != nil {
			c.recordInvoker(v)
		}
		if v["message_snapshots"] != nil || v["poll"] != nil || v["call"] != nil {
			c.recordExtra(v)
		}
		if nick, ok := v["nickname"]; ok && v["type"] != nil {
			id, _ := v["id"].(string)
			if s, err := discord.ParseSnowflake(id); err == nil {
				name, _ := nick.(string)
				c.nicks.Store(discord.UserID(s), name)
			}
		}
		if format, ok := v["format_type"].(float64); ok && v["guild_id"] != nil {
			id, _ := v["id"].(string)
			name, _ := v["name"].(string)
			guild, _ := v["guild_id"].(string)
			c.stickers.Store(id, Sticker{ID: id, Name: name, Guild: guild, Format: int(format)})
		}
		if colors, ok := v["colors"].(map[string]any); ok && v["permissions"] != nil {
			c.recordRole(v["id"], colors)
		}
		if _, ok := v["username"]; ok {
			c.record(v)
		}
		for _, item := range v {
			c.walk(item)
		}
	}
}

func (c *Client) record(user map[string]any) {
	data, _ := json.Marshal(user)
	var r rawLook
	json.Unmarshal(data, &r)
	if !r.ID.IsValid() || r.Name == "" {
		return
	}
	var u discord.User
	if json.Unmarshal(data, &u) == nil {
		c.users.Store(r.ID, u)
	}
	l := c.Look(r.ID)
	if _, ok := user["display_name_styles"]; ok {
		l.Style = r.Styles
	}
	if _, ok := user["primary_guild"]; ok {
		l.Tag, l.Badge, l.Guild = "", "", 0
		if g := r.Guild; g != nil && (g.Enabled == nil || *g.Enabled) && g.Tag != "" {
			l.Tag = g.Tag
			if id, err := discord.ParseSnowflake(g.ID); err == nil {
				l.Guild = discord.GuildID(id)
			}
			if g.Badge != "" {
				l.Badge = cdn + "clan-badges/" + g.ID + "/" + g.Badge + ".png?size=32"
			}
		}
	}
	if _, ok := user["avatar_decoration_data"]; ok {
		l.Decoration = ""
		if r.Decoration != nil {
			l.Decoration = cdn + "avatar-decoration-presets/" + r.Decoration.Asset + ".png?size=96&passthrough=false"
		}
	}
	if _, ok := user["collectibles"]; ok {
		l.Nameplate = ""
		if r.Collectibles != nil && r.Collectibles.Nameplate != nil {
			l.Nameplate = cdn + "assets/collectibles/" + r.Collectibles.Nameplate.Asset + "static.png"
		}
	}
	c.looks.Store(r.ID, l)
}

func (c *Client) Name(u discord.User) string {
	if nick, ok := c.nicks.Load(u.ID); ok && nick != "" {
		return nick.(string)
	}
	return UserName(u)
}

func (c *Client) Learn(u discord.User) {
	c.users.LoadOrStore(u.ID, u)
}
