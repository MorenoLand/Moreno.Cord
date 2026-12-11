package ui

import (
	"image"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type newMessage struct {
	dmOpen   bool
	dmPicked []discord.UserID
	dmSearch widget.Editor
	dmList   widget.List
}

func (a *App) openNewMessage() {
	a.dmOpen, a.dmPicked, a.dmSearch.SingleLine, a.dmList.Axis = true, nil, true, layout.Vertical
	a.dmSearch.SetText("")
}

func (a *App) createMessage() {
	c, users := a.client, a.dmPicked
	a.dmOpen = false
	if len(users) == 0 {
		return
	}
	a.enter(func() (discordChannel, error) {
		if len(users) == 1 {
			return c.DirectMessage(users[0])
		}
		return c.NewGroup(users)
	})
}

func (a *App) newMessageView(gtx layout.Context) layout.Dimensions {
	if !a.dmOpen {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	closer, cancel, create, shade, box := a.part("newmessage/close"), a.part("newmessage/cancel"), a.part("newmessage/create"), a.part("newmessage/shade"), a.part("newmessage/box")
	box.Clicked(gtx)
	if closer.Clicked(gtx) || cancel.Clicked(gtx) || shade.Clicked(gtx) {
		a.dmOpen = false
		gtx.Execute(op.InvalidateCmd{})
	}
	if create.Clicked(gtx) {
		a.post(a.createMessage)
		gtx.Execute(op.InvalidateCmd{})
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dim := railColor
		dim.A = 200
		fill(gtx, dim, size, 0)
		return layout.Dimensions{Size: size}
	})
	query := strings.ToLower(a.dmSearch.Text())
	var friends []client.Friend
	for _, f := range a.client.Friends() {
		if f.Type == discord.FriendRelationship && strings.Contains(strings.ToLower(f.Name+" "+f.Username), query) {
			friends = append(friends, f)
		}
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(min(gtx.Dp(480), size.X), min(gtx.Dp(740), size.Y-gtx.Dp(48))))
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, layout.Flexed(1, a.text(20, true, "New Message")), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
							}))
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(a.text(15, false, "Group DMs can have up to 10 members.")),
						layout.Rigid(layout.Spacer{Height: 20}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.field(gtx, material.Editor(a.theme, &a.dmSearch, "Search"))
						}),
						layout.Rigid(layout.Spacer{Height: 6}.Layout),
						layout.Rigid(a.text(12, false, "Add friends or server members to group DMs.")),
						layout.Rigid(layout.Spacer{Height: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							list := material.List(a.theme, &a.dmList)
							list.AnchorStrategy = material.Overlay
							return list.Layout(gtx, len(friends), func(gtx layout.Context, i int) layout.Dimensions { return a.pickRow(gtx, friends[i]) })
						}),
						layout.Rigid(layout.Spacer{Height: 16}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							wide := func(c *widget.Clickable, text string, primary bool) layout.FlexChild {
								return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
										bg := inputColor
										if primary {
											bg = accentColor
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
							return layout.Flex{}.Layout(gtx, wide(cancel, "Cancel", false), layout.Rigid(layout.Spacer{Width: 8}.Layout), wide(create, "Create Message", true))
						}),
					)
				})
			})
		})
	})
}

func (a *App) pickRow(gtx layout.Context, f client.Friend) layout.Dimensions {
	click, on := a.part("newmessage/"+f.ID.String()), slices.Contains(a.dmPicked, f.ID)
	if click.Clicked(gtx) {
		if on {
			a.dmPicked = slices.DeleteFunc(a.dmPicked, func(id discord.UserID) bool { return id == f.ID })
		} else if len(a.dmPicked) < 9 {
			a.dmPicked = append(a.dmPicked, f.ID)
		}
		on = !on
		gtx.Execute(op.InvalidateCmd{})
	}
	return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.face(gtx, f.ID, f.Avatar, f.Name, 32, f.Status) }),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, f.Name, f.Username, brightColor) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.checkbox(gtx, on) }),
		)
	})
}

func (a *App) checkbox(gtx layout.Context, on bool) layout.Dimensions {
	side := image.Pt(gtx.Dp(20), gtx.Dp(20))
	edge := menuEdge
	if on {
		edge = accentColor
	}
	fill(gtx, edge, side, gtx.Dp(6))
	defer op.Offset(image.Pt(gtx.Dp(1), gtx.Dp(1))).Push(gtx.Ops).Pop()
	inner := sideColor
	if on {
		inner = accentColor
	}
	fill(gtx, inner, side.Sub(image.Pt(gtx.Dp(2), gtx.Dp(2))), gtx.Dp(5))
	if on {
		gtx.Constraints.Min = image.Point{}
		a.label(gtx, 12, brightColor, font.Bold, 1, " ✓")
	}
	return layout.Dimensions{Size: side}
}
