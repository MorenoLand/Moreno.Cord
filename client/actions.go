package client

import (
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"github.com/twmb/murmur3"
	"io"
	"mime/multipart"
	"slices"
	"strconv"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/sendpart"
	"github.com/diamondburned/ningen/v3"
	"github.com/diamondburned/ningen/v3/states/member"
)

type File struct {
	Name        string
	Reader      io.ReadCloser
	Description string
	Spoiler     bool
}

type Tag struct {
	ID    discord.TagID
	Name  string
	Emoji string
	Image string
}

type Post struct {
	ID                                     discord.ChannelID
	Name, Author, Preview, Image, Reaction string
	AuthorID                               discord.UserID
	Count, Reactions                       int
	Tags                                   []Tag
	Old, Unread, Mine                      bool
	Emoji                                  discord.APIEmoji
	EmojiImage                             string
}

type Member struct {
	ID           discord.UserID
	Name, Avatar string
	Header       bool
	Status       discord.Status
	Owner        bool
}

func (c *Client) Send(channelID discord.ChannelID, content string, reply discord.MessageID, files []File, silent ...bool) error {
	data := api.SendMessageData{Content: content}
	if reply.IsValid() {
		data.Reference = &discord.MessageReference{MessageID: reply}
		if len(silent) > 0 && silent[0] || len(silent) == 0 && c.QuietReplies.Load() {
			data.AllowedMentions = &api.AllowedMentions{Parse: []api.AllowedMentionType{api.AllowUserMention, api.AllowRoleMention, api.AllowEveryoneMention}, RepliedUser: option.False}
		}
	}
	for _, f := range files {
		if s, ok := f.Reader.(io.Seeker); ok {
			s.Seek(0, io.SeekStart)
		}
		data.Files = append(data.Files, sendpart.File{Name: f.Name, Reader: f.Reader})
	}
	attachments, described := []map[string]any{}, false
	for i, f := range files {
		name := f.Name
		if f.Spoiler {
			name = "SPOILER_" + name
		}
		data.Files[i].Name, described = name, described || f.Description != ""
		attachments = append(attachments, map[string]any{"id": i, "filename": name, "description": f.Description})
	}
	if !described {
		_, err := c.SendMessageComplex(channelID, data)
		return err
	}
	var sent discord.Message
	return sendpart.POST(c.Client.Client, describedMessage{data, attachments}, &sent, api.EndpointChannels+channelID.String()+"/messages")
}

type describedMessage struct {
	api.SendMessageData
	Attachments []map[string]any `json:"attachments"`
}

func (m describedMessage) WriteMultipart(w *multipart.Writer) error {
	return sendpart.Write(w, m, m.Files)
}

func (c *Client) ToggleReaction(channelID discord.ChannelID, id discord.MessageID, emoji discord.APIEmoji, mine bool) error {
	if mine {
		return c.Unreact(channelID, id, emoji)
	}
	return c.React(channelID, id, emoji)
}

func (c *Client) SendPoll(channelID discord.ChannelID, question string, answers []string, hours int, multi bool) error {
	media := make([]map[string]any, 0, len(answers))
	for _, answer := range answers {
		media = append(media, map[string]any{"poll_media": map[string]any{"text": answer}})
	}
	poll := map[string]any{
		"question":          map[string]any{"text": question},
		"answers":           media,
		"duration":          hours,
		"allow_multiselect": multi,
		"layout_type":       1,
	}
	return c.FastRequest("POST", api.EndpointChannels+channelID.String()+"/messages", httputil.WithJSONBody(map[string]any{"poll": poll}))
}

func (c *Client) Pins(channelID discord.ChannelID) ([]discord.Message, error) {
	return c.PinnedMessages(channelID)
}

func (c *Client) Find(channelID discord.ChannelID, query, sortBy, sortOrder string, offset int) ([]discord.Message, int, error) {
	ch, err := c.Cabinet.Channel(channelID)
	if err != nil {
		return nil, 0, err
	}
	data := c.searchData(ch, query)
	data.SortBy, data.SortOrder, data.Offset = sortBy, sortOrder, uint(offset)
	var res api.SearchResponse
	if ch.GuildID.IsValid() {
		res, err = c.Search(ch.GuildID, data)
	} else {
		err = c.RequestJSON(&res, "GET", api.EndpointChannels+channelID.String()+"/messages/search", httputil.WithSchema(c.Client, data))
	}
	var found []discord.Message
	for _, group := range res.Messages {
		if len(group) > 0 {
			found = append(found, group[0])
		}
	}
	return found, int(res.TotalResults), err
}

