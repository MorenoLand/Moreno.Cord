package ui

import (
	"golang.org/x/exp/shiny/materialdesign/icons"
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
	"morenocord/voice"
)

var statusNames = []string{"Online", "Idle", "Do Not Disturb", "Invisible"}

const (
	pageAccount = iota
	pageProfile
	pagePrivacy
	pageMessaging
	pageApps
	pageDevices
	pageConnections
	pageVoice
	pageNotifications
	pageAppearance
	pageAccessibility
	pageChat
	pageActivity
	pageWindows
	pageAdvanced
	pageVencord
)

var (
	pageNames = []string{"My Account", "Profile", "Data & Privacy", "Messaging Permissions", "Authorized Apps", "Devices", "Connections", "Voice & Video", "Notifications", "Appearance", "Accessibility", "Chat", "Activity Privacy", "Windows Settings", "Advanced", "Vencord"}
	pageWords = []string{"username email user id password", "display name pronouns about me status", "data usage personalize sponsored profile visibility", "spam dm friend requests blocked age restricted", "oauth applications deauthorize", "sessions logged in", "linked accounts", "microphone speaker input output device", "sound desktop", "zoom scaling", "gif animation motion", "embeds link previews reactions attachments", "activity share streaming join servers", "startup boot tray close", "developer mode id", "plugins typing reply deleted links emoji usernames"}
)

type overlay struct {
	settingsSearch                             widget.Editor
	revealEmail                                bool
	bioText                                    string
	bioSpans                                   []span
	bioClicks                                  map[int]*widget.Clickable
	settings, popout, inbox, statusOpen        bool
	page, inboxTab                             int
	statusClicks                               [4]widget.Clickable
	logoutClick, shade, card, closeSet         widget.Clickable
	editClick, statusClick, copyClick          widget.Clickable
	saveClick, silentClick, markClick          widget.Clickable
	trayClick                                  widget.Clickable
	pageClicks                                 [16]widget.Clickable
	inboxTabs                                  [2]widget.Clickable
	inboxClicks                                map[discord.ChannelID]*widget.Clickable
	deviceClicks                               map[string]*widget.Clickable
	popList, pageList, inboxList               widget.List
	nameEdit, pronounEdit, bioEdit, statusEdit widget.Editor
	account                                    client.Account
	inputs, outputs                            []string
	unread                                     []client.Channel
	mentions                                   []*message
	note                                       string
	profile                                    *client.Profile
	profileMessage                             widget.Clickable
	linked                                     []client.Linked
	linkedPage                                 int
	consents, emails                           map[string]bool
	navList                                    widget.List
}

func (a *App) initOverlay() {
	a.popList.Axis, a.pageList.Axis, a.inboxList.Axis = layout.Vertical, layout.Vertical, layout.Vertical
	a.nameEdit.SingleLine, a.pronounEdit.SingleLine, a.statusEdit.SingleLine = true, true, true
	a.inboxClicks, a.deviceClicks = map[discord.ChannelID]*widget.Clickable{}, map[string]*widget.Clickable{}
}

func (a *App) overlayOpen() bool { return a.settings || a.popout || a.inbox || a.profile != nil }

func (a *App) closeOverlay() {
	a.settings, a.popout, a.inbox, a.statusOpen, a.profile = false, false, false, false, nil
}

func (a *App) loadAccount() {
	c, session := a.client, a.session
	a.async(func() error {
		account, err := c.Account()
		a.post(func() {
			if err == nil && session == a.session {
				a.account = account
				a.nameEdit.SetText(account.User.Name)
				a.pronounEdit.SetText(account.Details.Pronouns)
				a.bioEdit.SetText(account.Details.Bio)
				a.statusEdit.SetText(account.Custom)
			}
		})
		return err
	})
}

func (a *App) openSettings(page int) {
	a.closeOverlay()
	a.settings, a.page, a.note = true, page, ""
	a.loadAccount()
	a.loadLinked(page)
	a.loadSynced()
	go func() {
		inputs, outputs := voice.Devices()
		a.post(func() { a.inputs, a.outputs = inputs, outputs })
	}()
}

