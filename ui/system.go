package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (a *App) membership(gtx layout.Context, m *message) layout.Dimensions {
	target := m.Mentions[0].User
	a.client.Learn(target)
	joined, left := m.Type == 1, m.Type == 2 && target.ID == m.Author.ID
	arrow, tint := "ArrowSmallRightIcon", statusColor(discord.OnlineStatus)
	if !joined {
		arrow, tint = "ArrowSmallLeftIcon", alertColor
	}
	person := func(key string, user discord.User) layout.FlexChild {
		click := a.part("system/" + m.ID.String() + key)
		if click.Clicked(gtx) {
			a.post(func() { a.showProfile(user.ID) })
		}
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 15, brightColor, font.Medium, 1, a.client.AuthorName(m.GuildID, user))
			})
		})
	}
	words := func(size unit.Sp, s string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return a.label(gtx, size, mutedColor, font.Normal, 1, s)
		})
	}
	parts := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			width := gtx.Dp(72)
			defer clip.Rect{Max: image.Pt(width, gtx.Dp(22))}.Push(gtx.Ops).Pop()
			defer op.Offset(image.Pt(gtx.Dp(28), gtx.Dp(2))).Push(gtx.Ops).Pop()
			glyph(gtx, arrow, 18, tint)
			return layout.Dimensions{Size: image.Pt(width, gtx.Dp(22))}
		}),
		person("author", m.Author),
	}
	switch {
	case left:
		parts = append(parts, words(15, " left the group."))
	case joined:
		parts = append(parts, words(15, " added "), person("target", target), words(15, " to the group."))
	default:
		parts = append(parts, words(15, " removed "), person("target", target), words(15, " from the group."))
	}
	parts = append(parts, words(12, "  "+m.Timestamp.Time().Local().Format("3:04 PM")))
	return layout.Inset{Top: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	})
}

func isMembership(m *message) bool {
	return (m.Type == 1 || m.Type == 2) && len(m.Mentions) > 0
}

func framed(gtx layout.Context, edge, bg color.NRGBA, w layout.Widget) layout.Dimensions {
	return background(gtx, edge, 8, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return background(gtx, bg, 7, w) })
	})
}
