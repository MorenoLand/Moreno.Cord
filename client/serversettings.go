package client

import (
	"encoding/base64"
	"net/http"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type SettingRow struct{ ID, Name, Detail, Image string }

func (c *Client) EditServer(id discord.GuildID, change map[string]any) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String(), httputil.WithJSONBody(change))
}

func (c *Client) ServerIcon(id discord.GuildID, image []byte) error {
	if len(image) == 0 {
		return c.EditServer(id, map[string]any{"icon": nil})
	}
	return c.EditServer(id, map[string]any{"icon": "data:" + http.DetectContentType(image) + ";base64," + base64.StdEncoding.EncodeToString(image)})
}

func (c *Client) ServerRows(id discord.GuildID, page string) (rows []SettingRow, err error) {
	base := api.EndpointGuilds + id.String()
	switch page {
	case "Bans":
		var list []struct {
			Reason string       `json:"reason"`
			User   discord.User `json:"user"`
		}
		err = c.RequestJSON(&list, "GET", base+"/bans")
		for _, b := range list {
			rows = append(rows, SettingRow{b.User.ID.String(), c.Name(b.User), b.Reason, AvatarURL(b.User)})
		}
	case "Invites":
		var list []struct {
			Code    string       `json:"code"`
			Uses    int          `json:"uses"`
			Inviter discord.User `json:"inviter"`
		}
		err = c.RequestJSON(&list, "GET", base+"/invites")
		for _, i := range list {
			rows = append(rows, SettingRow{i.Code, i.Code, c.Name(i.Inviter) + " · " + plural(i.Uses, "use"), AvatarURL(i.Inviter)})
		}
	case "Emoji":
		var list []discord.Emoji
		err = c.RequestJSON(&list, "GET", base+"/emojis")
		for _, e := range list {
			rows = append(rows, SettingRow{e.ID.String(), ":" + e.Name + ":", "", e.EmojiURL()})
		}
	case "Stickers":
		var list []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Tags string `json:"tags"`
		}
		err = c.RequestJSON(&list, "GET", base+"/stickers")
		for _, s := range list {
			rows = append(rows, SettingRow{s.ID, s.Name, s.Tags, "https://media.discordapp.net/stickers/" + s.ID + ".png?size=96"})
		}
	case "Roles":
		roles, rolesErr := c.Cabinet.Roles(id)
		for _, r := range roles {
			rows = append(rows, SettingRow{r.ID.String(), r.Name, "", ""})
		}
		err = rolesErr
	}
	return rows, err
}

func (c *Client) RemoveRow(id discord.GuildID, page, row string) error {
	if page == "Invites" {
		return c.FastRequest("DELETE", api.Endpoint+"invites/"+row)
	}
	return c.FastRequest("DELETE", api.EndpointGuilds+id.String()+"/bans/"+row)
}
