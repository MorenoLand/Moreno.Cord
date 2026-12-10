package client

import (
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

func savedMessage(channelID discord.ChannelID, id discord.MessageID) string {
	return api.Endpoint + "users/@me/saved-messages/" + channelID.String() + "/" + id.String()
}

func (c *Client) Bookmarks() (map[discord.MessageID]bool, error) {
	var res struct {
		IDs []string `json:"bookmark_ids"`
	}
	err := c.RequestJSON(&res, "GET", api.Endpoint+"users/@me/saved-messages?bookmark_ids=true")
	out := map[discord.MessageID]bool{}
	for _, key := range res.IDs {
		if id, err := discord.ParseSnowflake(key[strings.LastIndexAny(key, "-_:/")+1:]); err == nil {
			out[discord.MessageID(id)] = true
		}
	}
	return out, err
}

func (c *Client) SetBookmark(channelID discord.ChannelID, id discord.MessageID, on bool) error {
	if on {
		return c.FastRequest("PUT", savedMessage(channelID, id), httputil.WithJSONBody(map[string]any{}))
	}
	return c.FastRequest("DELETE", savedMessage(channelID, id))
}
