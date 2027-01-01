package ui

import (
	"gioui.org/unit"
	"image"
	"io"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"morenocord/client"
)

var (
	iconReply, iconMore  = icon(icons.ContentReply), icon(icons.NavigationMoreHoriz)
	iconCopy, iconLink   = icon(icons.ContentContentCopy), icon(icons.ContentLink)
	iconUnread, iconEdit = icon(icons.ContentMarkUnread), icon(icons.ImageEdit)
	iconDelete, iconID   = icon(icons.ActionDelete), icon(icons.ActionInfo)
	iconTopic            = icon(icons.CommunicationComment)
)

const (
	menuReact = iota
	menuReply
	menuThread
	menuEndPoll
	menuOfficial
	menuPublish
	menuEdit
	menuCopy
	menuForward
	menuReactions
	menuPin
	menuUnread
	menuLink
	menuID
	menuAuthorID
	menuInteraction
	menuDelete
	menuHistory
	menuSpeak
	menuClear
	menuClearEmoji
	menuBookmark
	menuRemind
	menuApps
	menuReport
	menuViewThread
	menuClone
	menuViewAvatar
	menuImageSearch
	menuCopyImage
	menuSaveImage
	menuCopyMedia
	menuOpenMedia
	menuUploadEmoji
	menuItems
)

type popups struct {
	screen                  image.Point
	menuScroll              widget.List
	itemRow, menuY          map[int]int
	menuRun                 int
	viewCtx                 bool
	viewCtxAt               image.Point
	menuMedia, pressedMedia *mediaRef
	mediaTags               map[string]*mediaRef
	message, reactor        *message
	popupAt                 image.Point
	popupShade, popupCard   widget.Clickable
	items                   [menuItems]widget.Clickable
	bookmarks               map[discord.MessageID]bool
	quick                   [4]widget.Clickable
	submenuClicks           [10]widget.Clickable
	submenu                 int
	appCommands             []client.Command
	reporting               *report
	viewMore                widget.Clickable
	nestList                widget.List
	screenWidth             int
}

func (a *App) openMessageMenu(m *message) {
	if a.menuMember.IsValid() {
		return
	}
	a.message, a.reactor, a.popupAt, a.deleting = m, nil, a.mouse, 0
	a.menuMedia, a.pressedMedia = a.pressedMedia, nil
	if a.bookmarks == nil {
		c, session := a.client, a.session
		go func() {
			found, err := c.Bookmarks()
			a.post(func() {
				if err == nil && session == a.session && a.bookmarks == nil {
					a.bookmarks = found
				}
			})
		}()
	}
	a.submenu, a.appCommands = 0, nil
	c, session, channel, guild := a.client, a.session, m.ChannelID, m.GuildID
	go func() {
		found := c.MessageCommands(channel, guild)
		a.post(func() {
			if session == a.session && a.message == m {
				a.appCommands = found
			}
		})
	}()
	a.loadFrequent()
}

func (a *App) openReactor(m *message) {
	a.message, a.reactor, a.popupAt, a.composing, a.pickInto = nil, m, a.mouse, false, nil
	a.pickSearch.SetText("")
}

func (a *App) react(m *message, emoji discord.APIEmoji) {
	c, channel, id := a.client, m.ChannelID, m.ID
	a.message, a.reactor = nil, nil
	a.async(func() error { return c.ToggleReaction(channel, id, emoji, false) })
}