func (c *Client) Posts(forumID discord.ChannelID, byCreation bool) ([]Post, []Tag, error) {
	var res struct {
		Threads []discord.Channel `json:"threads"`
		Members []threadMember    `json:"members"`
	}
	order := "last_message_time"
	if byCreation {
		order = "creation_time"
	}
	for _, archived := range []string{"false", "true"} {
		var page struct {
			Threads []discord.Channel `json:"threads"`
			Members []threadMember    `json:"members"`
		}
		if err := c.RequestJSON(&page, "GET", api.EndpointChannels+forumID.String()+"/threads/search?archived="+archived+"&sort_by="+order+"&sort_order=desc&limit=25"); err != nil {
			return nil, nil, err
		}
		res.Threads, res.Members = append(res.Threads, page.Threads...), append(res.Members, page.Members...)
	}
	forum, err := c.Cabinet.Channel(forumID)
	if err != nil {
		return nil, nil, err
	}
	var tags []Tag
	byID := map[discord.TagID]Tag{}
	for _, t := range forum.AvailableTags {
		tag := Tag{ID: t.ID, Name: t.Name}
		if t.EmojiName != nil {
			tag.Emoji = string(*t.EmojiName)
		}
		if t.EmojiID.IsValid() {
			tag.Emoji, tag.Image = "", discord.Emoji{ID: t.EmojiID}.EmojiURL()+"?size=48"
		}
		tags, byID[t.ID] = append(tags, tag), tag
	}
	ids := make([]string, len(res.Threads))
	for i, t := range res.Threads {
		ids[i] = t.ID.String()
	}
	var data struct {
		Threads map[string]struct {
			First *discord.Message `json:"first_message"`
		} `json:"threads"`
	}
	for batch := range slices.Chunk(ids, 25) {
		c.RequestJSON(&data, "POST", api.EndpointChannels+forumID.String()+"/post-data", httputil.WithJSONBody(map[string]any{"thread_ids": batch}))
	}
	c.join(res.Members)
	posts := make([]Post, len(res.Threads))
	for i, t := range res.Threads {
		t.GuildID = forum.GuildID
		c.Cabinet.ChannelSet(&t, false)
		p := Post{ID: t.ID, Name: t.Name, Count: t.MessageCount, Old: t.ThreadMetadata != nil && t.ThreadMetadata.Archived, Unread: c.ChannelIsUnread(t.ID, ningen.UnreadOpts{}) != ningen.ChannelRead}
		for _, id := range t.AppliedTags {
			p.Tags = append(p.Tags, byID[id])
		}
		if first := data.Threads[t.ID.String()].First; first != nil {
			c.Learn(first.Author)
			p.AuthorID, p.Author, p.Preview = first.Author.ID, c.AuthorName(forum.GuildID, first.Author), strings.Join(strings.Fields(strings.NewReplacer("**", "", "__", "", "`", "", "||", "").Replace(first.Content)), " ")
			for _, file := range first.Attachments {
				if strings.HasPrefix(file.ContentType, "image/") {
					p.Image = file.Proxy + "?width=160&height=160"
					break
				}
			}
			if len(first.Reactions) > 0 {
				r := first.Reactions[0]
				p.Reaction, p.Reactions, p.Mine, p.Emoji = r.Emoji.Name, r.Count, r.Me, r.Emoji.APIString()
				if r.Emoji.ID.IsValid() {
					p.EmojiImage = r.Emoji.EmojiURL() + "?size=48"
				}
			}
		}
		if d := forum.DefaultReactionEmoji; p.Emoji == "" && d != nil {
			e := discord.Emoji{Name: "x"}
			if d.EmojiName != nil {
				e.Name = *d.EmojiName
			}
			if d.EmojiID.IsValid() {
				e.ID = d.EmojiID
			}
			if e.ID.IsValid() {
				p.EmojiImage = e.EmojiURL() + "?size=48"
			}
			p.Reaction, p.Emoji = e.Name, e.APIString()
		}
		posts[i] = p
	}
	return posts, tags, nil
}

