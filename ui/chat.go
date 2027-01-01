package ui

import (
	"gioui.org/op/paint"
	"image"
	"image/color"
	"maps"
	"slices"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type discordChannel = discord.ChannelID
type discordMessage = discord.MessageID

type chat struct {
	channel                 discord.ChannelID
	lastRead, firstNew      discord.MessageID
	newCount                int
	mentionAt               int
	emojiTags               map[string]string
	barOwner                discord.MessageID
	mentioned               map[string]discord.UserID
	boostsFor               discord.ChannelID
	boostsGuild             discord.GuildID
	boostList               widget.List
	boostSide               widget.List
	boosts                  []client.Boost
	perks                   []client.Perk
	messages                []*message
	list                    widget.List
	composer                widget.Editor
	drafts                  map[discord.ChannelID]string
	typing                  map[discord.UserID]time.Time
	fetching, complete      bool
	canSend, focus          bool
	forumID, split          discord.ChannelID
	allTags, sortOpen       bool
	profiles                map[discord.UserID]*client.Profile
	sideList                widget.List
	pickInto                func(string)
	hushed                  map[discord.UserID]bool
	textMenu                byte
	keepPicking             bool
	quiet                   bool
	hovered                 *widget.Clickable
	measuring               bool
	needed                  int
	sentTyping              time.Time
	chatError               string
	loggedError             string
	reply                   *message
	editing, threading      discord.MessageID
	deleting                discord.MessageID
	composing               bool
	files                   []client.File
	attachClick, emojiClick widget.Clickable
	composerMenu            bool
	cancelClick             widget.Clickable
	membersClick            widget.Clickable
	inviting                discord.ChannelID
	channelName             string
	userApps                []client.Command
	roleTags                map[string]*string
	emojiClicks             []widget.Clickable
	emojiList               widget.List
	forum                   bool
	posts                   []client.Post
	postClicks              map[discord.ChannelID]*widget.Clickable
	postList                widget.List
	postTitle, postBody     widget.Editor
	postClick               widget.Clickable
	tags                    []client.Tag
	tagFilters              map[discord.TagID]bool
	composingPost, byCreate bool
	matchAll, gallery       bool
	noSplit                 bool
	postNew, postSort       widget.Clickable
}

func (a *App) initChat() {
	a.list.Axis, a.list.ScrollToEnd = layout.Vertical, true
	a.emojiList.Axis, a.postList.Axis = layout.Vertical, layout.Vertical
	a.composer.Submit, a.postTitle.SingleLine = true, true
	a.drafts, a.typing = map[discord.ChannelID]string{}, map[discord.UserID]time.Time{}
	a.postClicks = map[discord.ChannelID]*widget.Clickable{}
}

func (a *App) openChannel(id discord.ChannelID) {
	a.cancelCompose()
	a.clearPick()
	a.profile = nil
	if mobile() && id.IsValid() {
		a.drawer = false
	}
	if a.channel.IsValid() {
		a.drafts[a.channel] = a.composer.Text()
	}
	closeFiles(a.files)
	a.channel, a.messages, a.fetching, a.complete, a.canSend, a.chatError = id, nil, false, false, false, ""
	parent := discord.ChannelID(0)
	if id.IsValid() {
		parent = a.client.ForumOf(id)
	}
	if a.noSplit {
		parent, a.noSplit = 0, false
	}
	keep := parent.IsValid() && (parent == a.split || a.forum && parent == a.forumID)
	posts, tags, tagFilters, position := a.posts, a.tags, maps.Clone(a.tagFilters), a.postList.Position
	a.split, a.forumID = parent, 0
	a.tags, a.tagFilters, a.composingPost = nil, nil, false
	a.lastRead, a.firstNew, a.newCount, a.boostsGuild, a.recentGuild = 0, 0, 0, 0, 0
	if id.IsValid() {
		if rs := a.client.ReadState.ReadState(id); rs != nil {
			a.lastRead = rs.LastMessageID
		}
	}
	a.files, a.posts, a.forum, a.deleting, a.composing, a.message, a.reactor = nil, nil, false, 0, false, nil, nil
	a.userApps, a.reactors, a.bumps = nil, nil, nil
	a.list.Position, a.postList.Position = layout.Position{}, layout.Position{}
	a.seeking, a.detached = 0, false
	if keep {
		a.posts, a.tags, a.tagFilters, a.postList.Position = posts, tags, tagFilters, position
	}
	clear(a.typing)
	a.composer.SetText(a.drafts[id])
	a.resetPanel()
	if !id.IsValid() {
		return
	}
	a.loadUserApps(id)
	if c, guild := a.client, a.guild; !a.client.IsForum(id) {
		go c.Commands(id, guild)
	}
	if ch, err := a.client.Cabinet.Channel(id); err == nil && (ch.Type == discord.GuildPublicThread || ch.Type == discord.GuildPrivateThread || ch.Type == discord.GuildAnnouncementThread) {
		c, guild := a.client, ch.GuildID
		a.async(func() error { return c.WatchThread(guild, id) })
	}
	a.last[a.guild], a.focus = id, true
	if a.guild.IsValid() && id.IsValid() && a.prefs.Last[a.guild] != id {
		if a.prefs.Last == nil {
			a.prefs.Last = map[discord.GuildID]discord.ChannelID{}
		}
		a.prefs.Last[a.guild] = id
		a.prefs.save()
	}
	if a.prefs.Visits == nil {
		a.prefs.Visits = map[discord.ChannelID]int{}
	}
	a.prefs.Visits[id]++
	a.prefs.save()
	a.loadMembers()
	if a.forum = a.client.IsForum(id); a.forum {
		a.forumID = id
		a.loadPosts()
	} else {
		a.forumID = parent
		if parent.IsValid() && !keep {
			a.loadPosts()
		}
		a.fetch(0)
	}
}

func (a *App) fetch(before discord.MessageID) {
	a.fetching = true
	c, id, session := a.client, a.channel, a.session
	go func() {
		msgs, err := c.History(id, before)
		canSend := c.CanSend(id)
		a.post(func() {
			if session != a.session || id != a.channel {
				return
			}
			a.fetching, a.canSend = false, canSend
			if err != nil {
				a.chatError, a.complete = err.Error(), true
				return
			}
			older := make([]*message, 0, len(msgs))
			for _, m := range msgs {
				if a.index(m.ID) < 0 {
					older = append(older, a.wrap(m))
				}
			}
			a.complete = len(msgs) < 50
			a.messages = append(older, a.messages...)
			if before != 0 {
				a.list.Position.First += len(older)
			} else if len(a.messages) > 0 {
				a.countUnread()
				a.markRead()
			}
		})
	}()
}

func (a *App) markRead() {
	c, id, last := a.client, a.channel, a.messages[len(a.messages)-1].ID
	go c.ReadState.MarkRead(id, last)
}

func (a *App) index(id discord.MessageID) int {
	return slices.IndexFunc(a.messages, func(m *message) bool { return m.ID == id })
}

func (a *App) received(m discord.Message) {
	if m.ChannelID != a.channel || a.forum || a.detached || a.index(m.ID) >= 0 {
		return
	}
	delete(a.typing, m.Author.ID)
	a.messages = append(a.messages, a.wrap(m))
	a.bump(a.messages[len(a.messages)-1])
	if a.focused {
		a.markRead()
	}
}

func (a *App) updated(id discord.MessageID, channel discord.ChannelID) {
	if channel != a.channel || a.index(id) < 0 {
		return
	}
	c, session := a.client, a.session
	a.async(func() error {
		m, err := c.Message(channel, id)
		a.post(func() {
			if i := a.index(id); err == nil && session == a.session && channel == a.channel && i >= 0 {
				next := a.wrap(*m)
				next.actions, next.chips, next.revealed = a.messages[i].actions, a.messages[i].chips, a.messages[i].revealed
				if len(next.revealed) > 0 {
					next.spans = markdown(c, next.Message, "", next.revealed)
				}
				next.gone = a.messages[i].gone
				if a.logged(next) && !a.option("log.noedits") {
					a.keepEdit(a.messages[i], next)
				}
				a.messages[i] = next
			}
		})
		return err
	})
}

func (a *App) deleted(id discord.MessageID, channel discord.ChannelID) {
	if i := a.index(id); channel == a.channel && i >= 0 {
		if a.logged(a.messages[i]) && !a.option("log.nodeletes") && a.messages[i].Flags&flagEphemeral == 0 {
			a.keepDeleted(a.messages[i])
			return
		}
		a.messages = slices.Delete(a.messages, i, i+1)
	}
}

func (a *App) mainView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	fill(gtx, chatColor, size, 0)
	fill(gtx, dividerColor, image.Pt(size.X, 1), 0)
	fill(gtx, dividerColor, image.Pt(1, size.Y), 0)
	gtx.Constraints = layout.Exact(size)
	if a.membersShown() {
		return a.recentView(gtx)
	}
	if a.boostsShown() {
		return a.boostsView(gtx)
	}
	if !a.channel.IsValid() {
		if a.discoverOpen {
			return a.discoverView(gtx)
		}
		if a.favoritesOpen {
			return a.favoriteEmpty(gtx)
		}
		if a.guild.IsValid() {
			return layout.Dimensions{Size: size}
		}
		return a.friendsView(gtx)
	}
	ch, err := a.client.Cabinet.Channel(a.channel)
	if err != nil {
		ch = nil
	}
	a.channelName = ""
	prefix := "#"
	if ch != nil {
		a.channelName = ch.Name
		if ch.Type == discord.DirectMessage || ch.Type == discord.GroupDM {
			prefix = "@"
			if a.channelName == "" {
				names := make([]string, len(ch.DMRecipients))
				for i, u := range ch.DMRecipients {
					names[i] = a.client.Name(u)
				}
				a.channelName = strings.Join(names, ", ")
			}
		}
	}
	hint := "Message " + prefix + strings.Map(func(r rune) rune {
		if r >= 0x1F000 || r >= 0x2600 && r < 0x2800 || r == 0xFE0F {
			return -1
		}
		return r
	}, a.channelName)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if a.split.IsValid() {
				if forum, err := a.client.Cabinet.Channel(a.split); err == nil {
					return a.chatHeader(gtx, forum.Name, forum)
				}
			}
			return a.chatHeader(gtx, a.channelName, ch)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.callStage(gtx, ch) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			if a.split.IsValid() {
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(1, a.forumView),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.threadSide(gtx, "Send a message in \""+a.channelName+"\"")
					}),
				)
			}
			if a.forum {
				return a.forumView(gtx)
			}
			return layout.Flex{}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if a.forum {
						return a.forumView(gtx)
					}
					return a.timeline(gtx, hint)
				}),
				layout.Rigid(a.panelView),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.dmProfile(gtx, ch) }),
			)
		}),
	)
}

