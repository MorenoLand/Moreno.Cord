package ui

import (
	"image"
	"slices"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/diamondburned/arikawa/v3/discord"
)

func communityBadge(gtx layout.Context) layout.Dimensions {
	size := gtx.Dp(18)
	pink := rgb(0xd774c4)
	for _, p := range []image.Point{{9, 4}, {13, 6}, {14, 10}, {11, 14}, {7, 14}, {4, 10}, {5, 6}, {9, 9}} {
		petal := gtx.Dp(10)
		offset := op.Offset(image.Pt(gtx.Dp(unit.Dp(p.X-5)), gtx.Dp(unit.Dp(p.Y-5)))).Push(gtx.Ops)
		fill(gtx, pink, image.Pt(petal, petal), petal/2)
		offset.Pop()
	}
	defer op.Offset(image.Pt(gtx.Dp(3), gtx.Dp(3))).Push(gtx.Ops).Pop()
	glyph(gtx, "HomeIcon", 12, rgb(0xffffff))
	return layout.Dimensions{Size: image.Pt(size, size)}
}

func (a *App) guildBadge(gtx layout.Context, id discord.GuildID) layout.Dimensions {
	g, err := a.client.Cabinet.Guild(id)
	if err != nil || !slices.Contains(g.Features, discord.GuildFeature("COMMUNITY")) {
		return layout.Dimensions{}
	}
	return layout.Inset{Right: 8}.Layout(gtx, communityBadge)
}

func (a *App) guildRows(gtx layout.Context) layout.Dimensions {
	g, err := a.client.Cabinet.Guild(a.guild)
	if err != nil {
		return layout.Dimensions{}
	}
	c, guild := a.client, a.guild
	row := func(label, name string, open func()) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			click := a.part("guild/" + label)
			if click.Clicked(gtx) {
				a.post(open)
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, label == "Server Boosts" && a.boostsShown(), func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, mutedColor) }),
					layout.Rigid(layout.Spacer{Width: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, mutedColor, font.Medium, 1, label) }),
				)
			})
		})
	}
	parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 10, Right: 10, Top: 10, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.boostBar(gtx, int(g.NitroBoosters)) })
	})}
	if slices.Contains(g.Features, discord.GuildFeature("COMMUNITY")) {
		parts = append(parts, row("Events", "CalendarIcon", func() { a.info("Events", func() (string, error) { return c.Events(guild) }) }))
	}
	parts = append(parts,
		row("Members", "FriendsIcon", a.togglePanel),
		row("Server Boosts", "BoostGemIcon", a.openBoosts),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Constraints.Max.X, 1)
				fill(gtx, activeColor, size, 0)
				return layout.Dimensions{Size: size}
			})
		}),
	)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
}

func (a *App) togglePanel() { a.shown = !a.shown }
