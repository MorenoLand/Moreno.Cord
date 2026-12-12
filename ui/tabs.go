package ui

import (
	"image"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const maxTabs, tabHistory = 9, 50

type channelTab struct {
	id      int
	pinned  bool
	entries []place
	index   int
}

func (t *channelTab) at() place { return t.entries[t.index] }

type savedTab struct {
	Guild   discord.GuildID
	Channel discord.ChannelID
	Pinned  bool
}

type tabbing struct {
	tabList   []channelTab
	tabActive int
	tabNext   int
	tabOpener struct {
		tab, opener int
		survives    bool
	}
	tabClosed []place
	tabSaved  string
	tabDrag   struct {
		id       int
		start    int
		offset   int
		moved    bool
		settling bool
		onClose  bool
	}
	tabTags    map[int]*int
	ctrl       bool
	tabHot     int
	tabPos     int
	tabPicking bool
	tabQuery   widget.Editor
	tabResults widget.List
	tabScrim   widget.Clickable
}

type tabSave struct {
	User   discord.UserID
	Tabs   []savedTab
	Active int
}

func (a *App) tabsOn() bool { return a.prefs.Tabs && a.client != nil }

func (a *App) tabNow() place { return place{a.guild, a.channel} }

func (a *App) activeTab() *channelTab {
	for i := range a.tabList {
		if a.tabList[i].id == a.tabActive {
			return &a.tabList[i]
		}
	}
	return nil
}

func (a *App) newTabID() int {
	a.tabNext++
	return a.tabNext
}

func (a *App) tabLabel(p place) (name, icon string, voice bool) {
	name = "Friends"
	if g, err := a.client.Cabinet.Guild(p.guild); err == nil && p.guild.IsValid() {
		if g.Icon != "" {
			icon = g.IconURLWithType(discord.PNGImage) + "?size=64"
		} else if !p.channel.IsValid() {
			name = g.Name
		}
	}
	if p.channel.IsValid() {
		name = "unknown"
		if ch, err := a.client.Cabinet.Channel(p.channel); err == nil {
			name, voice = a.client.DirectName(ch), ch.Type == discord.GuildVoice || ch.Type == discord.GuildStageVoice
			if ch.Type == discord.GroupDM && ch.Icon != "" {
				icon = ch.IconURL() + "?size=80"
			} else if !ch.GuildID.IsValid() && len(ch.DMRecipients) > 0 {
				icon = client.AvatarURL(ch.DMRecipients[0])
			}
		}
	}
	return name, icon, voice
}

func (a *App) syncTabs() {
	if len(a.tabList) == 0 {
		a.restoreTabs()
	}
	if t := a.activeTab(); t != nil && t.at() != a.tabNow() {
		a.tabNavigate(t, a.tabNow())
	}
	a.saveTabs()
}

func (a *App) restoreTabs() {
	me, err := a.client.Cabinet.Me()
	saved := a.prefs.TabStore
	if err == nil && saved.User == me.ID {
		for _, s := range saved.Tabs {
			a.tabList = append(a.tabList, channelTab{id: a.newTabID(), pinned: s.Pinned, entries: []place{{s.Guild, s.Channel}}})
		}
		if saved.Active >= 0 && saved.Active < len(a.tabList) {
			a.tabActive = a.tabList[saved.Active].id
			if p := a.tabList[saved.Active].at(); p != a.tabNow() {
				a.post(func() { a.restore(p) })
			}
			return
		}
	}
	a.tabList = []channelTab{{id: a.newTabID(), entries: []place{a.tabNow()}}}
	a.tabActive = a.tabList[0].id
}

func (a *App) saveTabs() {
	me, err := a.client.Cabinet.Me()
	if err != nil {
		return
	}
	store := tabSave{User: me.ID}
	for i, t := range a.tabList {
		store.Tabs = append(store.Tabs, savedTab{t.at().guild, t.at().channel, t.pinned})
		if t.id == a.tabActive {
			store.Active = i
		}
	}
	sig := strconv.Itoa(len(store.Tabs)) + ":" + strconv.Itoa(store.Active)
	for _, s := range store.Tabs {
		sig += "," + s.Guild.String() + "/" + s.Channel.String() + strconv.FormatBool(s.Pinned)
	}
	if sig != a.tabSaved {
		a.tabSaved, a.prefs.TabStore = sig, store
		a.prefs.save()
	}
}

func (a *App) restore(p place) {
	if p.guild != a.guild {
		a.selectGuild(p.guild)
	}
	if p.channel != a.channel {
		a.openChannel(p.channel)
	}
}

func (a *App) tabUsed(p place) {
	if !p.channel.IsValid() {
		return
	}
	if a.prefs.TabUses == nil {
		a.prefs.TabUses = map[discord.ChannelID]int{}
	}
	a.prefs.TabUses[p.channel]++
	a.tabClosed = slices.DeleteFunc(a.tabClosed, func(c place) bool { return c.channel == p.channel })
}

func (a *App) tabPush(t *channelTab, p place) {
	entries := append(slices.Clone(t.entries[:t.index+1]), p)
	if len(entries) > tabHistory {
		entries = entries[len(entries)-tabHistory:]
	}
	t.entries, t.index = entries, len(entries)-1
	a.tabUsed(p)
}

func (a *App) tabNavigate(t *channelTab, p place) {
	if !t.pinned {
		a.tabPush(t, p)
		return
	}
	for i := range a.tabList {
		if a.tabList[i].at() == p {
			a.tabActive = a.tabList[i].id
			return
		}
	}
	if len(a.tabList) >= maxTabs {
		t.pinned = false
		a.tabOrder()
		a.tabPush(t, p)
		return
	}
	from := t.id
	a.tabOpen(p, false)
	a.tabOpener.tab, a.tabOpener.opener, a.tabOpener.survives = a.tabActive, from, true
}

func (a *App) tabOrder() {
	sort.SliceStable(a.tabList, func(i, j int) bool { return a.tabList[i].pinned && !a.tabList[j].pinned })
}

func (a *App) tabOpen(p place, background bool) {
	if len(a.tabList) >= maxTabs {
		return
	}
	a.syncTabs()
	src := a.activeTab()
	tab := channelTab{id: a.newTabID()}
	if src != nil {
		from := max(src.index-10, 0)
		tab.entries = slices.Clone(src.entries[from : src.index+1])
	}
	if len(tab.entries) == 0 || tab.entries[len(tab.entries)-1] != p {
		tab.entries = append(tab.entries, p)
	}
	tab.index = len(tab.entries) - 1
	a.tabList = append(a.tabList, tab)
	a.tabUsed(p)
	if background {
		return
	}
	if src != nil {
		a.tabOpener.tab, a.tabOpener.opener, a.tabOpener.survives = tab.id, src.id, false
	}
	a.tabActive = tab.id
	a.restore(p)
}

func (a *App) tabSwitch(id int) {
	if id == a.tabActive {
		return
	}
	for i := range a.tabList {
		if a.tabList[i].id == id {
			if o := a.tabOpener; o.tab != 0 {
				cur := a.tabActive == o.tab
				if !(cur && id == o.opener && o.survives || !cur && a.tabActive == o.opener && id == o.tab) {
					a.tabOpener.tab = 0
				}
			}
			a.tabActive = id
			a.restore(a.tabList[i].at())
			return
		}
	}
}

func (a *App) tabClose(id int) {
	at := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id })
	if at < 0 || len(a.tabList) == 1 {
		return
	}
	closing := a.tabList[at]
	var next int
	if id == a.tabActive {
		link := 0
		switch o := a.tabOpener; {
		case o.tab == id:
			link = o.opener
		case o.opener == id:
			link = o.tab
		}
		order := append(slices.Clone(a.tabList[at+1:]), reverse(a.tabList[:at])...)
		next = order[0].id
		for _, t := range order {
			if t.id == link {
				next = t.id
			}
		}
	}
	a.tabList = slices.Delete(a.tabList, at, at+1)
	a.tabForget(closing)
	if next != 0 {
		a.tabActive = next
		a.restore(a.activeTab().at())
	}
}

