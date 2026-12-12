package ui

import (
	"fmt"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"image"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

var statuses = []discord.Status{discord.OnlineStatus, discord.IdleStatus, discord.DoNotDisturbStatus, discord.InvisibleStatus}

type sidebar struct {
	guild                             discord.GuildID
	folders                           []client.Folder
	channels                          []client.Channel
	guildList, chList                 widget.List
	guildClicks                       map[discord.GuildID]*widget.Clickable
	folderClicks                      map[int64]*widget.Clickable
	openFolders                       map[int64]bool
	chClicks                          map[discord.ChannelID]*widget.Clickable
	collapsed                         map[discord.ChannelID]bool
	last                              map[discord.GuildID]discord.ChannelID
	loading, stale                    bool
	findClick, friendsClick, newClick widget.Clickable
	settingsClick, selfClick          widget.Clickable
	inviteClick                       widget.Clickable
	invite                            string
	closeClicks                       map[discord.ChannelID]*widget.Clickable
	guildName, selfName, selfAvatar   string
}

type railItem struct {
	guild     client.Guild
	folder    *client.Folder
	bubble    *client.Bubble
	favorites bool
	divider   bool
}

func (a *App) initSidebar() {
	a.guildList.Axis, a.chList.Axis = layout.Vertical, layout.Vertical
	a.guildClicks, a.chClicks = map[discord.GuildID]*widget.Clickable{}, map[discord.ChannelID]*widget.Clickable{}
	a.folderClicks, a.openFolders = map[int64]*widget.Clickable{}, map[int64]bool{}
	a.collapsed, a.last = map[discord.ChannelID]bool{}, map[discord.GuildID]discord.ChannelID{}
	a.guildName = "Direct Messages"
	a.closeClicks = map[discord.ChannelID]*widget.Clickable{}
	a.videos = map[string]*video{}
}

func (a *App) selectGuild(id discord.GuildID) {
	a.openChannel(0)
	a.favoritesOpen, a.discoverOpen = false, false
	a.guild, a.channels, a.guildName = id, nil, "Direct Messages"
	a.chList.Position = layout.Position{}
	if id.IsValid() {
		if g, err := a.client.Cabinet.Guild(id); err == nil {
			a.guildName = g.Name
		}
		a.client.MemberState.Subscribe(id)
	}
	a.openChannel(a.last[id])
	a.refresh()
	if mobile() {
		a.drawer = true
	}
}

func (a *App) loadJoined() {
	c, guild, session := a.client, a.guild, a.session
	if c == nil || !guild.IsValid() {
		return
	}
	go func() {
		if c.LoadJoined(guild) {
			a.post(func() {
				if session == a.session && a.guild == guild {
					a.refresh()
				}
			})
		}
	}()
}

func (a *App) refresh() {
	a.loadJoined()
	if a.loading {
		a.stale = true
		return
	}
	a.loading = true
	c, guild, session := a.client, a.guild, a.session
	go func() {
		folders, bubbles := c.Folders(), c.Bubbles()
		var channels []client.Channel
		var err error
		if guild.IsValid() {
			channels, err = c.GuildChannels(guild)
		} else {
			channels, err = c.DirectChannels()
		}
		me, meErr := c.Me()
		a.post(func() {
			if session != a.session {
				return
			}
			a.loading, a.folders, a.bubbles = false, folders, bubbles
			if meErr == nil {
				a.selfName, a.selfAvatar = client.UserName(*me), client.AvatarURL(*me)
			}
			if guild == a.guild {
				a.channels = channels
				if guild.IsValid() && !a.channel.IsValid() && !a.recentGuild.IsValid() && !a.boostsGuild.IsValid() {
					a.openDefault()
				}
				if err != nil {
					a.chatError = err.Error()
				}
			}
			if a.stale || guild != a.guild {
				a.stale = false
				a.refresh()
			}
		})
	}()
}

func (a *App) openDefault() {
	open := discord.ChannelID(0)
	for _, ch := range a.channels {
		if ch.Category || ch.Voice {
			continue
		}
		if ch.ID == a.prefs.Last[a.guild] {
			open = ch.ID
			break
		}
		if !open.IsValid() && !ch.Thread && !ch.Forum {
			open = ch.ID
		}
	}
	if open.IsValid() {
		a.openChannel(open)
	}
}

func click[K comparable](m map[K]*widget.Clickable, key K) *widget.Clickable {
	if m[key] == nil {
		m[key] = new(widget.Clickable)
	}
	return m[key]
}

func (a *App) rail() []railItem {
	items := []railItem{{guild: client.Guild{Name: "D M"}}}
	if !a.prefs.HideFavorites {
		items = append(items, railItem{favorites: true})
	}
	for i := range a.bubbles {
		items = append(items, railItem{bubble: &a.bubbles[i]})
	}
	items = append(items, railItem{divider: true})
	for i := range a.folders {
		f := &a.folders[i]
		if f.ID == 0 || len(f.Guilds) == 0 {
			for _, g := range f.Guilds {
				items = append(items, railItem{guild: g})
			}
			continue
		}
		items = append(items, railItem{folder: f})
		if a.openFolders[f.ID] {
			for _, g := range f.Guilds {
				items = append(items, railItem{guild: g})
			}
		}
	}
	return items
}

func (a *App) leftView(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Dp(72+a.sideWidth()), gtx.Constraints.Max.Y)
	gtx.Constraints = layout.Exact(size)
	fill(gtx, railColor, size, 0)
	panel := gtx.Dp(70)
	if a.call != nil {
		panel = gtx.Dp(122)
	}
	body := gtx
	body.Constraints = layout.Exact(image.Pt(size.X, size.Y-panel))
	layout.Flex{}.Layout(body, layout.Rigid(a.guildRail), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		if a.favoritesOpen {
			return a.favoriteColumn(gtx)
		}
		if a.discoverOpen {
			return a.discoverColumn(gtx)
		}
		return a.channelColumn(gtx)
	}))
	defer op.Offset(image.Pt(gtx.Dp(8), size.Y-panel+gtx.Dp(4))).Push(gtx.Ops).Pop()
	card := gtx
	card.Constraints = layout.Exact(image.Pt(size.X-gtx.Dp(16), panel-gtx.Dp(12)))
	a.userPanel(card)
	offset := op.Offset(image.Pt(-gtx.Dp(8), -(size.Y - panel + gtx.Dp(4)))).Push(gtx.Ops)
	a.sideHandle(gtx, size.X, size.Y)
	offset.Pop()
	return layout.Dimensions{Size: size}
}

