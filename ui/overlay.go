package ui

import (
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
	pagePrivacy
	pageMessaging
	pageNotifications
	pageVencord
	pageVoice
	pageAppearance
	pageAccessibility
	pageSystem
	pageGames
	pageActivity
	pageApps
	pageDeveloper
	pageProfile
	pageDevices
	pageConnections
)

var (
	pageNames = []string{"Account", "Data & Privacy", "Messaging Permissions", "Notifications", "Vencord", "Voice & Video", "Appearance", "Accessibility", "System", "Registered Games", "Activity Privacy", "Connected Apps", "Developer", "Profiles", "Devices"}
	pageWords = []string{"username email password devices id", "data usage personalize sponsored profile visibility", "spam dm friend requests blocked age restricted", "desktop email sound", "plugins typing reply deleted links emoji usernames", "microphone speaker input output volume noise", "messages embeds link previews reactions attachments favorites", "gif animation motion zoom scaling", "keybinds shortcuts startup boot tray close", "game playing add detected", "activity share streaming join servers", "oauth applications deauthorize linked connections", "developer mode id", "display name pronouns about me status", "sessions logged in"}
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
	pageClicks                                 [15]widget.Clickable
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
	gameEdit                                   gameEdit
	authorized                                 []client.Linked
	dropdown                                   string
	full                                       fullProfile
	captcha                                    captchaState
	headerTag                                  discord.UserID
	micLevel, speakerLevel                     widget.Float
	navList                                    widget.List
}

func (a *App) initOverlay() {
	a.popList.Axis, a.pageList.Axis, a.inboxList.Axis = layout.Vertical, layout.Vertical, layout.Vertical
	a.nameEdit.SingleLine, a.pronounEdit.SingleLine, a.statusEdit.SingleLine = true, true, true
	a.inboxClicks, a.deviceClicks = map[discord.ChannelID]*widget.Clickable{}, map[string]*widget.Clickable{}
}

func (a *App) overlayOpen() bool {
	return a.settings || a.popout || a.inbox || a.profile != nil || a.full.user.IsValid()
}

func (a *App) closeOverlay() {
	a.settings, a.popout, a.inbox, a.statusOpen, a.profile = false, false, false, false, nil
	a.full.user = 0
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
	a.dropdown, a.pageList.Position = "", layout.Position{}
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
	c, guild, session, channel := a.client, a.guild, a.session, a.channel
	a.profileAt = a.mouse
	a.async(func() error {
		p, err := c.Profile(user, guild)
		a.post(func() {
			if err == nil && session == a.session && channel == a.channel {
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
	case a.full.user.IsValid():
		a.fullProfileView(gtx, size)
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
	statusHover := a.statusClick.Hovered()
	for i := range a.statusClicks {
		statusHover = statusHover || a.statusClicks[i].Hovered()
	}
	stray := a.editClick.Hovered() || a.copyClick.Hovered() || a.part("accounts/open").Hovered() || a.part("accounts/manage").Hovered()
	if statusHover && !a.statusOpen || stray && a.statusOpen {
		a.statusOpen = statusHover
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.statusClick.Clicked(gtx) {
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
				return a.guildTag(gtx, look.Guild, look.Badge, look.Tag)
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
	item := func(c *widget.Clickable, i *widget.Icon, tint color.NRGBA, label string, indent unit.Dp, side ...layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			dims := a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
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
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, label) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if len(side) == 0 {
								return layout.Dimensions{}
							}
							return glyph(gtx, "ChevronSmallRightIcon", 16, mutedColor)
						}),
					)
				})
			})
			if len(side) > 0 && side[0] != nil {
				a.sidePopout(gtx, dims.Size.X, side[0])
			}
			return dims
		})
	}
	menu := []layout.FlexChild{item(&a.editClick, iconEdit, textColor, "Edit Profile", 0)}
	for i, s := range statuses {
		if a.statusClicks[i].Clicked(gtx) {
			a.setStatus(s)
			a.statusOpen = false
		}
	}
	var statusSide layout.Widget
	if a.statusOpen {
		var choices []layout.FlexChild
		for i, s := range statuses {
			choices = append(choices, item(&a.statusClicks[i], nil, statusColor(s), statusNames[i], 0))
		}
		statusSide = func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, choices...)
		}
	}
	for i, s := range statuses {
		if s == status {
			menu = append(menu, item(&a.statusClick, nil, statusColor(s), statusNames[i], 0, statusSide))
		}
	}
	switchRow, manageRow := a.part("accounts/open"), a.part("accounts/manage")
	hover := switchRow.Hovered() || manageRow.Hovered()
	list, active := client.Accounts()
	for _, acc := range list {
		hover = hover || a.part("accounts/pick/"+acc.ID).Hovered()
	}
	other := a.editClick.Hovered() || a.statusClick.Hovered() || a.copyClick.Hovered()
	for i := range a.statusClicks {
		other = other || a.statusClicks[i].Hovered()
	}
	if open := a.switchOpen; hover && !open || other && open {
		a.switchOpen = hover
		gtx.Execute(op.InvalidateCmd{})
	}
	switchRow.Clicked(gtx)
	if manageRow.Clicked(gtx) {
		a.switchOpen, a.managing = false, true
		a.popout = false
	}
	var accountSide layout.Widget
	if a.switchOpen {
		var choices []layout.FlexChild
		for _, acc := range list {
			click := a.part("accounts/pick/" + acc.ID)
			if click.Clicked(gtx) {
				id := acc.ID
				a.switchOpen = false
				a.post(func() { a.switchAccount(id) })
			}
			choices = append(choices, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 2, Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, acc.Avatar, acc.Name, 24, 12) }),
							layout.Rigid(layout.Spacer{Width: 12}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Medium, 1, acc.Name)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if acc.ID != active {
									return layout.Dimensions{}
								}
								gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(16), gtx.Dp(16)))
								return iconTick.Layout(gtx, accentColor)
							}),
						)
					})
				})
			}))
		}
		choices = append(choices, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			line := image.Pt(gtx.Constraints.Max.X, 1)
			return layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fill(gtx, menuLine, image.Pt(gtx.Constraints.Max.X, 1), 0)
				return layout.Dimensions{Size: image.Pt(line.X, 1)}
			})
		}), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, manageRow, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 2, Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, textColor, font.Medium, 1, "Manage Accounts")
				})
			})
		}))
		accountSide = func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, choices...)
		}
	}
	menu = append(menu, item(switchRow, iconAccount, textColor, "Switch Accounts", 0, accountSide))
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
						return iconButton(gtx, &a.markClick, iconTick, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, activeColor, false)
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

func (a *App) sidePopout(gtx layout.Context, x int, w layout.Widget) {
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(x, -gtx.Dp(6))).Push(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(320), gtx.Dp(400))}
	framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(172)
			return w(gtx)
		})
	})
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}