func reverse(list []channelTab) []channelTab {
	out := slices.Clone(list)
	slices.Reverse(out)
	return out
}

func (a *App) tabForget(t channelTab) {
	if p := t.at(); p.channel.IsValid() {
		a.tabClosed = append([]place{p}, slices.DeleteFunc(a.tabClosed, func(c place) bool { return c.channel == p.channel })...)
		a.tabClosed = a.tabClosed[:min(len(a.tabClosed), 10)]
	}
	if a.tabOpener.tab == t.id || a.tabOpener.opener == t.id {
		a.tabOpener.tab = 0
	}
}

func (a *App) tabCloseMany(id int, right bool) {
	at := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id })
	if at < 0 {
		return
	}
	var keep []channelTab
	for i, t := range a.tabList {
		if t.pinned || i == at || right && i < at {
			keep = append(keep, t)
			continue
		}
		a.tabForget(t)
	}
	a.tabList = keep
	if !slices.ContainsFunc(keep, func(t channelTab) bool { return t.id == a.tabActive }) {
		a.tabActive = id
		a.restore(a.activeTab().at())
	}
}

func (a *App) tabClosable(id int, right bool) int {
	at, n := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id }), 0
	for i, t := range a.tabList {
		if !t.pinned && i != at && (!right || i > at) {
			n++
		}
	}
	return n
}