func (a *App) guildRail(gtx layout.Context) layout.Dimensions {
	items := a.rail()
	return column(gtx, 72, railColor, func(gtx layout.Context) layout.Dimensions {
		a.folderPill(gtx, items)
		return a.guildList.List.Layout(gtx, len(items)+2, func(gtx layout.Context, i int) layout.Dimensions {
			if i == len(items) {
				if a.joinClick.Clicked(gtx) {
					a.post(a.joinDialog)
				}
				return layout.Inset{Left: 16, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					dims := railButton(gtx, &a.joinClick, iconPlus, false)
					a.railTip(gtx, &a.joinClick, dims.Size, "Add a Server")
					return dims
				})
			}
			if i == len(items)+1 {
				if a.discoverClick.Clicked(gtx) {
					a.post(a.openDiscover)
				}
				marker := unit.Dp(0)
				if a.discoverOpen {
					marker = 36
				}
				return a.railSlot(gtx, &a.discoverClick, marker, 0, "Discover", func(gtx layout.Context) layout.Dimensions {
					return railTile(gtx, iconQuest, a.discoverOpen || a.discoverClick.Hovered())
				})
			}
			if items[i].divider {
				defer op.Offset(image.Pt(gtx.Dp(20), 0)).Push(gtx.Ops).Pop()
				line := op.Offset(image.Pt(0, gtx.Dp(2))).Push(gtx.Ops)
				fill(gtx, activeColor, image.Pt(gtx.Dp(32), gtx.Dp(2)), gtx.Dp(1))
				line.Pop()
				return layout.Dimensions{Size: image.Pt(gtx.Dp(52), gtx.Dp(14))}
			}
			if items[i].favorites {
				if a.favoriteClick.Clicked(gtx) {
					a.post(a.openFavorites)
				}
				marker, bg := unit.Dp(0), sideColor
				if a.favoritesOpen {
					marker, bg = 36, accentColor
				}
				for {
					e, ok := gtx.Event(pointer.Filter{Target: &a.favoriteContext, Kinds: pointer.Press})
					if !ok {
						break
					}
					if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
						a.favoriteContext, a.favoriteAt = true, a.mouse
						gtx.Execute(op.InvalidateCmd{})
					}
				}
				defer clip.Rect{Max: image.Pt(gtx.Dp(72), gtx.Dp(48))}.Push(gtx.Ops).Pop()
				defer pointer.PassOp{}.Push(gtx.Ops).Pop()
				event.Op(gtx.Ops, &a.favoriteContext)
				return a.railSlot(gtx, &a.favoriteClick, marker, 0, "Favorites", func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(40), gtx.Dp(40))
					fill(gtx, bg, size, gtx.Dp(12))
					defer op.Offset(image.Pt(gtx.Dp(9), gtx.Dp(9))).Push(gtx.Ops).Pop()
					gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(22), gtx.Dp(22)))
					iconStar.Layout(gtx, brightColor)
					return layout.Dimensions{Size: size}
				})
			}
			if b := items[i].bubble; b != nil {
				c := a.part("bubble/" + b.ID.String())
				if c.Clicked(gtx) {
					a.post(func() {
						from := place{a.guild, a.channel}
						if a.guild.IsValid() || a.favoritesOpen || a.discoverOpen {
							a.selectGuild(0)
						}
						a.openChannel(b.ID)
						a.visit(from)
					})
				}
				return a.railSlot(gtx, c, 8, b.Count, b.Name, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, b.Icon, b.Name, 40, 20) })
			}
			if items[i].folder != nil {
				f := items[i].folder
				return a.secondary(gtx, a.part(fmt.Sprint("folder/", f.ID)), target{folder: f.ID}, func(gtx layout.Context) layout.Dimensions { return a.folderIcon(gtx, f) })
			}
			g := items[i].guild
			c := click(a.guildClicks, g.ID)
			if c.Clicked(gtx) {
				a.post(func() {
					from := place{a.guild, a.channel}
					if g.ID != a.guild || a.favoritesOpen || a.discoverOpen {
						a.selectGuild(g.ID)
					} else if !g.ID.IsValid() {
						a.openChannel(0)
					}
					a.visit(from)
				})
			}
			radius, marker := unit.Dp(20), unit.Dp(0)
			here := g.ID == a.guild && !a.favoritesOpen && !a.discoverOpen
			if here || c.Hovered() {
				radius = 14
			}
			switch {
			case here:
				marker = 36
			case c.Hovered():
				marker = 20
			case g.Unread:
				marker = 8
			}
			slot := func(gtx layout.Context) layout.Dimensions {
				return a.railSlot(gtx, c, marker, g.Count, g.Name, func(gtx layout.Context) layout.Dimensions {
					if !g.ID.IsValid() {
						return logo(gtx, 40)
					}
					return a.avatar(gtx, g.Icon, g.Name, 40, radius*5/6)
				})
			}
			if !g.ID.IsValid() {
				return slot(gtx)
			}
			return a.secondary(gtx, c, target{guild: g.ID, name: g.Name}, slot)
		})
	})
}

