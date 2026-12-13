package client

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/diamondburned/ningen/v3"
)

const userAgent = chromeAgent
const buildNumber = 690964

var channelTypes = []discord.ChannelType{discord.GuildText, discord.GuildAnnouncement, discord.GuildVoice, discord.GuildForum, discord.GuildCategory}

type Client struct {
	joined, joinedGuilds sync.Map
	folderLock           sync.Mutex
	QuietReplies         atomic.Bool
	required             atomic.Value
	hidden               sync.Map
	*ningen.State
	users, looks, stickers, nicks sync.Map
	indexes                       sync.Map
	suggest                       atomic.Value
	session, modal, ring          atomic.Value
	extras, invoked               sync.Map
	settingsLock, settingsWrite   sync.Mutex
	settings                      []byte
}

type Guild struct {
	ID               discord.GuildID
	Name, Icon       string
	Unread, Mentions bool
	Count            int
}

type Folder struct {
	ID     int64
	Name   string
	Color  uint32
	Guilds []Guild
}

type Channel struct {
	ID                                               discord.ChannelID
	Name, Icon                                       string
	Category, Voice, Forum, Thread, Unread, Mentions bool
	Group, Locked, Rules                             bool
	Subtitle                                         string
	Connected                                        []Member
	Status                                           discord.Status
	User                                             discord.UserID
	Activity                                         Activity
}

func Connect(token string, handle func(gateway.Event)) (*Client, error) {
	api.UserAgent = userAgent
	ws.EnableRawEvents = true
	id := gateway.DefaultIdentifier(token)
	id.Capabilities, id.Presence = gateway.LazyUserNotes|gateway.VersionedReadStates|gateway.VersionedUserGuildSetttings|gateway.DedupeUserObjects|gateway.PrioritizedReadyPayload|gateway.MultipleGuildExperimentPopulations|gateway.NonChannelReadStates, nil
	id.Properties = gateway.IdentifyProperties{}
	for key, value := range superProps() {
		id.Properties[gateway.IdentifyPropertyKey(key)] = value
	}
	s, err := newState(id)
	if err != nil {
		return nil, err
	}
	s.Client.OnRequest = append(s.Client.OnRequest, httputil.WithHeaders(browserHeaders()))
	out := &Client{State: s}
	s.Handler.AddSyncHandler(func(ev gateway.Event) {
		if ready, ok := ev.(*gateway.ReadyEvent); ok {
			out.remember(ready.RawEventBody)
			out.learnAction(ready.RawEventBody)
			out.session.Store(ready.SessionID)
			out.learn(ready.RawEventBody)
		}
		if raw, ok := ev.(*ws.RawEvent); ok {
			if raw.OriginalType == "APPLICATION_COMMAND_AUTOCOMPLETE_RESPONSE" {
				out.showSuggestions(raw.Raw)
			}
			if raw.OriginalType == "INTERACTION_MODAL_CREATE" {
				out.showModal(raw.Raw)
			}
			if strings.HasPrefix(string(raw.OriginalType), "CALL_") {
				out.showRing(raw.Raw)
			}
			if raw.OriginalType == "USER_REQUIRED_ACTION_UPDATE" {
				out.learnAction(raw.Raw)
			}
			if raw.OriginalType == "THREAD_MEMBER_LIST_UPDATE" {
				out.learnThreadMembers(raw.Raw)
			}
			if raw.OriginalType == "THREAD_LIST_SYNC" {
				out.learnThreads(raw.Raw)
			}
			if raw.OriginalType != "READY" {
				out.learn(raw.Raw)
			}
			return
		}
		if _, ok := ev.(*gateway.ReadyEvent); ok {
			out.syncStatus()
		}
		switch e := ev.(type) {
		case *gateway.ThreadListSyncEvent:
			for _, m := range e.Members {
				out.joined.Store(m.ID, true)
			}
		case *gateway.ThreadMemberUpdateEvent:
			out.joined.Store(e.ID, true)
		case *gateway.ThreadMembersUpdateEvent:
			if me, err := out.Cabinet.Me(); err == nil {
				for _, m := range e.AddedMembers {
					if m.UserID == me.ID {
						out.joined.Store(e.ID, true)
					}
				}
			}
		}
		handle(ev)
	})
	ctx, cancel := context.WithCancel(context.Background())
	timer := time.AfterFunc(30*time.Second, cancel)
	if err := s.Open(ctx); err != nil {
		cancel()
		return nil, err
	}
	timer.Stop()
	return out, nil
}