func (a *App) openInbox() {
	open := !a.inbox
	a.closeOverlay()
	if a.inbox = open; !open {
		return
	}
	c, session := a.client, a.session
	a.unread, a.mentions = c.Unread(), nil
	a.async(func() error {
		msgs, err := c.Mentions()
		a.post(func() {
			if session == a.session {
				a.mentions = make([]*message, len(msgs))
				for i, m := range msgs {
					a.mentions[i] = a.wrap(m)
				}
			}
		})
		return err
	})
}

func (a *App) showProfile(user discord.UserID) {
	c, guild, session := a.client, a.guild, a.session
	a.profileAt = a.mouse
	a.async(func() error {
		p, err := c.Profile(user, guild)
		a.post(func() {
			if err == nil && session == a.session {
				a.profile = &p
			}
		})
		return err
	})
}

func (a *App) setStatus(next discord.Status) {
	c := a.client
	a.async(func() error {
		err := c.SetStatus(next, nil)
		if err == nil {
			if me, err := c.Cabinet.Me(); err == nil {
				c.PresenceStore.PresenceSet(0, &discord.Presence{User: *me, Status: next}, true)
			}
		}
		a.post(func() {})
		return err
	})
}

func (a *App) overlayView(gtx layout.Context) layout.Dimensions {
	if !a.overlayOpen() {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	if a.settings {
		gtx.Constraints = layout.Exact(size)
		a.settingsSearch.SingleLine = true
		return a.settingsPage(gtx)
	}
	if a.shade.Clicked(gtx) {
		a.closeOverlay()
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{Size: size}
	}
	var pass pointer.PassStack
	through := a.profile != nil && !a.popout && !a.inbox
	if through {
		pass = pointer.PassOp{}.Push(gtx.Ops)
	}
	a.shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: size}
	})
	if through {
		pass.Pop()
	}
	gtx.Constraints = layout.Exact(size)
	switch {
	case a.popout:
		local := gtx
		local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(300), size.Y-gtx.Dp(90))}
		record := op.Record(gtx.Ops)
		dims := a.popoutView(local)
		call := record.Stop()
		offset := op.Offset(image.Pt(gtx.Dp(8), size.Y-dims.Size.Y-gtx.Dp(68))).Push(gtx.Ops)
		call.Add(gtx.Ops)
		offset.Pop()
	case a.inbox:
		width := min(gtx.Dp(480), size.X)
		defer op.Offset(image.Pt(size.X-width-gtx.Dp(12), gtx.Dp(6))).Push(gtx.Ops).Pop()
		local := gtx
		local.Constraints = layout.Exact(image.Pt(width, size.Y*2/3))
		a.card.Layout(local, a.inboxView)
	case a.profile != nil:
		a.profileView(gtx, size)
	}
	return layout.Dimensions{Size: size}
}

func (a *App) menuRow(gtx layout.Context, c *widget.Clickable, text string, status discord.Status) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if status == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return dot(gtx, statusColor(status), 10) })
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, text) }),
		)
	})
}

func shaded(c int) color.NRGBA {
	v := rgb(uint32(c))
	v.R, v.G, v.B = v.R/2, v.G/2, v.B/2
	return v
}

