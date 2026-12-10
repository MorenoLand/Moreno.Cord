package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

type switcher struct {
	open, grab bool
	query      widget.Editor
	targets    []client.Target
	rows       []widget.Clickable
	scrim      widget.Clickable
}

func (a *App) initSwitcher() { a.query.SingleLine, a.query.Submit = true, true }

func (a *App) openSwitcher() {
	a.open, a.grab, a.targets = true, true, a.client.Targets("")
	a.query.SetText("")
}

func (a *App) jump(t client.Target) {
	a.open = false
	if t.Guild != a.guild {
		a.selectGuild(t.Guild)
	}
	a.openChannel(t.Channel)
}

func (a *App) switcherView(gtx layout.Context) layout.Dimensions {
	if !a.open {
		return layout.Dimensions{}
	}
	for {
		e, ok := a.query.Update(gtx)
		if !ok {
			break
		}
		switch e.(type) {
		case widget.ChangeEvent:
			a.targets = a.client.Targets(a.query.Text())
		case widget.SubmitEvent:
			if len(a.targets) > 0 {
				a.jump(a.targets[0])
			}
		}
	}
	if a.scrim.Clicked(gtx) {
		a.open = false
	}
	if a.grab {
		a.grab = false
		gtx.Execute(key.FocusCmd{Tag: &a.query})
	}
	if len(a.rows) < len(a.targets) {
		a.rows = make([]widget.Clickable, 20)
	}
	size := gtx.Constraints.Max
	a.scrim.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 160}, size, 0)
		return layout.Dimensions{Size: size}
	})
	gtx.Constraints = layout.Constraints{Min: image.Point{}, Max: size}
	layout.N.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 80}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(520), gtx.Dp(520)
			return background(gtx, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.field(gtx, material.Editor(a.theme, &a.query, "Where to?"))
					})}
					for i, t := range a.targets {
						if a.rows[i].Clicked(gtx) {
							a.post(func() { a.jump(t) })
						}
						parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.row(gtx, &a.rows[i], false, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 1, t.Name) })
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
				})
			})
		})
	})
	return layout.Dimensions{Size: size}
}
