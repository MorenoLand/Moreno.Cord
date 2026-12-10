package ui

import (
	"image"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
)

func (a *App) countUnread() {
	a.firstNew, a.newCount = 0, 0
	if !a.lastRead.IsValid() {
		return
	}
	me, err := a.client.Cabinet.Me()
	if err != nil {
		return
	}
	for _, m := range a.messages {
		if m.ID > a.lastRead && m.Author.ID != me.ID {
			if a.newCount == 0 {
				a.firstNew = m.ID
			}
			a.newCount++
		}
	}
}

func (a *App) unreadBar(gtx layout.Context) layout.Dimensions {
	if a.newCount > 0 && a.list.Position.Count == 0 {
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.newCount == 0 || a.list.Position.Count == 0 {
		return layout.Dimensions{}
	}
	if i := a.index(a.firstNew); i >= a.list.Position.First {
		a.newCount = 0
		return layout.Dimensions{}
	}
	mark, jump := a.part("unread/mark"), a.part("unread/jump")
	if mark.Clicked(gtx) {
		a.newCount, a.firstNew = 0, 0
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	if jump.Clicked(gtx) {
		if i := a.index(a.firstNew); i >= 0 {
			a.list.Position = layout.Position{First: i, BeforeEnd: true}
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	count := strconv.Itoa(a.newCount)
	if len(a.messages) > 0 && a.firstNew == a.messages[0].ID {
		count += "+"
	}
	since := ""
	if i := a.index(a.firstNew); i >= 0 {
		since = " since " + a.messages[i].Timestamp.Time().Local().Format("3:04 PM")
	}
	return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, accentColor, 6, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Left: 12, Right: 12, Top: 5, Bottom: 5}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, jump, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return a.label(gtx, 14, brightColor, font.Medium, 1, count+" new messages"+since)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return clickable(gtx, mark, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, brightColor, font.Bold, 1, "Mark As Read")
						})
					}),
				)
			})
		})
	})
}

func (a *App) newDivider(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Left: 16, Right: 16, Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Constraints.Max.X, 1)
				fill(gtx, alertColor, size, 0)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return background(gtx, alertColor, 4, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 10, brightColor, font.Bold, 1, "NEW") })
				})
			}),
		)
	})
}