func (a *App) popoutView(gtx layout.Context) layout.Dimensions {
	account := a.account
	var me discord.UserID
	if u, err := a.client.Cabinet.Me(); err == nil {
		me = u.ID
	}
	if a.editClick.Clicked(gtx) {
		a.post(func() { a.openSettings(pageProfile) })
	}
	if a.statusClick.Clicked(gtx) {
		a.statusOpen = !a.statusOpen
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.copyClick.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(me.String()))})
	}
	status := a.client.Status()
	edgeTop, edgeBottom, top, bottom, banner := borderColor, borderColor, sideColor, sideColor, activeColor
	if len(account.Details.Colors) == 2 {
		edgeTop, edgeBottom = rgb(uint32(account.Details.Colors[0])), rgb(uint32(account.Details.Colors[1]))
		top, bottom = shaded(account.Details.Colors[0]), shaded(account.Details.Colors[1])
	}
	if account.User.Accent != nil {
		banner = rgb(uint32(*account.User.Accent))
	}
	veil := color.NRGBA{A: 60}
	var rows []layout.Widget
	add := func(w layout.Widget) { rows = append(rows, w) }
	inset := func(w layout.Widget) {
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 16, Right: 16, Top: 4}.Layout(gtx, w)
		})
	}
	panel := func(w layout.Widget) {
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 16, Right: 16, Top: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, veil, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(8).Layout(gtx, w)
				})
			})
		})
	}
	add(func(gtx layout.Context) layout.Dimensions {
		width, height := gtx.Constraints.Max.X, gtx.Dp(105)
		area := image.Pt(width, height)
		fill(gtx, banner, area, 0)
		if url := client.BannerURL(me, account.User.Banner); url != "" {
			if p := a.images.get(url); p.ready {
				a.cover(gtx, p, area)
			}
		}
		offset := op.Offset(image.Pt(gtx.Dp(12), height-gtx.Dp(44))).Push(gtx.Ops)
		fill(gtx, top, image.Pt(gtx.Dp(92), gtx.Dp(92)), gtx.Dp(46))
		inner := op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops)
		a.face(gtx, me, a.selfAvatar, a.selfName, 80, status)
		inner.Pop()
		offset.Pop()
		if bubbleClick := a.part("status/bubble"); true {
			if bubbleClick.Clicked(gtx) {
				a.post(a.statusDialog)
			}
			shown := account.Custom
			if shown == "" {
				shown = "+ What have you been listening to?"
			}
			bubble := op.Offset(image.Pt(gtx.Dp(110), height-gtx.Dp(8))).Push(gtx.Ops)
			local := gtx
			local.Constraints = layout.Constraints{Max: image.Pt(width-gtx.Dp(122), gtx.Dp(48))}
			clickable(local, bubbleClick, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, sideColor, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 10, Right: 10, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, textColor, font.Normal, 2, shown)
					})
				})
			})
			bubble.Pop()
		}
		return layout.Dimensions{Size: image.Pt(width, height+gtx.Dp(52))}
	})
	inset(func(gtx layout.Context) layout.Dimensions {
		return a.userName(gtx, me, a.selfName, 20, brightColor, false, true)
	})
	look := a.client.Look(me)
	inset(func(gtx layout.Context) layout.Dimensions {
		line := strings.TrimSuffix(account.User.Username+" • "+account.Details.Pronouns, " • ")
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 14, textColor, font.Normal, 1, line)
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if look.Tag == "" {
					return layout.Dimensions{}
				}
				return a.tag(gtx, look.Badge, look.Tag)
			}),
		)
	})
	if len(account.Badges) > 0 {
		inset(func(gtx layout.Context) layout.Dimensions {
			var parts []layout.FlexChild
			shown := min(len(account.Badges), 6)
			for _, b := range account.Badges[:shown] {
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, client.BadgeURL(b.Icon), "", 18, 0) })
				}))
			}
			if more := len(account.Badges) - shown; more > 0 {
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return a.label(gtx, 13, textColor, font.Medium, 1, "+"+strconv.Itoa(more))
				}))
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
		})
	}
	if account.Details.Bio != "" {
		if account.Details.Bio != a.bioText {
			a.bioClicks = map[int]*widget.Clickable{}
			a.bioText, a.bioSpans = account.Details.Bio, markdown(a.client, discord.Message{Content: account.Details.Bio}, "", nil)
		}
		inset(func(gtx layout.Context) layout.Dimensions {
			return a.flow(gtx, 14, 18, 0, a.bioSpans, a.bioClicks, openURL)
		})
	}
	if act, ok := a.client.Playing(me); ok {
		panel(func(gtx layout.Context) layout.Dimensions { return a.playingCard(gtx, act) })
	}
	item := func(c *widget.Clickable, i *widget.Icon, tint color.NRGBA, label string, indent unit.Dp) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: indent, Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(16), gtx.Dp(16)))
							if i == nil {
								defer op.Offset(image.Pt(gtx.Dp(3), gtx.Dp(3))).Push(gtx.Ops).Pop()
								dot(gtx, tint, 10)
								return layout.Dimensions{Size: gtx.Constraints.Max}
							}
							return i.Layout(gtx, tint)
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, label) }),
					)
				})
			})
		})
	}
	menu := []layout.FlexChild{item(&a.editClick, iconEdit, textColor, "Edit Profile", 0)}
	for i, s := range statuses {
		if s == status {
			menu = append(menu, item(&a.statusClick, nil, statusColor(s), statusNames[i]+"  ›", 0))
		}
	}
	for i, s := range statuses {
		if a.statusClicks[i].Clicked(gtx) {
			a.setStatus(s)
			a.statusOpen = false
		}
		if a.statusOpen {
			menu = append(menu, item(&a.statusClicks[i], nil, statusColor(s), statusNames[i], 20))
		}
	}
	menu = append(menu, item(&a.copyClick, iconCopy, textColor, "Copy User ID", 0))
	panel(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, menu...)
	})
	add(layout.Spacer{Height: 12}.Layout)
	width, edge := gtx.Constraints.Max.X, gtx.Dp(3)
	inner := gtx
	inner.Constraints.Max = gtx.Constraints.Max.Sub(image.Pt(2*edge, 2*edge))
	record := op.Record(gtx.Ops)
	dims := a.card.Layout(inner, func(gtx layout.Context) layout.Dimensions {
		list := material.List(a.theme, &a.popList)
		list.AnchorStrategy = material.Overlay
		return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return rows[i](gtx)
		})
	})
	call := record.Stop()
	size := image.Pt(width, dims.Size.Y+2*edge)
	gradientBox := func(at image.Point, area image.Point, radius int, from, to color.NRGBA) {
		defer op.Offset(at).Push(gtx.Ops).Pop()
		defer clip.UniformRRect(image.Rectangle{Max: area}, radius).Push(gtx.Ops).Pop()
		paint.LinearGradientOp{Stop1: layout.FPt(image.Point{}), Color1: from, Stop2: layout.FPt(image.Pt(0, area.Y)), Color2: to}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	}
	gradientBox(image.Point{}, size, gtx.Dp(12), edgeTop, edgeBottom)
	body := image.Pt(width-2*edge, dims.Size.Y)
	gradientBox(image.Pt(edge, edge), body, gtx.Dp(9), top, bottom)
	defer op.Offset(image.Pt(edge, edge)).Push(gtx.Ops).Pop()
	defer clip.UniformRRect(image.Rectangle{Max: body}, gtx.Dp(9)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

func (a *App) inboxView(gtx layout.Context) layout.Dimensions {
	for i := range a.inboxTabs {
		if a.inboxTabs[i].Clicked(gtx) {
			a.inboxTab = i
		}
	}
	if a.markClick.Clicked(gtx) {
		for _, ch := range a.unread {
			a.client.MarkRead(ch.ID)
		}
		a.unread = nil
		a.post(a.refresh)
	}
	fill(gtx, sideColor, gtx.Constraints.Max, gtx.Dp(12))
	return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var parts []layout.FlexChild
				for i, name := range []string{"Unreads", "Mentions"} {
					parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(100), gtx.Dp(100)
						return a.row(gtx, &a.inboxTabs[i], a.inboxTab == i, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, name) })
					}))
				}
				parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
				}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return iconButton(gtx, &a.markClick, iconCheck, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, activeColor, false)
					}))
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				if a.inboxTab == 1 {
					return material.List(a.theme, &a.inboxList).Layout(gtx, len(a.mentions), func(gtx layout.Context, i int) layout.Dimensions {
						return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.messageBody(gtx, a.mentions[i], false) })
					})
				}
				return material.List(a.theme, &a.inboxList).Layout(gtx, len(a.unread), func(gtx layout.Context, i int) layout.Dimensions {
					ch := a.unread[i]
					c := click(a.inboxClicks, ch.ID)
					if c.Clicked(gtx) {
						a.post(func() { a.openUnread(ch.ID) })
					}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, ch.Name, ch.Subtitle, brightColor) })
				})
			}),
		)
	})
}

