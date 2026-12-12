package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type profileExtras struct {
	profileAt    image.Point
	profileInput widget.Editor
	profileList  widget.List
}

func (a *App) profileView(gtx layout.Context, size image.Point) {
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(300), 0), Max: image.Pt(gtx.Dp(300), size.Y-gtx.Dp(16))}
	record := op.Record(gtx.Ops)
	dims := a.card.Layout(local, func(gtx layout.Context) layout.Dimensions {
		return themed(gtx, a.profile.Details.Colors, gtx.Constraints.Max.X, a.profileCard)
	})
	call := record.Stop()
	x := a.profileAt.X - dims.Size.X - gtx.Dp(24)
	if x < gtx.Dp(8) {
		x = a.profileAt.X + gtx.Dp(24)
	}
	x = max(min(x, size.X-dims.Size.X-gtx.Dp(8)), 0)
	y := max(min(a.profileAt.Y-gtx.Dp(80), size.Y-dims.Size.Y-gtx.Dp(8)), 0)
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func (a *App) roleChip(gtx layout.Context, name string, color int) layout.Dimensions {
	dot := mutedColor
	if color != 0 {
		dot = rgb(uint32(color))
	}
	return layout.Inset{Right: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, activeColor, 6, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 3, Bottom: 3, Left: 7, Right: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						s := image.Pt(gtx.Dp(11), gtx.Dp(11))
						fill(gtx, dot, s, s.X/2)
						return layout.Dimensions{Size: s}
					}),
					layout.Rigid(layout.Spacer{Width: 5}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Medium, 1, name) }),
				)
			})
		})
	})
}

