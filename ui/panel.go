package ui

import (
	"image"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const (
	panelMembers = iota
	panelSearch
)

type panel struct {
	shown        bool
	tab, chunk   int
	pinClick     widget.Clickable
	members      []client.Member
	results      []*message
	memberList   widget.List
	resultList   widget.List
	memberClicks map[discord.UserID]*widget.Clickable
	search       widget.Editor
	searchMenu
	resultState
}

func (a *App) initPanel() {
	a.shown, a.memberList.Axis, a.resultList.Axis = !mobile(), layout.Vertical, layout.Vertical
	a.drawer = mobile()
	a.memberClicks, a.search.SingleLine, a.search.Submit = map[discord.UserID]*widget.Clickable{}, true, true
}

func (a *App) resetPanel() {
	a.members, a.results, a.chunk = nil, nil, 0
	a.search.SetText("")
	a.searching, a.pinsOpen = false, false
	a.memberList.Position, a.resultList.Position = layout.Position{}, layout.Position{}
	if a.tab != panelMembers {
		a.tab = panelMembers
	}
}

func (a *App) hasMembers() bool {
	if a.guild.IsValid() {
		return true
	}
	ch, err := a.client.Cabinet.Channel(a.channel)
	return err == nil && ch.Type == discord.GroupDM
}

func (a *App) loadMembers() {
	if !a.shown || !a.channel.IsValid() || !a.hasMembers() {
		return
	}
	c, guild, channel, chunk, session := a.client, a.guild, a.channel, a.chunk, a.session
	go func() {
		members := c.Members(guild, channel, chunk)
		for i := 0; i < 20 && len(members) == 0; i++ {
			time.Sleep(250 * time.Millisecond)
			if i%8 == 7 {
				c.Members(guild, channel, chunk+1)
			}
			members = c.Members(guild, channel, chunk)
		}
		a.post(func() {
			if session == a.session && channel == a.channel && members != nil {
				a.members = members
			}
		})
	}()
}

func (a *App) loadResults(load func() ([]discord.Message, error)) {
	channel, session := a.channel, a.session
	a.results = nil
	a.async(func() error {
		found, err := load()
		a.post(func() {
			if session == a.session && channel == a.channel {
				for _, m := range found {
					a.results = append(a.results, a.wrap(m))
				}
			}
		})
		return err
	})
}

func (a *App) panelView(gtx layout.Context) layout.Dimensions {
	if a.tab == panelMembers && (!a.shown || !a.hasMembers()) {
		return layout.Dimensions{}
	}
	width := a.memberWidth()
	if a.tab == panelSearch {
		width = 408
	}
	return column(gtx, width, chatColor, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, dividerColor, image.Pt(1, gtx.Constraints.Max.Y), 0)
		if a.tab == panelMembers {
			defer a.memberHandle(gtx, gtx.Constraints.Max.Y)
		}
		if a.tab == panelMembers {
			return a.membersView(gtx)
		}
		return a.resultsView(gtx)
	})
}

func (a *App) channelTitle(gtx layout.Context, name string, ch *discord.Channel) layout.Dimensions {
	title := func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, brightColor, font.Bold, 1, name) }
	if ch == nil || mobile() || ch.Type == discord.GuildForum || ch.Type == discord.GroupDM || strings.TrimSpace(ch.Topic) == "" {
		return title(gtx)
	}
	open := a.part("header/topic")
	if open.Clicked(gtx) {
		a.post(func() { a.dialog(name, []client.Component{{Type: 10, Content: ch.Topic}}, nil) })
	}
	spans, pictures := markdown(a.client, discord.Message{Content: strings.Join(strings.Fields(ch.Topic), " "), GuildID: ch.GuildID}, "", nil), false
	var plain strings.Builder
	for i := range spans {
		spans[i].color = mutedColor
		pictures = pictures || spans[i].image != ""
		plain.WriteString(spans[i].text)
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(title),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(4), gtx.Dp(4))
				fill(gtx, activeColor, size, gtx.Dp(2))
				return layout.Dimensions{Size: size}
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return clickable(gtx, open, func(gtx layout.Context) layout.Dimensions {
				if !pictures {
					return a.label(gtx, 14, mutedColor, font.Normal, 1, plain.String())
				}
				defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
				return a.flow(gtx, 14, 18, 1, spans, nil, nil)
			})
		}),
	)
}

