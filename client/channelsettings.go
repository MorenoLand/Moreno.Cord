package client

import (
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

const pinnedFlag = 2048

type ChannelSettings struct {
	Muted         bool `json:"muted"`
	Notifications int  `json:"message_notifications"`
	Flags         int  `json:"flags"`
}

func (s ChannelSettings) Pinned() bool { return s.Flags&pinnedFlag != 0 }

func (c *Client) ChannelSettings(guild discord.GuildID, channel discord.ChannelID, change map[string]any) (out ChannelSettings, err error) {
	var reply struct {
		Overrides []struct {
			ID discord.ChannelID `json:"channel_id"`
			ChannelSettings
		} `json:"channel_overrides"`
	}
	body := map[string]any{}
	if change != nil {
		body["channel_overrides"] = map[string]any{channel.String(): change}
	}
	err = c.RequestJSON(&reply, "PATCH", api.EndpointMe+"/guilds/"+guild.String()+"/settings", httputil.WithJSONBody(body))
	out.Notifications = 3
	for _, o := range reply.Overrides {
		if o.ID == channel {
			out = o.ChannelSettings
		}
	}
	return out, err
}

func MuteFor(minutes int) map[string]any {
	config := map[string]any{"end_time": nil, "selected_time_window": -1}
	if minutes > 0 {
		config = map[string]any{"end_time": time.Now().Add(time.Duration(minutes) * time.Minute).UTC().Format(time.RFC3339), "selected_time_window": minutes * 60}
	}
	return map[string]any{"muted": true, "mute_config": config}
}

func (s ChannelSettings) Pin() map[string]any {
	return map[string]any{"flags": s.Flags ^ pinnedFlag}
}

func (c *Client) DuplicateChannel(id discord.ChannelID) error {
	ch, err := c.Cabinet.Channel(id)
	if err != nil {
		return err
	}
	return c.FastRequest("POST", api.EndpointGuilds+ch.GuildID.String()+"/channels", httputil.WithJSONBody(map[string]any{"name": ch.Name, "type": ch.Type, "topic": ch.Topic, "parent_id": ch.ParentID, "nsfw": ch.NSFW, "permission_overwrites": ch.Overwrites}))
}

func (c *Client) DeleteChannelNow(id discord.ChannelID) error {
	return c.FastRequest("DELETE", api.EndpointChannels+id.String())
}
