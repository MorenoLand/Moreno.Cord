package ui

import (
	"io"
	"slices"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

type keybind struct {
	group, label string
	names        []key.Name
	mods         key.Modifiers
	shown        []string
	run          func(*App, layout.Context, key.Name)
}

var keybinds []keybind

func init() {
	keybinds = []keybind{
		{"", "Show Keyboard Shortcuts List", []key.Name{"/"}, key.ModShortcut, []string{"CTRL", "/"}, func(a *App, _ layout.Context, _ key.Name) { a.post(func() { a.openSettings(pageSystem) }) }},
		{"Navigation", "Navigate between servers", []key.Name{key.NameUpArrow, key.NameDownArrow}, key.ModShortcut | key.ModAlt, []string{"CTRL", "ALT", "↑ ↓"}, (*App).stepServer},
		{"Navigation", "Navigate between channels", []key.Name{key.NameUpArrow, key.NameDownArrow}, key.ModAlt, []string{"ALT", "↑ ↓"}, (*App).stepChannel},
		{"Navigation", "Toggle QuickSwitcher", []key.Name{"K"}, key.ModShortcut, []string{"CTRL", "K"}, func(a *App, _ layout.Context, _ key.Name) { a.openSwitcher() }},
		{"Chat", "Toggle pins popout", []key.Name{"P"}, key.ModShortcut, []string{"CTRL", "P"}, func(a *App, _ layout.Context, _ key.Name) {
			if a.pinsOpen {
				a.pinsOpen = false
			} else if a.channel.IsValid() {
				a.post(a.openPins)
			}
		}},
		{"Chat", "Toggle inbox popout", []key.Name{"I"}, key.ModShortcut, []string{"CTRL", "I"}, func(a *App, _ layout.Context, _ key.Name) { a.post(a.openInbox) }},
		{"Chat", "Toggle channel member list", []key.Name{"U"}, key.ModShortcut, []string{"CTRL", "U"}, func(a *App, _ layout.Context, _ key.Name) {
			a.shown, a.tab = a.tab != panelMembers || !a.shown, panelMembers
			a.loadMembers()
		}},
		{"Chat", "Upload a file", []key.Name{"U"}, key.ModShortcut | key.ModShift, []string{"CTRL", "SHIFT", "U"}, func(a *App, _ layout.Context, _ key.Name) {
			if a.canSend {
				a.attach()
			}
		}},
		{"Chat", "Copy channel link", []key.Name{"L"}, key.ModShortcut | key.ModShift, []string{"CTRL", "SHIFT", "L"}, func(a *App, gtx layout.Context, _ key.Name) {
			if !a.channel.IsValid() {
				return
			}
			guild := "@me"
			if a.guild.IsValid() {
				guild = a.guild.String()
			}
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader("https://discord.com/channels/" + guild + "/" + a.channel.String()))})
		}},
		{"Voice and Video", "Toggle mute", []key.Name{"M"}, key.ModShortcut | key.ModShift, []string{"CTRL", "SHIFT", "M"}, func(a *App, _ layout.Context, _ key.Name) { a.muteClick.Click() }},
		{"Voice and Video", "Toggle deafen", []key.Name{"D"}, key.ModShortcut | key.ModShift, []string{"CTRL", "SHIFT", "D"}, func(a *App, _ layout.Context, _ key.Name) { a.deafClick.Click() }},
		{"Miscellaneous", "Search", []key.Name{"F"}, key.ModShortcut, []string{"CTRL", "F"}, func(a *App, gtx layout.Context, _ key.Name) {
			a.searching = true
			gtx.Execute(key.FocusCmd{Tag: &a.search})
		}},
	}
}

func (a *App) shortcuts(gtx layout.Context) {
	a.formatKeys(gtx)
	filters := []event.Filter{key.Filter{Name: key.NameEscape}}
	for _, bind := range keybinds {
		for _, name := range bind.names {
			filters = append(filters, key.Filter{Name: name, Required: bind.mods})
		}
	}
	for a.client != nil {
		e, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		press, ok := e.(key.Event)
		if !ok || press.State != key.Press {
			continue
		}
		if press.Name == key.NameEscape {
			a.searching, a.pinsOpen = false, false
			a.dismiss()
			continue
		}
		for _, bind := range keybinds {
			if bind.mods == press.Modifiers && slices.Contains(bind.names, press.Name) {
				bind.run(a, gtx, press.Name)
				gtx.Execute(op.InvalidateCmd{})
			}
		}
	}
}

func (a *App) stepServer(_ layout.Context, name key.Name) {
	ids := []discord.GuildID{0}
	for _, folder := range a.folders {
		for _, g := range folder.Guilds {
			ids = append(ids, g.ID)
		}
	}
	step := 1
	if name == key.NameUpArrow {
		step = len(ids) - 1
	}
	a.selectGuild(ids[(max(slices.Index(ids, a.guild), 0)+step)%len(ids)])
}

func (a *App) stepChannel(_ layout.Context, name key.Name) {
	var ids []discord.ChannelID
	for _, ch := range a.channels {
		if !ch.Category && !ch.Voice {
			ids = append(ids, ch.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	step := 1
	if name == key.NameUpArrow {
		step = len(ids) - 1
	}
	a.openChannel(ids[(max(slices.Index(ids, a.channel), 0)+step)%len(ids)])
}
