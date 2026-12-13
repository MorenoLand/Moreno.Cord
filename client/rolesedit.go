package client

import (
	"strconv"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

func (c *Client) RoleCounts(id discord.GuildID) (map[discord.RoleID]int, error) {
	raw := map[string]int{}
	err := c.RequestJSON(&raw, "GET", api.EndpointGuilds+id.String()+"/roles/member-counts")
	out := map[discord.RoleID]int{}
	for k, v := range raw {
		if n, e := strconv.ParseUint(k, 10, 64); e == nil {
			out[discord.RoleID(n)] = v
		}
	}
	return out, err
}

func (c *Client) EditRole(guild discord.GuildID, role discord.RoleID, change map[string]any) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+guild.String()+"/roles/"+role.String(), httputil.WithJSONBody(change))
}

func (c *Client) CreateRole(guild discord.GuildID) error {
	return c.FastRequest("POST", api.EndpointGuilds+guild.String()+"/roles", httputil.WithJSONBody(map[string]any{}))
}

func RoleIconURL(r discord.Role) string {
	if r.Icon == "" {
		return ""
	}
	return cdn + "role-icons/" + r.ID.String() + "/" + string(r.Icon) + ".png?size=64"
}

func (c *Client) DuplicateRole(guild discord.GuildID, r discord.Role) error {
	return c.FastRequest("POST", api.EndpointGuilds+guild.String()+"/roles", httputil.WithJSONBody(map[string]any{"name": r.Name, "color": int(r.Color), "hoist": r.Hoist, "mentionable": r.Mentionable, "permissions": strconv.FormatUint(uint64(r.Permissions), 10)}))
}

func (c *Client) DeleteRole(guild discord.GuildID, role discord.RoleID) error {
	return c.FastRequest("DELETE", api.EndpointGuilds+guild.String()+"/roles/"+role.String())
}
