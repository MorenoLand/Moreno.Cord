package ui

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type section struct {
	name string
	row  int
}

type settingsView struct {
	rows     []layout.Widget
	sections []section
}

func (v *settingsView) add(w layout.Widget) { v.rows = append(v.rows, w) }

func (a *App) section(v *settingsView, name string) {
	first := len(v.rows) == 0
	v.sections = append(v.sections, section{name, len(v.rows)})
	v.add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if first {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 18, Bottom: 34}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					line := image.Pt(gtx.Constraints.Max.X, max(gtx.Dp(1), 1))
					fill(gtx, dividerColor, line, 0)
					return layout.Dimensions{Size: line}
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 20, brightColor, font.Bold, 1, name) })
			}),
		)
	})
}

func (a *App) subheading(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, brightColor, font.Bold, 1, text)
	}
}

type navEntry struct {
	page          int
	glyph, header string
}

var settingsEntries = []navEntry{
	{pageAccount, "UserIcon", ""}, {pagePrivacy, "ShieldLockIcon", ""}, {pageMessaging, "ChatShieldIcon", ""}, {pageNotifications, "BellIcon", ""},
	{pageVencord, "SettingsIcon", "Vencord Settings"},
	{pageVoice, "MicrophoneIcon", "Experience"}, {pageAppearance, "PaintPaletteIcon", ""}, {pageAccessibility, "AccessibilityIcon", ""}, {pageSystem, "KeyboardIcon", ""},
	{pageGames, "GameControllerIcon", "Games & Apps"}, {pageActivity, "UserCircleStatusIcon", ""}, {pageApps, "LinkIcon", ""},
	{pageDeveloper, "AngleBracketsIcon", "-"},
}

func (a *App) settingsPage(gtx layout.Context) layout.Dimensions {
	screen := gtx.Constraints.Max
	if a.shade.Clicked(gtx) || a.closeSet.Clicked(gtx) {
		a.post(a.closeOverlay)
	}
	a.shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 180}, screen, 0)
		return layout.Dimensions{Size: screen}
	})
	for i := range a.pageClicks {
		if a.pageClicks[i].Clicked(gtx) {
			a.showPage(i)
		}
	}
	if a.logoutClick.Clicked(gtx) {
		a.post(func() { a.logout("") })
	}
	view := &settingsView{}
	a.pageRows(gtx, view)
	size := image.Pt(min(gtx.Dp(1120), screen.X-gtx.Dp(80)), min(gtx.Dp(1000), screen.Y-gtx.Dp(80)))
	defer op.Offset(screen.Sub(size).Div(2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(size)
	a.card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(12)).Push(gtx.Ops).Pop()
		fill(gtx, chatColor, size, 0)
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.settingsNav(gtx, view) }),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 16, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 16, brightColor, font.Medium, 1, pageNames[a.page])
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return iconButton(gtx, &a.closeSet, iconClose, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, textColor, false)
									}),
								)
							})
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = gtx.Constraints.Max
						list := material.List(a.theme, &a.pageList)
						list.AnchorStrategy = material.Overlay
						return list.Layout(gtx, len(view.rows), func(gtx layout.Context, i int) layout.Dimensions {
							side := max((gtx.Constraints.Max.X-gtx.Dp(700))/2, gtx.Dp(32))
							top, bottom := unit.Dp(0), unit.Dp(16)
							if i == 0 {
								top = 40
							}
							if i == len(view.rows)-1 {
								bottom = 40
							}
							return layout.Inset{Top: top, Bottom: bottom, Left: gtx.Metric.PxToDp(side), Right: gtx.Metric.PxToDp(side)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return view.rows[i](gtx)
							})
						})
					}),
				)
			}),
		)
	})
	return layout.Dimensions{Size: screen}
}

func (a *App) showPage(page int) {
	a.page, a.note, a.dropdown = page, "", ""
	a.pageList.Position = layout.Position{}
	a.loadLinked(page)
	a.loadSynced()
}