func (a *App) openUnread(id discord.ChannelID) {
	ch, err := a.client.Cabinet.Channel(id)
	if err != nil {
		return
	}
	from := place{a.guild, a.channel}
	a.closeOverlay()
	if ch.GuildID != a.guild {
		a.selectGuild(ch.GuildID)
	}
	a.openChannel(id)
	a.visit(from)
}

func (a *App) settingsPage(gtx layout.Context) layout.Dimensions {
	screen := gtx.Constraints.Max
	if a.shade.Clicked(gtx) || a.closeSet.Clicked(gtx) {
		a.post(a.closeOverlay)
	}
	a.shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 180}, screen, 0)
		return layout.Dimensions{Size: screen}
	})
	for i := range a.pageClicks {
		if a.pageClicks[i].Clicked(gtx) {
			a.page, a.note = i, ""
			a.loadLinked(i)
			a.loadSynced()
		}
	}
	if a.logoutClick.Clicked(gtx) {
		a.post(func() { a.logout("") })
	}
	size := image.Pt(min(gtx.Dp(940), screen.X-gtx.Dp(48)), min(gtx.Dp(680), screen.Y-gtx.Dp(32)))
	defer op.Offset(screen.Sub(size).Div(2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(size)
	a.card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(12)).Push(gtx.Ops).Pop()
		fill(gtx, chatColor, size, 0)
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(a.settingsNav),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 24, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 16, brightColor, font.Bold, 1, pageNames[a.page])
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return iconButton(gtx, &a.closeSet, iconClose, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, activeColor, false)
									}),
								)
							})
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 24, Left: 40, Right: 24, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							rows := a.pageRows(gtx)
							gtx.Constraints.Min = gtx.Constraints.Max
							list := material.List(a.theme, &a.pageList)
							list.AnchorStrategy = material.Overlay
							return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return layout.Inset{Bottom: 14, Right: 16}.Layout(gtx, rows[i])
							})
						})
					}),
				)
			}),
		)
	})
	return layout.Dimensions{Size: screen}
}

