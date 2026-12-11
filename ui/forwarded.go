package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) forwarded(gtx layout.Context, m *message, f *discord.Message) layout.Dimensions {
	parts := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ArrowAngleRightUpIcon", 14, mutedColor) }),
				layout.Rigid(layout.Spacer{Width: 4}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.flow(gtx, 14, 18, 1, []span{{text: "Forwarded", color: mutedColor, font: font.Font{Typeface: a.theme.Face, Style: font.Italic}}}, nil, nil)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.rich(gtx, m, "forward", f.Content, 15) }),
	}
	for _, e := range f.Embeds {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.embed(gtx, m, e) }))
	}
	for _, file := range f.Attachments {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.attachment(gtx, m, file) }))
	}
	if m.Reference != nil {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.forwardSource(gtx, m, f) }))
	}
	record := op.Record(gtx.Ops)
	dims := layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	})
	call := record.Stop()
	fill(gtx, dividerColor, image.Pt(gtx.Dp(4), dims.Size.Y), gtx.Dp(2))
	call.Add(gtx.Ops)
	return dims
}

func (a *App) forwardSource(gtx layout.Context, m *message, f *discord.Message) layout.Dimensions {
	ref := *m.Reference
	ch, err := a.client.Cabinet.Channel(ref.ChannelID)
	if err != nil || !ch.GuildID.IsValid() || !a.client.HasPermissions(ch.ID, discord.PermissionViewChannel) {
		return layout.Dimensions{}
	}
	name := "# " + ch.Name
	if ch.GuildID != m.GuildID {
		if g, err := a.client.Cabinet.Guild(ch.GuildID); err == nil {
			name = g.Name + "  " + name
		}
	}
	source := a.part("forwarded/" + m.ID.String())
	if source.Clicked(gtx) {
		id := ref.MessageID
		a.post(func() {
			if ch.ID != a.channel {
				a.jump(client.Target{Guild: ch.GuildID, Channel: ch.ID})
			}
			a.seek(id)
		})
	}
	color := mutedColor
	if source.Hovered() {
		color = brightColor
	}
	return layout.Inset{Top: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, source, func(gtx layout.Context) layout.Dimensions {
			pointer.CursorPointer.Add(gtx.Ops)
			gtx.Constraints.Min = image.Point{}
			return a.label(gtx, 13, color, font.Medium, 1, name+"  •  "+f.Timestamp.Time().Local().Format("3:04 PM")+"  ›")
		})
	})
}
