package ui

import (
	"image"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

func (a *App) loadPage() {
	c, guild, page := a.client, a.settingsGuild, a.serverTab
	a.pageSections, a.pageLoading = nil, true
	a.async(func() error {
		var sections []client.PageSection
		var err error
		if page == "Server Profile" {
			colors, traits, e := c.ProfileColors(guild)
			sections, err = []client.PageSection{colors, traits}, e
		} else {
			sections, err = c.GuildPage(guild, page)
		}
		a.post(func() {
			if a.settingsGuild == guild && a.serverTab == page {
				a.pageSections, a.pageLoading = sections, false
			}
		})
		return err
	})
}

func (a *App) pageBody(gtx layout.Context, add func(layout.Widget), gap func(int)) {
	var input *widget.Editor
	for s, section := range a.pageSections {
		if section.Title != "" {
			gap(28)
			add(a.text(16, true, section.Title))
		}
		if section.Note != "" {
			gap(4)
			add(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 13, mutedColor, font.Normal, 4, section.Note)
			})
		}
		gap(8)
		if len(section.Items) == 0 && a.serverTab != "Server Profile" {
			add(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, mutedColor, font.Normal, 1, "—")
			})
		}
		if a.serverTab == "Server Profile" && section.Title == "Banner" {
			add(a.swatches(s, section))
			continue
		}
		for i, item := range section.Items {
			key := "page/" + a.serverTab + "/" + strconv.Itoa(s) + "/" + strconv.Itoa(i)
			if item.Input != "" || item.Label == "Template title" || a.serverTab == "Server Tag" && item.Label == "Name" {
				if a.pageInputs[key] == nil {
					if a.pageInputs == nil {
						a.pageInputs = map[string]*widget.Editor{}
					}
					a.pageInputs[key] = &widget.Editor{SingleLine: true}
					a.pageInputs[key].SetText(item.Input)
				}
				input = a.pageInputs[key]
				add(func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, a.pageInputs[key], item.Label))
				})
				gap(8)
				continue
			}
			click, editor := a.part(key), input
			if click.Clicked(gtx) {
				value := ""
				if editor != nil {
					value = editor.Text()
				}
				switch {
				case item.Open != "":
					openURL(item.Open)
				case item.Do != nil:
					a.runPage(item, value)
				}
				gtx.Execute(op.InvalidateCmd{})
			}
			add(func(gtx layout.Context) layout.Dimensions {
				if item.Primary {
					gtx.Constraints.Min = image.Point{}
					return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.button(gtx, click, item.Label) })
				}
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				label, color := item.Label, textColor
				if item.Radio {
					label = radioMark(item.On) + "   " + label
				}
				if item.Check {
					label = checkMark(item.On) + "   " + label
				}
				if item.Danger {
					color = alertColor
				}
				return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
					if item.Sub != "" {
						return a.twoLines(gtx, label, item.Sub, color)
					}
					return a.label(gtx, 15, color, font.Normal, 2, label)
				})
			})
		}
	}
}

func (a *App) runPage(item client.PageItem, value string) {
	guild, page := a.settingsGuild, a.serverTab
	a.async(func() error {
		err := item.Do(value)
		a.post(func() {
			if err == nil && a.settingsGuild == guild && a.serverTab == page {
				a.loadPage()
			}
		})
		return err
	})
}

func (a *App) swatches(s int, section client.PageSection) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		var parts []layout.FlexChild
		for i, item := range section.Items {
			click := a.part("swatch/" + strconv.Itoa(s) + "/" + strconv.Itoa(i))
			if click.Clicked(gtx) {
				a.runPage(item, "")
			}
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
						side := image.Pt(gtx.Dp(unit.Dp(44)), gtx.Dp(36))
						if item.On {
							fill(gtx, brightColor, side, gtx.Dp(8))
						}
						value, _ := strconv.ParseInt(item.Label[1:], 16, 32)
						defer op.Offset(image.Pt(gtx.Dp(2), gtx.Dp(2))).Push(gtx.Ops).Pop()
						fill(gtx, rgb(uint32(value)), side.Sub(image.Pt(gtx.Dp(4), gtx.Dp(4))), gtx.Dp(6))
						return layout.Dimensions{Size: side}
					})
				})
			}))
		}
		return layout.Flex{}.Layout(gtx, parts...)
	}
}