func (a *App) folderIcon(gtx layout.Context, f *client.Folder) layout.Dimensions {
	c := click(a.folderClicks, f.ID)
	if c.Clicked(gtx) {
		a.openFolders[f.ID] = !a.openFolders[f.ID]
		gtx.Execute(op.InvalidateCmd{})
	}
	unread, count := false, 0
	for _, g := range f.Guilds {
		unread, count = unread || g.Unread, count+g.Count
	}
	marker := unit.Dp(0)
	if unread && !a.openFolders[f.ID] {
		marker = 8
	}
	color := accentColor
	if f.Color != 0 {
		color = rgb(f.Color)
	}
	if a.openFolders[f.ID] {
		count = 0
	}
	name := f.Name
	if name == "" {
		var names []string
		for _, g := range f.Guilds {
			names = append(names, g.Name)
		}
		name = strings.Join(names, ", ")
	}
	if a.openFolders[f.ID] && f.Name == "" {
		name = "Server Folder"
	}
	return a.railSlot(gtx, c, marker, count, name, func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(gtx.Dp(40), gtx.Dp(40))
		if a.openFolders[f.ID] {
			defer op.Offset(image.Pt(gtx.Dp(9), gtx.Dp(9))).Push(gtx.Ops).Pop()
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(22), gtx.Dp(22)))
			iconFolder.Layout(gtx, color)
			return layout.Dimensions{Size: size}
		}
		color.A = 80
		fill(gtx, color, size, gtx.Dp(12))
		for i, g := range f.Guilds[:min(len(f.Guilds), 4)] {
			offset := op.Offset(image.Pt(gtx.Dp(unit.Dp(4+17*(i%2))), gtx.Dp(unit.Dp(4+17*(i/2))))).Push(gtx.Ops)
			a.avatar(gtx, g.Icon, g.Name, 15, 7)
			offset.Pop()
		}
		return layout.Dimensions{Size: size}
	})
}

