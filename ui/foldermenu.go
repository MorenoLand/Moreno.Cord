package ui

import (
	"fmt"
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/op"

	"morenocord/client"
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
	main.row(gtx, "settings", "Folder Settings", "", "", false, func() {
		a.menu = nil
		name, color := "", uint32(0)
		for _, f := range a.folders {
			if f.ID == t.folder {
				name, color = f.Name, f.Color
			}
		}
		value := ""
		if color != 0 {
			value = fmt.Sprintf("#%06x", color)
		}
		folder := t.folder
		a.post(func() {
			a.dialog("Folder Settings", []client.Component{input("name", "Folder Name", name), input("color", "Folder Color", value)}, func(v map[string]string) {
				hex := strings.TrimPrefix(strings.TrimSpace(v["color"]), "#")
				folderColor := uint32(0)
				if hex != "" {
					parsed, err := strconv.ParseUint(hex, 16, 32)
					if err != nil {
						a.chatError = "Folder color must be a hex value"
						return
					}
					folderColor = uint32(parsed)
				}
				a.async(func() error {
					if err := c.SetFolder(folder, strings.TrimSpace(v["name"]), folderColor); err != nil {
						return err
					}
					a.post(a.refresh)
					return nil
				})
			})
		})
	})
	main.row(gtx, "close", "Close All Folders", "", "", false, func() {
		a.menu = nil
		clear(a.openFolders)
	})
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}