func (c *Client) NewPost(forumID discord.ChannelID, title, content string) (discord.ChannelID, error) {
	var thread discord.Channel
	body := map[string]any{"name": title, "message": map[string]any{"content": content}}
	err := c.RequestJSON(&thread, "POST", api.EndpointChannels+forumID.String()+"/threads", httputil.WithJSONBody(body))
	return thread.ID, err
}

func (c *Client) NewThread(channelID discord.ChannelID, id discord.MessageID, name string) (discord.ChannelID, error) {
	thread, err := c.StartThreadWithMessage(channelID, id, api.StartThreadData{Name: name})
	if err != nil {
		return 0, err
	}
	c.Cabinet.ChannelSet(thread, false)
	return thread.ID, nil
}

func (c *Client) DirectMessage(userID discord.UserID) (discord.ChannelID, error) {
	ch, err := c.CreatePrivateChannel(userID)
	if err != nil {
		return 0, err
	}
	c.Cabinet.ChannelSet(ch, false)
	return ch.ID, nil
}

func (c *Client) Members(guildID discord.GuildID, channelID discord.ChannelID, chunk int) []Member {
	if !guildID.IsValid() {
		ch, err := c.Cabinet.Channel(channelID)
		if err != nil {
			return nil
		}
		users := slices.Clone(ch.DMRecipients)
		me, meErr := c.Cabinet.Me()
		if meErr == nil && ch.Type == discord.GroupDM {
			users = append(users, *me)
			slices.SortFunc(users, func(x, y discord.User) int {
				return strings.Compare(strings.ToLower(x.Username), strings.ToLower(y.Username))
			})
		}
		friends := map[discord.UserID]bool{}
		for _, f := range c.Friends() {
			friends[f.ID] = f.Type == discord.FriendRelationship
		}
		list := make([]Member, len(users))
		for i, u := range users {
			status := discord.OfflineStatus
			if meErr == nil && u.ID == me.ID {
				status = c.Status()
			} else if friends[u.ID] {
				status = c.status(0, u.ID)
			}
			list[i] = Member{ID: u.ID, Name: c.Name(u), Avatar: AvatarURL(u), Status: status, Owner: u.ID == ch.OwnerID}
		}
		if ch.Type == discord.GroupDM {
			list = append([]Member{{Header: true, Name: "Members—" + strconv.Itoa(len(list))}}, list...)
		}
		return list
	}
	if ch, err := c.Cabinet.Channel(channelID); err == nil && (ch.Type == discord.GuildPublicThread || ch.Type == discord.GuildPrivateThread || ch.Type == discord.GuildAnnouncementThread) {
		return c.threadRows(guildID, channelID)
	}
	func() {
		defer func() { recover() }()
		c.MemberState.RequestMemberList(guildID, channelID, chunk)
	}()
	l, err := c.MemberState.GetMemberListDirect(guildID, c.memberListID(guildID, channelID))
	if err != nil {
		return nil
	}
	return c.memberRows(guildID, l)
}

func (c *Client) memberListID(guildID discord.GuildID, channelID discord.ChannelID) string {
	ch, err := c.Cabinet.Channel(channelID)
	if err == nil && ch.ParentID.IsValid() && (ch.Type == discord.GuildPublicThread || ch.Type == discord.GuildPrivateThread || ch.Type == discord.GuildAnnouncementThread) {
		ch, err = c.Cabinet.Channel(ch.ParentID)
	}
	if err != nil {
		return "everyone"
	}
	role, err := c.Cabinet.Role(guildID, discord.RoleID(guildID))
	open := err != nil || role.Permissions.Has(discord.PermissionViewChannel)
	var entries []string
	for _, o := range ch.Overwrites {
		switch {
		case o.Allow.Has(discord.PermissionViewChannel):
			entries = append(entries, "allow:"+o.ID.String())
			open = open || o.ID == discord.Snowflake(guildID)
		case o.Deny.Has(discord.PermissionViewChannel):
			entries = append(entries, "deny:"+o.ID.String())
			open = false
		}
	}
	if open && !slices.ContainsFunc(ch.Overwrites, func(o discord.Overwrite) bool { return o.Deny.Has(discord.PermissionViewChannel) }) {
		return "everyone"
	}
	slices.Sort(entries)
	return strconv.FormatUint(uint64(murmur3.StringSum32(strings.Join(entries, ","))), 10)
}

