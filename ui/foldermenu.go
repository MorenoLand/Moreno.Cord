package ui

import (
	"gioui.org/layout"
	"gioui.org/op"
)

func (a *App) folderMenuView(gtx layout.Context, t target) layout.Dimensions {
	size, c := gtx.Constraints.Max, a.client
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	main := &menuList{a: a, scope: "foldermenu/"}
	main.row(gtx, "read", "Mark Folder As Read", "", "", false, func() {
		a.menu = nil
		for _, f := range a.folders {
			if f.ID != t.folder {
				continue
			}
			for _, g := range f.Guilds {
				channels, err := c.Cabinet.Channels(g.ID)
				if err != nil {
					continue
				}
				for _, ch := range channels {
					c.MarkRead(ch.ID)
				}
			}
		}
		a.post(a.refresh)
	})
	main.line()
	main.row(gtx, "close", "Close All Folders", "", "", false, func() {
		a.menu = nil
		clear(a.openFolders)
	})
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}