func (a *App) timeline(gtx layout.Context, hint string) layout.Dimensions {
	if !a.fetching && !a.complete && len(a.messages) > 0 && a.list.Position.First == 0 {
		a.fetch(a.messages[0].ID)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.unreadBar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			a.pickEvents(gtx)
			a.pickScroll(gtx, gtx.Constraints.Max.Y)
			area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
			event.Op(gtx.Ops, &a.pickAt)
			material.List(a.theme, &a.list).Layout(gtx, len(a.messages), a.messageRow)
			area.Pop()
			a.pickFollow(gtx)
			a.olderBar(gtx)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Rigid(a.uploadRows),
		layout.Rigid(a.statusLine),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.composerView(gtx, hint) }),
		layout.Rigid(layout.Spacer{Height: 16}.Layout),
	)
}

func (a *App) statusLine(gtx layout.Context) layout.Dimensions {
	var names []string
	var next time.Time
	for id, until := range a.typing {
		if gtx.Now.After(until) {
			delete(a.typing, id)
			continue
		}
		if next.IsZero() || until.Before(next) {
			next = until
		}
		name := "Someone"
		if m, err := a.client.Cabinet.Member(a.guild, id); err == nil {
			name = a.client.AuthorName(a.guild, m.User)
		} else if u := a.client.User(id); u.Username != u.ID.String() {
			name = a.client.Name(u)
		}
		names = append(names, name)
	}
	slices.Sort(names)
	if !next.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
	var words []layout.FlexChild
	word := func(c color.NRGBA, weight font.Weight, text string) {
		words = append(words, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return a.label(gtx, 12, c, weight, 1, text)
		}))
	}
	switch {
	case strings.HasPrefix(a.chatError, "Invite link copied"):
		word(textColor, font.Normal, a.chatError)
	case len(names) > 3:
		word(textColor, font.Normal, "Several people are typing…")
	default:
		for i, name := range names {
			if i > 0 && i == len(names)-1 {
				word(textColor, font.Normal, " and ")
			} else if i > 0 {
				word(textColor, font.Normal, ", ")
			}
			word(textColor, font.Bold, name)
		}
		if len(names) == 1 {
			word(textColor, font.Normal, " is typing…")
		} else if len(names) > 1 {
			word(textColor, font.Normal, " are typing…")
		}
	}
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(24))
	if len(names) > 0 && a.chatError == "" {
		a.typingDots(gtx, image.Pt(gtx.Dp(24), size.Y/2))
	}
	defer op.Offset(image.Pt(gtx.Dp(72), gtx.Dp(4))).Push(gtx.Ops).Pop()
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(max(size.X-gtx.Dp(88), 0), size.Y)}
	layout.Flex{}.Layout(local, words...)
	return layout.Dimensions{Size: size}
}

func (a *App) typingDots(gtx layout.Context, left image.Point) {
	cycle := float32(gtx.Now.UnixMilli()%1200) / 600
	for i := range 3 {
		at := cycle + 2 - 0.25*float32(i)
		for at >= 2 {
			at -= 2
		}
		if at > 1 {
			at = 2 - at
		}
		grow := min(max((at-0.4)/0.4, 0), 1)
		radius := gtx.Metric.PxPerDp * 3.5 * (0.8 + 0.2*grow)
		x := float32(left.X) + gtx.Metric.PxPerDp*(3.5+8.75*float32(i))
		shade := textColor
		shade.A = uint8(255 * (0.3 + 0.7*grow))
		dot := clip.Ellipse{Min: image.Pt(int(x-radius+0.5), left.Y-int(radius+0.5)), Max: image.Pt(int(x+radius+0.5), left.Y+int(radius+0.5))}.Push(gtx.Ops)
		paint.ColorOp{Color: shade}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		dot.Pop()
	}
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(33 * time.Millisecond)})
}
