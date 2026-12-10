package ui

import (
	"image"
	"image/color"
	"slices"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/disgoorg/snowflake/v2"

	"morenocord/client"
)

func (a *App) trackVoice(user discord.UserID, channel discord.ChannelID) {
	if a.voicing == nil {
		a.voicing = map[discord.UserID]discord.ChannelID{}
	}
	a.voicing[user] = channel
}

func (a *App) callStage(gtx layout.Context, ch *discord.Channel) layout.Dimensions {
	if a.call == nil || ch == nil || discord.ChannelID(a.call.Channel()) != ch.ID {
		return layout.Dimensions{}
	}
	me, err := a.client.Cabinet.Me()
	if err != nil {
		return layout.Dimensions{}
	}
	hang := a.part("stage/hang")
	if hang.Clicked(gtx) {
		a.leaveCall()
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	people := []discord.User{*me}
	for _, u := range ch.DMRecipients {
		if ch.Type == discord.DirectMessage || a.voicing[u.ID] == ch.ID {
			people = append(people, u)
		}
	}
	speaking := a.call.Speaking()
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(230))
	gtx.Constraints = layout.Exact(size)
	fill(gtx, color.NRGBA{A: 255}, size, 0)
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(200 * time.Millisecond)})
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle, Spacing: layout.SpaceSides}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			var faces []layout.FlexChild
			for _, u := range people {
				faces = append(faces, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						edge := image.Pt(gtx.Dp(88), gtx.Dp(88))
						if slices.ContainsFunc(speaking, func(id snowflake.ID) bool { return discord.UserID(id) == u.ID }) {
							fill(gtx, statusColor(discord.OnlineStatus), edge, edge.X/2)
						}
						offset := op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops)
						defer offset.Pop()
						if u.ID != me.ID && a.voicing[u.ID] != ch.ID {
							defer clip.Rect{Max: edge}.Push(gtx.Ops).Pop()
							local := gtx
							local.Constraints = layout.Exact(image.Pt(gtx.Dp(80), gtx.Dp(80)))
							a.avatar(local, client.AvatarURL(u), a.client.Name(u), 80, 40)
							fill(gtx, color.NRGBA{A: 140}, local.Constraints.Max, local.Constraints.Max.X/2)
						} else {
							a.avatar(gtx, client.AvatarURL(u), a.client.Name(u), 80, 40)
						}
						return layout.Dimensions{Size: edge}
					})
				}))
			}
			return layout.Flex{}.Layout(gtx, faces...)
		}),
		layout.Rigid(layout.Spacer{Height: 20}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			button := func(c *widget.Clickable, name, text string, bg color.NRGBA) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 6, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Dp(60), gtx.Dp(48))
						dims := clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
							fill(gtx, bg, size, gtx.Dp(10))
							defer op.Offset(image.Pt(gtx.Dp(18), gtx.Dp(12))).Push(gtx.Ops).Pop()
							glyph(gtx, name, 24, brightColor)
							return layout.Dimensions{Size: size}
						})
						a.tip(gtx, c, size, text, true)
						return dims
					})
				})
			}
			mic, text, bg := "VoiceNormalIcon", "Mute", sideColor
			if a.muted || a.deafened {
				mic, text, bg = "VoiceXIcon", "Unmute", color.NRGBA{R: 90, G: 30, B: 34, A: 255}
			}
			if a.call.NoMic {
				text = "No microphone found"
			}
			return layout.Flex{}.Layout(gtx, button(&a.muteClick, mic, text, bg), button(hang, "PhoneHangUpIcon", "Disconnect", rgb(0xd22d39)))
		}),
	)
}

func (a *App) callMessage(gtx layout.Context, m *message) layout.Dimensions {
	text := " started a call."
	if lasted := a.client.Extra(m.ID).Lasted; lasted != "" {
		text = " started a call that lasted " + lasted + "."
	}
	return a.systemRow(gtx, m, "PhoneIcon", text)
}