func (c *Client) remember(ready []byte) {
	var body struct {
		Users         []discord.User `json:"users"`
		Relationships []struct {
			User discord.User `json:"user"`
		} `json:"relationships"`
	}
	json.Unmarshal(ready, &body)
	for _, r := range body.Relationships {
		body.Users = append(body.Users, r.User)
	}
	for _, u := range body.Users {
		if u.ID.IsValid() && u.Username != "" {
			c.users.Store(u.ID, u)
		}
	}
}

func (c *Client) guild(g discord.Guild) Guild {
	unread := c.Offline().GuildIsUnread(g.ID, ningen.GuildUnreadOpts{Types: channelTypes[:3]})
	out := Guild{ID: g.ID, Name: g.Name, Unread: unread != ningen.ChannelRead, Mentions: unread == ningen.ChannelMentioned}
	channels, _ := c.Cabinet.Channels(g.ID)
	for _, ch := range channels {
		if rs := c.ReadState.ReadState(ch.ID); rs != nil {
			out.Count += rs.MentionCount
		}
	}
	out.Mentions = out.Mentions || out.Count > 0
	if g.Icon != "" {
		out.Icon = g.IconURLWithType(discord.PNGImage) + "?size=96"
	}
	return out
}

func (c *Client) Folders() []Folder {
	c.folderLock.Lock()
	defer c.folderLock.Unlock()
	all, _ := c.Cabinet.Guilds()
	byID := map[discord.GuildID]discord.Guild{}
	for _, g := range all {
		byID[g.ID] = g
	}
	var folders []Folder
	settings := c.Ready().UserSettings
	if settings != nil {
		for _, f := range settings.GuildFolders {
			folder := Folder{ID: int64(f.ID), Name: f.Name, Color: uint32(f.Color)}
			for _, id := range f.GuildIDs {
				if g, ok := byID[id]; ok {
					folder.Guilds = append(folder.Guilds, c.guild(g))
					delete(byID, id)
				}
			}
			if len(folder.Guilds) > 0 {
				folders = append(folders, folder)
			}
		}
	}
	var rest []Folder
	for _, g := range all {
		if _, ok := byID[g.ID]; ok {
			rest = append(rest, Folder{Guilds: []Guild{c.guild(g)}})
		}
	}
	return append(rest, folders...)
}

func (c *Client) entry(ch discord.Channel, name string) Channel {
	unread := c.ChannelIsUnread(ch.ID, ningen.UnreadOpts{})
	muted := c.ChannelIsMuted(ch.ID, ningen.UnreadOpts{})
	return Channel{ID: ch.ID, Name: name, Locked: hidden(ch), Rules: ch.ID == c.rulesChannel(ch.GuildID), Voice: ch.Type == discord.GuildVoice, Forum: ch.Type == discord.GuildForum, Unread: unread != ningen.ChannelRead && !muted, Mentions: unread == ningen.ChannelMentioned}
}

func (c *Client) threads(guildID discord.GuildID) map[discord.ChannelID][]discord.Channel {
	threads := map[discord.ChannelID][]discord.Channel{}
	all, _ := c.Cabinet.Channels(guildID)
	for _, t := range all {
		if (t.Type == discord.GuildPublicThread || t.Type == discord.GuildPrivateThread || t.Type == discord.GuildAnnouncementThread) && (t.ThreadMetadata == nil || !t.ThreadMetadata.Archived) {
			threads[t.ParentID] = append(threads[t.ParentID], t)
		}
	}
	return threads
}