func railTile(gtx layout.Context, i *widget.Icon, active bool) layout.Dimensions {
	size, bg := image.Pt(gtx.Dp(40), gtx.Dp(40)), sideColor
	if active {
		bg = accentColor
	}
	fill(gtx, bg, size, gtx.Dp(12))
	defer op.Offset(image.Pt(gtx.Dp(9), gtx.Dp(9))).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(22), gtx.Dp(22)))
	i.Layout(gtx, brightColor)
	return layout.Dimensions{Size: size}
}

func railButton(gtx layout.Context, c *widget.Clickable, i *widget.Icon, active bool) layout.Dimensions {
	return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions { return railTile(gtx, i, active || c.Hovered()) })
}

func (a *App) railSlot(gtx layout.Context, c *widget.Clickable, marker unit.Dp, count int, name string, w layout.Widget) layout.Dimensions {
	return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		if marker > 0 {
			offset := op.Offset(image.Pt(-gtx.Dp(4), (gtx.Dp(40)-gtx.Dp(marker))/2)).Push(gtx.Ops)
			fill(gtx, brightColor, image.Pt(gtx.Dp(8), gtx.Dp(marker)), gtx.Dp(4))
			offset.Pop()
		}
		defer op.Offset(image.Pt(gtx.Dp(16), 0)).Push(gtx.Ops).Pop()
		dims := clickable(gtx, c, w)
		a.railTip(gtx, c, dims.Size, name)
		if count > 0 {
			label := strconv.Itoa(min(count, 99))
			width := gtx.Dp(unit.Dp(12 + 6*len(label)))
			defer op.Offset(image.Pt(gtx.Dp(43)-width, gtx.Dp(23))).Push(gtx.Ops).Pop()
			fill(gtx, railColor, image.Pt(width+gtx.Dp(2), gtx.Dp(20)), gtx.Dp(10))
			inner := op.Offset(image.Pt(gtx.Dp(2), gtx.Dp(2))).Push(gtx.Ops)
			fill(gtx, alertColor, image.Pt(width-gtx.Dp(2), gtx.Dp(16)), gtx.Dp(8))
			local := gtx
			local.Constraints = layout.Exact(image.Pt(width-gtx.Dp(2), gtx.Dp(16)))
			layout.Center.Layout(local, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 11, brightColor, font.Bold, 1, label)
			})
			inner.Pop()
		}
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, dims.Size.Y)}
	})
}

