package client

import (
	"context"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
)

type threadWatch struct {
	gateway.GuildSubscribeCommand
	Members []discord.ChannelID `json:"thread_member_lists"`
}

func (c *Client) WatchThread(guild discord.GuildID, thread discord.ChannelID) error {
	return c.SendGateway(context.Background(), &threadWatch{gateway.GuildSubscribeCommand{GuildID: guild, Typing: true, Threads: true, Activities: true}, []discord.ChannelID{thread}})
}
