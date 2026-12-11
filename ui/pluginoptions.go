package ui

import (
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
)

var pluginOptions = map[string][]struct{ key, label string }{
	pluginLogger: {{"log.nodeletes", "Do not keep deleted messages"}, {"log.noedits", "Do not keep edit history"}, {"log.overlay", "Highlight deleted messages with a red background"}, {"log.bots", "Ignore bots"}, {"log.self", "Ignore my own messages"}},
}

func (a *App) option(key string) bool {
	on, set := a.prefs.Plugins[key]
	return on || !set && key == "log.self"
}

func (a *App) logged(m *message) bool {
	return a.plugin(pluginLogger) && !(a.option("log.bots") && m.Author.Bot) && !(a.option("log.self") && a.mine(m))
}

func (a *App) optionRows(gtx layout.Context, plugin string, add func(layout.Widget)) {
	for _, o := range pluginOptions[plugin] {
		click, on := a.part("option/"+o.key), a.option(o.key)
		if click.Clicked(gtx) {
			on = !on
			a.prefs.Plugins[o.key] = on
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, textColor, font.Normal, 2, o.label)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 20, textColor, font.Normal, 1, checkMark(on))
						}),
					)
				})
			})
		})
	}
}