func (a *App) channelColumn(gtx layout.Context) layout.Dimensions {
	var visible []client.Channel
	var category discord.ChannelID
	for _, ch := range a.channels {
		if ch.Category {
			category = ch.ID
		}
		if ch.Category || !a.collapsed[category] || ch.ID == a.channel || ch.Mentions {
			visible = append(visible, ch)
		}
	}
	return column(gtx, a.sideWidth(), railColor, func(gtx layout.Context) layout.Dimensions {
		corner := gtx.Dp(12)
		func() {
			defer op.Offset(image.Pt(0, corner)).Push(gtx.Ops).Pop()
			fill(gtx, dividerColor, image.Pt(1, gtx.Constraints.Max.Y-corner), 0)
		}()
		func() {
			defer op.Offset(image.Pt(corner, 0)).Push(gtx.Ops).Pop()
			fill(gtx, dividerColor, image.Pt(gtx.Constraints.Max.X-corner, 1), 0)
		}()
		squircleCorner(gtx, corner, dividerColor)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.guild.IsValid() {
					return a.guildHeader(gtx)
				}
				return a.directHeader(gtx)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				const lead = 1
				return a.chList.List.Layout(gtx, len(visible)+lead, func(gtx layout.Context, i int) layout.Dimensions {
					if i < lead {
						if !a.guild.IsValid() {
							return a.directRows(gtx)
						}
						return a.guildRows(gtx)
					}
					i -= lead
					ch := visible[i]
					if !a.guild.IsValid() {
						return a.channelRow(gtx, ch)
					}
					return a.secondary(gtx, a.part("menu/"+ch.ID.String()), target{channel: ch.ID, name: ch.Name, category: ch.Category, thread: ch.Thread}, func(gtx layout.Context) layout.Dimensions { return a.channelRow(gtx, ch) })
				})
			}),
		)
	})
}

func (a *App) directHeader(gtx layout.Context) layout.Dimensions {
	if a.findClick.Clicked(gtx) || a.newClick.Clicked(gtx) {
		a.post(a.openSwitcher)
	}
	if a.friendsClick.Clicked(gtx) {
		a.post(func() {
			from := place{a.guild, a.channel}
			a.openChannel(0)
			a.visit(from)
			if mobile() {
				a.drawer = false
			}
		})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, &a.findClick, func(gtx layout.Context) layout.Dimensions {
						return background(gtx, inputColor, 8, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(32))
							return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min = image.Point{}
								return a.label(gtx, 13, textColor, font.Medium, 1, "Find or start a conversation")
							})
						})
					})
				})
			})
		}),
	)
}

func (a *App) directRows(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.row(gtx, &a.friendsClick, a.channel == 0, func(gtx layout.Context) layout.Dimensions {
				if a.compactSide() {
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "FriendsIcon", 22, textColor) })
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return glyph(gtx, "FriendsIcon", 22, textColor)
					}),
					layout.Rigid(layout.Spacer{Width: 14}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, textColor, font.Medium, 1, "Friends")
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !a.prefs.ShowStore {
				return layout.Dimensions{}
			}
			return a.linkRow(gtx, &a.storeClicks[0], nil, "Nitro Home", "https://discord.com/store")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !a.prefs.ShowStore {
				return layout.Dimensions{}
			}
			return a.linkRow(gtx, &a.storeClicks[1], iconShop, "Shop", "https://discord.com/shop")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !a.prefs.ShowStore {
				return layout.Dimensions{}
			}
			return a.linkRow(gtx, &a.storeClicks[2], iconQuest, "Quests", "https://discord.com/quest-home")
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Constraints.Max.X, 1)
				fill(gtx, dividerColor, size, 0)
				return layout.Dimensions{Size: size}
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if a.compactSide() {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 12, Left: 18, Right: 8, Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, mutedColor, font.Medium, 1, "Direct Messages")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return iconButton(gtx, &a.newClick, iconPlus, image.Pt(gtx.Dp(22), gtx.Dp(22)), 16, railColor, false)
					}),
				)
			})
		}),
	)
}

