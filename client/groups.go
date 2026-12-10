package client

import (
	"fmt"
	"github.com/diamondburned/arikawa/v3/api"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
)

type gatewayGroup = gateway.GuildMemberListGroup
type gatewayItem = gateway.GuildMemberListOpItem

func (c *Client) groupName(guildID discord.GuildID, id string, count uint64) string {
	name := id
	if snowflake, err := discord.ParseSnowflake(id); err == nil {
		if role, err := c.Cabinet.Role(guildID, discord.RoleID(snowflake)); err == nil {
			name = role.Name
		}
	}
	return fmt.Sprintf("%s — %d", strings.ToUpper(name), count)
}

func (c *Client) AddRecipient(channelID discord.ChannelID, userID discord.UserID) error {
	return c.FastRequest("PUT", api.EndpointChannels+channelID.String()+"/recipients/"+userID.String())
}