func (a *App) tabPin(id int, pinned bool) {
	for i := range a.tabList {
		if a.tabList[i].id == id && a.tabList[i].pinned != pinned {
			t := a.tabList[i]
			t.pinned = pinned
			rest := slices.Delete(slices.Clone(a.tabList), i, i+1)
			count := 0
			for _, o := range rest {
				if o.pinned {
					count++
				}
			}
			a.tabList = append(rest[:count], append([]channelTab{t}, rest[count:]...)...)
			return
		}
	}
}

func (a *App) tabMove(id, to int) {
	from := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id })
	if from < 0 {
		return
	}
	pinned := 0
	for _, t := range a.tabList {
		if t.pinned {
			pinned++
		}
	}
	lo, hi := pinned, len(a.tabList)-1
	if a.tabList[from].pinned {
		lo, hi = 0, pinned-1
	}
	to = max(lo, min(to, hi))
	if to == from {
		return
	}
	t := a.tabList[from]
	rest := slices.Delete(slices.Clone(a.tabList), from, from+1)
	a.tabList = slices.Insert(rest, to, t)
}

func (a *App) tabStep(d int) {
	if t := a.activeTab(); t != nil && t.index+d >= 0 && t.index+d < len(t.entries) {
		t.index += d
		a.tabOpener.tab = 0
		a.restore(t.at())
	}
}

func (a *App) tabCycle(d int) {
	if at := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == a.tabActive }); at >= 0 && len(a.tabList) > 1 {
		a.tabSwitch(a.tabList[(at+d+len(a.tabList))%len(a.tabList)].id)
	}
}

func (a *App) canTabBack() bool {
	t := a.activeTab()
	return t != nil && t.index > 0
}

func (a *App) canTabForward() bool {
	t := a.activeTab()
	return t != nil && t.index < len(t.entries)-1
}

func (a *App) openPicker() {
	a.tabPicking = true
	a.tabQuery.SingleLine = true
	a.tabQuery.SetText("")
	a.tabResults.Axis = layout.Vertical
	a.grab = true
}

func (a *App) tabStrip(gtx layout.Context) layout.Dimensions {
	a.syncTabs()
	size := gtx.Constraints.Max
	gap := gtx.Dp(8)
	search, plus := a.part("tabs/search"), a.part("tabs/new")
	if search.Clicked(gtx) {
		a.post(a.openSwitcher)
	}
	if plus.Clicked(gtx) && len(a.tabList) < maxTabs {
		a.post(func() {
			if a.tabPicking {
				a.tabPicking = false
			} else {
				a.openPicker()
			}
		})
	}
	var parts []layout.FlexChild
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, search, func(gtx layout.Context) layout.Dimensions {
			box := image.Pt(gtx.Dp(36), size.Y)
			if search.Hovered() {
				fill(gtx, hoverColor, box, 0)
			}
			gtx.Constraints = layout.Exact(box)
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MagnifyingGlassIcon", 18, mutedColor) })
		})
	}))
	room := size.X - gtx.Dp(36+32+48) - gap
	count := len(a.tabList)
	each := min(gtx.Dp(240), (room-gap*(count-1))/max(count, 1))
	for i := range a.tabList {
		id := a.tabList[i].id
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(each+gap, size.Y))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.tabItem(gtx, id, i, image.Pt(each, gtx.Dp(32)))
			})
		}))
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		box := image.Pt(gtx.Dp(32), size.Y)
		gtx.Constraints = layout.Exact(box)
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(28), gtx.Dp(28)))
			if len(a.tabList) >= maxTabs {
				gtx = gtx.Disabled()
			}
			return clickable(gtx, plus, func(gtx layout.Context) layout.Dimensions {
				if plus.Hovered() || a.tabPicking {
					fill(gtx, hoverColor, gtx.Constraints.Max, gtx.Dp(6))
				}
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "PlusLargeIcon", 16, mutedColor) })
			})
		})
	}))
	parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		area := gtx.Constraints.Max
		defer clip.Rect{Max: area}.Push(gtx.Ops).Pop()
		system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
		return layout.Dimensions{Size: area}
	}))
	layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	return layout.Dimensions{Size: size}
}

