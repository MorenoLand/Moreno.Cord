package ui

import (
	"image"
	"image/color"
	"slices"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
)

type publishState struct {
	bumps          map[discord.MessageID]bool
	publishing     discord.MessageID
	followers      int
	followersKnown bool
}

func (a *App) publishable(m *message) bool {
	if m.Type != discord.DefaultMessage || m.gone || m.Flags&(discord.MessageIsCrosspost|flagEphemeral|1<<14) != 0 || a.client.Extra(m.ID).HasPoll {
		return false
	}
	ch, err := a.client.Cabinet.Channel(m.ChannelID)
	return err == nil && ch.Type == discord.GuildAnnouncement && a.client.Offline().HasPermissions(m.ChannelID, discord.PermissionSendMessages) && (a.mine(m) || a.manages(m))
}

func published(m *message) bool { return m.Flags&discord.CrosspostedMessage != 0 }

func (a *App) bump(m *message) {
	if a.prefs.NoPublish[m.ChannelID] || published(m) || !a.publishable(m) {
		return
	}
	if a.bumps == nil {
		a.bumps = map[discord.MessageID]bool{}
	}
	a.bumps[m.ID] = true
}

func (a *App) openPublish(m *message) {
	a.publishing, a.followers, a.followersKnown = m.ID, 0, false
	c, channel, id := a.client, m.ChannelID, m.ID
	go func() {
		count, _ := c.Followers(channel)
		a.post(func() {
			if a.publishing == id {
				a.followers, a.followersKnown = count, true
			}
		})
	}()
}

func (a *App) publishBar(gtx layout.Context, m *message) layout.Dimensions {
	share, hide, never := a.part("publish/share"+m.ID.String()), a.part("publish/hide"+m.ID.String()), a.part("publish/never"+m.ID.String())
	if share.Clicked(gtx) {
		delete(a.bumps, m.ID)
		a.openPublish(m)
		gtx.Execute(op.InvalidateCmd{})
	}
	if hide.Clicked(gtx) {
		delete(a.bumps, m.ID)
		gtx.Execute(op.InvalidateCmd{})
	}
	if never.Clicked(gtx) {
		if a.prefs.NoPublish == nil {
			a.prefs.NoPublish = map[discord.ChannelID]bool{}
		}
		a.prefs.NoPublish[m.ChannelID], a.bumps = true, nil
		a.prefs.save()
		gtx.Execute(op.InvalidateCmd{})
	}
	word := func(c *widget.Clickable, text string, tint color.NRGBA) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, tint, font.Normal, 1, text) })
		})
	}
	gap := func(width unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: width}.Layout) }
	return layout.Inset{Top: 8, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "AnnouncementsIcon", 16, mutedColor) }),
			gap(8),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, brightColor, font.Medium, 1, "Share with your followers!")
			}),
			gap(8), word(share, "Publish", linkColor), gap(8),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, hide, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "CircleXIcon", 16, mutedColor) })
			}),
			gap(24), word(never, "Don't show again", mutedColor),
		)
	})
}

func (a *App) publishView(gtx layout.Context) layout.Dimensions {
	if a.publishing == 0 {
		return layout.Dimensions{}
	}
	i := slices.IndexFunc(a.messages, func(m *message) bool { return m.ID == a.publishing })
	if i < 0 || published(a.messages[i]) {
		a.publishing = 0
		return layout.Dimensions{}
	}
	m, size := a.messages[i], gtx.Constraints.Max
	shade, box, closer, cancel, confirm := a.part("publish/shade"), a.part("publish/box"), a.part("publish/close"), a.part("publish/cancel"), a.part("publish/confirm")
	box.Clicked(gtx)
	if shade.Clicked(gtx) || closer.Clicked(gtx) || cancel.Clicked(gtx) {
		a.publishing = 0
		gtx.Execute(op.InvalidateCmd{})
	}
	if confirm.Clicked(gtx) && a.publishing != 0 {
		c, channel, id := a.client, m.ChannelID, m.ID
		a.publishing = 0
		delete(a.bumps, id)
		a.async(func() error { return c.Publish(channel, id) })
		gtx.Execute(op.InvalidateCmd{})
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dim := railColor
		dim.A = 200
		fill(gtx, dim, size, 0)
		return layout.Dimensions{Size: size}
	})
	target := "all servers"
	if a.followers == 1 {
		target = "**1 server**"
	} else if a.followers > 1 {
		target = "**" + strconv.Itoa(a.followers) + " servers**"
	}
	text := "Checking how many servers follow this channel…"
	if a.followersKnown {
		text = "This message will be sent to " + target + " following this channel. You can edit or delete this message later, and it will update correspondingly in each following server."
	}
	spans := markdown(a.client, discord.Message{Content: text}, "", nil)
	wide := func(c *widget.Clickable, text string, bg color.NRGBA) layout.FlexChild {
		return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 14, brightColor, font.Medium, 1, text)
						})
					})
				})
			})
		})
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Dp(440), size.X)
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, layout.Flexed(1, a.text(20, true, "Are you sure?")), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
							}))
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.flow(gtx, 15, 18, 0, spans, nil, nil) }),
						layout.Rigid(layout.Spacer{Height: 20}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, wide(cancel, "Cancel", inputColor), layout.Rigid(layout.Spacer{Width: 8}.Layout), wide(confirm, "Confirm", accentColor))
						}),
					)
				})
			})
		})
	})
}
