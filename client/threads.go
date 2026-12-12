package client

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"sync"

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
	all, _ := c.Cabinet.Channels(guildID)
	if len(all) == 0 {
		return false
	}
	if _, loaded := c.joinedGuilds.LoadOrStore(guildID, true); loaded {
		return false
	}
	for _, forum := range all {
		if forum.Type != discord.GuildForum || !c.Offline().HasPermissions(forum.ID, discord.PermissionViewChannel) {
			continue
		}
		for offset := 0; offset < 100; offset += 25 {
			var res struct {
				Threads []discord.Channel `json:"threads"`
				Members []threadMember    `json:"members"`
				More    bool              `json:"has_more"`
			}
			if c.RequestJSON(&res, "GET", api.EndpointChannels+forum.ID.String()+"/threads/search?archived=false&sort_by=last_message_time&sort_order=desc&limit=25&offset="+strconv.Itoa(offset)) != nil {
				break
			}
			c.join(res.Members)
			for _, t := range res.Threads {
				if c.Joined(t.ID) {
					t.GuildID, changed = guildID, true
					c.Cabinet.ChannelSet(&t, false)
				}
			}
			if !res.More {
				break
			}
		}
	}
	return changed
}

// MessageThread returns the thread started by a message (the message's
// "thread" field) and registers the thread channel so it can be opened.
func (c *Client) MessageThread(channelID discord.ChannelID, messageID discord.MessageID) (discord.ChannelID, error) {
	var raw json.RawMessage
	if err := c.RequestJSON(&raw, "GET", api.EndpointChannels+channelID.String()+"/messages/"+messageID.String()); err != nil {
		return 0, err
	}
	var m struct {
		Thread *discord.Channel `json:"thread"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return 0, err
	}
	if m.Thread == nil || !m.Thread.ID.IsValid() {
		return 0, errors.New("message has no thread")
	}
	c.Cabinet.ChannelSet(m.Thread, false)
	return m.Thread.ID, nil
}

func (c *Client) ForumOf(id discord.ChannelID) discord.ChannelID {
	if ch, err := c.Cabinet.Channel(id); err == nil && (ch.Type == discord.GuildPublicThread || ch.Type == discord.GuildPrivateThread) && c.IsForum(ch.ParentID) {
		return ch.ParentID
	}
	return 0
}

var unresolved sync.Map

func (c *Client) ResolveChannel(id discord.ChannelID) (*discord.Channel, error) {
	if ch, err := c.Cabinet.Channel(id); err == nil {
		return ch, nil
	}
	if _, bad := unresolved.LoadOrStore(id, true); bad {
		return nil, errors.New("unavailable")
	}
	var ch discord.Channel
	if err := c.RequestJSON(&ch, "GET", api.EndpointChannels+id.String()); err != nil {
		return nil, err
	}
	unresolved.Delete(id)
	c.Cabinet.ChannelSet(&ch, false)
	return &ch, nil
}

var threadLists sync.Map

type listedMember struct {
	UserID   discord.UserID `json:"user_id"`
	Member   *discord.Member `json:"member"`
	Presence struct {
		Status discord.Status `json:"status"`
	} `json:"presence"`
}

func (c *Client) learnThreadMembers(raw []byte) {
	var ev struct {
		Thread  discord.ChannelID `json:"thread_id"`
		Members []listedMember    `json:"members"`
	}
	if json.Unmarshal(raw, &ev) == nil && ev.Thread.IsValid() {
		threadLists.Store(ev.Thread, ev.Members)
	}
}

func (c *Client) threadRows(guildID discord.GuildID, id discord.ChannelID) []Member {
	stored, ok := threadLists.Load(id)
	if !ok {
		return nil
	}
	roles, _ := c.Cabinet.Roles(guildID)
	slices.SortFunc(roles, func(x, y discord.Role) int { return y.Position - x.Position })
	groups, order := map[string][]Member{}, []string{}
	for _, m := range stored.([]listedMember) {
		row := Member{ID: m.UserID, Status: m.Presence.Status}
		if m.Member != nil {
			row.Name, row.Avatar = m.Member.Nick, AvatarURL(m.Member.User)
			if row.Name == "" {
				row.Name = c.Name(m.Member.User)
			}
		} else {
			u := c.User(m.UserID)
			row.Name, row.Avatar = c.Name(u), AvatarURL(u)
		}
		if row.Status == "" {
			row.Status = c.status(guildID, m.UserID)
		}
		key := "online"
		if row.Status == discord.OfflineStatus || row.Status == discord.InvisibleStatus {
			key = "offline"
		} else if m.Member != nil {
			for _, r := range roles {
				if r.Hoist && slices.Contains(m.Member.RoleIDs, r.ID) {
					key = r.ID.String()
					break
				}
			}
		}
		groups[key] = append(groups[key], row)
	}
	for _, r := range roles {
		if len(groups[r.ID.String()]) > 0 {
			order = append(order, r.ID.String())
		}
	}
	order = append(order, "online", "offline")
	var list []Member
	for _, key := range order {
		if rows := groups[key]; len(rows) > 0 {
			list = append(list, Member{Header: true, Name: c.groupName(guildID, key, uint64(len(rows)))})
			list = append(list, rows...)
		}
	}
	return list
}