func (a *App) tabItem(gtx layout.Context, id, index int, box image.Point) layout.Dimensions {
	t := a.tabList[index]
	name, icon, voice := a.tabLabel(t.at())
	active := id == a.tabActive
	a.tabPointer(gtx, id, box)
	hot := a.tabHot == id
	overX := hot && a.tabPos >= box.X-gtx.Dp(28)
	gtx.Constraints = layout.Exact(box)
	if a.tabDrag.id == id && a.tabDrag.moved {
		defer op.Offset(image.Pt(a.tabDrag.offset, 0)).Push(gtx.Ops).Pop()
	}
	dims := func(gtx layout.Context) layout.Dimensions {
		switch {
		case active:
			fill(gtx, menuEdge, box, gtx.Dp(6))
			defer op.Offset(image.Pt(gtx.Dp(1), gtx.Dp(1))).Push(gtx.Ops).Pop()
			fill(gtx, rgb(0x2b2d31), box.Sub(image.Pt(gtx.Dp(2), gtx.Dp(2))), gtx.Dp(5))
			defer op.Offset(image.Pt(-gtx.Dp(1), -gtx.Dp(1))).Push(gtx.Ops).Pop()
		case hot:
			fill(gtx, hoverColor, box, gtx.Dp(6))
		}
		return layout.Inset{Left: 8, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = box.Y
			return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.tabRow(gtx, t, name, icon, voice, active, hot, overX, box.X)
			})
		})
	}(gtx)
	if index > 0 && !active && !hot && a.tabList[index-1].id != a.tabActive {
		defer op.Offset(image.Pt(-gtx.Dp(4), (box.Y-gtx.Dp(24))/2)).Push(gtx.Ops).Pop()
		fill(gtx, dividerColor, image.Pt(1, gtx.Dp(24)), 0)
	}
	return dims
}

func (a *App) tabRow(gtx layout.Context, t channelTab, name, icon string, voice, active, hot, overX bool, wide int) layout.Dimensions {
	{
		{
			fg := mutedColor
			if active || hot {
				fg = brightColor
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					switch {
					case t.pinned:
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "PinIcon", 16, fg) })
					case icon != "":
						radius := unit.Dp(4)
						if t.at().guild == 0 {
							radius = 8
						}
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, icon, name, 16, radius) })
					case t.at().guild == 0 && !t.at().channel.IsValid():
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "FriendsIcon", 16, fg) })
					case t.at().guild.IsValid():
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							side := gtx.Dp(16)
							fill(gtx, accentColor, image.Pt(side, side), gtx.Dp(4))
							return layout.Dimensions{Size: image.Pt(side, side)}
						})
					}
					return layout.Dimensions{}
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !t.at().guild.IsValid() || !t.at().channel.IsValid() {
						return layout.Dimensions{}
					}
					glyphName := "TextIcon"
					if voice {
						glyphName = "VoiceNormalIcon"
					}
					return layout.Inset{Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, glyphName, 12, mutedColor) })
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					row := gtx.Dp(32)
					gtx.Constraints.Max.X = max(gtx.Constraints.Max.X-gtx.Dp(6), 0)
					record := op.Record(gtx.Ops)
					dims := a.label(gtx, 14, fg, font.Medium, 1, name)
					call := record.Stop()
					shift := op.Offset(image.Pt(0, row/2-(dims.Size.Y-dims.Baseline)+int(0.36*float32(gtx.Sp(14))))).Push(gtx.Ops)
					call.Add(gtx.Ops)
					shift.Pop()
					return layout.Dimensions{Size: image.Pt(dims.Size.X, row)}
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !hot && !active && a.someoneTyping(gtx, t.at().channel) {
						side := image.Pt(gtx.Dp(32), gtx.Dp(24))
						a.typingDots(gtx, image.Pt(0, side.Y/2))
						return layout.Dimensions{Size: side}
					}
					if !hot {
						return layout.Dimensions{}
					}
					glyphName := "XSmallIcon"
					if t.pinned {
						glyphName = "MoreHorizontalIcon"
					}
					side := gtx.Dp(24)
					if overX {
						fill(gtx, hoverColor, image.Pt(side, side), gtx.Dp(4))
					}
					gtx.Constraints = layout.Exact(image.Pt(side, side))
					dims := layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, glyphName, 16, mutedColor) })
					dims.Size = image.Pt(side, side)
					if t.pinned {
						a.keyTip(gtx, overX, dims.Size, "Channel Tab Menu")
					} else {
						a.keyTip(gtx, overX, dims.Size, "Close Tab", "CTRL", "W")
					}
					return dims
				}),
			)
		}
	}
}

