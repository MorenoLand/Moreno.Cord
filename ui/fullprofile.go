package ui

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type fullProfile struct {
	user         discord.UserID
	tab          int
	note, loaded string
	editor       widget.Editor
	left, right  widget.List
	shade, card  widget.Clickable
	close        widget.Clickable
}

func (a *App) openFullProfile(id discord.UserID) {
	a.profile = nil
	f := &a.full
	f.user, f.tab, f.note, f.loaded = id, 0, "", ""
	f.editor.SingleLine, f.editor.Submit = true, true
	f.editor.SetText("")
	delete(a.profiles, id)
	c, session := a.client, a.session
	go func() {
		note := c.Note(id)
		a.post(func() {
			if session == a.session && a.full.user == id {
				a.full.note = note
				a.full.editor.SetText(note)
			}
		})
	}()
}

func (a *App) fullProfileView(gtx layout.Context, screen image.Point) {
	f := &a.full
	if f.close.Clicked(gtx) || f.shade.Clicked(gtx) {
		a.post(func() { a.full.user = 0 })
	}
	f.shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 180}, screen, 0)
		return layout.Dimensions{Size: screen}
	})
	for {
		e, ok := f.editor.Update(gtx)
		if !ok {
			break
		}
		if send, ok := e.(widget.SubmitEvent); ok {
			c, id := a.client, f.user
			f.note = send.Text
			a.async(func() error { return c.SetNote(id, send.Text) })
		}
	}
	size := image.Pt(min(gtx.Dp(940), screen.X-gtx.Dp(64)), min(gtx.Dp(740), screen.Y-gtx.Dp(48)))
	defer op.Offset(screen.Sub(size).Div(2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(size)
	user := a.client.User(f.user)
	p := a.loadProfile(f.user)
	if p != nil {
		user = p.User
	}
	f.card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(12)).Push(gtx.Ops).Pop()
		fill(gtx, railColor, size, 0)
		layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					width := min(gtx.Dp(400), gtx.Constraints.Max.X/2)
					gtx.Constraints = layout.Exact(image.Pt(width, gtx.Constraints.Max.Y))
					return background(gtx, chatColor, 12, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.fullLeft(gtx, user, p) })
					})
				}),
				layout.Rigid(layout.Spacer{Width: 28}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.fullRight(gtx, p) }),
			)
		})
		defer op.Offset(image.Pt(size.X-gtx.Dp(48), gtx.Dp(12))).Push(gtx.Ops).Pop()
		local := gtx
		local.Constraints = layout.Constraints{}
		iconButton(local, &f.close, iconClose, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, activeColor, false)
		return layout.Dimensions{Size: size}
	})
}

func (a *App) fullLeft(gtx layout.Context, user discord.User, p *client.Profile) layout.Dimensions {
	f := &a.full
	name, id, c := a.client.Name(user), f.user, a.client
	var rows []layout.Widget
	add := func(top unit.Dp, w layout.Widget) {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions { return layout.Inset{Top: top}.Layout(gtx, w) })
	}
	text := func(top unit.Dp, size unit.Sp, c color.NRGBA, weight font.Weight, s string) {
		add(top, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, size, c, weight, 20, s) })
	}
	add(24, func(gtx layout.Context) layout.Dimensions {
		return a.face(gtx, id, client.AvatarURL(user), name, 120, c.Presence(id))
	})
	add(20, func(gtx layout.Context) layout.Dimensions {
		return a.userName(gtx, id, name, 24, brightColor, false, true)
	})
	text(4, 14, textColor, font.Normal, user.Username)
	if me, err := c.Cabinet.Me(); err == nil && me.ID != id {
		message, friend, more := a.part("full/message"), a.part("full/friend"), a.part("full/more")
		if message.Clicked(gtx) {
			a.post(func() { a.full.user = 0; a.direct(id) })
		}
		if more.Clicked(gtx) {
			a.menuMember, a.menuName, a.memberAt, a.menuRoles, a.menuInvite, a.menuCard, a.menuInfo = id, name, a.mouse, false, false, true, false
			gtx.Execute(op.InvalidateCmd{})
		}
		is := c.IsFriend(id)
		if friend.Clicked(gtx) {
			if is {
				a.post(func() {
					a.dialog("Remove "+name, []client.Component{{Type: 10, Content: "Are you sure you want to remove " + name + " from your friends?"}}, func(map[string]string) { a.async(func() error { return c.RemoveFriend(id) }) })
				})
			} else {
				a.async(func() error { return c.AddFriend(user.Username, "") })
			}
		}
		add(16, func(gtx layout.Context) layout.Dimensions {
			icon := "UserPlusIcon"
			if is {
				icon = "UserCheckIcon"
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.button(gtx, message, "Message") }),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.glyphButton(gtx, friend, icon, "Friend", false) }),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.glyphButton(gtx, more, "MoreHorizontalIcon", "More", false)
				}),
			)
		})
	}
	if p != nil && p.Details.Bio != "" {
		text(20, 14, textColor, font.Normal, p.Details.Bio)
	}
	text(20, 12, brightColor, font.Bold, "Member Since")
	text(8, 14, textColor, font.Normal, discord.Snowflake(id).Time().Format("Jan 2, 2006"))
	if p != nil && len(p.Connections) > 0 {
		text(20, 12, brightColor, font.Bold, "Connections")
		for _, link := range p.Connections {
			text(8, 14, textColor, font.Normal, link.Name+"  ·  "+link.Type)
		}
	}
	text(20, 12, brightColor, font.Bold, "Note (only visible to you)")
	add(8, func(gtx layout.Context) layout.Dimensions {
		editor := material.Editor(a.theme, &f.editor, "Click to add a note")
		editor.TextSize, editor.HintColor = 14, mutedColor
		return editor.Layout(gtx)
	})
	f.left.Axis = layout.Vertical
	list := material.List(a.theme, &f.left)
	list.AnchorStrategy = material.Overlay
	return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
}

