package ui

import (
	"image"
	"image/color"
	"slices"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type deletePrompt struct {
	doomed *message
	pinning bool
	shift  bool
}

func (a *App) trackShift(gtx layout.Context) {
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameShift, Optional: key.ModShift | key.ModShortcut | key.ModAlt}, key.Filter{Name: key.NameCtrl, Optional: key.ModShift | key.ModShortcut | key.ModAlt})
		if !ok {
			return
		}
		if e, ok := e.(key.Event); ok {
			if e.Name == key.NameCtrl {
				a.ctrl = e.State == key.Press
			} else {
				a.shift = e.State == key.Press
			}
			gtx.Execute(op.InvalidateCmd{})
		}
	}
}

func (a *App) canDelete(m *message) bool {
	if me, err := a.client.Cabinet.Me(); err == nil && a.client.Invoker(m.ID) == me.ID {
		return true
	}
	return a.mine(m) || m.GuildID.IsValid() && a.manages(m)
}

func (a *App) requestDelete(m *message) {
	if !a.shift {
		a.doomed = m
		return
	}
	a.deleteNow(m)
}

func (a *App) requestPin(m *message) {
	a.doomed, a.pinning = m, true
}

func (a *App) deleteNow(m *message) {
	c, channel, id := a.client, m.ChannelID, m.ID
	a.doomed = nil
	if a.pinning {
		a.pinning = false
		a.async(func() error { return c.PinMessage(channel, id, "") })
		return
	}
	a.async(func() error { return c.DeleteMessage(channel, id, "") })
}

func (a *App) deleteView(gtx layout.Context) layout.Dimensions {
	m := a.doomed
	if m == nil || !slices.Contains(a.messages, m) {
		a.doomed, a.pinning = nil, false
		return layout.Dimensions{}
	}
	pin := a.pinning
	size := gtx.Constraints.Max
	shade, box, closer, cancel, confirm := a.part("delete/shade"), a.part("delete/box"), a.part("delete/close"), a.part("delete/cancel"), a.part("delete/confirm")
	box.Clicked(gtx)
	if shade.Clicked(gtx) || closer.Clicked(gtx) || cancel.Clicked(gtx) {
		a.doomed, a.pinning = nil, false
		gtx.Execute(op.InvalidateCmd{})
	}
	if confirm.Clicked(gtx) {
		a.post(func() { a.deleteNow(m) })
		gtx.Execute(op.InvalidateCmd{})
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dim := railColor
		dim.A = 200
		fill(gtx, dim, size, 0)
		return layout.Dimensions{Size: size}
	})
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Dp(480), size.X)
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					wide := func(c *widget.Clickable, text string, danger bool, tint color.NRGBA) layout.FlexChild {
						return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
								bg := inputColor
								if danger {
									bg = tint
								}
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
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, layout.Flexed(1, a.text(20, true, map[bool]string{true: "Pin It. Pin It Good.", false: "Delete Message"}[pin])), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
							}))
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(a.text(15, false, map[bool]string{true: "Hey, just double checking that you want to pin this message to the current channel for posterity and greatness?", false: "Are you sure you want to delete this message?"}[pin])),
						layout.Rigid(layout.Spacer{Height: 16}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							gtx.Constraints.Max.Y = gtx.Dp(200)
							return background(gtx, chatColor, 8, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.Flex{}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.face(gtx, m.Author.ID, client.AvatarURL(m.Author), client.UserName(m.Author), 40, "")
										}),
										layout.Rigid(layout.Spacer{Width: 16}.Layout),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													gtx.Constraints.Min = image.Point{}
													return a.userName(gtx, m.Author.ID, a.client.AuthorName(m.GuildID, m.Author), 15, brightColor, true, true)
												}),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return a.flow(gtx, 15, 20, 5, m.spans, nil, nil)
												}),
											)
										}),
									)
								})
							})
						}),
						layout.Rigid(layout.Spacer{Height: 16}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if pin {
								return layout.Dimensions{}
							}
							return a.label(gtx, 14, rgb(0x23a55a), font.Bold, 1, "Protip:")
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if pin {
								return layout.Dimensions{}
							}
							return a.label(gtx, 13, mutedColor, font.Normal, 3, "You can hold down shift when clicking delete message to bypass this confirmation entirely.")
						}),
						layout.Rigid(layout.Spacer{Height: 20}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, wide(cancel, "Cancel", false, color.NRGBA{}), layout.Rigid(layout.Spacer{Width: 8}.Layout), wide(confirm, map[bool]string{true: "Oh yeah. Pin it", false: "Delete"}[pin], true, map[bool]color.NRGBA{true: accentColor, false: rgb(0xd22d39)}[pin]))
						}),
					)
				})
			})
		})
	})
}

func (a *App) manages(m *message) bool {
	return a.client.Offline().HasPermissions(m.ChannelID, discord.PermissionManageMessages)
}
