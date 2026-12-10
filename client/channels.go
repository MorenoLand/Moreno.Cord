package client

import (
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

func (c *Client) CanManage(channelID discord.ChannelID) bool {
	me, err := c.Cabinet.Me()
	if err != nil {
		return false
	}
	perms, err := c.State.State.Permissions(channelID, me.ID)
	return err == nil && perms.Has(discord.PermissionManageChannels)
}

func (c *Client) CreateChannel(guildID discord.GuildID, category discord.ChannelID, name string) error {
	body := map[string]any{"type": 0, "name": name, "parent_id": category.String()}
	return c.FastRequest("POST", api.EndpointGuilds+guildID.String()+"/channels", httputil.WithJSONBody(body))
}

func (c *Client) EditChannel(channelID discord.ChannelID, name, topic string) error {
	body := map[string]any{"name": name, "topic": topic}
	return c.FastRequest("PATCH", api.EndpointChannels+channelID.String(), httputil.WithJSONBody(body))
}