func (a *App) chatHeader(gtx layout.Context, name string, ch *discord.Channel) layout.Dimensions {
	id := a.channel
	if a.split.IsValid() {
		id = a.split
	}
	forum := ch != nil && ch.Type == discord.GuildForum
	if a.pinClick.Clicked(gtx) {
		if a.pinsOpen {
			a.pinsOpen = false
		} else {
			a.post(a.openPins)
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.membersClick.Clicked(gtx) {
		a.shown, a.tab = a.tab != panelMembers || !a.shown, panelMembers
		a.loadMembers()
		gtx.Execute(op.InvalidateCmd{})
	}
	for {
		e, ok := a.search.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			a.runSearch(a.search.Text())
			gtx.Execute(key.FocusCmd{})
		}
	}
	return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
		button := func(c *widget.Clickable, name, text string, active bool) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.glyphButton(gtx, c, name, text, active) })
		}
		private := ch != nil && (ch.Type == discord.DirectMessage || ch.Type == discord.GroupDM)
		parts := []layout.FlexChild{layout.Rigid(layout.Spacer{Width: 16}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ch != nil && ch.Type == discord.DirectMessage && len(ch.DMRecipients) > 0 {
				return a.avatar(gtx, client.AvatarURL(ch.DMRecipients[0]), name, 24, 12)
			}
			if ch != nil && ch.Type == discord.GroupDM {
				icon := ""
				if ch.Icon != "" {
					icon = ch.IconURL() + "?size=80"
				}
				return a.avatar(gtx, icon, name, 24, 12)
			}
			if forum {
				return glyph(gtx, "ChatIcon", 22, mutedColor)
			}
			return a.label(gtx, 18, mutedColor, font.Normal, 1, "#")
		}), layout.Rigid(layout.Spacer{Width: 10}.Layout), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.channelTitle(gtx, name, ch) })}
		if ch != nil && ch.Type == discord.DirectMessage && len(ch.DMRecipients) > 0 {
			user := ch.DMRecipients[0]
			parts = []layout.FlexChild{layout.Rigid(layout.Spacer{Width: 16}.Layout), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.directTitle(gtx, user, name) })}
		}
		bot := ch != nil && ch.Type == discord.DirectMessage && len(ch.DMRecipients) > 0 && ch.DMRecipients[0].Bot
		if private && !bot {
			if a.callClick.Clicked(gtx) {
				a.post(func() { a.joinCall(id, name, true) })
			}
			parts = append(parts, button(&a.callClick, "PhoneCallIcon", "Start Voice Call", false))
			video := a.part("header/video")
			if video.Clicked(gtx) {
				a.post(func() {
					a.joinCall(id, name, true)
					a.chatError = "Camera video is not supported yet; joined with voice."
				})
			}
			parts = append(parts, button(video, "VideoIcon", "Start Video Call", false))
		}
		if ch != nil && !private {
			threads, bell := a.part("header/threads"), a.part("header/bell")
			if threads.Clicked(gtx) {
				a.post(func() { a.info("Threads", func() (string, error) { return a.client.ChannelThreads(ch.GuildID, id) }) })
				gtx.Execute(op.InvalidateCmd{})
			}
			if bell.Clicked(gtx) {
				a.menu, a.menuAt = &target{guild: ch.GuildID, channel: id, name: name, bell: true}, image.Pt(a.screenWidth-gtx.Dp(460), gtx.Dp(110))
				gtx.Execute(op.InvalidateCmd{})
			}
			muted := "BellIcon"
			if a.client.Muted(id) {
				muted = "BellSlashIcon"
			}
			if !forum {
				parts = append(parts, button(threads, "ThreadIcon", "Threads", false))
			}
			parts = append(parts, button(bell, muted, "Notification Settings", a.menu != nil && a.menu.bell))
		}
		if !forum {
			parts = append(parts, button(&a.pinClick, "PinIcon", "Pinned Messages", a.pinsOpen))
		}
		if ch != nil && ch.Type == discord.GroupDM {
			add := a.part("header/invite")
			if add.Clicked(gtx) {
				if a.inviting == id {
					a.inviting = 0
				} else {
					a.inviting = id
				}
				gtx.Execute(op.InvalidateCmd{})
			}
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				defer a.invitePicker(gtx, ch)
				return a.glyphButton(gtx, add, "GroupPlusIcon", "Invite to Group DM", a.inviting == id)
			}))
		}
		if ch != nil && ch.Type == discord.DirectMessage && len(ch.DMRecipients) > 0 {
			user := ch.DMRecipients[0].ID
			add, show := a.part("header/adddm"), a.part("header/profile")
			if add.Clicked(gtx) && !bot {
				a.openNewMessage()
				a.dmPicked = []discord.UserID{user}
			}
			if show.Clicked(gtx) {
				a.prefs.HideProfile = !a.prefs.HideProfile
				a.prefs.save()
				gtx.Execute(op.InvalidateCmd{})
			}
			if !bot {
				parts = append(parts, button(add, "GroupPlusIcon", "Add to DM", false))
			}
			text := "Hide User Profile"
			if a.prefs.HideProfile {
				text = "Show User Profile"
			}
			parts = append(parts, button(show, "UserCircleStatusIcon", text, !a.prefs.HideProfile))
		}
		if a.hasMembers() {
			active, text := a.tab == panelMembers && a.shown, "Show Member List"
			if active {
				text = "Hide Member List"
			}
			parts = append(parts, button(&a.membersClick, "GroupIcon", text, active))
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			box := gtx.Dp(220)
			if a.tab == panelSearch || a.searching {
				box = gtx.Dp(300)
			}
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = box, box
			return layout.Inset{Left: 8, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				hint := "Search"
				if private {
					hint = "Search in DMs"
				}
				editor := material.Editor(a.theme, &a.search, hint)
				editor.HintColor, editor.TextSize = mutedColor, 13
				return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.filterChips(gtx, editor) }), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MagnifyingGlassIcon", 16, mutedColor) }))
					})
				})
			})
		}))
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	})
}