func (a *App) settingsNav(gtx layout.Context) layout.Dimensions {
	edit := a.part("settings/profile")
	if edit.Clicked(gtx) {
		a.page, a.note = pageProfile, ""
	}
	return column(gtx, 250, railColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			parts := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, edit, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, a.selfAvatar, a.selfName, 48, 24) }),
							layout.Rigid(layout.Spacer{Width: 12}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 15, brightColor, font.Medium, 1, a.selfName)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 12, mutedColor, font.Normal, 1, "Edit Profiles ✎")
									}),
								)
							}),
						)
					})
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, &a.settingsSearch, "Search"))
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
			}
			query := strings.ToLower(a.settingsSearch.Text())
			glyphs := []*widget.Icon{iconFriend, iconEdit, iconCopy, iconInbox, iconFriend, iconInbox, iconCopy, icon(icons.AVMic), iconInbox, iconEdit, iconFriend, iconEdit, iconFriend, iconEdit, iconCopy, iconEdit}
			for i, name := range pageNames {
				if !strings.Contains(strings.ToLower(name+" "+pageWords[i]), query) {
					continue
				}
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, &a.pageClicks[i], a.page == i, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(18), gtx.Dp(18)))
								return glyphs[i].Layout(gtx, textColor)
							}),
							layout.Rigid(layout.Spacer{Width: 12}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Medium, 1, name) }),
						)
					})
				}))
			}
			parts = append(parts, layout.Rigid(layout.Spacer{Height: 16}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.menuRow(gtx, &a.logoutClick, "Log Out", "") }))
			a.navList.Axis = layout.Vertical
			list := material.List(a.theme, &a.navList)
			list.AnchorStrategy = material.Overlay
			return list.Layout(gtx, len(parts), func(gtx layout.Context, i int) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts[i])
			})
		})
	})
}

