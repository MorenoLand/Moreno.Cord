package client

import (
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

func (c *Client) Greet(channel discord.ChannelID, message discord.MessageID, sticker string) error {
	return c.FastRequest("POST", api.EndpointChannels+channel.String()+"/greet", httputil.WithJSONBody(map[string]any{"sticker_ids": []string{sticker}, "message_reference": map[string]any{"message_id": message}}))
}