func (a *App) channelRow(gtx layout.Context, ch client.Channel) layout.Dimensions {
	c := click(a.chClicks, ch.ID)
	closing := click(a.closeClicks, ch.ID)
	clicked := c.Clicked(gtx)
	if closing.Clicked(gtx) {
		clicked = false
		if t := (target{channel: ch.ID, name: ch.Name, group: ch.Group}); ch.Group {
			a.post(func() { a.askLeave(t) })
		} else {
			a.post(func() { a.leave(t, false) })
		}
	}
	if clicked {
		if ch.Category {
			a.collapsed[ch.ID] = !a.collapsed[ch.ID]
			gtx.Execute(op.InvalidateCmd{})
		} else {
			a.post(func() {
				if ch.Voice {
					a.joinCall(ch.ID, ch.Name, false)
				}
				if a.ctrl && a.tabsOn() && !ch.Voice && !ch.Category {
					a.tabOpen(place{a.guild, ch.ID}, false)
					return
				}
				if ch.ID == a.channel {
					return
				}
				from := place{a.guild, a.channel}
				a.openChannel(ch.ID)
				a.visit(from)
			})
		}
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	if ch.Category {
		arrow := iconDown
		if a.collapsed[ch.ID] {
			arrow = iconRight
		}
		return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 18, Bottom: 4, Left: 16, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Constraints.Max.X-gtx.Dp(20), gtx.Constraints.Max.Y)}
						return a.label(gtx, 13, mutedColor, font.Medium, 1, strings.TrimSpace(ch.Name))
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(16), gtx.Dp(16)))
						return arrow.Layout(gtx, mutedColor)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !a.client.CanManage(ch.ID) {
							return layout.Dimensions{}
						}
						return a.smallButton(gtx, "category/add/"+ch.ID.String(), "PlusLargeIcon", "Create Channel", func() { a.createDialog(ch) })
					}),
				)
			})
		})
	}
	fg, weight := mutedColor, font.Medium
	if ch.Unread {
		fg, weight = brightColor, font.Bold
	}
	if ch.ID == a.channel {
		fg = brightColor
	}
	badge := func(gtx layout.Context) layout.Dimensions {
		if !ch.Mentions || !a.guild.IsValid() {
			return layout.Dimensions{}
		}
		return dot(gtx, alertColor, 10)
	}
	row := func(gtx layout.Context) layout.Dimensions {
		if (ch.Unread || ch.Mentions) && !a.guild.IsValid() {
			defer func() {
				defer op.Offset(image.Pt(-gtx.Dp(4), gtx.Dp(19))).Push(gtx.Ops).Pop()
				fill(gtx, brightColor, image.Pt(gtx.Dp(8), gtx.Dp(8)), gtx.Dp(4))
			}()
		}
		if ch.Unread && a.guild.IsValid() {
			offset := op.Offset(image.Pt(-gtx.Dp(4), gtx.Dp(14))).Push(gtx.Ops)
			fill(gtx, brightColor, image.Pt(gtx.Dp(8), gtx.Dp(8)), gtx.Dp(4))
			offset.Pop()
		}
		pad := unit.Dp(6)
		if ch.Icon == "" {
			pad = 8
		}
		if a.compactSide() && ch.Icon != "" {
			return a.paddedRow(gtx, c, ch.ID == a.channel, 6, func(gtx layout.Context) layout.Dimensions {
				dims := layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if ch.Group {
						return a.avatar(gtx, ch.Icon, ch.Name, 32, 16)
					}
					return a.face(gtx, ch.User, ch.Icon, ch.Name, 32, ch.Status)
				})
				a.tip(gtx, c, dims.Size, ch.Name, false)
				return dims
			})
		}
		return a.paddedRow(gtx, c, ch.ID == a.channel, pad, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if ch.Icon != "" {
						return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							var dims layout.Dimensions
							typing, status := a.someoneTyping(gtx, ch.ID), ch.Status
							if typing {
								status = ""
							}
							if ch.Group {
								dims = a.avatar(gtx, ch.Icon, ch.Name, 32, 16)
							} else {
								dims = a.face(gtx, ch.User, ch.Icon, ch.Name, 32, status)
							}
							if typing {
								a.typingBadge(gtx, dims.Size, ch.Status)
							}
							return dims
						})
					}
					return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						if ch.Thread {
							return threadElbow(gtx)
						}
						return channelIcon(gtx, ch, fg)
					})
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if ch.Subtitle != "" {
						return a.twoLines(gtx, ch.Name, ch.Subtitle, fg)
					}
					if ch.User.IsValid() {
						name := func(gtx layout.Context) layout.Dimensions {
							return a.userName(gtx, ch.User, ch.Name, 15, fg, true, c.Hovered() || closing.Hovered())
						}
						if ch.Activity.Text == "" {
							return name(gtx)
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(name), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.activityLine(gtx, ch.Activity, "", 12) }))
					}
					return a.label(gtx, 16, fg, weight, 1, ch.Name)
				}),
				layout.Rigid(badge),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !a.guild.IsValid() || ch.ID != a.channel && !c.Hovered() {
						return layout.Dimensions{}
					}
					return a.channelButtons(gtx, ch)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if a.guild.IsValid() || !c.Hovered() && !closing.Hovered() {
						return layout.Dimensions{}
					}
					return iconButton(gtx, closing, iconClose, image.Pt(gtx.Dp(20), gtx.Dp(20)), 16, activeColor, false)
				}),
			)
		})
	}
	if !a.guild.IsValid() {
		plain := row
		row = func(gtx layout.Context) layout.Dimensions {
			return a.secondary(gtx, closing, target{channel: ch.ID, name: ch.Name, group: ch.Group}, func(gtx layout.Context) layout.Dimensions {
				if !c.Hovered() && !closing.Hovered() {
					return plain(gtx)
				}
				return a.nameplate(gtx, ch.User, plain)
			})
		}
	}
	parts := []layout.FlexChild{layout.Rigid(row)}
	for _, m := range ch.Connected {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 44, Top: 2, Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, m.Avatar, m.Name, 22, 11) }),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, mutedColor, font.Medium, 1, m.Name)
					}),
				)
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
}

