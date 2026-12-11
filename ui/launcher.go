package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

type launcher struct {
	launching                 bool
	launchSearch              widget.Editor
	launchList                widget.List
	launchShelves, launchHits []client.Shelf
	launchLoaded              bool
}

func (a *App) composerButtons(gtx layout.Context) layout.Dimensions {
	button := func(key, name string, active bool, open func()) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			click := a.part("composer/" + key)
			if click.Clicked(gtx) && a.canSend {
				open()
				gtx.Execute(op.InvalidateCmd{})
			}
			return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
				size, color := image.Pt(gtx.Dp(34), gtx.Dp(36)), mutedColor
				if active || click.Hovered() {
					color = brightColor
				}
				defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(7))).Push(gtx.Ops).Pop()
				glyph(gtx, name, 22, color)
				return layout.Dimensions{Size: size}
			})
		})
	}
	picker := func(tab int) func() {
		return func() {
			a.composing = !a.composing || a.pickTab != tab
			a.pickTab, a.launching, a.reactor, a.pickFocus = tab, false, nil, true
			a.pickSearch.SetText("")
			a.pickList.Position = layout.Position{}
		}
	}
	return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		wide := gtx.Constraints.Max.X >= gtx.Dp(420) && !a.typedCommand()
		var parts []layout.FlexChild
		if a.prefs.ShowStore && wide {
			parts = append(parts, button("gift", "GiftIcon", false, func() { openURL("https://discord.com/store") }))
		}
		if !a.prefs.HideGIF && wide {
			parts = append(parts, button("gif", "GifIcon", a.composing && a.pickTab == tabGIFs, picker(tabGIFs)))
		}
		if !a.prefs.HideSticker && wide {
			parts = append(parts, button("sticker", "StickerIcon", a.composing && a.pickTab == tabStickers, picker(tabStickers)))
		}
		if !a.prefs.HideEmoji {
			parts = append(parts, button("emoji", "ReactionIcon", a.composing && a.pickTab == tabEmoji, picker(tabEmoji)))
		}
		if !a.prefs.HideApps && !a.typedCommand() {
			parts = append(parts, button("apps", "AppsIcon", a.launching, func() {
				a.launching, a.composing = !a.launching, false
				a.loadLauncher()
			}))
		}
		if a.prefs.SendButton {
			parts = append(parts, button("send", "SendMessageIcon", false, func() {
				if !a.runCommand() {
					a.submit()
				}
			}))
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	})
}

func (a *App) loadLauncher() {
	a.launchList.Axis, a.launchSearch.SingleLine, a.launchSearch.Submit, a.launchHits = layout.Vertical, true, true, nil
	a.launchSearch.SetText("")
	if a.launchLoaded {
		return
	}
	a.launchLoaded = true
	c, session := a.client, a.session
	a.async(func() error {
		shelves, err := c.AppShelves()
		a.post(func() {
			if session == a.session {
				a.launchShelves = shelves
			}
		})
		return err
	})
}

func (a *App) launcherPanel(gtx layout.Context) layout.Dimensions {
	for {
		e, ok := a.launchSearch.Update(gtx)
		if !ok {
			break
		}
		if s, ok := e.(widget.SubmitEvent); ok {
			c, session, query := a.client, a.session, s.Text
			if query == "" {
				a.launchHits = nil
				continue
			}
			a.async(func() error {
				found, err := c.FindApps(query, 0)
				a.post(func() {
					if session == a.session {
						a.launchHits = found
					}
				})
				return err
			})
		}
	}
	shelves := a.launchShelves
	if a.launchHits != nil {
		shelves = a.launchHits
	}
	var rows []layout.Widget
	for _, shelf := range shelves {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 12, Bottom: 6, Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 15, brightColor, font.Medium, 1, shelf.Title)
			})
		})
		for from := 0; from < len(shelf.Apps); from += 2 {
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				var cards []layout.FlexChild
				for i := from; i < from+2; i++ {
					cards = append(cards, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if i >= len(shelf.Apps) {
							return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
						}
						return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.launchCard(gtx, shelf.Title, shelf.Apps[i]) })
					}))
				}
				return layout.Flex{}.Layout(gtx, cards...)
			})
		}
	}
	gtx.Constraints = layout.Exact(image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(498)), min(gtx.Constraints.Max.Y, gtx.Dp(520))))
	return framed(gtx, menuEdge, chatColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, &a.launchSearch, "Search Apps & Commands"))
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					list := material.List(a.theme, &a.launchList)
					list.AnchorStrategy = material.Overlay
					return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
				}),
			)
		})
	})
}

func (a *App) launchCard(gtx layout.Context, shelf string, app client.App) layout.Dimensions {
	click := a.part("launch/" + shelf + "/" + app.ID)
	if click.Clicked(gtx) {
		a.launching = false
		openURL("https://discord.com/application-directory/" + app.ID)
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
			width := gtx.Constraints.Max.X
			banner := image.Pt(width, gtx.Dp(118))
			gtx.Constraints = layout.Exact(image.Pt(width, banner.Y+gtx.Dp(unit.Dp(54))))
			fill(gtx, activeColor, banner, gtx.Dp(8))
			if url := app.CoverURL(); url != "" {
				if p := a.images.get(url); p.ready {
					a.cover(gtx, p, banner)
				}
			}
			defer op.Offset(image.Pt(gtx.Dp(8), banner.Y+gtx.Dp(8))).Push(gtx.Ops).Pop()
			gtx.Constraints = layout.Constraints{Max: image.Pt(width-gtx.Dp(16), gtx.Dp(40))}
			layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, app.IconURL(), app.Name, 36, 8) }),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 13, brightColor, font.Medium, 1, app.Name)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 12, mutedColor, font.Normal, 1, app.Description)
						}),
					)
				}),
			)
			return layout.Dimensions{Size: image.Pt(width, banner.Y+gtx.Dp(54))}
		})
	})
}