func (a *App) accountRows(gtx layout.Context, title func(string), add func(layout.Widget)) {
	name, user, mail, reveal, id := a.part("account/name"), a.part("account/user"), a.part("account/email"), a.part("account/reveal"), a.part("account/id")
	if name.Clicked(gtx) {
		a.page = pageProfile
		gtx.Execute(op.InvalidateCmd{})
	}
	if user.Clicked(gtx) || mail.Clicked(gtx) {
		openURL("https://discord.com/channels/@me")
	}
	if reveal.Clicked(gtx) {
		a.revealEmail = !a.revealEmail
		gtx.Execute(op.InvalidateCmd{})
	}
	if id.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(a.account.User.ID.String()))})
	}
	email, toggle := a.account.Email, "Hide"
	if _, domain, ok := strings.Cut(email, "@"); ok && !a.revealEmail {
		email, toggle = "*********@"+domain, "Reveal"
	}
	title("Account Info")
	add(a.settingRow("Display Name", a.account.User.Name, name, "Edit"))
	add(a.settingRow("Username", a.account.User.Username, user, "Edit"))
	add(a.settingRow("Email", email, mail, "Edit"))
	add(a.settingRow("", "", reveal, toggle))
	add(a.settingRow("User ID", a.account.User.ID.String(), id, "Copy"))
}

func (a *App) settingRow(label, value string, c *widget.Clickable, button string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Medium, 1, label) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 14, textColor, font.Normal, 1, value)
			}),
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
					return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Pt(gtx.Dp(80), gtx.Dp(32))
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 14, brightColor, font.Medium, 1, button)
						})
					})
				})
			}),
		)
	}
}

