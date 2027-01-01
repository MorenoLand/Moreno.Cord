package ui

import (
	"image"
	"maps"
	"strconv"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
)

const reactorDelay = 150 * time.Millisecond

type reactorKey struct {
	message discord.MessageID
	emoji   discord.APIEmoji
}

type reactorList struct {
	users  []discord.User
	failed bool
}

type reactorTips struct {
	reactors  map[reactorKey]*reactorList
	reactChip *widget.Clickable
	reactAt   time.Time
}

func (a *App) forgetReactors(id discord.MessageID) {
	maps.DeleteFunc(a.reactors, func(k reactorKey, _ *reactorList) bool { return k.message == id })
}

func (a *App) reactorUsers(m *message, r discord.Reaction) []discord.User {
	key := reactorKey{m.ID, r.Emoji.APIString()}
	if list := a.reactors[key]; list != nil {
		return list.users
	}
	if a.reactors == nil {
		a.reactors = map[reactorKey]*reactorList{}
	}
	list := new(reactorList)
	a.reactors[key] = list
	c, channel := a.client, m.ChannelID
	go func() {
		users, err := c.ReactionUsers(channel, key.message, r)
		a.post(func() { list.users, list.failed = users, err != nil })
	}()
	return nil
}

func reactorText(names []string, count int, emoji string) string {
	who, others := strings.Join(names, ", "), count-len(names)
	switch {
	case others == 1:
		who += " and 1 other"
	case others > 1:
		who += " and " + strconv.Itoa(others) + " others"
	case len(names) > 1:
		who = strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
	return who + " reacted with " + emoji
}

func (a *App) reactorTip(gtx layout.Context, m *message, r discord.Reaction, chip *widget.Clickable, size image.Point) {
	if !chip.Hovered() {
		if a.reactChip == chip {
			a.reactChip = nil
		}
		return
	}
	if a.reactChip != chip {
		a.reactChip, a.reactAt = chip, gtx.Now.Add(reactorDelay)
		key := reactorKey{m.ID, r.Emoji.APIString()}
		if list := a.reactors[key]; list != nil && list.failed {
			delete(a.reactors, key)
		}
	}
	if gtx.Now.Before(a.reactAt) {
		gtx.Execute(op.InvalidateCmd{At: a.reactAt})
		return
	}
	users := a.reactorUsers(m, r)
	if len(users) == 0 {
		return
	}
	names := make([]string, len(users))
	for i, u := range users {
		names[i] = a.client.AuthorName(m.GuildID, u)
	}
	picture, name := twemoji(r.Emoji.Name), unicodeName(r.Emoji.Name)
	if r.Emoji.ID.IsValid() {
		picture, name = emojiURL(r.Emoji), r.Emoji.Name
	}
	text := reactorText(names, r.Count, ":"+name+":")
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(300), gtx.Dp(200))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 10, Right: 12, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, picture, "", 40, 0) }),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Medium, 6, text) }),
			)
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(a.tipPlace(gtx, dims.Size, size, true)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}
