package ui

import (
	"errors"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"

	"morenocord/client"
)

const (
	flagEphemeral = 1 << 6
	undeliverable = "Your message could not be delivered. Send a friend request first and start the conversation once they've accepted.\n\nHere is the full list of reasons why your message could not be delivered: https://support.discord.com/hc/en-us/articles/360060145013"
)

func (a *App) limited(err error) bool {
	var failure *httputil.HTTPError
	if !errors.As(err, &failure) || failure.Status < 400 || failure.Status >= 500 || failure.Code < 340000 || failure.Code > 349999 {
		return false
	}
	a.dialog("Your account has limited access", []client.Component{{Type: 10, Content: "Discord has limited your access to some features. Please check for system messages from Discord with more information."}}, func(map[string]string) {})
	a.submitText = "Okay"
	return true
}

func refused(err error) bool {
	var failure *httputil.HTTPError
	return errors.As(err, &failure) && (failure.Code == 50007 || failure.Code == 50278)
}

func (a *App) clyde(channel discord.ChannelID, content string) {
	me, err := a.client.Cabinet.Me()
	if err != nil {
		return
	}
	now := time.Now()
	failed := a.wrap(discord.Message{ID: discord.MessageID(discord.NewSnowflake(now)), ChannelID: channel, Author: *me, Content: content, Timestamp: discord.NewTimestamp(now)})
	for i := range failed.spans {
		failed.spans[i].color = alertColor
	}
	reply := a.wrap(discord.Message{ID: discord.MessageID(discord.NewSnowflake(now.Add(time.Millisecond))), ChannelID: channel, Author: discord.User{ID: 1, Username: "Clyde", Bot: true}, Content: undeliverable, Flags: flagEphemeral, Timestamp: discord.NewTimestamp(now)})
	a.messages = append(a.messages, failed, reply)
}

func (a *App) onlyYou(gtx layout.Context, m *message) layout.Dimensions {
	dismiss := a.part("dismiss/" + m.ID.String())
	if dismiss.Clicked(gtx) {
		id, channel := m.ID, m.ChannelID
		a.post(func() { a.deleted(id, channel) })
		gtx.Execute(op.InvalidateCmd{})
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "EyeIcon", 14, mutedColor) }),
		layout.Rigid(layout.Spacer{Width: 4}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Normal, 1, "Only you can see this \u2022 ")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, dismiss, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, linkColor, font.Normal, 1, "Dismiss message")
			})
		}),
	)
}