func (a *App) pageRows(gtx layout.Context) (rows []layout.Widget) {
	add := func(w layout.Widget) { rows = append(rows, w) }
	title := func(s string) {
		add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Bold, 1, s) })
	}
	if a.page == pageVencord {
		a.pluginRows(gtx, title, add)
		return rows
	}
	switch a.page {
	case pageAccount:
		a.accountRows(gtx, title, add)
	case pageApps, pageDevices, pageConnections:
		a.linkedRows(gtx, add)
	case pageAppearance:
		title("Zoom Level")
		current := a.prefs.Zoom
		if current == 0 {
			current = 100
		}
		for _, zoom := range []int{80, 90, 100, 110, 125, 150} {
			click := a.part("zoom/" + strconv.Itoa(zoom))
			if click.Clicked(gtx) {
				a.prefs.Zoom = zoom
				a.prefs.save()
				gtx.Execute(op.InvalidateCmd{})
			}
			add(func(gtx layout.Context) layout.Dimensions {
				return a.row(gtx, click, zoom == current, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 15, textColor, font.Medium, 1, strconv.Itoa(zoom)+"%  "+radioMark(zoom == current))
				})
			})
		}
	case pageAccessibility:
		title("Reduced Motion")
		add(a.toggleRow(gtx, "animate", "Automatically play animated images, emoji and stickers", !a.prefs.NoAnimate, func() {
			a.prefs.NoAnimate = !a.prefs.NoAnimate
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}))
	case pageAdvanced:
		add(a.toggleRow(gtx, "developer", "Developer Mode", !a.prefs.NoDeveloper, func() {
			a.prefs.NoDeveloper = !a.prefs.NoDeveloper
			a.prefs.save()
			value := uint64(1)
			if a.prefs.NoDeveloper {
				value = 0
			}
			a.change(func(c *client.Client) error { return c.SetSetting(developerSetting, value) })
		}))
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 13, mutedColor, font.Normal, 3, "Shows Copy ID entries in context menus.")
		})
	case pageWindows:
		if startupSupported {
			title("System Startup Behavior")
			on := startsOnLogin()
			add(a.toggleRow(gtx, "startup", "Open Moreno.Cord when you log in", on, func() {
				if err := setStartsOnLogin(!on); err != nil {
					a.note = err.Error()
				}
				gtx.Execute(op.InvalidateCmd{})
			}))
		}
		title("Close Button")
		add(a.toggleRow(gtx, "tray", "Minimize to tray", !a.prefs.ExitOnClose, func() {
			a.prefs.ExitOnClose = !a.prefs.ExitOnClose
			a.exitOnClose.Store(a.prefs.ExitOnClose)
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}))
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 13, alertColor, font.Normal, 2, a.note)
		})
	case pageProfile:
		for _, f := range []struct {
			label  string
			editor *widget.Editor
		}{{"DISPLAY NAME", &a.nameEdit}, {"PRONOUNS", &a.pronounEdit}, {"ABOUT ME", &a.bioEdit}, {"CUSTOM STATUS", &a.statusEdit}} {
			title(f.label)
			add(func(gtx layout.Context) layout.Dimensions {
				return a.field(gtx, material.Editor(a.theme, f.editor, ""))
			})
		}
		if a.saveClick.Clicked(gtx) {
			c, old, session := a.client, a.account, a.session
			name, pronouns, bio, custom := a.nameEdit.Text(), a.pronounEdit.Text(), a.bioEdit.Text(), a.statusEdit.Text()
			a.note = ""
			a.async(func() error {
				err := c.SaveAccount(old, name, pronouns, bio, custom)
				a.post(func() {
					if session == a.session {
						if a.note = "Saved"; err != nil {
							a.note = err.Error()
						}
						a.loadAccount()
					}
				})
				return nil
			})
		}
		add(func(gtx layout.Context) layout.Dimensions { return a.button(gtx, &a.saveClick, "Save Changes") })
		add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 3, a.note) })
	case pageVoice:
		devices := func(label, key string, names []string, chosen *string) {
			title(label)
			for _, name := range append([]string{""}, names...) {
				c := a.deviceClicks[key+name]
				if c == nil {
					c = new(widget.Clickable)
					a.deviceClicks[key+name] = c
				}
				if c.Clicked(gtx) {
					*chosen = name
					a.prefs.save()
					gtx.Execute(op.InvalidateCmd{})
				}
				shown := name
				if name == "" {
					shown = "Default"
				}
				add(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, c, *chosen == name, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 1, shown) })
				})
			}
		}
		devices("INPUT DEVICE", "in:", a.inputs, &a.prefs.Input)
		devices("OUTPUT DEVICE", "out:", a.outputs, &a.prefs.Output)
		title("Device changes apply the next time you join a call.")
	case pageNotifications:
		if a.silentClick.Clicked(gtx) {
			a.prefs.Silent = !a.prefs.Silent
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}
		state := "On"
		if a.prefs.Silent {
			state = "Off"
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return a.menuRow(gtx, &a.silentClick, "Desktop notifications: "+state, "")
		})
		if a.trayClick.Clicked(gtx) {
			a.prefs.ExitOnClose = !a.prefs.ExitOnClose
			a.exitOnClose.Store(a.prefs.ExitOnClose)
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}
		behaviour := "Minimize to tray"
		if a.prefs.ExitOnClose {
			behaviour = "Exit"
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return a.menuRow(gtx, &a.trayClick, "Close button: "+behaviour, "")
		})
	}
	a.syncedRows(gtx, add)
	switch a.page {
	case pagePrivacy:
		request := a.part("privacy/harvest")
		if request.Clicked(gtx) {
			a.change(func(c *client.Client) error {
				err := c.RequestData()
				if err == nil {
					a.post(func() { a.note = "Data requested" })
				}
				return err
			})
		}
		add(a.settingRow("Request my data", "", request, "Request Data"))
	case pageMessaging:
		a.blockedRows(gtx, add)
	}
	if a.page == pagePrivacy || a.page == pageMessaging || a.page == pageActivity {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 13, alertColor, font.Normal, 3, a.note)
		})
	}
	return rows
}