func (a *App) tabPointer(gtx layout.Context, id int, box image.Point) {
	defer clip.Rect{Max: box}.Push(gtx.Ops).Pop()
	if a.tabTags == nil {
		a.tabTags = map[int]*int{}
	}
	if a.tabTags[id] == nil {
		a.tabTags[id] = new(int)
	}
	tag := a.tabTags[id]
	event.Op(gtx.Ops, tag)
	pointer.CursorPointer.Add(gtx.Ops)
	dragX, dragging := 0, false
	defer func() {
		if !dragging || a.tabDrag.id != id {
			return
		}
		if a.tabDrag.settling {
			a.tabDrag.settling = false
			return
		}
		step := box.X + gtx.Dp(8)
		if d := dragX - a.tabDrag.start; d > 3 || d < -3 || a.tabDrag.moved {
			a.tabDrag.moved, a.tabDrag.offset = true, d
			if shift := (d + step/2*sign(d)) / step; shift != 0 && !a.tabDrag.settling {
				a.tabDrag.settling = true
				a.post(func() {
					at := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id })
					a.tabMove(id, at+shift)
					a.tabDrag.offset -= (slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id }) - at) * step
				})
			}
			gtx.Execute(op.InvalidateCmd{})
		}
	}()
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Enter | pointer.Leave | pointer.Move})
		if !ok {
			return
		}
		p, ok := e.(pointer.Event)
		if !ok {
			continue
		}
		switch {
		case p.Kind == pointer.Enter || p.Kind == pointer.Move:
			a.tabHot, a.tabPos = id, int(p.Position.X)
		case p.Kind == pointer.Leave && a.tabHot == id:
			a.tabHot = 0
		case p.Kind == pointer.Press && p.Buttons == pointer.ButtonTertiary:
			a.post(func() { a.tabClose(id) })
		case p.Kind == pointer.Press && p.Buttons == pointer.ButtonSecondary:
			a.menu, a.menuAt = &target{tabID: id}, a.mouse
		case p.Kind == pointer.Press && p.Buttons == pointer.ButtonPrimary:
			a.tabDrag.id, a.tabDrag.start, a.tabDrag.moved = id, int(p.Position.X), false
			a.tabDrag.onClose = int(p.Position.X) >= box.X-gtx.Dp(28)
		case p.Kind == pointer.Drag && a.tabDrag.id == id:
			dragX, dragging = int(p.Position.X), true
		case p.Kind == pointer.Release && a.tabDrag.id == id:
			if !a.tabDrag.moved && a.tabDrag.onClose && int(p.Position.X) >= box.X-gtx.Dp(28) && len(a.tabList) > 0 {
				if slices.ContainsFunc(a.tabList, func(t channelTab) bool { return t.id == id && t.pinned }) {
					a.menu, a.menuAt = &target{tabID: id}, a.mouse
				} else {
					a.post(func() { a.tabClose(id) })
				}
			} else if !a.tabDrag.moved {
				a.post(func() { a.tabSwitch(id) })
			}
			a.tabDrag.id, a.tabDrag.moved, a.tabDrag.offset = 0, false, 0
		case p.Kind == pointer.Cancel:
			a.tabDrag.id, a.tabDrag.moved, a.tabDrag.offset = 0, false, 0
		}
	}
}