func (a *App) place(gtx layout.Context, w layout.Widget) {
	size := gtx.Constraints.Max
	a.screenWidth = size.X
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: size}
	dims := a.popupCard.Layout(local, w)
	call := record.Stop()
	x := max(min(a.popupAt.X, size.X-dims.Size.X-gtx.Dp(8)), 0)
	y := max(min(a.popupAt.Y-gtx.Dp(32), size.Y-dims.Size.Y-gtx.Dp(8)), 0)
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func (a *App) popupView(gtx layout.Context) layout.Dimensions {
	if a.message == nil && a.reactor == nil {
		a.reportView(gtx)
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	if a.popupShade.Clicked(gtx) {
		a.message, a.reactor = nil, nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.popupShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	gtx.Constraints = layout.Exact(size)
	if m := a.reactor; m != nil {
		a.place(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.emojiPicker(gtx, false, func(e choice) {
				if into := a.pickInto; into != nil {
					into(e.Text)
					a.reactor = nil
					return
				}
				if a.superReact {
					a.superReaction(m, e.API)
					return
				}
				a.react(m, e.API)
			})
		})
		return layout.Dimensions{Size: size}
	}
	a.place(gtx, func(gtx layout.Context) layout.Dimensions { return a.messageMenu(gtx, a.message) })
	return layout.Dimensions{Size: size}
}

func (a *App) messageMenu(gtx layout.Context, m *message) layout.Dimensions {
	c, channel, id, mine := a.client, m.ChannelID, m.ID, a.mine(m)
	copyText := func(s string) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s))})
		a.message = nil
		gtx.Execute(op.InvalidateCmd{})
	}
	done := func(work func() error) {
		a.message = nil
		a.async(work)
		gtx.Execute(op.InvalidateCmd{})
	}
	picks := a.reactionPicks()
	for i, pick := range picks {
		quick := i < len(a.quick) && a.quick[i].Clicked(gtx)
		if a.submenuClicks[i].Clicked(gtx) || quick {
			a.react(m, pick.api)
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	for i := range a.items {
		if !a.items[i].Clicked(gtx) {
			continue
		}
		switch i {
		case menuReact:
			a.openReactor(m)
		case menuRemind, menuApps:
			a.submenu = i + 1
		case menuReport:
			a.message = nil
			a.startReport(m)
		case menuReply:
			a.cancelCompose()
			a.reply, a.focus, a.message, a.quiet = m, true, nil, a.client.QuietReplies.Load()
		case menuThread:
			a.cancelCompose()
			a.threading, a.focus, a.message = id, true, nil
		case menuEndPoll:
			done(func() error { return c.EndPoll(channel, id) })
		case menuPublish:
			a.message = nil
			a.openPublish(m)
		case menuOfficial:
			official := m.Flags&discord.MessageFlags(1<<19) == 0
			done(func() error { return c.SetOfficial(channel, id, m.Flags, official) })
		case menuViewThread:
			a.message = nil
			done(func() error {
				tid, err := c.MessageThread(channel, id)
				if err != nil {
					return err
				}
				a.post(func() { a.openChannel(tid) })
				return nil
			})
		case menuEdit:
			a.startEdit(m)
			a.message = nil
		case menuCopy:
			copyText(m.Content)
		case menuForward:
			a.forwardDialog(m)
		case menuReactions:
			a.message = nil
			msg := m.Message
			a.info("Reactions", func() (string, error) { return c.Reactors(msg) })
		case menuPin:
			a.message = nil
			a.requestPin(m)
		case menuBookmark:
			on := !a.bookmarks[id]
			if a.bookmarks == nil {
				a.bookmarks = map[discord.MessageID]bool{}
			}
			a.bookmarks[id] = on
			done(func() error { return c.SetBookmark(channel, id, on) })
		case menuUnread:
			done(func() error { return c.MarkUnread(channel, id) })
		case menuLink:
			guild := "@me"
			if m.GuildID.IsValid() {
				guild = m.GuildID.String()
			}
			copyText("https://discord.com/channels/" + guild + "/" + channel.String() + "/" + id.String())
		case menuSpeak:
			text := a.client.AuthorName(m.GuildID, m.Author) + " said " + m.Content
			done(func() error { return speak(text) })
		case menuClear:
			done(func() error { return c.DeleteAllReactions(channel, id) })
		case menuClearEmoji:
			a.submenu = menuClearEmoji + 1
			gtx.Execute(op.InvalidateCmd{})
		case menuID:
			copyText(id.String())
		case menuAuthorID:
			copyText(m.Author.ID.String())
		case menuCopyImage:
			link := a.menuMedia.link
			a.message = nil
			a.copyImage(link)
		case menuSaveImage:
			ref := a.menuMedia
			a.message = nil
			a.saveImage(ref)
		case menuCopyMedia:
			copyText(a.menuMedia.link)
		case menuOpenMedia:
			link := a.menuMedia.link
			a.message = nil
			openURL(link)
		case menuClone:
			a.message = nil
			if list := clonables(m); len(list) > 0 {
				item := list[0]
				a.post(func() { a.openAddEmoji(item) })
			}
			gtx.Execute(op.InvalidateCmd{})
		case menuViewAvatar:
			author := m.Author
			a.message = nil
			a.post(func() { a.viewImage(author.Username, client.AvatarURL(author)) })
		case menuImageSearch:
			searchImage(imageOf(m))
			a.message = nil
		case menuInteraction:
			a.submenu = menuInteraction + 1
			gtx.Execute(op.InvalidateCmd{})
		case menuHistory:
			a.message = nil
			if m.kept {
				if i := a.index(m.ID); i >= 0 {
					a.messages = slices.Delete(a.messages, i, i+1)
				}
			} else {
				m.history = nil
			}
		case menuDelete:
			a.message = nil
			a.post(func() { a.requestDelete(m) })
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	width, height := gtx.Dp(224), gtx.Constraints.Max.Y-gtx.Dp(16)
	panel := func(gtx layout.Context, w layout.Widget) layout.Dimensions {
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, height)}
		return background(gtx, menuEdge, 8, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return background(gtx, menuColor, 7, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 7, Bottom: 7}.Layout(gtx, w)
				})
			})
		})
	}
	main := func(gtx layout.Context) layout.Dimensions {
		return panel(gtx, func(gtx layout.Context) layout.Dimensions {
			parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var quick []layout.FlexChild
				for i, pick := range picks[:min(len(picks), len(a.quick))] {
					quick = append(quick, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 3, Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, &a.quick[i], func(gtx layout.Context) layout.Dimensions {
								return background(gtx, rgb(0x35353b), 8, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, gtx.Dp(40)))
									return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.reactionIcon(gtx, pick, 22) })
								})
							})
						})
					}))
				}
				return layout.Inset{Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, quick...) })
			})}
			item := func(i int, text, name string) {
				color := textColor
				if i == menuDelete || i == menuHistory || i == menuClear || i == menuClearEmoji || i == menuReport {
					color = alertColor
				}
				if a.itemRow == nil {
					a.itemRow, a.menuY = map[int]int{}, map[int]int{}
				}
				a.itemRow[i] = len(parts)
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					nested, open := i == menuReact || i == menuRemind || i == menuApps || i == menuClearEmoji || i == menuInteraction || i == menuUploadEmoji, 0
					if nested {
						open = i + 1
					}
					if a.items[i].Hovered() && a.submenu != open {
						a.submenu = open
						gtx.Execute(op.InvalidateCmd{})
					}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.paddedRow(gtx, &a.items[i], nested && a.submenu == open, 0, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = gtx.Dp(30), gtx.Dp(30)
						return layout.Inset{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 18, color) }),
								layout.Rigid(layout.Spacer{Width: 10}.Layout),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.menuLabel(gtx, color, text) }),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if i == menuOpenMedia {
										return glyph(gtx, "LinkExternalSmallIcon", 18, color)
									}
									if !nested {
										return layout.Dimensions{}
									}
									return glyph(gtx, "ChevronSmallRightIcon", 16, color)
								}),
							)
						})
					})
				}))
			}
			line := func() {
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 16, Right: 16, Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Constraints.Max.X, 1)
						fill(gtx, menuLine, size, 0)
						return layout.Dimensions{Size: size}
					})
				}))
			}
			guild := m.GuildID.IsValid()
			manage := guild && c.Offline().HasPermissions(channel, discord.PermissionManageMessages)
			item(menuReact, "Add Reaction", "ReactionIcon")
			if len(m.Reactions) > 0 {
				item(menuReactions, "View Reactions", "ReactionIcon")
			}
			line()
			if mine {
				item(menuEdit, "Edit Message", "PencilIcon")
			}
			item(menuReply, "Reply", "ArrowAngleLeftUpIcon")
			item(menuForward, "Forward", "ArrowAngleRightUpIcon")
			if m.Flags&discord.MessageHasThread != 0 {
				item(menuViewThread, "View Thread", "ThreadIcon")
			} else if guild && c.Offline().HasPermissions(channel, discord.PermissionCreatePublicThreads) {
				item(menuThread, "Create Thread", "ThreadIcon")
			}
			if e := c.Extra(id); e.HasPoll && !e.PollEnded && mine {
				item(menuEndPoll, "End Poll Now", "ChatIcon")
			}
			if ch, err := c.Cabinet.Channel(channel); err == nil && ch.Type == discord.GuildAnnouncement && m.GuildID.IsValid() && c.GuildPermissions(m.GuildID)&discord.Permissions(1<<53) != 0 {
				label := "Mark as Official"
				if m.Flags&discord.MessageFlags(1<<19) != 0 {
					label = "Unmark as Official"
				}
				item(menuOfficial, label, "FlagIcon")
			}
			if a.publishable(m) && !published(m) {
				item(menuPublish, "Publish", "AnnouncementsIcon")
			}
			line()
			item(menuCopy, "Copy Text", "CopyIcon")
			if !guild || manage {
				item(menuPin, "Pin Message", "PinIcon")
			}
			bookmark := "Bookmark Message"
			if a.bookmarks[id] {
				bookmark = "Remove Bookmark"
			}
			item(menuBookmark, bookmark, "BookmarkOutlineIcon")
			item(menuRemind, "Create Reminder", "ClockIcon")
			if len(a.appCommands) > 0 {
				item(menuApps, "Apps", "AppsIcon")
			}
			item(menuUnread, "Mark Unread", "ChatMarkUnreadIcon")
			item(menuLink, "Copy Message Link", "LinkIcon")
			if m.Content != "" {
				item(menuSpeak, "Speak Message", "VoiceNormalIcon")
			}
			if a.plugin(pluginCloner) && len(clonables(m)) > 0 {
				item(menuClone, "Clone Expression", "CopyIcon")
			}
			if a.plugin(pluginViewIcons) {
				item(menuViewAvatar, "View Avatar", "CircleInformationIcon")
			}
			if a.plugin(pluginImageSearch) && imageOf(m) != "" {
				item(menuImageSearch, "Search Image", "LinkIcon")
			}
			if a.plugin(pluginLogger) && (m.kept || len(m.history) > 0) {
				item(menuHistory, "Remove Message History", "TrashIcon")
			}
			if mine || manage {
				line()
				if manage && len(m.Reactions) > 0 {
					item(menuClear, "Remove All Reactions", "ReactionIcon")
					item(menuClearEmoji, "Remove Reactions", "ReactionIcon")
				}
				item(menuDelete, "Delete Message", "TrashIcon")
			}
			if !mine {
				line()
				item(menuReport, "Report Message", "FlagIcon")
			}
			line()
			item(menuID, "Copy Message ID", "IdIcon")
			item(menuAuthorID, "Copy Author ID", "IdIcon")
			if ref := a.menuMedia; ref != nil {
				line()
				if ref.kind == "image" {
					item(menuCopyImage, "Copy Image", "ImageIcon")
					item(menuSaveImage, "Save Image", "ImageIcon")
					if a.plugin(pluginCloner) {
						item(menuUploadEmoji, "Upload as Emoji", "PlusLargeIcon")
					}
					line()
				}
				noun := map[string]string{"image": "Image", "media": "Media", "link": ""}[ref.kind]
				item(menuCopyMedia, strings.TrimSpace("Copy "+noun+" Link"), "LinkIcon")
				item(menuOpenMedia, strings.TrimSpace("Open "+noun+" Link"), "BrowserIcon")
			}
			if !a.prefs.NoDeveloper && m.Interaction != nil {
				item(menuInteraction, "View Interaction Info", "CircleInformationIcon")
			}
			a.menuScroll.Axis = layout.Vertical
			scroller := material.List(a.theme, &a.menuScroll)
			scroller.AnchorStrategy = material.Overlay
			return scroller.Layout(gtx, len(parts), func(gtx layout.Context, i int) layout.Dimensions {
				dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts[i])
				if i == a.menuScroll.Position.First {
					a.menuRun = -a.menuScroll.Position.Offset
				}
				a.menuY[i], a.menuRun = a.menuRun, a.menuRun+dims.Size.Y
				return dims
			})
		})
	}
	if a.submenu == 0 {
		return main(gtx)
	}
	side := func(gtx layout.Context) layout.Dimensions {
		return panel(gtx, func(gtx layout.Context) layout.Dimensions {
			if a.submenu != menuReact+1 {
				list := &menuList{a: a, scope: "messagesub/"}
				if a.submenu == menuRemind+1 {
					a.reminderRows(gtx, list, m)
				} else if a.submenu == menuInteraction+1 && m.Interaction != nil {
					user, click := m.Interaction.User, a.part("messagesub/interaction")
					if click.Clicked(gtx) {
						a.message, a.submenu = nil, 0
						a.post(func() { a.openFullProfile(user.ID) })
					}
					list.parts = append(list.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, textColor, font.Medium, 1, user.Username)
						})
					}))
				} else if a.submenu == menuUploadEmoji+1 {
					a.emojiUploadRows(gtx, list)
				} else if a.submenu == menuClearEmoji+1 {
					for _, r := range m.Reactions {
						click := a.part("messagesub/clear/" + string(r.Emoji.APIString()))
						if click.Clicked(gtx) {
							a.message, a.submenu = nil, 0
							emoji := discord.APIEmoji(r.Emoji.APIString())
							a.post(func() {
								a.dialog("Remove Reactions for Emoji", []client.Component{{Type: 10, Content: "Are you sure you want to remove all reactions for this emoji from this message?"}}, func(map[string]string) {
									a.async(func() error { return c.DeleteReactions(channel, id, emoji) })
								})
								a.submitText = "Remove"
							})
							gtx.Execute(op.InvalidateCmd{})
						}
						label := ":" + r.Emoji.Name + ":"
						list.parts = append(list.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
								return a.menuLabel(gtx, textColor, label)
							})
						}))
					}
				} else {
					a.appRows(gtx, list, m)
				}
				a.nestList.Axis = layout.Vertical
				gtx.Constraints.Max.Y, gtx.Constraints.Min.Y = min(gtx.Constraints.Max.Y, gtx.Dp(380)), 0
				nested := material.List(a.theme, &a.nestList)
				nested.AnchorStrategy = material.Overlay
				return nested.Layout(gtx, len(list.parts), func(gtx layout.Context, i int) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list.parts[i])
				})
			}
			if a.viewMore.Clicked(gtx) {
				a.openReactor(m)
				gtx.Execute(op.InvalidateCmd{})
			}
			var rows []layout.FlexChild
			for i, pick := range picks {
				rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, &a.submenuClicks[i], false, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.reactionIcon(gtx, pick, 20) }),
							layout.Rigid(layout.Spacer{Width: 12}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Medium, 1, ":"+pick.name+":")
							}),
						)
					})
				}))
			}
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 16, Right: 16, Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Constraints.Max.X, 1)
					fill(gtx, menuLine, size, 0)
					return layout.Dimensions{Size: size}
				})
			}), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return a.row(gtx, &a.viewMore, false, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ReactionIcon", 20, textColor) }),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, textColor, font.Medium, 1, "View More")
						}),
					)
				})
			}))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		})
	}
	top := 0
	if idx, ok := a.itemRow[a.submenu-1]; ok {
		top = max(a.menuY[idx], 0)
	}
	flip := a.popupAt.X+2*width > a.screenWidth
	anchored := op.Record(gtx.Ops)
	anchoredDims := main(gtx)
	anchoredCall := anchored.Stop()
	attached := op.Record(gtx.Ops)
	attachedDims := side(gtx)
	attachedCall := attached.Stop()
	anchoredCall.Add(gtx.Ops)
	x := anchoredDims.Size.X + gtx.Dp(4)
	if flip {
		x = -attachedDims.Size.X - gtx.Dp(4)
	}
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(x, top)).Push(gtx.Ops)
	attachedCall.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
	return anchoredDims
}