func (c *Client) GuildChannels(guildID discord.GuildID) ([]Channel, error) {
	threads := c.threads(guildID)
	all, err := c.Channels(guildID, channelTypes)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(all, func(a, b discord.Channel) int {
		if av, bv := a.Type == discord.GuildVoice, b.Type == discord.GuildVoice; av != bv {
			if av {
				return 1
			}
			return -1
		}
		if a.Position != b.Position {
			return a.Position - b.Position
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	categories := []discord.ChannelID{0}
	children := map[discord.ChannelID][]discord.Channel{}
	names := map[discord.ChannelID]string{}
	for _, ch := range all {
		if ch.Type == discord.GuildCategory {
			categories, names[ch.ID] = append(categories, ch.ID), ch.Name
		} else {
			parent := ch.ParentID
			if !parent.IsValid() {
				parent = 0
			}
			children[parent] = append(children[parent], ch)
		}
	}
	list := make([]Channel, 0, len(all))
	for _, id := range categories {
		if id != 0 {
			list = append(list, Channel{ID: id, Name: names[id], Category: true})
		}
		for _, ch := range children[id] {
			if hide, _ := c.hidden.Load(guildID); hide == true && c.MutedState.Channel(ch.ID) {
				continue
			}
			entry := c.entry(ch, ch.Name)
			if ch.Type == discord.GuildVoice {
				entry.Connected = c.connected(guildID, ch.ID)
			}
			list = append(list, entry)
			for _, t := range threads[ch.ID] {
				if ch.Type != discord.GuildForum || t.ThreadMember != nil || c.Joined(t.ID) {
					entry := c.entry(t, t.Name)
					entry.Thread = true
					list = append(list, entry)
				}
			}
		}
	}
	return list, nil
}

func (c *Client) DirectChannels() ([]Channel, error) {
	all, err := c.PrivateChannels()
	if err != nil {
		return nil, err
	}
	slices.SortFunc(all, func(x, y discord.Channel) int {
		kx, ky := max(x.LastMessageID, discord.MessageID(x.ID)), max(y.LastMessageID, discord.MessageID(y.ID))
		switch {
		case kx > ky:
			return -1
		case kx < ky:
			return 1
		}
		return 0
	})
	list := make([]Channel, 0, len(all))
	for _, ch := range all {
		names := make([]string, len(ch.DMRecipients))
		for j, u := range ch.DMRecipients {
			names[j] = c.Name(u)
		}
		name := ch.Name
		if name == "" {
			name = strings.Join(names, ", ")
		}
		entry := c.entry(ch, name)
		entry.Icon = AvatarURL(ch.DMRecipients[0])
		if entry.Group = ch.Type == discord.GroupDM; entry.Group {
			entry.Subtitle = strconv.Itoa(len(ch.DMRecipients)+1) + " Members"
			if ch.Icon != "" {
				entry.Icon = ch.IconURL() + "?size=80"
			}
		} else {
			entry.User, entry.Status = ch.DMRecipients[0].ID, c.status(0, ch.DMRecipients[0].ID)
			entry.Activity = c.Activity(0, entry.User)
		}
		list = append(list, entry)
	}
	return list, nil
}

type Target struct {
	Guild   discord.GuildID
	Channel discord.ChannelID
	Name    string
}

func (c *Client) Targets(query string) []Target {
	var found []Target
	query = strings.ToLower(query)
	match := func(guild discord.GuildID, id discord.ChannelID, name string) {
		if strings.Contains(strings.ToLower(name), query) {
			found = append(found, Target{guild, id, name})
		}
	}
	direct, _ := c.DirectChannels()
	for _, ch := range direct {
		match(0, ch.ID, ch.Name)
	}
	guilds, _ := c.Cabinet.Guilds()
	for _, g := range guilds {
		channels, _ := c.Cabinet.Channels(g.ID)
		for _, ch := range channels {
			if ch.Type != discord.GuildCategory && c.Offline().HasPermissions(ch.ID, discord.PermissionViewChannel) {
				match(g.ID, ch.ID, ch.Name+"  ·  "+g.Name)
			}
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return len(found[i].Name) < len(found[j].Name) })
	return found[:min(len(found), 20)]
}

func (c *Client) History(channelID discord.ChannelID, before discord.MessageID) ([]discord.Message, error) {
	var msgs []discord.Message
	var err error
	if before == 0 {
		msgs, err = c.State.State.Messages(channelID, 50)
	} else {
		msgs, err = c.MessagesBefore(channelID, before, 50)
	}
	msgs = slices.Clone(msgs)
	query := "/messages?limit=50"
	if before != 0 {
		query += "&before=" + before.String()
	}
	fetch := func() {
		var raw json.RawMessage
		if c.RequestJSON(&raw, "GET", api.EndpointChannels+channelID.String()+query) == nil {
			c.learn(raw)
		}
	}
	if slices.ContainsFunc(msgs, func(m discord.Message) bool {
		return m.Content == "" && len(m.Embeds)+len(m.Attachments)+len(m.Stickers) == 0
	}) {
		fetch()
	} else {
		go fetch()
	}
	slices.Reverse(msgs)
	return msgs, err
}

func (c *Client) AuthorName(guildID discord.GuildID, u discord.User) string {
	if guildID.IsValid() {
		if m, err := c.Cabinet.Member(guildID, u.ID); err == nil && m.Nick != "" {
			return m.Nick
		}
	}
	return c.Name(u)
}

func (c *Client) CanSend(channelID discord.ChannelID) bool {
	ch, err := c.Cabinet.Channel(channelID)
	return err == nil && (!ch.GuildID.IsValid() || c.HasPermissions(channelID, discord.PermissionSendMessages))
}

func (c *Client) IsForum(channelID discord.ChannelID) bool {
	ch, err := c.Cabinet.Channel(channelID)
	return err == nil && ch.Type == discord.GuildForum
}

func UserName(u discord.User) string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

func AvatarURL(u discord.User) string { return u.AvatarURLWithType(discord.PNGImage) + "?size=80" }

func (c *Client) connected(guildID discord.GuildID, channelID discord.ChannelID) []Member {
	states, _ := c.Cabinet.VoiceStates(guildID)
	var list []Member
	for _, s := range states {
		if s.ChannelID != channelID {
			continue
		}
		u := c.User(s.UserID)
		if m, err := c.Cabinet.Member(guildID, s.UserID); err == nil {
			u = m.User
		}
		list = append(list, Member{ID: s.UserID, Name: c.AuthorName(guildID, u), Avatar: AvatarURL(u)})
	}
	slices.SortFunc(list, func(a, b Member) int { return strings.Compare(a.Name, b.Name) })
	return list
}

func hidden(ch discord.Channel) bool {
	for _, o := range ch.Overwrites {
		if o.Type == discord.OverwriteRole && discord.GuildID(o.ID) == ch.GuildID && o.Deny.Has(discord.PermissionViewChannel) {
			return true
		}
	}
	return false
}

func (c *Client) rulesChannel(guildID discord.GuildID) discord.ChannelID {
	if g, err := c.Cabinet.Guild(guildID); err == nil && g.RulesChannelID.IsValid() {
		return g.RulesChannelID
	}
	return discord.ChannelID(discord.NullSnowflake)
}

func (c *Client) syncStatus() {
	var settings struct {
		Status discord.Status `json:"status"`
	}
	me, err := c.Cabinet.Me()
	if err == nil && c.RequestJSON(&settings, "GET", api.EndpointMe+"/settings") == nil && settings.Status != "" {
		c.PresenceStore.PresenceSet(0, &discord.Presence{User: *me, Status: settings.Status}, true)
	}
}

func (c *Client) Invite(channelID discord.ChannelID) (string, error) {
	var invite struct {
		Code string `json:"code"`
	}
	err := c.RequestJSON(&invite, "POST", api.EndpointChannels+channelID.String()+"/invites", httputil.WithJSONBody(map[string]any{"max_age": 604800, "max_uses": 0}))
	return "https://discord.gg/" + invite.Code, err
}

func (c *Client) ActiveThreads(guildID discord.GuildID) (string, error) {
	var names []string
	for parent, list := range c.threads(guildID) {
		ch, err := c.Cabinet.Channel(parent)
		if err != nil {
			continue
		}
		for _, t := range list {
			names = append(names, "#"+ch.Name+" › "+t.Name)
		}
	}
	slices.Sort(names)
	return strings.Join(names, "\n"), nil
}

func (c *Client) ChannelThreads(guildID discord.GuildID, id discord.ChannelID) (string, error) {
	var names []string
	for _, t := range c.threads(guildID)[id] {
		names = append(names, t.Name)
	}
	slices.Sort(names)
	return strings.Join(names, "\n"), nil
}

func (c *Client) Muted(id discord.ChannelID) bool { return c.MutedState.Channel(id) }

func (c *Client) Around(channelID discord.ChannelID, id discord.MessageID) ([]discord.Message, error) {
	msgs, err := c.MessagesAround(channelID, id, 50)
	slices.SortFunc(msgs, func(a, b discord.Message) int { return cmp.Compare(a.ID, b.ID) })
	return msgs, err
}

func (c *Client) After(channelID discord.ChannelID, id discord.MessageID) ([]discord.Message, error) {
	msgs, err := c.MessagesAfter(channelID, id, 50)
	slices.SortFunc(msgs, func(a, b discord.Message) int { return cmp.Compare(a.ID, b.ID) })
	return msgs, err
}
