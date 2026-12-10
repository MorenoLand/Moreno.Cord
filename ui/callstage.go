package ui

import (
	"image"
	"image/color"
	"slices"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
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
	if ch == nil || ch.Type != discord.DirectMessage && ch.Type != discord.GroupDM {
		if ch == nil || a.call == nil || discord.ChannelID(a.call.Channel()) != ch.ID {
			return layout.Dimensions{}
		}
	}
	inside := a.call != nil && discord.ChannelID(a.call.Channel()) == ch.ID
	if !inside && !slices.ContainsFunc(ch.DMRecipients, func(u discord.User) bool { return a.voicing[u.ID] == ch.ID }) {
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
	video, answer := a.part("stage/video"), a.part("stage/answer")
	if wants := video.Clicked(gtx); answer.Clicked(gtx) || wants {
		id, name := ch.ID, a.channelName
		a.post(func() {
			a.joinCall(id, name, false)
			if wants {
				a.chatError = "Camera video is not supported yet; joined with voice."
			}
		})
	}
	var people []discord.User
	if inside {
		people = append(people, *me)
	}
	for _, u := range ch.DMRecipients {
		if ch.Type == discord.DirectMessage || a.voicing[u.ID] == ch.ID {
			people = append(people, u)
		}
	}
	var speaking []snowflake.ID
	if inside {
		speaking = a.call.Speaking()
	}
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(230))
	gtx.Constraints = layout.Exact(size)
	fill(gtx, color.NRGBA{A: 255}, size, 0)
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(200 * time.Millisecond)})
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle, Spacing: layout.SpaceSides}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
			var faces []layout.FlexChild
			for _, u := range people {
				faces = append(faces, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						edge := image.Pt(gtx.Dp(88), gtx.Dp(88))
						if slices.ContainsFunc(speaking, func(id snowflake.ID) bool { return discord.UserID(id) == u.ID }) {
							fill(gtx, statusColor(discord.OnlineStatus), edge, edge.X/2)
						} else if u.ID != me.ID && a.voicing[u.ID] != ch.ID {
							fill(gtx, color.NRGBA{R: 110, G: 110, B: 115, A: 255}, edge, edge.X/2)
						}
						offset := op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops)
						a.avatar(gtx, client.AvatarURL(u), a.client.Name(u), 80, 40)
						offset.Pop()
						if u.ID == me.ID && (a.muted || a.deafened) || u.ID != me.ID && a.voicing[u.ID] == ch.ID && a.hushed[u.ID] {
							defer op.Offset(image.Pt(gtx.Dp(58), gtx.Dp(58))).Push(gtx.Ops).Pop()
							fill(gtx, rgb(0xd22d39), image.Pt(gtx.Dp(28), gtx.Dp(28)), gtx.Dp(14))
							badge := op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops)
							glyph(gtx, "MicrophoneSlashIcon", 16, brightColor)
							badge.Pop()
						}
						return layout.Dimensions{Size: edge}
					})
				}))
			}
			return layout.Flex{}.Layout(gtx, faces...)
		}),
		layout.Rigid(layout.Spacer{Height: 20}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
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
			if !inside {
				green := rgb(0x3a9d5d)
				return layout.Flex{}.Layout(gtx, button(video, "VideoIcon", "Join Video Call", green), button(answer, "PhoneCallIcon", "Join Call", green))
			}
			mic := "MicrophoneIcon"
			if a.muted || a.deafened {
				mic = "MicrophoneSlashIcon"
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return framed(gtx, menuEdge, rgb(0x121214), func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, a.splitButton(&a.muteClick, mic, "stage/input", audioInput, a.muted || a.deafened))
						})
					})
				}),
				button(hang, "PhoneHangUpIcon", "Disconnect", rgb(0xd22d39)),
			)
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