type reactionPick struct {
	api         discord.APIEmoji
	name, image string
}

func (a *App) reactionPicks() (out []reactionPick) {
	_, names := emojiTable()
	custom := map[string]discord.Emoji{}
	guilds, _ := a.client.Cabinet.Guilds()
	for _, g := range guilds {
		emojis, _ := a.client.Cabinet.Emojis(g.ID)
		for _, e := range emojis {
			custom[e.ID.String()] = e
		}
	}
	for _, key := range append(slices.Clone(a.quickPicks), "joy", "100", "thumbsup", "metal") {
		var pick reactionPick
		if e, ok := custom[key]; ok {
			pick = reactionPick{e.APIString(), e.Name, emojiURL(e)}
		} else if surrogate, ok := names[key]; ok {
			pick = reactionPick{api: discord.APIEmoji(surrogate), name: key}
		}
		if pick.api != "" && len(out) < len(a.submenuClicks) && !slices.ContainsFunc(out, func(o reactionPick) bool { return o.api == pick.api }) {
			out = append(out, pick)
		}
	}
	return out
}

func (a *App) reactionIcon(gtx layout.Context, pick reactionPick, size unit.Dp) layout.Dimensions {
	if pick.image != "" {
		return a.avatar(gtx, pick.image, "", size, 3)
	}
	return a.avatar(gtx, twemoji(string(pick.api)), "", size, 0)
}