func (a *App) settingsNav(gtx layout.Context, view *settingsView) layout.Dimensions {
	edit := a.part("settings/profile")
	if edit.Clicked(gtx) {
		a.showPage(pageProfile)
	}
	query := strings.ToLower(a.settingsSearch.Text())
	var parts []layout.Widget
	add := func(w layout.Widget) { parts = append(parts, w) }
	rule := func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 12, Bottom: 12, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			line := image.Pt(gtx.Constraints.Max.X, max(gtx.Dp(1), 1))
			fill(gtx, dividerColor, line, 0)
			return layout.Dimensions{Size: line}
		})
	}
	active := 0
	for i, s := range view.sections {
		if s.row <= a.pageList.Position.First {
			active = i
		}
	}
	for _, e := range settingsEntries {
		if e.header != "" && query == "" {
			add(rule)
			if e.header != "-" {
				add(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, mutedColor, font.Medium, 1, e.header)
					})
				})
			}
		}
		if !strings.Contains(strings.ToLower(pageNames[e.page]+" "+pageWords[e.page]), query) {
			continue
		}
		on, shade := a.page == e.page, mutedColor
		if on {
			shade = brightColor
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return a.paddedRow(gtx, &a.pageClicks[e.page], on, 9, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, e.glyph, 20, shade) }),
					layout.Rigid(layout.Spacer{Width: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, shade, font.Medium, 1, pageNames[e.page])
					}),
				)
			})
		})
		if !on || len(view.sections) < 2 {
			continue
		}
		for i, s := range view.sections {
			click := a.part("settings/section/" + s.name)
			if click.Clicked(gtx) {
				a.pageList.Position = layout.Position{First: s.row, BeforeEnd: true}
				gtx.Execute(op.InvalidateCmd{})
			}
			add(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 18}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
						record := op.Record(gtx.Ops)
						shade := mutedColor
						if i == active {
							shade = brightColor
						}
						dims := layout.Inset{Left: 20, Top: 9, Bottom: 9}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return a.label(gtx, 15, shade, font.Medium, 2, s.name)
						})
						call := record.Stop()
						bar := borderColor
						if i == active {
							bar = brightColor
						}
						fill(gtx, bar, image.Pt(max(gtx.Dp(2), 1), dims.Size.Y), 1)
						call.Add(gtx.Ops)
						return dims
					})
				})
			})
		}
	}
	if query == "" {
		add(func(gtx layout.Context) layout.Dimensions { return a.menuRow(gtx, &a.logoutClick, "Log Out", "") })
	}
	return column(gtx, 252, railColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, edit, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, a.selfAvatar, a.selfName, 48, 24) }),
								layout.Rigid(layout.Spacer{Width: 12}.Layout),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 15, brightColor, font.Medium, 1, a.selfName)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 13, mutedColor, font.Normal, 1, "Edit Profiles ✎")
										}),
									)
								}),
							)
						})
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 8, Right: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return widget.Border{Color: activeColor, CornerRadius: 8, Width: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return a.field(gtx, material.Editor(a.theme, &a.settingsSearch, "Search"))
						})
					})
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					a.navList.Axis = layout.Vertical
					list := material.List(a.theme, &a.navList)
					list.AnchorStrategy = material.Overlay
					return list.Layout(gtx, len(parts), func(gtx layout.Context, i int) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return parts[i](gtx)
					})
				}),
			)
		})
	})
}

func (a *App) choice(gtx layout.Context, v *settingsView, key, label string, names []string, chosen string, pick func(string)) {
	head := a.part("choice/" + key)
	if head.Clicked(gtx) {
		if a.dropdown == key {
			a.dropdown = ""
		} else {
			a.dropdown = key
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	shown := func(name string) string {
		if name == "" {
			return "Default"
		}
		return name
	}
	v.add(a.subheading(label))
	v.add(func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, head, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 15, textColor, font.Normal, 1, shown(chosen))
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChevronSmallDownIcon", 20, textColor) }),
					)
				})
			})
		})
	})
	if a.dropdown != key {
		return
	}
	for _, name := range slices.Concat([]string{""}, names) {
		click := a.part("choice/" + key + "/" + name)
		if click.Clicked(gtx) {
			a.dropdown = ""
			pick(name)
			gtx.Execute(op.InvalidateCmd{})
		}
		v.add(func(gtx layout.Context) layout.Dimensions {
			return a.row(gtx, click, name == chosen, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, textColor, font.Normal, 1, shown(name))
			})
		})
	}
}