func (a *App) fullRight(gtx layout.Context, p *client.Profile) layout.Dimensions {
	f := &a.full
	friends, guilds := 0, 0
	if p != nil {
		friends, guilds = p.Friends, len(p.Guilds)
	}
	names := []string{"Activity", plural(friends, "Mutual Friend"), plural(guilds, "Mutual Server")}
	var tabs []layout.FlexChild
	for i, name := range names {
		click := a.part("full/tab/" + strconv.Itoa(i))
		if click.Clicked(gtx) {
			f.tab, f.right.Position = i, layout.Position{}
			gtx.Execute(op.InvalidateCmd{})
		}
		tabs = append(tabs, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 28}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					shade := mutedColor
					if f.tab == i {
						shade = brightColor
					}
					record := op.Record(gtx.Ops)
					dims := layout.Inset{Bottom: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 16, shade, font.Medium, 1, name)
					})
					call := record.Stop()
					call.Add(gtx.Ops)
					if f.tab == i {
						defer op.Offset(image.Pt(0, dims.Size.Y-gtx.Dp(2))).Push(gtx.Ops).Pop()
						fill(gtx, brightColor, image.Pt(dims.Size.X, gtx.Dp(2)), 0)
					}
					return dims
				})
			})
		}))
	}
	var rows []layout.Widget
	switch {
	case f.tab == 0:
		if act, ok := a.client.Playing(f.user); ok {
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 13, textColor, font.Medium, 1, "Current activity")
			}, a.card2(func(gtx layout.Context) layout.Dimensions { return a.playingCard(gtx, act) }))
		}
	case f.tab == 1 && p != nil:
		for _, u := range p.Mutuals {
			click, name := a.part("full/friend/"+u.ID.String()), a.client.Name(u)
			if click.Clicked(gtx) {
				id := u.ID
				a.post(func() { a.openFullProfile(id) })
			}
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.face(gtx, u.ID, client.AvatarURL(u), name, 40, a.client.Presence(u.ID))
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, name, u.Username, brightColor) }),
					)
				})
			})
		}
	case f.tab == 2 && p != nil:
		for _, shared := range p.Guilds {
			g, err := a.client.Cabinet.Guild(shared.ID)
			if err != nil {
				continue
			}
			click := a.part("full/guild/" + g.ID.String())
			if click.Clicked(gtx) {
				id := g.ID
				a.post(func() { a.full.user = 0; a.selectGuild(id) })
			}
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
					icon := ""
					if g.Icon != "" {
						icon = g.IconURLWithType(discord.PNGImage) + "?size=80"
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, icon, g.Name, 40, 12) }),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 15, brightColor, font.Medium, 1, g.Name)
						}),
					)
				})
			})
		}
	}
	return layout.Inset{Top: 32}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, tabs...) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				line := image.Pt(gtx.Constraints.Max.X, max(gtx.Dp(1), 1))
				fill(gtx, dividerColor, line, 0)
				return layout.Dimensions{Size: line}
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				f.right.Axis = layout.Vertical
				list := material.List(a.theme, &f.right)
				list.AnchorStrategy = material.Overlay
				return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Top: 14}.Layout(gtx, rows[i])
				})
			}),
		)
	})
}
