package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

var (
	appTabs = []struct {
		name     string
		category int
	}{{"Featured", 0}, {"Games", 6}, {"Entertainment", 4}, {"Moderation and Tools", 8}, {"Social", 9}, {"Utilities", 10}}
)

type appDirectory struct {
	appsPage           bool
	appTab, appRequest int
	appSearch          widget.Editor
	appList            widget.List
	shelves            []client.Shelf
}

func (a *App) loadApps() {
	a.appRequest++
	a.discoverBusy, a.appSearch.SingleLine, a.appSearch.Submit, a.appList.Axis = true, true, true, layout.Vertical
	c, session, request, category, query := a.client, a.session, a.appRequest, appTabs[a.appTab].category, a.appSearch.Text()
	go func() {
		var shelves []client.Shelf
		var err error
		if category == 0 && query == "" {
			shelves, err = c.AppShelves()
		} else {
			shelves, err = c.FindApps(query, category)
		}
		a.post(func() {
			if session != a.session || request != a.appRequest {
				return
			}
			a.discoverBusy, a.shelves, a.appList.Position = false, shelves, layout.Position{}
			if err != nil {
				a.chatError = err.Error()
			}
		})
	}()
}

func (a *App) appsView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	for {
		e, ok := a.appSearch.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			a.post(a.loadApps)
		}
	}
	columns := max(1, min(3, gtx.Constraints.Max.X/gtx.Dp(280)))
	var rows []layout.Widget
	add := func(w layout.Widget) { rows = append(rows, w) }
	if a.appTab == 0 && a.appSearch.Text() == "" {
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, rgb(0x232a6b), 12, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(32).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 32, brightColor, font.Black, 2, "FIND THINGS TO DO TOGETHER")
							}),
							layout.Rigid(layout.Spacer{Height: 12}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Normal, 2, "Bring the fun to your hangouts with apps for games, music, creative tools, and more.")
							}),
						)
					})
				})
			})
		})
	}
	for _, shelf := range a.shelves {
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 18, brightColor, font.Bold, 1, shelf.Title)
			})
		})
		for from := 0; from < len(shelf.Apps); from += columns {
			add(func(gtx layout.Context) layout.Dimensions {
				var cards []layout.FlexChild
				for i := from; i < from+columns; i++ {
					cards = append(cards, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if i >= len(shelf.Apps) {
							return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
						}
						return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.appCard(gtx, shelf.Title, shelf.Apps[i]) })
					}))
				}
				return layout.Flex{}.Layout(gtx, cards...)
			})
		}
	}
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
				var parts []layout.FlexChild
				for i, tab := range appTabs {
					parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						click := a.part("apps/" + tab.name)
						if click.Clicked(gtx) {
							a.appTab = i
							a.post(a.loadApps)
						}
						return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
							color := mutedColor
							if a.appTab == i {
								color = brightColor
							}
							return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min = image.Point{}
								return a.label(gtx, 14, color, font.Medium, 1, tab.name)
							})
						})
					}))
				}
				parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return background(gtx, inputColor, 8, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								editor := material.Editor(a.theme, &a.appSearch, "Search")
								editor.Color, editor.HintColor, editor.TextSize = textColor, mutedColor, 14
								return editor.Layout(gtx)
							})
						})
					})
				}))
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				if a.discoverBusy {
					return a.label(gtx, 14, mutedColor, font.Normal, 1, "Loading…")
				}
				return material.List(a.theme, &a.appList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
			})
		}),
	)
	return layout.Dimensions{Size: size}
}

func (a *App) appCard(gtx layout.Context, shelf string, app client.App) layout.Dimensions {
	click := a.part("app/" + shelf + "/" + app.ID)
	if click.Clicked(gtx) {
		openURL("https://discord.com/application-directory/" + app.ID)
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, sideColor, 12, func(gtx layout.Context) layout.Dimensions {
			width, height := gtx.Constraints.Max.X, gtx.Dp(260)
			gtx.Constraints = layout.Exact(image.Pt(width, height))
			banner := image.Pt(width, gtx.Dp(130))
			fill(gtx, activeColor, banner, gtx.Dp(12))
			if url := app.CoverURL(); url != "" {
				if p := a.images.get(url); p.ready {
					a.cover(gtx, p, banner)
				}
			}
			layout.Inset{Left: 16, Right: 16, Top: 106, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, app.IconURL(), app.Name, 48, 12) }),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, brightColor, font.Bold, 1, app.Name)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, mutedColor, font.Normal, 3, app.Description)
					}),
				)
			})
			return layout.Dimensions{Size: image.Pt(width, height)}
		})
	})
}
