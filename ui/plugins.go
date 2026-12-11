package ui

import (
	"regexp"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
)

const (
	pluginSilentTyping = "SilentTyping"
	pluginNoReplyPing  = "NoReplyMention"
	pluginLogger       = "MessageLogger"
	pluginClearURLs    = "ClearURLs"
	pluginFakeNitro    = "FakeNitro"
	pluginRealNames    = "ShowMeYourName"
	pluginViewIcons    = "ViewIcons"
	pluginCloner       = "ExpressionCloner"
	pluginImageSearch  = "ReverseImageSearch"
)

var plugins = []struct{ name, info string }{
	{pluginSilentTyping, "Hide that you are typing"},
	{pluginNoReplyPing, "Reply without pinging the author"},
	{pluginLogger, "Keep deleted and edited messages visible"},
	{pluginClearURLs, "Remove tracking parameters from links you send"},
	{pluginFakeNitro, "Send emoji from other servers and animated emoji as links"},
	{pluginRealNames, "Show usernames next to display names in chat"},
	{pluginViewIcons, "Open avatars, server icons and server banners full size"},
	{pluginCloner, "Copy emoji and stickers from a message to your server"},
	{pluginImageSearch, "Search for an attached image with Google Lens"},
}

var (
	trackedLink = regexp.MustCompile(`https?://[^\s<>]+`)
	trackers    = regexp.MustCompile(`^(utm_\w+|si|fbclid|gclid|igshid|mc_cid|mc_eid|ref_src|ref_url)=`)
	customEmoji = regexp.MustCompile(`<(a?):\w+:(\d+)>`)
)

func (a *App) plugin(name string) bool { return a.prefs.Plugins[name] }

func cleanURL(link string) string {
	base, query, found := strings.Cut(link, "?")
	if !found {
		return link
	}
	query, hash, anchored := strings.Cut(query, "#")
	var kept []string
	for _, p := range strings.Split(query, "&") {
		if !trackers.MatchString(p) {
			kept = append(kept, p)
		}
	}
	if len(kept) > 0 {
		base += "?" + strings.Join(kept, "&")
	}
	if anchored {
		base += "#" + hash
	}
	return base
}

func (a *App) outgoing(content string) string {
	if a.plugin(pluginClearURLs) {
		content = trackedLink.ReplaceAllStringFunc(content, cleanURL)
	}
	content = a.withEmoji(content)
	if !a.plugin(pluginFakeNitro) {
		return content
	}
	local := map[string]bool{}
	if g, err := a.client.Cabinet.Emojis(a.guild); err == nil && a.guild.IsValid() {
		for _, e := range g {
			local[e.ID.String()] = !e.Animated
		}
	}
	return customEmoji.ReplaceAllStringFunc(content, func(tag string) string {
		m := customEmoji.FindStringSubmatch(tag)
		if local[m[2]] {
			return tag
		}
		ext := ".png"
		if m[1] == "a" {
			ext = ".gif"
		}
		return "https://cdn.discordapp.com/emojis/" + m[2] + ext + "?size=48"
	})
}

func (a *App) pluginRows(gtx layout.Context, title func(string), add func(layout.Widget)) {
	title("Plugins")
	for _, p := range plugins {
		click, on := a.part("plugin/"+p.name), a.plugin(p.name)
		if click.Clicked(gtx) {
			if a.prefs.Plugins == nil {
				a.prefs.Plugins = map[string]bool{}
			}
			on = !on
			a.prefs.Plugins[p.name] = on
			a.applyPlugins()
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}
		add(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, p.name, p.info, brightColor) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 20, textColor, font.Normal, 1, checkMark(on))
					}),
				)
			})
		})
		if on {
			a.optionRows(gtx, p.name, add)
		}
	}
}

func (a *App) applyPlugins() {
	if a.client != nil {
		a.client.QuietReplies.Store(a.plugin(pluginNoReplyPing))
	}
}

func (a *App) keepDeleted(m *message) {
	m.kept = true
	if a.option("log.overlay") {
		m.gone = true
		return
	}
	for i := range m.spans {
		m.spans[i].color = alertColor
	}
	m.spans = append(m.spans, span{text: " (deleted)", color: alertColor})
}

func (a *App) keepEdit(old, next *message) {
	if old.Content == next.Content {
		next.history = old.history
		return
	}
	was := markdown(a.client, old.Message, "", nil)
	for i := range was {
		was[i].color = mutedColor
	}
	next.history = append(append(old.history, was...), span{text: "\n", color: mutedColor})
}
