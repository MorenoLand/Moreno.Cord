package client

import (
	"encoding/json"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

type threadMember struct {
	ID discord.ChannelID `json:"id"`
}

func (c *Client) learnThreads(raw []byte) {
	var ev struct {
		Members []threadMember `json:"members"`
	}
	if json.Unmarshal(raw, &ev) == nil {
		c.join(ev.Members)
	}
}

func (c *Client) join(members []threadMember) {
	for _, m := range members {
		c.joined.Store(m.ID, true)
	}
}

func (c *Client) Joined(id discord.ChannelID) bool {
	joined, ok := c.joined.Load(id)
	return ok && joined == true
}

func (c *Client) LoadJoined(guildID discord.GuildID) (changed bool) {
	if _, loaded := c.joinedGuilds.LoadOrStore(guildID, true); loaded {
		return false
	}
	all, _ := c.Cabinet.Channels(guildID)
	for _, forum := range all {
		if forum.Type != discord.GuildForum || !c.Offline().HasPermissions(forum.ID, discord.PermissionViewChannel) {
			continue
		}
		var res struct {
			Threads []discord.Channel `json:"threads"`
			Members []threadMember    `json:"members"`
		}
		if c.RequestJSON(&res, "GET", api.EndpointChannels+forum.ID.String()+"/threads/search?archived=false&sort_by=last_message_time&sort_order=desc&limit=25") != nil {
			continue
		}
		c.join(res.Members)
		for _, t := range res.Threads {
			if c.Joined(t.ID) {
				t.GuildID, changed = guildID, true
				c.Cabinet.ChannelSet(&t, false)
			}
		}
	}
	return changed
}

func (c *Client) ForumOf(id discord.ChannelID) discord.ChannelID {
	if ch, err := c.Cabinet.Channel(id); err == nil && (ch.Type == discord.GuildPublicThread || ch.Type == discord.GuildPrivateThread) && c.IsForum(ch.ParentID) {
		return ch.ParentID
	}
	return 0
}