func (a *App) userPanel(gtx layout.Context) layout.Dimensions {
	if a.selfClick.Clicked(gtx) {
		a.post(func() {
			a.closeOverlay()
			a.popout = true
			a.loadAccount()
		})
	}
	if a.settingsClick.Clicked(gtx) {
		a.post(func() { a.openSettings(pageAccount) })
		gtx.Execute(op.InvalidateCmd{})
	}
	status := a.client.Status()
	name := "Invisible"
	for i, s := range statuses {
		if s == status {
			name = statusNames[i]
		}
	}
	size := gtx.Constraints.Max
	fill(gtx, dividerColor, size, gtx.Dp(8))
	inner := op.Offset(image.Pt(1, 1)).Push(gtx.Ops)
	fill(gtx, sideColor, size.Sub(image.Pt(2, 2)), gtx.Dp(7))
	inner.Pop()
	user := func(gtx layout.Context) layout.Dimensions {
		parts := []layout.FlexChild{
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, &a.selfClick, func(gtx layout.Context) layout.Dimensions {
					var me discord.UserID
					if u, err := a.client.Cabinet.Me(); err == nil {
						me = u.ID
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.face(gtx, me, a.selfAvatar, a.selfName, 36, status)
						}),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.userName(gtx, me, a.selfName, 15, brightColor, false, true)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if a.call != nil && !a.client.InGuild(discord.ChannelID(a.call.Channel())) {
										return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return glyph(gtx, "PhoneCallIcon", 12, statusColor(discord.OnlineStatus))
											}),
											layout.Rigid(layout.Spacer{Width: 4}.Layout),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 12, mutedColor, font.Normal, 1, "In a call")
											}),
										)
									}
									return a.activityLine(gtx, a.client.Activity(0, me), name, 12)
								}),
							)
						}),
					)
				})
			}),
		}
		parts = append(append(parts, a.voiceButtons(gtx)...), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return iconButton(gtx, &a.settingsClick, iconSettings, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, activeColor, false)
		}))
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	}
	return layout.UniformInset(9).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		if a.call == nil {
			return user(gtx)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.callBar),
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(user),
		)
	})
}