func (a *App) tabMenuView(gtx layout.Context, t target) layout.Dimensions {
	size, id := gtx.Constraints.Max, t.tabID
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	at := slices.IndexFunc(a.tabList, func(t channelTab) bool { return t.id == id })
	if at < 0 {
		a.menu = nil
		return layout.Dimensions{}
	}
	tab := a.tabList[at]
	main := &menuList{a: a, scope: "tabmenu/"}
	do := func(f func()) func() {
		return func() {
			a.menu = nil
			a.post(f)
		}
	}
	if tab.pinned {
		main.row(gtx, "unpin", "Unpin Tab", "", "", false, do(func() { a.tabPin(id, false) }))
	} else {
		main.row(gtx, "pin", "Pin Tab", "", "", false, do(func() { a.tabPin(id, true) }))
	}
	others, right := a.tabClosable(id, false), a.tabClosable(id, true)
	if len(a.tabList) > 1 || others > 0 || right > 0 {
		if len(a.tabList) > 1 {
			main.row(gtx, "close", "Close Tab", "", "", false, do(func() { a.tabClose(id) }))
		}
		if others > 0 {
			main.row(gtx, "others", "Close Other Tabs", "", "", false, do(func() { a.tabCloseMany(id, false) }))
		}
		if right > 0 {
			main.row(gtx, "right", "Close Tabs to the Right", "", "", false, do(func() { a.tabCloseMany(id, true) }))
		}
	}
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}

type pickRowItem struct {
	header string
	p      place
}

func (a *App) tabSuggestions() []pickRowItem {
	open := map[discord.ChannelID]bool{a.channel: true}
	for _, t := range a.tabList {
		open[t.at().channel] = true
	}
	take := func(list []place) (out []place) {
		for _, p := range list {
			if p.channel.IsValid() && !open[p.channel] && len(out) < 3 {
				if _, err := a.client.Cabinet.Channel(p.channel); err == nil {
					out = append(out, p)
					open[p.channel] = true
				}
			}
		}
		return out
	}
	var frequent []place
	uses := make([]discord.ChannelID, 0, len(a.prefs.TabUses))
	for id, n := range a.prefs.TabUses {
		if n >= 2 {
			uses = append(uses, id)
		}
	}
	sort.Slice(uses, func(i, j int) bool { return a.prefs.TabUses[uses[i]] > a.prefs.TabUses[uses[j]] })
	for _, id := range uses {
		if ch, err := a.client.Cabinet.Channel(id); err == nil {
			frequent = append(frequent, place{ch.GuildID, id})
		}
	}
	freq, closed := take(frequent), take(a.tabClosed)
	var previous []place
	if len(freq) == 0 || len(closed) == 0 {
		for i := len(a.back) - 1; i >= 0; i-- {
			previous = append(previous, a.back[i])
		}
		previous = take(previous)
	}
	var out []pickRowItem
	for _, section := range []struct {
		title string
		list  []place
	}{{"Frequently Opened", freq}, {"Recently Closed", closed}, {"Previous Channels", previous}} {
		if len(section.list) > 0 {
			out = append(out, pickRowItem{header: section.title})
			for _, p := range section.list {
				out = append(out, pickRowItem{p: p})
			}
		}
	}
	return out
}