func (c *Client) memberRows(guildID discord.GuildID, l *member.List) []Member {
	var list []Member
	counts := map[string]uint64{}
	l.ViewGroups(func(groups []gatewayGroup) {
		for _, g := range groups {
			counts[g.ID] = g.Count
		}
	})
	l.ViewItems(func(items []gatewayItem) {
		for _, it := range items {
			switch {
			case it.Group != nil:
				list = append(list, Member{Header: true, Name: c.groupName(guildID, it.Group.ID, counts[it.Group.ID])})
			case it.Member != nil:
				u, name := it.Member.User, it.Member.Nick
				if name == "" {
					name = c.Name(u)
				}
				list = append(list, Member{ID: u.ID, Name: name, Avatar: AvatarURL(u), Status: it.Member.Presence.Status})
			}
		}
	})
	return list
}

func (c *Client) status(guildID discord.GuildID, userID discord.UserID) discord.Status {
	if p, err := c.PresenceStore.Presence(guildID, userID); err == nil {
		return p.Status
	}
	return discord.OfflineStatus
}

func (c *Client) CustomEmojis(guildID discord.GuildID) []discord.Emoji {
	g, err := c.Cabinet.Guild(guildID)
	if err != nil {
		return nil
	}
	return slices.Clone(g.Emojis)
}

func (c *Client) JoinThread(id discord.ChannelID, join bool) error {
	method := "DELETE"
	if join {
		method = "PUT"
	}
	c.joined.Store(id, join)
	return c.FastRequest(method, api.EndpointChannels+id.String()+"/thread-members/@me")
}

func (c *Client) MuteThread(id discord.ChannelID, change map[string]any) error {
	return c.FastRequest("PATCH", api.EndpointChannels+id.String()+"/thread-members/@me/settings", httputil.WithJSONBody(change))
}

func (c *Client) SetThread(id discord.ChannelID, change map[string]any) error {
	return c.FastRequest("PATCH", api.EndpointChannels+id.String(), httputil.WithJSONBody(change))
}

func (c *Client) ThreadMembership(id discord.ChannelID) (joined, muted bool) {
	var member struct {
		Muted bool `json:"muted"`
	}
	err := c.RequestJSON(&member, "GET", api.EndpointChannels+id.String()+"/thread-members/@me")
	return err == nil, member.Muted
}

func (c *Client) SuppressEmbeds(channelID discord.ChannelID, messageID discord.MessageID, flags discord.MessageFlags) error {
	return c.FastRequest("PATCH", api.EndpointChannels+channelID.String()+"/messages/"+messageID.String(), httputil.WithJSONBody(map[string]any{"flags": flags | discord.SuppressEmbeds}))
}

func (c *Client) SuperReact(channelID discord.ChannelID, id discord.MessageID, emoji discord.APIEmoji) error {
	return c.FastRequest("PUT", api.EndpointChannels+channelID.String()+"/messages/"+id.String()+"/reactions/"+emoji.PathString()+"/@me?location=Message&type=1")
}

func (c *Client) Publish(channelID discord.ChannelID, id discord.MessageID) error {
	return c.FastRequest("POST", api.EndpointChannels+channelID.String()+"/messages/"+id.String()+"/crosspost")
}

func (c *Client) Followers(channelID discord.ChannelID) (int, error) {
	var stats struct {
		Guilds int `json:"guilds_following"`
	}
	err := c.RequestJSON(&stats, "GET", api.EndpointChannels+channelID.String()+"/follower-stats")
	return stats.Guilds, err
}

func (c *Client) ReactionUsers(channelID discord.ChannelID, id discord.MessageID, r discord.Reaction) ([]discord.User, error) {
	var users []discord.User
	for kind, count := range []int{max(r.CountDetails.Normal, r.Count-r.CountDetails.Burst), r.CountDetails.Burst} {
		if count == 0 || len(users) >= 3 {
			continue
		}
		var page []discord.User
		if err := c.RequestJSON(&page, "GET", api.EndpointChannels+channelID.String()+"/messages/"+id.String()+"/reactions/"+r.Emoji.APIString().PathString()+"?limit=3&type="+strconv.Itoa(kind)); err != nil {
			return nil, err
		}
		for _, u := range page {
			if len(users) < 3 && !slices.ContainsFunc(users, func(o discord.User) bool { return o.ID == u.ID }) {
				users = append(users, u)
			}
		}
	}
	return users, nil
}