func (a *App) membersView(gtx layout.Context) layout.Dimensions {
	if !a.hasMembers() {
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
	if chunk := (a.memberList.Position.First + a.memberList.Position.Count) / 100; chunk != a.chunk {
		a.chunk = chunk
		a.loadMembers()
	}
	member := func(gtx layout.Context, i int) layout.Dimensions {
		m := a.members[i]
		if a.compactMembers() {
			return a.compactMember(gtx, m)
		}
		if m.Header {
			return layout.Inset{Top: 24, Left: 12, Right: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Bold, 1, m.Name) })
		}
		c := click(a.memberClicks, m.ID)
		if c.Clicked(gtx) {
			a.post(func() { a.showProfile(m.ID) })
		}
		color := textColor
		if m.Status == discord.OfflineStatus || m.Status == discord.InvisibleStatus {
			color = mutedColor
		}
		if (m.Status == "" || m.Status == discord.OfflineStatus || m.Status == discord.InvisibleStatus) && !c.Hovered() {
			defer paint.PushOpacity(gtx.Ops, 0.3).Pop()
		}
		return a.memberContext(gtx, m.ID, m.Name, func(gtx layout.Context) layout.Dimensions {
			return a.nameplate(gtx, m.ID, func(gtx layout.Context) layout.Dimensions {
				return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							status := m.Status
							if status == discord.OfflineStatus || status == discord.InvisibleStatus {
								status = ""
							}
							return a.face(gtx, m.ID, m.Avatar, m.Name, 32, status)
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							name := func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.userName(gtx, m.ID, m.Name, 15, color, true, true)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if !m.Owner {
											return layout.Dimensions{}
										}
										return layout.Inset{Left: 5}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, color, font.Normal, 1, "👑") })
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.appBadge(gtx, a.client.User(m.ID).Bot) }),
								)
							}
							act := a.client.Activity(a.guild, m.ID)
							if act.Text == "" || m.Status == discord.OfflineStatus || m.Status == "" {
								return name(gtx)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(name), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.activityLine(gtx, act, "", 12) }))
						}),
					)
				})
			})
		})
	}
	ch, err := a.client.Cabinet.Channel(a.channel)
	invitable := err == nil && ch.Type == discord.GroupDM && len(ch.DMRecipients) < 24
	return material.List(a.theme, &a.memberList).Layout(gtx, len(a.members), func(gtx layout.Context, i int) layout.Dimensions {
		if i > 0 {
			if !invitable || i < len(a.members)-1 {
				return member(gtx, i)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return member(gtx, i) }), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				invite := a.part("members/invite")
				if invite.Clicked(gtx) {
					a.inviting = a.channel
					gtx.Execute(op.InvalidateCmd{})
				}
				return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return clickable(gtx, invite, func(gtx layout.Context) layout.Dimensions {
						bg := rgb(0x2b2c31)
						if invite.Hovered() {
							bg = rgb(0x36373d)
						}
						return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(40))
							return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min = image.Point{}
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "GroupPlusIcon", 20, brightColor) }),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Medium, 1, "Invite to Group DM") }),
								)
							})
						})
					})
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(a.feedView), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return member(gtx, i) }))
	})
}

func (a *App) direct(user discord.UserID) {
	c, session := a.client, a.session
	a.async(func() error {
		id, err := c.DirectMessage(user)
		a.post(func() {
			if err == nil && session == a.session {
				a.jump(client.Target{Channel: id})
				a.refresh()
			}
		})
		return err
	})
}

func (a *App) directTitle(gtx layout.Context, user discord.User, name string) layout.Dimensions {
	click := a.part("header/user")
	if click.Clicked(gtx) {
		a.post(func() { a.openFullProfile(user.ID) })
	}
	act, playing := a.client.Playing(user.ID)
	a.headerTag = user.ID
	width := gtx.Constraints.Max.X
	gtx.Constraints.Min.X = 0
	dims := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.userContext(gtx, &a.headerTag, user.ID, name, func(gtx layout.Context) layout.Dimensions {
				dims := clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.face(gtx, user.ID, client.AvatarURL(user), name, 24, a.client.Presence(user.ID))
						}),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 15, brightColor, font.Bold, 1, name)
						}),
					)
				})
				a.tip(gtx, click, dims.Size, user.Username, false)
				return dims
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !playing {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "GameControllerIcon", 16, playingColor) }),
					layout.Rigid(layout.Spacer{Width: 4}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Normal, 1, act.Name)
					}),
				)
			})
		}),
	)
	dims.Size.X = width
	return dims
}