func (a *App) tabPickerView(gtx layout.Context) layout.Dimensions {
	if !a.tabPicking || !a.tabsOn() {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	if a.tabScrim.Clicked(gtx) {
		a.tabPicking = false
		return layout.Dimensions{}
	}
	a.tabScrim.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	query := strings.TrimSpace(a.tabQuery.Text())
	var items []pickRowItem
	if query != "" {
		for _, t := range a.client.Targets(query) {
			items = append(items, pickRowItem{p: place{t.Guild, t.Channel}})
		}
	} else {
		items = a.tabSuggestions()
	}
	for {
		e, ok := a.tabQuery.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			for _, it := range items {
				if it.header == "" {
					a.post(func() { a.tabPicking = false; a.tabOpen(it.p, false) })
					break
				}
			}
		}
	}
	a.tabQuery.Submit = true
	if a.grab {
		gtx.Execute(op.InvalidateCmd{})
		gtx.Execute(key.FocusCmd{Tag: &a.tabQuery})
		a.grab = false
	}
	x := gtx.Dp(36+36) - gtx.Dp(0)
	width := gtx.Dp(356)
	pos := image.Pt(min(a.tabPopX(gtx), size.X-width-gtx.Dp(8)), gtx.Dp(36))
	defer op.Offset(pos).Push(gtx.Ops).Pop()
	_ = x
	gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, min(size.Y-gtx.Dp(48), gtx.Dp(384)))}
	return framed(gtx, menuEdge, rgb(0x2b2d31), func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, &a.tabQuery, "Open in a new tab…"))
				}),
				layout.Rigid(layout.Spacer{Height: 8}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if len(items) == 0 {
						text := "Search for a channel, DM or server to open it in a new tab."
						if query != "" {
							text = "No results for “" + query + "”."
						}
						return layout.Inset{Top: 16, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return a.centered(14, mutedColor, font.Medium, text)(gtx)
						})
					}
					list := material.List(a.theme, &a.tabResults)
					return list.Layout(gtx, len(items), func(gtx layout.Context, i int) layout.Dimensions { return a.pickerRow(gtx, items[i]) })
				}),
			)
		})
	})
}

func (a *App) tabPopX(gtx layout.Context) int {
	return gtx.Dp(36) + gtx.Dp(36) + len(a.tabList)*(min(gtx.Dp(240), (gtx.Constraints.Max.X-gtx.Dp(36+32+8))/max(len(a.tabList), 1))+gtx.Dp(8)) - gtx.Dp(32)
}

func (a *App) pickerRow(gtx layout.Context, it pickRowItem) layout.Dimensions {
	if it.header != "" {
		return layout.Inset{Top: 4, Left: 8, Right: 8, Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Medium, 1, it.header)
		})
	}
	name, icon, voice := a.tabLabel(it.p)
	sub := ""
	if g, err := a.client.Cabinet.Guild(it.p.guild); err == nil && it.p.guild.IsValid() {
		sub = g.Name
	}
	click := a.part("tabs/result/" + it.p.channel.String() + "/" + it.p.guild.String())
	if click.Clicked(gtx) {
		a.post(func() { a.tabPicking = false; a.tabOpen(it.p, false) })
	}
	return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if icon != "" {
					return a.avatar(gtx, icon, name, 24, 6)
				}
				glyphName := "TextIcon"
				if voice {
					glyphName = "VoiceNormalIcon"
				}
				return glyph(gtx, glyphName, 24, mutedColor)
			}),
			layout.Rigid(layout.Spacer{Width: 10}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if sub == "" {
					return a.label(gtx, 15, textColor, font.Medium, 1, name)
				}
				return a.twoLines(gtx, name, sub, textColor)
			}),
		)
	})
}

func (a *App) openTabKeys(gtx layout.Context) {
	if !a.tabsOn() {
		return
	}
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameTab, Required: key.ModCtrl, Optional: key.ModShift}, key.Filter{Name: "T", Required: key.ModShortcut}, key.Filter{Name: "W", Required: key.ModShortcut})
		if !ok {
			return
		}
		press, ok := e.(key.Event)
		if !ok || press.State != key.Press {
			continue
		}
		switch {
		case press.Name == key.NameTab && press.Modifiers.Contain(key.ModShift):
			a.tabCycle(-1)
		case press.Name == key.NameTab:
			a.tabCycle(1)
		case press.Name == "T":
			if len(a.tabList) < maxTabs {
				a.openPicker()
			}
		case press.Name == "W":
			a.tabClose(a.tabActive)
		}
	}
}

func (a *App) keyTip(gtx layout.Context, hovered bool, size image.Point, text string, keys ...string) {
	if !hovered {
		return
	}
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(240), gtx.Dp(120))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 12, Right: 12, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var caps []layout.FlexChild
			for _, k := range keys {
				caps = append(caps, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return background(gtx, rgb(0x1e1f22), 4, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 6, Right: 6, Top: 2, Bottom: 2}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 11, brightColor, font.Bold, 1, k) })
						})
					})
				}))
			}
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, brightColor, font.Medium, 1, text) }),
				layout.Rigid(layout.Spacer{Height: 6}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, caps...) }),
			)
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt((size.X-dims.Size.X)/2, size.Y+gtx.Dp(6))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}

func sign(v int) int {
	if v < 0 {
		return -1
	}
	return 1
}