func (a *App) profileCard(gtx layout.Context) layout.Dimensions {
	p := a.profile
	a.profileInput.SingleLine, a.profileInput.Submit, a.profileList.Axis = true, true, layout.Vertical
	for {
		e, ok := a.profileInput.Update(gtx)
		if !ok {
			break
		}
		if send, ok := e.(widget.SubmitEvent); ok && send.Text != "" {
			c, user := a.client, p.User.ID
			a.profileInput.SetText("")
			a.async(func() error {
				channel, err := c.DirectMessage(user)
				if err != nil {
					return err
				}
				return c.Send(channel, send.Text, 0, nil)
			})
			a.post(func() { a.profile = nil; a.direct(user) })
		}
	}
	name := a.client.Name(p.User)
	if p.Member != nil && p.Member.Nick != "" {
		name = p.Member.Nick
	}
	username := p.User.Username
	if p.User.Bot && p.User.Discriminator != "0" {
		username += "#" + p.User.Discriminator
	}
	if p.Details.Pronouns != "" {
		username += "  ·  " + p.Details.Pronouns
	}
	act := a.client.Activity(a.guild, p.User.ID)
	var parts []layout.FlexChild
	add := func(w layout.Widget) { parts = append(parts, layout.Rigid(w)) }
	pad := func(w layout.Widget) {
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 16, Right: 16, Top: 6}.Layout(gtx, w)
		})
	}
	add(func(gtx layout.Context) layout.Dimensions {
		banner := image.Pt(gtx.Constraints.Max.X, gtx.Dp(105))
		tint := rgb(0x404249)
		if p.Details.Color != nil {
			tint = rgb(uint32(*p.Details.Color))
		}
		fill(gtx, tint, banner, 0)
		if url := client.BannerURL(p.User.ID, p.User.Banner); url != "" {
			if pic := a.images.get(url); pic.ready {
				a.cover(gtx, pic, banner)
			}
		}
		if me, err := a.client.Cabinet.Me(); err == nil && me.ID != p.User.ID {
			more, friend := a.part("card/more"), a.part("card/friend")
			id, c, who := p.User.ID, a.client, name
			is := c.IsFriend(id)
			if more.Clicked(gtx) {
				a.menuMember, a.menuName, a.memberAt, a.menuRoles, a.menuInvite, a.menuCard, a.menuInfo = id, who, a.mouse, false, false, true, false
				gtx.Execute(op.InvalidateCmd{})
			}
			if friend.Clicked(gtx) {
				if is {
					a.post(func() {
						a.dialog("Remove "+who, []client.Component{{Type: 10, Content: "Are you sure you want to remove " + who + " from your friends?"}}, func(map[string]string) { a.async(func() error { return c.RemoveFriend(id) }) })
					})
				} else {
					username := p.User.Username
					a.async(func() error { return c.AddFriend(username, "") })
				}
			}
			round := func(x int, click *widget.Clickable, icon string) {
				defer op.Offset(image.Pt(x, gtx.Dp(8))).Push(gtx.Ops).Pop()
				local := gtx
				local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(32), gtx.Dp(32))}
				clickable(local, click, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(32), gtx.Dp(32))
					fill(gtx, color.NRGBA{A: 150}, size, size.X/2)
					defer op.Offset(image.Pt(gtx.Dp(7), gtx.Dp(7))).Push(gtx.Ops).Pop()
					glyph(gtx, icon, 18, brightColor)
					return layout.Dimensions{Size: size}
				})
			}
			icon := "UserPlusIcon"
			if is {
				icon = "UserCheckIcon"
			}
			if !p.User.Bot {
				round(banner.X-gtx.Dp(80), friend, icon)
			}
			round(banner.X-gtx.Dp(40), more, "MoreHorizontalIcon")
			if a.guild.IsValid() && c.GuildPermissions(a.guild)&(discord.PermissionKickMembers|discord.PermissionBanMembers|discord.PermissionModerateMembers) != 0 {
				mod := a.part("card/mod")
				if mod.Clicked(gtx) {
					a.post(func() { a.profile = nil; a.moderate(id, who) })
				}
				x := banner.X - gtx.Dp(120)
				if p.User.Bot {
					x = banner.X - gtx.Dp(80)
				}
				round(x, mod, "ModerationIcon")
			}
		}
		offset := op.Offset(image.Pt(gtx.Dp(16), banner.Y-gtx.Dp(40))).Push(gtx.Ops)
		status := a.client.Status()
		if me, err := a.client.Cabinet.Me(); err != nil || me.ID != p.User.ID {
			status = a.client.StatusOf(a.guild, p.User.ID)
		}
		a.face(gtx, p.User.ID, client.AvatarURL(p.User), name, 80, status)
		offset.Pop()
		return layout.Dimensions{Size: image.Pt(banner.X, banner.Y+gtx.Dp(40))}
	})
	pad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.userName(gtx, p.User.ID, name, 20, brightColor, false, true)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.appBadge(gtx, p.User.Bot) }),
		)
	})
	look := a.client.Look(p.User.ID)
	pad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 14, textColor, font.Normal, 1, username)
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if look.Tag == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.guildTag(gtx, look.Guild, look.Badge, look.Tag) })
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if len(p.Badges) == 0 {
					return layout.Dimensions{}
				}
				var icons []layout.Widget
				shown, more := len(p.Badges), 0
				if !p.User.Bot && shown > 6 {
					shown, more = 6, shown-6
				}
				for _, b := range p.Badges[:shown] {
					icons = append(icons, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, client.BadgeURL(b.Icon), "", 18, 0) })
					})
				}
				if more > 0 {
					icons = append(icons, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 3, Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 13, textColor, font.Medium, 1, "+"+strconv.Itoa(more))
						})
					})
				}
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, len(icons)*gtx.Dp(20)+gtx.Dp(4)+gtx.Dp(14))
				return background(gtx, activeColor, 6, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(2).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return wrapWidgets(gtx, icons)
					})
				})
			}),
		)
	})
	var mutual []string
	if p.Friends > 0 {
		mutual = append(mutual, plural(p.Friends, "Mutual Friend"))
	}
	if len(p.Guilds) > 0 {
		mutual = append(mutual, plural(len(p.Guilds), "Mutual Server"))
	}
	if len(mutual) > 0 {
		line := strings.Join(mutual, "  •  ")
		pad(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					shown := p.Mutuals[:min(len(p.Mutuals), 3)]
					if len(shown) == 0 {
						return layout.Dimensions{}
					}
					for i, u := range shown {
						offset := op.Offset(image.Pt(i*gtx.Dp(11), 0)).Push(gtx.Ops)
						local := gtx
						local.Constraints.Min = image.Point{}
						a.avatar(local, client.AvatarURL(u), a.client.Name(u), 16, 8)
						offset.Pop()
					}
					return layout.Dimensions{Size: image.Pt((len(shown)-1)*gtx.Dp(11)+gtx.Dp(22), gtx.Dp(16))}
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Normal, 1, line) }),
			)
		})
	}
	if p.User.Bot {
		pad(func(gtx layout.Context) layout.Dimensions {
			click := a.part("addapp")
			if click.Clicked(gtx) {
				openURL("https://discord.com/oauth2/authorize?client_id=" + p.User.ID.String())
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(32))
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 14, brightColor, font.Medium, 1, "+  Add App")
					})
				})
			})
		})
	}
	if p.Details.Bio != "" {
		if p.Details.Bio != a.bioText {
			a.bioClicks = map[int]*widget.Clickable{}
			a.bioText, a.bioSpans = p.Details.Bio, markdown(a.client, discord.Message{Content: p.Details.Bio}, "", nil)
		}
		pad(func(gtx layout.Context) layout.Dimensions {
			return a.flow(gtx, 14, 18, 0, a.bioSpans, a.bioClicks, openURL)
		})
	}
	playing, isPlaying := a.client.Playing(p.User.ID)
	if isPlaying {
		pad(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.playingCard(gtx, playing) })
			})
		})
	}
	if act.Text != "" && !(isPlaying && act.Game) {
		pad(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					title := "Activity"
					if act.Game {
						title = "Playing"
					}
					return a.twoLines(gtx, title, act.Text, textColor)
				})
			})
		})
	}
	manage := a.guild.IsValid() && a.client.GuildPermissions(a.guild).Has(discord.PermissionManageRoles)
	if p.Member != nil && (len(p.Member.RoleIDs) > 0 || manage) {
		var chips []layout.Widget
		for _, id := range p.Member.RoleIDs {
			if r, err := a.client.Cabinet.Role(a.guild, id); err == nil {
				chips = append(chips, func(gtx layout.Context) layout.Dimensions { return a.roleChip(gtx, r.Name, int(r.Color)) })
			}
		}
		if manage {
			add, id, who := a.part("card/addrole"), p.User.ID, name
			if add.Clicked(gtx) {
				a.menuMember, a.menuName, a.memberAt, a.menuRoles, a.menuInvite, a.menuInfo, a.menuCard = id, who, a.mouse, true, false, false, true
				gtx.Execute(op.InvalidateCmd{})
			}
			chips = append(chips, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, add, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 3, Bottom: 3, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 12, textColor, font.Medium, 1, "+  Add role")
					})
				})
			})
		}
		pad(func(gtx layout.Context) layout.Dimensions { return wrapWidgets(gtx, chips) })
	}
	if me, err := a.client.Cabinet.Me(); err == nil && me.ID != p.User.ID {
		pad(func(gtx layout.Context) layout.Dimensions {
			emoji := a.part("card/emoji")
			if emoji.Clicked(gtx) {
				a.openReactor(&message{})
				a.pickInto = func(s string) { a.profileInput.Insert(s) }
				gtx.Execute(op.InvalidateCmd{})
			}
			return layout.Stack{Alignment: layout.E}.Layout(gtx,
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, &a.profileInput, "Message @"+name))
				}),
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 10, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, emoji, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ReactionIcon", 20, textColor) })
					})
				}),
			)
		})
	}
	add(layout.Spacer{Height: 14}.Layout)
	list := material.List(a.theme, &a.profileList)
	list.AnchorStrategy = material.Overlay
	return list.Layout(gtx, len(parts), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts[i])
	})
}

func wrapWidgets(gtx layout.Context, list []layout.Widget) layout.Dimensions {
	x, y, row := 0, 0, 0
	for _, w := range list {
		record := op.Record(gtx.Ops)
		local := gtx
		local.Constraints.Min = image.Point{}
		dims := w(local)
		call := record.Stop()
		if x > 0 && x+dims.Size.X > gtx.Constraints.Max.X {
			x, y, row = 0, y+row, 0
		}
		offset := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		offset.Pop()
		x, row = x+dims.Size.X, max(row, dims.Size.Y)
	}
	return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, y+row)}
}

func plural(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return strconv.Itoa(n) + " " + word
}
